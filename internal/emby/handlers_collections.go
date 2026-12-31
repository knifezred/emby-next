package emby

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/knifezred/emby-next/internal/store"
)

// decodeJSONBody decodes a small JSON request body.
func decodeJSONBody(r *http.Request, v any) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	return json.Unmarshal(body, v)
}

// collectionIDFromPath parses the {collectionId} path value.
func (s *Server) collectionIDFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.PathValue("collectionId")
	id, ok := parseCollectionItemID(raw)
	if !ok {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 && n < collectionIDBase {
			// Accept raw SQLite collection ids for convenience.
			id = n
			ok = true
		}
	}
	if !ok {
		writeNotFound(w, "collection not found")
		return 0, false
	}
	return id, true
}

func (s *Server) boxSetDTOByID(r *http.Request, w http.ResponseWriter, cid int64) {
	dto, err := scanBoxSet(s.db.QueryRow(r.Context(), `SELECT c.id, c.name, c.created_at, c.updated_at,
		(SELECT COUNT(*) FROM collection_items ci WHERE ci.collection_id = c.id) FROM collections c WHERE c.id = ?`, cid), s.serverID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "collection not found")
		} else if err.Error() == "sql: no rows in result set" {
			writeNotFound(w, "collection not found")
		} else {
			s.writeInternalError(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, dto)
}

// nameFromRequest extracts "Name" from query, form body or JSON body.
func nameFromRequest(r *http.Request) string {
	q := r.URL.Query()
	if v := strings.TrimSpace(q.Get("Name")); v != "" {
		return v
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		var payload struct {
			Name string `json:"Name"`
		}
		if json.Unmarshal(body, &payload) == nil && strings.TrimSpace(payload.Name) != "" {
			return strings.TrimSpace(payload.Name)
		}
	}
	if vals, err := url.ParseQuery(trimmed); err == nil {
		if v := strings.TrimSpace(vals.Get("Name")); v != "" {
			return v
		}
	}
	return ""
}

// idsFromRequest extracts "Ids" (comma separated) from query, form or JSON.
func idsFromRequest(r *http.Request) []string {
	q := r.URL.Query()
	if v := strings.TrimSpace(q.Get("Ids")); v != "" {
		return splitCSV(v)
	}
	if v := strings.TrimSpace(q.Get("ids")); v != "" {
		return splitCSV(v)
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		var payload struct {
			Ids []json.RawMessage `json:"Ids"`
		}
		if json.Unmarshal(body, &payload) == nil {
			var out []string
			for _, raw := range payload.Ids {
				var s string
				if json.Unmarshal(raw, &s) == nil {
					out = append(out, strings.TrimSpace(s))
				} else {
					out = append(out, strings.TrimSpace(string(raw)))
				}
			}
			return out
		}
	} else if startsJSONArray(trimmed) {
		var arr []json.RawMessage
		if json.Unmarshal(body, &arr) == nil {
			var out []string
			for _, raw := range arr {
				var s string
				if json.Unmarshal(raw, &s) == nil {
					out = append(out, strings.TrimSpace(s))
				} else {
					out = append(out, strings.TrimSpace(string(raw)))
				}
			}
			return out
		}
	} else if vals, err := url.ParseQuery(trimmed); err == nil {
		if v := strings.TrimSpace(vals.Get("Ids")); v != "" {
			return splitCSV(v)
		}
	}
	return nil
}

func startsJSONArray(s string) bool { return strings.HasPrefix(s, "[") }

