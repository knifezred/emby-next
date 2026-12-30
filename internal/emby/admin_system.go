package emby

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	settingServerName              = "server_name"
	settingImageCacheLimitMB       = "image_cache_limit_mb"
	settingScanOnStart             = "scan_on_start"
	minImageCacheLimitMB     int64 = 8
	maxImageCacheLimitMB     int64 = 16384
)

// applyStoredRuntimeSettings loads persisted settings that override startup
// configuration (server name, image cache limit). Invalid stored values are
// ignored so a bad row can never prevent startup.
func (s *Server) applyStoredRuntimeSettings(ctx context.Context) {
	if v, err := s.db.Setting(ctx, settingServerName); err == nil {
		if name := strings.TrimSpace(v); name != "" {
			s.serverName.Store(name)
		}
	}
	if v, err := s.db.Setting(ctx, settingImageCacheLimitMB); err == nil {
		if mb, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil && mb >= minImageCacheLimitMB && mb <= maxImageCacheLimitMB && s.img != nil {
			s.img.SetLimit(mb << 20)
		}
	}
}

func (s *Server) displayServerName() string {
	if v, ok := s.serverName.Load().(string); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return s.cfg.ServerName
}

func (s *Server) effectiveScanOnStart(ctx context.Context) bool {
	if v, err := s.db.Setting(ctx, settingScanOnStart); err == nil && v != "" {
		return v == "1"
	}
	return os.Getenv("EMBYNEXT_SCAN_ON_START") == "1"
}

// ---- Settings ----

type adminSystemSummary struct {
	ServerID               string `json:"serverId"`
	Version                string `json:"version"`
	Address                string `json:"address"`
	DataDir                string `json:"dataDir"`
	LogLevel               string `json:"logLevel"`
	ImageCacheLimitBytes   int64  `json:"imageCacheLimitBytes"`
	ImageCacheMaxDimension int    `json:"imageCacheMaxDimension"`
	MemLimitBytes          int64  `json:"memLimitBytes"`
	ScanBatchSize          int    `json:"scanBatchSize"`
	LibraryCount           int    `json:"libraryCount"`
}

type adminSettingsResponse struct {
	ServerName        string             `json:"serverName"`
	ImageCacheLimitMB int64              `json:"imageCacheLimitMB"`
	ScanOnStart       bool               `json:"scanOnStart"`
	Editable          []string           `json:"editable"`
	System            adminSystemSummary `json:"system"`
}

func (s *Server) buildSettingsResponse(ctx context.Context) (adminSettingsResponse, error) {
	limitBytes := s.cfg.ImageCacheBytes
	if s.img != nil {
		_, _, limitBytes = s.img.Stats()
	}
	var libs int
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM libraries").Scan(&libs); err != nil {
		return adminSettingsResponse{}, err
	}
	mb := limitBytes >> 20
	if mb <= 0 && limitBytes > 0 {
		mb = 1
	}
	return adminSettingsResponse{
		ServerName:        s.displayServerName(),
		ImageCacheLimitMB: mb,
		ScanOnStart:       s.effectiveScanOnStart(ctx),
		Editable:          []string{"serverName", "imageCacheLimitMB", "scanOnStart"},
		System: adminSystemSummary{
			ServerID:               s.serverID,
			Version:                embyCompatVersion,
			Address:                s.cfg.Addr,
			DataDir:                s.cfg.DataDir,
			LogLevel:               s.cfg.LogLevel,
			ImageCacheLimitBytes:   limitBytes,
			ImageCacheMaxDimension: s.cfg.ImageMaxDimension,
			MemLimitBytes:          s.cfg.MemLimitBytes,
			ScanBatchSize:          s.cfg.ScanBatchSize,
			LibraryCount:           libs,
		},
	}, nil
}

