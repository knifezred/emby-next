package scanner

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/knifezred/emby-next/internal/config"
	"github.com/knifezred/emby-next/internal/store"
)

func TestScanReservation(t *testing.T) {
	sc, db, lib, _ := newTestScanner(t)
	ctx := t.Context()
	done := make(chan error, 1)
	// Hold the writer so the first run cannot finish during the assertions.
	err := db.Write(func(_ context.Context, _ *sql.Tx) error {
		if !sc.StartScanAll(ctx, func(_ []ScanResult, err error) { done <- err }) {
			return errors.New("first scan rejected")
		}
		if !sc.Running() || sc.StartScanAll(ctx, nil) {
			return errors.New("duplicate async scan admitted")
		}
		if _, err := sc.ScanAll(ctx); !errors.Is(err, ErrScanRunning) {
			return errors.New("duplicate full scan admitted")
		}
		if r := sc.ScanLibrary(ctx, lib); r.Status != StatusAborted {
			return errors.New("duplicate library scan admitted")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("scan did not finish")
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newTestScanner(t *testing.T) (*Scanner, *store.DB, store.Library, string) {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	libPath := filepath.Join(dir, "lib")
	if err := os.MkdirAll(libPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := db.SyncLibraries(context.Background(), []store.Library{{Name: "Test", Path: libPath, Type: "movies"}}); err != nil {
		t.Fatal(err)
	}
	libs, err := db.ListLibraries(context.Background())
	if err != nil || len(libs) != 1 {
		t.Fatalf("libraries: %v %v", libs, err)
	}
	cfg := config.Default()
	sc := New(db, cfg, nil)
	return sc, db, libs[0], libPath
}

func TestScanLifecycleAndStableIDs(t *testing.T) {
	sc, db, lib, libPath := newTestScanner(t)
	ctx := context.Background()

	ipx := filepath.Join(libPath, "日本有码", "IPX", "IPX-967")
	for _, s := range []string{"ltx", "ltx-2", "中文字幕"} {
		writeFile(t, filepath.Join(ipx, "IPX-967-"+s+".strm"), "")
	}
	writeFile(t, filepath.Join(ipx, "movie.nfo"), sampleNFOFor("IPX-967", "IPX 示例"))
	writeFile(t, filepath.Join(ipx, "poster.jpg"), "poster-bytes")
	writeFile(t, filepath.Join(ipx, "thumb.jpg"), "thumb-bytes")
	writeFile(t, filepath.Join(ipx, "fanart.jpg"), "fanart-bytes")

	abf := filepath.Join(libPath, "ABF", "ABF-403")
	writeFile(t, filepath.Join(abf, "ABF-403.strm"), "")

	// Keep the removal case below on a live branch. Empty branches are
	// protected separately by TestRescanEmptyBranch.
	anom := filepath.Join(libPath, "IPX-100")
	writeFile(t, filepath.Join(anom, "IPX-100-ltx-CD1.strm"), "")
	writeFile(t, filepath.Join(anom, "IPX-100-ltx-CD3.strm"), "")
	writeFile(t, filepath.Join(anom, "IPX-100-ltx-2.strm"), "")

	res := sc.ScanLibrary(ctx, lib)
	if res.Status != StatusCompleted {
		t.Fatalf("scan 1 status = %s, error = %s", res.Status, res.Error)
	}
	if res.Added != 3 || res.Updated != 0 || res.DirsSeen != 3 || res.DirsSkipped != 0 {
		t.Errorf("scan 1 result = %+v", res)
	}
	stats, err := db.GlobalStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if stats.Movies != 3 || stats.Versions != 4 || stats.Resources != 6 || stats.Files != 7 {
		t.Errorf("stats after scan 1 = %+v", stats)
	}
	if stats.SegmentedResources != 1 || stats.SegmentedAnomalies != 1 {
		t.Errorf("segment stats = %+v", stats)
	}
	if stats.MissingNFO != 2 || stats.MissingPoster != 2 {
		t.Errorf("missing stats = %+v", stats)
	}

	// Verify IPX-967 structure: 1 movie, 2 versions, 3 resources, 3 files.
	movieID := movieIDByDir(t, db, lib.ID, "日本有码/IPX/IPX-967")
	var title string
	var rating *float64
	var nfoNum, code string
	if err := db.QueryRow(ctx, "SELECT title, rating, nfo_num, code FROM movies WHERE id = ?", movieID).Scan(&title, &rating, &nfoNum, &code); err != nil {
		t.Fatal(err)
	}
	if title != "IPX 示例" || rating != nil || nfoNum != "IPX-967" || code != "IPX-967" {
		t.Errorf("movie fields title=%q rating=%v nfo=%q code=%q", title, rating, nfoNum, code)
	}
	versionsBefore := versionIDs(t, db, movieID)
	if len(versionsBefore) != 2 {
		t.Fatalf("versions = %v", versionsBefore)
	}
	resourceIDsBefore, fileIDsBefore := resourceAndFileIDs(t, db, movieID)
	if len(resourceIDsBefore) != 3 || len(fileIDsBefore) != 3 {
		t.Fatalf("resources=%v files=%v", resourceIDsBefore, fileIDsBefore)
	}

	// Empty-string STRM files must never be opened / interpreted; size is 0.

	// Second scan: fully incremental skip, IDs unchanged.
	res2 := sc.ScanLibrary(ctx, lib)
	if res2.Status != StatusCompleted || res2.DirsSeen != 3 || res2.DirsSkipped != 3 || res2.Added != 0 || res2.Updated != 0 {
		t.Errorf("scan 2 result = %+v", res2)
	}
	if id := movieIDByDir(t, db, lib.ID, "日本有码/IPX/IPX-967"); id != movieID {
		t.Errorf("movie id changed: %d -> %d", movieID, id)
	}

	// Add ltx-3: resources 4, versions still 2, movie 1; existing IDs stay.
	writeFile(t, filepath.Join(ipx, "IPX-967-ltx-3.strm"), "")
	res3 := sc.ScanLibrary(ctx, lib)
	if res3.Status != StatusCompleted || res3.Updated != 1 || res3.DirsSkipped != 2 {
		t.Errorf("scan 3 result = %+v", res3)
	}
	stats, _ = db.GlobalStats(ctx)
	if stats.Movies != 3 || stats.Versions != 4 || stats.Resources != 7 || stats.Files != 8 {
		t.Errorf("stats after adding ltx-3 = %+v", stats)
	}
	if id := movieIDByDir(t, db, lib.ID, "日本有码/IPX/IPX-967"); id != movieID {
		t.Errorf("movie id changed after add: %d -> %d", movieID, id)
	}
	for id := range versionsBefore {
		if !containsID(versionIDs(t, db, movieID), id) {
			t.Errorf("version id %d lost after add", id)
		}
	}
	resAfterAdd, filesAfterAdd := resourceAndFileIDs(t, db, movieID)
	for id := range resourceIDsBefore {
		if !resAfterAdd[id] {
			t.Errorf("resource id %d lost after add", id)
		}
	}
	for id := range fileIDsBefore {
		if !filesAfterAdd[id] {
			t.Errorf("file id %d lost after add", id)
		}
	}
	if len(resAfterAdd) != 4 || len(filesAfterAdd) != 4 {
		t.Errorf("after add resources=%d files=%d", len(resAfterAdd), len(filesAfterAdd))
	}

	// Remove ltx-3 again: count returns to 3, original IDs stable.
	if err := os.Remove(filepath.Join(ipx, "IPX-967-ltx-3.strm")); err != nil {
		t.Fatal(err)
	}
	res4 := sc.ScanLibrary(ctx, lib)
	if res4.Status != StatusCompleted {
		t.Fatalf("scan 4 = %+v", res4)
	}
	resAfterRemove, filesAfterRemove := resourceAndFileIDs(t, db, movieID)
	for id := range resourceIDsBefore {
		if !resAfterRemove[id] {
			t.Errorf("resource id %d lost after remove", id)
		}
	}
	for id := range fileIDsBefore {
		if !filesAfterRemove[id] {
			t.Errorf("file id %d lost after remove", id)
		}
	}
	if len(resAfterRemove) != 3 || len(filesAfterRemove) != 3 {
		t.Errorf("after remove resources=%d files=%d", len(resAfterRemove), len(filesAfterRemove))
	}

	// Metadata edit (NFO title change) is picked up by signature change.
	writeFile(t, filepath.Join(ipx, "movie.nfo"), sampleNFOFor("IPX-967", "修改后的标题"))
	res5 := sc.ScanLibrary(ctx, lib)
	if res5.Status != StatusCompleted || res5.Updated != 1 {
		t.Errorf("scan 5 = %+v", res5)
	}
	_ = db.QueryRow(ctx, "SELECT title FROM movies WHERE id = ?", movieID).Scan(&title)
	if title != "修改后的标题" {
		t.Errorf("title after nfo edit = %q", title)
	}

	// A file removed from a dir is dropped while the movie and others remain.
	if err := os.Remove(filepath.Join(ipx, "IPX-967-中文字幕.strm")); err != nil {
		t.Fatal(err)
	}
	if r := sc.ScanLibrary(ctx, lib); r.Status != StatusCompleted {
		t.Fatalf("scan 6 = %+v", r)
	}
	stats, _ = db.GlobalStats(ctx)
	if stats.Movies != 3 || stats.Versions != 3 || stats.Resources != 5 || stats.Files != 6 {
		t.Errorf("stats after removing resource = %+v", stats)
	}

	// Removing a movie directory removes that movie but keeps the rest.
	if err := os.RemoveAll(anom); err != nil {
		t.Fatal(err)
	}
	res7 := sc.ScanLibrary(ctx, lib)
	if res7.Status != StatusCompleted || res7.Removed != 1 {
		t.Errorf("scan 7 = %+v", res7)
	}

	// Abnormal empty library: remove the rest; scan must abort and preserve index.
	if err := os.RemoveAll(filepath.Join(libPath, "日本有码")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(abf); err != nil {
		t.Fatal(err)
	}
	before, _ := db.GlobalStats(ctx)
	res8 := sc.ScanLibrary(ctx, lib)
	if res8.Status != StatusAborted {
		t.Errorf("scan 8 status = %s, want aborted", res8.Status)
	}
	after, _ := db.GlobalStats(ctx)
	if before != after || after.Movies != 2 {
		t.Errorf("empty scan cleared index: before=%+v after=%+v", before, after)
	}

	// Unreachable library root also preserves the index.
	if err := os.RemoveAll(libPath); err != nil {
		t.Fatal(err)
	}
	res9 := sc.ScanLibrary(ctx, lib)
	if res9.Status != StatusAborted {
		t.Errorf("scan 9 status = %s, want aborted", res9.Status)
	}
	final, _ := db.GlobalStats(ctx)
	if final.Movies != 2 {
		t.Errorf("unreachable scan cleared index: %+v", final)
	}
}

func sampleNFOFor(num, title string) string {
	return `<?xml version="1.0" encoding="utf-8"?>
<movie>
  <title>` + title + `</title>
  <num>` + num + `</num>
  <rating></rating>
  <year>2024</year>
  <premiered>2024-01-02</premiered>
  <runtime>100</runtime>
  <plot>测试简介</plot>
  <actor><name>演员A</name><role>角色A</role><order>1</order><uniqueid type="imdb">nm1</uniqueid></actor>
</movie>`
}

func movieIDByDir(t *testing.T, db *store.DB, libID int64, dirKey string) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(context.Background(), "SELECT id FROM movies WHERE library_id = ? AND dir_key = ?", libID, dirKey).Scan(&id); err != nil {
		t.Fatalf("movie %s: %v", dirKey, err)
	}
	return id
}

func versionIDs(t *testing.T, db *store.DB, movieID int64) map[int64]bool {
	t.Helper()
	rows, err := db.Query(context.Background(), "SELECT id FROM versions WHERE movie_id = ?", movieID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out[id] = true
	}
	return out
}

func resourceAndFileIDs(t *testing.T, db *store.DB, movieID int64) (map[int64]bool, map[int64]bool) {
	t.Helper()
	ctx := context.Background()
	res := map[int64]bool{}
	rows, err := db.Query(ctx, "SELECT id FROM resources WHERE movie_id = ?", movieID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		res[id] = true
	}
	rows.Close()
	files := map[int64]bool{}
	frows, err := db.Query(ctx, `SELECT f.id FROM media_files f JOIN resources r ON r.id = f.resource_id WHERE r.movie_id = ?`, movieID)
	if err != nil {
		t.Fatal(err)
	}
	for frows.Next() {
		var id int64
		if err := frows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		files[id] = true
	}
	frows.Close()
	return res, files
}

func containsID(m map[int64]bool, id int64) bool { return m[id] }
