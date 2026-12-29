package store

import (
	"context"
	"path/filepath"
	"testing"
)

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
