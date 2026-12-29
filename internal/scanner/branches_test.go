package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRescanEmptyBranch(t *testing.T) {
	f := newHistoryFixture(t)
	offline := filepath.Join(filepath.Dir(f.root), "offline")
	for _, dir := range []string{f.dir, filepath.Join(f.root, "other")} {
		// Also cover a branch without any saved state, where the history
		// safeguard by itself would not prevent deletion.
		if err := os.Rename(dir, offline); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		r := f.sc.ScanLibrary(t.Context(), f.lib)
		if r.Status != StatusAborted || r.Removed != 0 {
			t.Fatal(r)
		}
		stats, err := f.db.GlobalStats(t.Context())
		if err != nil || stats.Movies != 2 {
			t.Fatal(stats, err)
		}
		f.checkHistory(t, "group/first")
		if err := os.Remove(dir); err != nil {
			t.Fatal(err)
		}
		if dir == f.dir {
			// The parent still exists and lists successfully, with no children.
			r = f.sc.ScanLibrary(t.Context(), f.lib)
			if r.Status != StatusAborted || r.Removed != 0 {
				t.Fatal(r)
			}
		}
		if err := os.Rename(offline, dir); err != nil {
			t.Fatal(err)
		}
		r = f.sc.ScanLibrary(t.Context(), f.lib)
		if r.Status != StatusCompleted || r.DirsSkipped != 2 || r.Added != 0 {
			t.Fatal(r)
		}
		f.checkHistory(t, "group/first")
	}
}

func TestRescanParentSTRM(t *testing.T) {
	f := newHistoryFixture(t)
	writeFile(t, filepath.Join(f.root, "group", "DDD-444.strm"), "")
	writeFile(t, filepath.Join(f.dir, "extrafanart", "ignored.strm"), "")
	r := f.sc.ScanLibrary(t.Context(), f.lib)
	if r.Status != StatusCompleted || r.Added != 1 || r.Removed != 0 || r.DirsSeen != 3 {
		t.Fatal(r)
	}
	f.checkHistory(t, "group/first")
}