func parseMovieIDs(raw []string) []int64 {
	var out []int64
	seen := map[int64]bool{}
	for _, s := range raw {
		n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err != nil || n <= 0 || n >= collectionIDBase {
			continue
		}
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

// GET /Collections and GET /BoxSets
func (s *Server) handleListCollections(w http.ResponseWriter, r *http.Request) {
	uid, auth, ok := s.effectiveUser(w, r)
	if !ok {
		return
	}
	iq := parseItemQuery(r, s.cfg.DefaultLimit, s.cfg.MaxLimit, auth.User.IsAdmin)
	iq.UserID = uid
	s.serveBoxSets(w, r, uid, iq)
}

// canManageCollection enforces that collections are curated by their creator
// or an administrator. Creating collections stays open to all signed-in users.
func (s *Server) canManageCollection(w http.ResponseWriter, r *http.Request, auth *authContext, cid int64) bool {
	c, err := s.db.GetCollection(r.Context(), cid)
	if err != nil {
		writeNotFound(w, "collection not found")
		return false
	}
	if auth == nil || auth.User.IsAdmin || c.CreatedBy == auth.User.ID {
		return true
	}
	writeForbidden(w, "only the collection owner or an administrator can modify this collection")
	return false
}

// POST /Collections?Name=...
func (s *Server) handleCreateCollection(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	name := nameFromRequest(r)
	if name == "" {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "collection name is required")
		return
	}
	c, err := s.db.CreateCollection(r.Context(), name, auth.User.ID)
	if err != nil {
		if errors.Is(err, store.ErrCollectionExists) {
			writeError(w, http.StatusConflict, "CollectionExists", "a collection with this name already exists")
			return
		}
		s.writeInternalError(w, r, err)
		return
	}
	s.notifyLibraryChanged()
	s.boxSetDTOByID(r, w, c.ID)
}

// POST /Collections/{collectionId} (rename)
func (s *Server) handleRenameCollection(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	cid, ok := s.collectionIDFromPath(w, r)
	if !ok {
		return
	}
	if !s.canManageCollection(w, r, auth, cid) {
		return
	}
	name := nameFromRequest(r)
	if name == "" {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "collection name is required")
		return
	}
	_, err := s.db.RenameCollection(r.Context(), cid, name)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeNotFound(w, "collection not found")
		case errors.Is(err, store.ErrCollectionExists):
			writeError(w, http.StatusConflict, "CollectionExists", "a collection with this name already exists")
		default:
			s.writeInternalError(w, r, err)
		}
		return
	}
	s.notifyLibraryChanged()
	s.boxSetDTOByID(r, w, cid)
}

// POST /Collections/{collectionId}/Items?Ids=1,2
func (s *Server) handleAddCollectionItems(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	cid, ok := s.collectionIDFromPath(w, r)
	if !ok {
		return
	}
	if !s.canManageCollection(w, r, auth, cid) {
		return
	}
	movieIDs := parseMovieIDs(idsFromRequest(r))
	if len(movieIDs) == 0 {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "Ids must contain at least one movie id")
		return
	}
	if _, err := s.db.AddCollectionItems(r.Context(), cid, movieIDs); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "collection not found")
			return
		}
		s.writeInternalError(w, r, err)
		return
	}
	s.notifyLibraryChanged()
	writeEmpty(w, http.StatusNoContent)
}

// DELETE /Collections/{collectionId}/Items?Ids=1,2
func (s *Server) handleRemoveCollectionItems(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	cid, ok := s.collectionIDFromPath(w, r)
	if !ok {
		return
	}
	if !s.canManageCollection(w, r, auth, cid) {
		return
	}
	movieIDs := parseMovieIDs(idsFromRequest(r))
	if len(movieIDs) == 0 {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "Ids must contain at least one movie id")
		return
	}
	if _, err := s.db.RemoveCollectionItems(r.Context(), cid, movieIDs); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "collection not found")
			return
		}
		s.writeInternalError(w, r, err)
		return
	}
	s.notifyLibraryChanged()
	writeEmpty(w, http.StatusNoContent)
}

// DELETE /Collections/{collectionId}
func (s *Server) handleDeleteCollection(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	cid, ok := s.collectionIDFromPath(w, r)
	if !ok {
		return
	}
	if !s.canManageCollection(w, r, auth, cid) {
		return
	}
	if err := s.db.DeleteCollection(r.Context(), cid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "collection not found")
			return
		}
		s.writeInternalError(w, r, err)
		return
	}
	s.notifyLibraryChanged()
	writeEmpty(w, http.StatusNoContent)
}

// GET /Collections/{collectionId}/Items
func (s *Server) handleCollectionItems(w http.ResponseWriter, r *http.Request) {
	uid, auth, ok := s.effectiveUser(w, r)
	if !ok {
		return
	}
	cid, ok := s.collectionIDFromPath(w, r)
	if !ok {
		return
	}
	if _, err := s.getCollection(r.Context(), cid); err != nil {
		writeNotFound(w, "collection not found")
		return
	}
	iq := parseItemQuery(r, s.cfg.DefaultLimit, s.cfg.MaxLimit, auth.User.IsAdmin)
	iq.UserID = uid
	params := movieParamsFromQuery(iq)
	params.collectionID = &cid
	s.serveMovieList(w, r, uid, params)
}
