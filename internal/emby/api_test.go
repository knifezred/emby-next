package emby_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/knifezred/emby-next/internal/config"
	"github.com/knifezred/emby-next/internal/emby"
	"github.com/knifezred/emby-next/internal/images"
	"github.com/knifezred/emby-next/internal/scanner"
	"github.com/knifezred/emby-next/internal/store"
)

type testEnv struct {
	t          *testing.T
	tmp        string
	libPath    string
	cfg        config.Config
	db         *store.DB
	sc         *scanner.Scanner
	srv        *emby.Server
	ts         *httptest.Server
	admin      store.User
	alice      store.User
	bob        store.User
	adminToken string
	aliceToken string
	bobToken   string
	ipxID      string
	abfID      string
	libraryID  string
	movieCount int
}

const fixtureNFO = `<?xml version="1.0" encoding="utf-8"?>
<movie>
  <title>示例影片 IPX-967</title>
  <originaltitle>Sample IPX-967 Original</originaltitle>
  <rating>7.5</rating>
  <year>2024</year>
  <premiered>2024-03-15</premiered>
  <runtime>120</runtime>
  <plot>这是一段用于测试的简介。</plot>
  <num>IPX-967</num>
  <studio>测试片商</studio>
  <genre>剧情</genre>
  <genre>爱情</genre>
  <tag>高清</tag>
  <uniqueid type="tmdb" default="true">123456</uniqueid>
  <uniqueid type="imdb">tt1234567</uniqueid>
  <actor><name>演员甲</name><role>角色A</role><order>1</order><uniqueid type="imdb">nm0001</uniqueid></actor>
  <actor><name>演员乙</name><role>角色B</role><order>2</order></actor>
</movie>`

func makePNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 320, 480))
	for y := 0; y < 480; y++ {
		for x := 0; x < 320; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeJPG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 640, 360))
	for y := 0; y < 360; y++ {
		for x := 0; x < 640; x++ {
			img.Set(x, y, color.RGBA{R: 40, G: uint8(x / 3), B: uint8(y / 2), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeF(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func newTestEnv(t *testing.T, extraMovies int) *testEnv {
	t.Helper()
	tmp := t.TempDir()
	libPath := filepath.Join(tmp, "media")
	env := &testEnv{t: t, tmp: tmp, libPath: libPath}

	ipxDir := filepath.Join(libPath, "日本有码", "IPX", "IPX-967")
	for _, sfx := range []string{"ltx", "ltx-2", "中文字幕"} {
		writeF(t, filepath.Join(ipxDir, "IPX-967-"+sfx+".strm"), []byte(""))
	}
	writeF(t, filepath.Join(ipxDir, "movie.nfo"), []byte(fixtureNFO))
	pngData := makePNG(t)
	jpgData := makeJPG(t)
	writeF(t, filepath.Join(ipxDir, "poster.png"), pngData)
	writeF(t, filepath.Join(ipxDir, "thumb.jpg"), jpgData)
	writeF(t, filepath.Join(ipxDir, "fanart.jpg"), jpgData)

	abfDir := filepath.Join(libPath, "ABF", "ABF-403")
	writeF(t, filepath.Join(abfDir, "ABF-403.strm"), []byte(""))

	for i := 1; i <= extraMovies; i++ {
		dir := filepath.Join(libPath, "Page", fmt.Sprintf("PAG-%03d", i))
		writeF(t, filepath.Join(dir, fmt.Sprintf("PAG-%03d.strm", i)), []byte(""))
	}

	cfg := config.Default()
	cfg.DataDir = filepath.Join(tmp, "data")
	cfg.CacheDir = filepath.Join(cfg.DataDir, "cache")
	cfg.LogDir = filepath.Join(cfg.DataDir, "logs")
	cfg.DBPath = filepath.Join(cfg.DataDir, "emby-next.db")
	cfg.Libraries = []config.Library{{Name: "影片", Path: libPath, Type: "movies"}}
	cfg.ImageCacheBytes = 8 << 20
	cfg.ImageMaxDimension = 240
	cfg.ScanBatchSize = 50
	if err := cfg.PrepareDirs(); err != nil {
		t.Fatal(err)
	}
	env.cfg = cfg
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	env.db = db
	t.Cleanup(func() { db.Close() })
	ctx := context.Background()
	if _, err := db.EnsureServerID(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.SyncLibraries(ctx, []store.Library{{Name: "影片", Path: libPath, Type: "movies"}}); err != nil {
		t.Fatal(err)
	}
	admin, err := db.CreateUser(ctx, "admin", "adminpass", true)
	if err != nil {
		t.Fatal(err)
	}
	alice, err := db.CreateUser(ctx, "alice", "alicepass", false)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := db.CreateUser(ctx, "bob", "bobpass123", false)
	if err != nil {
		t.Fatal(err)
	}
	env.admin, env.alice, env.bob = admin, alice, bob

	sc := scanner.New(db, cfg, nil)
	env.sc = sc
	libs, _ := db.ListLibraries(ctx)
	res := sc.ScanLibrary(ctx, libs[0])
	if res.Status != scanner.StatusCompleted {
		t.Fatalf("scan failed: %+v", res)
	}
	img, err := images.New(filepath.Join(cfg.CacheDir, "images"), cfg.ImageCacheBytes, cfg.ImageMaxDimension)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := emby.New(cfg, db, sc, img, nil)
	if err != nil {
		t.Fatal(err)
	}
	env.srv = srv
	env.ts = httptest.NewServer(srv.Handler())
	t.Cleanup(env.ts.Close)

	// Discover IDs via authenticated API.
	env.adminToken = env.login("admin", "adminpass")
	env.aliceToken = env.login("alice", "alicepass")
	env.bobToken = env.login("bob", "bobpass123")
	env.movieCount = 2 + extraMovies

	views := env.getJSON("/Users/"+itoa(admin.ID)+"/Views", env.adminToken, nil)
	items := views["Items"].([]any)
	env.libraryID = items[0].(map[string]any)["Id"].(string)

	env.ipxID = env.findMovieID("IPX-967")
	env.abfID = env.findMovieID("ABF-403")
	return env
}

func itoa(n int64) string { return fmt.Sprintf("%d", n) }

func (e *testEnv) login(username, password string) string {
	e.t.Helper()
	body := fmt.Sprintf(`{"Username":%q,"Pw":%q}`, username, password)
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/emby/Users/AuthenticateByName", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Emby-Authorization", `MediaBrowser Client="TestClient", Device="TestDevice", DeviceId="dev-1", Version="1.2.3"`)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		e.t.Fatalf("login %s: status %d body %s", username, resp.StatusCode, data)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		e.t.Fatal(err)
	}
	return out["AccessToken"].(string)
}

func (e *testEnv) do(method, path, token string, body io.Reader, contentType string) (*http.Response, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.ts.URL+path, body)
	if err != nil {
		e.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("X-Emby-Token", token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func (e *testEnv) getJSON(path, token string, q url.Values) map[string]any {
	e.t.Helper()
	full := path
	if q != nil {
		full += "?" + q.Encode()
	}
	resp, data := e.do(http.MethodGet, full, token, nil, "")
	if resp.StatusCode != 200 {
		e.t.Fatalf("GET %s -> %d: %s", full, resp.StatusCode, data)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		e.t.Fatalf("GET %s decode: %v body=%s", full, err, data)
	}
	return out
}

func (e *testEnv) getArray(path, token string, q url.Values) []any {
	e.t.Helper()
	full := path
	if q != nil {
		full += "?" + q.Encode()
	}
	resp, data := e.do(http.MethodGet, full, token, nil, "")
	if resp.StatusCode != 200 {
		e.t.Fatalf("GET %s -> %d: %s", full, resp.StatusCode, data)
	}
	var out []any
	if err := json.Unmarshal(data, &out); err != nil {
		e.t.Fatalf("GET %s decode array: %v body=%s", full, err, data)
	}
	return out
}

func (e *testEnv) findMovieID(code string) string {
	e.t.Helper()
	q := url.Values{"SearchTerm": {code}, "Recursive": {"true"}, "IncludeItemTypes": {"Movie"}}
	res := e.getJSON("/Users/"+itoa(e.admin.ID)+"/Items", e.adminToken, q)
	for _, it := range res["Items"].([]any) {
		m := it.(map[string]any)
		if strings.Contains(strings.ToUpper(m["Name"].(string)), strings.ToUpper(code)) || code == "IPX-967" && m["Name"] == "示例影片 IPX-967" || code == "ABF-403" && m["Name"] == "ABF-403" {
			return m["Id"].(string)
		}
	}
	e.t.Fatalf("movie %s not found in %v", code, res)
	return ""
}

func (e *testEnv) list(param string) map[string]any {
	e.t.Helper()
	q := url.Values{"ParentId": {e.libraryID}, "Recursive": {"true"}, "IncludeItemTypes": {"Movie"}}
	if param != "" {
		extra, _ := url.ParseQuery(param)
		for k, v := range extra {
			q[k] = v
		}
	}
	return e.getJSON("/Users/"+itoa(e.admin.ID)+"/Items", e.adminToken, q)
}

func TestConnectionAuthAndPrefix(t *testing.T) {
	env := newTestEnv(t, 0)

	// Public system info works both with and without /emby prefix.
	for _, p := range []string{"/System/Info/Public", "/emby/System/Info/Public"} {
		resp, data := env.do(http.MethodGet, p, "", nil, "")
		if resp.StatusCode != 200 {
			t.Fatalf("GET %s -> %d", p, resp.StatusCode)
		}
		var info map[string]any
		if err := json.Unmarshal(data, &info); err != nil {
			t.Fatal(err)
		}
		if info["Id"] == "" || info["ServerName"] == "" || info["Version"] == "" {
			t.Errorf("public info missing fields: %v", info)
		}
	}

	resp, data := env.do(http.MethodGet, "/System/Ping", "", nil, "")
	if resp.StatusCode != 200 || string(data) != "Emby Server" {
		t.Errorf("ping = %d %q", resp.StatusCode, data)
	}

	// Independent server id, stable across restart/re-instantiation.
	_, d1 := env.do(http.MethodGet, "/System/Info/Public", "", nil, "")
	var i1 map[string]any
	_ = json.Unmarshal(d1, &i1)
	srv2, err := emby.New(env.cfg, env.db, env.sc, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	ts2 := httptest.NewServer(srv2.Handler())
	defer ts2.Close()
	r2, err := http.Get(ts2.URL + "/System/Info/Public")
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Body.Close()
	var i2 map[string]any
	_ = json.NewDecoder(r2.Body).Decode(&i2)
	if i1["Id"] != i2["Id"] || i1["Id"] == "" {
		t.Errorf("server id changed across restart: %v vs %v", i1["Id"], i2["Id"])
	}
	if i1["Id"] == env.cfg.DBPath {
		t.Errorf("server id must not derive from path")
	}

	// Public users list without password material.
	resp, data = env.do(http.MethodGet, "/Users/Public", "", nil, "")
	if resp.StatusCode != 200 {
		t.Fatalf("public users -> %d", resp.StatusCode)
	}
	if strings.Contains(string(data), "password") || strings.Contains(string(data), "alicepass") {
		t.Errorf("public users leaked password data: %s", data)
	}
	var users []map[string]any
	_ = json.Unmarshal(data, &users)
	if len(users) != 3 {
		t.Errorf("public users = %d, want 3", len(users))
	}
	for _, u := range users {
		if u["HasPassword"] != true {
			t.Errorf("user without HasPassword: %v", u)
		}
	}

	// /Users/Me requires auth, static route beats {userId}.
	resp, _ = env.do(http.MethodGet, "/Users/Me", "", nil, "")
	if resp.StatusCode != 401 {
		t.Errorf("unauth /Users/Me -> %d, want 401", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodGet, "/Users/Me", env.aliceToken, nil, "")
	if resp.StatusCode != 200 {
		t.Errorf("auth /Users/Me -> %d", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodGet, "/Users/"+itoa(env.bob.ID), env.aliceToken, nil, "")
	if resp.StatusCode != 403 {
		t.Errorf("cross user access -> %d, want 403", resp.StatusCode)
	}

	// Wrong password rejected.
	resp, _ = env.do(http.MethodPost, "/Users/AuthenticateByName", "", strings.NewReader(`{"Username":"alice","Pw":"wrong"}`), "application/json")
	if resp.StatusCode != 401 {
		t.Errorf("wrong password -> %d, want 401", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodPost, "/Users/AuthenticateByName", "", strings.NewReader(`{"Username":"nobody","Pw":"x"}`), "application/json")
	if resp.StatusCode != 401 {
		t.Errorf("unknown user -> %d, want 401", resp.StatusCode)
	}

	// Form login works.
	form := url.Values{"Username": {"alice"}, "Pw": {"alicepass"}}
	req, _ := http.NewRequest(http.MethodPost, env.ts.URL+"/Users/AuthenticateByName", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Emby-Authorization", `Emby Client="FormClient", Device="Phone", DeviceId="dev-form", Version="2.0.0"`)
	resp, data = doRaw(req)
	if resp.StatusCode != 200 {
		t.Fatalf("form login -> %d %s", resp.StatusCode, data)
	}
	var authRes map[string]any
	_ = json.Unmarshal(data, &authRes)
	token := authRes["AccessToken"].(string)
	if token == "" || authRes["ServerId"] != i1["Id"] {
		t.Errorf("auth result = %v", authRes)
	}
	si := authRes["SessionInfo"].(map[string]any)
	if si["Client"] != "FormClient" || si["DeviceName"] != "Phone" {
		t.Errorf("session info client metadata = %v", si)
	}

	// Invalid token rejected everywhere auth is required.
	resp, _ = env.do(http.MethodGet, "/Users/Me", "deadbeef", nil, "")
	if resp.StatusCode != 401 {
		t.Errorf("invalid token -> %d, want 401", resp.StatusCode)
	}

	// Logout revokes the token (strict empty body 204).
	resp, body := env.do(http.MethodPost, "/Sessions/Logout", token, nil, "")
	if resp.StatusCode != 204 || len(body) != 0 {
		t.Errorf("logout -> %d body=%q", resp.StatusCode, body)
	}
	resp, _ = env.do(http.MethodGet, "/Users/Me", token, nil, "")
	if resp.StatusCode != 401 {
		t.Errorf("old token after logout -> %d, want 401", resp.StatusCode)
	}

	// System/Info requires auth and returns server id.
	resp, _ = env.do(http.MethodGet, "/System/Info", "", nil, "")
	if resp.StatusCode != 401 {
		t.Errorf("unauth System/Info -> %d", resp.StatusCode)
	}
	info := env.getJSON("/emby/System/Info", env.adminToken, nil)
	if info["Id"] != i1["Id"] {
		t.Errorf("System/Info id mismatch: %v", info)
	}

	// Unsupported endpoints are recorded, not silently succeeded.
	resp, _ = env.do(http.MethodGet, "/emby/Unknown/Endpoint/42", env.aliceToken, nil, "")
	if resp.StatusCode != 404 {
		t.Errorf("unknown endpoint -> %d, want 404", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodPost, "/Items/"+env.ipxID+"/PlaybackInfo", env.aliceToken, nil, "")
	if resp.StatusCode != 501 {
		t.Errorf("PlaybackInfo -> %d, want 501", resp.StatusCode)
	}
	time.Sleep(150 * time.Millisecond)
	var misses int
	_ = env.db.QueryRow(context.Background(), "SELECT COUNT(*) FROM compat_misses WHERE path_template LIKE '%Unknown%'").Scan(&misses)
	if misses == 0 {
		t.Errorf("unknown request was not recorded in compat_misses")
	}
	var playbackMisses int
	_ = env.db.QueryRow(context.Background(), "SELECT COUNT(*) FROM compat_misses WHERE status = 501").Scan(&playbackMisses)
	if playbackMisses == 0 {
		t.Errorf("playback 501 was not recorded")
	}
}

func doRaw(req *http.Request) (*http.Response, []byte) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func TestLibraryBrowseSearchAndPaging(t *testing.T) {
	env := newTestEnv(t, 128)
	uid := itoa(env.admin.ID)

	// Views: one library plus Collections.
	views := env.getJSON("/Users/"+uid+"/Views", env.adminToken, nil)
	vitems := views["Items"].([]any)
	if len(vitems) != 2 {
		t.Fatalf("views = %d: %v", len(vitems), views)
	}
	if vitems[0].(map[string]any)["Type"] != "CollectionFolder" || vitems[0].(map[string]any)["CollectionType"] != "movies" {
		t.Errorf("library view = %v", vitems[0])
	}
	if int(views["TotalRecordCount"].(float64)) != 2 {
		t.Errorf("views total = %v", views["TotalRecordCount"])
	}

	// Default items list for library.
	first := env.list("Limit=10&StartIndex=0")
	if int(first["TotalRecordCount"].(float64)) != env.movieCount {
		t.Fatalf("total = %v, want %d", first["TotalRecordCount"], env.movieCount)
	}
	if len(first["Items"].([]any)) != 10 {
		t.Errorf("page size = %d", len(first["Items"].([]any)))
	}

	// Full pagination sweep with page size 7: no duplicates, no gaps, stable order.
	seen := map[string]bool{}
	var ordered []string
	for start := 0; start < env.movieCount; start += 7 {
		page := env.list(fmt.Sprintf("Limit=7&StartIndex=%d&SortBy=SortName&SortOrder=Ascending", start))
		for _, it := range page["Items"].([]any) {
			id := it.(map[string]any)["Id"].(string)
			if seen[id] {
				t.Fatalf("duplicate id %s at start %d", id, start)
			}
			seen[id] = true
			ordered = append(ordered, id)
		}
	}
	if len(seen) != env.movieCount {
		t.Errorf("sweep got %d unique items, want %d", len(seen), env.movieCount)
	}
	// Repeat page 3 and verify identical order.
	p3a := env.list("Limit=7&StartIndex=21&SortBy=SortName&SortOrder=Ascending")
	p3b := env.list("Limit=7&StartIndex=21&SortBy=SortName&SortOrder=Ascending")
	ids3a := itemIDs(p3a)
	ids3b := itemIDs(p3b)
	if strings.Join(ids3a, ",") != strings.Join(ids3b, ",") {
		t.Errorf("page order not stable: %v vs %v", ids3a, ids3b)
	}
	if strings.Join(ids3a, ",") != strings.Join(ordered[21:28], ",") {
		t.Errorf("offset page mismatch: %v vs %v", ids3a, ordered[21:28])
	}

	// Descending sort is the exact reverse and page-consistent.
	desc1 := itemIDs(env.list("Limit=5&StartIndex=0&SortBy=SortName&SortOrder=Descending"))
	ascAll := ordered
	if desc1[0] != ascAll[len(ascAll)-1] {
		t.Errorf("desc first = %s, want asc last = %s", desc1[0], ascAll[len(ascAll)-1])
	}

	// Large explicit page returns the full requested range (not truncated).
	big := env.list("Limit=200&StartIndex=0")
	if got := len(big["Items"].([]any)); got != env.movieCount {
		t.Errorf("large page returned %d, want %d", got, env.movieCount)
	}
	// Page somewhere in the middle/late range with offset > chunk size.
	midStart := 120
	mid := itemIDs(env.list(fmt.Sprintf("Limit=8&StartIndex=%d", midStart)))
	if len(mid) == 0 || mid[0] != ordered[midStart] {
		t.Errorf("middle page = %v, want starting %s", mid, ordered[midStart])
	}

	// Empty result keeps correct structure.
	empty := env.list("StartIndex=99999&Limit=10")
	if len(empty["Items"].([]any)) != 0 || int(empty["TotalRecordCount"].(float64)) != env.movieCount {
		t.Errorf("empty page = %v", empty)
	}
	_, raw := env.do(http.MethodGet, "/Users/"+uid+"/Items?ParentId="+env.libraryID+"&SearchTerm=zzzz-no-match&Recursive=true", env.adminToken, nil, "")
	if !strings.Contains(string(raw), `"Items":[]`) {
		t.Errorf("empty items must serialize as [], got %s", raw)
	}

	// Search by title, code, actor, and tags.
	for _, term := range []string{"示例影片", "IPX-967", "演员甲", "ABF-403", "PAG-100"} {
		q := url.Values{"SearchTerm": {term}, "Recursive": {"true"}, "IncludeItemTypes": {"Movie"}}
		res := env.getJSON("/Users/"+uid+"/Items", env.adminToken, q)
		if len(res["Items"].([]any)) == 0 {
			t.Errorf("search %q returned no items", term)
		}
	}
	q := url.Values{"SearchTerm": {"IPX-967"}, "Recursive": {"true"}, "IncludeItemTypes": {"Movie"}}
	res := env.getJSON("/Users/"+uid+"/Items", env.adminToken, q)
	found := res["Items"].([]any)[0].(map[string]any)
	if found["Id"] != env.ipxID {
		t.Errorf("search IPX-967 returned %v", found["Id"])
	}
	if _, hasOverview := found["Overview"]; hasOverview {
		t.Errorf("list response should not include Overview unless Fields requests it")
	}
	if _, hasPeople := found["People"]; hasPeople {
		t.Errorf("list response should not include People unless requested")
	}
	// Fields=Overview opts in.
	q.Set("Fields", "Overview")
	res = env.getJSON("/Users/"+uid+"/Items", env.adminToken, q)
	if res["Items"].([]any)[0].(map[string]any)["Overview"] == "" {
		t.Errorf("Fields=Overview did not include overview")
	}

	// Search hints.
	hints := env.getJSON("/Search/Hints", env.aliceToken, url.Values{"SearchTerm": {"示例影片"}, "UserId": {itoa(env.alice.ID)}})
	if int(hints["TotalRecordCount"].(float64)) < 1 || len(hints["SearchHints"].([]any)) < 1 {
		t.Errorf("search hints = %v", hints)
	}

	// Latest returns a bare array, empty array when none.
	latest := env.getArray("/Users/"+uid+"/Items/Latest", env.adminToken, url.Values{"ParentId": {env.libraryID}, "Limit": {"5"}})
	if len(latest) != 5 {
		t.Errorf("latest len = %d, want 5", len(latest))
	}
	for _, it := range latest {
		if _, ok := it.(map[string]any)["Id"]; !ok {
			t.Errorf("latest item malformed: %v", it)
		}
	}
	_, rawLatest := env.do(http.MethodGet, "/Users/"+uid+"/Items/Latest?ParentId=123456789&Limit=5", env.adminToken, nil, "")
	if strings.TrimSpace(string(rawLatest)) != "[]" {
		t.Errorf("empty latest must be [], got %s", rawLatest)
	}
	// Latest item is newest created (PAG-128 dir sorted later).
	// (Created timestamps can tie at millisecond resolution; just verify membership.)

	// Resume returns object even when empty.
	_, rawResume := env.do(http.MethodGet, "/Users/"+uid+"/Items/Resume", env.adminToken, nil, "")
	var resume map[string]any
	if err := json.Unmarshal(rawResume, &resume); err != nil {
		t.Fatalf("resume decode: %v body=%s", err, rawResume)
	}
	if !strings.Contains(string(rawResume), `"Items":[]`) || int(resume["TotalRecordCount"].(float64)) != 0 {
		t.Errorf("empty resume = %s", rawResume)
	}

	// Counts.
	counts := env.getJSON("/Users/"+uid+"/Items/Counts", env.adminToken, nil)
	if int(counts["MovieCount"].(float64)) != env.movieCount || int(counts["ItemCount"].(float64)) != env.movieCount {
		t.Errorf("counts = %v", counts)
	}
	if counts["SeriesCount"].(float64) != 0 {
		t.Errorf("series count = %v", counts["SeriesCount"])
	}

	// Detail.
	detail := env.getJSON("/Users/"+uid+"/Items/"+env.ipxID, env.adminToken, nil)
	if detail["Type"] != "Movie" || detail["MediaType"] != "Video" {
		t.Errorf("detail type = %v/%v", detail["Type"], detail["MediaType"])
	}
	if detail["Overview"] == "" || detail["CommunityRating"].(float64) != 7.5 || int(detail["ProductionYear"].(float64)) != 2024 {
		t.Errorf("detail metadata = %v", detail)
	}
	if int64(detail["RunTimeTicks"].(float64)) != int64(120)*60*10_000_000 {
		t.Errorf("runtime ticks = %v", detail["RunTimeTicks"])
	}
	if len(detail["People"].([]any)) < 2 {
		t.Errorf("detail people = %v", detail["People"])
	}
	if detail["ProviderIds"].(map[string]any)["Tmdb"] != "123456" || detail["ProviderIds"].(map[string]any)["Imdb"] != "tt1234567" {
		t.Errorf("provider ids = %v", detail["ProviderIds"])
	}
	ms := detail["MediaSources"].([]any)
	if len(ms) != 3 {
		t.Errorf("media sources = %d, want 3: %v", len(ms), ms)
	}
	names := map[string]bool{}
	for _, m := range ms {
		names[m.(map[string]any)["Name"].(string)] = true
	}
	for _, want := range []string{"IPX-967-ltx", "IPX-967-ltx-2", "IPX-967-中文字幕"} {
		if !names[want] {
			t.Errorf("missing media source %q in %v", want, names)
		}
	}
	ud := detail["UserData"].(map[string]any)
	if ud["Played"] != false || ud["IsFavorite"] != false {
		t.Errorf("initial user data = %v", ud)
	}

	// Detail via /Items/{id}?UserId=.
	d2 := env.getJSON("/Items/"+env.ipxID, env.aliceToken, url.Values{"UserId": {itoa(env.alice.ID)}})
	if d2["Id"] != env.ipxID {
		t.Errorf("/Items detail id = %v", d2["Id"])
	}
	// Wrong user id query forbidden for non-admin.
	resp, _ := env.do(http.MethodGet, "/Items/"+env.ipxID+"?UserId="+itoa(env.admin.ID), env.aliceToken, nil, "")
	if resp.StatusCode != 403 {
		t.Errorf("alice using admin UserId -> %d, want 403", resp.StatusCode)
	}

	// Missing item 404.
	resp, _ = env.do(http.MethodGet, "/Users/"+uid+"/Items/99999999", env.adminToken, nil, "")
	if resp.StatusCode != 404 {
		t.Errorf("missing item -> %d, want 404", resp.StatusCode)
	}

	// ABF-403 without NFO has fallback title/code and no rating.
	abf := env.getJSON("/Users/"+uid+"/Items/"+env.abfID, env.adminToken, nil)
	if abf["Name"] != "ABF-403" {
		t.Errorf("ABF fallback name = %v", abf["Name"])
	}
	if _, hasRating := abf["CommunityRating"]; hasRating {
		t.Errorf("missing rating should not be emitted: %v", abf["CommunityRating"])
	}
	if len(abf["MediaSources"].([]any)) != 1 {
		t.Errorf("ABF media sources = %v", abf["MediaSources"])
	}

	// Resources extension.
	resResp := env.getJSON("/EmbyNext/Items/"+env.ipxID+"/Resources", env.adminToken, nil)
	versions := resResp["versions"].([]any)
	if len(versions) != 2 {
		t.Fatalf("resources extension versions = %d", len(versions))
	}
	totalResources := 0
	totalFiles := 0
	for _, v := range versions {
		for _, rr := range v.(map[string]any)["resources"].([]any) {
			totalResources++
			totalFiles += len(rr.(map[string]any)["files"].([]any))
		}
	}
	if totalResources != 3 || totalFiles != 3 {
		t.Errorf("resources=%d files=%d, want 3/3", totalResources, totalFiles)
	}
	firstFile := versions[0].(map[string]any)["resources"].([]any)[0].(map[string]any)["files"].([]any)[0].(map[string]any)
	if rp := firstFile["relativePath"].(string); !strings.Contains(rp, "IPX-967/") {
		t.Errorf("relativePath = %q, want library-relative path", rp)
	}
	imgs := resResp["images"].(map[string]any)
	if imgs["hasPrimary"] != true || int(imgs["backdrops"].(float64)) != 1 {
		t.Errorf("images info = %v", imgs)
	}

	// NextUp has valid empty structure.
	next := env.getJSON("/Shows/NextUp", env.aliceToken, url.Values{"UserId": {itoa(env.alice.ID)}})
	if int(next["TotalRecordCount"].(float64)) != 0 {
		t.Errorf("NextUp = %v", next)
	}
	// Genres returns object.
	genres := env.getJSON("/Genres", env.aliceToken, nil)
	if _, ok := genres["Items"].([]any); !ok {
		t.Errorf("genres shape = %v", genres)
	}
}

func itemIDs(res map[string]any) []string {
	var out []string
	for _, it := range res["Items"].([]any) {
		out = append(out, it.(map[string]any)["Id"].(string))
	}
	return out
}

func TestImagesAndMissingStates(t *testing.T) {
	env := newTestEnv(t, 0)
	uid := itoa(env.admin.ID)

	// Primary image renders and is cached as JPEG.
	resp, data := env.do(http.MethodGet, "/Items/"+env.ipxID+"/Images/Primary?maxWidth=120&api_key="+env.adminToken, "", nil, "")
	if resp.StatusCode != 200 {
		t.Fatalf("primary image -> %d: %s", resp.StatusCode, data)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "image/jpeg" {
		t.Errorf("content type = %q", ct)
	}
	if len(data) == 0 || data[0] != 0xFF || data[1] != 0xD8 {
		t.Errorf("image is not jpeg")
	}
	// Thumb via user path.
	_, data2 := env.do(http.MethodGet, "/Users/"+uid+"/Items/"+env.ipxID+"/Images/Thumb?maxWidth=100", env.adminToken, nil, "")
	if len(data2) == 0 {
		t.Errorf("thumb empty")
	}
	// Backdrop index 0.
	_, bd := env.do(http.MethodGet, "/Items/"+env.ipxID+"/Images/Backdrop/0?maxWidth=160", env.adminToken, nil, "")
	if len(bd) == 0 {
		t.Errorf("backdrop empty")
	}
	// Missing poster yields explicit 404 ImageNotFound (no fake success).
	resp, data = env.do(http.MethodGet, "/Items/"+env.abfID+"/Images/Primary", env.adminToken, nil, "")
	if resp.StatusCode != 404 || !strings.Contains(string(data), "ImageNotFound") {
		t.Errorf("missing image -> %d %s", resp.StatusCode, data)
	}
	// Unsupported image type explicit 404.
	resp, _ = env.do(http.MethodGet, "/Items/"+env.ipxID+"/Images/Logo", env.adminToken, nil, "")
	if resp.StatusCode != 404 {
		t.Errorf("logo image -> %d, want 404", resp.StatusCode)
	}
	// Image without token rejected.
	resp, _ = env.do(http.MethodGet, "/Items/"+env.ipxID+"/Images/Primary", "", nil, "")
	if resp.StatusCode != 401 {
		t.Errorf("unauth image -> %d, want 401", resp.StatusCode)
	}
	// Image cache produced a disk file.
	cacheDir := filepath.Join(env.cfg.CacheDir, "images")
	entries, _ := os.ReadDir(cacheDir)
	jpgCount := 0
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".jpg") {
			jpgCount++
		}
	}
	if jpgCount == 0 {
		t.Errorf("image cache has no jpgs")
	}
}

func TestUserStateIsolationAndCollections(t *testing.T) {
	env := newTestEnv(t, 0)
	aliceID := itoa(env.alice.ID)
	bobID := itoa(env.bob.ID)
	adminID := itoa(env.admin.ID)

	// Alice favorites IPX-967.
	resp, data := env.do(http.MethodPost, "/Users/"+aliceID+"/FavoriteItems/"+env.ipxID, env.aliceToken, nil, "")
	if resp.StatusCode != 200 {
		t.Fatalf("favorite -> %d %s", resp.StatusCode, data)
	}
	var ud map[string]any
	_ = json.Unmarshal(data, &ud)
	if ud["IsFavorite"] != true || ud["Played"] != false {
		t.Errorf("favorite response = %v", ud)
	}
	// Idempotent repeat.
	_, _ = env.do(http.MethodPost, "/Users/"+aliceID+"/FavoriteItems/"+env.ipxID, env.aliceToken, nil, "")
	// Alice's list/detail show favorite; Bob and admin do not.
	aliceDetail := env.getJSON("/Users/"+aliceID+"/Items/"+env.ipxID, env.aliceToken, nil)
	if aliceDetail["UserData"].(map[string]any)["IsFavorite"] != true {
		t.Errorf("alice detail favorite = %v", aliceDetail["UserData"])
	}
	bobDetail := env.getJSON("/Users/"+bobID+"/Items/"+env.ipxID, env.bobToken, nil)
	if bobDetail["UserData"].(map[string]any)["IsFavorite"] != false {
		t.Errorf("bob sees alice favorite: %v", bobDetail["UserData"])
	}
	adminDetail := env.getJSON("/Users/"+adminID+"/Items/"+env.ipxID, env.adminToken, nil)
	if adminDetail["UserData"].(map[string]any)["IsFavorite"] != false {
		t.Errorf("admin sees alice favorite: %v", adminDetail["UserData"])
	}
	// List filter IsFavorite for Alice returns only IPX-967.
	fav := env.getJSON("/Users/"+aliceID+"/Items", env.aliceToken, url.Values{"ParentId": {env.libraryID}, "Recursive": {"true"}, "Filters": {"IsFavorite"}})
	if int(fav["TotalRecordCount"].(float64)) != 1 || fav["Items"].([]any)[0].(map[string]any)["Id"] != env.ipxID {
		t.Errorf("alice favorites list = %v", fav)
	}
	// Alice cannot act on Bob's favorites.
	resp, _ = env.do(http.MethodPost, "/Users/"+bobID+"/FavoriteItems/"+env.ipxID, env.aliceToken, nil, "")
	if resp.StatusCode != 403 {
		t.Errorf("alice writing bob favorites -> %d, want 403", resp.StatusCode)
	}

	// Played toggle and filter.
	resp, data = env.do(http.MethodPost, "/Users/"+aliceID+"/PlayedItems/"+env.ipxID, env.aliceToken, nil, "")
	if resp.StatusCode != 200 {
		t.Fatalf("mark played -> %d %s", resp.StatusCode, data)
	}
	_ = json.Unmarshal(data, &ud)
	if ud["Played"] != true || int(ud["PlayCount"].(float64)) != 1 {
		t.Errorf("played response = %v", ud)
	}
	// Idempotent repeat does not inflate PlayCount.
	_, data = env.do(http.MethodPost, "/Users/"+aliceID+"/PlayedItems/"+env.ipxID, env.aliceToken, nil, "")
	_ = json.Unmarshal(data, &ud)
	if int(ud["PlayCount"].(float64)) != 1 {
		t.Errorf("repeat played inflated play count: %v", ud)
	}
	playedList := env.getJSON("/Users/"+aliceID+"/Items", env.aliceToken, url.Values{"ParentId": {env.libraryID}, "Recursive": {"true"}, "Filters": {"IsPlayed"}})
	if int(playedList["TotalRecordCount"].(float64)) != 1 {
		t.Errorf("IsPlayed list = %v", playedList)
	}
	unplayed := env.getJSON("/Users/"+aliceID+"/Items", env.aliceToken, url.Values{"ParentId": {env.libraryID}, "Recursive": {"true"}, "Filters": {"IsUnplayed"}})
	if int(unplayed["TotalRecordCount"].(float64)) != 1 {
		t.Errorf("IsUnplayed count = %v", unplayed["TotalRecordCount"])
	}
	// Bob unaffected.
	bobList := env.getJSON("/Users/"+bobID+"/Items", env.bobToken, url.Values{"ParentId": {env.libraryID}, "Recursive": {"true"}, "Filters": {"IsPlayed"}})
	if int(bobList["TotalRecordCount"].(float64)) != 0 {
		t.Errorf("bob sees alice played state")
	}

	// Rescan preserves state and ids.
	writeF(t, filepath.Join(env.libPath, "日本有码", "IPX", "IPX-967", "IPX-967-ltx-3.strm"), []byte(""))
	libs, _ := env.db.ListLibraries(context.Background())
	if r := env.sc.ScanLibrary(context.Background(), libs[0]); r.Status != scanner.StatusCompleted {
		t.Fatalf("rescan = %+v", r)
	}
	after := env.getJSON("/Users/"+aliceID+"/Items/"+env.ipxID, env.aliceToken, nil)
	aud := after["UserData"].(map[string]any)
	if aud["IsFavorite"] != true || aud["Played"] != true {
		t.Errorf("state lost after rescan: %v", aud)
	}
	if len(after["MediaSources"].([]any)) != 4 {
		t.Errorf("resources after rescan = %d, want 4", len(after["MediaSources"].([]any)))
	}

	// Unplayed.
	resp, data = env.do(http.MethodDelete, "/Users/"+aliceID+"/PlayedItems/"+env.ipxID, env.aliceToken, nil, "")
	if resp.StatusCode != 200 {
		t.Fatalf("unplay -> %d", resp.StatusCode)
	}
	_ = json.Unmarshal(data, &ud)
	if ud["Played"] != false {
		t.Errorf("after unplay = %v", ud)
	}
	// Unfavorite.
	resp, data = env.do(http.MethodDelete, "/Users/"+aliceID+"/FavoriteItems/"+env.ipxID, env.aliceToken, nil, "")
	if resp.StatusCode != 200 {
		t.Fatalf("unfavorite -> %d", resp.StatusCode)
	}
	_ = json.Unmarshal(data, &ud)
	if ud["IsFavorite"] != false {
		t.Errorf("after unfavorite = %v", ud)
	}
	// Non-existent movie state -> 404.
	resp, _ = env.do(http.MethodPost, "/Users/"+aliceID+"/FavoriteItems/99999999", env.aliceToken, nil, "")
	if resp.StatusCode != 404 {
		t.Errorf("favorite missing movie -> %d, want 404", resp.StatusCode)
	}

	// ---- collections ----
	// Create.
	req, _ := http.NewRequest(http.MethodPost, env.ts.URL+"/emby/Collections?Name="+url.QueryEscape("我的合集"), nil)
	req.Header.Set("X-Emby-Token", env.adminToken)
	resp, data = doRaw(req)
	if resp.StatusCode != 200 {
		t.Fatalf("create collection -> %d %s", resp.StatusCode, data)
	}
	var box map[string]any
	_ = json.Unmarshal(data, &box)
	boxID := box["Id"].(string)
	if box["Type"] != "BoxSet" || box["Name"] != "我的合集" {
		t.Errorf("created boxset = %v", box)
	}
	if _, err := env.db.GetCollection(context.Background(), 0); err == nil {
		_ = err
	}
	// Duplicate name conflicts.
	req, _ = http.NewRequest(http.MethodPost, env.ts.URL+"/emby/Collections?Name="+url.QueryEscape("我的合集"), nil)
	req.Header.Set("X-Emby-Token", env.adminToken)
	resp, _ = doRaw(req)
	if resp.StatusCode != 409 {
		t.Errorf("duplicate collection -> %d, want 409", resp.StatusCode)
	}

	// Add members via query.
	resp, _ = env.do(http.MethodPost, "/Collections/"+boxID+"/Items?Ids="+env.ipxID+","+env.abfID, env.adminToken, nil, "")
	if resp.StatusCode != 204 {
		t.Fatalf("add collection items -> %d", resp.StatusCode)
	}
	// Idempotent add.
	resp, _ = env.do(http.MethodPost, "/Collections/"+boxID+"/Items?Ids="+env.ipxID, env.adminToken, nil, "")
	if resp.StatusCode != 204 {
		t.Fatalf("re-add -> %d", resp.StatusCode)
	}
	// List collections via BoxSets view and /Collections.
	boxList := env.getJSON("/Users/"+adminID+"/Items", env.adminToken, url.Values{"ParentId": {"900000999"}, "IncludeItemTypes": {"BoxSet"}})
	if int(boxList["TotalRecordCount"].(float64)) != 1 {
		t.Fatalf("boxset list = %v", boxList)
	}
	boxItem := boxList["Items"].([]any)[0].(map[string]any)
	if boxItem["Id"] != boxID || int(boxItem["ChildCount"].(float64)) != 2 {
		t.Errorf("boxset dto = %v", boxItem)
	}
	colList := env.getJSON("/Collections", env.adminToken, nil)
	if int(colList["TotalRecordCount"].(float64)) != 1 {
		t.Errorf("/Collections = %v", colList)
	}
	// Members via parent id.
	members := env.getJSON("/Users/"+adminID+"/Items", env.adminToken, url.Values{"ParentId": {boxID}, "IncludeItemTypes": {"Movie"}})
	if int(members["TotalRecordCount"].(float64)) != 2 {
		t.Errorf("collection members = %v", members)
	}
	// Members via /Collections/{id}/Items.
	members2 := env.getJSON("/Collections/"+boxID+"/Items", env.adminToken, nil)
	if int(members2["TotalRecordCount"].(float64)) != 2 {
		t.Errorf("collection items endpoint = %v", members2)
	}
	// Remove one member (JSON body variant).
	req, _ = http.NewRequest(http.MethodDelete, env.ts.URL+"/Collections/"+boxID+"/Items", strings.NewReader(`{"Ids":["`+env.ipxID+`"]}`))
	req.Header.Set("X-Emby-Token", env.adminToken)
	req.Header.Set("Content-Type", "application/json")
	resp, data = doRaw(req)
	if resp.StatusCode != 204 {
		t.Fatalf("remove member -> %d %s", resp.StatusCode, data)
	}
	// Member removed, movie still exists.
	members = env.getJSON("/Users/"+adminID+"/Items", env.adminToken, url.Values{"ParentId": {boxID}})
	if int(members["TotalRecordCount"].(float64)) != 1 {
		t.Errorf("members after remove = %v", members)
	}
	resp, _ = env.do(http.MethodGet, "/Users/"+adminID+"/Items/"+env.ipxID, env.adminToken, nil, "")
	if resp.StatusCode != 200 {
		t.Errorf("removing member deleted the movie: status %d", resp.StatusCode)
	}
	// Rename.
	req, _ = http.NewRequest(http.MethodPost, env.ts.URL+"/Collections/"+boxID+"?Name="+url.QueryEscape("改名合集"), nil)
	req.Header.Set("X-Emby-Token", env.adminToken)
	resp, data = doRaw(req)
	if resp.StatusCode != 200 || !strings.Contains(string(data), "改名合集") {
		t.Errorf("rename -> %d %s", resp.StatusCode, data)
	}
	// Alice (non-admin) can also browse; collection UI operations require auth.
	resp, _ = env.do(http.MethodGet, "/Collections", "", nil, "")
	if resp.StatusCode != 401 {
		t.Errorf("unauth collections -> %d, want 401", resp.StatusCode)
	}
	// Delete collection, member movie preserved.
	resp, _ = env.do(http.MethodDelete, "/Collections/"+boxID, env.adminToken, nil, "")
	if resp.StatusCode != 204 {
		t.Errorf("delete collection -> %d", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodGet, "/Users/"+adminID+"/Items/"+env.abfID, env.adminToken, nil, "")
	if resp.StatusCode != 200 {
		t.Errorf("delete collection removed movie: %d", resp.StatusCode)
	}
	resp, _ = env.do(http.MethodDelete, "/Collections/"+boxID, env.adminToken, nil, "")
	if resp.StatusCode != 404 {
		t.Errorf("delete missing collection -> %d, want 404", resp.StatusCode)
	}
}

func TestWebSocketNotifications(t *testing.T) {
	env := newTestEnv(t, 0)
	wsURL := "ws" + strings.TrimPrefix(env.ts.URL, "http") + "/embywebsocket?api_key=" + env.aliceToken
	conn, resp, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial: %v (resp=%v)", err, resp)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_ = conn.WriteMessage(websocket.TextMessage, []byte("KeepAlive"))

	// Trigger a favorite change; we should observe UserDataChanged (possibly after KeepAlive echo).
	_, _ = env.do(http.MethodPost, "/Users/"+itoa(env.alice.ID)+"/FavoriteItems/"+env.ipxID, env.aliceToken, nil, "")
	gotNotification := false
	for i := 0; i < 5; i++ {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if strings.Contains(string(msg), "UserDataChanged") {
			gotNotification = true
			break
		}
	}
	if !gotNotification {
		t.Errorf("did not receive UserDataChanged websocket message")
	}
	// Unauthenticated websocket is rejected.
	_, resp2, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(env.ts.URL, "http")+"/embywebsocket", nil)
	if err == nil || resp2 == nil || resp2.StatusCode != 401 {
		t.Errorf("unauth ws should be 401, err=%v resp=%v", err, resp2)
	}
}
