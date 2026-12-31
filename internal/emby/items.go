package emby

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// movieRow is one row from the movies table.
type movieRow struct {
	ID             int64
	LibraryID      int64
	DirPath        string
	DirKey         string
	Code           string
	NFONum         string
	Title          string
	OriginalTitle  string
	SortTitle      string
	Year           sql.NullInt64
	Premiered      string
	RuntimeTicks   sql.NullInt64
	Overview       string
	Rating         sql.NullFloat64
	OfficialRating string
	Studio         string
	Genres         string
	Tags           string
	ProviderIDs    string
	PosterVer      string
	ThumbVer       string
	FanartVer      string
	CreatedAt      string
	UpdatedAt      string
}

const movieColumns = `m.id, m.library_id, m.dir_path, m.dir_key, m.code, m.nfo_num, m.title, m.original_title, m.sort_title,
	m.year, m.premiered, m.runtime_ticks, m.overview, m.rating, m.official_rating, m.studio, m.genres, m.tags,
	m.provider_ids, m.poster_ver, m.thumb_ver, m.fanart_ver, m.created_at, m.updated_at`

func scanMovieRow(sc interface{ Scan(...any) error }, extra ...any) (movieRow, error) {
	var r movieRow
	dest := []any{&r.ID, &r.LibraryID, &r.DirPath, &r.DirKey, &r.Code, &r.NFONum, &r.Title, &r.OriginalTitle, &r.SortTitle,
		&r.Year, &r.Premiered, &r.RuntimeTicks, &r.Overview, &r.Rating, &r.OfficialRating, &r.Studio, &r.Genres, &r.Tags,
		&r.ProviderIDs, &r.PosterVer, &r.ThumbVer, &r.FanartVer, &r.CreatedAt, &r.UpdatedAt}
	dest = append(dest, extra...)
	err := sc.Scan(dest...)
	return r, err
}

func splitDelimited(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, "\x1f")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// listOptions controls optional fields on list responses.
type listOptions struct {
	IncludeOverview bool
	IncludePeople   bool
	Admin           bool
}

// buildMovieDto converts a movie row into an Emby BaseItemDto.
func (s *Server) buildMovieDto(r movieRow, ud *UserItemDataDto, opts listOptions) BaseItemDto {
	if ud == nil {
		ud = emptyUserData()
	}
	dto := BaseItemDto{
		Name:              r.Title,
		ServerId:          s.serverID,
		Id:                strconv.FormatInt(r.ID, 10),
		Type:              "Movie",
		MediaType:         "Video",
		IsFolder:          false,
		PremiereDate:      embyTime(r.Premiered),
		OfficialRating:    r.OfficialRating,
		Genres:            splitDelimited(r.Genres),
		Tags:              splitDelimited(r.Tags),
		ImageTags:         map[string]string{},
		BackdropImageTags: []string{},
		UserData:          ud,
		LocationType:      "FileSystem",
		SortName:          r.SortTitle,
		DateCreated:       embyTime(r.CreatedAt),
		CanDownload:       false,
		Etag:              etagFor(strconv.FormatInt(r.ID, 10), r.UpdatedAt, r.PosterVer, r.ThumbVer),
	}
	if r.Year.Valid {
		dto.ProductionYear = int(r.Year.Int64)
	}
	if r.RuntimeTicks.Valid {
		dto.RunTimeTicks = r.RuntimeTicks.Int64
	}
	if r.Rating.Valid {
		dto.CommunityRating = r.Rating.Float64
	}
	if r.Studio != "" {
		dto.Studios = []NameIDPair{{Name: r.Studio, Id: "0"}}
	}
	if r.PosterVer != "" {
		dto.ImageTags["Primary"] = r.PosterVer
	}
	if r.ThumbVer != "" {
		dto.ImageTags["Thumb"] = r.ThumbVer
	}
	if r.FanartVer != "" {
		dto.BackdropImageTags = []string{r.FanartVer}
	}
	if r.ProviderIDs != "" && r.ProviderIDs != "{}" {
		m := map[string]string{}
		if json.Unmarshal([]byte(r.ProviderIDs), &m) == nil && len(m) > 0 {
			// Emby capitalizes provider keys in ProviderIds (Tmdb, Imdb...).
			out := map[string]string{}
			for k, v := range m {
				if k == "" {
					continue
				}
				out[strings.ToUpper(k[:1])+strings.ToLower(k[1:])] = v
			}
			dto.ProviderIds = out
		}
	}
	if opts.IncludeOverview {
		dto.Overview = r.Overview
	}
	if opts.Admin {
		dto.Path = r.DirPath
	}
	return dto
}

