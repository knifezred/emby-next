package main

import (
	"path/filepath"
	"testing"
)

func TestScanExitStatus(t *testing.T) {
	for _, missing := range []bool{false, true} {
		root := t.TempDir()
		want := 0
		if missing {
			root = filepath.Join(root, "missing")
			want = 1
		}
		code := runScanCommand([]string{"-data", t.TempDir(), "-library", "Movies=" + root})
		if code != want {
			t.Fatalf("missing=%v: exit code %d, want %d", missing, code, want)
		}
	}
}
