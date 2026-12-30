package emby

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/knifezred/emby-next/internal/scanner"
	"github.com/knifezred/emby-next/internal/store"
)

// ---- Metadata read / patch / NFO write ----

type adminPersonCredit struct {
	ID          int64             `json:"id,omitempty"`
	Name        string            `json:"name"`
	Role        string            `json:"role"`
	Type        string            `json:"type"`
	Order       int               `json:"order"`
	ExternalIDs map[string]string `json:"externalIds,omitempty"`
}

type adminMetadata struct {
	ID             int64               `json:"id"`
	LibraryID      int64               `json:"libraryId"`
	LibraryName    string              `json:"libraryName,omitempty"`
	Code           string              `json:"code"`
	NFONum         string              `json:"nfoNum"`
	Title          string              `json:"title"`
	OriginalTitle  string              `json:"originalTitle"`
	SortTitle      string              `json:"sortTitle"`
	Overview       string              `json:"overview"`
	Year           *int                `json:"year"`
	Premiered      string              `json:"premiered"`
	RuntimeMinutes *int                `json:"runtimeMinutes"`
	Rating         *float64            `json:"rating"`
	OfficialRating string              `json:"officialRating"`
	Studio         string              `json:"studio"`
	Genres         []string            `json:"genres"`
	Tags           []string            `json:"tags"`
	People         []adminPersonCredit `json:"people"`
	ProviderIDs    map[string]string   `json:"providerIds"`
	DirPath        string              `json:"dirPath"`
	NFOPath        string              `json:"nfoPath"`
	HasNFO         bool                `json:"hasNfo"`
	CreatedAt      string              `json:"createdAt"`
	UpdatedAt      string              `json:"updatedAt"`
}

func (s *Server) loadAdminMetadata(ctx context.Context, id int64) (adminMetadata, error) {
	row, err := s.getMovie(ctx, id)
	if err != nil {
		return adminMetadata{}, err
	}
	md := adminMetadata{
		ID:             row.ID,
		LibraryID:      row.LibraryID,
		Code:           row.Code,
		NFONum:         row.NFONum,
		Title:          row.Title,
		OriginalTitle:  row.OriginalTitle,
		SortTitle:      row.SortTitle,
		Overview:       row.Overview,
		Premiered:      row.Premiered,
		OfficialRating: row.OfficialRating,
		Studio:         row.Studio,
		Genres:         nonNilStrings(splitDelimited(row.Genres)),
		Tags:           nonNilStrings(splitDelimited(row.Tags)),
		DirPath:        row.DirPath,
		NFOPath:        scanner.NFOPath(row.DirPath),
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
		ProviderIDs:    map[string]string{},
		People:         []adminPersonCredit{},
	}
	if row.Year.Valid {
		y := int(row.Year.Int64)
		md.Year = &y
	}
	if row.RuntimeTicks.Valid {
		mins := int(row.RuntimeTicks.Int64 / 600000000)
		md.RuntimeMinutes = &mins
	}
	if row.Rating.Valid {
		r := row.Rating.Float64
		md.Rating = &r
	}
	_ = s.db.QueryRow(ctx, "SELECT name FROM libraries WHERE id = ?", row.LibraryID).Scan(&md.LibraryName)
	var hasNFO int
	_ = s.db.QueryRow(ctx, "SELECT has_nfo FROM movies WHERE id = ?", id).Scan(&hasNFO)
	md.HasNFO = hasNFO != 0
	if row.ProviderIDs != "" && row.ProviderIDs != "{}" {
		_ = json.Unmarshal([]byte(row.ProviderIDs), &md.ProviderIDs)
	}
	rows, err := s.db.Query(ctx, `SELECT p.id, p.name, mp.kind, mp.role, mp.sort_order, mp.external_ids
		FROM movie_people mp JOIN persons p ON p.id = mp.person_id
		WHERE mp.movie_id = ? ORDER BY mp.sort_order, p.id`, id)
	if err != nil {
		return md, err
	}
	defer rows.Close()
	for rows.Next() {
		var c adminPersonCredit
		var ext string
		if err := rows.Scan(&c.ID, &c.Name, &c.Type, &c.Role, &c.Order, &ext); err != nil {
			return md, err
		}
		if ext != "" && ext != "{}" {
			m := map[string]string{}
			if json.Unmarshal([]byte(ext), &m) == nil && len(m) > 0 {
				c.ExternalIDs = m
			}
		}
		md.People = append(md.People, c)
	}
	return md, rows.Err()
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

// GET /EmbyNext/Admin/Metadata/{id}
func (s *Server) handleAdminMetadataGet(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	id, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeNotFound(w, "movie not found")
		return
	}
	md, err := s.loadAdminMetadata(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "movie not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, md)
}

type metadataPersonInput struct {
	Name string `json:"name"`
	Role string `json:"role"`
	Type string `json:"type"`
}

type metadataPatchRequest struct {
	Title          *string                `json:"title"`
	OriginalTitle  *string                `json:"originalTitle"`
	SortTitle      *string                `json:"sortTitle"`
	Overview       *string                `json:"overview"`
	Year           *int                   `json:"year"`
	Premiered      *string                `json:"premiered"`
	RuntimeMinutes *int                   `json:"runtimeMinutes"`
	Rating         *float64               `json:"rating"`
	OfficialRating *string                `json:"officialRating"`
	Studio         *string                `json:"studio"`
	Genres         *[]string              `json:"genres"`
	Tags           *[]string              `json:"tags"`
	People         *[]metadataPersonInput `json:"people"`
}

func (req *metadataPatchRequest) empty() bool {
	return req.Title == nil && req.OriginalTitle == nil && req.SortTitle == nil && req.Overview == nil &&
		req.Year == nil && req.Premiered == nil && req.RuntimeMinutes == nil && req.Rating == nil &&
		req.OfficialRating == nil && req.Studio == nil && req.Genres == nil && req.Tags == nil && req.People == nil
}

func normalizePersonKind(v string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "actor":
		return "Actor", true
	case "director":
		return "Director", true
	case "writer":
		return "Writer", true
	default:
		return "", false
	}
}

