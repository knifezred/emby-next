package emby

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/knifezred/emby-next/internal/scanner"
	"github.com/knifezred/emby-next/internal/store"
)

// ---- item resources extension (versions / resources / files) ----

type resourceFileDTO struct {
	ID           int64  `json:"id"`
	FileName     string `json:"fileName"`
	RelativePath string `json:"relativePath"`
	Segment      int    `json:"segment,omitempty"`
	SizeBytes    int64  `json:"sizeBytes"`
}

type resourceDTO struct {
	ID            int64             `json:"id"`
	Label         string            `json:"label"`
	Segmented     bool              `json:"segmented"`
	Status        string            `json:"status"`
	AnomalyReason string            `json:"anomalyReason,omitempty"`
	Files         []resourceFileDTO `json:"files"`
}

type versionDTO struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	Resources []resourceDTO `json:"resources"`
}

type itemResourcesResponse struct {
	ItemID   string       `json:"itemId"`
	Name     string       `json:"name"`
	Code     string       `json:"code,omitempty"`
	Versions []versionDTO `json:"versions"`
	Images   imageInfo    `json:"images"`
}

type imageInfo struct {
	HasPrimary bool `json:"hasPrimary"`
	HasThumb   bool `json:"hasThumb"`
	Backdrops  int  `json:"backdrops"`
}

