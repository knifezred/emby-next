package emby_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestSecurityHeadersAndCompatMissWriteGuard(t *testing.T) {
	env := newTestEnv(t, 0)

	resp, err := http.Get(env.ts.URL + "/System/Info/Public")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("missing nosniff header")
	}
	if resp.Header.Get("X-Frame-Options") != "DENY" {
		t.Errorf("X-Frame-Options = %q", resp.Header.Get("X-Frame-Options"))
	}
	if referrer := resp.Header.Get("Referrer-Policy"); referrer == "" {
		t.Errorf("missing Referrer-Policy")
	}
	if !strings.Contains(resp.Header.Get("Content-Security-Policy"), "default-src 'self'") {
		t.Errorf("bad CSP: %q", resp.Header.Get("Content-Security-Policy"))
	}

	// Anonymous unknown requests must not create database writes.
	resp, _ = env.do(http.MethodGet, "/emby/Unknown/Anonymous", "", nil, "")
	if resp.StatusCode != 404 {
		t.Fatalf("anonymous unknown -> %d", resp.StatusCode)
	}
	time.Sleep(120 * time.Millisecond)
	var anonMatches int
	_ = env.db.QueryRow(t.Context(), "SELECT COUNT(*) FROM compat_misses WHERE path_template LIKE '%Anonymous%'").Scan(&anonMatches)
	if anonMatches != 0 {
		t.Errorf("anonymous compat miss was recorded %d times", anonMatches)
	}

	// Authenticated diagnostics are still captured by the bounded worker.
	resp, _ = env.do(http.MethodGet, "/emby/Unknown/Authenticated", env.aliceToken, nil, "")
	if resp.StatusCode != 404 {
		t.Fatalf("authenticated unknown -> %d", resp.StatusCode)
	}
	deadline := time.Now().Add(2 * time.Second)
	var matches int
	for time.Now().Before(deadline) {
		_ = env.db.QueryRow(t.Context(), "SELECT COUNT(*) FROM compat_misses WHERE path_template LIKE '%Authenticated%'").Scan(&matches)
		if matches > 0 {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if matches == 0 {
		t.Errorf("authenticated compat miss was not recorded")
	}
}

func TestLoginRateLimiting(t *testing.T) {
	env := newTestEnv(t, 0)
	post := func(password string) *http.Response {
		body := `{"Username":"bob","Pw":"` + password + `"}`
		resp, _ := env.do(http.MethodPost, "/Users/AuthenticateByName", "", strings.NewReader(body), "application/json")
		return resp
	}
	for i := 0; i < 10; i++ {
		resp := post("wrong-password")
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("attempt %d -> %d, want 401", i+1, resp.StatusCode)
		}
	}
	resp := post("bobpass123")
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected 429 after repeated failures, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Retry-After") == "" {
		t.Errorf("missing Retry-After header")
	}
	// A different account from the same address is still allowed until the
	// IP-wide failure budget is exhausted.
	resp, _ = env.do(http.MethodPost, "/Users/AuthenticateByName", "", strings.NewReader(`{"Username":"alice","Pw":"alicepass"}`), "application/json")
	if resp.StatusCode != http.StatusOK {
		t.Errorf("unrelated account blocked: %d", resp.StatusCode)
	}
}

func TestPasswordPolicyOnAdminAPI(t *testing.T) {
	env := newTestEnv(t, 0)
	resp, _ := env.do(http.MethodPost, "/EmbyNext/Admin/Users", env.adminToken, strings.NewReader(`{"Name":"weakuser","Password":"short","IsAdmin":false}`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("weak password create -> %d, want 400", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodPost, "/EmbyNext/Admin/Users", env.adminToken, strings.NewReader(`{"Name":"weakuser","Password":"strongpass1","IsAdmin":false}`), "application/json")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("strong password create -> %d", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodPost, "/EmbyNext/Admin/Users/"+itoa(env.bob.ID)+"/Password", env.adminToken, strings.NewReader(`{"Password":"short"}`), "application/json")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("weak password reset -> %d, want 400", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodPost, "/EmbyNext/Admin/Users/"+itoa(env.bob.ID)+"/Password", env.adminToken, strings.NewReader(`{"Password":"strongpass2"}`), "application/json")
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("strong password reset -> %d", resp.StatusCode)
	}
	// Password in URL query is no longer accepted.
	resp, _ = env.do(http.MethodPost, "/Users/AuthenticateByName?Username=bob&Pw=strongpass2", "", nil, "")
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("query-only credentials -> %d", resp.StatusCode)
	}
}

