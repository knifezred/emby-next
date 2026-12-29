package emby_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/knifezred/emby-next/internal/config"
	"github.com/knifezred/emby-next/internal/emby"
	"github.com/knifezred/emby-next/internal/images"
	"github.com/knifezred/emby-next/internal/scanner"
	"github.com/knifezred/emby-next/internal/store"
)

// TestBrowseSeventyThousandMovies seeds 70,000 movies and verifies paging around
// item 60,000 plus search, mirroring the plan's large-library acceptance check.
// Run with EMBYNEXT_PERF=1 go test ./internal/emby -run TestBrowseSeventyThousandMovies -v
func TestBrowseSeventyThousandMovies(t *testing.T) {
	if os.Getenv("EMBYNEXT_PERF") != "1" {
		t.Skip("set EMBYNEXT_PERF=1 to run the 70k-movie browse benchmark")
	}
	const total = 70000
	tmp := t.TempDir()
	cfg := config.Default()
	cfg.DataDir = filepath.Join(tmp, "data")
	cfg.CacheDir = filepath.Join(cfg.DataDir, "cache")
	cfg.LogDir = filepath.Join(cfg.DataDir, "logs")
	cfg.DBPath = filepath.Join(cfg.DataDir, "emby-next.db")
	cfg.ScanBatchSize = 500
	if err := cfg.PrepareDirs(); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	libPath := filepath.Join(tmp, "library")
	if err := os.MkdirAll(libPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := db.SyncLibraries(ctx, []store.Library{{Name: "Large", Path: libPath, Type: "movies"}}); err != nil {
		t.Fatal(err)
	}
	libs, _ := db.ListLibraries(ctx)
	libID := libs[0].ID
	admin, err := db.CreateUser(ctx, "admin", "adminpass", true)
	if err != nil {
		t.Fatal(err)
	}

	seedStart := time.Now()
	err = db.Write(func(ctx context.Context, tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, `INSERT INTO movies(library_id, dir_path, dir_key, has_nfo, code, title, sort_title, year, rating, genres, created_at, updated_at)
			VALUES(?,?,?,1,?,?,?,?,?,?,?,?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		vd, err := tx.PrepareContext(ctx, `INSERT INTO versions(movie_id, name, normalized, sort_order) VALUES(?,?,?,0)`)
		if err != nil {
			return err
		}
		defer vd.Close()
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		for i := 1; i <= total; i++ {
			code := fmt.Sprintf("PERF-%06d", i)
			title := fmt.Sprintf("性能测试影片 %06d", i)
			dir := fmt.Sprintf("perf/%s", code)
			ts := base.Add(time.Duration(i) * time.Second).Format("2006-01-02T15:04:05.000Z")
			year := 2000 + i%25
			res, err := stmt.ExecContext(ctx, libID, filepath.Join(libPath, dir), dir, code, title, title, year, float64(i%100)/10.0, "剧情\x1f测试", ts, ts)
			if err != nil {
				return err
			}
			mid, _ := res.LastInsertId()
			if _, err := vd.ExecContext(ctx, mid, "默认", "default"); err != nil {
				return err
			}
		}
		// Give the last 200 items resume positions to exercise Resume.
		ud, err := tx.PrepareContext(ctx, `INSERT INTO user_data(user_id, movie_id, favorite, played, play_count, position_ticks, last_played_at, updated_at) VALUES(?,?,?,0,0,?,?,?)`)
		if err != nil {
			return err
		}
		defer ud.Close()
		for i := total - 199; i <= total; i++ {
			rows, err := tx.QueryContext(ctx, "SELECT id FROM movies WHERE dir_key = ?", fmt.Sprintf("perf/PERF-%06d", i))
			if err != nil {
				return err
			}
			var mid int64
			if rows.Next() {
				_ = rows.Scan(&mid)
			}
			rows.Close()
			if mid == 0 {
				continue
			}
			ts := base.Add(time.Duration(i) * time.Second).Format("2006-01-02T15:04:05.000Z")
			if _, err := ud.ExecContext(ctx, admin.ID, mid, 0, 12_000_000, ts, ts); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Logf("seeded %d movies in %v", total, time.Since(seedStart))

	sc := scanner.New(db, cfg, nil)
	img, err := images.New(filepath.Join(cfg.CacheDir, "images"), cfg.ImageCacheBytes, cfg.ImageMaxDimension)
	if err != nil {
		t.Fatal(err)
	}
	srv, err := emby.New(cfg, db, sc, img, nil)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Login.
	loginBody := `{"Username":"admin","Pw":"adminpass"}`
	resp, err := http.Post(ts.URL+"/emby/Users/AuthenticateByName", "application/json", stringsReader(loginBody))
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	var auth struct {
		AccessToken string
		User        struct{ Id string }
	}
	if err := json.Unmarshal(data, &auth); err != nil {
		t.Fatal(err)
	}
	if auth.AccessToken == "" {
		t.Fatalf("login failed: %s", data)
	}
	token := auth.AccessToken
	uid := fmt.Sprintf("%d", admin.ID)

	get := func(path string) (int, []byte, time.Duration) {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+path, nil)
		req.Header.Set("X-Emby-Token", token)
		start := time.Now()
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, b, time.Since(start)
	}

	// Page around item 60,000.
	status, body, dur := get(fmt.Sprintf("/emby/Users/%s/Items?Recursive=true&IncludeItemTypes=Movie&SortBy=SortName&SortOrder=Ascending&StartIndex=59950&Limit=100", uid))
	if status != 200 {
		t.Fatalf("page status %d: %s", status, body)
	}
	var page struct {
		Items []struct {
			Id, Name string
		}
		TotalRecordCount int
		StartIndex       int
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatal(err)
	}
	if page.TotalRecordCount != total {
		t.Fatalf("total = %d, want %d", page.TotalRecordCount, total)
	}
	if len(page.Items) != 100 {
		t.Fatalf("page len = %d, want 100", len(page.Items))
	}
	seen := map[string]bool{}
	for _, it := range page.Items {
		if seen[it.Id] {
			t.Fatalf("duplicate id %s in page", it.Id)
		}
		seen[it.Id] = true
	}
	t.Logf("page StartIndex=59950 Limit=100 took %v, first=%s", dur, page.Items[0].Name)

	// Adjacent page has no overlap (跨页无明显重复和缺失).
	status2, body2, dur2 := get(fmt.Sprintf("/emby/Users/%s/Items?Recursive=true&IncludeItemTypes=Movie&SortBy=SortName&SortOrder=Ascending&StartIndex=60050&Limit=100", uid))
	if status2 != 200 {
		t.Fatalf("next page status %d", status2)
	}
	var page2 struct {
		Items []struct {
			Id, Name string
		}
	}
	_ = json.Unmarshal(body2, &page2)
	for _, it := range page2.Items {
		if seen[it.Id] {
			t.Fatalf("overlap id %s between adjacent pages", it.Id)
		}
	}
	if len(page2.Items) != 100 {
		t.Fatalf("page2 len = %d", len(page2.Items))
	}
	t.Logf("next page took %v, first=%s", dur2, page2.Items[0].Name)

	// Last partial page.
	status3, body3, dur3 := get(fmt.Sprintf("/emby/Users/%s/Items?Recursive=true&IncludeItemTypes=Movie&SortBy=SortName&StartIndex=69950&Limit=100", uid))
	if status3 != 200 {
		t.Fatalf("last page status %d", status3)
	}
	var page3 struct {
		Items []struct{ Id string }
	}
	_ = json.Unmarshal(body3, &page3)
	if len(page3.Items) != 50 {
		t.Fatalf("last page len = %d, want 50", len(page3.Items))
	}
	t.Logf("last page took %v", dur3)

	// Latest, resume, counts, search latency.
	_, _, durLatest := get(fmt.Sprintf("/emby/Users/%s/Items/Latest?Limit=30", uid))
	statusR, bodyR, durResume := get(fmt.Sprintf("/emby/Users/%s/Items/Resume?Limit=30", uid))
	if statusR != 200 {
		t.Fatalf("resume status %d", statusR)
	}
	var resume struct {
		Items            []map[string]any
		TotalRecordCount int
	}
	_ = json.Unmarshal(bodyR, &resume)
	if resume.TotalRecordCount != 200 || len(resume.Items) != 30 {
		t.Errorf("resume total=%d items=%d, want 200/30", resume.TotalRecordCount, len(resume.Items))
	}
	_, _, durSearch := get(fmt.Sprintf("/emby/Users/%s/Items?Recursive=true&IncludeItemTypes=Movie&SearchTerm=%s&Limit=50", uid, url.QueryEscape("性能测试影片 0600")))
	_, _, durCounts := get(fmt.Sprintf("/emby/Users/%s/Items/Counts", uid))
	t.Logf("latest=%v resume=%v search=%v counts=%v", durLatest, durResume, durSearch, durCounts)

	// Memory snapshot.
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	t.Logf("memory after browsing: Alloc=%.1fMiB HeapInuse=%.1fMiB Sys=%.1fMiB Goroutines=%d", float64(ms.Alloc)/(1<<20), float64(ms.HeapInuse)/(1<<20), float64(ms.Sys)/(1<<20), runtime.NumGoroutine())
}

// small helpers to avoid extra imports at top.
func stringsReader(s string) io.Reader { return &sr{s: s} }

type sr struct {
	s string
	i int
}

func (r *sr) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.i:])
	r.i += n
	return n, nil
}
