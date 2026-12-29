package emby

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/knifezred/emby-next/internal/store"
)

// GET /Users/{userId}/Items and GET /Items
func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
	uid, auth, ok := s.effectiveUser(w, r)
	if !ok {
		return
	}
	// /Items?UserId= is used by some clients; /Users/{userId}/Items is primary.
	iq := parseItemQuery(r, s.cfg.DefaultLimit, s.cfg.MaxLimit, auth.User.IsAdmin)
	iq.UserID = uid
	s.serveItems(w, r, uid, iq)
}

// GET /Users/{userId}/Items
func (s *Server) handleUserItems(w http.ResponseWriter, r *http.Request) {
	uid, auth, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	iq := parseItemQuery(r, s.cfg.DefaultLimit, s.cfg.MaxLimit, auth.User.IsAdmin)
	iq.UserID = uid
	s.serveItems(w, r, uid, iq)
}

func (s *Server) serveItems(w http.ResponseWriter, r *http.Request, uid int64, iq itemQuery) {
	ctx := r.Context()
	parent := iq.ParentID

	// Explicit BoxSets view or BoxSet-only requests.
	if parent == strconv.FormatInt(boxSetsViewID, 10) {
		s.serveBoxSets(w, r, uid, iq)
		return
	}
	if iq.includesOnlyNonMovies() {
		switch {
		case iq.includesBoxSet():
			s.serveBoxSets(w, r, uid, iq)
		case iq.IncludeTypes["collectionfolder"]:
			s.serveViews(w, r, uid, iq)
		default:
			writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, TotalRecordCount: 0, StartIndex: iq.StartIndex})
		}
		return
	}

	// Library view as parent.
	if parent != "" {
		if libID, ok := parseViewItemID(parent); ok {
			if _, err := s.db.GetLibrary(ctx, libID); err != nil {
				writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, TotalRecordCount: 0, StartIndex: iq.StartIndex})
				return
			}
			params := movieParamsFromQuery(iq)
			params.libID = &libID
			s.serveMovieList(w, r, uid, params)
			return
		}
		if cid, ok := parseCollectionItemID(parent); ok {
			if _, err := s.getCollection(ctx, cid); err != nil {
				writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, TotalRecordCount: 0, StartIndex: iq.StartIndex})
				return
			}
			params := movieParamsFromQuery(iq)
			params.collectionID = &cid
			s.serveMovieList(w, r, uid, params)
			return
		}
		// Parent is a movie or unknown item: no children in the index phase.
		if mid, ok := parseIDParam(parent); ok {
			if _, err := s.getMovie(ctx, mid); err == nil {
				writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, TotalRecordCount: 0, StartIndex: iq.StartIndex})
				return
			}
		}
		writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, TotalRecordCount: 0, StartIndex: iq.StartIndex})
		return
	}

	// No ParentId: views by default, all movies for global search/recursive requests.
	if iq.SearchTerm != "" || iq.Recursive || iq.includesMovie() {
		params := movieParamsFromQuery(iq)
		s.serveMovieList(w, r, uid, params)
		return
	}
	s.serveViews(w, r, uid, iq)
}

func movieParamsFromQuery(iq itemQuery) movieListParams {
	return movieListParams{
		ids:        iq.IDs,
		search:     iq.SearchTerm,
		genres:     iq.Genres,
		years:      iq.Years,
		person:     iq.Person,
		personIDs:  iq.PersonIDs,
		filters:    iq.Filters,
		isPlayed:   iq.IsPlayed,
		isFavorite: iq.IsFavorite,
		sortBy:     iq.SortBy,
		sortOrder:  iq.SortOrder,
		start:      iq.StartIndex,
		limit:      iq.Limit,
		userID:     iq.UserID,
	}
}

func (s *Server) serveMovieList(w http.ResponseWriter, r *http.Request, uid int64, params movieListParams) {
	rows, total, err := s.listMovies(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	udMap, err := s.loadUserDataMap(r.Context(), uid, ids)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	iq := itemQuery{Fields: map[string]bool{}}
	q := r.URL.Query()
	for _, f := range splitCSV(q.Get("Fields")) {
		iq.Fields[strings.ToLower(f)] = true
	}
	admin := false
	if auth, ok := s.currentAuth(r); ok {
		admin = auth.User.IsAdmin
	}
	opts := listOptions{
		IncludeOverview: iq.Fields["overview"],
		IncludePeople:   iq.Fields["people"] || iq.Fields["actors"],
		Admin:           admin,
	}
	items := make([]BaseItemDto, 0, len(rows))
	for _, row := range rows {
		dto := s.buildMovieDto(row, udMap[row.ID], opts)
		if opts.IncludePeople {
			if people, err := s.loadPeople(r.Context(), row.ID); err == nil {
				dto.People = people
			}
		}
		items = append(items, dto)
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: total, StartIndex: params.start})
}

