// Package emby implements EmbyNext's Emby-compatible HTTP surface plus the
// self-hosted Web/Admin endpoints.
package emby

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/knifezred/emby-next/internal/config"
	"github.com/knifezred/emby-next/internal/images"
	"github.com/knifezred/emby-next/internal/scanner"
	"github.com/knifezred/emby-next/internal/store"
)

// Server wires HTTP handlers to the store, scanner and image cache.
type Server struct {
	cfg        config.Config
	db         *store.DB
	sc         *scanner.Scanner
	img        *images.Cache
	log        *slog.Logger
	serverID   string
	started    time.Time
	mux        *http.ServeMux
	hub        *wsHub
	web        http.Handler
	serverName atomic.Value // string runtime override for ServerName

	missCh        chan compatMiss
	loginIP       *failureLimiter
	loginUser     *failureLimiter
	publicLimiter *windowLimiter
	bcryptSem     chan struct{}

	facetMu    sync.Mutex
	facetCache *facetSnapshot
	dupMu      sync.Mutex
	dupCache   map[int]dupCacheEntry
}

// New creates a Server with all routes registered.
func New(cfg config.Config, db *store.DB, sc *scanner.Scanner, img *images.Cache, log *slog.Logger) (*Server, error) {
	if log == nil {
		log = slog.Default()
	}
	serverID, err := db.EnsureServerID(context.Background())
	if err != nil {
		return nil, err
	}
	s := &Server{
		cfg:           cfg,
		db:            db,
		sc:            sc,
		img:           img,
		log:           log,
		serverID:      serverID,
		started:       time.Now(),
		mux:           http.NewServeMux(),
		hub:           newWSHub(log),
		missCh:        make(chan compatMiss, 256),
		loginIP:       newFailureLimiter(30, 5*time.Minute, 5*time.Minute),
		loginUser:     newFailureLimiter(10, 5*time.Minute, 5*time.Minute),
		publicLimiter: newWindowLimiter(120, time.Minute),
		bcryptSem:     make(chan struct{}, 4),
		dupCache:      map[int]dupCacheEntry{},
	}
	s.serverName.Store(cfg.ServerName)
	s.applyStoredRuntimeSettings(context.Background())
	s.web = http.NotFoundHandler()
	s.registerRoutes()
	go s.compatWorker()
	return s, nil
}

// SetWebHandler installs the handler serving the non-API Web UI.
func (s *Server) SetWebHandler(h http.Handler) {
	if h != nil {
		s.web = h
	}
}

// ServerID returns the persistent server identifier.
func (s *Server) ServerID() string { return s.serverID }

// Handler returns the root HTTP handler: /emby prefix support, Emby API,
// WebSocket endpoint and the embedded Web UI.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)
		start := time.Now()
		path := r.URL.Path

		// Emby WebSocket endpoint (both with and without the /emby prefix).
		if path == "/embywebsocket" || path == "/emby/embywebsocket" {
			s.handleWebSocket(w, r)
			return
		}

		api := false
		if path == "/emby" {
			api = true
			path = "/"
		} else if strings.HasPrefix(path, "/emby/") {
			api = true
			path = strings.TrimPrefix(path, "/emby")
		}
		if !api && isAPIPath(path) {
			api = true
		}

		if api {
			r2 := r.Clone(r.Context())
			r2.URL.Path = path
			if auth, ok := s.authenticateRequest(r2); ok {
				r2 = r2.WithContext(context.WithValue(r2.Context(), authKey{}, auth))
			}
			sw := &statusCapture{ResponseWriter: w, status: http.StatusOK}
			s.mux.ServeHTTP(sw, r2)
			if s.log.Enabled(r.Context(), slog.LevelDebug) {
				s.log.Debug("api", "method", r.Method, "path", r.URL.Path, "status", sw.status, "ms", time.Since(start).Milliseconds())
			}
			return
		}
		s.web.ServeHTTP(w, r)
	})
}

func isAPIPath(path string) bool {
	path = strings.TrimPrefix(path, "/")
	if path == "" {
		return false
	}
	first := path
	if i := strings.IndexByte(first, '/'); i >= 0 {
		first = first[:i]
	}
	switch strings.ToLower(first) {
	case "system", "users", "items", "sessions", "auth", "search", "shows", "collections", "boxsets",
		"branding", "genres", "persons", "videos", "audio", "library", "playback", "embynext",
		"packages", "plugins", "devices", "artists", "musicgenres", "studios", "trailers", "dlna", "livetv":
		return true
	}
	return false
}

