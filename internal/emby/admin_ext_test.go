package emby_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/knifezred/emby-next/internal/emby"
	"github.com/knifezred/emby-next/internal/images"
	"github.com/knifezred/emby-next/internal/scanner"
)

func (e *testEnv) doJSON(method, path, token string, body any) (*http.Response, []byte) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	return e.do(method, path, token, reader, "application/json")
}

func decodeMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode failed: %v body=%s", err, data)
	}
	return out
}

func mustInt64(t *testing.T, s string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		t.Fatalf("parse id %q: %v", s, err)
	}
	return n
}

func num(v any) int64 {
	if f, ok := v.(float64); ok {
		return int64(f)
	}
	return 0
}

func strSlice(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, it := range arr {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func containsStr(arr []string, want string) bool {
	for _, s := range arr {
		if s == want {
			return true
		}
	}
	return false
}

func TestAdminEndpointsRequireAdmin(t *testing.T) {
	env := newTestEnv(t, 0)
	cases := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/EmbyNext/Admin/Metadata/" + env.ipxID, nil},
		{http.MethodPatch, "/EmbyNext/Items/" + env.ipxID, map[string]any{"title": "x"}},
		{http.MethodPost, "/EmbyNext/Admin/Metadata/WriteNFO", map[string]any{"movieId": mustInt64(t, env.ipxID)}},
		{http.MethodGet, "/EmbyNext/Admin/People", nil},
		{http.MethodPatch, "/EmbyNext/Admin/People/1", map[string]any{"name": "x"}},
		{http.MethodPost, "/EmbyNext/Admin/Facets/Rename", map[string]any{"kind": "tag", "from": "a", "to": "b"}},
		{http.MethodPost, "/EmbyNext/Admin/Facets/Delete", map[string]any{"kind": "tag", "name": "a"}},
		{http.MethodGet, "/EmbyNext/Admin/Resources", nil},
		{http.MethodGet, "/EmbyNext/Admin/Files", nil},
		{http.MethodGet, "/EmbyNext/Admin/Files/1", nil},
		{http.MethodGet, "/EmbyNext/Admin/Duplicates", nil},
		{http.MethodGet, "/EmbyNext/Admin/Storage", nil},
		{http.MethodGet, "/EmbyNext/Admin/Settings", nil},
		{http.MethodPut, "/EmbyNext/Admin/Settings", map[string]any{"serverName": "x"}},
		{http.MethodGet, "/EmbyNext/Admin/Logs", nil},
	}
	for _, c := range cases {
		resp, data := env.doJSON(c.method, c.path, env.aliceToken, c.body)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s %s as non-admin = %d %s, want 403", c.method, c.path, resp.StatusCode, data)
		}
	}
	// Facets requires authentication but not admin.
	resp, _ := env.do(http.MethodGet, "/EmbyNext/Facets", "", nil, "")
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("facets without token = %d, want 401", resp.StatusCode)
	}
	facets := env.getJSON("/EmbyNext/Facets", env.aliceToken, nil)
	if _, ok := facets["genres"].([]any); !ok {
		t.Errorf("facets as regular user = %v", facets)
	}
}

func TestFacetsAndGenres(t *testing.T) {
	env := newTestEnv(t, 1) // IPX (with NFO) + ABF + one PAG
	facets := env.getJSON("/EmbyNext/Facets", env.aliceToken, nil)
	genres := facets["genres"].([]any)
	foundGenre := false
	for _, g := range genres {
		m := g.(map[string]any)
		if m["name"] == "剧情" {
			foundGenre = true
			if num(m["count"]) != 1 {
				t.Errorf("genre 剧情 count = %v", m["count"])
			}
		}
	}
	if !foundGenre {
		t.Errorf("genres = %v", genres)
	}
	tags := facets["tags"].([]any)
	if len(tags) != 1 || tags[0].(map[string]any)["name"] != "高清" {
		t.Errorf("tags = %v", tags)
	}
	years := facets["years"].([]any)
	if len(years) != 1 || num(years[0].(map[string]any)["year"]) != 2024 || num(years[0].(map[string]any)["count"]) != 1 {
		t.Errorf("years = %v", years)
	}
	people := facets["people"].(map[string]any)
	peopleItems := people["items"].([]any)
	if len(peopleItems) != 2 || num(people["total"]) != 2 {
		t.Errorf("people = %v", people)
	}
	first := peopleItems[0].(map[string]any)
	if first["name"] != "演员甲" || num(first["movieCount"]) != 1 || !containsStr(strSlice(first["kinds"]), "Actor") {
		t.Errorf("facet person = %v", first)
	}
	counts := facets["counts"].(map[string]any)
	if num(counts["genres"]) != 2 || num(counts["tags"]) != 1 || num(counts["people"]) != 2 {
		t.Errorf("facet counts = %v", counts)
	}
	// People search + limit.
	searched := env.getJSON("/EmbyNext/Facets", env.aliceToken, map[string][]string{"Q": {"演员甲"}, "Limit": {"10"}})
	sp := searched["people"].(map[string]any)
	if num(sp["total"]) != 1 || len(sp["items"].([]any)) != 1 {
		t.Errorf("facet search = %v", sp)
	}
	// Emby-compatible /Genres now serves real aggregated values.
	g := env.getJSON("/Genres", env.aliceToken, nil)
	if got := len(g["Items"].([]any)); got != 2 || num(g["TotalRecordCount"]) != 2 {
		t.Errorf("/Genres = %v", g)
	}
}

