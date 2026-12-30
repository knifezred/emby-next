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
	genres, genreTotal, err := s.collectFacetCounts(ctx, "genres", 500)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	tags, tagTotal, err := s.collectFacetCounts(ctx, "tags", 500)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	years, err := s.collectYearFacets(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	start, limit := parsePaging(q, 100, 500)
	people, peopleTotal, err := s.queryPeople(ctx, strings.TrimSpace(q.Get("Q")), "", "movies", "Descending", start, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, facetsResponse{
		Genres: genres,
		Tags:   tags,
		Years:  years,
		People: facetPeoplePage{Items: people, Total: peopleTotal, Start: start, Limit: limit},
		Counts: facetCounts{Genres: genreTotal, Tags: tagTotal, Years: len(years), People: peopleTotal},
	})
}

// serveGenres backs the Emby-compatible GET /Genres using real aggregated data.
func (s *Server) serveGenres(w http.ResponseWriter, r *http.Request) {
	genres, total, err := s.collectFacetCounts(r.Context(), "genres", 2000)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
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
		"TotalRecordCount": total,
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
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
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
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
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
				writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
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
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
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
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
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
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		defer rows.Close()
		for rows.Next() {
			it, err := scanAdminFileRow(rows)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
				return
			}
			items = append(items, it)
		}
		if err := rows.Err(); err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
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
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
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

