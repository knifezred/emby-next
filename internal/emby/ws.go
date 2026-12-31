package emby

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/knifezred/emby-next/internal/store"
)

type wsHub struct {
	mu      sync.Mutex
	clients map[*wsClient]struct{}
	log     *slog.Logger
}

type wsClient struct {
	conn   *websocket.Conn
	send   chan []byte
	userID int64
	token  string
}

func newWSHub(log *slog.Logger) *wsHub {
	return &wsHub{clients: map[*wsClient]struct{}{}, log: log}
}

func (h *wsHub) add(c *wsClient) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *wsHub) remove(c *wsClient) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
	h.mu.Unlock()
}

// A zero recipient is reserved for library-wide changes.
func (h *wsHub) broadcast(recipient int64, msg any) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if recipient != 0 && c.userID != recipient {
			continue
		}
		select {
		case c.send <- data:
		default:
			// Slow client: drop the message instead of blocking the server.
		}
	}
}

// Closing the socket unblocks the read loop, the sole owner of removal
// and channel close. Do not close send concurrently with KeepAlive.
func (h *wsHub) disconnect(userID int64, token string) {
	h.mu.Lock()
	var sockets []*websocket.Conn
	for c := range h.clients {
		if c.userID == userID && (token == "" || c.token == token) {
			sockets = append(sockets, c.conn)
		}
	}
	h.mu.Unlock()
	for _, conn := range sockets {
		_ = conn.Close()
	}
}

func (h *wsHub) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

func (s *Server) notifyUserDataChanged(uid, movieID int64, ud store.UserData) {
	s.hub.broadcast(uid, map[string]any{
		"MessageType": "UserDataChanged",
		"Data": map[string]any{
			"UserId": strconv.FormatInt(uid, 10),
			"UserDataList": []map[string]any{{
				"ItemId":                strconv.FormatInt(movieID, 10),
				"IsFavorite":            ud.Favorite,
				"Played":                ud.Played,
				"PlayCount":             ud.PlayCount,
				"PlaybackPositionTicks": ud.Position,
			}},
		},
	})
}

func (s *Server) notifyLibraryChanged() {
	s.invalidateDataCaches()
	s.hub.broadcast(0, map[string]any{
		"MessageType": "LibraryChanged",
		"Data": map[string]any{
			"ItemsAdded":         []string{},
			"ItemsRemoved":       []string{},
			"ItemsUpdated":       []string{},
			"FoldersAddedTo":     []string{},
			"FoldersRemovedFrom": []string{},
		},
	})
}

var wsUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Native Emby clients send no Origin header; browsers must be same-host.
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		if err != nil {
			return false
		}
		return strings.EqualFold(u.Host, r.Host)
	},
}

// handleWebSocket accepts /embywebsocket connections requiring a valid token
// via api_key, X-Emby-Token or X-Emby-Authorization.
func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	token, _ := tokenFromRequest(r)
	if token == "" {
		writeUnauthorized(w, "token required for websocket")
		return
	}
	sess, _, err := s.db.ValidateToken(r.Context(), token)
	if err != nil {
		writeUnauthorized(w, "invalid token")
		return
	}
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		s.log.Warn("websocket upgrade failed", "error", err)
		return
	}
	client := &wsClient{conn: conn, send: make(chan []byte, 32), userID: sess.UserID, token: token}
	s.hub.add(client)
	go s.wsWriteLoop(client)
	s.wsReadLoop(client)
}

func (s *Server) wsReadLoop(c *wsClient) {
	defer func() {
		s.hub.remove(c)
		_ = c.conn.Close()
	}()
	_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return nil
	})
	for {
		_, msg, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		_ = c.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		text := string(msg)
		// Emby clients send "KeepAlive" periodically; answer in kind.
		if len(msg) > 0 && (text == "KeepAlive" || containsKeepAlive(msg)) {
			select {
			case c.send <- []byte("KeepAlive"):
			default:
			}
		}
	}
}

func (s *Server) wsWriteLoop(c *wsClient) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	defer c.conn.Close()
	for {
		var msg []byte
		kind := websocket.TextMessage
		select {
		case data, ok := <-c.send:
			if !ok {
				return
			}
			msg = data
		case <-ticker.C:
			kind = websocket.PingMessage
		}
		// CLI password changes and expiry can invalidate a connection without
		// going through the HTTP handlers. Check before delivering queued data.
		if !s.db.TokenActive(context.Background(), c.token, c.userID) {
			return
		}
		_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := c.conn.WriteMessage(kind, msg); err != nil {
			return
		}
	}
}

func containsKeepAlive(msg []byte) bool {
	for i := 0; i+9 <= len(msg); i++ {
		if string(msg[i:i+9]) == "KeepAlive" {
			return true
		}
	}
	return false
}
