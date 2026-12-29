package emby

import (
	"errors"
	"net/http"

	"github.com/knifezred/emby-next/internal/store"
)

func userDataDto(ud store.UserData) UserItemDataDto {
	dto := UserItemDataDto{
		PlaybackPositionTicks: ud.Position,
		PlayCount:             ud.PlayCount,
		IsFavorite:            ud.Favorite,
		Played:                ud.Played,
	}
	if ud.Position > 0 {
		dto.PlayedPercentage = 0
	}
	if ud.LastPlayed != "" {
		dto.LastPlayedDate = embyTime(ud.LastPlayed)
	}
	return dto
}

func (s *Server) movieIDFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	itemID := r.PathValue("itemId")
	mid, ok := parseIDParam(itemID)
	if !ok {
		writeNotFound(w, "item not found")
		return 0, false
	}
	if _, err := s.getMovie(r.Context(), mid); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "item not found")
		} else {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		}
		return 0, false
	}
	return mid, true
}

func (s *Server) serveSetPlayed(w http.ResponseWriter, r *http.Request, uid int64, played bool) {
	mid, ok := s.movieIDFromPath(w, r)
	if !ok {
		return
	}
	ud, err := s.db.SetPlayed(r.Context(), uid, mid, played)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "item not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	s.notifyUserDataChanged(uid, mid, ud)
	writeJSON(w, http.StatusOK, userDataDto(ud))
}

// POST /Users/{userId}/PlayedItems/{itemId}
func (s *Server) handleMarkPlayed(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	s.serveSetPlayed(w, r, uid, true)
}

// DELETE /Users/{userId}/PlayedItems/{itemId}
func (s *Server) handleMarkUnplayed(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	s.serveSetPlayed(w, r, uid, false)
}

func (s *Server) serveSetFavorite(w http.ResponseWriter, r *http.Request, uid int64, favorite bool) {
	mid, ok := s.movieIDFromPath(w, r)
	if !ok {
		return
	}
	ud, err := s.db.SetFavorite(r.Context(), uid, mid, favorite)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "item not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	s.notifyUserDataChanged(uid, mid, ud)
	writeJSON(w, http.StatusOK, userDataDto(ud))
}

// POST /Users/{userId}/FavoriteItems/{itemId}
func (s *Server) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	s.serveSetFavorite(w, r, uid, true)
}

// DELETE /Users/{userId}/FavoriteItems/{itemId}
func (s *Server) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	s.serveSetFavorite(w, r, uid, false)
}

// POST /Users/{userId}/Items/{itemId}/UserData (extension used by Web for convenience)
func (s *Server) handleUpdateUserData(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	mid, ok := s.movieIDFromPath(w, r)
	if !ok {
		return
	}
	var payload struct {
		Played                *bool  `json:"Played"`
		Favorite              *bool  `json:"IsFavorite"`
		PlaybackPositionTicks *int64 `json:"PlaybackPositionTicks"`
	}
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	if payload.Played != nil {
		if _, err := s.db.SetPlayed(r.Context(), uid, mid, *payload.Played); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
	}
	if payload.Favorite != nil {
		if _, err := s.db.SetFavorite(r.Context(), uid, mid, *payload.Favorite); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
	}
	ud, err := s.db.GetUserData(r.Context(), uid, mid)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	s.notifyUserDataChanged(uid, mid, ud)
	writeJSON(w, http.StatusOK, userDataDto(ud))
}