// GET /EmbyNext/Items/{itemId}/Resources
func (s *Server) handleItemResources(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	mid, ok := parseIDParam(r.PathValue("itemId"))
	if !ok {
		writeNotFound(w, "item not found")
		return
	}
	row, err := s.getMovie(r.Context(), mid)
	if err != nil {
		writeNotFound(w, "item not found")
		return
	}
	resp := itemResourcesResponse{
		ItemID: strconv.FormatInt(row.ID, 10),
		Name:   row.Title,
		Code:   row.Code,
		Images: imageInfo{},
	}
	if _, ok := scanner.ResolveImage(row.DirPath, "primary"); ok {
		resp.Images.HasPrimary = true
	}
	if _, ok := scanner.ResolveImage(row.DirPath, "thumb"); ok {
		resp.Images.HasThumb = true
	}
	resp.Images.Backdrops = len(scanner.Backdrops(row.DirPath))

	rows, err := s.db.Query(r.Context(), `SELECT v.id, v.name, r.id, r.label, r.segmented, r.status, r.anomaly_reason,
		f.id, f.file_name, f.path, f.segment_no, f.size_bytes
		FROM versions v LEFT JOIN resources r ON r.version_id = v.id
		LEFT JOIN media_files f ON f.resource_id = r.id
		WHERE v.movie_id = ? ORDER BY v.sort_order, v.id, r.sort_order, r.id, f.sort_order, f.id`, mid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer rows.Close()
	var curVersion *versionDTO
	var curResource *resourceDTO
	for rows.Next() {
		var vid int64
		var vname string
		var rid, fid sql.NullInt64
		var label, status, reason sql.NullString
		var segmented sql.NullInt64
		var fname, fpath sql.NullString
		var seg sql.NullInt64
		var size sql.NullInt64
		if err := rows.Scan(&vid, &vname, &rid, &label, &segmented, &status, &reason, &fid, &fname, &fpath, &seg, &size); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		if curVersion == nil || curVersion.ID != vid {
			resp.Versions = append(resp.Versions, versionDTO{ID: vid, Name: vname, Resources: []resourceDTO{}})
			curVersion = &resp.Versions[len(resp.Versions)-1]
			curResource = nil
		}
		if !rid.Valid {
			continue
		}
		if curResource == nil || curResource.ID != rid.Int64 {
			curVersion.Resources = append(curVersion.Resources, resourceDTO{
				ID:            rid.Int64,
				Label:         label.String,
				Segmented:     segmented.Int64 != 0,
				Status:        firstNonEmptyStr(status.String, "ok"),
				AnomalyReason: reason.String,
				Files:         []resourceFileDTO{},
			})
			curResource = &curVersion.Resources[len(curVersion.Resources)-1]
		}
		if fid.Valid {
			// Relative path is library-root-relative: movie directory key + file name.
			rel := fname.String
			if row.DirKey != "" {
				rel = row.DirKey + "/" + rel
			}
			curResource.Files = append(curResource.Files, resourceFileDTO{
				ID:           fid.Int64,
				FileName:     fname.String,
				RelativePath: rel,
				Segment:      int(seg.Int64),
				SizeBytes:    size.Int64,
			})
		}
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// GET /EmbyNext/Items/{itemId}/Collections returns collection ids containing a movie.
func (s *Server) handleMovieCollections(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	mid, ok := parseIDParam(r.PathValue("itemId"))
	if !ok {
		writeNotFound(w, "item not found")
		return
	}
	rows, err := s.db.Query(r.Context(), "SELECT collection_id FROM collection_items WHERE movie_id = ? ORDER BY collection_id", mid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var cid int64
		if rows.Scan(&cid) == nil {
			ids = append(ids, collectionItemID(cid))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"CollectionIds": ids})
}

// ---- admin API ----

type adminLibrary struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Path   string `json:"path"`
	Type   string `json:"type"`
	Movies int    `json:"movies"`
	Exists bool   `json:"exists"`
}

type adminUser struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	IsAdmin     bool   `json:"isAdmin"`
	CreatedAt   string `json:"createdAt"`
	LastLoginAt string `json:"lastLoginAt"`
}

type memoryInfo struct {
	AllocBytes    uint64 `json:"allocBytes"`
	HeapInuse     uint64 `json:"heapInuseBytes"`
	SysBytes      uint64 `json:"sysBytes"`
	NumGC         uint32 `json:"numGc"`
	MemLimitBytes int64  `json:"memLimitBytes"`
}

type adminStatus struct {
	ServerID       string          `json:"serverId"`
	Version        string          `json:"version"`
	Time           string          `json:"time"`
	UptimeSeconds  int64           `json:"uptimeSeconds"`
	ScannerRunning bool            `json:"scannerRunning"`
	Stats          store.Stats     `json:"stats"`
	CacheFiles     int             `json:"cacheFiles"`
	CacheBytes     int64           `json:"cacheBytes"`
	CacheLimit     int64           `json:"cacheLimitBytes"`
	Memory         memoryInfo      `json:"memory"`
	Goroutines     int             `json:"goroutines"`
	WSConnections  int             `json:"wsConnections"`
	Libraries      []adminLibrary  `json:"libraries"`
	ScanRuns       []store.ScanRun `json:"scanRuns"`
	CompatMisses   int             `json:"compatMisses"`
}

// GET /EmbyNext/Admin/Status
func (s *Server) handleAdminStatus(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	ctx := r.Context()
	stats, err := s.db.GlobalStats(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	libs, _ := s.listAdminLibraries(ctx)
	runs, _ := s.db.ListScanRuns(ctx, 15)
	cacheFiles, cacheBytes, cacheLimit := s.img.Stats()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	var misses int
	_ = s.db.QueryRow(ctx, "SELECT COUNT(*) FROM compat_misses").Scan(&misses)
	resp := adminStatus{
		ServerID:       s.serverID,
		Version:        embyCompatVersion,
		Time:           ServerTime(),
		UptimeSeconds:  int64(time.Since(s.started).Seconds()),
		ScannerRunning: s.sc.Running(),
		Stats:          stats,
		CacheFiles:     cacheFiles,
		CacheBytes:     cacheBytes,
		CacheLimit:     cacheLimit,
		Memory: memoryInfo{
			AllocBytes:    ms.Alloc,
			HeapInuse:     ms.HeapInuse,
			SysBytes:      ms.Sys,
			NumGC:         ms.NumGC,
			MemLimitBytes: s.cfg.MemLimitBytes,
		},
		Goroutines:    runtime.NumGoroutine(),
		WSConnections: s.hub.count(),
		Libraries:     libs,
		ScanRuns:      nonNilRuns(runs),
		CompatMisses:  misses,
	}
	writeJSON(w, http.StatusOK, resp)
}

func nonNilRuns(r []store.ScanRun) []store.ScanRun {
	if r == nil {
		return []store.ScanRun{}
	}
	return r
}

func (s *Server) listAdminLibraries(ctx context.Context) ([]adminLibrary, error) {
	libs, err := s.db.ListLibraries(ctx)
	if err != nil {
		return nil, err
	}
	counts := map[int64]int{}
	rows, err := s.db.Query(ctx, "SELECT library_id, COUNT(*) FROM movies GROUP BY library_id")
	if err == nil {
		for rows.Next() {
			var id int64
			var n int
			if rows.Scan(&id, &n) == nil {
				counts[id] = n
			}
		}
		rows.Close()
	}
	out := make([]adminLibrary, 0, len(libs))
	for _, l := range libs {
		st, err := os.Stat(l.Path)
		exists := err == nil && st.IsDir()
		out = append(out, adminLibrary{ID: l.ID, Name: l.Name, Path: l.Path, Type: l.Type, Movies: counts[l.ID], Exists: exists})
	}
	return out, nil
}

// GET /EmbyNext/Admin/Libraries
func (s *Server) handleAdminLibraries(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	libs, err := s.listAdminLibraries(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, libs)
}

// POST /EmbyNext/Admin/Scan
func (s *Server) handleAdminScan(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	started := s.sc.StartScanAll(context.Background(), func(results []scanner.ScanResult, err error) {
		if err != nil {
			s.log.Error("scan finished with error", "error", err)
			return
		}
		for _, res := range results {
			s.log.Info("scan finished", "library", res.LibraryName, "status", res.Status,
				"added", res.Added, "updated", res.Updated, "removed", res.Removed,
				"seen", res.DirsSeen, "skipped", res.DirsSkipped, "anomalies", res.Anomalies, "error", res.Error)
		}
		if len(results) > 0 {
			s.notifyLibraryChanged()
		}
	})
	if !started {
		writeError(w, http.StatusConflict, "ScanRunning", scanner.ErrScanRunning.Error())
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"started": true})
}

// GET /EmbyNext/Admin/ScanRuns
func (s *Server) handleAdminScanRuns(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	runs, err := s.db.ListScanRuns(r.Context(), 50)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, nonNilRuns(runs))
}

