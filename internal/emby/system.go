package emby

import (
	"net/http"
	"runtime"
	"time"
)

const embyCompatVersion = "4.8.8.0"

// GET /System/Info/Public
func (s *Server) handleSystemInfoPublic(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"Id":                     s.serverID,
		"ServerId":               s.serverID,
		"ServerName":             s.displayServerName(),
		"Version":                embyCompatVersion,
		"VersionNumber":          embyCompatVersion,
		"ServerVersion":          embyCompatVersion,
		"OperatingSystem":        runtime.GOOS,
		"LocalAddress":           s.publicBaseURL(r),
		"StartupWizardCompleted": true,
		"HasUpdateAvailable":     false,
		"ProductName":            "Emby Server",
		"SupportsAutoRun":        false,
	})
}

// GET /System/Info
func (s *Server) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	arch := runtime.GOARCH
	if arch == "amd64" {
		arch = "x64"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"Id":                        s.serverID,
		"ServerId":                  s.serverID,
		"ServerName":                s.displayServerName(),
		"Version":                   embyCompatVersion,
		"VersionNumber":             embyCompatVersion,
		"ServerVersion":             embyCompatVersion,
		"OperatingSystem":           runtime.GOOS,
		"Architecture":              arch,
		"SystemUpdateLevel":         "Release",
		"HasPendingRestart":         false,
		"IsShuttingDown":            false,
		"SupportsLibraryMonitor":    false,
		"WebSocketPortNumber":       0,
		"EnvironmentName":           "Production",
		"LocalAddress":              s.publicBaseURL(r),
		"StartupWizardCompleted":    true,
		"HasUpdateAvailable":        false,
		"CompletedInstallations":    []any{},
		"SupportsRemoteControl":     true,
		"CanSelfRestart":            false,
		"CanSelfUpdate":             false,
		"LibraryScanRunning":        s.sc.Running(),
		"SystemUpdateLevelCategory": 0,
		"ProductName":               "Emby Server",
		"StartupTime":               s.started.UTC().Format("2006-01-02T15:04:05.0000000Z"),
	})
}

// GET /System/Ping
func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Emby Server"))
}

// GET /Branding/Configuration
func (s *Server) handleBrandingConfiguration(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"LoginDisclaimer":         "",
		"CustomCss":               "",
		"SplashscreenEnabled":     false,
		"ServerName":              s.displayServerName(),
		"SupportsSplashscreen":    false,
		"SupportsCustomCss":       false,
		"SupportsLoginDisclaimer": false,
	})
}

// GET /System/Configuration (authenticated minimal view)
func (s *Server) handleSystemConfiguration(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ServerName":                         s.displayServerName(),
		"EnableUPnP":                         false,
		"EnableCaseSensitiveItemIds":         false,
		"PreferredMetadataLanguage":          "zh",
		"MetadataCountryCode":                "CN",
		"EnableFolderView":                   false,
		"EnableGroupingIntoCollections":      false,
		"EnableExternalContentInSuggestions": false,
		"EnableRemoteAccess":                 false,
		"LibraryScanRunning":                 s.sc.Running(),
	})
}

func (s *Server) publicBaseURL(r *http.Request) string {
	if s.cfg.BaseURL != "" {
		return s.cfg.BaseURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = p
	}
	host := r.Host
	if h := r.Header.Get("X-Forwarded-Host"); h != "" {
		host = h
	}
	if host == "" {
		host = "localhost:" + s.cfg.Addr
	}
	return scheme + "://" + host
}

// ServerTime returns the current server time in Emby format (used by admin).
func ServerTime() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.0000000Z")
}
