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

func (s *Server) userDto(u store.User) UserDto {
	dto := UserDto{
		Name:                  u.Name,
		ServerId:              s.serverID,
		Id:                    strconv.FormatInt(u.ID, 10),
		HasPassword:           u.PasswordHash != "",
		HasConfiguredPassword: u.PasswordHash != "",
		DateCreated:           embyTime(u.CreatedAt),
		LastLoginDate:         embyTime(u.LastLoginAt),
		Policy: &UserPolicy{
			IsAdministrator:       u.IsAdmin,
			IsHidden:              false,
			IsDisabled:            false,
			EnableAllFolders:      true,
			EnabledFolders:        []string{},
			EnableRemoteAccess:    true,
			EnableDownload:        false,
			EnableLiveTvAccess:    false,
			EnableContentDeletion: false,
			BlockedTags:           []string{},
			AllowedTags:           []string{},
		},
	}
	return dto
}

func (s *Server) publicUserDto(u store.User) UserDto {
	return UserDto{
		Name:                  u.Name,
		ServerId:              s.serverID,
		Id:                    strconv.FormatInt(u.ID, 10),
		HasPassword:           u.PasswordHash != "",
		HasConfiguredPassword: u.PasswordHash != "",
		LastLoginDate:         embyTime(u.LastLoginAt),
	}
}

// GET /Users/Public
func (s *Server) handlePublicUsers(w http.ResponseWriter, r *http.Request) {
	if !s.publicLimiter.allow(clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "TooManyRequests", "too many requests")
		return
	}
	users, err := s.db.ListUsers(r.Context())
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	out := make([]UserDto, 0, len(users))
	for _, u := range users {
		out = append(out, s.publicUserDto(u))
	}
	writeJSON(w, http.StatusOK, out)
}

// GET /Users/Me
func (s *Server) handleUsersMe(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, s.userDto(auth.User))
}

// GET /Users/{userId}
func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	uid, ok := parseIDParam(r.PathValue("userId"))
	if !ok {
		writeNotFound(w, "user not found")
		return
	}
	if uid != auth.User.ID {
		if !auth.User.IsAdmin {
			writeForbidden(w, "cannot access another user")
			return
		}
		u, err := s.db.GetUserByID(r.Context(), uid)
		if err != nil {
			writeNotFound(w, "user not found")
			return
		}
		writeJSON(w, http.StatusOK, s.userDto(u))
		return
	}
	writeJSON(w, http.StatusOK, s.userDto(auth.User))
}

// POST /Users/AuthenticateByName
func (s *Server) handleAuthenticateByName(w http.ResponseWriter, r *http.Request) {
	username, password, ok := parseLoginPayload(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "username and password are required")
		return
	}
	ipKey := clientIP(r)
	userKey := strings.ToLower(strings.TrimSpace(username))
	if allowed, retry := s.loginIP.allow(ipKey); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds(retry)))
		writeError(w, http.StatusTooManyRequests, "TooManyRequests", "too many failed login attempts")
		return
	}
	if allowed, retry := s.loginUser.allow(userKey); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds(retry)))
		writeError(w, http.StatusTooManyRequests, "TooManyRequests", "too many failed login attempts")
		return
	}
	select {
	case s.bcryptSem <- struct{}{}:
	case <-r.Context().Done():
		return
	}
	user, err := s.db.Authenticate(r.Context(), username, password)
	<-s.bcryptSem
	if err != nil {
		if errors.Is(err, store.ErrInvalidCredentials) {
			s.loginIP.fail(ipKey)
			s.loginUser.fail(userKey)
			writeError(w, http.StatusUnauthorized, "InvalidCredentials", "Invalid username or password")
			return
		}
		s.writeInternalError(w, r, err)
		return
	}
	s.loginUser.reset(userKey)
	meta := clientMetaFromRequest(r)
	sess, err := s.db.CreateSession(r.Context(), user.ID, meta.DeviceID, meta.Device, meta.Client, meta.Version, s.cfg.TokenTTL())
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	ud := s.userDto(user)
	resp := AuthenticationResult{
		User:        ud,
		AccessToken: sess.Token,
		ServerId:    s.serverID,
		SessionInfo: SessionInfo{
			Id:                    sess.Token[:16],
			UserId:                ud.Id,
			UserName:              ud.Name,
			Client:                meta.Client,
			DeviceId:              meta.DeviceID,
			DeviceName:            meta.Device,
			ApplicationVersion:    meta.Version,
			ServerId:              s.serverID,
			LastActivityDate:      embyTime(user.LastLoginAt),
			DateCreated:           embyTime(sess.CreatedAt),
			SupportsRemoteControl: true,
		},
		AuthenticationInfo: AuthInfo{Username: user.Name, Password: "", UserId: ud.Id},
	}
	writeJSON(w, http.StatusOK, resp)
}

func parseLoginPayload(r *http.Request) (username, password string, ok bool) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "{") {
		var payload struct {
			Username string `json:"Username"`
			Pw       string `json:"Pw"`
			Password string `json:"Password"`
		}
		if err := json.Unmarshal(body, &payload); err == nil {
			username = strings.TrimSpace(payload.Username)
			password = payload.Pw
			if password == "" {
				password = payload.Password
			}
		}
	} else if strings.Contains(ct, "application/x-www-form-urlencoded") || strings.Contains(trimmed, "=") {
		if vals, err := url.ParseQuery(trimmed); err == nil {
			username = strings.TrimSpace(vals.Get("Username"))
			if username == "" {
				username = strings.TrimSpace(vals.Get("username"))
			}
			password = vals.Get("Pw")
			if password == "" {
				password = vals.Get("pw")
			}
			if password == "" {
				password = vals.Get("Password")
			}
		}
	}
	// Credentials in the URL query are intentionally not accepted: query
	// strings leak into browser history, proxy logs and referrers.
	if username == "" {
		return "", "", false
	}
	// Empty password is allowed to be attempted (will fail unless account has none).
	return username, password, true
}

// POST /Sessions/Logout
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	if err := s.db.RevokeToken(r.Context(), auth.Token); err != nil {
		if errors.Is(err, store.ErrInvalidToken) {
			writeUnauthorized(w, "token already revoked")
			return
		}
		s.writeInternalError(w, r, err)
		return
	}
	s.hub.disconnect(auth.User.ID, auth.Token)
	writeEmpty(w, http.StatusNoContent)
}

// GET /Sessions
func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return
	}
	// Return the caller's session (enough for clients that enumerate sessions).
	info := SessionInfo{
		Id:                    auth.Session.Token[:16],
		UserId:                strconv.FormatInt(auth.User.ID, 10),
		UserName:              auth.User.Name,
		Client:                auth.Client,
		DeviceId:              auth.DeviceID,
		DeviceName:            auth.DeviceName,
		ApplicationVersion:    auth.AppVersion,
		ServerId:              s.serverID,
		LastActivityDate:      embyTime(store.Now()),
		DateCreated:           embyTime(auth.Session.CreatedAt),
		SupportsRemoteControl: true,
	}
	writeJSON(w, http.StatusOK, []SessionInfo{info})
}

// POST /Sessions/Capabilities/Full and /Sessions/Capabilities
func (s *Server) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	// Drain body so keep-alive connections stay healthy.
	_, _ = io.Copy(io.Discard, io.LimitReader(r.Body, 64<<10))
	writeEmpty(w, http.StatusNoContent)
}