// ---- views ----

func (s *Server) buildViewDtos(ctx context.Context) ([]BaseItemDto, error) {
	libs, err := s.db.ListLibraries(ctx)
	if err != nil {
		return nil, err
	}
	counts := map[int64]int64{}
	rows, err := s.db.Query(ctx, "SELECT library_id, COUNT(*) FROM movies GROUP BY library_id")
	if err == nil {
		for rows.Next() {
			var id, n int64
			if rows.Scan(&id, &n) == nil {
				counts[id] = n
			}
		}
		rows.Close()
	}
	out := make([]BaseItemDto, 0, len(libs)+1)
	for _, lib := range libs {
		n := int(counts[lib.ID])
		ct := "movies"
		if lib.Type == "tvshows" {
			ct = "tvshows"
		}
		out = append(out, BaseItemDto{
			Name:               lib.Name,
			ServerId:           s.serverID,
			Id:                 viewItemID(lib.ID),
			Type:               "CollectionFolder",
			IsFolder:           true,
			CollectionType:     ct,
			ImageTags:          map[string]string{},
			BackdropImageTags:  []string{},
			ChildCount:         n,
			RecursiveItemCount: n,
		})
	}
	var boxCount int
	_ = s.db.QueryRow(ctx, "SELECT COUNT(*) FROM collections").Scan(&boxCount)
	out = append(out, BaseItemDto{
		Name:               "Collections",
		ServerId:           s.serverID,
		Id:                 strconv.FormatInt(boxSetsViewID, 10),
		Type:               "CollectionFolder",
		IsFolder:           true,
		CollectionType:     "boxsets",
		ImageTags:          map[string]string{},
		BackdropImageTags:  []string{},
		ChildCount:         boxCount,
		RecursiveItemCount: boxCount,
	})
	return out, nil
}

func (s *Server) serveViews(w http.ResponseWriter, r *http.Request, uid int64, iq itemQuery) {
	views, err := s.buildViewDtos(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	total := len(views)
	start, end := clampSlice(iq.StartIndex, iq.Limit, total)
	writeJSON(w, http.StatusOK, QueryResult{Items: views[start:end], TotalRecordCount: total, StartIndex: start})
}

func clampSlice(start, limit, total int) (int, int) {
	if start < 0 {
		start = 0
	}
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}
	return start, end
}

