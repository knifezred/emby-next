// Package images implements the on-demand poster thumbnail cache.
//
// Decoding is serialized (concurrency 1) and cached renditions are bounded by
// a disk budget with LRU eviction based on access time.
package images

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// ErrSourceMissing indicates the source image does not exist.
var ErrSourceMissing = errors.New("source image missing")

// ErrUnsupported indicates the image could not be decoded.
var ErrUnsupported = errors.New("unsupported image")

// Cache stores generated JPEG renditions on disk.
type Cache struct {
	dir      string
	maxBytes int64
	maxDim   int

	mu   sync.Mutex
	size int64

	sem     chan struct{} // decode concurrency 1
	sweepMu sync.Mutex
}

// New creates or opens an image cache directory.
func New(dir string, maxBytes int64, maxDim int) (*Cache, error) {
	if maxDim <= 0 {
		maxDim = 480
	}
	if maxBytes <= 0 {
		maxBytes = 256 << 20
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	c := &Cache{dir: dir, maxBytes: maxBytes, maxDim: maxDim, sem: make(chan struct{}, 1)}
	// Account for existing renditions before exposing the cache to either
	// Get or Stats. The first request after restart may be a cache miss.
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if strings.HasPrefix(d.Name(), "tmp-") && strings.HasSuffix(d.Name(), ".jpg") {
			return os.Remove(path)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		c.size += info.Size()
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("inventory image cache: %w", err)
	}
	c.evictIfNeeded()
	return c, nil
}

// Dir returns the cache directory.
func (c *Cache) Dir() string { return c.dir }

// Result describes a cached rendition (or the source fallback).
type Result struct {
	Path        string
	ContentType string
	Width       int
	Height      int
	FromCache   bool
	Source      bool // true when serving the original file
}

// Get returns a cached rendition of source at most maxW x maxH.
func (c *Cache) Get(sourcePath, contentType, verTag string, maxW, maxH int) (Result, error) {
	srcInfo, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return Result{}, ErrSourceMissing
		}
		return Result{}, err
	}
	if maxW <= 0 || maxW > c.maxDim*4 {
		maxW = 0
	}
	if maxH <= 0 || maxH > c.maxDim*4 {
		maxH = 0
	}
	// No size requested: pass the original through when reasonably small.
	if maxW == 0 && maxH == 0 && srcInfo.Size() <= 3<<20 {
		return Result{Path: sourcePath, ContentType: contentType, FromCache: false, Source: true}, nil
	}
	if maxW == 0 && maxH == 0 {
		maxW, maxH = c.maxDim, c.maxDim
	}

	key := cacheKey(sourcePath, srcInfo.Size(), srcInfo.ModTime().UnixNano(), verTag, contentType, maxW, maxH)
	dst := filepath.Join(c.dir, key+".jpg")
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 {
		// LRU touch.
		now := time.Now()
		_ = os.Chtimes(dst, now, now)
		return Result{Path: dst, ContentType: "image/jpeg", FromCache: true}, nil
	}

	// Serialize decoding across all requests.
	c.sem <- struct{}{}
	defer func() { <-c.sem }()

	// Re-check after acquiring the decode slot.
	if st, err := os.Stat(dst); err == nil && st.Size() > 0 {
		now := time.Now()
		_ = os.Chtimes(dst, now, now)
		return Result{Path: dst, ContentType: "image/jpeg", FromCache: true}, nil
	}

	f, err := os.Open(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return Result{}, ErrSourceMissing
		}
		return Result{}, err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return Result{}, ErrUnsupported
	}
	tw, th := fitSize(w, h, maxW, maxH)
	var out image.Image = src
	if tw < w || th < h {
		dstImg := image.NewRGBA(image.Rect(0, 0, tw, th))
		xdraw.ApproxBiLinear.Scale(dstImg, dstImg.Bounds(), src, b, xdraw.Over, nil)
		out = dstImg
	}
	tmp, err := os.CreateTemp(c.dir, "tmp-*.jpg")
	if err != nil {
		return Result{}, err
	}
	tmpName := tmp.Name()
	encErr := jpeg.Encode(tmp, out, &jpeg.Options{Quality: 82})
	closeErr := tmp.Close()
	if encErr != nil {
		os.Remove(tmpName)
		return Result{}, encErr
	}
	if closeErr != nil {
		os.Remove(tmpName)
		return Result{}, closeErr
	}
	if err := os.Rename(tmpName, dst); err != nil {
		os.Remove(tmpName)
		return Result{}, err
	}
	if st, err := os.Stat(dst); err == nil {
		c.accountAdd(st.Size())
		c.evictIfNeeded()
	}
	return Result{Path: dst, ContentType: "image/jpeg", Width: tw, Height: th}, nil
}

