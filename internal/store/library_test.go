package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestOverlappingLibraryRoots(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	parent := filepath.Join(t.TempDir(), "media")
	child := filepath.Join(parent, "group")
	sync := func(paths ...string) error {
		var libs []Library
		for _, p := range paths {
			libs = append(libs, Library{Name: "Movies", Path: p})
		}
		return db.SyncLibraries(t.Context(), libs)
	}
	if sync(parent, child) == nil {
		t.Fatal("accepted overlapping roots")
	}
	if err := sync(child, parent+"-other"); err != nil {
		t.Fatal(err)
	}
	if sync(parent) == nil {
		t.Fatal("accepted parent of a persisted root")
	}
	if libs, err := db.ListLibraries(t.Context()); err != nil || len(libs) != 2 {
		t.Fatal(libs, err)
	}
}

func TestSyncLibrariesAfterRootChange(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	oldRoot := filepath.Join(dir, "old")
	newRoot := filepath.Join(dir, "moved")
	open := func() *DB {
		db, err := Open(dbPath)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Close() })
		return db
	}
	db := open()
	syncRoot := func(name, path string) []Library {
		t.Helper()
		if err := db.SyncLibraries(ctx, []Library{{Name: name, Path: path}}); err != nil {
			t.Fatal(err)
		}
		libs, err := db.ListLibraries(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return libs
	}
	initial := syncRoot("Movies", oldRoot)
	moved := syncRoot("Movies", newRoot)
	if len(moved) != 2 || moved[0] != initial[0] || moved[1].Name == initial[0].Name || moved[1].Path != newRoot {
		t.Fatalf("root change must not reassign the original library: %+v", moved)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db = open()
	again := syncRoot("Movies", newRoot)
	if len(again) != 2 || again[0] != moved[0] || again[1] != moved[1] {
		t.Fatalf("second sync changed libraries: %+v", again)
	}
	renamed := syncRoot("New name", newRoot)
	if len(renamed) != 2 || renamed[1].Name != "New name" || renamed[1].ID != moved[1].ID {
		t.Fatalf("rename at same path: %+v", renamed)
	}
}
