package emby

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---- Facets / Genres ----

type facetCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type yearFacet struct {
	Year  int `json:"year"`
	Count int `json:"count"`
}

type facetPersonItem struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	MovieCount  int      `json:"movieCount"`
	CreditCount int      `json:"creditCount"`
	Kinds       []string `json:"kinds"`
}

type facetPeoplePage struct {
	Items []facetPersonItem `json:"items"`
	Total int               `json:"total"`
	Start int               `json:"start"`
	Limit int               `json:"limit"`
}

type facetCounts struct {
	Genres int `json:"genres"`
	Tags   int `json:"tags"`
	Years  int `json:"years"`
	People int `json:"people"`
}

type facetsResponse struct {
	Genres []facetCount    `json:"genres"`
	Tags   []facetCount    `json:"tags"`
	Years  []yearFacet     `json:"years"`
	People facetPeoplePage `json:"people"`
	Counts facetCounts     `json:"counts"`
}

func parsePaging(q interface{ Get(string) string }, defLimit, maxLimit int) (start, limit int) {
	if v, err := strconv.Atoi(strings.TrimSpace(q.Get("StartIndex"))); err == nil && v > 0 {
		start = v
	}
	limit = defLimit
	if v, err := strconv.Atoi(strings.TrimSpace(q.Get("Limit"))); err == nil && v > 0 {
		limit = v
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	if limit <= 0 {
		limit = defLimit
	}
	return start, limit
}

func sortDesc(v string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(v)), "desc")
}

