// Command emby-next runs the EmbyNext media server.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/knifezred/emby-next/internal/config"
	"github.com/knifezred/emby-next/internal/emby"
	"github.com/knifezred/emby-next/internal/images"
	"github.com/knifezred/emby-next/internal/scanner"
	"github.com/knifezred/emby-next/internal/store"
	"github.com/knifezred/emby-next/internal/webui"
)

const version = "0.1.0"

func main() {
	args := os.Args[1:]
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "version", "--version":
			fmt.Println("emby-next", version)
			return
		case "scan":
			os.Exit(runScanCommand(args[1:]))
		case "user":
			os.Exit(runUserCommand(args[1:]))
		case "serve":
			os.Exit(runServe(args[1:]))
		default:
			fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
			os.Exit(2)
		}
	}
	os.Exit(runServe(args))
}

func setup(args []string) (config.Config, *slog.Logger, func(), error) {
	cfg, err := config.Parse(args, os.Getenv)
	if err != nil {
		return cfg, nil, nil, err
	}
	if err := cfg.PrepareDirs(); err != nil {
		return cfg, nil, nil, err
	}
	logger, closeLog, err := newLogger(cfg)
	if err != nil {
		return cfg, nil, nil, err
	}
	return cfg, logger, closeLog, nil
}

func newLogger(cfg config.Config) (*slog.Logger, func(), error) {
	level := slog.LevelInfo
	switch strings.ToLower(cfg.LogLevel) {
	case "debug":
		level = slog.LevelDebug
	case "warn", "warning":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	f, err := os.OpenFile(cfg.LogDir+"/emby-next.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, nil, err
	}
	mw := io.MultiWriter(os.Stdout, f)
	h := slog.NewTextHandler(mw, &slog.HandlerOptions{Level: level})
	return slog.New(h), func() { _ = f.Close() }, nil
}

func openStore(cfg config.Config, log *slog.Logger) (*store.DB, error) {
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	if _, err := db.EnsureServerID(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if cfg.AdminUser != "" && cfg.AdminPassword != "" {
		created, err := db.EnsureAdmin(ctx, cfg.AdminUser, cfg.AdminPassword)
		if err != nil {
			db.Close()
			return nil, err
		}
		if created {
			log.Info("bootstrap admin user created", "user", cfg.AdminUser)
		}
	}
	libs := make([]store.Library, 0, len(cfg.Libraries))
	for _, l := range cfg.Libraries {
		libs = append(libs, store.Library{Name: l.Name, Path: l.Path, Type: l.Type})
	}
	if err := db.SyncLibraries(ctx, libs); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func runServe(args []string) int {
	cfg, log, closeLog, err := setup(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		return 2
	}
	defer closeLog()
	cfg.ApplyMemoryLimit()

	db, err := openStore(cfg, log)
	if err != nil {
		log.Error("open store failed", "error", err)
		return 1
	}
	defer db.Close()

	scanOnStart := os.Getenv("EMBYNEXT_SCAN_ON_START") == "1"
	if v, err := db.Setting(context.Background(), "scan_on_start"); err == nil && v != "" {
		scanOnStart = v == "1"
	}

	imgCache, err := images.New(cfg.CacheDir+"/images", cfg.ImageCacheBytes, cfg.ImageMaxDimension)
	if err != nil {
		log.Error("image cache init failed", "error", err)
		return 1
	}
	sc := scanner.New(db, cfg, log)
	srv, err := emby.New(cfg, db, sc, imgCache, log)
	if err != nil {
		log.Error("server init failed", "error", err)
		return 1
	}
	srv.SetWebHandler(webui.Handler())
	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	log.Info("emby-next listening", "addr", cfg.Addr, "version", version, "serverId", srv.ServerID(), "data", cfg.DataDir, "libraries", len(cfg.Libraries))
	scanCtx, cancelScan := context.WithCancel(context.Background())
	defer cancelScan()
	if scanOnStart {
		sc.StartScanAll(scanCtx, func(results []scanner.ScanResult, err error) {
			if err != nil {
				log.Error("startup scan failed", "error", err)
			}
			for _, r := range results {
				if r.Status != scanner.StatusCompleted {
					log.Warn("startup scan incomplete", "library", r.LibraryName, "status", r.Status, "error", r.Error)
				}
			}
		})
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.ListenAndServe() }()
	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server failed", "error", err)
			return 1
		}
		return 0
	case <-stop:
		log.Info("shutting down")
		cancelScan()
		sc.Stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
		// Wait for active requests to finish and any scan goroutine to exit
		// before deferred db.Close() runs.
		sc.Wait()
		if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server failed", "error", err)
			return 1
		}
		log.Info("shutdown complete")
		return 0
	}
}

