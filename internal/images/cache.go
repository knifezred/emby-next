// Package images implements the on-demand poster thumbnail cache.
//
// Decoding is serialized (concurrency 1) and cached renditions are bounded by
// a disk budget with LRU eviction based on access time. Usage statistics are
// tracked in memory so status/admin endpoints never walk the cache directory.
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

	mu        sync.Mutex
	size      int64
	fileCount int64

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
		c.fileCount++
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
	res, _, err := c.get(sourcePath, contentType, verTag, maxW, maxH, false)
	return res, err
}

// GetOpen returns a rendition together with an open file handle. Opening the
// file under the cache lock prevents a concurrent eviction or Clear from
// deleting it between path lookup and open (http handlers should use this).
func (c *Cache) GetOpen(sourcePath, contentType, verTag string, maxW, maxH int) (Result, *os.File, error) {
	return c.get(sourcePath, contentType, verTag, maxW, maxH, true)
}

func (c *Cache) get(sourcePath, contentType, verTag string, maxW, maxH int, wantOpen bool) (Result, *os.File, error) {
	srcInfo, err := os.Stat(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return Result{}, nil, ErrSourceMissing
		}
		return Result{}, nil, err
	}
	if maxW <= 0 || maxW > c.maxDim*4 {
		maxW = 0
	}
	if maxH <= 0 || maxH > c.maxDim*4 {
		maxH = 0
	}
	// No size requested: pass the original through when reasonably small.
	if maxW == 0 && maxH == 0 && srcInfo.Size() <= 3<<20 {
		res := Result{Path: sourcePath, ContentType: contentType, FromCache: false, Source: true}
		if wantOpen {
			f, err := os.Open(sourcePath)
			if err != nil {
				if os.IsNotExist(err) {
					return Result{}, nil, ErrSourceMissing
				}
				return Result{}, nil, err
			}
			return res, f, nil
		}
		return res, nil, nil
	}
	if maxW == 0 && maxH == 0 {
		maxW, maxH = c.maxDim, c.maxDim
	}

	key := cacheKey(sourcePath, srcInfo.Size(), srcInfo.ModTime().UnixNano(), verTag, contentType, maxW, maxH)
	dst := filepath.Join(c.dir, key+".jpg")
	if res, f, ok := c.openCached(dst, wantOpen); ok {
		return res, f, nil
	}

	// Serialize decoding across all requests.
	c.sem <- struct{}{}
	defer func() { <-c.sem }()

	// Re-check after acquiring the decode slot.
	if res, f, ok := c.openCached(dst, wantOpen); ok {
		return res, f, nil
	}

	f, err := os.Open(sourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return Result{}, nil, ErrSourceMissing
		}
		return Result{}, nil, err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return Result{}, nil, fmt.Errorf("%w: %v", ErrUnsupported, err)
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return Result{}, nil, ErrUnsupported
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
		return Result{}, nil, err
	}
	tmpName := tmp.Name()
	encErr := jpeg.Encode(tmp, out, &jpeg.Options{Quality: 82})
	closeErr := tmp.Close()
	if encErr != nil {
		os.Remove(tmpName)
		return Result{}, nil, encErr
	}
	if closeErr != nil {
		os.Remove(tmpName)
		return Result{}, nil, closeErr
	}
	if err := os.Rename(tmpName, dst); err != nil {
		os.Remove(tmpName)
		return Result{}, nil, err
	}
	var opened *os.File
	if wantOpen {
		opened, err = os.Open(dst)
		if err != nil {
			return Result{}, nil, err
		}
	}
	if st, err := os.Stat(dst); err == nil {
		c.mu.Lock()
		c.size += st.Size()
		c.fileCount++
		c.mu.Unlock()
		c.evictIfNeeded()
	}
	res := Result{Path: dst, ContentType: "image/jpeg", Width: tw, Height: th}
	return res, opened, nil
}

// openCached returns an existing rendition (and optionally an open handle)
// while holding the cache lock so eviction cannot remove it mid-open.
func (c *Cache) openCached(dst string, wantOpen bool) (Result, *os.File, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	st, err := os.Stat(dst)
	if err != nil || st.Size() <= 0 {
		return Result{}, nil, false
	}
	var f *os.File
	if wantOpen {
		f, err = os.Open(dst)
		if err != nil {
			return Result{}, nil, false
		}
	}
	now := time.Now()
	_ = os.Chtimes(dst, now, now)
	return Result{Path: dst, ContentType: "image/jpeg", FromCache: true}, f, true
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

type cacheFile struct {
	path  string
	size  int64
	mtime time.Time
}

// evictIfNeeded removes least-recently-used renditions in batches until usage
// drops below 90% of the budget, avoiding a full directory walk on every new
// image while the cache hovers near its limit.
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
	c.mu.Lock()
	defer c.mu.Unlock()
	target := c.maxBytes - c.maxBytes/10
	for i, f := range files {
		if c.size <= target {
			break
		}
		// Keep the newest rendition when it alone already fits the hard budget;
		// the 90% low-water mark is only used to batch older evictions.
		if len(files)-i == 1 && c.size <= c.maxBytes {
			break
		}
		if err := os.Remove(f.path); err == nil {
			c.size -= f.size
			if c.fileCount > 0 {
				c.fileCount--
			}
		}
	}
	if c.size < 0 {
		c.size = 0
	}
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

// Stats returns current cache usage from in-memory accounting.
func (c *Cache) Stats() (files int, bytes int64, limit int64) {
	c.mu.Lock()
	files = int(c.fileCount)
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
	c.mu.Lock()
	defer c.mu.Unlock()
	entries, err := os.ReadDir(c.dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			_ = os.Remove(filepath.Join(c.dir, e.Name()))
		}
	}
	c.size = 0
	c.fileCount = 0
	return nil
}
