package emby

import (
	"context"
	"time"
)

const (
	facetCacheTTL = 60 * time.Second
	dupCacheTTL   = 30 * time.Second
)

type facetSnapshot struct {
	createdAt  time.Time
	genres     []facetCount
	genreTotal int
	tags       []facetCount
	tagTotal   int
	years      []yearFacet
}

type dupCacheEntry struct {
	createdAt time.Time
	resp      duplicatesResponse
}

// invalidateDataCaches drops derived read caches after any mutation that can
// change facets, people counts or duplicate detection results.
func (s *Server) invalidateDataCaches() {
	s.facetMu.Lock()
	s.facetCache = nil
	s.facetMu.Unlock()
	s.dupMu.Lock()
	s.dupCache = map[int]dupCacheEntry{}
	s.dupMu.Unlock()
}

// loadFacetSnapshot aggregates genres/tags/years once and reuses the result
// until data changes or the short TTL expires. This avoids scanning the whole
// movies table on every tags directory or admin page load.
func (s *Server) loadFacetSnapshot(ctx context.Context) (facetSnapshot, error) {
	s.facetMu.Lock()
	cached := s.facetCache
	s.facetMu.Unlock()
	if cached != nil && time.Since(cached.createdAt) < facetCacheTTL {
		return *cached, nil
	}
	genres, genreTotal, err := s.collectFacetCounts(ctx, "genres", 2000)
	if err != nil {
		return facetSnapshot{}, err
	}
	tags, tagTotal, err := s.collectFacetCounts(ctx, "tags", 500)
	if err != nil {
		return facetSnapshot{}, err
	}
	years, err := s.collectYearFacets(ctx)
	if err != nil {
		return facetSnapshot{}, err
	}
	snap := &facetSnapshot{
		createdAt:  time.Now(),
		genres:     genres,
		genreTotal: genreTotal,
		tags:       tags,
		tagTotal:   tagTotal,
		years:      years,
	}
	s.facetMu.Lock()
	s.facetCache = snap
	s.facetMu.Unlock()
	return *snap, nil
}