func (s *Server) loadDupMovies(ctx context.Context, where string, args ...any) ([]dupMovieItem, error) {
	rows, err := s.db.Query(ctx, `SELECT m.id, m.title, m.code, m.year, COALESCE(l.name, ''), m.dir_path
		FROM movies m LEFT JOIN libraries l ON l.id = m.library_id WHERE `+where+` ORDER BY m.id LIMIT 20`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []dupMovieItem{}
	for rows.Next() {
		var it dupMovieItem
		var year sql.NullInt64
		if err := rows.Scan(&it.MovieID, &it.Title, &it.Code, &year, &it.LibraryName, &it.Path); err != nil {
			return nil, err
		}
		if year.Valid {
			y := int(year.Int64)
			it.Year = &y
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Server) duplicateCodeGroups(ctx context.Context, limit int) (dupSection[dupCodeGroup], error) {
	sec := dupSection[dupCodeGroup]{Groups: []dupCodeGroup{}}
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM (
		SELECT 1 FROM movies WHERE code <> '' GROUP BY lower(code) HAVING COUNT(*) > 1)`).Scan(&sec.TotalGroups); err != nil {
		return sec, err
	}
	if sec.TotalGroups == 0 {
		return sec, nil
	}
	rows, err := s.db.Query(ctx, `SELECT lower(code) AS k, COUNT(*)
		FROM movies WHERE code <> '' GROUP BY lower(code) HAVING COUNT(*) > 1
		ORDER BY COUNT(*) DESC, k ASC LIMIT ?`, limit)
	if err != nil {
		return sec, err
	}
	type group struct {
		key   string
		count int
	}
	var groups []group
	for rows.Next() {
		var g group
		if err := rows.Scan(&g.key, &g.count); err != nil {
			rows.Close()
			return sec, err
		}
		groups = append(groups, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return sec, err
	}
	for _, g := range groups {
		items, err := s.loadDupMovies(ctx, "lower(m.code) = ?", g.key)
		if err != nil {
			return sec, err
		}
		sec.Groups = append(sec.Groups, dupCodeGroup{Type: "code", Key: g.key, Count: g.count, Items: items})
	}
	return sec, nil
}

func (s *Server) duplicateTitleGroups(ctx context.Context, limit int) (dupSection[dupTitleGroup], error) {
	sec := dupSection[dupTitleGroup]{Groups: []dupTitleGroup{}}
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM (
		SELECT 1 FROM movies WHERE trim(title) <> '' GROUP BY lower(trim(title)), COALESCE(year, 0) HAVING COUNT(*) > 1)`).Scan(&sec.TotalGroups); err != nil {
		return sec, err
	}
	if sec.TotalGroups == 0 {
		return sec, nil
	}
	rows, err := s.db.Query(ctx, `SELECT lower(trim(title)) AS k, COALESCE(year, 0) AS y, COUNT(*)
		FROM movies WHERE trim(title) <> '' GROUP BY k, y HAVING COUNT(*) > 1
		ORDER BY COUNT(*) DESC, k ASC, y ASC LIMIT ?`, limit)
	if err != nil {
		return sec, err
	}
	type group struct {
		key   string
		year  int
		count int
	}
	var groups []group
	for rows.Next() {
		var g group
		if err := rows.Scan(&g.key, &g.year, &g.count); err != nil {
			rows.Close()
			return sec, err
		}
		groups = append(groups, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return sec, err
	}
	for _, g := range groups {
		items, err := s.loadDupMovies(ctx, "trim(lower(m.title)) = ? AND COALESCE(m.year, 0) = ?", g.key, g.year)
		if err != nil {
			return sec, err
		}
		sec.Groups = append(sec.Groups, dupTitleGroup{Type: "title", Key: g.key, Year: g.year, Count: g.count, Items: items})
	}
	return sec, nil
}

func (s *Server) duplicateFileGroups(ctx context.Context, limit int) (dupSection[dupFileGroup], error) {
	sec := dupSection[dupFileGroup]{Groups: []dupFileGroup{}}
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM (
		SELECT 1 FROM media_files WHERE size_bytes > 0
		GROUP BY lower(file_name), size_bytes HAVING COUNT(DISTINCT resource_id) > 1)`).Scan(&sec.TotalGroups); err != nil {
		return sec, err
	}
	if sec.TotalGroups == 0 {
		return sec, nil
	}
	rows, err := s.db.Query(ctx, `SELECT lower(file_name) AS k, size_bytes, COUNT(DISTINCT resource_id) AS c
		FROM media_files WHERE size_bytes > 0
		GROUP BY lower(file_name), size_bytes HAVING COUNT(DISTINCT resource_id) > 1
		ORDER BY c DESC, k ASC, size_bytes ASC LIMIT ?`, limit)
	if err != nil {
		return sec, err
	}
	type group struct {
		key   string
		size  int64
		count int
	}
	var groups []group
	for rows.Next() {
		var g group
		if err := rows.Scan(&g.key, &g.size, &g.count); err != nil {
			rows.Close()
			return sec, err
		}
		groups = append(groups, g)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return sec, err
	}
	for _, g := range groups {
		items := []dupFileItem{}
		frows, err := s.db.Query(ctx, `SELECT f.id, m.id, m.title, m.code, m.year, COALESCE(l.name, ''), v.name, r.label, r.status,
			f.file_name, f.path, COALESCE(f.segment_no, 0), f.size_bytes, m.dir_key
			FROM media_files f
			JOIN resources r ON r.id = f.resource_id
			JOIN versions v ON v.id = r.version_id
			JOIN movies m ON m.id = r.movie_id
			LEFT JOIN libraries l ON l.id = m.library_id
			WHERE lower(f.file_name) = ? AND f.size_bytes = ?
			ORDER BY f.id LIMIT 20`, g.key, g.size)
		if err != nil {
			return sec, err
		}
		for frows.Next() {
			var it dupFileItem
			var year sql.NullInt64
			var dirKey string
			if err := frows.Scan(&it.FileID, &it.MovieID, &it.Title, &it.Code, &year, &it.LibraryName, &it.Version, &it.Resource, &it.Status,
				&it.FileName, &it.Path, &it.Segment, &it.SizeBytes, &dirKey); err != nil {
				frows.Close()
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
			items = append(items, it)
		}
		if err := frows.Err(); err != nil {
			frows.Close()
			return sec, err
		}
		frows.Close()
		sec.Groups = append(sec.Groups, dupFileGroup{Type: "file", Key: g.key, Count: g.count, Items: items})
	}
	return sec, nil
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
	codeSec, err := s.duplicateCodeGroups(ctx, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	titleSec, err := s.duplicateTitleGroups(ctx, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	fileSec, err := s.duplicateFileGroups(ctx, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, duplicatesResponse{
		GeneratedAt: time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Limit:       limit,
		Code:        codeSec,
		Title:       titleSec,
		File:        fileSec,
	})
}