func fitSize(w, h, maxW, maxH int) (int, int) {
	if maxW <= 0 && maxH <= 0 {
		return w, h
	}
	scale := 1.0
	if maxW > 0 && w > maxW {
		s := float64(maxW) / float64(w)
		if s < scale {
			scale = s
		}
	}
	if maxH > 0 && h > maxH {
		s := float64(maxH) / float64(h)
		if s < scale {
			scale = s
		}
	}
	if scale >= 1 {
		return w, h
	}
	tw := int(float64(w)*scale + 0.5)
	th := int(float64(h)*scale + 0.5)
	if tw < 1 {
		tw = 1
	}
	if th < 1 {
		th = 1
	}
	return tw, th
}

func cacheKey(sourcePath string, size, mtime int64, verTag, contentType string, maxW, maxH int) string {
	h := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d|%s|%s|%d|%d", sourcePath, size, mtime, verTag, contentType, maxW, maxH)))
	return hex.EncodeToString(h[:])
}

func (c *Cache) accountAdd(n int64) {
	c.mu.Lock()
	c.size += n
	c.mu.Unlock()
}

type cacheFile struct {
	path  string
	size  int64
	mtime time.Time
}

// evictIfNeeded removes least-recently-used renditions until under budget.
func (c *Cache) evictIfNeeded() {
	c.sweepMu.Lock()
	defer c.sweepMu.Unlock()
	c.mu.Lock()
	over := c.size > c.maxBytes
	c.mu.Unlock()
	if !over {
		return
	}
	var files []cacheFile
	_ = filepath.WalkDir(c.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), "tmp-") {
			_ = os.Remove(path)
			return nil
		}
		if info, err := d.Info(); err == nil {
			files = append(files, cacheFile{path: path, size: info.Size(), mtime: info.ModTime()})
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].mtime.Before(files[j].mtime) })
	var removed int64
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, f := range files {
		if c.size <= c.maxBytes {
			break
		}
		if err := os.Remove(f.path); err == nil {
			c.size -= f.size
			removed += f.size
		}
	}
	_ = removed
}

// SetLimit updates the disk budget at runtime and evicts LRU renditions when
// the new limit is exceeded.
func (c *Cache) SetLimit(maxBytes int64) {
	if maxBytes <= 0 {
		return
	}
	c.mu.Lock()
	c.maxBytes = maxBytes
	c.mu.Unlock()
	c.evictIfNeeded()
}

// Stats returns current cache usage for admin diagnostics.
func (c *Cache) Stats() (files int, bytes int64, limit int64) {
	_ = filepath.WalkDir(c.dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files++
		}
		return nil
	})
	c.mu.Lock()
	bytes = c.size
	limit = c.maxBytes
	c.mu.Unlock()
	return files, bytes, limit
}

// Clear removes all cached renditions.
func (c *Cache) Clear() error {
	c.sem <- struct{}{}
	defer func() { <-c.sem }()
	c.sweepMu.Lock()
	defer c.sweepMu.Unlock()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			_ = os.Remove(filepath.Join(c.dir, e.Name()))
		}
	}
	c.mu.Lock()
	c.size = 0
	c.mu.Unlock()
	return nil
}