func TestCollectionOwnership(t *testing.T) {
	env := newTestEnv(t, 0)
	req, _ := http.NewRequest(http.MethodPost, env.ts.URL+"/Collections?Name="+url.QueryEscape("owner-box"), nil)
	req.Header.Set("X-Emby-Token", env.aliceToken)
	resp, data := doRaw(req)
	if resp.StatusCode != 200 {
		t.Fatalf("alice create collection -> %d %s", resp.StatusCode, data)
	}
	var box map[string]any
	_ = json.Unmarshal(data, &box)
	id := box["Id"].(string)

	// Bob (not owner, not admin) cannot mutate the collection.
	resp, _ = env.do(http.MethodPost, "/Collections/"+id+"/Items?Ids="+env.ipxID, env.bobToken, nil, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("bob add member -> %d, want 403", resp.StatusCode)
	}
	req, _ = http.NewRequest(http.MethodPost, env.ts.URL+"/Collections/"+id+"?Name=Hijacked", nil)
	req.Header.Set("X-Emby-Token", env.bobToken)
	resp, _ = doRaw(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("bob rename -> %d, want 403", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodDelete, "/Collections/"+id, env.bobToken, nil, "")
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("bob delete -> %d, want 403", resp.StatusCode)
	}

	// Owner and administrators can manage it.
	resp, _ = env.do(http.MethodPost, "/Collections/"+id+"/Items?Ids="+env.ipxID, env.aliceToken, nil, "")
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("owner add member -> %d", resp.StatusCode)
	}
	req, _ = http.NewRequest(http.MethodPost, env.ts.URL+"/Collections/"+id+"?Name="+url.QueryEscape("renamed-by-admin"), nil)
	req.Header.Set("X-Emby-Token", env.adminToken)
	resp, data = doRaw(req)
	if resp.StatusCode != 200 {
		t.Errorf("admin rename -> %d %s", resp.StatusCode, data)
	}
	resp, _ = env.do(http.MethodDelete, "/Collections/"+id, env.adminToken, nil, "")
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("admin delete -> %d", resp.StatusCode)
	}
}

func TestWebSocketRejectsForeignOrigin(t *testing.T) {
	env := newTestEnv(t, 0)
	wsURL := "ws" + strings.TrimPrefix(env.ts.URL, "http") + "/embywebsocket?api_key=" + env.aliceToken
	header := http.Header{}
	header.Set("Origin", "https://evil.example")
	dialer := websocket.Dialer{HandshakeTimeout: 3 * time.Second}
	if conn, resp, err := dialer.Dial(wsURL, header); err == nil {
		conn.Close()
		t.Fatalf("foreign origin unexpectedly accepted (status %v)", resp.Status)
	}
	header.Set("Origin", env.ts.URL)
	conn, _, err := dialer.Dial(wsURL, header)
	if err != nil {
		t.Fatalf("same-host origin rejected: %v", err)
	}
	conn.Close()
}

func TestFacetCacheInvalidation(t *testing.T) {
	env := newTestEnv(t, 0)
	facets := env.getJSON("/EmbyNext/Facets", env.adminToken, nil)
	genres := facets["genres"].([]any)
	if len(genres) == 0 {
		t.Fatalf("expected initial genres, got %v", facets)
	}
	patch := map[string]any{"genres": []string{"新类型"}}
	resp, data := env.doJSON(http.MethodPatch, "/EmbyNext/Items/"+env.ipxID, env.adminToken, patch)
	if resp.StatusCode != 200 {
		t.Fatalf("patch genres -> %d %s", resp.StatusCode, data)
	}
	after := env.getJSON("/EmbyNext/Facets", env.adminToken, nil)
	found := false
	for _, raw := range after["genres"].([]any) {
		if raw.(map[string]any)["name"] == "新类型" {
			found = true
		}
		if raw.(map[string]any)["name"] == "剧情" {
			t.Errorf("stale genre still present after invalidation: %v", after["genres"])
		}
	}
	if !found {
		t.Errorf("updated genre missing: %v", after["genres"])
	}
}

func TestMetadataNFODirtyAndBackup(t *testing.T) {
	env := newTestEnv(t, 0)
	patch := map[string]any{"title": "更新后的标题"}
	resp, data := env.doJSON(http.MethodPatch, "/EmbyNext/Items/"+env.ipxID, env.adminToken, patch)
	if resp.StatusCode != 200 {
		t.Fatalf("patch -> %d %s", resp.StatusCode, data)
	}
	var updated map[string]any
	_ = json.Unmarshal(data, &updated)
	if updated["nfoDirty"] != true {
		t.Errorf("nfoDirty after patch = %v, want true", updated["nfoDirty"])
	}
	movieID, err := strconv.ParseInt(env.ipxID, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	resp, data = env.doJSON(http.MethodPost, "/EmbyNext/Admin/Metadata/WriteNFO", env.adminToken, map[string]any{"movieId": movieID, "rescan": false})
	if resp.StatusCode != 200 {
		t.Fatalf("write nfo -> %d %s", resp.StatusCode, data)
	}
	md := env.getJSON("/EmbyNext/Admin/Metadata/"+env.ipxID, env.adminToken, nil)
	if md["nfoDirty"] != false || md["hasNfo"] != true {
		t.Errorf("after write nfo: dirty=%v hasNfo=%v", md["nfoDirty"], md["hasNfo"])
	}
	dir := filepath.Join(env.libPath, "日本有码", "IPX", "IPX-967")
	if _, err := os.Stat(filepath.Join(dir, "movie.nfo.bak")); err != nil {
		t.Errorf("expected NFO backup next to movie.nfo: %v", err)
	}
}
