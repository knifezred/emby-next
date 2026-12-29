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
	u, err := db.CreateUser(ctx, "viewer", "sample", false)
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
			}
		})
	}
}