func cleanFacetValues(items []string) ([]string, error) {
	seen := map[string]bool{}
	out := []string{}
	for _, raw := range items {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if utf8.RuneCountInString(v) > 100 {
			return nil, errors.New("facet value is too long (max 100 characters)")
		}
		key := strings.ToLower(v)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
		if len(out) > 100 {
			return nil, errors.New("too many values (max 100)")
		}
	}
	return out, nil
}

func (s *Server) normalizeMetadataPatch(req *metadataPatchRequest) ([]metadataPersonInput, error) {
	if req.empty() {
		return nil, errors.New("no fields to update")
	}
	if req.Title != nil {
		v := strings.TrimSpace(*req.Title)
		if v == "" {
			return nil, errors.New("title cannot be empty")
		}
		if utf8.RuneCountInString(v) > 300 {
			return nil, errors.New("title is too long (max 300 characters)")
		}
		*req.Title = v
	}
	for _, p := range []*string{req.OriginalTitle, req.SortTitle, req.OfficialRating, req.Studio} {
		if p != nil {
			*p = strings.TrimSpace(*p)
			if utf8.RuneCountInString(*p) > 300 {
				return nil, errors.New("field value is too long (max 300 characters)")
			}
		}
	}
	if req.Overview != nil {
		*req.Overview = strings.TrimSpace(*req.Overview)
		if utf8.RuneCountInString(*req.Overview) > 20000 {
			return nil, errors.New("overview is too long (max 20000 characters)")
		}
	}
	if req.Year != nil {
		if *req.Year != 0 && (*req.Year < 1800 || *req.Year > 2200) {
			return nil, errors.New("year must be 0 or between 1800 and 2200")
		}
	}
	if req.Premiered != nil {
		v := strings.TrimSpace(*req.Premiered)
		if v != "" {
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return nil, errors.New("premiered must use YYYY-MM-DD")
			}
		}
		*req.Premiered = v
	}
	if req.RuntimeMinutes != nil {
		if *req.RuntimeMinutes < 0 || *req.RuntimeMinutes > 100000 {
			return nil, errors.New("runtimeMinutes must be between 0 and 100000")
		}
	}
	if req.Rating != nil {
		if *req.Rating < 0 || *req.Rating > 10 {
			return nil, errors.New("rating must be between 0 and 10 (0 clears it)")
		}
	}
	if req.Genres != nil {
		vals, err := cleanFacetValues(*req.Genres)
		if err != nil {
			return nil, fmt.Errorf("genres: %w", err)
		}
		*req.Genres = vals
	}
	if req.Tags != nil {
		vals, err := cleanFacetValues(*req.Tags)
		if err != nil {
			return nil, fmt.Errorf("tags: %w", err)
		}
		*req.Tags = vals
	}
	var people []metadataPersonInput
	if req.People != nil {
		if len(*req.People) > 300 {
			return nil, errors.New("too many people (max 300)")
		}
		seen := map[string]bool{}
		for _, in := range *req.People {
			name := strings.TrimSpace(in.Name)
			if name == "" {
				return nil, errors.New("person name cannot be empty")
			}
			if utf8.RuneCountInString(name) > 200 {
				return nil, errors.New("person name is too long (max 200 characters)")
			}
			kind, ok := normalizePersonKind(in.Type)
			if !ok {
				return nil, fmt.Errorf("unsupported person type %q (use Actor, Director or Writer)", in.Type)
			}
			role := strings.TrimSpace(in.Role)
			if utf8.RuneCountInString(role) > 200 {
				return nil, errors.New("person role is too long (max 200 characters)")
			}
			key := strings.ToLower(name) + "\x1f" + kind + "\x1f" + strings.ToLower(role)
			if seen[key] {
				continue
			}
			seen[key] = true
			people = append(people, metadataPersonInput{Name: name, Role: role, Type: kind})
		}
	}
	return people, nil
}

