package scanner

import (
	"path/filepath"
	"testing"

	"github.com/knifezred/emby-next/internal/config"
	"github.com/knifezred/emby-next/internal/store"
)

func TestCaseDistinctIndependentResources(t *testing.T) {
	inputs := []FileInput{{Name: "AAA-111-ltx.strm"}, {Name: "AAA-111-LTX.strm"}, {Name: "AAA-111-ltx.STRM"}}
	r := GroupFiles("AAA-111", inputs)
	if len(r.Versions) != 1 || len(r.Versions[0].Resources) != len(inputs) {
		t.Fatalf("case-distinct resources: %+v", r)
	}
	keys := map[string]bool{}
	for _, rg := range r.Versions[0].Resources {
		if rg.Segmented || len(rg.Files) != 1 || keys[rg.Key] {
			t.Fatalf("invalid resource: %+v", rg)
		}
		keys[rg.Key] = true
	}
}

// Simulate an existing v1 database even on a case-insensitive filesystem.
func TestMigrateOrdinaryResourceKeys(t *testing.T) {
	sc, db, lib, root := newTestScanner(t)
	ctx := t.Context()
	for _, name := range []string{"AAA-111", "BBB-222"} {
		writeFile(t, filepath.Join(root, name, name+".strm"), "")
	}
	if r := sc.ScanLibrary(ctx, lib); r.Added != 2 || r.Status != StatusCompleted {
		t.Fatal(r)
	}
	mid := movieIDByDir(t, db, lib.ID, "AAA-111")
	res, files := resourceAndFileIDs(t, db, mid)
	if err := db.ExecWrite(ctx, `UPDATE resources SET normalized='single:'||lower(label);
		INSERT INTO media_files(resource_id,path,file_name) SELECT id,'legacy/AAA-111.STRM','AAA-111.STRM' FROM resources WHERE label='AAA-111';
		PRAGMA user_version=1;`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := store.Open(filepath.Join(filepath.Dir(root), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	sc = New(reopened, config.Default(), nil)
	if r := sc.ScanLibrary(ctx, lib); r.Status != StatusCompleted || r.DirsSkipped != 1 || r.Updated != 1 {
		t.Fatal(r)
	}
	newRes, newFiles := resourceAndFileIDs(t, reopened, mid)
	for id := range res {
		if !newRes[id] {
			t.Fatalf("lost original resource %d", id)
		}
	}
	for id := range files {
		if !newFiles[id] {
			t.Fatalf("lost original file %d", id)
		}
	}
	if len(newFiles) != 1 || len(newRes) != 1 {
		t.Fatal(newRes, newFiles)
	}
}
