// Package webui serves the embedded self-hosted Web UI.
package webui

import (
	"bytes"
	"compress/gzip"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"
)

//go:embed all:static
var staticFS embed.FS

// gzipCache memoizes compressed assets for the process lifetime. Hashed Vite
// bundles are immutable, so the compressed bytes never need invalidating.
var gzipCache sync.Map // relative path -> []byte

// Handler returns the static handler for the Web UI.
func Handler() http.Handler {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "/" || p == "/index.html" || p == "/admin" || p == "/admin/" {
			serveIndex(w, sub)
			return
		}
		if !strings.HasPrefix(p, "/static/") {
			http.NotFound(w, r)
			return
		}
		rel := strings.TrimPrefix(p, "/static/")
		if rel == "" || strings.Contains(rel, "..") {
			http.NotFound(w, r)
			return
		}
		info, err := fs.Stat(sub, rel)
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		data, err := fs.ReadFile(sub, rel)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(rel, "assets/") {
			// Vite emits content-hashed file names: they can be cached forever.
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		ctype := contentTypeFor(rel)
		if ctype != "" {
			w.Header().Set("Content-Type", ctype)
		}
		if compressible(rel) {
			w.Header().Add("Vary", "Accept-Encoding")
			if acceptsGzip(r) && len(data) >= 512 {
				gz := gzipBytes(rel, data)
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Content-Length", itoa(len(gz)))
				if r.Method == http.MethodHead {
					return
				}
				_, _ = w.Write(gz)
				return
			}
		}
		http.ServeContent(w, r, path.Base(rel), info.ModTime(), bytes.NewReader(data))
	})
}

func gzipBytes(rel string, data []byte) []byte {
	if v, ok := gzipCache.Load(rel); ok {
		if b, ok := v.([]byte); ok {
			return b
		}
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	_, _ = zw.Write(data)
	_ = zw.Close()
	out := buf.Bytes()
	gzipCache.Store(rel, out)
	return out
}

func acceptsGzip(r *http.Request) bool {
	if r.Header.Get("Range") != "" {
		return false
	}
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		enc := strings.TrimSpace(strings.ToLower(part))
		if strings.HasPrefix(enc, "gzip") && !strings.Contains(enc, "q=0") {
			return true
		}
	}
	return false
}

func compressible(rel string) bool {
	switch strings.ToLower(path.Ext(rel)) {
	case ".js", ".mjs", ".css", ".html", ".json", ".svg", ".map", ".txt":
		return true
	}
	return false
}

func contentTypeFor(rel string) string {
	switch strings.ToLower(path.Ext(rel)) {
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".html":
		return "text/html; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".woff2":
		return "font/woff2"
	case ".woff":
		return "font/woff"
	}
	return ""
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func serveIndex(w http.ResponseWriter, sub fs.FS) {
	data, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		http.Error(w, "web ui missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