// GET /EmbyNext/Admin/Settings
func (s *Server) handleAdminSettingsGet(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	resp, err := s.buildSettingsResponse(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// PUT /EmbyNext/Admin/Settings
func (s *Server) handleAdminSettingsPut(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var payload struct {
		ServerName        *string `json:"serverName"`
		ImageCacheLimitMB *int64  `json:"imageCacheLimitMB"`
		ScanOnStart       *bool   `json:"scanOnStart"`
	}
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	if payload.ServerName == nil && payload.ImageCacheLimitMB == nil && payload.ScanOnStart == nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "no fields to update")
		return
	}
	ctx := r.Context()
	var newName string
	if payload.ServerName != nil {
		newName = strings.TrimSpace(*payload.ServerName)
		if newName == "" {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "serverName cannot be empty")
			return
		}
		if utf8.RuneCountInString(newName) > 80 {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "serverName is too long (max 80 characters)")
			return
		}
	}
	if payload.ImageCacheLimitMB != nil {
		if *payload.ImageCacheLimitMB < minImageCacheLimitMB || *payload.ImageCacheLimitMB > maxImageCacheLimitMB {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "imageCacheLimitMB must be between 8 and 16384")
			return
		}
	}
	if payload.ServerName != nil {
		if err := s.db.SetSetting(ctx, settingServerName, newName); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		s.serverName.Store(newName)
	}
	if payload.ImageCacheLimitMB != nil {
		if err := s.db.SetSetting(ctx, settingImageCacheLimitMB, strconv.FormatInt(*payload.ImageCacheLimitMB, 10)); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		if s.img != nil {
			s.img.SetLimit(*payload.ImageCacheLimitMB << 20)
		}
	}
	if payload.ScanOnStart != nil {
		val := "0"
		if *payload.ScanOnStart {
			val = "1"
		}
		if err := s.db.SetSetting(ctx, settingScanOnStart, val); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
	}
	resp, err := s.buildSettingsResponse(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// ---- Storage ----

type storageDiskInfo struct {
	TotalBytes uint64 `json:"totalBytes"`
	FreeBytes  uint64 `json:"freeBytes"`
	UsedBytes  uint64 `json:"usedBytes"`
	Error      string `json:"error,omitempty"`
}

type storageLibrary struct {
	ID               int64            `json:"id"`
	Name             string           `json:"name"`
	Path             string           `json:"path"`
	Type             string           `json:"type"`
	Exists           bool             `json:"exists"`
	Movies           int64            `json:"movies"`
	Versions         int64            `json:"versions"`
	Resources        int64            `json:"resources"`
	Files            int64            `json:"files"`
	IndexedFileBytes int64            `json:"indexedFileBytes"`
	Disk             *storageDiskInfo `json:"disk,omitempty"`
}

type storageCache struct {
	Dir        string `json:"dir"`
	Files      int    `json:"files"`
	Bytes      int64  `json:"bytes"`
	LimitBytes int64  `json:"limitBytes"`
}

type storageDatabase struct {
	Path     string `json:"path"`
	Bytes    int64  `json:"bytes"`
	WALBytes int64  `json:"walBytes"`
	SHMBytes int64  `json:"shmBytes"`
}

type storageLogs struct {
	Dir   string `json:"dir"`
	Files int    `json:"files"`
	Bytes int64  `json:"bytes"`
}

type storageTotals struct {
	Movies           int64 `json:"movies"`
	Versions         int64 `json:"versions"`
	Resources        int64 `json:"resources"`
	Files            int64 `json:"files"`
	IndexedFileBytes int64 `json:"indexedFileBytes"`
}

type storageResponse struct {
	Time      string           `json:"time"`
	Libraries []storageLibrary `json:"libraries"`
	Cache     storageCache     `json:"cache"`
	Database  storageDatabase  `json:"database"`
	Logs      storageLogs      `json:"logs"`
	Totals    storageTotals    `json:"totals"`
}

func fileSizeOrZero(path string) int64 {
	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		return st.Size()
	}
	return 0
}

