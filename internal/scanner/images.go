package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ResolveImage probes a movie directory for a local image of the given kind
// ("primary", "thumb" or "backdrop"). It returns the first existing candidate.
func ResolveImage(dir, kind string) (string, bool) {
	var names []string
	switch kind {
	case "primary":
		names = posterNames
	case "thumb":
		names = thumbNames
	case "backdrop":
		names = fanartNames
	default:
		return "", false
	}
	// Direct probe (no directory listing needed in the common case).
	for _, n := range names {
		p := filepath.Join(dir, n)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p, true
		}
	}
	// Case-insensitive fallback for case-sensitive filesystems.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	wanted := map[string]bool{}
	for _, n := range names {
		wanted[n] = true
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if wanted[strings.ToLower(e.Name())] {
			return filepath.Join(dir, e.Name()), true
		}
	}
	return "", false
}

// Backdrops lists available backdrop images: fanart first, then extrafanart/.
func Backdrops(dir string) []string {
	var out []string
	if p, ok := ResolveImage(dir, "backdrop"); ok {
		out = append(out, p)
	}
	extra := filepath.Join(dir, "extrafanart")
	entries, err := os.ReadDir(extra)
	if err == nil {
		var names []string
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			switch strings.ToLower(filepath.Ext(e.Name())) {
			case ".jpg", ".jpeg", ".png", ".webp":
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			out = append(out, filepath.Join(extra, n))
		}
	}
	return out
}

// ContentTypeForImage guesses an image MIME type from the file extension.
func ContentTypeForImage(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	default:
		return "image/jpeg"
	}
}