// GET /Users/{userId}/Views
func (s *Server) handleViews(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	views, err := s.buildViewDtos(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	_ = uid
	writeJSON(w, http.StatusOK, QueryResult{Items: views, TotalRecordCount: len(views), StartIndex: 0})
}

// ---- box sets ----

func (s *Server) serveBoxSets(w http.ResponseWriter, r *http.Request, uid int64, iq itemQuery) {
	ctx := r.Context()
	where := ""
	args := []any{}
	if iq.SearchTerm != "" {
		where = ` WHERE name LIKE ? ESCAPE '\'`
		args = append(args, "%"+escapeLike(iq.SearchTerm)+"%")
	}
	var total int
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM collections"+where, args...).Scan(&total); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	start, end := clampSlice(iq.StartIndex, iq.Limit, total)
	q := `SELECT c.id, c.name, c.created_at, c.updated_at,
		(SELECT COUNT(*) FROM collection_items ci WHERE ci.collection_id = c.id) AS child_count
		FROM collections c` + where + ` ORDER BY LOWER(c.name), c.id LIMIT ? OFFSET ?`
	qargs := append(append([]any{}, args...), end-start, start)
	rows, err := s.db.Query(ctx, q, qargs...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer rows.Close()
	items := make([]BaseItemDto, 0, end-start)
	for rows.Next() {
		dto, err := scanBoxSet(rows, s.serverID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		items = append(items, dto)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: total, StartIndex: start})
}

func scanBoxSet(sc interface{ Scan(...any) error }, serverID string) (BaseItemDto, error) {
	var id int64
	var name, created, updated string
	var childCount int
	if err := sc.Scan(&id, &name, &created, &updated, &childCount); err != nil {
		return BaseItemDto{}, err
	}
	return BaseItemDto{
		Name:               name,
		ServerId:           serverID,
		Id:                 collectionItemID(id),
		Type:               "BoxSet",
		IsFolder:           true,
		ImageTags:          map[string]string{},
		BackdropImageTags:  []string{},
		ChildCount:         childCount,
		RecursiveItemCount: childCount,
		DateCreated:        embyTime(created),
		SortName:           strings.ToLower(name),
		Etag:               etagFor(collectionItemID(id), updated),
		CanDownload:        false,
	}, nil
}

type collection struct {
	ID        int64
	Name      string
	CreatedAt string
	UpdatedAt string
}

func (s *Server) getCollection(ctx context.Context, id int64) (collection, error) {
	var c collection
	err := s.db.QueryRow(ctx, "SELECT id, name, created_at, updated_at FROM collections WHERE id = ?", id).
		Scan(&c.ID, &c.Name, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return collection{}, store.ErrNotFound
	}
	return c, err
}

// ---- latest ----

// GET /Users/{userId}/Items/Latest
func (s *Server) handleLatest(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	ctx := r.Context()
	q := r.URL.Query()
	limit := 20
	if v, err := strconv.Atoi(q.Get("Limit")); err == nil && v > 0 {
		limit = v
		if limit > 500 {
			limit = 500
		}
	}
	// Latest only returns movies; episode/series requests yield an empty array.
	types := splitCSV(q.Get("IncludeItemTypes"))
	if len(types) > 0 {
		hasMovie := false
		for _, t := range types {
			if strings.EqualFold(t, "movie") {
				hasMovie = true
			}
		}
		if !hasMovie {
			writeJSON(w, http.StatusOK, []BaseItemDto{})
			return
		}
	}
	params := movieListParams{userID: uid, start: 0, limit: limit, sortBy: "DateCreated", sortOrder: "Descending"}
	if parent := strings.TrimSpace(q.Get("ParentId")); parent != "" {
		libID, ok := parseViewItemID(parent)
		if !ok {
			writeJSON(w, http.StatusOK, []BaseItemDto{})
			return
		}
		params.libID = &libID
	}
	rows, _, err := s.listMovies(ctx, params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	udMap, _ := s.loadUserDataMap(ctx, uid, ids)
	opts := listOptions{}
	if strings.Contains(strings.ToLower(q.Get("Fields")), "overview") {
		opts.IncludeOverview = true
	}
	items := make([]BaseItemDto, 0, len(rows))
	for _, row := range rows {
		items = append(items, s.buildMovieDto(row, udMap[row.ID], opts))
	}
	writeJSON(w, http.StatusOK, items)
}

// ---- resume ----

type resumeRow struct {
	movieRow
	played     int64
	favorite   int64
	playCount  int64
	position   int64
	lastPlayed string
}

// GET /Users/{userId}/Items/Resume
func (s *Server) handleResume(w http.ResponseWriter, r *http.Request) {
	uid, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	ctx := r.Context()
	q := r.URL.Query()
	start := 0
	if v, err := strconv.Atoi(q.Get("StartIndex")); err == nil && v > 0 {
		start = v
	}
	limit := s.cfg.DefaultLimit
	if v, err := strconv.Atoi(q.Get("Limit")); err == nil && v > 0 {
		limit = v
	}
	var total int
	where := ` FROM user_data ud JOIN movies m ON m.id = ud.movie_id WHERE ud.user_id = ? AND ud.played = 0 AND ud.position_ticks > 0`
	if err := s.db.QueryRow(ctx, "SELECT COUNT(*)"+where, uid).Scan(&total); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	rows, err := s.db.Query(ctx, "SELECT "+movieColumns+", ud.played, ud.favorite, ud.play_count, ud.position_ticks, ud.last_played_at"+
		where+" ORDER BY ud.last_played_at DESC, m.id DESC LIMIT ? OFFSET ?", uid, limit, start)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	defer rows.Close()
	items := make([]BaseItemDto, 0)
	for rows.Next() {
		var rr resumeRow
		row, err := scanMovieRow(rows, &rr.played, &rr.favorite, &rr.playCount, &rr.position, &rr.lastPlayed)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		rr.movieRow = row
		ud := userItemDataFromRow(rr.played != 0, rr.favorite != 0, rr.playCount, rr.position, rr.lastPlayed)
		items = append(items, s.buildMovieDto(rr.movieRow, ud, listOptions{}))
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: items, TotalRecordCount: total, StartIndex: start})
}

// GET /Users/{userId}/Items/Counts
func (s *Server) handleCounts(w http.ResponseWriter, r *http.Request) {
	_, _, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	ctx := r.Context()
	var movies, boxSets int
	_ = s.db.QueryRow(ctx, "SELECT COUNT(*) FROM movies").Scan(&movies)
	_ = s.db.QueryRow(ctx, "SELECT COUNT(*) FROM collections").Scan(&boxSets)
	writeJSON(w, http.StatusOK, map[string]int{
		"MovieCount":      movies,
		"SeriesCount":     0,
		"EpisodeCount":    0,
		"ArtistCount":     0,
		"ProgramCount":    0,
		"TrailerCount":    0,
		"SongCount":       0,
		"AlbumCount":      0,
		"MusicVideoCount": 0,
		"BoxSetCount":     boxSets,
		"BookCount":       0,
		"ItemCount":       movies + boxSets,
	})
}

// ---- detail ----

func (s *Server) getMovie(ctx context.Context, id int64) (movieRow, error) {
	row := s.db.QueryRow(ctx, "SELECT "+movieColumns+" FROM movies m WHERE m.id = ?", id)
	r, err := scanMovieRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return movieRow{}, store.ErrNotFound
	}
	return r, err
}

// GET /Users/{userId}/Items/{itemId}
func (s *Server) handleUserItemDetail(w http.ResponseWriter, r *http.Request) {
	uid, auth, ok := s.authorizeUserPath(w, r, "userId")
	if !ok {
		return
	}
	s.serveItemDetail(w, r, uid, auth.User.IsAdmin)
}

// GET /Items/{itemId}
func (s *Server) handleItemDetail(w http.ResponseWriter, r *http.Request) {
	uid, auth, ok := s.effectiveUser(w, r)
	if !ok {
		return
	}
	s.serveItemDetail(w, r, uid, auth.User.IsAdmin)
}

func (s *Server) serveItemDetail(w http.ResponseWriter, r *http.Request, uid int64, admin bool) {
	ctx := r.Context()
	itemID := r.PathValue("itemId")
	if cid, ok := parseCollectionItemID(itemID); ok {
		c, err := s.getCollection(ctx, cid)
		if err != nil {
			writeNotFound(w, "collection not found")
			return
		}
		dto, err := scanBoxSet(s.db.QueryRow(ctx, `SELECT c.id, c.name, c.created_at, c.updated_at,
			(SELECT COUNT(*) FROM collection_items ci WHERE ci.collection_id = c.id) FROM collections c WHERE c.id = ?`, cid), s.serverID)
		if err != nil {
			writeNotFound(w, "collection not found")
			return
		}
		_ = c
		writeJSON(w, http.StatusOK, dto)
		return
	}
	if libID, ok := parseViewItemID(itemID); ok {
		views, err := s.buildViewDtos(ctx)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}
		for _, v := range views {
			if v.Id == itemID {
				writeJSON(w, http.StatusOK, v)
				return
			}
		}
		_ = libID
		writeNotFound(w, "view not found")
		return
	}
	if itemID == strconv.FormatInt(boxSetsViewID, 10) {
		views, _ := s.buildViewDtos(ctx)
		for _, v := range views {
			if v.Id == itemID {
				writeJSON(w, http.StatusOK, v)
				return
			}
		}
	}
	mid, ok := parseIDParam(itemID)
	if !ok {
		writeNotFound(w, "item not found")
		return
	}
	row, err := s.getMovie(ctx, mid)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeNotFound(w, "item not found")
		} else {
			writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		}
		return
	}
	udMap, err := s.loadUserDataMap(ctx, uid, []int64{mid})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	dto := s.buildMovieDto(row, udMap[mid], listOptions{IncludeOverview: true, IncludePeople: true, Admin: admin})
	if people, err := s.loadPeople(ctx, mid); err == nil {
		dto.People = people
	}
	dto.MediaSources = s.buildMediaSources(ctx, row, admin)
	dto.MediaStreams = []any{}
	writeJSON(w, http.StatusOK, dto)
}

