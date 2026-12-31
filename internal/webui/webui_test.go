package webui

import (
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
