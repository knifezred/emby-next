package emby_test

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

func TestMixedLibraryRescanAndLargePages(t *testing.T) {
	env := newTestEnv(t, 0)
	ctx := context.Background()
	// The environment already contains two movies, with 3 and 1 resources.
	patterns := [][]string{{"ltx", "ltx-2", "中文字幕"}, {"ltx-CD2", "ltx-CD1"}, {"ltx-CD1", "ltx-CD3"}, {"ltx-Part2"}, {"ltx"}}
	files, resources, versions, anomalies := 4, 4, 3, 0
	for i := 0; i < 198; i++ {
		code := fmt.Sprintf("CHK-%04d", i)
		dir := filepath.Join(env.libPath, "sample", code)
		for _, suffix := range patterns[i%5] {
			writeF(t, filepath.Join(dir, code+"-"+suffix+".strm"), nil)
			files++
		}
		if i%5 != 4 {
			writeF(t, filepath.Join(dir, "movie.nfo"), []byte("<movie><num>"+code+"</num><title>Same title</title><rating/></movie>"))
		}
		versions++
		resources++
		if i%5 == 0 {
			versions++
			resources += 2
		}
		if i%5 == 2 {
			anomalies++
		}
	}
	for i := 0; i < 2; i++ {
		runs, err := env.sc.ScanAll(ctx)
		if err != nil || len(runs) != 1 || runs[0].Status != "completed" {
			t.Fatal(runs, err)
		}
		s, err := env.db.GlobalStats(ctx)
		t.Logf("scan %d: %+v, skipped=%d", i+1, s, runs[0].DirsSkipped)
		if err != nil || s.Movies != 200 || int(s.Versions) != versions || int(s.Resources) != resources || int(s.Files) != files || int(s.SegmentedAnomalies) != anomalies || s.SegmentedResources != 80 || s.MissingNFO != 40 || s.MissingPoster != 199 || (i == 1 && runs[0].DirsSkipped != 200) {
			t.Fatal(s, err)
		}
	}
	hits := env.list("SearchTerm=CHK-0002&Limit=10")
	if hits["TotalRecordCount"] != float64(1) {
		t.Fatal("expected one hit for incomplete CD set")
	}
	// Extend the same database to 2,500 rows and verify an exact range across 3 internal chunks.
	err := env.db.Write(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `WITH RECURSIVE seq(i) AS (VALUES(1) UNION ALL SELECT i+1 FROM seq WHERE i<2300)
            INSERT INTO movies(library_id,dir_path,dir_key,title,sort_title,created_at,updated_at)
            SELECT (SELECT min(id) FROM libraries),'fake/'||i,'fake/'||i,'Same title','same title','2026-01-01','2026-01-01' FROM seq`)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range []string{"Ascending", "Descending"} {
		page := env.list("StartIndex=125&Limit=2201&SortBy=Index&SortOrder=" + order)
		ids := itemIDs(page)
		if len(ids) != 2201 || page["TotalRecordCount"] != float64(2500) {
			t.Fatal(len(ids), page["TotalRecordCount"])
		}
		for i, id := range ids {
			want := 126 + i
			if order == "Descending" {
				want = 2375 - i
			}
			if id != fmt.Sprint(want) {
				t.Fatalf("row %d: got %s expected %d", i, id, want)
			}
		}
		t.Logf("%s, %d IDs, %s to %s", order, len(ids), ids[0], ids[len(ids)-1])
	}
}
