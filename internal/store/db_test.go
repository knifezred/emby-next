package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWriterRecoversFromPanic(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	err = db.Write(func(ctx context.Context, tx *sql.Tx) error {
		panic("boom")
	})
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("panic error = %v", err)
	}
	// The writer goroutine must still process later writes.
	if err := db.SetSetting(t.Context(), "k", "v"); err != nil {
		t.Fatalf("write after panic failed: %v", err)
	}
	if v, err := db.Setting(t.Context(), "k"); err != nil || v != "v" {
		t.Fatalf("setting = %q err=%v", v, err)
	}
}

func TestWriteCtxCancellationDoesNotCommit(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	started := make(chan struct{})
	release := make(chan struct{})
	blockerDone := make(chan error, 1)
	go func() {
		blockerDone <- db.Write(func(ctx context.Context, tx *sql.Tx) error {
			close(started)
			<-release
			return nil
		})
	}()
	<-started
	ctx, cancel := context.WithCancel(context.Background())
	executed := false
	writeDone := make(chan error, 1)
	go func() {
		writeDone <- db.WriteCtx(ctx, func(ctx context.Context, tx *sql.Tx) error {
			executed = true
			_, err := tx.ExecContext(ctx, "INSERT INTO settings(key, value) VALUES('should-not-exist','1')")
			return err
		})
	}()
	time.Sleep(30 * time.Millisecond)
	cancel()
	select {
	case err := <-writeDone:
		if err == nil {
			t.Fatal("canceled write returned nil")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("canceled write did not return promptly")
	}
	close(release)
	if err := <-blockerDone; err != nil {
		t.Fatalf("blocker write: %v", err)
	}
	// Give the writer a moment to drain the canceled request.
	time.Sleep(50 * time.Millisecond)
	if executed {
		t.Error("canceled request callback ran anyway")
	}
	if v, err := db.Setting(t.Context(), "should-not-exist"); err != nil || v != "" {
		t.Errorf("canceled write persisted: %q err=%v", v, err)
	}
}