type statusCapture struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusCapture) WriteHeader(code int) {
	if !s.wrote {
		s.status = code
		s.wrote = true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusCapture) Write(b []byte) (int, error) {
	if !s.wrote {
		s.wrote = true
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// ---- auth context ----

type authKey struct{}

type authContext struct {
	Session    store.Session
	User       store.User
	Token      string
	Client     string
	DeviceID   string
	DeviceName string
	AppVersion string
}

func (s *Server) currentAuth(r *http.Request) (*authContext, bool) {
	v := r.Context().Value(authKey{})
	if v == nil {
		return nil, false
	}
	a, ok := v.(*authContext)
	return a, ok
}

// ---- response helpers ----

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeEmpty(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}

type apiError struct {
	Error   string `json:"Error"`
	Message string `json:"Message,omitempty"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, apiError{Error: code, Message: message})
}

func writeUnauthorized(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Authentication required"
	}
	writeError(w, http.StatusUnauthorized, "Unauthorized", message)
}

func writeForbidden(w http.ResponseWriter, message string) {
	writeError(w, http.StatusForbidden, "Forbidden", message)
}

func writeNotFound(w http.ResponseWriter, message string) {
	writeError(w, http.StatusNotFound, "NotFound", message)
}

// ---- compat miss recording ----

var numericSegment = regexp.MustCompile(`^[0-9a-fA-F-]{3,}$`)

// pathTemplate normalizes dynamic segments so distinct requests group well.
func pathTemplate(path string) string {
	segs := strings.Split(path, "/")
	for i, seg := range segs {
		if seg == "" {
			continue
		}
		if numericSegment.MatchString(seg) {
			segs[i] = "{id}"
		}
	}
	return strings.Join(segs, "/")
}

type ctxKey struct{}

const (
	compatMissQueueSize = 256
	compatMissMaxRows   = 2000
)

type compatMiss struct {
	method     string
	template   string
	queryKeys  string
	client     string
	appVersion string
	status     int
}

// recordMiss queues compatibility diagnostics for authenticated clients only.
// Recording every unauthenticated 404 would let random probes amplify into
// unbounded database writes, so unknown requests from anonymous clients are
// intentionally ignored. The queue is bounded and drops excess entries.
func (s *Server) recordMiss(r *http.Request, status int, template string) {
	auth, ok := s.currentAuth(r)
	if !ok || auth == nil {
		return
	}
	if template == "" {
		template = pathTemplate(r.URL.Path)
	}
	client, appVer := s.clientInfo(r)
	if auth.Client != "" {
		client = auth.Client
	}
	if auth.AppVersion != "" {
		appVer = auth.AppVersion
	}
	keys := make([]string, 0, len(r.URL.Query()))
	for k := range r.URL.Query() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	qkeys := strings.Join(keys, ",")
	s.log.Warn("unsupported client request", "method", r.Method, "path", r.URL.Path, "template", template, "status", status, "client", client, "version", appVer)
	select {
	case s.missCh <- compatMiss{
		method:     r.Method,
		template:   template,
		queryKeys:  qkeys,
		client:     client,
		appVersion: appVer,
		status:     status,
	}:
	default:
		s.log.Debug("compat miss queue full, dropping record", "template", template)
	}
}

func (s *Server) compatWorker() {
	inserts := 0
	for m := range s.missCh {
		err := s.db.Write(func(ctx context.Context, tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO compat_misses(created_at, method, path_template, query_keys, client, app_version, status) VALUES(?,?,?,?,?,?,?)`,
				store.Now(), m.method, m.template, m.queryKeys, m.client, m.appVersion, m.status)
			return err
		})
		if err != nil {
			s.log.Debug("compat miss insert failed", "error", err)
			continue
		}
		inserts++
		if inserts%100 == 0 {
			_ = s.db.Write(func(ctx context.Context, tx *sql.Tx) error {
				_, err := tx.ExecContext(ctx, `DELETE FROM compat_misses WHERE id < (SELECT COALESCE(MAX(id), 0) FROM compat_misses) - ?`, compatMissMaxRows)
				return err
			})
		}
	}
}

// setSecurityHeaders applies conservative browser hardening headers to every
// response (API, images and embedded web UI).
func setSecurityHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self' ws: wss:; font-src 'self' data:; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'")
}

// writeInternalError logs the underlying error and returns a generic message
// so SQL statements, filesystem paths and driver details never reach clients.
func (s *Server) writeInternalError(w http.ResponseWriter, r *http.Request, err error) {
	if r != nil {
		s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	} else {
		s.log.Error("request failed", "error", err)
	}
	writeError(w, http.StatusInternalServerError, "InternalError", "internal server error")
}