// PATCH /EmbyNext/Items/{itemId}
func (s *Server) handleItemMetadataPatch(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	id, ok := parseIDParam(r.PathValue("itemId"))
	if !ok {
		writeNotFound(w, "movie not found")
		return
	}
	var req metadataPatchRequest
	if err := decodeJSONBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	people, err := s.normalizeMetadataPatch(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	ctx := r.Context()
	err = s.db.WriteCtx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		row, err := scanMovieRow(tx.QueryRowContext(ctx, "SELECT "+movieColumns+" FROM movies m WHERE m.id = ?", id))
		if errors.Is(err, sql.ErrNoRows) {
			return store.ErrNotFound
		}
		if err != nil {
			return err
		}
		title, originalTitle, sortTitle, overview := row.Title, row.OriginalTitle, row.SortTitle, row.Overview
		premiered, officialRating, studio := row.Premiered, row.OfficialRating, row.Studio
		year, runtimeTicks, rating := row.Year, row.RuntimeTicks, row.Rating
		genres, tags := row.Genres, row.Tags
		if req.Title != nil {
			title = *req.Title
			sortTitle = strings.ToLower(title)
		}
		if req.OriginalTitle != nil {
			originalTitle = *req.OriginalTitle
		}
		if req.SortTitle != nil {
			sortTitle = strings.ToLower(*req.SortTitle)
		}
		if sortTitle == "" && title != "" {
			sortTitle = strings.ToLower(title)
		}
		if req.Overview != nil {
			overview = *req.Overview
		}
		if req.Premiered != nil {
			premiered = *req.Premiered
		}
		if req.OfficialRating != nil {
			officialRating = *req.OfficialRating
		}
		if req.Studio != nil {
			studio = *req.Studio
		}
		if req.Year != nil {
			year = sql.NullInt64{}
			if *req.Year > 0 {
				year = sql.NullInt64{Int64: int64(*req.Year), Valid: true}
			}
		}
		if req.RuntimeMinutes != nil {
			runtimeTicks = sql.NullInt64{}
			if *req.RuntimeMinutes > 0 {
				runtimeTicks = sql.NullInt64{Int64: int64(*req.RuntimeMinutes) * 60 * 10_000_000, Valid: true}
			}
		}
		if req.Rating != nil {
			rating = sql.NullFloat64{}
			if *req.Rating > 0 {
				rating = sql.NullFloat64{Float64: *req.Rating, Valid: true}
			}
		}
		if req.Genres != nil {
			genres = strings.Join(*req.Genres, "\x1f")
		}
		if req.Tags != nil {
			tags = strings.Join(*req.Tags, "\x1f")
		}
		now := store.Now()
		if _, err := tx.ExecContext(ctx, `UPDATE movies SET title=?, original_title=?, sort_title=?, overview=?, year=?, premiered=?,
			runtime_ticks=?, rating=?, official_rating=?, studio=?, genres=?, tags=?, updated_at=? WHERE id=?`,
			title, originalTitle, sortTitle, overview, nullableInt64(year), premiered,
			nullableInt64(runtimeTicks), nullableFloat64(rating), officialRating, studio, genres, tags, now, id); err != nil {
			return err
		}
		if req.People != nil {
			// Preserve actor external IDs across edits: exact (name, kind, role)
			// match first, then (name, kind) fallback when only the role changed.
			preserveExact := map[string]string{}
			preserveKind := map[string]string{}
			prows, err := tx.QueryContext(ctx, `SELECT p.name, mp.kind, mp.role, mp.external_ids
				FROM movie_people mp JOIN persons p ON p.id = mp.person_id WHERE mp.movie_id = ?`, id)
			if err != nil {
				return err
			}
			for prows.Next() {
				var name, kind, role, ext string
				if err := prows.Scan(&name, &kind, &role, &ext); err != nil {
					prows.Close()
					return err
				}
				if ext == "" || ext == "{}" {
					continue
				}
				nameKey := strings.ToLower(name)
				kindKey := nameKey + "\x1f" + strings.ToLower(kind)
				preserveExact[kindKey+"\x1f"+strings.ToLower(strings.TrimSpace(role))] = ext
				if _, ok := preserveKind[kindKey]; !ok {
					preserveKind[kindKey] = ext
				}
			}
			if err := prows.Err(); err != nil {
				prows.Close()
				return err
			}
			prows.Close()
			if _, err := tx.ExecContext(ctx, "DELETE FROM movie_people WHERE movie_id = ?", id); err != nil {
				return err
			}
			for i, p := range people {
				if _, err := tx.ExecContext(ctx, "INSERT INTO persons(name) VALUES(?) ON CONFLICT(name) DO NOTHING", p.Name); err != nil {
					return err
				}
				var pid int64
				if err := tx.QueryRowContext(ctx, "SELECT id FROM persons WHERE name = ? COLLATE NOCASE", p.Name).Scan(&pid); err != nil {
					return err
				}
				nameKey := strings.ToLower(p.Name)
				kindKey := nameKey + "\x1f" + strings.ToLower(p.Type)
				ext := preserveExact[kindKey+"\x1f"+strings.ToLower(p.Role)]
				if ext == "" {
					ext = preserveKind[kindKey]
				}
				if ext == "" {
					ext = "{}"
				}
				if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO movie_people(movie_id, person_id, kind, role, sort_order, external_ids)
					VALUES(?,?,?,?,?,?)`, id, pid, p.Type, p.Role, i, ext); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "movie not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	md, err := s.loadAdminMetadata(ctx, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, md)
}

func nullableInt64(v sql.NullInt64) any {
	if v.Valid {
		return v.Int64
	}
	return nil
}

func nullableFloat64(v sql.NullFloat64) any {
	if v.Valid {
		return v.Float64
	}
	return nil
}

func metadataToNFO(md adminMetadata) scanner.NFO {
	doc := scanner.NFO{
		Title:          md.Title,
		OriginalTitle:  md.OriginalTitle,
		SortTitle:      md.SortTitle,
		Overview:       md.Overview,
		Studio:         md.Studio,
		OfficialRating: md.OfficialRating,
		Num:            md.NFONum,
		Premiered:      md.Premiered,
		Genres:         md.Genres,
		Tags:           md.Tags,
		UniqueIDs:      md.ProviderIDs,
		People:         make([]scanner.NFOPerson, 0, len(md.People)),
	}
	if md.Year != nil {
		doc.Year = *md.Year
	}
	if md.RuntimeMinutes != nil {
		doc.RuntimeMinutes = *md.RuntimeMinutes
	}
	if md.Rating != nil {
		v := *md.Rating
		doc.Rating = &v
	}
	for _, p := range md.People {
		doc.People = append(doc.People, scanner.NFOPerson{
			Name:        p.Name,
			Role:        p.Role,
			Type:        p.Type,
			Order:       p.Order,
			ExternalIDs: p.ExternalIDs,
		})
	}
	return doc
}

// POST /EmbyNext/Admin/Metadata/WriteNFO
func (s *Server) handleAdminWriteNFO(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var payload struct {
		MovieID int64 `json:"movieId"`
		Rescan  *bool `json:"rescan"`
	}
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	if payload.MovieID <= 0 {
		if v, err := strconv.ParseInt(strings.TrimSpace(r.URL.Query().Get("movieId")), 10, 64); err == nil {
			payload.MovieID = v
		}
	}
	if payload.MovieID <= 0 {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "movieId is required")
		return
	}
	ctx := r.Context()
	md, err := s.loadAdminMetadata(ctx, payload.MovieID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "movie not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	path, err := scanner.WriteNFOFile(md.DirPath, metadataToNFO(md))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "WriteFailed", err.Error())
		return
	}
	if err := s.db.ExecWrite(ctx, "UPDATE movies SET has_nfo = 1 WHERE id = ? AND has_nfo = 0", md.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	rescan := true
	if payload.Rescan != nil {
		rescan = *payload.Rescan
	}
	scanStarted := false
	if rescan && s.sc != nil {
		scanStarted = s.sc.StartScanAll(context.Background(), func(results []scanner.ScanResult, err error) {
			if err != nil {
				s.log.Error("post-NFO write scan failed", "error", err)
			}
		})
	}
	var size int64
	if st, err := os.Stat(path); err == nil {
		size = st.Size()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"movieId":       md.ID,
		"path":          path,
		"bytes":         size,
		"writtenAt":     ServerTime(),
		"rescanStarted": scanStarted,
	})
}

// ---- People listing / rename / merge ----

type adminPeopleList struct {
	Items            []facetPersonItem `json:"items"`
	TotalRecordCount int               `json:"totalRecordCount"`
	StartIndex       int               `json:"startIndex"`
}

// GET /EmbyNext/Admin/People
func (s *Server) handleAdminPeopleList(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	q := r.URL.Query()
	start, limit := parsePaging(q, 50, 200)
	items, total, err := s.queryPeople(r.Context(), strings.TrimSpace(q.Get("Q")), strings.TrimSpace(q.Get("Kind")),
		q.Get("SortBy"), q.Get("SortOrder"), start, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, adminPeopleList{Items: items, TotalRecordCount: total, StartIndex: start})
}

// PATCH /EmbyNext/Admin/People/{id}
func (s *Server) handleAdminPersonAction(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	id, ok := parseIDParam(r.PathValue("id"))
	if !ok {
		writeNotFound(w, "person not found")
		return
	}
	var payload struct {
		Name        *string `json:"name"`
		MergeIntoID *int64  `json:"mergeIntoId"`
	}
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	if payload.Name == nil && payload.MergeIntoID == nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "name or mergeIntoId is required")
		return
	}
	var newName string
	if payload.Name != nil {
		newName = strings.TrimSpace(*payload.Name)
		if newName == "" {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "name cannot be empty")
			return
		}
		if utf8.RuneCountInString(newName) > 200 {
			writeError(w, http.StatusBadRequest, "InvalidRequest", "name is too long (max 200 characters)")
			return
		}
	}
	merging := payload.MergeIntoID != nil
	if merging && *payload.MergeIntoID == id {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "cannot merge a person into itself")
		return
	}
	if merging && *payload.MergeIntoID <= 0 {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "invalid mergeIntoId")
		return
	}
	var targetID int64
	merged := false
	errConflict := errors.New("person name already exists")
	err := s.db.WriteCtx(r.Context(), func(ctx context.Context, tx *sql.Tx) error {
		var sourceName string
		if err := tx.QueryRowContext(ctx, "SELECT name FROM persons WHERE id = ?", id).Scan(&sourceName); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return store.ErrNotFound
			}
			return err
		}
		targetID = id
		if merging {
			var targetName string
			if err := tx.QueryRowContext(ctx, "SELECT name FROM persons WHERE id = ?", *payload.MergeIntoID).Scan(&targetName); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return store.ErrNotFound
				}
				return err
			}
			targetID = *payload.MergeIntoID
			// Transfer credits; duplicate credits are collapsed, external IDs kept
			// when the target credit has none.
			if _, err := tx.ExecContext(ctx, `INSERT INTO movie_people(movie_id, person_id, kind, role, sort_order, external_ids)
				SELECT movie_id, ?, kind, role, sort_order, external_ids FROM movie_people WHERE person_id = ?
				ON CONFLICT(movie_id, person_id, kind, role) DO UPDATE SET
					sort_order = MIN(movie_people.sort_order, excluded.sort_order),
					external_ids = CASE WHEN movie_people.external_ids IN ('', '{}') THEN excluded.external_ids ELSE movie_people.external_ids END`,
				targetID, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM movie_people WHERE person_id = ?", id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM persons WHERE id = ?", id); err != nil {
				return err
			}
			merged = true
		}
		if payload.Name != nil {
			var existing int64
			err := tx.QueryRowContext(ctx, "SELECT id FROM persons WHERE name = ? COLLATE NOCASE AND id NOT IN (?, ?)", newName, id, targetID).Scan(&existing)
			if err == nil {
				return errConflict
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE persons SET name = ? WHERE id = ?", newName, targetID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			writeNotFound(w, "person not found")
		case errors.Is(err, errConflict):
			writeError(w, http.StatusConflict, "PersonExists", err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		}
		return
	}
	result := map[string]any{"id": targetID, "merged": merged}
	if merged {
		result["mergedFromId"] = id
	}
	if payload.Name != nil {
		result["name"] = newName
	}
	writeJSON(w, http.StatusOK, result)
}

// ---- Genre / tag rename & delete ----

func facetKindColumn(raw string) (column, label string, ok bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "genre", "genres":
		return "genres", "genre", true
	case "tag", "tags":
		return "tags", "tag", true
	}
	return "", "", false
}

func transformFacetRaw(raw, from, to string, deleteMode bool) (string, bool) {
	vals := splitDelimited(raw)
	out := make([]string, 0, len(vals))
	changed := false
	seen := map[string]bool{}
	for _, v := range vals {
		if v == from {
			changed = true
			if deleteMode || to == "" {
				continue
			}
			key := strings.ToLower(to)
			if !seen[key] {
				seen[key] = true
				out = append(out, to)
			}
			continue
		}
		key := strings.ToLower(v)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
	}
	if !changed {
		return raw, false
	}
	return strings.Join(out, "\x1f"), true
}

func (s *Server) handleAdminFacetsRename(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var payload struct {
		Kind string `json:"kind"`
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	column, label, ok := facetKindColumn(payload.Kind)
	if !ok {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "kind must be genre or tag")
		return
	}
	from := strings.TrimSpace(payload.From)
	to := strings.TrimSpace(payload.To)
	if from == "" || to == "" {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "from and to are required")
		return
	}
	if from == to {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "from and to are identical")
		return
	}
	if utf8.RuneCountInString(from) > 100 || utf8.RuneCountInString(to) > 100 {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "values are too long (max 100 characters)")
		return
	}
	updated, err := s.rewriteFacetValues(r.Context(), column, from, to, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"kind": label, "from": from, "to": to, "moviesUpdated": updated})
}

func (s *Server) handleAdminFacetsDelete(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	var payload struct {
		Kind string `json:"kind"`
		Name string `json:"name"`
	}
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, "InvalidRequest", err.Error())
		return
	}
	column, label, ok := facetKindColumn(payload.Kind)
	if !ok {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "kind must be genre or tag")
		return
	}
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "InvalidRequest", "name is required")
		return
	}
	updated, err := s.rewriteFacetValues(r.Context(), column, name, "", true)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"kind": label, "name": name, "moviesUpdated": updated})
}

func (s *Server) rewriteFacetValues(ctx context.Context, column, from, to string, deleteMode bool) (int, error) {
	if column != "genres" && column != "tags" {
		return 0, fmt.Errorf("invalid facet column")
	}
	updated := 0
	err := s.db.WriteCtx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, "SELECT id, "+column+" FROM movies WHERE instr(char(31)||"+column+"||char(31), char(31)||?||char(31)) > 0", from)
		if err != nil {
			return err
		}
		type change struct {
			id  int64
			val string
		}
		var changes []change
		for rows.Next() {
			var id int64
			var raw string
			if err := rows.Scan(&id, &raw); err != nil {
				rows.Close()
				return err
			}
			if next, ok := transformFacetRaw(raw, from, to, deleteMode); ok {
				changes = append(changes, change{id: id, val: next})
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		now := store.Now()
		stmt, err := tx.PrepareContext(ctx, "UPDATE movies SET "+column+" = ?, updated_at = ? WHERE id = ?")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, c := range changes {
			if _, err := stmt.ExecContext(ctx, c.val, now, c.id); err != nil {
				return err
			}
			updated++
		}
		return nil
	})
	return updated, err
}
