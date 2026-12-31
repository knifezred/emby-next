// Package config holds EmbyNext runtime configuration.
package config

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// Library describes one read-only media library root.
type Library struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Type string `json:"type,omitempty"`
}

// Config is the fully resolved runtime configuration.
type Config struct {
	Addr              string
	DataDir           string
	CacheDir          string
	LogDir            string
	DBPath            string
	ServerName        string
	BaseURL           string
	Libraries         []Library
	MemLimitBytes     int64
	ImageCacheBytes   int64
	ImageMaxDimension int
	TokenTTLDays      int
	DefaultLimit      int
	MaxLimit          int
	ScanBatchSize     int
	AdminUser         string
	AdminPassword     string
	LogLevel          string
}

// Default returns configuration with production-safe defaults.
func Default() Config {
	return Config{
		Addr:              ":8097",
		DataDir:           "./data",
		ServerName:        "EmbyNext",
		MemLimitBytes:     256 << 20,
		ImageCacheBytes:   256 << 20,
		ImageMaxDimension: 480,
		TokenTTLDays:      365,
		DefaultLimit:      100,
		MaxLimit:          5000,
		ScanBatchSize:     300,
		LogLevel:          "info",
	}
}

// Parse resolves configuration from flags and environment variables.
// Precedence: flags > environment > config file > defaults.
func Parse(args []string, getenv func(string) string) (Config, error) {
	cfg := Default()
	if getenv == nil {
		getenv = os.Getenv
	}

	// Config file (JSON) can provide libraries without a long flag list.
	var configFile string
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "-config=") {
			configFile = strings.TrimPrefix(args[i], "-config=")
		} else if args[i] == "-config" && i+1 < len(args) {
			configFile = args[i+1]
		}
	}
	if configFile == "" {
		configFile = getenv("EMBYNEXT_CONFIG")
	}
	if configFile != "" {
		data, err := os.ReadFile(configFile)
		if err != nil {
			return cfg, fmt.Errorf("read config %s: %w", configFile, err)
		}
		var fileCfg Config
		if err := json.Unmarshal(data, &fileCfg); err != nil {
			return cfg, fmt.Errorf("parse config %s: %w", configFile, err)
		}
		merge(&cfg, fileCfg)
	}

	fs := flag.NewFlagSet("emby-next", flag.ContinueOnError)
	var libFlags multiFlag
	fs.StringVar(&cfg.Addr, "addr", envOr(getenv, "EMBYNEXT_ADDR", cfg.Addr), "listen address, e.g. :8097")
	fs.StringVar(&cfg.DataDir, "data", envOr(getenv, "EMBYNEXT_DATA_DIR", cfg.DataDir), "data directory for SQLite, cache and logs")
	fs.StringVar(&cfg.ServerName, "server-name", envOr(getenv, "EMBYNEXT_SERVER_NAME", cfg.ServerName), "server display name")
	fs.StringVar(&cfg.BaseURL, "base-url", envOr(getenv, "EMBYNEXT_BASE_URL", cfg.BaseURL), "public base URL used in image links (optional)")
	fs.StringVar(&cfg.LogLevel, "log-level", envOr(getenv, "EMBYNEXT_LOG_LEVEL", cfg.LogLevel), "log level: debug|info|warn|error")
	fs.Int64Var(&cfg.MemLimitBytes, "mem-limit-mb", int64(envInt(getenv, "EMBYNEXT_MEM_LIMIT_MB", int(cfg.MemLimitBytes>>20))), "Go soft memory limit (MiB, 0 disables)")
	imageCacheMB := int64(envInt(getenv, "EMBYNEXT_IMAGE_CACHE_MB", int(cfg.ImageCacheBytes>>20)))
	fs.Int64Var(&imageCacheMB, "image-cache-mb", imageCacheMB, "image disk cache limit (MiB)")
	fs.IntVar(&cfg.ImageMaxDimension, "image-max-dim", envInt(getenv, "EMBYNEXT_IMAGE_MAX_DIM", cfg.ImageMaxDimension), "max cached thumbnail edge in pixels")
	fs.IntVar(&cfg.ScanBatchSize, "scan-batch", envInt(getenv, "EMBYNEXT_SCAN_BATCH", cfg.ScanBatchSize), "scan write batch size")
	fs.StringVar(&cfg.AdminUser, "admin-user", getenv("EMBYNEXT_ADMIN_USER"), "bootstrap admin username (created on first start if missing)")
	fs.StringVar(&cfg.AdminPassword, "admin-password", getenv("EMBYNEXT_ADMIN_PASSWORD"), "bootstrap admin password")
	fs.Var(&libFlags, "library", "library as name=path (repeatable, overrides config libraries)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if cfg.MemLimitBytes > 0 {
		// Flag/env express the limit in MiB; convert to bytes.
		cfg.MemLimitBytes = cfg.MemLimitBytes << 20
	}
	cfg.ImageCacheBytes = imageCacheMB << 20
	if len(libFlags) > 0 {
		// -library overrides libraries from config file only when explicitly given.
		fromFlag, err := parseLibraries(libFlags)
		if err != nil {
			return cfg, err
		}
		cfg.Libraries = fromFlag
	}
	if len(cfg.Libraries) == 0 {
		if envLibs := getenv("EMBYNEXT_LIBRARIES"); envLibs != "" {
			for _, part := range strings.Split(envLibs, ",") {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				if idx := strings.Index(part, "="); idx > 0 {
					cfg.Libraries = append(cfg.Libraries, Library{Name: strings.TrimSpace(part[:idx]), Path: strings.TrimSpace(part[idx+1:]), Type: "movies"})
				}
			}
		}
	}
	cfg.DataDir = cleanPath(cfg.DataDir)
	cfg.CacheDir = filepath.Join(cfg.DataDir, "cache")
	cfg.LogDir = filepath.Join(cfg.DataDir, "logs")
	cfg.DBPath = filepath.Join(cfg.DataDir, "emby-next.db")
	for i := range cfg.Libraries {
		cfg.Libraries[i].Path = cleanPath(cfg.Libraries[i].Path)
		if cfg.Libraries[i].Type == "" {
			cfg.Libraries[i].Type = "movies"
		}
		if cfg.Libraries[i].Name == "" {
			return cfg, fmt.Errorf("library with path %q has empty name", cfg.Libraries[i].Path)
		}
		if cfg.Libraries[i].Path == "" {
			return cfg, fmt.Errorf("library %q has empty path", cfg.Libraries[i].Name)
		}
	}
	if cfg.TokenTTLDays <= 0 {
		cfg.TokenTTLDays = 365
	}
	if cfg.DefaultLimit <= 0 {
		cfg.DefaultLimit = 100
	}
	if cfg.MaxLimit < cfg.DefaultLimit {
		cfg.MaxLimit = 5000
	}
	if cfg.ScanBatchSize <= 0 {
		cfg.ScanBatchSize = 300
	}
	if cfg.ImageMaxDimension <= 0 {
		cfg.ImageMaxDimension = 480
	}
	return cfg, nil
}

