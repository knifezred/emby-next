package images

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheRestartBeforeStats(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "poster.png")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 160, 240))); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	cacheDir := filepath.Join(dir, "cache")
	first, err := New(cacheDir, 1<<20, 480)
	if err != nil {
		t.Fatal(err)
	}
	old, err := first.Get(src, "image/png", "v1", 80, 0)
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(old.Path)
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(old.Path, past, past); err != nil {
		t.Fatal(err)
	}

	second, err := New(cacheDir, st.Size()+1, 480)
	if err != nil {
		t.Fatal(err)
	}
	current, err := second.Get(src, "image/png", "v2", 80, 0)
	if err != nil {
		t.Fatal(err)
	}
	count, reported, limit := second.Stats()
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || len(entries) != 1 || entries[0].Name() != filepath.Base(current.Path) {
		t.Fatalf("expected only newest rendition, got %v (reported %d)", entries, count)
	}
	info, err := entries[0].Info()
	if err != nil {
		t.Fatal(err)
	}
	if actual := info.Size(); actual > limit || actual != reported {
		t.Fatalf("actual=%d reported=%d limit=%d", actual, reported, limit)
	}
	third, err := New(cacheDir, st.Size()-1, 480)
	if err != nil {
		t.Fatal(err)
	}
	if n, size, _ := third.Stats(); n != 0 || size != 0 {
		t.Fatalf("reduced restart budget ignored: %d files %d bytes", n, size)
	}
}

func TestCacheSetLimitUpdatesBudget(t *testing.T) {
	c, err := New(t.TempDir(), 1<<20, 64)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, limit := c.Stats(); limit != 1<<20 {
		t.Fatalf("initial limit = %d", limit)
	}
	c.SetLimit(2 << 20)
	if _, _, limit := c.Stats(); limit != 2<<20 {
		t.Fatalf("limit after SetLimit = %d", limit)
	}
	c.SetLimit(0) // non-positive values are ignored
	if _, _, limit := c.Stats(); limit != 2<<20 {
		t.Fatalf("limit after invalid SetLimit = %d", limit)
	}
}

func TestCacheGetOpenAndMemoryStats(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "poster.png")
	f, err := os.Create(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, image.NewRGBA(image.Rect(0, 0, 160, 240))); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	c, err := New(filepath.Join(dir, "cache"), 1<<20, 480)
	if err != nil {
		t.Fatal(err)
	}
	res, handle, err := c.GetOpen(src, "image/png", "v1", 80, 0)
	if err != nil {
		t.Fatal(err)
	}
	if handle == nil {
		t.Fatal("expected open handle")
	}
	defer handle.Close()
	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(handle); err != nil || buf.Len() == 0 {
		t.Fatalf("read opened rendition: len=%d err=%v", buf.Len(), err)
	}
	if res.Path == src {
		t.Fatalf("expected resized rendition, got source path")
	}
	files, size, _ := c.Stats()
	if files != 1 || size <= 0 {
		t.Fatalf("stats files=%d size=%d", files, size)
	}
	if err := c.Clear(); err != nil {
		t.Fatal(err)
	}
	if files, size, _ := c.Stats(); files != 0 || size != 0 {
		t.Fatalf("stats after clear files=%d size=%d", files, size)
	}
}