// GET /EmbyNext/Admin/CompatMisses
func (s *Server) handleAdminCompatMisses(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	rows, err := s.db.Query(r.Context(), `SELECT id, created_at, method, path_template, query_keys, client, app_version, status
		FROM compat_misses ORDER BY id DESC LIMIT 100`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, status int64
		var created, method, tmpl, qkeys, client, ver string
		if err := rows.Scan(&id, &created, &method, &tmpl, &qkeys, &client, &ver, &status); err != nil {
			continue
		}
		out = append(out, map[string]any{
			"id": id, "createdAt": created, "method": method, "pathTemplate": tmpl,
			"queryKeys": qkeys, "client": client, "appVersion": ver, "status": status,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// GET /EmbyNext/Admin/Anomalies
func (s *Server) handleAdminAnomalies(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	rows, err := s.db.Query(r.Context(), `SELECT m.id, m.title, m.code, v.name, r.id, r.label, r.status, r.anomaly_reason,
		(SELECT COUNT(*) FROM media_files f WHERE f.resource_id = r.id)
		FROM resources r JOIN movies m ON m.id = r.movie_id JOIN versions v ON v.id = r.version_id
		WHERE r.status <> 'ok' ORDER BY m.id LIMIT 300`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var mid, rid, files int64
		var title, code, vname, label, status, reason string
		if err := rows.Scan(&mid, &title, &code, &vname, &rid, &label, &status, &reason, &files); err != nil {
			continue
		}
		out = append(out, map[string]any{
			"movieId": mid, "title": title, "code": code, "version": vname, "resourceId": rid,
			"label": label, "status": status, "reason": reason, "files": files,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// GET /EmbyNext/Admin/Users
func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if _, ok := s.requireAdmin(w, r); !ok {
			return
		}
		users, err := s.db.ListUsers(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		out := make([]adminUser, 0, len(users))
		for _, u := range users {
			out = append(out, adminUser{ID: u.ID, Name: u.Name, IsAdmin: u.IsAdmin, CreatedAt: u.CreatedAt, LastLoginAt: u.LastLoginAt})
		}
		writeJSON(w, http.StatusOK, out)
	case http.MethodPost:
		auth, ok := s.requireAdmin(w, r)
		if !ok {
			return
		}
		var payload struct {
			Name     string `json:"Name"`
			Password string `json:"Password"`
			IsAdmin  bool   `json:"IsAdmin"`
		}
		if err := decodeJSONBody(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
			return
		}
		if strings.TrimSpace(payload.Name) == "" || payload.Password == "" {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "Name and Password are required")
			return
		}
		u, err := s.db.CreateUser(r.Context(), payload.Name, payload.Password, payload.IsAdmin)
		if err != nil {
			if errors.Is(err, store.ErrUserExists) {
				writeError(w, http.StatusConflict, "UserExists", "user already exists")
				return
			}
			writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
			return
		}
		_ = auth
		writeJSON(w, http.StatusOK, adminUser{ID: u.ID, Name: u.Name, IsAdmin: u.IsAdmin, CreatedAt: u.CreatedAt})
	default:
		writeError(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "unsupported method")
	}
}

// DELETE /EmbyNext/Admin/Users/{id} and POST /EmbyNext/Admin/Users/{id}/Password
func (s *Server) handleAdminUserAction(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	uid, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeNotFound(w, "user not found")
		return
	}
	if strings.HasSuffix(r.URL.Path, "/Password") {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "use POST")
			return
		}
		var payload struct {
			Password string `json:"Password"`
		}
		if err := decodeJSONBody(r, &payload); err != nil || payload.Password == "" {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "Password is required")
			return
		}
		if err := s.db.UpdatePassword(r.Context(), uid, payload.Password); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeNotFound(w, "user not found")
				return
			}
			writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
			return
		}
		s.hub.disconnect(uid, "")
		writeEmpty(w, http.StatusNoContent)
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "use DELETE")
		return
	}
	if uid == auth.User.ID {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "cannot delete the current user")
		return
	}
	if err := s.db.DeleteUser(r.Context(), uid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	s.hub.disconnect(uid, "")
	writeEmpty(w, http.StatusNoContent)
}

// POST /EmbyNext/Admin/Cache/Clear
func (s *Server) handleAdminCacheClear(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	if err := s.img.Clear(); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeEmpty(w, http.StatusNoContent)
}

// handleNotImplemented records missing playback features explicitly instead of
// returning fake success.
func (s *Server) handleNotImplemented(w http.ResponseWriter, r *http.Request) {
	s.recordMiss(r, http.StatusNotImplemented, pathTemplate(r.URL.Path))
	writeError(w, http.StatusNotImplemented, "NotImplemented", "this endpoint is not implemented in the index-only phase")
}

// handleUnmatched records and rejects unknown API routes.
func (s *Server) handleUnmatched(w http.ResponseWriter, r *http.Request) {
	s.recordMiss(r, http.StatusNotFound, pathTemplate(r.URL.Path))
	writeError(w, http.StatusNotFound, "NotFound", "endpoint not found")
}

// helper used by tests/admin to summarize JSON bodies safely
func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
