package webui

import (
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var chunkImportRe = regexp.MustCompile(`(?:"|')\./([A-Za-z0-9_.-]+\.js)(?:"|')`)

// TestEmbeddedAssetsComplete guards against embed patterns silently dropping
// assets (for example chunks whose names start with "_" or ".") and leaving
// the admin bundle unable to load in production builds.
func TestEmbeddedAssetsComplete(t *testing.T) {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		t.Fatal(err)
	}
	index, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		t.Fatal(err)
	}
	entryRe := regexp.MustCompile(`/static/(assets/[A-Za-z0-9_.-]+\.js)`)
	for _, m := range entryRe.FindAllStringSubmatch(string(index), -1) {
		if _, err := fs.Stat(sub, m[1]); err != nil {
			t.Fatalf("index.html references missing embedded asset %s: %v", m[1], err)
		}
	}

	chunks, err := fs.Glob(sub, "static/assets/*.js")
	if err == nil && len(chunks) == 0 {
		chunks, err = fs.Glob(sub, "assets/*.js")
	}
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) == 0 {
		t.Fatal("no embedded JS chunks found")
	}
	dir := ""
	if i := strings.LastIndex(chunks[0], "/"); i >= 0 {
		dir = chunks[0][:i+1]
	}
	for _, chunk := range chunks {
		data, err := fs.ReadFile(sub, chunk)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range chunkImportRe.FindAllStringSubmatch(string(data), -1) {
			target := dir + m[1]
			if _, err := fs.Stat(sub, target); err != nil {
				t.Errorf("%s imports %s which is missing from the embedded assets: %v", chunk, m[1], err)
			}
		}
	}
}

func TestHandlerServesStaticAndSpaRoutes(t *testing.T) {
	h := Handler()
	for _, path := range []string{"/", "/admin", "/admin/"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/static/") {
			t.Errorf("%s status=%d body lacks /static/", path, rec.Code)
		}
	}
}

func TestHandlerGzipAndImmutableCaching(t *testing.T) {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := fs.Glob(sub, "assets/*.js")
	if err != nil || len(chunks) == 0 {
		t.Fatal("no assets", err)
	}
	name := chunks[0]
	h := Handler()
	req := httptest.NewRequest(http.MethodGet, "/static/"+name, nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding=%q", got)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("Cache-Control=%q", cc)
	}
	zr, err := gzip.NewReader(io.NopCloser(bytesReader(rec.Body.Bytes())))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	_ = zr.Close()
	original, err := fs.ReadFile(sub, name)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(original) {
		t.Fatal("gzip body mismatch")
	}
	// Non-gzip clients still get the plain asset.
	req2 := httptest.NewRequest(http.MethodGet, "/static/"+name, nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Header().Get("Content-Encoding") != "" || rec2.Code != http.StatusOK {
		t.Fatalf("plain status=%d encoding=%q", rec2.Code, rec2.Header().Get("Content-Encoding"))
	}
}

type bytesReaderT struct {
	b []byte
	i int
}

func (r *bytesReaderT) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}

func bytesReader(b []byte) io.Reader { return &bytesReaderT{b: b} }