// collectFacetCounts aggregates genres or tags from the delimiter-separated
// columns. The scan is linear in the number of movies but keeps memory small.
func (s *Server) collectFacetCounts(ctx context.Context, column string, max int) ([]facetCount, int, error) {
	if column != "genres" && column != "tags" {
		return nil, 0, fmt.Errorf("invalid facet column")
	}
	rows, err := s.db.Query(ctx, "SELECT "+column+" FROM movies WHERE "+column+" <> ''")
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, 0, err
		}
		for _, v := range splitDelimited(raw) {
			v = strings.TrimSpace(v)
			if v != "" {
				counts[v]++
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	out := make([]facetCount, 0, len(counts))
	for name, count := range counts {
		out = append(out, facetCount{Name: name, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		li, lj := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if li != lj {
			return li < lj
		}
		return out[i].Name < out[j].Name
	})
	total := len(out)
	if max > 0 && len(out) > max {
		out = out[:max]
	}
	return out, total, nil
}

func (s *Server) collectYearFacets(ctx context.Context) ([]yearFacet, error) {
	rows, err := s.db.Query(ctx, "SELECT year, COUNT(*) FROM movies WHERE year IS NOT NULL AND year > 0 GROUP BY year ORDER BY year DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []yearFacet{}
	for rows.Next() {
		var y, c int
		if err := rows.Scan(&y, &c); err != nil {
			return nil, err
		}
		out = append(out, yearFacet{Year: y, Count: c})
	}
	return out, rows.Err()
}

// queryPeople lists people with movie/credit counts. Shared by Facets and the
// admin people endpoint.
func (s *Server) queryPeople(ctx context.Context, search, kind, sortBy, sortOrder string, start, limit int) ([]facetPersonItem, int, error) {
	where := []string{"1=1"}
	args := []any{}
	if search != "" {
		where = append(where, `p.name LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(search)+"%")
	}
	if kind != "" {
		where = append(where, "EXISTS (SELECT 1 FROM movie_people mp WHERE mp.person_id = p.id AND mp.kind = ? COLLATE NOCASE)")
		args = append(args, kind)
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	var total int
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM persons p"+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	items := []facetPersonItem{}
	if total == 0 || start >= total {
		return items, total, nil
	}
	orderExpr := "p.name COLLATE NOCASE"
	switch strings.ToLower(strings.TrimSpace(sortBy)) {
	case "movies", "moviecount":
		orderExpr = "movie_count"
	case "credits", "creditcount":
		orderExpr = "credit_count"
	case "id":
		orderExpr = "p.id"
	}
	dir := "ASC"
	if sortDesc(sortOrder) {
		dir = "DESC"
	}
	q := `SELECT p.id, p.name,
		(SELECT COUNT(DISTINCT mp.movie_id) FROM movie_people mp WHERE mp.person_id = p.id) AS movie_count,
		(SELECT COUNT(*) FROM movie_people mp WHERE mp.person_id = p.id) AS credit_count,
		(SELECT GROUP_CONCAT(DISTINCT mp.kind) FROM movie_people mp WHERE mp.person_id = p.id) AS kinds
		FROM persons p` + whereSQL + fmt.Sprintf(" ORDER BY %s %s, p.id ASC LIMIT ? OFFSET ?", orderExpr, dir)
	rows, err := s.db.Query(ctx, q, append(append([]any{}, args...), limit, start)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var it facetPersonItem
		var kinds sql.NullString
		if err := rows.Scan(&it.ID, &it.Name, &it.MovieCount, &it.CreditCount, &kinds); err != nil {
			return nil, 0, err
		}
		it.Kinds = []string{}
		if kinds.Valid && kinds.String != "" {
			for _, k := range strings.Split(kinds.String, ",") {
				if k = strings.TrimSpace(k); k != "" {
					it.Kinds = append(it.Kinds, k)
				}
			}
			sort.Strings(it.Kinds)
		}
		items = append(items, it)
	}
	return items, total, rows.Err()
}

// GET /EmbyNext/Facets
func (s *Server) handleFacets(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAuth(w, r); !ok {
		return
	}
	ctx := r.Context()
	q := r.URL.Query()
	snap, err := s.loadFacetSnapshot(ctx)
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	genres := snap.genres
	if len(genres) > 500 {
		genres = genres[:500]
	}
	tags := snap.tags
	if len(tags) > 500 {
		tags = tags[:500]
	}
	start, limit := parsePaging(q, 100, 500)
	people, peopleTotal, err := s.queryPeople(ctx, strings.TrimSpace(q.Get("Q")), "", "movies", "Descending", start, limit)
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, facetsResponse{
		Genres: genres,
		Tags:   tags,
		Years:  snap.years,
		People: facetPeoplePage{Items: people, Total: peopleTotal, Start: start, Limit: limit},
		Counts: facetCounts{Genres: snap.genreTotal, Tags: snap.tagTotal, Years: len(snap.years), People: peopleTotal},
	})
}

// serveGenres backs the Emby-compatible GET /Genres using real aggregated data.
func (s *Server) serveGenres(w http.ResponseWriter, r *http.Request) {
	snap, err := s.loadFacetSnapshot(r.Context())
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	genres := snap.genres
	items := make([]map[string]any, 0, len(genres))
	for _, g := range genres {
		items = append(items, map[string]any{
			"Name":       g.Name,
			"Id":         g.Name,
			"Type":       "Genre",
			"ChildCount": g.Count,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"Items":            items,
		"TotalRecordCount": snap.genreTotal,
		"StartIndex":       0,
	})
}

// ---- Admin movie resource overview ----

type adminResourceItem struct {
	ID                 int64    `json:"id"`
	Title              string   `json:"title"`
	OriginalTitle      string   `json:"originalTitle,omitempty"`
	Code               string   `json:"code"`
	NFONum             string   `json:"nfoNum,omitempty"`
	Year               *int     `json:"year"`
	Rating             *float64 `json:"rating"`
	HasPoster          bool     `json:"hasPoster"`
	HasNFO             bool     `json:"hasNfo"`
	LibraryID          int64    `json:"libraryId"`
	LibraryName        string   `json:"libraryName"`
	DirPath            string   `json:"dirPath,omitempty"`
	CreatedAt          string   `json:"createdAt"`
	UpdatedAt          string   `json:"updatedAt"`
	Versions           int      `json:"versions"`
	Resources          int      `json:"resources"`
	SegmentedResources int      `json:"segmentedResources"`
	Files              int      `json:"files"`
	Anomalies          int      `json:"anomalies"`
	FileBytes          int64    `json:"fileBytes"`
}

type adminResourceList struct {
	Items            []adminResourceItem `json:"items"`
	TotalRecordCount int                 `json:"totalRecordCount"`
	StartIndex       int                 `json:"startIndex"`
}

const adminResourceSelect = `SELECT m.id, m.title, m.original_title, m.code, m.nfo_num, m.year, m.rating,
	m.poster_ver, m.has_nfo, m.library_id, COALESCE(l.name, ''), m.dir_path, m.created_at, m.updated_at,
	(SELECT COUNT(*) FROM versions v WHERE v.movie_id = m.id) AS versions,
	(SELECT COUNT(*) FROM resources r WHERE r.movie_id = m.id) AS resources,
	(SELECT COUNT(*) FROM resources r WHERE r.movie_id = m.id AND r.segmented = 1) AS segmented_resources,
	(SELECT COUNT(*) FROM resources r WHERE r.movie_id = m.id AND r.status <> 'ok') AS anomalies,
	(SELECT COUNT(*) FROM media_files f JOIN resources r ON r.id = f.resource_id WHERE r.movie_id = m.id) AS files,
	(SELECT COALESCE(SUM(f.size_bytes), 0) FROM media_files f JOIN resources r ON r.id = f.resource_id WHERE r.movie_id = m.id) AS file_bytes
	FROM movies m LEFT JOIN libraries l ON l.id = m.library_id`

// GET /EmbyNext/Admin/Resources
func (s *Server) handleAdminResources(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	ctx := r.Context()
	q := r.URL.Query()
	where := []string{"1=1"}
	args := []any{}
	if term := strings.TrimSpace(q.Get("Q")); term != "" {
		pat := "%" + escapeLike(term) + "%"
		where = append(where, `(m.title LIKE ? ESCAPE '\' OR m.original_title LIKE ? ESCAPE '\' OR m.code LIKE ? ESCAPE '\' OR m.nfo_num LIKE ? ESCAPE '\'
			OR EXISTS (SELECT 1 FROM movie_people mp JOIN persons pp ON pp.id = mp.person_id WHERE mp.movie_id = m.id AND pp.name LIKE ? ESCAPE '\'))`)
		args = append(args, pat, pat, pat, pat, pat)
	}
	if v := strings.TrimSpace(q.Get("LibraryId")); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "invalid LibraryId")
			return
		}
		where = append(where, "m.library_id = ?")
		args = append(args, id)
	}
	if b := parseBoolQuery(q.Get("MissingPoster")); b != nil {
		if *b {
			where = append(where, "m.poster_ver = ''")
		} else {
			where = append(where, "m.poster_ver <> ''")
		}
	}
	if b := parseBoolQuery(q.Get("MissingNFO")); b != nil {
		if *b {
			where = append(where, "m.has_nfo = 0")
		} else {
			where = append(where, "m.has_nfo <> 0")
		}
	}
	if b := parseBoolQuery(q.Get("HasAnomaly")); b != nil {
		clause := "EXISTS (SELECT 1 FROM resources ar WHERE ar.movie_id = m.id AND ar.status <> 'ok')"
		if !*b {
			clause = "NOT " + clause
		}
		where = append(where, clause)
	}
	whereSQL := " WHERE " + strings.Join(where, " AND ")
	var total int
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM movies m"+whereSQL, args...).Scan(&total); err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	start, limit := parsePaging(q, 50, 200)
	items := []adminResourceItem{}
	if total > 0 && start < total {
		orderExpr := "m.created_at"
		switch strings.ToLower(strings.TrimSpace(q.Get("SortBy"))) {
		case "title", "sortname", "name":
			orderExpr = "m.sort_title"
		case "code":
			orderExpr = "m.code COLLATE NOCASE"
		case "year":
			orderExpr = "COALESCE(m.year, 0)"
		case "rating":
			orderExpr = "COALESCE(m.rating, 0)"
		case "updated":
			orderExpr = "m.updated_at"
		case "versions":
			orderExpr = "versions"
		case "resources":
			orderExpr = "resources"
		case "files":
			orderExpr = "files"
		case "anomalies":
			orderExpr = "anomalies"
		}
		dir := "ASC"
		if sortDesc(q.Get("SortOrder")) || (strings.TrimSpace(q.Get("SortOrder")) == "" && orderExpr == "m.created_at") {
			dir = "DESC"
		}
		query := adminResourceSelect + whereSQL + fmt.Sprintf(" ORDER BY %s %s, m.id %s LIMIT ? OFFSET ?", orderExpr, dir, dir)
		rows, err := s.db.Query(ctx, query, append(append([]any{}, args...), limit, start)...)
		if err != nil {
			s.writeInternalError(w, r, err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var it adminResourceItem
			var year sql.NullInt64
			var rating sql.NullFloat64
			var posterVer string
			var hasNFO int
			if err := rows.Scan(&it.ID, &it.Title, &it.OriginalTitle, &it.Code, &it.NFONum, &year, &rating,
				&posterVer, &hasNFO, &it.LibraryID, &it.LibraryName, &it.DirPath, &it.CreatedAt, &it.UpdatedAt,
				&it.Versions, &it.Resources, &it.SegmentedResources, &it.Anomalies, &it.Files, &it.FileBytes); err != nil {
				s.writeInternalError(w, r, err)
				return
			}
			if year.Valid {
				y := int(year.Int64)
				it.Year = &y
			}
			if rating.Valid {
				v := rating.Float64
				it.Rating = &v
			}
			it.HasPoster = posterVer != ""
			it.HasNFO = hasNFO != 0
			items = append(items, it)
		}
		if err := rows.Err(); err != nil {
			s.writeInternalError(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, adminResourceList{Items: items, TotalRecordCount: total, StartIndex: start})
}

// ---- Admin file listing ----

type adminFileItem struct {
	ID             int64  `json:"id"`
	MovieID        int64  `json:"movieId"`
	MovieTitle     string `json:"movieTitle"`
	Code           string `json:"code"`
	LibraryID      int64  `json:"libraryId"`
	LibraryName    string `json:"libraryName"`
	VersionID      int64  `json:"versionId"`
	VersionName    string `json:"versionName"`
	ResourceID     int64  `json:"resourceId"`
	ResourceLabel  string `json:"resourceLabel"`
	ResourceStatus string `json:"resourceStatus"`
	AnomalyReason  string `json:"anomalyReason,omitempty"`
	Segmented      bool   `json:"segmented"`
	FileName       string `json:"fileName"`
	RelativePath   string `json:"relativePath"`
	Path           string `json:"path"`
	Segment        int    `json:"segment,omitempty"`
	SizeBytes      int64  `json:"sizeBytes"`
}

type adminFileList struct {
	Items            []adminFileItem `json:"items"`
	TotalRecordCount int             `json:"totalRecordCount"`
	StartIndex       int             `json:"startIndex"`
}

const adminFileSelect = `SELECT f.id, m.id, m.title, m.code, m.library_id, COALESCE(l.name, ''), v.id, v.name,
	r.id, r.label, r.status, r.anomaly_reason, r.segmented, f.file_name, f.path, COALESCE(f.segment_no, 0), f.size_bytes, m.dir_key
	FROM media_files f
	JOIN resources r ON r.id = f.resource_id
	JOIN versions v ON v.id = r.version_id
	JOIN movies m ON m.id = r.movie_id
	LEFT JOIN libraries l ON l.id = m.library_id`

type adminFileScanner interface {
	Scan(dest ...any) error
}

func scanAdminFileRow(sc adminFileScanner) (adminFileItem, error) {
	var it adminFileItem
	var segmented int
	var dirKey string
	err := sc.Scan(&it.ID, &it.MovieID, &it.MovieTitle, &it.Code, &it.LibraryID, &it.LibraryName,
		&it.VersionID, &it.VersionName, &it.ResourceID, &it.ResourceLabel, &it.ResourceStatus,
		&it.AnomalyReason, &segmented, &it.FileName, &it.Path, &it.Segment, &it.SizeBytes, &dirKey)
	if err != nil {
		return it, err
	}
	it.Segmented = segmented != 0
	if dirKey != "" {
		it.RelativePath = dirKey + "/" + it.FileName
	} else {
		it.RelativePath = it.FileName
	}
	return it, nil
}

func adminFileWhere(r *http.Request) (string, []any, error) {
	q := r.URL.Query()
	where := []string{"1=1"}
	args := []any{}
	for _, f := range []struct{ param, column string }{
		{"LibraryId", "m.library_id"},
		{"MovieId", "m.id"},
		{"ResourceId", "r.id"},
	} {
		if v := strings.TrimSpace(q.Get(f.param)); v != "" {
			id, err := strconv.ParseInt(v, 10, 64)
			if err != nil || id <= 0 {
				return "", nil, fmt.Errorf("invalid %s", f.param)
			}
			where = append(where, f.column+" = ?")
			args = append(args, id)
		}
	}
	if status := strings.TrimSpace(q.Get("Status")); status != "" {
		where = append(where, "r.status = ?")
		args = append(args, status)
	}
	if b := parseBoolQuery(q.Get("Segmented")); b != nil {
		if *b {
			where = append(where, "r.segmented = 1")
		} else {
			where = append(where, "r.segmented = 0")
		}
	}
	if term := strings.TrimSpace(q.Get("Q")); term != "" {
		pat := "%" + escapeLike(term) + "%"
		where = append(where, `(f.file_name LIKE ? ESCAPE '\' OR f.path LIKE ? ESCAPE '\' OR m.title LIKE ? ESCAPE '\' OR m.code LIKE ? ESCAPE '\')`)
		args = append(args, pat, pat, pat, pat)
	}
	return " WHERE " + strings.Join(where, " AND "), args, nil
}

// GET /EmbyNext/Admin/Files
func (s *Server) handleAdminFiles(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	ctx := r.Context()
	whereSQL, args, err := adminFileWhere(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	var total int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM media_files f
		JOIN resources r ON r.id = f.resource_id
		JOIN versions v ON v.id = r.version_id
		JOIN movies m ON m.id = r.movie_id`+whereSQL, args...).Scan(&total); err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	q := r.URL.Query()
	start, limit := parsePaging(q, 50, 200)
	items := []adminFileItem{}
	if total > 0 && start < total {
		orderExpr := "m.sort_title"
		switch strings.ToLower(strings.TrimSpace(q.Get("SortBy"))) {
		case "filename", "name":
			orderExpr = "f.file_name COLLATE NOCASE"
		case "path":
			orderExpr = "f.path COLLATE NOCASE"
		case "size":
			orderExpr = "f.size_bytes"
		case "id":
			orderExpr = "f.id"
		case "movie", "title":
			orderExpr = "m.sort_title"
		}
		dir := "ASC"
		if sortDesc(q.Get("SortOrder")) {
			dir = "DESC"
		}
		query := adminFileSelect + whereSQL + fmt.Sprintf(" ORDER BY %s %s, f.id ASC LIMIT ? OFFSET ?", orderExpr, dir)
		rows, err := s.db.Query(ctx, query, append(append([]any{}, args...), limit, start)...)
		if err != nil {
			s.writeInternalError(w, r, err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			it, err := scanAdminFileRow(rows)
			if err != nil {
				s.writeInternalError(w, r, err)
				return
			}
			items = append(items, it)
		}
		if err := rows.Err(); err != nil {
			s.writeInternalError(w, r, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, adminFileList{Items: items, TotalRecordCount: total, StartIndex: start})
}

// GET /EmbyNext/Admin/Files/{id}
func (s *Server) handleAdminFileDetail(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	id, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeNotFound(w, "file not found")
		return
	}
	row := s.db.QueryRow(r.Context(), adminFileSelect+" WHERE f.id = ?", id)
	it, err := scanAdminFileRow(row)
	if err != nil {
		if err == sql.ErrNoRows {
			writeNotFound(w, "file not found")
			return
		}
		s.writeInternalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, it)
}

// ---- Duplicates ----

type dupMovieItem struct {
	MovieID     int64  `json:"movieId"`
	Title       string `json:"title"`
	Code        string `json:"code"`
	Year        *int   `json:"year"`
	LibraryName string `json:"libraryName"`
	Path        string `json:"path,omitempty"`
}

type dupFileItem struct {
	FileID       int64  `json:"fileId"`
	MovieID      int64  `json:"movieId"`
	Title        string `json:"title"`
	Code         string `json:"code"`
	Year         *int   `json:"year"`
	LibraryName  string `json:"libraryName"`
	Version      string `json:"version"`
	Resource     string `json:"resource"`
	Status       string `json:"resourceStatus"`
	FileName     string `json:"fileName"`
	RelativePath string `json:"relativePath"`
	Path         string `json:"path,omitempty"`
	Segment      int    `json:"segment,omitempty"`
	SizeBytes    int64  `json:"sizeBytes"`
}

type dupCodeGroup struct {
	Type  string         `json:"type"`
	Key   string         `json:"key"`
	Count int            `json:"count"`
	Items []dupMovieItem `json:"items"`
}

type dupTitleGroup struct {
	Type  string         `json:"type"`
	Key   string         `json:"key"`
	Year  int            `json:"year"`
	Count int            `json:"count"`
	Items []dupMovieItem `json:"items"`
}

type dupFileGroup struct {
	Type  string        `json:"type"`
	Key   string        `json:"key"`
	Count int           `json:"count"`
	Items []dupFileItem `json:"items"`
}

type dupSection[T any] struct {
	TotalGroups int `json:"totalGroups"`
	Groups      []T `json:"groups"`
}

type duplicatesResponse struct {
	GeneratedAt string                    `json:"generatedAt"`
	Limit       int                       `json:"limit"`
	Code        dupSection[dupCodeGroup]  `json:"code"`
	Title       dupSection[dupTitleGroup] `json:"title"`
	File        dupSection[dupFileGroup]  `json:"file"`
}

func dupTitleComposite(key string, year int) string {
	return key + "\x1f" + strconv.Itoa(year)
}

func dupFileComposite(key string, size int64) string {
	return key + "\x1f" + strconv.FormatInt(size, 10)
}

func scanDupMovieRow(sc interface{ Scan(...any) error }) (dupMovieItem, error) {
	var it dupMovieItem
	var year sql.NullInt64
	err := sc.Scan(&it.MovieID, &it.Title, &it.Code, &year, &it.LibraryName, &it.Path)
	if err != nil {
		return it, err
	}
	if year.Valid {
		y := int(year.Int64)
		it.Year = &y
	}
	return it, nil
}

func (s *Server) duplicateCodeGroups(ctx context.Context, limit int) (dupSection[dupCodeGroup], error) {
	sec := dupSection[dupCodeGroup]{Groups: []dupCodeGroup{}}
	rows, err := s.db.Query(ctx, `SELECT k, c, total FROM (
		SELECT lower(code) AS k, COUNT(*) AS c, COUNT(*) OVER() AS total
		FROM movies WHERE code <> '' GROUP BY lower(code) HAVING COUNT(*) > 1
	) ORDER BY c DESC, k ASC LIMIT ?`, limit)
	if err != nil {
		return sec, err
	}
	type grp struct {
		key   string
		count int
	}
	var groups []grp
	var total int
	for rows.Next() {
		var g grp
		var t int
		if err := rows.Scan(&g.key, &g.count, &t); err != nil {
			rows.Close()
			return sec, err
		}
		total = t
		groups = append(groups, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return sec, err
	}
	if len(groups) == 0 {
		return sec, nil
	}
	sec.TotalGroups = total
	index := make(map[string]int, len(groups))
	args := make([]any, 0, len(groups))
	for i, g := range groups {
		index[g.key] = i
		args = append(args, g.key)
		sec.Groups = append(sec.Groups, dupCodeGroup{Type: "code", Key: g.key, Count: g.count, Items: []dupMovieItem{}})
	}
	itemRows, err := s.db.Query(ctx, `SELECT id, title, code, year, library_name, dir_path FROM (
		SELECT m.id, m.title, m.code, m.year, COALESCE(l.name, '') AS library_name, m.dir_path,
			ROW_NUMBER() OVER (PARTITION BY lower(m.code) ORDER BY m.id) AS rn
		FROM movies m LEFT JOIN libraries l ON l.id = m.library_id
		WHERE lower(m.code) IN (`+placeholders(len(groups))+`)
	) WHERE rn <= 20 ORDER BY id`, args...)
	if err != nil {
		return sec, err
	}
	defer itemRows.Close()
	for itemRows.Next() {
		it, err := scanDupMovieRow(itemRows)
		if err != nil {
			return sec, err
		}
		if i, ok := index[strings.ToLower(it.Code)]; ok && len(sec.Groups[i].Items) < 20 {
			sec.Groups[i].Items = append(sec.Groups[i].Items, it)
		}
	}
	return sec, itemRows.Err()
}

func (s *Server) duplicateTitleGroups(ctx context.Context, limit int) (dupSection[dupTitleGroup], error) {
	sec := dupSection[dupTitleGroup]{Groups: []dupTitleGroup{}}
	rows, err := s.db.Query(ctx, `SELECT k, y, c, total FROM (
		SELECT lower(trim(title)) AS k, COALESCE(year, 0) AS y, COUNT(*) AS c, COUNT(*) OVER() AS total
		FROM movies WHERE trim(title) <> '' GROUP BY k, y HAVING COUNT(*) > 1
	) ORDER BY c DESC, k ASC, y ASC LIMIT ?`, limit)
	if err != nil {
		return sec, err
	}
	type grp struct {
		key   string
		year  int
		count int
	}
	var groups []grp
	var total int
	for rows.Next() {
		var g grp
		var t int
		if err := rows.Scan(&g.key, &g.year, &g.count, &t); err != nil {
			rows.Close()
			return sec, err
		}
		total = t
		groups = append(groups, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return sec, err
	}
	if len(groups) == 0 {
		return sec, nil
	}
	sec.TotalGroups = total
	index := make(map[string]int, len(groups))
	args := make([]any, 0, len(groups))
	for i, g := range groups {
		index[dupTitleComposite(g.key, g.year)] = i
		args = append(args, dupTitleComposite(g.key, g.year))
		sec.Groups = append(sec.Groups, dupTitleGroup{Type: "title", Key: g.key, Year: g.year, Count: g.count, Items: []dupMovieItem{}})
	}
	itemRows, err := s.db.Query(ctx, `SELECT id, title, code, year, library_name, dir_path FROM (
		SELECT m.id, m.title, m.code, m.year, COALESCE(l.name, '') AS library_name, m.dir_path,
			ROW_NUMBER() OVER (PARTITION BY lower(trim(m.title)), COALESCE(m.year, 0) ORDER BY m.id) AS rn
		FROM movies m LEFT JOIN libraries l ON l.id = m.library_id
		WHERE lower(trim(m.title)) || char(31) || COALESCE(m.year, 0) IN (`+placeholders(len(groups))+`)
	) WHERE rn <= 20 ORDER BY id`, args...)
	if err != nil {
		return sec, err
	}
	defer itemRows.Close()
	for itemRows.Next() {
		it, err := scanDupMovieRow(itemRows)
		if err != nil {
			return sec, err
		}
		y := 0
		if it.Year != nil {
			y = *it.Year
		}
		key := dupTitleComposite(strings.ToLower(strings.TrimSpace(it.Title)), y)
		if i, ok := index[key]; ok && len(sec.Groups[i].Items) < 20 {
			sec.Groups[i].Items = append(sec.Groups[i].Items, it)
		}
	}
	return sec, itemRows.Err()
}

func (s *Server) duplicateFileGroups(ctx context.Context, limit int) (dupSection[dupFileGroup], error) {
	sec := dupSection[dupFileGroup]{Groups: []dupFileGroup{}}
	rows, err := s.db.Query(ctx, `SELECT k, sz, c, total FROM (
		SELECT lower(file_name) AS k, size_bytes AS sz, COUNT(DISTINCT resource_id) AS c, COUNT(*) OVER() AS total
		FROM media_files WHERE size_bytes > 0
		GROUP BY lower(file_name), size_bytes HAVING COUNT(DISTINCT resource_id) > 1
	) ORDER BY c DESC, k ASC, sz ASC LIMIT ?`, limit)
	if err != nil {
		return sec, err
	}
	type grp struct {
		key   string
		size  int64
		count int
	}
	var groups []grp
	var total int
	for rows.Next() {
		var g grp
		var t int
		if err := rows.Scan(&g.key, &g.size, &g.count, &t); err != nil {
			rows.Close()
			return sec, err
		}
		total = t
		groups = append(groups, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return sec, err
	}
	if len(groups) == 0 {
		return sec, nil
	}
	sec.TotalGroups = total
	index := make(map[string]int, len(groups))
	args := make([]any, 0, len(groups))
	for i, g := range groups {
		index[dupFileComposite(g.key, g.size)] = i
		args = append(args, dupFileComposite(g.key, g.size))
		sec.Groups = append(sec.Groups, dupFileGroup{Type: "file", Key: g.key, Count: g.count, Items: []dupFileItem{}})
	}
	itemRows, err := s.db.Query(ctx, `SELECT id, movie_id, movie_title, code, year, library_name, version_name, resource_label, resource_status,
		file_name, path, segment_no, size_bytes, dir_key FROM (
		SELECT f.id, m.id AS movie_id, m.title AS movie_title, m.code, m.year, COALESCE(l.name, '') AS library_name,
			v.name AS version_name, r.label AS resource_label, r.status AS resource_status,
			f.file_name, f.path, COALESCE(f.segment_no, 0) AS segment_no, f.size_bytes, m.dir_key,
			ROW_NUMBER() OVER (PARTITION BY lower(f.file_name), f.size_bytes ORDER BY f.id) AS rn
		FROM media_files f
		JOIN resources r ON r.id = f.resource_id
		JOIN versions v ON v.id = r.version_id
		JOIN movies m ON m.id = r.movie_id
		LEFT JOIN libraries l ON l.id = m.library_id
		WHERE lower(f.file_name) || char(31) || f.size_bytes IN (`+placeholders(len(groups))+`)
	) WHERE rn <= 20 ORDER BY id`, args...)
	if err != nil {
		return sec, err
	}
	defer itemRows.Close()
	for itemRows.Next() {
		var it dupFileItem
		var year sql.NullInt64
		var dirKey string
		if err := itemRows.Scan(&it.FileID, &it.MovieID, &it.Title, &it.Code, &year, &it.LibraryName,
			&it.Version, &it.Resource, &it.Status, &it.FileName, &it.Path, &it.Segment, &it.SizeBytes, &dirKey); err != nil {
			return sec, err
		}
		if year.Valid {
			y := int(year.Int64)
			it.Year = &y
		}
		if dirKey != "" {
			it.RelativePath = dirKey + "/" + it.FileName
		} else {
			it.RelativePath = it.FileName
		}
		if i, ok := index[dupFileComposite(strings.ToLower(it.FileName), it.SizeBytes)]; ok && len(sec.Groups[i].Items) < 20 {
			sec.Groups[i].Items = append(sec.Groups[i].Items, it)
		}
	}
	return sec, itemRows.Err()
}

// GET /EmbyNext/Admin/Duplicates
func (s *Server) handleAdminDuplicates(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	ctx := r.Context()
	limit := 20
	if v, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("Limit"))); err == nil && v > 0 {
		limit = v
	}
	if limit > 100 {
		limit = 100
	}
	s.dupMu.Lock()
	if entry, ok := s.dupCache[limit]; ok && time.Since(entry.createdAt) < dupCacheTTL {
		resp := entry.resp
		s.dupMu.Unlock()
		writeJSON(w, http.StatusOK, resp)
		return
	}
	s.dupMu.Unlock()
	codeSec, err := s.duplicateCodeGroups(ctx, limit)
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	titleSec, err := s.duplicateTitleGroups(ctx, limit)
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	fileSec, err := s.duplicateFileGroups(ctx, limit)
	if err != nil {
		s.writeInternalError(w, r, err)
		return
	}
	resp := duplicatesResponse{
		GeneratedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Limit:       limit,
		Code:        codeSec,
		Title:       titleSec,
		File:        fileSec,
	}
	s.dupMu.Lock()
	if s.dupCache == nil {
		s.dupCache = map[int]dupCacheEntry{}
	}
	s.dupCache[limit] = dupCacheEntry{createdAt: time.Now(), resp: resp}
	s.dupMu.Unlock()
	writeJSON(w, http.StatusOK, resp)
}