func TestAdminMetadataAndNFO(t *testing.T) {
	env := newTestEnv(t, 0)
	id := env.ipxID
	md := env.getJSON("/EmbyNext/Admin/Metadata/"+id, env.adminToken, nil)
	if md["title"] != "示例影片 IPX-967" || md["code"] != "IPX-967" || md["originalTitle"] != "Sample IPX-967 Original" {
		t.Fatalf("metadata = %v", md)
	}
	if num(md["year"]) != 2024 || num(md["runtimeMinutes"]) != 120 {
		t.Errorf("year/runtimeMinutes = %v/%v", md["year"], md["runtimeMinutes"])
	}
	if md["rating"].(float64) != 7.5 || md["premiered"] != "2024-03-15" || md["hasNfo"] != true {
		t.Errorf("rating/premiered/hasNfo = %v/%v/%v", md["rating"], md["premiered"], md["hasNfo"])
	}
	if !containsStr(strSlice(md["genres"]), "剧情") || !containsStr(strSlice(md["tags"]), "高清") {
		t.Errorf("genres/tags = %v/%v", md["genres"], md["tags"])
	}
	providerIDs := md["providerIds"].(map[string]any)
	if providerIDs["tmdb"] != "123456" || providerIDs["imdb"] != "tt1234567" {
		t.Errorf("providerIds = %v", providerIDs)
	}
	if len(md["people"].([]any)) != 2 {
		t.Errorf("people = %v", md["people"])
	}
	if !strings.HasSuffix(md["nfoPath"].(string), "movie.nfo") {
		t.Errorf("nfoPath = %v", md["nfoPath"])
	}

	// Update metadata fields (including people replacement).
	body := map[string]any{
		"title":          "修改后的标题",
		"originalTitle":  "Updated Original",
		"overview":       "新的简介",
		"year":           2025,
		"premiered":      "2025-01-02",
		"runtimeMinutes": 99,
		"rating":         8.8,
		"officialRating": "PG-13",
		"studio":         "新片商",
		"genres":         []string{"剧情", "新类型", "剧情"},
		"tags":           []string{},
		"people": []map[string]any{
			{"name": "演员甲", "role": "新角色", "type": "Actor"},
			{"name": "新演员", "role": "配角", "type": "Actor"},
			{"name": "导演乙", "type": "Director"},
		},
	}
	resp, data := env.doJSON(http.MethodPatch, "/EmbyNext/Items/"+id, env.adminToken, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH metadata = %d %s", resp.StatusCode, data)
	}
	updated := decodeMap(t, data)
	if updated["title"] != "修改后的标题" || updated["overview"] != "新的简介" || updated["studio"] != "新片商" {
		t.Errorf("updated = %v", updated)
	}
	if num(updated["year"]) != 2025 || num(updated["runtimeMinutes"]) != 99 || updated["rating"].(float64) != 8.8 {
		t.Errorf("updated numeric fields = %v", updated)
	}
	if len(strSlice(updated["genres"])) != 2 || !containsStr(strSlice(updated["genres"]), "新类型") || len(strSlice(updated["tags"])) != 0 {
		t.Errorf("updated genres/tags = %v/%v", updated["genres"], updated["tags"])
	}
	people := updated["people"].([]any)
	if len(people) != 3 || people[0].(map[string]any)["name"] != "演员甲" || people[2].(map[string]any)["type"] != "Director" {
		t.Errorf("updated people = %v", people)
	}
	if ext, _ := people[0].(map[string]any)["externalIds"].(map[string]any); ext == nil || ext["imdb"] != "nm0001" {
		t.Errorf("actor external id was not preserved: %v", people[0])
	}
	// Detail API reflects the change immediately.
	detail := env.getJSON("/Users/"+itoa(env.admin.ID)+"/Items/"+id, env.adminToken, nil)
	if detail["Name"] != "修改后的标题" || detail["Overview"] != "新的简介" || num(detail["ProductionYear"]) != 2025 {
		t.Errorf("detail after patch = %v", detail)
	}
	if got := len(detail["People"].([]any)); got != 3 {
		t.Errorf("detail people = %d, want 3", got)
	}

	// Validation failures.
	badBodies := []map[string]any{
		{"title": ""},
		{"title": "   "},
		{"rating": 11},
		{"rating": -1},
		{"year": 1500},
		{"premiered": "2024/01/02"},
		{"runtimeMinutes": -5},
		{"people": []map[string]any{{"name": "x", "type": "Alien"}}},
		{"people": []map[string]any{{"name": ""}}},
	}
	for _, b := range badBodies {
		resp, data := env.doJSON(http.MethodPatch, "/EmbyNext/Items/"+id, env.adminToken, b)
		if resp.StatusCode != http.StatusBadRequest {
			t.Errorf("PATCH %v = %d %s, want 400", b, resp.StatusCode, data)
		}
	}
	if resp, _ := env.doJSON(http.MethodPatch, "/EmbyNext/Items/"+id, env.adminToken, map[string]any{}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("empty patch = %d, want 400", resp.StatusCode)
	}
	if resp, _ := env.doJSON(http.MethodPatch, "/EmbyNext/Items/999999", env.adminToken, map[string]any{"title": "x"}); resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing movie patch = %d, want 404", resp.StatusCode)
	}

	// Disk NFO is untouched until WriteNFO is called.
	nfoPath := filepath.Join(env.libPath, "日本有码", "IPX", "IPX-967", "movie.nfo")
	raw, _ := os.ReadFile(nfoPath)
	if !strings.Contains(string(raw), "示例影片 IPX-967") {
		t.Errorf("NFO changed before WriteNFO: %s", raw)
	}
	resp, data = env.doJSON(http.MethodPost, "/EmbyNext/Admin/Metadata/WriteNFO", env.adminToken, map[string]any{
		"movieId": mustInt64(t, id),
		"rescan":  false,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("WriteNFO = %d %s", resp.StatusCode, data)
	}
	wr := decodeMap(t, data)
	if wr["path"] != nfoPath || wr["rescanStarted"] != false || num(wr["bytes"]) == 0 {
		t.Errorf("WriteNFO response = %v", wr)
	}
	written, err := scanner.ParseNFOFile(nfoPath)
	if err != nil {
		t.Fatal(err)
	}
	if written.Title != "修改后的标题" || written.Num != "IPX-967" || len(written.People) != 3 {
		t.Errorf("written NFO = %+v", written)
	}
	if written.People[0].ExternalIDs["imdb"] != "nm0001" {
		t.Errorf("written NFO lost actor external id: %+v", written.People[0])
	}
	if !containsStr(written.Genres, "新类型") || len(written.Tags) != 0 {
		t.Errorf("written NFO genres/tags = %v/%v", written.Genres, written.Tags)
	}
	if written.Rating == nil || *written.Rating != 8.8 || written.RuntimeMinutes != 99 {
		t.Errorf("written NFO rating/runtime = %v/%d", written.Rating, written.RuntimeMinutes)
	}
	// Clearing optional fields persists as NULL / empty.
	resp, data = env.doJSON(http.MethodPatch, "/EmbyNext/Items/"+id, env.adminToken, map[string]any{
		"year": 0, "rating": 0, "runtimeMinutes": 0,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("clear patch = %d %s", resp.StatusCode, data)
	}
	cleared := decodeMap(t, data)
	if cleared["year"] != nil || cleared["rating"] != nil || cleared["runtimeMinutes"] != nil {
		t.Errorf("cleared fields = year:%v rating:%v runtime:%v", cleared["year"], cleared["rating"], cleared["runtimeMinutes"])
	}
	if resp, _ := env.doJSON(http.MethodPost, "/EmbyNext/Admin/Metadata/WriteNFO", env.adminToken, map[string]any{"movieId": 999999}); resp.StatusCode != http.StatusNotFound {
		t.Errorf("WriteNFO missing movie = %d, want 404", resp.StatusCode)
	}
	if resp, _ := env.doJSON(http.MethodPost, "/EmbyNext/Admin/Metadata/WriteNFO", env.adminToken, map[string]any{}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("WriteNFO without movieId = %d, want 400", resp.StatusCode)
	}
}

func TestAdminPeopleAndFacetMutations(t *testing.T) {
	env := newTestEnv(t, 1)
	// List + search + paging.
	list := env.getJSON("/EmbyNext/Admin/People", env.adminToken, nil)
	if num(list["totalRecordCount"]) != 2 {
		t.Fatalf("people total = %v", list)
	}
	search := env.getJSON("/EmbyNext/Admin/People", env.adminToken, map[string][]string{"Q": {"演员甲"}})
	items := search["items"].([]any)
	if len(items) != 1 || num(search["totalRecordCount"]) != 1 {
		t.Fatalf("people search = %v", search)
	}
	personA := items[0].(map[string]any)
	personAID := num(personA["id"])
	if personA["name"] != "演员甲" || num(personA["movieCount"]) != 1 {
		t.Errorf("person = %v", personA)
	}
	// Rename.
	resp, data := env.doJSON(http.MethodPatch, "/EmbyNext/Admin/People/"+itoa(personAID), env.adminToken, map[string]any{"name": "演员甲改"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("rename = %d %s", resp.StatusCode, data)
	}
	detail := env.getJSON("/Users/"+itoa(env.admin.ID)+"/Items/"+env.ipxID, env.adminToken, nil)
	peopleNames := []string{}
	for _, p := range detail["People"].([]any) {
		peopleNames = append(peopleNames, p.(map[string]any)["Name"].(string))
	}
	if !containsStr(peopleNames, "演员甲改") || containsStr(peopleNames, "演员甲") {
		t.Errorf("people after rename = %v", peopleNames)
	}
	// Rename conflict with another existing person.
	other := env.getJSON("/EmbyNext/Admin/People", env.adminToken, map[string][]string{"Q": {"演员乙"}})
	otherID := num(other["items"].([]any)[0].(map[string]any)["id"])
	if resp, _ := env.doJSON(http.MethodPatch, "/EmbyNext/Admin/People/"+itoa(otherID), env.adminToken, map[string]any{"name": "演员甲改"}); resp.StatusCode != http.StatusConflict {
		t.Errorf("rename conflict = %d, want 409", resp.StatusCode)
	}
	if resp, _ := env.doJSON(http.MethodPatch, "/EmbyNext/Admin/People/"+itoa(otherID), env.adminToken, map[string]any{"mergeIntoId": otherID}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("self merge = %d, want 400", resp.StatusCode)
	}

	// Add a new actor to ABF, then merge it into 演员甲改.
	resp, data = env.doJSON(http.MethodPatch, "/EmbyNext/Items/"+env.abfID, env.adminToken, map[string]any{
		"people": []map[string]any{{"name": "共享演员", "role": "客串"}},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("add person = %d %s", resp.StatusCode, data)
	}
	src := env.getJSON("/EmbyNext/Admin/People", env.adminToken, map[string][]string{"Q": {"共享演员"}})
	if num(src["totalRecordCount"]) != 1 {
		t.Fatalf("shared person missing: %v", src)
	}
	srcID := num(src["items"].([]any)[0].(map[string]any)["id"])
	resp, data = env.doJSON(http.MethodPatch, "/EmbyNext/Admin/People/"+itoa(srcID), env.adminToken, map[string]any{"mergeIntoId": personAID})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("merge = %d %s", resp.StatusCode, data)
	}
	merged := decodeMap(t, data)
	if merged["merged"] != true || num(merged["id"]) != personAID {
		t.Errorf("merge response = %v", merged)
	}
	after := env.getJSON("/EmbyNext/Admin/People", env.adminToken, map[string][]string{"Q": {"演员甲改"}})
	afterItems := after["items"].([]any)
	if len(afterItems) != 1 || num(afterItems[0].(map[string]any)["movieCount"]) != 2 {
		t.Errorf("target after merge = %v", afterItems)
	}
	if gone := env.getJSON("/EmbyNext/Admin/People", env.adminToken, map[string][]string{"Q": {"共享演员"}}); num(gone["totalRecordCount"]) != 0 {
		t.Errorf("source person still listed: %v", gone)
	}
	abfDetail := env.getJSON("/Users/"+itoa(env.admin.ID)+"/Items/"+env.abfID, env.adminToken, nil)
	found := false
	for _, p := range abfDetail["People"].([]any) {
		if p.(map[string]any)["Name"] == "演员甲改" {
			found = true
		}
	}
	if !found {
		t.Errorf("merged person missing on ABF: %v", abfDetail["People"])
	}

	// Genre rename → later merge into existing genre (dedupe), tag delete.
	resp, data = env.doJSON(http.MethodPost, "/EmbyNext/Admin/Facets/Rename", env.adminToken, map[string]any{"kind": "genre", "from": "爱情", "to": "浪漫"})
	if resp.StatusCode != http.StatusOK || num(decodeMap(t, data)["moviesUpdated"]) != 1 {
		t.Fatalf("rename genre = %d %s", resp.StatusCode, data)
	}
	md := env.getJSON("/EmbyNext/Admin/Metadata/"+env.ipxID, env.adminToken, nil)
	if !containsStr(strSlice(md["genres"]), "浪漫") || containsStr(strSlice(md["genres"]), "爱情") {
		t.Errorf("genres after rename = %v", md["genres"])
	}
	resp, data = env.doJSON(http.MethodPost, "/EmbyNext/Admin/Facets/Rename", env.adminToken, map[string]any{"kind": "genres", "from": "浪漫", "to": "剧情"})
	if resp.StatusCode != http.StatusOK || num(decodeMap(t, data)["moviesUpdated"]) != 1 {
		t.Fatalf("merge genre = %d %s", resp.StatusCode, data)
	}
	md = env.getJSON("/EmbyNext/Admin/Metadata/"+env.ipxID, env.adminToken, nil)
	if got := strSlice(md["genres"]); len(got) != 1 || got[0] != "剧情" {
		t.Errorf("genres after merge = %v", got)
	}
	resp, data = env.doJSON(http.MethodPost, "/EmbyNext/Admin/Facets/Delete", env.adminToken, map[string]any{"kind": "tag", "name": "高清"})
	if resp.StatusCode != http.StatusOK || num(decodeMap(t, data)["moviesUpdated"]) != 1 {
		t.Fatalf("delete tag = %d %s", resp.StatusCode, data)
	}
	md = env.getJSON("/EmbyNext/Admin/Metadata/"+env.ipxID, env.adminToken, nil)
	if len(strSlice(md["tags"])) != 0 {
		t.Errorf("tags after delete = %v", md["tags"])
	}
	for _, b := range []map[string]any{
		{"kind": "bogus", "from": "a", "to": "b"},
		{"kind": "tag", "from": "a", "to": "a"},
		{"kind": "tag", "from": "", "to": "b"},
	} {
		if resp, _ := env.doJSON(http.MethodPost, "/EmbyNext/Admin/Facets/Rename", env.adminToken, b); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("rename %v = %d, want 400", b, resp.StatusCode)
		}
	}
	if resp, _ := env.doJSON(http.MethodPost, "/EmbyNext/Admin/Facets/Delete", env.adminToken, map[string]any{"kind": "tag"}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("delete without name = %d, want 400", resp.StatusCode)
	}
	if resp, _ := env.doJSON(http.MethodPatch, "/EmbyNext/Admin/People/999999", env.adminToken, map[string]any{"name": "x"}); resp.StatusCode != http.StatusNotFound {
		t.Errorf("patch missing person = %d, want 404", resp.StatusCode)
	}
}

func TestAdminResourcesFilesAndDuplicates(t *testing.T) {
	env := newTestEnv(t, 0)
	ctx := context.Background()
	libs, err := env.db.ListLibraries(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rawLibID := libs[0].ID

	// Resources overview.
	res := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"SortBy": {"title"}, "SortOrder": {"Ascending"}})
	if num(res["totalRecordCount"]) != 2 || len(res["items"].([]any)) != 2 {
		t.Fatalf("resources = %v", res)
	}
	first := res["items"].([]any)[0].(map[string]any)
	second := res["items"].([]any)[1].(map[string]any)
	if first["title"] != "ABF-403" || second["title"] != "示例影片 IPX-967" {
		t.Errorf("sorted titles = %v / %v", first["title"], second["title"])
	}
	ipxRes := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"Q": {"IPX-967"}})
	ipxItems := ipxRes["items"].([]any)
	if len(ipxItems) != 1 {
		t.Fatalf("ipx resource query = %v", ipxRes)
	}
	ipxItem := ipxItems[0].(map[string]any)
	if num(ipxItem["versions"]) != 2 || num(ipxItem["resources"]) != 3 || num(ipxItem["files"]) != 3 || num(ipxItem["anomalies"]) != 0 {
		t.Errorf("ipx resource counts = %v", ipxItem)
	}
	if ipxItem["hasPoster"] != true || ipxItem["hasNfo"] != true || num(ipxItem["libraryId"]) != rawLibID {
		t.Errorf("ipx resource flags = %v", ipxItem)
	}
	missingPoster := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"MissingPoster": {"true"}})
	if num(missingPoster["totalRecordCount"]) != 1 || missingPoster["items"].([]any)[0].(map[string]any)["code"] != "ABF-403" {
		t.Errorf("missing poster = %v", missingPoster)
	}
	missingNFO := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"MissingNFO": {"true"}})
	if num(missingNFO["totalRecordCount"]) != 1 {
		t.Errorf("missing nfo = %v", missingNFO)
	}
	withAnomaly := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"HasAnomaly": {"true"}})
	if num(withAnomaly["totalRecordCount"]) != 0 {
		t.Errorf("has anomaly = %v", withAnomaly)
	}
	byLib := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"LibraryId": {itoa(rawLibID)}})
	if num(byLib["totalRecordCount"]) != 2 {
		t.Errorf("library filter = %v", byLib)
	}
	noLib := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"LibraryId": {"99999"}})
	if num(noLib["totalRecordCount"]) != 0 || len(noLib["items"].([]any)) != 0 {
		t.Errorf("missing library filter = %v", noLib)
	}
	paged := env.getJSON("/EmbyNext/Admin/Resources", env.adminToken, map[string][]string{"Limit": {"1"}, "StartIndex": {"1"}, "SortBy": {"title"}, "SortOrder": {"Ascending"}})
	if len(paged["items"].([]any)) != 1 || num(paged["totalRecordCount"]) != 2 || paged["items"].([]any)[0].(map[string]any)["title"] != "示例影片 IPX-967" {
		t.Errorf("resources page = %v", paged)
	}
	if resp, _ := env.do(http.MethodGet, "/EmbyNext/Admin/Resources?LibraryId=abc", env.adminToken, nil, ""); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad LibraryId = %d, want 400", resp.StatusCode)
	}

	// Files list.
	files := env.getJSON("/EmbyNext/Admin/Files", env.adminToken, map[string][]string{"Limit": {"50"}})
	if num(files["totalRecordCount"]) != 4 || len(files["items"].([]any)) != 4 {
		t.Fatalf("files = %v", files)
	}
	for _, raw := range files["items"].([]any) {
		f := raw.(map[string]any)
		if f["relativePath"] == "" || f["movieTitle"] == "" || f["resourceStatus"] != "ok" || f["segmented"] != false {
			t.Errorf("file item = %v", f)
		}
	}
	byMovie := env.getJSON("/EmbyNext/Admin/Files", env.adminToken, map[string][]string{"MovieId": {env.ipxID}})
	if num(byMovie["totalRecordCount"]) != 3 {
		t.Errorf("files by movie = %v", byMovie)
	}
	var sampleFileID, sampleResourceID int64
	for _, raw := range byMovie["items"].([]any) {
		f := raw.(map[string]any)
		if sampleFileID == 0 || strings.Contains(f["fileName"].(string), "字幕") {
			sampleFileID = num(f["id"])
			sampleResourceID = num(f["resourceId"])
			if strings.Contains(f["fileName"].(string), "字幕") {
				break
			}
		}
	}
	byResource := env.getJSON("/EmbyNext/Admin/Files", env.adminToken, map[string][]string{"ResourceId": {itoa(sampleResourceID)}})
	if num(byResource["totalRecordCount"]) < 1 {
		t.Errorf("files by resource = %v", byResource)
	}
	segmented := env.getJSON("/EmbyNext/Admin/Files", env.adminToken, map[string][]string{"Segmented": {"true"}})
	if num(segmented["totalRecordCount"]) != 0 {
		t.Errorf("segmented files = %v", segmented)
	}
	review := env.getJSON("/EmbyNext/Admin/Files", env.adminToken, map[string][]string{"Status": {"needs_review"}})
	if num(review["totalRecordCount"]) != 0 {
		t.Errorf("review files = %v", review)
	}
	q := env.getJSON("/EmbyNext/Admin/Files", env.adminToken, map[string][]string{"Q": {"字幕"}})
	if num(q["totalRecordCount"]) != 1 {
		t.Errorf("file search = %v", q)
	}
	page := env.getJSON("/EmbyNext/Admin/Files", env.adminToken, map[string][]string{"Limit": {"2"}, "StartIndex": {"2"}})
	if len(page["items"].([]any)) != 2 || num(page["totalRecordCount"]) != 4 {
		t.Errorf("file page = %v", page)
	}
	if resp, _ := env.do(http.MethodGet, "/EmbyNext/Admin/Files?MovieId=abc", env.adminToken, nil, ""); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad MovieId = %d, want 400", resp.StatusCode)
	}
	fileDetail := env.getJSON("/EmbyNext/Admin/Files/"+itoa(sampleFileID), env.adminToken, nil)
	if num(fileDetail["id"]) != sampleFileID || num(fileDetail["movieId"]) != mustInt64(t, env.ipxID) || fileDetail["relativePath"] == "" {
		t.Errorf("file detail = %v", fileDetail)
	}
	if resp, _ := env.do(http.MethodGet, "/EmbyNext/Admin/Files/999999", env.adminToken, nil, ""); resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing file = %d, want 404", resp.StatusCode)
	}

	// Duplicates: introduce duplicate code, title+year and file identity.
	abfID := mustInt64(t, env.abfID)
	ipxID := mustInt64(t, env.ipxID)
	if err := env.db.ExecWrite(ctx, "UPDATE movies SET code='IPX-967', title='示例影片 IPX-967', year=2024 WHERE id=?", abfID); err != nil {
		t.Fatal(err)
	}
	var ipxFileID, abfFileID int64
	if err := env.db.QueryRow(ctx, "SELECT f.id FROM media_files f JOIN resources r ON r.id=f.resource_id WHERE r.movie_id=? ORDER BY f.id LIMIT 1", ipxID).Scan(&ipxFileID); err != nil {
		t.Fatal(err)
	}
	if err := env.db.QueryRow(ctx, "SELECT f.id FROM media_files f JOIN resources r ON r.id=f.resource_id WHERE r.movie_id=? ORDER BY f.id LIMIT 1", abfID).Scan(&abfFileID); err != nil {
		t.Fatal(err)
	}
	if err := env.db.ExecWrite(ctx, "UPDATE media_files SET file_name='dup.strm', size_bytes=12345 WHERE id IN (?,?)", ipxFileID, abfFileID); err != nil {
		t.Fatal(err)
	}
	dups := env.getJSON("/EmbyNext/Admin/Duplicates", env.adminToken, map[string][]string{"Limit": {"10"}})
	if num(dups["limit"]) != 10 || dups["generatedAt"] == "" {
		t.Errorf("duplicates meta = %v", dups)
	}
	codeSec := dups["code"].(map[string]any)
	if num(codeSec["totalGroups"]) != 1 {
		t.Fatalf("code duplicates = %v", codeSec)
	}
	codeGroup := codeSec["groups"].([]any)[0].(map[string]any)
	if codeGroup["key"] != "ipx-967" || num(codeGroup["count"]) != 2 || len(codeGroup["items"].([]any)) != 2 {
		t.Errorf("code group = %v", codeGroup)
	}
	titleSec := dups["title"].(map[string]any)
	if num(titleSec["totalGroups"]) != 1 {
		t.Fatalf("title duplicates = %v", titleSec)
	}
	titleGroup := titleSec["groups"].([]any)[0].(map[string]any)
	if num(titleGroup["year"]) != 2024 || num(titleGroup["count"]) != 2 || titleGroup["key"] != "示例影片 ipx-967" {
		t.Errorf("title group = %v", titleGroup)
	}
	fileSec := dups["file"].(map[string]any)
	if num(fileSec["totalGroups"]) != 1 {
		t.Fatalf("file duplicates = %v", fileSec)
	}
	fileGroup := fileSec["groups"].([]any)[0].(map[string]any)
	fileItems := fileGroup["items"].([]any)
	if fileGroup["key"] != "dup.strm" || num(fileGroup["count"]) != 2 || len(fileItems) != 2 {
		t.Errorf("file group = %v", fileGroup)
	}
	for _, raw := range fileItems {
		fi := raw.(map[string]any)
		if fi["fileName"] != "dup.strm" || num(fi["sizeBytes"]) != 12345 || fi["relativePath"] == "" {
			t.Errorf("dup file item = %v", fi)
		}
	}
	// Out-of-range limit is clamped.
	clamped := env.getJSON("/EmbyNext/Admin/Duplicates", env.adminToken, map[string][]string{"Limit": {"500"}})
	if num(clamped["limit"]) != 100 {
		t.Errorf("clamped limit = %v", clamped["limit"])
	}
}