// GET /EmbyNext/Admin/Storage
func (s *Server) handleAdminStorage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	ctx := r.Context()
	resp := storageResponse{
		Time:      ServerTime(),
		Libraries: []storageLibrary{},
		Database: storageDatabase{
			Path:     s.cfg.DBPath,
			Bytes:    fileSizeOrZero(s.cfg.DBPath),
			WALBytes: fileSizeOrZero(s.cfg.DBPath + "-wal"),
			SHMBytes: fileSizeOrZero(s.cfg.DBPath + "-shm"),
		},
		Logs: storageLogs{Dir: s.cfg.LogDir},
	}
	// Cache.
	if s.img != nil {
		files, bytes, limit := s.img.Stats()
		resp.Cache = storageCache{Dir: s.img.Dir(), Files: files, Bytes: bytes, LimitBytes: limit}
	} else {
		resp.Cache = storageCache{Dir: filepath.Join(s.cfg.CacheDir, "images"), LimitBytes: s.cfg.ImageCacheBytes}
	}
	// Log directory summary.
	if entries, err := os.ReadDir(s.cfg.LogDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			resp.Logs.Files++
			if info, err := e.Info(); err == nil {
				resp.Logs.Bytes += info.Size()
			}
		}
	}
	// Per-library index footprint + filesystem capacity.
	rows, err := s.db.Query(ctx, `SELECT l.id, l.name, l.path, l.type,
		(SELECT COUNT(*) FROM movies m WHERE m.library_id = l.id),
		(SELECT COUNT(*) FROM versions v JOIN movies m ON m.id = v.movie_id WHERE m.library_id = l.id),
		(SELECT COUNT(*) FROM resources r JOIN movies m ON m.id = r.movie_id WHERE m.library_id = l.id),
		(SELECT COUNT(*) FROM media_files f JOIN resources r ON r.id = f.resource_id JOIN movies m ON m.id = r.movie_id WHERE m.library_id = l.id),
		(SELECT COALESCE(SUM(f.size_bytes), 0) FROM media_files f JOIN resources r ON r.id = f.resource_id JOIN movies m ON m.id = r.movie_id WHERE m.library_id = l.id)
		FROM libraries l ORDER BY l.id`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer rows.Close()
	for rows.Next() {
		var lib storageLibrary
		if err := rows.Scan(&lib.ID, &lib.Name, &lib.Path, &lib.Type, &lib.Movies, &lib.Versions, &lib.Resources, &lib.Files, &lib.IndexedFileBytes); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		if info, err := os.Stat(lib.Path); err == nil && info.IsDir() {
			lib.Exists = true
			total, free, derr := diskUsage(lib.Path)
			disk := &storageDiskInfo{TotalBytes: total, FreeBytes: free}
			if derr != nil {
				disk.Error = derr.Error()
			} else if total >= free {
				disk.UsedBytes = total - free
			}
			lib.Disk = disk
		}
		resp.Libraries = append(resp.Libraries, lib)
		resp.Totals.Movies += lib.Movies
		resp.Totals.Versions += lib.Versions
		resp.Totals.Resources += lib.Resources
		resp.Totals.Files += lib.Files
		resp.Totals.IndexedFileBytes += lib.IndexedFileBytes
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

// ---- Logs ----

type adminLogsResponse struct {
	Path         string   `json:"path"`
	SizeBytes    int64    `json:"sizeBytes"`
	ScannedBytes int64    `json:"scannedBytes"`
	Truncated    bool     `json:"truncated"`
	Tail         int      `json:"tail"`
	Level        string   `json:"level,omitempty"`
	Query        string   `json:"query,omitempty"`
	Matched      int      `json:"matched"`
	Lines        []string `json:"lines"`
}

const maxLogReadBytes = 2 << 20

// GET /EmbyNext/Admin/Logs?tail=300&level=error&q=scan
func (s *Server) handleAdminLogs(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	q := r.URL.Query()
	tail := 300
	if v, err := strconv.Atoi(strings.TrimSpace(q.Get("tail"))); err == nil && v > 0 {
		tail = v
	}
	if tail > 2000 {
		tail = 2000
	}
	level := strings.ToLower(strings.TrimSpace(q.Get("level")))
	if level == "warning" {
		level = "warn"
	}
	switch level {
	case "", "debug", "info", "warn", "error":
	default:
		writeError(w, http.StatusBadRequest, "InvalidRequest", "level must be debug, info, warn or error")
		return
	}
	query := strings.TrimSpace(q.Get("q"))
	if utf8.RuneCountInString(query) > 200 {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "q is too long (max 200 characters)")
		return
	}
	path := filepath.Join(s.cfg.LogDir, "emby-next.log")
	resp := adminLogsResponse{
		Path:  path,
		Tail:  tail,
		Level: level,
		Query: query,
		Lines: []string{},
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusOK, resp)
			return
		}
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	resp.SizeBytes = info.Size()
	offset := int64(0)
	if info.Size() > maxLogReadBytes {
		offset = info.Size() - maxLogReadBytes
		resp.Truncated = true
	}
	if offset > 0 {
		if _, err := f.Seek(offset, io.SeekStart); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, maxLogReadBytes))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	resp.ScannedBytes = int64(len(data))
	text := string(data)
	if offset > 0 {
		// Drop the partial first line after seeking into the middle of the file.
		if idx := strings.IndexByte(text, '\n'); idx >= 0 {
			text = text[idx+1:]
		} else {
			text = ""
		}
	}
	needleLevel := ""
	if level != "" {
		needleLevel = "level=" + strings.ToUpper(level)
	}
	needleQuery := strings.ToLower(query)
	lines := []string{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if needleLevel != "" && !strings.Contains(line, needleLevel) {
			continue
		}
		if needleQuery != "" && !strings.Contains(strings.ToLower(line), needleQuery) {
			continue
		}
		lines = append(lines, line)
	}
	resp.Matched = len(lines)
	if len(lines) > tail {
		lines = lines[len(lines)-tail:]
	}
	if lines == nil {
		lines = []string{}
	}
	resp.Lines = lines
	writeJSON(w, http.StatusOK, resp)
}