// buildMediaSources maps versions/resources/files to Emby MediaSources.
func (s *Server) buildMediaSources(ctx context.Context, row movieRow, admin bool) []MediaSourceInfo {
	rows, err := s.db.Query(ctx, `SELECT v.name, r.id, r.label, r.segmented, r.status, r.anomaly_reason, f.path
		FROM resources r JOIN versions v ON v.id = r.version_id
		LEFT JOIN media_files f ON f.resource_id = r.id
		WHERE r.movie_id = ? ORDER BY v.sort_order, v.id, r.sort_order, r.id, f.sort_order, f.id`, row.ID)
	if err != nil {
		return []MediaSourceInfo{}
	}
	defer rows.Close()
	type resKey struct{ vid, rid int64 }
	order := []int64{}
	byID := map[int64]*MediaSourceInfo{}
	versionOf := map[int64]string{}
	for rows.Next() {
		var versionName, label, status, reason string
		var rid int64
		var segmented int
		var path sql.NullString
		if err := rows.Scan(&versionName, &rid, &label, &segmented, &status, &reason, &path); err != nil {
			continue
		}
		ms := byID[rid]
		if ms == nil {
			tag := ""
			if status != "ok" {
				tag = " [" + status + "]"
			}
			ms = &MediaSourceInfo{
				Protocol:             "File",
				Id:                   strconv.FormatInt(rid, 10),
				Type:                 "Default",
				Container:            "strm",
				Name:                 label + tag,
				IsRemote:             false,
				SupportsDirectPlay:   false,
				SupportsDirectStream: false,
				SupportsTranscoding:  false,
				MediaStreams:         []any{},
				RunTimeTicks:         row.RuntimeTicks.Int64,
			}
			byID[rid] = ms
			versionOf[rid] = versionName
			order = append(order, rid)
		}
		if admin && path.Valid && ms.Path == "" {
			ms.Path = path.String
		}
	}
	out := make([]MediaSourceInfo, 0, len(order))
	for _, rid := range order {
		out = append(out, *byID[rid])
	}
	if len(out) == 0 {
		return []MediaSourceInfo{}
	}
	return out
}