func TestAdminStorageSettingsLogs(t *testing.T) {
	env := newTestEnv(t, 0)
	ctx := context.Background()

	// Storage.
	st := env.getJSON("/EmbyNext/Admin/Storage", env.adminToken, nil)
	libs := st["libraries"].([]any)
	if len(libs) != 1 {
		t.Fatalf("storage libraries = %v", libs)
	}
	lib := libs[0].(map[string]any)
	if lib["name"] != "影片" || lib["exists"] != true || num(lib["movies"]) != 2 || num(lib["files"]) != 4 {
		t.Errorf("storage library = %v", lib)
	}
	disk, ok := lib["disk"].(map[string]any)
	if !ok || num(disk["totalBytes"]) <= 0 || num(disk["freeBytes"]) < 0 || disk["error"] != nil {
		t.Errorf("storage disk = %v", lib["disk"])
	}
	cache := st["cache"].(map[string]any)
	if num(cache["limitBytes"]) != 8<<20 {
		t.Errorf("storage cache = %v", cache)
	}
	dbInfo := st["database"].(map[string]any)
	if num(dbInfo["bytes"]) <= 0 || dbInfo["path"] == "" {
		t.Errorf("storage database = %v", dbInfo)
	}
	totals := st["totals"].(map[string]any)
	if num(totals["movies"]) != 2 || num(totals["files"]) != 4 || num(totals["versions"]) != 3 || num(totals["resources"]) != 4 {
		t.Errorf("storage totals = %v", totals)
	}
	if st["logs"].(map[string]any)["dir"] != env.cfg.LogDir {
		t.Errorf("storage logs = %v", st["logs"])
	}

	// Settings.
	settings := env.getJSON("/EmbyNext/Admin/Settings", env.adminToken, nil)
	if settings["serverName"] != "EmbyNext" || num(settings["imageCacheLimitMB"]) != 8 || settings["scanOnStart"] != false {
		t.Errorf("default settings = %v", settings)
	}
	sys := settings["system"].(map[string]any)
	if sys["serverId"] != env.srv.ServerID() || sys["dataDir"] != env.cfg.DataDir || num(sys["libraryCount"]) != 1 {
		t.Errorf("settings system = %v", sys)
	}
	resp, data := env.doJSON(http.MethodPut, "/EmbyNext/Admin/Settings", env.adminToken, map[string]any{
		"serverName":        "  我的影院  ",
		"imageCacheLimitMB": 16,
		"scanOnStart":       true,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT settings = %d %s", resp.StatusCode, data)
	}
	updated := decodeMap(t, data)
	if updated["serverName"] != "我的影院" || num(updated["imageCacheLimitMB"]) != 16 || updated["scanOnStart"] != true {
		t.Errorf("updated settings = %v", updated)
	}
	if num(updated["system"].(map[string]any)["imageCacheLimitBytes"]) != 16<<20 {
		t.Errorf("updated cache limit bytes = %v", updated["system"])
	}
	pub := env.getJSON("/System/Info/Public", "", nil)
	if pub["ServerName"] != "我的影院" {
		t.Errorf("public server name = %v", pub["ServerName"])
	}
	branding := env.getJSON("/Branding/Configuration", "", nil)
	if branding["ServerName"] != "我的影院" {
		t.Errorf("branding server name = %v", branding["ServerName"])
	}
	status := env.getJSON("/EmbyNext/Admin/Status", env.adminToken, nil)
	if num(status["cacheLimitBytes"]) != 16<<20 {
		t.Errorf("status cache limit = %v", status["cacheLimitBytes"])
	}
	if v, err := env.db.Setting(ctx, "scan_on_start"); err != nil || v != "1" {
		t.Errorf("stored scan_on_start = %q err=%v", v, err)
	}
	if v, err := env.db.Setting(ctx, "server_name"); err != nil || v != "我的影院" {
		t.Errorf("stored server_name = %q err=%v", v, err)
	}
	// Persisted settings apply to a new Server instance on the same DB.
	img2, err := images.New(filepath.Join(env.cfg.CacheDir, "images"), env.cfg.ImageCacheBytes, env.cfg.ImageMaxDimension)
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := emby.New(env.cfg, env.db, env.sc, img2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, limit := img2.Stats(); limit != 16<<20 {
		t.Errorf("runtime cache limit after reloaded New = %d, want %d", limit, int64(16<<20))
	}
	ts2 := httptest.NewServer(reloaded.Handler())
	defer ts2.Close()
	r2, err := http.Get(ts2.URL + "/System/Info/Public")
	if err != nil {
		t.Fatal(err)
	}
	var pub2 map[string]any
	_ = json.NewDecoder(r2.Body).Decode(&pub2)
	r2.Body.Close()
	if pub2["ServerName"] != "我的影院" {
		t.Errorf("reloaded server name = %v", pub2["ServerName"])
	}

	for _, b := range []map[string]any{
		{},
		{"serverName": "  "},
		{"serverName": strings.Repeat("长", 81)},
		{"imageCacheLimitMB": 4},
		{"imageCacheLimitMB": 99999},
	} {
		if resp, _ := env.doJSON(http.MethodPut, "/EmbyNext/Admin/Settings", env.adminToken, b); resp.StatusCode != http.StatusBadRequest {
			t.Errorf("PUT settings %v = %d, want 400", b, resp.StatusCode)
		}
	}

	// Logs: missing file yields an empty successful response.
	emptyLogs := env.getJSON("/EmbyNext/Admin/Logs", env.adminToken, nil)
	if num(emptyLogs["sizeBytes"]) != 0 || len(emptyLogs["lines"].([]any)) != 0 {
		t.Errorf("empty logs = %v", emptyLogs)
	}
	logPath := filepath.Join(env.cfg.LogDir, "emby-next.log")
	content := strings.Join([]string{
		`time=2026-01-01T00:00:00Z level=INFO msg="server started" addr=:8097`,
		`time=2026-01-01T00:00:01Z level=WARN msg="NFO read failed" path=a`,
		`time=2026-01-01T00:00:02Z level=ERROR msg="scan failed" error="boom"`,
		`time=2026-01-01T00:00:03Z level=ERROR msg="another error" error="scan timeout"`,
	}, "\n") + "\n"
	if err := os.WriteFile(logPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	logs := env.getJSON("/EmbyNext/Admin/Logs", env.adminToken, map[string][]string{"tail": {"2"}})
	if num(logs["matched"]) != 4 || len(logs["lines"].([]any)) != 2 || num(logs["sizeBytes"]) <= 0 {
		t.Errorf("logs tail = %v", logs)
	}
	lines := logs["lines"].([]any)
	if !strings.Contains(lines[1].(string), "scan timeout") {
		t.Errorf("log tail lines = %v", lines)
	}
	errorsOnly := env.getJSON("/EmbyNext/Admin/Logs", env.adminToken, map[string][]string{"level": {"error"}, "tail": {"500"}})
	if num(errorsOnly["matched"]) != 2 {
		t.Errorf("error logs = %v", errorsOnly)
	}
	filtered := env.getJSON("/EmbyNext/Admin/Logs", env.adminToken, map[string][]string{"level": {"warn"}, "q": {"nfo"}})
	if num(filtered["matched"]) != 1 {
		t.Errorf("filtered logs = %v", filtered)
	}
	searched := env.getJSON("/EmbyNext/Admin/Logs", env.adminToken, map[string][]string{"q": {"scan"}})
	if num(searched["matched"]) != 2 {
		t.Errorf("searched logs = %v", searched)
	}
	if resp, _ := env.do(http.MethodGet, "/EmbyNext/Admin/Logs?level=bogus", env.adminToken, nil, ""); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad log level = %d, want 400", resp.StatusCode)
	}
}
