package scanner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knifezred/emby-next/internal/store"
)

const firstNFO = `<movie><num>AAA-111</num><uniqueid type="tmdb">111</uniqueid></movie>`

type historyFixture struct {
	sc                            *Scanner
	db                            *store.DB
	lib                           store.Library
	root, dir                     string
	movieID, userID, collectionID int64
}

func newHistoryFixture(t *testing.T) historyFixture {
	t.Helper()
	sc, db, lib, root := newTestScanner(t)
	ctx := context.Background()
	dir := filepath.Join(root, "group", "first")
	writeFile(t, filepath.Join(dir, "AAA-111.strm"), "")
	writeFile(t, filepath.Join(dir, "movie.nfo"), firstNFO)
	writeFile(t, filepath.Join(root, "other", "BBB-222.strm"), "")
	if r := sc.ScanLibrary(ctx, lib); r.Status != StatusCompleted || r.Added != 2 {
		t.Fatal(r)
	}
	id := movieIDByDir(t, db, lib.ID, "group/first")
	u, err := db.CreateUser(ctx, "viewer", "samplepass", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetFavorite(ctx, u.ID, id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetPlayed(ctx, u.ID, id, true); err != nil {
		t.Fatal(err)
	}
	c, err := db.CreateCollection(ctx, "example", u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := db.AddCollectionItems(ctx, c.ID, []int64{id}); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	return historyFixture{sc, db, lib, root, dir, id, u.ID, c.ID}
}

func (f historyFixture) checkHistory(t *testing.T, key string) {
	t.Helper()
	var code, dirKey string
	var n int
	err := f.db.QueryRow(t.Context(), `SELECT m.code,m.dir_key,ud.play_count FROM movies m
		JOIN user_data ud ON ud.movie_id=m.id JOIN collection_items ci ON ci.movie_id=m.id
		WHERE m.id=? AND ud.user_id=? AND ud.played=1 AND ud.favorite=1 AND ci.collection_id=?`,
		f.movieID, f.userID, f.collectionID).Scan(&code, &dirKey, &n)
	if err != nil || code != "AAA-111" || dirKey != key || n != 1 {
		t.Fatalf("history missing or reassigned: %s %s plays=%d err=%v", code, dirKey, n, err)
	}
}

func TestRescanUniqueMovePreservesHistory(t *testing.T) {
	f := newHistoryFixture(t)
	res, files := resourceAndFileIDs(t, f.db, f.movieID)
	if err := os.Rename(f.dir, f.dir+"-renamed"); err != nil {
		t.Fatal(err)
	}
	r := f.sc.ScanLibrary(t.Context(), f.lib)
	if r.Status != StatusCompleted || r.Added != 0 || r.Removed != 0 || r.Updated != 1 {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first-renamed")
	newRes, newFiles := resourceAndFileIDs(t, f.db, f.movieID)
	for id := range res {
		if !newRes[id] {
			t.Fatalf("lost resource %d", id)
		}
	}
	for id := range files {
		if !newFiles[id] {
			t.Fatalf("lost file %d", id)
		}
	}
	var path string
	if err := f.db.QueryRow(t.Context(), "SELECT path FROM media_files WHERE file_name='AAA-111.strm'").Scan(&path); err != nil || path != filepath.Join(f.dir+"-renamed", "AAA-111.strm") {
		t.Fatal(path, err)
	}
	if r = f.sc.ScanLibrary(t.Context(), f.lib); r.DirsSkipped != 2 || r.Status != StatusCompleted {
		t.Fatal(r)
	}
}

func TestRescanConflictingIdentity(t *testing.T) {
	for _, scenario := range []string{"replace", "provider_only", "ambiguous_move", "no_identifier"} {
		t.Run(scenario, func(t *testing.T) {
			f := newHistoryFixture(t)
			if err := os.Rename(f.dir, filepath.Join(filepath.Dir(f.root), "previous")); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "replace":
				writeFile(t, filepath.Join(f.dir, "CCC-333.strm"), "")
				writeFile(t, filepath.Join(f.dir, "movie.nfo"), `<movie><num>CCC-333</num><uniqueid type="tmdb">333</uniqueid></movie>`)
			case "provider_only":
				writeFile(t, filepath.Join(f.dir, "AAA-111.strm"), "")
				writeFile(t, filepath.Join(f.dir, "movie.nfo"), strings.Replace(firstNFO, ">111<", ">9999<", 1))
			case "ambiguous_move":
				for _, suffix := range []string{"-one", "-two"} {
					writeFile(t, filepath.Join(f.dir+suffix, "AAA-111.strm"), "")
					writeFile(t, filepath.Join(f.dir+suffix, "movie.nfo"), firstNFO)
				}
			case "no_identifier":
				writeFile(t, filepath.Join(f.dir+"-other", "AAA-111.strm"), "")
			}
			for i := 0; i < 2; i++ {
				r := f.sc.ScanLibrary(t.Context(), f.lib)
				if r.Status != StatusAborted || !strings.Contains(r.Error, "needs review") {
					t.Fatalf("missing review warning: %+v", r)
				}
				f.checkHistory(t, "group/first")
				stats, err := f.db.GlobalStats(t.Context())
				if err != nil || stats.Movies != 2 || stats.Files != 2 {
					t.Fatalf("unverified move left a duplicate: %+v err=%v", stats, err)
				}
			}
		})
	}
}

func TestFailedNFORetryPreservesIdentity(t *testing.T) {
	f := newHistoryFixture(t)
	nfo := filepath.Join(f.dir, "movie.nfo")
	writeFile(t, nfo, "<movie><num>")
	for range 2 {
		r := f.sc.ScanLibrary(t.Context(), f.lib)
		if r.Status != StatusAborted || r.DirsSkipped != 1 || r.Updated != 0 {
			t.Fatalf("corrupt NFO was accepted or not retried: %+v", r)
		}
		var ids string
		if err := f.db.QueryRow(t.Context(), "SELECT provider_ids FROM movies WHERE id=?", f.movieID).Scan(&ids); err != nil || !strings.Contains(ids, "111") {
			t.Fatal(ids, err)
		}
	}
	writeFile(t, nfo, strings.Replace(firstNFO, ">111<", ">9999<", 1))
	if r := f.sc.ScanLibrary(t.Context(), f.lib); r.Status != StatusAborted {
		t.Fatalf("accepted changed provider: %+v", r)
	}
	writeFile(t, nfo, strings.Replace(firstNFO, "</movie>", "<title>Recovered</title></movie>", 1))
	if r := f.sc.ScanLibrary(t.Context(), f.lib); r.Status != StatusCompleted || r.Updated != 1 {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first")
}

func TestMoveWithDelayedNFO(t *testing.T) {
	f := newHistoryFixture(t)
	newDir := f.dir + "-new"
	if err := os.Rename(f.dir, newDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(newDir, "movie.nfo")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(f.root, "unrelated", "CCC-333.strm"), "")
	r := f.sc.ScanLibrary(t.Context(), f.lib)
	if r.Status != StatusAborted || r.Added != 1 {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first")
	writeFile(t, filepath.Join(newDir, "movie.nfo"), firstNFO)
	r = f.sc.ScanLibrary(t.Context(), f.lib)
	if r.Status != StatusCompleted || r.Updated != 1 || r.Added != 0 {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first-new")
}

func TestEmptyMountCannotBecomeMoveSource(t *testing.T) {
	f := newHistoryFixture(t)
	if err := os.Rename(f.dir, f.dir+"-copy"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(f.dir, 0755); err != nil {
		t.Fatal(err)
	}
	if r := f.sc.ScanLibrary(t.Context(), f.lib); r.Status != StatusAborted || r.Updated+r.Added+r.Removed != 0 {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first")
}

func TestMissingHistoryDoesNotBlockUnrelatedRemoval(t *testing.T) {
	f := newHistoryFixture(t)
	writeFile(t, filepath.Join(f.root, "group", "kept", "CCC-333.strm"), "")
	if r := f.sc.ScanLibrary(t.Context(), f.lib); r.Status != StatusCompleted {
		t.Fatal(r)
	}
	for _, dir := range []string{f.dir, filepath.Join(f.root, "other")} {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
	}
	r := f.sc.ScanLibrary(t.Context(), f.lib)
	if r.Status != StatusAborted || r.Removed != 1 {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first")
	stats, err := f.db.GlobalStats(t.Context())
	if err != nil || stats.Movies != 2 || stats.Files != 2 {
		t.Fatal(stats, err)
	}
}

func TestFileCannotBeReassignedAcrossLibraries(t *testing.T) {
	f := newHistoryFixture(t)
	// Simulate overlapping libraries already persisted by an older version.
	err := f.db.ExecWrite(t.Context(), "INSERT INTO libraries(name,path,created_at,updated_at) VALUES('Nested',?,'','')", filepath.Dir(f.dir))
	if err != nil {
		t.Fatal(err)
	}
	libs, err := f.db.ListLibraries(t.Context())
	if err != nil || len(libs) != 2 {
		t.Fatal(libs, err)
	}
	if r := f.sc.ScanLibrary(t.Context(), libs[1]); r.Status != StatusAborted || r.Added != 0 {
		t.Fatal(r)
	}
	_, files := resourceAndFileIDs(t, f.db, f.movieID)
	if len(files) != 1 {
		t.Fatal(files)
	}
	f.checkHistory(t, "group/first")
}

func TestMissingNFOThenConflictingID(t *testing.T) {
	f := newHistoryFixture(t)
	nfo := filepath.Join(f.dir, "movie.nfo")
	if err := os.Remove(nfo); err != nil {
		t.Fatal(err)
	}
	if r := f.sc.ScanLibrary(t.Context(), f.lib); r.Status != StatusCompleted {
		t.Fatal(r)
	}
	writeFile(t, nfo, strings.Replace(firstNFO, ">111<", ">222<", 1))
	if r := f.sc.ScanLibrary(t.Context(), f.lib); r.Status != StatusAborted {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first")
}

func TestUnnumberedMoviesUseFileNameForReview(t *testing.T) {
	sc, db, lib, root := newTestScanner(t)
	before := filepath.Join(root, "before")
	writeFile(t, filepath.Join(before, "original.strm"), "")
	if r := sc.ScanLibrary(t.Context(), lib); r.Status != StatusCompleted {
		t.Fatal(r)
	}
	if err := os.Rename(before, filepath.Join(root, "moved")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "other", "different.strm"), "")
	r := sc.ScanLibrary(t.Context(), lib)
	if r.Status != StatusAborted || r.Added != 1 || r.Removed != 0 {
		t.Fatal(r)
	}
	movieIDByDir(t, db, lib.ID, "before")
	movieIDByDir(t, db, lib.ID, "other")
}