// ---- client metadata from headers ----

type headerMeta struct {
	Client, Device, DeviceID, Version, Token string
}

var authPairRe = regexp.MustCompile(`([A-Za-z_]+)\s*=\s*("([^"]*)"|([^,\s]+))`)

func parseAuthHeader(v string) headerMeta {
	var m headerMeta
	for _, sub := range authPairRe.FindAllStringSubmatch(v, -1) {
		key := strings.ToLower(sub[1])
		val := sub[3]
		if val == "" {
			val = sub[4]
		}
		switch key {
		case "client":
			m.Client = val
		case "device":
			m.Device = val
		case "deviceid":
			m.DeviceID = val
		case "version":
			m.Version = val
		case "token":
			m.Token = val
		}
	}
	return m
}

func clientMetaFromRequest(r *http.Request) headerMeta {
	var m headerMeta
	// Authorization-ish headers carry Emby client identity.
	for _, hn := range []string{"X-Emby-Authorization", "Authorization"} {
		if v := r.Header.Get(hn); v != "" {
			pm := parseAuthHeader(v)
			if m.Client == "" {
				m.Client = pm.Client
			}
			if m.Device == "" {
				m.Device = pm.Device
			}
			if m.DeviceID == "" {
				m.DeviceID = pm.DeviceID
			}
			if m.Version == "" {
				m.Version = pm.Version
			}
			if m.Token == "" {
				m.Token = pm.Token
			}
		}
	}
	// Dedicated Emby/Jellyfin headers take precedence when present.
	if v := r.Header.Get("X-Emby-Client"); v != "" {
		m.Client = v
	}
	if v := r.Header.Get("X-Emby-Device-Id"); v != "" {
		m.DeviceID = v
	}
	if v := r.Header.Get("X-Emby-Device-Name"); v != "" {
		m.Device = v
	}
	if v := r.Header.Get("X-Emby-Version"); v != "" {
		m.Version = v
	}
	if v := r.Header.Get("X-Emby-Client-Version"); v != "" && m.Version == "" {
		m.Version = v
	}
	return m
}

func tokenFromRequest(r *http.Request) (token string, meta headerMeta) {
	meta = clientMetaFromRequest(r)
	if v := r.Header.Get("X-Emby-Token"); v != "" {
		return strings.TrimSpace(v), meta
	}
	if v := r.Header.Get("X-MediaBrowser-Token"); v != "" {
		return strings.TrimSpace(v), meta
	}
	if v := r.Header.Get("X-Api-Key"); v != "" {
		return strings.TrimSpace(v), meta
	}
	if meta.Token != "" {
		return meta.Token, meta
	}
	q := r.URL.Query()
	if v := q.Get("api_key"); v != "" {
		return v, meta
	}
	if v := q.Get("X-Emby-Token"); v != "" {
		return v, meta
	}
	if v := q.Get("Token"); v != "" {
		return v, meta
	}
	return "", meta
}

func (s *Server) authenticateRequest(r *http.Request) (*authContext, bool) {
	token, meta := tokenFromRequest(r)
	if token == "" {
		return nil, false
	}
	sess, user, err := s.db.ValidateToken(r.Context(), token)
	if err != nil {
		return nil, false
	}
	return &authContext{
		Session:    sess,
		User:       user,
		Token:      token,
		Client:     firstNonEmptyStr(meta.Client, sess.Client),
		DeviceID:   firstNonEmptyStr(meta.DeviceID, sess.DeviceID),
		DeviceName: firstNonEmptyStr(meta.Device, sess.DeviceName),
		AppVersion: firstNonEmptyStr(meta.Version, sess.AppVersion),
	}, true
}

func (s *Server) clientInfo(r *http.Request) (client, version string) {
	meta := clientMetaFromRequest(r)
	return meta.Client, meta.Version
}

// requireAuth returns the authenticated context or writes 401.
func (s *Server) requireAuth(w http.ResponseWriter, r *http.Request) (*authContext, bool) {
	auth, ok := s.currentAuth(r)
	if !ok {
		writeUnauthorized(w, "")
		return nil, false
	}
	return auth, true
}

// requireAdmin ensures the caller is an authenticated administrator.
func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) (*authContext, bool) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return nil, false
	}
	if !auth.User.IsAdmin {
		writeForbidden(w, "Administrator access required")
		return nil, false
	}
	return auth, true
}

func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// parseIDParam parses a path/query numeric id.
func parseIDParam(v string) (int64, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}