// ApplyMemoryLimit sets the Go runtime soft memory limit.
func (c Config) ApplyMemoryLimit() {
	if c.MemLimitBytes > 0 {
		debug.SetMemoryLimit(c.MemLimitBytes)
	}
}

// PrepareDirs creates data, cache and log directories.
func (c Config) PrepareDirs() error {
	for _, d := range []string{c.DataDir, c.CacheDir, filepath.Join(c.CacheDir, "images"), c.LogDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return fmt.Errorf("create dir %s: %w", d, err)
		}
	}
	return nil
}

// AddrOrDefault helps tests pick an address.
func (c Config) AddrOrDefault(addr string) string {
	if addr != "" {
		return addr
	}
	return c.Addr
}

// TokenTTL is the session lifetime.
func (c Config) TokenTTL() time.Duration {
	return time.Duration(c.TokenTTLDays) * 24 * time.Hour
}

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func parseLibraries(entries []string) ([]Library, error) {
	var libs []Library
	for _, e := range entries {
		idx := strings.Index(e, "=")
		if idx <= 0 {
			return nil, fmt.Errorf("invalid -library %q, want name=path", e)
		}
		name := strings.TrimSpace(e[:idx])
		path := strings.TrimSpace(e[idx+1:])
		if name == "" || path == "" {
			return nil, fmt.Errorf("invalid -library %q, want name=path", e)
		}
		libs = append(libs, Library{Name: name, Path: path, Type: "movies"})
	}
	return libs, nil
}

func merge(dst *Config, src Config) {
	if src.Addr != "" {
		dst.Addr = src.Addr
	}
	if src.DataDir != "" && src.DataDir != "./data" {
		dst.DataDir = src.DataDir
	}
	if src.ServerName != "" {
		dst.ServerName = src.ServerName
	}
	if src.BaseURL != "" {
		dst.BaseURL = src.BaseURL
	}
	if len(src.Libraries) > 0 {
		dst.Libraries = src.Libraries
	}
	if src.MemLimitBytes > 0 {
		dst.MemLimitBytes = src.MemLimitBytes
	}
	if src.ImageCacheBytes > 0 {
		dst.ImageCacheBytes = src.ImageCacheBytes
	}
	if src.ImageMaxDimension > 0 {
		dst.ImageMaxDimension = src.ImageMaxDimension
	}
	if src.TokenTTLDays > 0 {
		dst.TokenTTLDays = src.TokenTTLDays
	}
	if src.DefaultLimit > 0 {
		dst.DefaultLimit = src.DefaultLimit
	}
	if src.MaxLimit > 0 {
		dst.MaxLimit = src.MaxLimit
	}
	if src.ScanBatchSize > 0 {
		dst.ScanBatchSize = src.ScanBatchSize
	}
	if src.AdminUser != "" {
		dst.AdminUser = src.AdminUser
	}
	if src.AdminPassword != "" {
		dst.AdminPassword = src.AdminPassword
	}
	if src.LogLevel != "" {
		dst.LogLevel = src.LogLevel
	}
}

func envOr(getenv func(string) string, key, fallback string) string {
	if v := getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(getenv func(string) string, key string, fallback int) int {
	if v := getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func cleanPath(p string) string {
	if p == "" {
		return p
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	return abs
}