// GET /Users/{userId}/Items/{itemId}/SpecialFeatures
func (s *Server) handleSpecialFeatures(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.authorizeUserPath(w, r, "userId"); !ok {
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, TotalRecordCount: 0})
}

// ---- search hints ----

// GET /Search/Hints
func (s *Server) handleSearchHints(w http.ResponseWriter, r *http.Request) {
	uid, auth, ok := s.effectiveUser(w, r)
	if !ok {
		return
	}
	iq := parseItemQuery(r, s.cfg.DefaultLimit, s.cfg.MaxLimit, auth.User.IsAdmin)
	iq.UserID = uid
	params := movieParamsFromQuery(iq)
	rows, total, err := s.listMovies(r.Context(), params)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}
	hints := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		h := map[string]any{
			"ItemId":      strconv.FormatInt(row.ID, 10),
			"Id":          strconv.FormatInt(row.ID, 10),
			"Name":        row.Title,
			"Type":        "Movie",
			"MediaType":   "Video",
			"ServerId":    s.serverID,
			"IsFolder":    false,
			"MatchedTerm": iq.SearchTerm,
		}
		if row.Year.Valid {
			h["ProductionYear"] = int(row.Year.Int64)
		}
		if row.PosterVer != "" {
			h["PrimaryImageTag"] = row.PosterVer
		}
		if row.RuntimeTicks.Valid {
			h["RunTimeTicks"] = row.RuntimeTicks.Int64
		}
		hints = append(hints, h)
	}
	writeJSON(w, http.StatusOK, map[string]any{"SearchHints": hints, "TotalRecordCount": total})
}

// GET /Genres
func (s *Server) handleGenres(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.effectiveUser(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"Items": []map[string]any{}, "TotalRecordCount": 0})
}

// GET /Shows/NextUp (movies-only index: empty valid structure)
func (s *Server) handleNextUp(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.effectiveUser(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, QueryResult{Items: []BaseItemDto{}, TotalRecordCount: 0})
}