func runScanCommand(args []string) int {
	cfg, log, closeLog, err := setup(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		return 2
	}
	defer closeLog()
	cfg.ApplyMemoryLimit()
	db, err := openStore(cfg, log)
	if err != nil {
		log.Error("open store failed", "error", err)
		return 1
	}
	defer db.Close()
	sc := scanner.New(db, cfg, log)
	results, err := sc.ScanAll(context.Background())
	if err != nil {
		log.Error("scan failed", "error", err)
		return 1
	}
	stats, statsErr := db.GlobalStats(context.Background())
	out := map[string]any{"results": results, "stats": stats}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		log.Error("write scan results failed", "error", err)
		return 1
	}
	if statsErr != nil {
		log.Error("read scan statistics failed", "error", statsErr)
		return 1
	}
	for _, r := range results {
		if r.Status != scanner.StatusCompleted {
			return 1
		}
	}
	return 0
}

func runUserCommand(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: emby-next user <add|list|passwd|delete> [flags]")
		return 2
	}
	action := args[0]
	// Split config flags (data dir, etc.) from action flags.
	var cfgArgs []string
	var name, password string
	var admin bool
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-name" || a == "--name":
			if i+1 < len(args) {
				name = args[i+1]
				i++
			}
		case strings.HasPrefix(a, "-name=") || strings.HasPrefix(a, "--name="):
			name = a[strings.Index(a, "=")+1:]
		case a == "-password" || a == "--password" || a == "-p":
			if i+1 < len(args) {
				password = args[i+1]
				i++
			}
		case strings.HasPrefix(a, "-password=") || strings.HasPrefix(a, "--password="):
			password = a[strings.Index(a, "=")+1:]
		case a == "-admin" || a == "--admin":
			admin = true
		case a == "-h" || a == "--help":
			fmt.Fprintf(os.Stderr, "usage: emby-next user %s -name X [-password Y] [-admin] [-data DIR]\n", action)
			return 0
		default:
			cfgArgs = append(cfgArgs, a)
		}
	}
	cfg, log, closeLog, err := setup(cfgArgs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "config error:", err)
		return 2
	}
	defer closeLog()
	db, err := openStore(cfg, log)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open store failed:", err)
		return 1
	}
	defer db.Close()
	ctx := context.Background()
	switch action {
	case "add":
		if name == "" || password == "" {
			fmt.Fprintln(os.Stderr, "usage: emby-next user add -name X -password Y [-admin]")
			return 2
		}
		u, err := db.CreateUser(ctx, name, password, admin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "create user failed:", err)
			return 1
		}
		fmt.Printf("created user %s (id=%d admin=%v)\n", u.Name, u.ID, u.IsAdmin)
	case "list":
		users, err := db.ListUsers(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, "list users failed:", err)
			return 1
		}
		for _, u := range users {
			fmt.Printf("%d\t%s\tadmin=%v\tlast_login=%s\n", u.ID, u.Name, u.IsAdmin, u.LastLoginAt)
		}
	case "passwd":
		if name == "" || password == "" {
			fmt.Fprintln(os.Stderr, "usage: emby-next user passwd -name X -password Y")
			return 2
		}
		u, err := db.GetUserByName(ctx, name)
		if err != nil {
			fmt.Fprintln(os.Stderr, "user not found:", err)
			return 1
		}
		if err := db.UpdatePassword(ctx, u.ID, password); err != nil {
			fmt.Fprintln(os.Stderr, "update password failed:", err)
			return 1
		}
		fmt.Printf("password updated for %s (existing sessions revoked)\n", u.Name)
	case "delete":
		if name == "" {
			fmt.Fprintln(os.Stderr, "usage: emby-next user delete -name X")
			return 2
		}
		u, err := db.GetUserByName(ctx, name)
		if err != nil {
			fmt.Fprintln(os.Stderr, "user not found:", err)
			return 1
		}
		if err := db.DeleteUser(ctx, u.ID); err != nil {
			fmt.Fprintln(os.Stderr, "delete user failed:", err)
			return 1
		}
		fmt.Printf("deleted user %s\n", u.Name)
	default:
		fmt.Fprintf(os.Stderr, "unknown user action %q\n", action)
		return 2
	}
	return 0
}
