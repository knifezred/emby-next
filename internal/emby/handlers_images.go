package emby

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/knifezred/emby-next/internal/images"
	"github.com/knifezred/emby-next/internal/scanner"
)

// handleItemImage serves Primary/Thumb/Backdrop images for movie items.
// Missing images return an explicit 404 JSON payload (never a silently empty 200).
func (s *Server) handleItemImage(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	itemID := r.PathValue("itemId")
	mid, ok := parseIDParam(itemID)
	if !ok {
		writeNotFound(w, "item not found")
		return
	}
	row, err := s.getMovie(r.Context(), mid)
	if err != nil {
		writeNotFound(w, "item not found")
		return
	}
	imgType := strings.ToLower(r.PathValue("imageType"))
	dir := row.DirPath
	var src string
	var verTag string
	switch imgType {
	case "primary", "poster", "banner", "logo", "disc", "art":
		// Only Primary is backed by the local poster; other artwork types are
		// reported missing explicitly instead of faking a placeholder.
		if imgType != "primary" && imgType != "poster" {
			writeError(w, http.StatusNotFound, "ImageNotFound", "image type not available")
			return
		}
		if p, ok := scanner.ResolveImage(dir, "primary"); ok {
			src = p
			verTag = row.PosterVer
		}
	case "thumb":
		if p, ok := scanner.ResolveImage(dir, "thumb"); ok {
			src = p
			verTag = row.ThumbVer
		} else if p, ok := scanner.ResolveImage(dir, "primary"); ok {
			src = p
			verTag = row.PosterVer
		}
	case "backdrop", "fanart":
		index := 0
		if raw := r.PathValue("imageIndex"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
				index = n
			}
		}
		list := scanner.Backdrops(dir)
		if index < len(list) {
			src = list[index]
			verTag = row.FanartVer
		}
	default:
		writeError(w, http.StatusNotFound, "ImageNotFound", "unsupported image type")
		return
	}
	if src == "" {
		writeError(w, http.StatusNotFound, "ImageNotFound", "image is not available for this item")
		return
	}
	maxW := queryInt(r, "maxWidth")
	maxH := queryInt(r, "maxHeight")
	if maxW == 0 && maxH == 0 {
		if v := queryInt(r, "width"); v > 0 {
			maxW = v
		}
		if v := queryInt(r, "height"); v > 0 {
			maxH = v
		}
	}
	etag := fmt.Sprintf(`"%s-%d-%d"`, verTag, maxW, maxH)
	if inm := r.Header.Get("If-None-Match"); inm != "" && etagMatches(inm, etag) {
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	res, f, err := s.img.GetOpen(src, scanner.ContentTypeForImage(src), verTag, maxW, maxH)
	if err != nil {
		if errors.Is(err, images.ErrSourceMissing) {
			writeError(w, http.StatusNotFound, "ImageNotFound", "image file is missing")
			return
		}
		if errors.Is(err, images.ErrUnsupported) {
			writeError(w, http.StatusNotFound, "ImageUnsupported", "image could not be decoded")
			return
		}
		s.log.Warn("image rendition failed", "item", mid, "type", imgType, "error", err)
		writeError(w, http.StatusInternalServerError, "ImageError", "failed to render image")
		return
	}
	if f == nil {
		writeError(w, http.StatusNotFound, "ImageNotFound", "image file is missing")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusNotFound, "ImageNotFound", "image file is missing")
		return
	}
	w.Header().Set("Content-Type", res.ContentType)
	w.Header().Set("ETag", etag)
	if res.FromCache {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	http.ServeContent(w, r, filepathBase(res.Path), st.ModTime().Truncate(time.Second), f)
}

// etagMatches performs an exact If-None-Match comparison (weak prefix ignored).
func etagMatches(inm, etag string) bool {
	for _, part := range strings.Split(inm, ",") {
		p := strings.TrimSpace(part)
		if p == "*" {
			return true
		}
		p = strings.TrimPrefix(p, "W/")
		if p == etag {
			return true
		}
	}
	return false
}

func queryInt(r *http.Request, key string) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return 0
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0
	}
	if n > 4096 {
		n = 4096
	}
	return n
}

func filepathBase(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}