// loadPeople attaches people to a movie detail DTO.
func (s *Server) loadPeople(ctx context.Context, movieID int64) ([]BaseItemPerson, error) {
	rows, err := s.db.Query(ctx, `SELECT p.id, p.name, mp.kind, mp.role, mp.sort_order, mp.external_ids
		FROM movie_people mp JOIN persons p ON p.id = mp.person_id
		WHERE mp.movie_id = ? ORDER BY CASE mp.kind WHEN 'Actor' THEN 0 WHEN 'Director' THEN 1 ELSE 2 END, mp.sort_order, p.id`, movieID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []BaseItemPerson
	for rows.Next() {
		var pid int64
		var name, kind, role, extJSON string
		var order int
		if err := rows.Scan(&pid, &name, &kind, &role, &order, &extJSON); err != nil {
			return nil, err
		}
		p := BaseItemPerson{Name: name, Id: personItemID(pid), Type: kind, Role: role}
		if extJSON != "" && extJSON != "{}" {
			m := map[string]string{}
			if json.Unmarshal([]byte(extJSON), &m) == nil && len(m) > 0 {
				p.ProviderIds = m
			}
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// loadUserDataMap loads per-user state for a set of movies in batch chunks.
func (s *Server) loadUserDataMap(ctx context.Context, userID int64, ids []int64) (map[int64]*UserItemDataDto, error) {
	out := make(map[int64]*UserItemDataDto, len(ids))
	if userID == 0 || len(ids) == 0 {
		return out, nil
	}
	const chunk = 400
	for start := 0; start < len(ids); start += chunk {
		end := start + chunk
		if end > len(ids) {
			end = len(ids)
		}
		part := ids[start:end]
		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(part)), ",")
		args := make([]any, 0, len(part)+1)
		args = append(args, userID)
		for _, id := range part {
			args = append(args, id)
		}
		rows, err := s.db.Query(ctx, `SELECT movie_id, played, favorite, play_count, position_ticks, last_played_at
			FROM user_data WHERE user_id = ? AND movie_id IN (`+placeholders+`)`, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var mid, played, fav int64
			var pc, pos int64
			var last string
			if err := rows.Scan(&mid, &played, &fav, &pc, &pos, &last); err != nil {
				rows.Close()
				return nil, err
			}
			out[mid] = userItemDataFromRow(played != 0, fav != 0, pc, pos, last)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func personItemID(id int64) string { return "p" + strconv.FormatInt(id, 10) }

// The detail DTO uses a prefix to keep people distinct from movie IDs.
// Also accept legacy clients that send the bare numeric identifier.
func parsePersonIDs(raw string) []int64 {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var ids []int64
	for _, s := range splitCSV(raw) {
		s = strings.TrimPrefix(s, "p")
		if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
			ids = append(ids, n)
		}
	}
	// An explicitly invalid filter must not become an unfiltered library query.
	if len(ids) == 0 {
		return []int64{0}
	}
	return ids
}

// ---- item query parameters ----

type itemQuery struct {
	UserID       int64
	ParentID     string
	IncludeTypes map[string]bool
	ExcludeTypes map[string]bool
	MediaTypes   map[string]bool
	Recursive    bool
	StartIndex   int
	Limit        int
	LimitGiven   bool
	SortBy       string
	SortOrder    string
	SearchTerm   string
	Filters      []string
	IsPlayed     *bool
	IsFavorite   *bool
	Genres       []string
	Years        []int
	Person       string
	PersonIDs    []int64
	IDs          []int64
	Fields       map[string]bool
	Admin        bool
}

func parseBoolQuery(v string) *bool {
	v = strings.TrimSpace(strings.ToLower(v))
	if v == "" {
		return nil
	}
	if v == "true" || v == "1" || v == "yes" {
		b := true
		return &b
	}
	if v == "false" || v == "0" || v == "no" {
		b := false
		return &b
	}
	return nil
}

func splitCSV(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseItemQuery(r *http.Request, defaultLimit, maxLimit int, admin bool) itemQuery {
	q := r.URL.Query()
	iq := itemQuery{
		ParentID:     strings.TrimSpace(q.Get("ParentId")),
		IncludeTypes: map[string]bool{},
		ExcludeTypes: map[string]bool{},
		MediaTypes:   map[string]bool{},
		SearchTerm:   strings.TrimSpace(q.Get("SearchTerm")),
		Filters:      splitCSV(q.Get("Filters")),
		SortBy:       strings.TrimSpace(q.Get("SortBy")),
		SortOrder:    strings.TrimSpace(q.Get("SortOrder")),
		Fields:       map[string]bool{},
		Admin:        admin,
	}
	for _, t := range splitCSV(q.Get("IncludeItemTypes")) {
		iq.IncludeTypes[strings.ToLower(t)] = true
	}
	for _, t := range splitCSV(q.Get("ExcludeItemTypes")) {
		iq.ExcludeTypes[strings.ToLower(t)] = true
	}
	for _, t := range splitCSV(q.Get("MediaTypes")) {
		iq.MediaTypes[strings.ToLower(t)] = true
	}
	if v, err := strconv.Atoi(q.Get("StartIndex")); err == nil && v > 0 {
		iq.StartIndex = v
	}
	if raw := q.Get("Limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 {
			iq.Limit = v
			iq.LimitGiven = true
		}
	}
	if !iq.LimitGiven {
		iq.Limit = defaultLimit
	}
	if iq.Limit <= 0 {
		iq.Limit = 20
	}
	// Honor large explicit page requests; only guard against absurd values.
	if iq.Limit > 100000 {
		iq.Limit = 100000
	}
	iq.Recursive = strings.EqualFold(q.Get("Recursive"), "true") || q.Get("Recursive") == "1"
	iq.IsPlayed = parseBoolQuery(q.Get("IsPlayed"))
	iq.IsFavorite = parseBoolQuery(q.Get("IsFavorite"))
	if v := q.Get("Genres"); v != "" {
		iq.Genres = splitCSV(v)
	}
	if v := q.Get("Years"); v != "" {
		for _, y := range splitCSV(v) {
			if n, err := strconv.Atoi(y); err == nil {
				iq.Years = append(iq.Years, n)
			}
		}
	}
	iq.Person = strings.TrimSpace(q.Get("Person"))
	iq.PersonIDs = parsePersonIDs(q.Get("PersonIds"))
	if v := q.Get("Ids"); v != "" {
		for _, s := range splitCSV(v) {
			if n, err := strconv.ParseInt(s, 10, 64); err == nil && n > 0 {
				iq.IDs = append(iq.IDs, n)
			}
		}
	}
	for _, f := range splitCSV(q.Get("Fields")) {
		iq.Fields[strings.ToLower(f)] = true
	}
	return iq
}

// requestUserId resolves the effective user for /Users/{userId}... routes.
func (s *Server) authorizeUserPath(w http.ResponseWriter, r *http.Request, paramName string) (int64, *authContext, bool) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return 0, nil, false
	}
	raw := r.PathValue(paramName)
	if raw == "" {
		raw = r.URL.Query().Get(paramName)
	}
	uid, ok := parseIDParam(raw)
	if !ok {
		writeNotFound(w, "user not found")
		return 0, nil, false
	}
	if uid != auth.User.ID {
		if !auth.User.IsAdmin {
			writeForbidden(w, "user id does not match session")
			return 0, nil, false
		}
		if _, err := s.db.GetUserByID(r.Context(), uid); err != nil {
			writeNotFound(w, "user not found")
			return 0, nil, false
		}
	}
	return uid, auth, true
}

// effectiveUser resolves the user for endpoints that accept ?UserId=.
func (s *Server) effectiveUser(w http.ResponseWriter, r *http.Request) (int64, *authContext, bool) {
	auth, ok := s.requireAuth(w, r)
	if !ok {
		return 0, nil, false
	}
	raw := r.URL.Query().Get("UserId")
	if raw == "" {
		return auth.User.ID, auth, true
	}
	uid, ok := parseIDParam(raw)
	if !ok {
		writeNotFound(w, "user not found")
		return 0, nil, false
	}
	if uid != auth.User.ID {
		if !auth.User.IsAdmin {
			writeForbidden(w, "user id does not match session")
			return 0, nil, false
		}
		if _, err := s.db.GetUserByID(r.Context(), uid); err != nil {
			writeNotFound(w, "user not found")
			return 0, nil, false
		}
	}
	return uid, auth, true
}

func (iq itemQuery) includesMovie() bool {
	if len(iq.IncludeTypes) == 0 {
		return true
	}
	return iq.IncludeTypes["movie"]
}

func (iq itemQuery) includesBoxSet() bool {
	return iq.IncludeTypes["boxset"]
}

func (iq itemQuery) includesOnlyNonMovies() bool {
	return len(iq.IncludeTypes) > 0 && !iq.includesMovie()
}

// ---- movie listing with chunked keyset pagination ----

type movieListParams struct {
	libID        *int64
	collectionID *int64
	ids          []int64
	search       string
	genres       []string
	years        []int
	person       string
	personIDs    []int64
	filters      []string
	isPlayed     *bool
	isFavorite   *bool
	sortBy       string
	sortOrder    string
	start        int
	limit        int
	userID       int64
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int64Args(ids []int64) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = id
	}
	return out
}

// buildMovieWhere returns the FROM clause, WHERE clauses and args.
func buildMovieWhere(p movieListParams) (fromClause string, where []string, args []any) {
	fromClause = "FROM movies m"
	if p.collectionID != nil {
		fromClause += " JOIN collection_items ci ON ci.movie_id = m.id AND ci.collection_id = ?"
		args = append(args, *p.collectionID)
	}
	if p.libID != nil {
		where = append(where, "m.library_id = ?")
		args = append(args, *p.libID)
	}
	if len(p.ids) > 0 {
		where = append(where, "m.id IN ("+placeholders(len(p.ids))+")")
		args = append(args, int64Args(p.ids)...)
	}
	if len(p.genres) > 0 {
		for _, g := range p.genres {
			where = append(where, "instr(char(31)||m.genres||char(31), char(31)||?||char(31)) > 0")
			args = append(args, g)
		}
	}
	if len(p.years) > 0 {
		where = append(where, "m.year IN ("+placeholders(len(p.years))+")")
		for _, y := range p.years {
			args = append(args, y)
		}
	}
	if p.person != "" {
		where = append(where, "EXISTS (SELECT 1 FROM movie_people mp JOIN persons pp ON pp.id = mp.person_id WHERE mp.movie_id = m.id AND pp.name = ? COLLATE NOCASE)")
		args = append(args, p.person)
	}
	if len(p.personIDs) > 0 {
		where = append(where, "EXISTS (SELECT 1 FROM movie_people mp WHERE mp.movie_id = m.id AND mp.person_id IN ("+placeholders(len(p.personIDs))+"))")
		args = append(args, int64Args(p.personIDs)...)
	}
	for _, f := range p.filters {
		switch strings.ToLower(f) {
		case "isplayed":
			where = append(where, "EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.played = 1)")
			args = append(args, p.userID)
		case "isunplayed":
			where = append(where, "NOT EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.played = 1)")
			args = append(args, p.userID)
		case "isfavorite":
			where = append(where, "EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.favorite = 1)")
			args = append(args, p.userID)
		case "isresumable":
			where = append(where, "EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.played = 0 AND ud.position_ticks > 0)")
			args = append(args, p.userID)
		}
	}
	if p.isPlayed != nil {
		if *p.isPlayed {
			where = append(where, "EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.played = 1)")
		} else {
			where = append(where, "NOT EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.played = 1)")
		}
		args = append(args, p.userID)
	}
	if p.isFavorite != nil {
		if *p.isFavorite {
			where = append(where, "EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.favorite = 1)")
		} else {
			where = append(where, "NOT EXISTS (SELECT 1 FROM user_data ud WHERE ud.movie_id = m.id AND ud.user_id = ? AND ud.favorite = 1)")
		}
		args = append(args, p.userID)
	}
	if p.search != "" {
		pat := "%" + escapeLike(p.search) + "%"
		where = append(where, `(m.title LIKE ? ESCAPE '\' OR m.original_title LIKE ? ESCAPE '\' OR m.code LIKE ? ESCAPE '\' OR m.nfo_num LIKE ? ESCAPE '\'
			OR m.tags LIKE ? ESCAPE '\' OR m.id IN (SELECT mp.movie_id FROM movie_people mp JOIN persons pp ON pp.id = mp.person_id WHERE pp.name LIKE ? ESCAPE '\'))`)
		args = append(args, pat, pat, pat, pat, pat, pat)
	}
	return fromClause, where, args
}

type sortSpec struct {
	expr    string
	random  bool
	numeric bool
}

// resolveSort maps Emby SortBy names onto SQL expressions.
func resolveSort(sortBy, sortOrder string, defaultCollection bool) (spec sortSpec, desc bool) {
	desc = strings.HasPrefix(strings.ToLower(sortOrder), "desc")
	field := strings.ToLower(strings.TrimSpace(strings.Split(sortBy, ",")[0]))
	if field == "" {
		if defaultCollection {
			return sortSpec{expr: "ci.sort_order"}, false
		}
		return sortSpec{expr: "m.sort_title"}, desc
	}
	switch field {
	case "sortname", "name":
		return sortSpec{expr: "m.sort_title"}, desc
	case "productionyear":
		return sortSpec{expr: "COALESCE(m.year, 0)", numeric: true}, desc
	case "premieredate":
		return sortSpec{expr: "m.premiered"}, desc
	case "datecreated":
		return sortSpec{expr: "m.created_at"}, desc
	case "communityrating":
		return sortSpec{expr: "COALESCE(m.rating, 0)", numeric: true}, desc
	case "runtime":
		return sortSpec{expr: "COALESCE(m.runtime_ticks, 0)", numeric: true}, desc
	case "index", "id":
		return sortSpec{expr: "m.id", numeric: true}, desc
	case "random":
		return sortSpec{expr: "RANDOM()", random: true}, desc
	default:
		if defaultCollection {
			return sortSpec{expr: "ci.sort_order"}, false
		}
		return sortSpec{expr: "m.sort_title"}, false
	}
}

func normalizeKeyValue(v any) any {
	switch x := v.(type) {
	case []byte:
		return string(x)
	case int64, float64, string, nil:
		return x
	default:
		return fmt.Sprintf("%v", x)
	}
}

// listMovies executes a filtered, sorted, paginated movie query using chunked
// keyset reads so deep pages do not issue one giant LIMIT/OFFSET statement.
func (s *Server) listMovies(ctx context.Context, p movieListParams) ([]movieRow, int, error) {
	fromClause, where, baseArgs := buildMovieWhere(p)
	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}
	var total int
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) "+fromClause+whereSQL, baseArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if total == 0 || p.start >= total || p.limit <= 0 {
		return nil, total, nil
	}

	spec, desc := resolveSort(p.sortBy, p.sortOrder, p.collectionID != nil)
	dir := "ASC"
	if desc {
		dir = "DESC"
	}
	if spec.random {
		args := append(append([]any{}, baseArgs...), p.limit, p.start)
		q := "SELECT " + movieColumns + " " + fromClause + whereSQL + fmt.Sprintf(" ORDER BY RANDOM() LIMIT ? OFFSET ?")
		rows, err := s.db.Query(ctx, q, args...)
		if err != nil {
			return nil, 0, err
		}
		defer rows.Close()
		var out []movieRow
		for rows.Next() {
			r, err := scanMovieRow(rows)
			if err != nil {
				return nil, 0, err
			}
			out = append(out, r)
		}
		return out, total, rows.Err()
	}

	const chunkSize = 1000
	need := p.limit
	skip := p.start
	var out []movieRow
	hasCursor := false
	firstChunk := true
	var lastKey any
	var lastID int64

	for need > 0 {
		chunkWhere := whereSQL
		args := append([]any{}, baseArgs...)
		keyExpr := spec.expr
		if hasCursor {
			// Keyset predicate on (sort key, id) lets SQLite walk the covering
			// ordered index directly instead of re-sorting on every chunk.
			cmp := ">"
			if desc {
				cmp = "<"
			}
			cond := fmt.Sprintf("(%s, m.id) %s (?, ?)", keyExpr, cmp)
			if chunkWhere == "" {
				chunkWhere = " WHERE " + cond
			} else {
				chunkWhere = chunkWhere + " AND " + cond
			}
			args = append(args, lastKey, lastID)
		}
		fetch := chunkSize
		if need < fetch {
			fetch = need
		}
		q := "SELECT " + movieColumns + ", " + keyExpr + " AS sort_key " + fromClause + chunkWhere +
			fmt.Sprintf(" ORDER BY %s %s, m.id %s LIMIT ?", keyExpr, dir, dir)
		args = append(args, fetch)
		if firstChunk && skip > 0 {
			q += " OFFSET ?"
			args = append(args, skip)
		}
		rows, err := s.db.Query(ctx, q, args...)
		if err != nil {
			return nil, 0, err
		}
		got := 0
		for rows.Next() {
			var key any
			r, err := scanMovieRow(rows, &key)
			if err != nil {
				rows.Close()
				return nil, 0, err
			}
			got++
			lastKey = normalizeKeyValue(key)
			lastID = r.ID
			if need > 0 {
				out = append(out, r)
				need--
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, 0, err
		}
		rows.Close()
		firstChunk = false
		hasCursor = got > 0
		if got < fetch || need <= 0 {
			break
		}
	}
	return out, total, nil
}
