package scanner

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/knifezred/emby-next/internal/config"
	"github.com/knifezred/emby-next/internal/store"
)

// Scan status values.
const (
	StatusCompleted = "completed"
	StatusAborted   = "aborted"
	StatusError     = "error"
)

// ScanResult summarizes one library scan.
type ScanResult struct {
	LibraryID   int64  `json:"libraryId"`
	LibraryName string `json:"libraryName"`
	RunID       int64  `json:"runId"`
	Status      string `json:"status"`
	Error       string `json:"error,omitempty"`
	Added       int    `json:"moviesAdded"`
	Updated     int    `json:"moviesUpdated"`
	Removed     int    `json:"moviesRemoved"`
	DirsSeen    int    `json:"dirsSeen"`
	DirsSkipped int    `json:"dirsSkipped"`
	Files       int    `json:"filesSeen"`
	Resources   int    `json:"resourcesSeen"`
	Anomalies   int    `json:"segmentedAnomalies"`
	DurationMs  int64  `json:"durationMs"`
}

// Scanner indexes STRM libraries into SQLite. All scans are serialized.
type Scanner struct {
	db  *store.DB
	cfg config.Config
	log *slog.Logger

	scanMu  sync.Mutex
	running atomic.Bool
}

// New creates a Scanner.
func New(db *store.DB, cfg config.Config, log *slog.Logger) *Scanner {
	if log == nil {
		log = slog.Default()
	}
	return &Scanner{db: db, cfg: cfg, log: log}
}

// Running reports whether a scan is in progress.
func (s *Scanner) Running() bool { return s.running.Load() }

// ScanAll scans every registered library in configuration order.
func (s *Scanner) ScanAll(ctx context.Context) ([]ScanResult, error) {
	libs, err := s.db.ListLibraries(ctx)
	if err != nil {
		return nil, err
	}
	results := make([]ScanResult, 0, len(libs))
	for _, lib := range libs {
		if ctx.Err() != nil {
			break
		}
		results = append(results, s.ScanLibrary(ctx, lib))
	}
	return results, nil
}

// ScanLibrary scans one library incrementally.
func (s *Scanner) ScanLibrary(ctx context.Context, lib store.Library) ScanResult {
	start := time.Now()
	res := ScanResult{LibraryID: lib.ID, LibraryName: lib.Name}
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	s.running.Store(true)
	defer s.running.Store(false)

	runID, err := s.startRun(ctx, lib.ID, start)
	if err != nil {
		res.Status = StatusError
		res.Error = err.Error()
		return res
	}
	res.RunID = runID
	finish := func(status, errText string) ScanResult {
		res.Added, res.Updated = s.takeBatchCounts(lib.ID)
		res.Status = status
		res.Error = errText
		res.DurationMs = time.Since(start).Milliseconds()
		_ = s.finishRun(context.Background(), runID, res)
		return res
	}

	rootInfo, err := os.Stat(lib.Path)
	if err != nil || !rootInfo.IsDir() {
		msg := fmt.Sprintf("library root unreachable: %s", lib.Path)
		if err != nil {
			msg = fmt.Sprintf("library root unreachable: %v", err)
		}
		s.log.Warn("scan aborted: library root unreachable", "library", lib.Name, "path", lib.Path, "error", err)
		return finish(StatusAborted, msg)
	}

	existingDirs, err := s.existingDirCount(ctx, lib.ID)
	if err != nil {
		return finish(StatusError, err.Error())
	}

	discovered, walkErrs := discoverLibrary(lib.Path)
	res.DirsSeen = len(discovered)
	if walkErrs != 0 {
		// Even a single failed Stat may otherwise prune one version of a movie.
		return finish(StatusAborted, fmt.Sprintf("incomplete directory walk (%d errors); index preserved", walkErrs))
	}
	if len(discovered) == 0 && existingDirs > 0 {
		msg := fmt.Sprintf("library appears empty (%d indexed directories); index preserved", existingDirs)
		s.log.Warn("scan aborted: abnormal empty library", "library", lib.Name, "indexed", existingDirs)
		return finish(StatusAborted, msg)
	}
	// Suspicious mass disappearance protection: if fewer than 10% of indexed
	// directories remain (and the library was non-trivial), preserve the index.
	if existingDirs >= 50 && len(discovered)*10 < existingDirs {
		msg := fmt.Sprintf("library shrank abnormally (%d found vs %d indexed); index preserved", len(discovered), existingDirs)
		s.log.Warn("scan aborted: suspicious empty library", "library", lib.Name, "found", len(discovered), "indexed", existingDirs)
		return finish(StatusAborted, msg)
	}

	signatures, err := s.loadDirSignatures(ctx, lib.ID)
	if err != nil {
		return finish(StatusError, err.Error())
	}

	seen := make(map[string]struct{}, len(discovered))
	for _, d := range discovered {
		seen[d.DirKey] = struct{}{}
	}
	fail := func(err error) ScanResult {
		if errors.Is(err, errReview) {
			return finish(StatusAborted, err.Error())
		}
		return finish(StatusError, err.Error())
	}
	prepared, err := s.planMoves(ctx, lib.ID, discovered, signatures, seen)
	if err != nil {
		return fail(err)
	}
	batch := make([]*pendingMovie, 0, s.cfg.ScanBatchSize)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := s.applyBatch(ctx, lib.ID, batch, signatures)
		batch = batch[:0]
		return err
	}

	for _, d := range discovered {
		if ctx.Err() != nil {
			return finish(StatusError, ctx.Err().Error())
		}
		if sig, ok := signatures[d.DirKey]; ok && sig == d.Signature {
			res.DirsSkipped++
			continue
		}
		pm := prepared[d.DirKey]
		if pm == nil {
			pm = s.buildPendingMovie(d)
		}
		res.Files += pm.FileCount
		res.Resources += pm.ResourceCount
		res.Anomalies += pm.AnomalyCount
		batch = append(batch, pm)
		if len(batch) >= s.cfg.ScanBatchSize {
			if err := flush(); err != nil {
				return fail(err)
			}
		}
	}
	if err := flush(); err != nil {
		return fail(err)
	}

	removed, err := s.removeUnseen(ctx, lib, seen)
	if err != nil {
		return fail(err)
	}
	res.Removed = removed

	return finish(StatusCompleted, "")
}

// ---- scan run bookkeeping ----

func (s *Scanner) startRun(ctx context.Context, libID int64, started time.Time) (int64, error) {
	var id int64
	err := s.db.Write(func(ctx context.Context, tx *sql.Tx) error {
		r, err := tx.ExecContext(ctx, "INSERT INTO scan_runs(library_id, started_at, status) VALUES(?,?,?)", libID, started.UTC().Format("2006-01-02T15:04:05.000Z"), "running")
		if err != nil {
			return err
		}
		id, _ = r.LastInsertId()
		return nil
	})
	return id, err
}

func (s *Scanner) finishRun(ctx context.Context, runID int64, res ScanResult) error {
	status := res.Status
	if status == "" {
		status = StatusCompleted
	}
	return s.db.Write(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `UPDATE scan_runs SET finished_at=?, status=?, movies_added=?, movies_updated=?, movies_removed=?,
			dirs_seen=?, dirs_skipped=?, files_seen=?, resources_seen=?, segmented_anomalies=?, error_text=? WHERE id=?`,
			time.Now().UTC().Format("2006-01-02T15:04:05.000Z"), status, res.Added, res.Updated, res.Removed,
			res.DirsSeen, res.DirsSkipped, res.Files, res.Resources, res.Anomalies, res.Error, runID)
		return err
	})
}

func (s *Scanner) existingDirCount(ctx context.Context, libID int64) (int, error) {
	var n int
	err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM movies WHERE library_id = ?", libID).Scan(&n)
	return n, err
}

func (s *Scanner) loadDirSignatures(ctx context.Context, libID int64) (map[string]string, error) {
	rows, err := s.db.Query(ctx, "SELECT dir_key, signature FROM dir_state WHERE library_id = ?", libID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, sig string
		if err := rows.Scan(&k, &sig); err != nil {
			return nil, err
		}
		out[k] = sig
	}
	return out, rows.Err()
}

// batchCountMu guards the per-library added/updated counters reported after a
// scan. Only one scan runs at a time, so a simple struct suffices.
type scanCounters struct {
	added, updated int
}

var (
	countersMu sync.Mutex
	counters   = map[int64]*scanCounters{}
)

func (s *Scanner) addBatchCounts(libID int64, added, updated int) {
	countersMu.Lock()
	defer countersMu.Unlock()
	c := counters[libID]
	if c == nil {
		c = &scanCounters{}
		counters[libID] = c
	}
	c.added += added
	c.updated += updated
}

func (s *Scanner) takeBatchCounts(libID int64) (added, updated int) {
	countersMu.Lock()
	defer countersMu.Unlock()
	if c := counters[libID]; c != nil {
		added, updated = c.added, c.updated
		delete(counters, libID)
	}
	return
}

func (s *Scanner) removeUnseen(ctx context.Context, lib store.Library, seen map[string]struct{}) (int, error) {
	libID := lib.ID
	rows, err := s.db.Query(ctx, "SELECT id, dir_key FROM movies WHERE library_id = ?", libID)
	if err != nil {
		return 0, err
	}
	type pair struct {
		id  int64
		key string
	}
	var stale []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.id, &p.key); err != nil {
			rows.Close()
			return 0, err
		}
		if _, ok := seen[p.key]; !ok {
			stale = append(stale, p)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(stale) == 0 {
		return 0, nil
	}
	// A successful ReadDir on an empty mount is indistinguishable from
	// removing all its children. Only prune missing leaves of live branches.
	active := map[string]bool{".": true}
	for key := range seen {
		for dir := path.Dir(key); !active[dir]; dir = path.Dir(dir) {
			active[dir] = true
		}
	}
	for _, p := range stale {
		_, err := os.Stat(filepath.Join(lib.Path, filepath.FromSlash(p.key)))
		if !os.IsNotExist(err) || !active[path.Dir(p.key)] {
			return 0, fmt.Errorf("%w: empty or unavailable branch at %q; removal deferred", errReview, p.key)
		}
	}
	err = s.db.Write(func(ctx context.Context, tx *sql.Tx) error {
		for _, p := range stale {
			// A missing directory may be a move without a usable external ID.
			// Guard in the writer transaction so a concurrent favorite cannot be lost.
			result, err := tx.ExecContext(ctx, `DELETE FROM movies WHERE id=? AND library_id=? AND dir_key=?
				AND NOT EXISTS (SELECT 1 FROM user_data WHERE movie_id=movies.id)
				AND NOT EXISTS (SELECT 1 FROM collection_items WHERE movie_id=movies.id)`, p.id, libID, p.key)
			if err != nil {
				return err
			}
			if n, err := result.RowsAffected(); err != nil {
				return err
			} else if n == 0 {
				return fmt.Errorf("%w: retained missing movie %q with user history or collection membership", errReview, p.key)
			}
			if _, err := tx.ExecContext(ctx, "DELETE FROM dir_state WHERE library_id = ? AND dir_key = ?", libID, p.key); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return len(stale), nil
}

// ---- discovery ----

type discoveredDir struct {
	DirPath   string
	DirKey    string
	Signature string
	DirMTime  int64
	Files     []FileInput
	Meta      map[string]fileMeta // lower-cased name -> meta
	NFOExists bool
}

type fileMeta struct {
	Name    string
	Size    int64
	MTimeNS int64
}

var skipDirNames = map[string]bool{
	"@eaDir": true, "#recycle": true, "$RECYCLE.BIN": true, "System Volume Information": true,
	"node_modules": true, ".git": true,
}

func discoverLibrary(root string) ([]discoveredDir, int) {
	var out []discoveredDir
	walkErrs := 0
	stack := []string{root}
	for len(stack) > 0 {
		dir := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		entries, err := os.ReadDir(dir)
		if err != nil {
			walkErrs++
			continue
		}
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			rel = filepath.Base(dir)
		}
		dirKey := filepath.ToSlash(rel)
		if dirKey == "." {
			dirKey = ""
		}

		var files []FileInput
		meta := map[string]fileMeta{}
		var subdirs []string
		h := sha256.New()
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			if e.IsDir() {
				if skipDirNames[name] {
					continue
				}
				subdirs = append(subdirs, filepath.Join(dir, name))
				fmt.Fprintf(h, "d:%s\x00", name)
				continue
			}
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			ext := strings.ToLower(filepath.Ext(name))
			lower := strings.ToLower(name)
			relevant := ext == ".strm" || lower == "movie.nfo"
			var info os.FileInfo
			if relevant {
				info, err = e.Info()
				if err != nil {
					walkErrs++
					continue
				}
			}
			if ext == ".strm" && info != nil {
				files = append(files, FileInput{
					Name:    name,
					RelPath: joinRel(dirKey, name),
					Path:    filepath.Join(dir, name),
					Size:    info.Size(),
					MTimeNS: info.ModTime().UnixNano(),
				})
				fmt.Fprintf(h, "f:%s:%d:%d\x00", name, info.Size(), info.ModTime().UnixNano())
			} else if isMetadataFile(lower) && ext != ".strm" {
				if info == nil {
					info, err = e.Info()
					if err != nil {
						continue
					}
				}
				meta[lower] = fileMeta{Name: name, Size: info.Size(), MTimeNS: info.ModTime().UnixNano()}
				fmt.Fprintf(h, "m:%s:%d:%d\x00", name, info.Size(), info.ModTime().UnixNano())
			} else {
				fmt.Fprintf(h, "o:%s\x00", name)
			}
		}

		if len(files) > 0 {
			// A parent and its children may each contain distinct movies.
			sort.Slice(files, func(i, j int) bool { return naturalLess(files[i].Name, files[j].Name) })
			_, nfoOK := meta["movie.nfo"]
			dm, _ := os.Stat(dir)
			var mtime int64
			if dm != nil {
				mtime = dm.ModTime().UnixNano()
			}
			out = append(out, discoveredDir{
				DirPath:   dir,
				DirKey:    dirKey,
				Signature: hex.EncodeToString(h.Sum(nil)),
				DirMTime:  mtime,
				Files:     files,
				Meta:      meta,
				NFOExists: nfoOK,
			})
		}
		for i := len(subdirs) - 1; i >= 0; i-- {
			if strings.EqualFold(filepath.Base(subdirs[i]), "extrafanart") {
				continue
			}
			stack = append(stack, subdirs[i])
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DirKey < out[j].DirKey })
	return out, walkErrs
}

func joinRel(dirKey, name string) string {
	if dirKey == "" {
		return name
	}
	return dirKey + "/" + name
}

var posterNames = []string{"poster.jpg", "poster.jpeg", "poster.png", "poster.webp", "folder.jpg", "folder.png"}
var thumbNames = []string{"thumb.jpg", "thumb.jpeg", "thumb.png", "thumb.webp"}
var fanartNames = []string{"fanart.jpg", "fanart.jpeg", "fanart.png", "fanart.webp", "backdrop.jpg", "backdrop.jpeg", "backdrop.png", "backdrop.webp"}

func isMetadataFile(lower string) bool {
	if lower == "movie.nfo" {
		return true
	}
	for _, n := range posterNames {
		if lower == n {
			return true
		}
	}
	for _, n := range thumbNames {
		if lower == n {
			return true
		}
	}
	for _, n := range fanartNames {
		if lower == n {
			return true
		}
	}
	return false
}

func firstImageMeta(meta map[string]fileMeta, names []string) (fileMeta, bool) {
	for _, n := range names {
		if m, ok := meta[n]; ok {
			return m, true
		}
	}
	return fileMeta{}, false
}

func imageVersionTag(m fileMeta, ok bool) string {
	if !ok {
		return ""
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d", strings.ToLower(m.Name), m.Size, m.MTimeNS)))
	return hex.EncodeToString(sum[:6])
}

// ---- pending movie construction ----

type pendingMovie struct {
	previousDir   *string
	DirKey        string
	DirPath       string
	Signature     string
	DirMTime      int64
	FileCount     int
	ResourceCount int
	AnomalyCount  int
	HasNFO        bool

	Code           string
	NFONum         string
	Title          string
	OriginalTitle  string
	SortTitle      string
	Overview       string
	Premiered      string
	Year           *int
	RuntimeTicks   *int64
	Rating         *float64
	OfficialRating string
	Studio         string
	Genres         []string
	Tags           []string
	ProviderIDs    map[string]string
	People         []NFOPerson
	PosterVer      string
	ThumbVer       string
	FanartVer      string
	Versions       []VersionGroup
}

func (s *Scanner) buildPendingMovie(d discoveredDir) *pendingMovie {
	pm := &pendingMovie{
		DirKey:      d.DirKey,
		DirPath:     d.DirPath,
		Signature:   d.Signature,
		DirMTime:    d.DirMTime,
		FileCount:   len(d.Files),
		HasNFO:      d.NFOExists,
		ProviderIDs: map[string]string{},
	}
	var nfo NFO
	if d.NFOExists {
		nfoPath := filepath.Join(d.DirPath, "movie.nfo")
		for _, m := range d.Meta {
			if strings.EqualFold(m.Name, "movie.nfo") {
				nfoPath = filepath.Join(d.DirPath, m.Name)
				break
			}
		}
		parsed, err := ParseNFOFile(nfoPath)
		if err != nil {
			s.log.Warn("nfo parse failed; indexing without metadata", "path", nfoPath, "error", err)
		} else {
			nfo = parsed
		}
	}

	dirBase := filepath.Base(d.DirPath)
	code := ExtractCode(nfo.Num)
	if code == "" {
		code = ExtractCode(dirBase)
	}
	if code == "" && len(d.Files) > 0 {
		code = ExtractCode(d.Files[0].Name)
	}
	pm.Code = code
	pm.NFONum = strings.TrimSpace(nfo.Num)

	grp := GroupFiles(code, d.Files)
	pm.Versions = grp.Versions
	for _, v := range grp.Versions {
		for _, r := range v.Resources {
			pm.ResourceCount++
			if r.Status != "ok" {
				pm.AnomalyCount++
			}
		}
	}

	// Metadata resolution with best-effort fallbacks.
	pm.Title = nfo.Title
	if pm.Title == "" {
		if code != "" {
			pm.Title = code
		} else {
			pm.Title = dirBase
		}
	}
	pm.OriginalTitle = nfo.OriginalTitle
	// sort_title is always stored lower-cased so binary comparisons and the
	// (sort_title, id) index provide case-insensitive ordering.
	pm.SortTitle = strings.ToLower(nfo.SortTitle)
	if pm.SortTitle == "" {
		pm.SortTitle = strings.ToLower(pm.Title)
	}
	pm.Overview = nfo.Overview
	pm.Premiered = nfo.Premiered
	if nfo.Year > 0 {
		y := nfo.Year
		pm.Year = &y
	}
	if nfo.RuntimeMinutes > 0 {
		ticks := int64(nfo.RuntimeMinutes) * 60 * 10_000_000
		pm.RuntimeTicks = &ticks
	}
	pm.Rating = nfo.Rating
	pm.OfficialRating = nfo.OfficialRating
	pm.Studio = nfo.Studio
	pm.Genres = nfo.Genres
	pm.Tags = nfo.Tags
	pm.People = nfo.People
	if len(nfo.UniqueIDs) > 0 {
		for k, v := range nfo.UniqueIDs {
			pm.ProviderIDs[k] = v
		}
	}

	poster, pok := firstImageMeta(d.Meta, posterNames)
	thumb, tok := firstImageMeta(d.Meta, thumbNames)
	fan, fok := firstImageMeta(d.Meta, fanartNames)
	if !tok && pok {
		// Fall back to the poster for the thumbnail rendition.
		thumb, tok = poster, true
	}
	pm.PosterVer = imageVersionTag(poster, pok)
	pm.ThumbVer = imageVersionTag(thumb, tok)
	pm.FanartVer = imageVersionTag(fan, fok)
	return pm
}

// ---- batched apply ----

type batchApplier struct {
	tx          *sql.Tx
	stmts       map[string]*sql.Stmt
	personCache map[string]int64
}

func (a *batchApplier) exec(ctx context.Context, key, query string, args ...any) (sql.Result, error) {
	st, ok := a.stmts[key]
	if !ok {
		var err error
		st, err = a.tx.PrepareContext(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("prepare %s: %w", key, err)
		}
		a.stmts[key] = st
	}
	return st.ExecContext(ctx, args...)
}

func (a *batchApplier) queryRow(ctx context.Context, key, query string, args ...any) *sql.Row {
	st, ok := a.stmts[key]
	if !ok {
		st, _ = a.tx.PrepareContext(ctx, query)
		a.stmts[key] = st
	}
	if st == nil {
		return nil
	}
	return st.QueryRowContext(ctx, args...)
}

func (s *Scanner) applyBatch(ctx context.Context, libID int64, batch []*pendingMovie, signatures map[string]string) error {
	if len(batch) == 0 {
		return nil
	}
	added, updated := 0, 0
	err := s.db.Write(func(ctx context.Context, tx *sql.Tx) error {
		a := &batchApplier{tx: tx, stmts: map[string]*sql.Stmt{}, personCache: map[string]int64{}}
		now := store.Now()
		for _, pm := range batch {
			isNew, err := applyMovie(ctx, a, libID, pm, now)
			if err != nil {
				return fmt.Errorf("apply %s: %w", pm.DirPath, err)
			}
			if isNew {
				added++
			} else {
				updated++
			}
			if _, err := a.exec(ctx, "dir_state", `INSERT INTO dir_state(library_id, dir_key, dir_mtime_ns, file_count, signature, last_scan_at, last_scan_id)
				VALUES(?,?,?,?,?,?,0)
				ON CONFLICT(library_id, dir_key) DO UPDATE SET dir_mtime_ns=excluded.dir_mtime_ns, file_count=excluded.file_count, signature=excluded.signature, last_scan_at=excluded.last_scan_at`,
				libID, pm.DirKey, pm.DirMTime, pm.FileCount, pm.Signature, now); err != nil {
				return err
			}
			signatures[pm.DirKey] = pm.Signature
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.addBatchCounts(libID, added, updated)
	return nil
}

func nullStr(p *string) any {
	if p == nil {
		return nil
	}
	return *p
}

func applyMovie(ctx context.Context, a *batchApplier, libID int64, pm *pendingMovie, now string) (isNew bool, err error) {
	// Resolve existing movie id.
	var movieID int64
	key := pm.DirKey
	if pm.previousDir != nil {
		key = *pm.previousDir
	}
	var previousCode, previousIDs string
	row := a.queryRow(ctx, "sel_movie", "SELECT id,code,provider_ids FROM movies WHERE library_id = ? AND dir_key = ?", libID, key)
	if row == nil {
		return false, errors.New("prepare sel_movie failed")
	}
	err = row.Scan(&movieID, &previousCode, &previousIDs)
	if errors.Is(err, sql.ErrNoRows) {
		if pm.previousDir != nil {
			return false, fmt.Errorf("%w: move source %q changed", errReview, key)
		}
		isNew = true
		providerJSON, _ := json.Marshal(pm.ProviderIDs)
		res, err := a.exec(ctx, "ins_movie", `INSERT INTO movies(library_id, dir_path, dir_key, has_nfo, code, nfo_num, title, original_title, sort_title, year, premiered, runtime_ticks, overview, rating, official_rating, studio, genres, tags, provider_ids, poster_ver, thumb_ver, fanart_ver, created_at, updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			libID, pm.DirPath, pm.DirKey, boolToInt(pm.HasNFO), pm.Code, pm.NFONum, pm.Title, pm.OriginalTitle, pm.SortTitle, nullIntPtr(pm.Year), pm.Premiered, nullInt64Ptr(pm.RuntimeTicks), pm.Overview, nullFloatPtr(pm.Rating), pm.OfficialRating, pm.Studio,
			strings.Join(pm.Genres, "\x1f"), strings.Join(pm.Tags, "\x1f"), string(providerJSON), pm.PosterVer, pm.ThumbVer, pm.FanartVer, now, now)
		if err != nil {
			return false, err
		}
		movieID, _ = res.LastInsertId()
	} else if err != nil {
		return false, err
	} else {
		if err := checkIdentity(previousCode, previousIDs, pm); err != nil {
			return false, err
		}
		if pm.previousDir != nil {
			if err := moveMovie(ctx, a.tx, libID, movieID, pm); err != nil {
				return false, err
			}
		}
		providerJSON, _ := json.Marshal(pm.ProviderIDs)
		if _, err := a.exec(ctx, "upd_movie", `UPDATE movies SET dir_path=?, has_nfo=?, code=?, nfo_num=?, title=?, original_title=?, sort_title=?, year=?, premiered=?, runtime_ticks=?, overview=?, rating=?, official_rating=?, studio=?, genres=?, tags=?, provider_ids=?, poster_ver=?, thumb_ver=?, fanart_ver=?, updated_at=? WHERE id=?`,
			pm.DirPath, boolToInt(pm.HasNFO), pm.Code, pm.NFONum, pm.Title, pm.OriginalTitle, pm.SortTitle, nullIntPtr(pm.Year), pm.Premiered, nullInt64Ptr(pm.RuntimeTicks), pm.Overview, nullFloatPtr(pm.Rating), pm.OfficialRating, pm.Studio,
			strings.Join(pm.Genres, "\x1f"), strings.Join(pm.Tags, "\x1f"), string(providerJSON), pm.PosterVer, pm.ThumbVer, pm.FanartVer, now, movieID); err != nil {
			return false, err
		}
	}

	// People: replace the movie's relations.
	if _, err := a.exec(ctx, "del_people", "DELETE FROM movie_people WHERE movie_id = ?", movieID); err != nil {
		return isNew, err
	}
	for i, p := range pm.People {
		key := strings.ToLower(p.Name)
		pid, ok := a.personCache[key]
		if !ok {
			if _, err := a.exec(ctx, "ins_person", "INSERT INTO persons(name) VALUES(?) ON CONFLICT(name) DO NOTHING", p.Name); err != nil {
				return isNew, err
			}
			row := a.queryRow(ctx, "sel_person", "SELECT id FROM persons WHERE name = ? COLLATE NOCASE", p.Name)
			if row == nil {
				return isNew, errors.New("prepare sel_person failed")
			}
			if err := row.Scan(&pid); err != nil {
				return isNew, err
			}
			a.personCache[key] = pid
		}
		extJSON, _ := json.Marshal(p.ExternalIDs)
		order := p.Order
		if order == 0 {
			order = i
		}
		if _, err := a.exec(ctx, "ins_movie_person", `INSERT OR IGNORE INTO movie_people(movie_id, person_id, kind, role, sort_order, external_ids) VALUES(?,?,?,?,?,?)`,
			movieID, pid, p.Type, p.Role, order, string(extJSON)); err != nil {
			return isNew, err
		}
	}

	// Versions/resources/files.
	existingVersions := map[string]int64{}
	vrows, err := a.tx.QueryContext(ctx, "SELECT id, normalized FROM versions WHERE movie_id = ?", movieID)
	if err != nil {
		return isNew, err
	}
	for vrows.Next() {
		var id int64
		var norm string
		if err := vrows.Scan(&id, &norm); err != nil {
			vrows.Close()
			return isNew, err
		}
		existingVersions[norm] = id
	}
	vrows.Close()

	keepVersionIDs := map[int64]bool{}
	keepResourceIDs := map[int64]bool{}
	keepPaths := map[string]bool{}

	for vi, vg := range pm.Versions {
		vid, ok := existingVersions[vg.Key]
		if ok {
			if _, err := a.exec(ctx, "upd_version", "UPDATE versions SET name=?, sort_order=? WHERE id=?", vg.Name, vi, vid); err != nil {
				return isNew, err
			}
		} else {
			res, err := a.exec(ctx, "ins_version", "INSERT INTO versions(movie_id, name, normalized, sort_order) VALUES(?,?,?,?)", movieID, vg.Name, vg.Key, vi)
			if err != nil {
				return isNew, err
			}
			vid, _ = res.LastInsertId()
		}
		keepVersionIDs[vid] = true

		// Existing resources of this version.
		existingRes := map[string]int64{}
		rrows, err := a.tx.QueryContext(ctx, "SELECT id, normalized FROM resources WHERE version_id = ?", vid)
		if err != nil {
			return isNew, err
		}
		for rrows.Next() {
			var id int64
			var norm string
			if err := rrows.Scan(&id, &norm); err != nil {
				rrows.Close()
				return isNew, err
			}
			existingRes[norm] = id
		}
		rrows.Close()

		for ri, rg := range vg.Resources {
			segInt := 0
			if rg.Segmented {
				segInt = 1
			}
			rid, ok := existingRes[rg.Key]
			if ok {
				if _, err := a.exec(ctx, "upd_resource", "UPDATE resources SET label=?, segmented=?, status=?, anomaly_reason=?, sort_order=? WHERE id=?",
					rg.Label, segInt, rg.Status, rg.AnomalyReason, ri, rid); err != nil {
					return isNew, err
				}
			} else {
				res, err := a.exec(ctx, "ins_resource", "INSERT INTO resources(movie_id, version_id, label, normalized, segmented, status, anomaly_reason, sort_order) VALUES(?,?,?,?,?,?,?,?)",
					movieID, vid, rg.Label, rg.Key, segInt, rg.Status, rg.AnomalyReason, ri)
				if err != nil {
					return isNew, err
				}
				rid, _ = res.LastInsertId()
			}
			keepResourceIDs[rid] = true
			for fi, f := range rg.Files {
				var seg any
				if f.Segment > 0 {
					seg = f.Segment
				}
				if _, err := a.exec(ctx, "upsert_file", `INSERT INTO media_files(resource_id, path, file_name, segment_no, size_bytes, mtime_ns, sort_order)
					VALUES(?,?,?,?,?,?,?)
					ON CONFLICT(path) DO UPDATE SET resource_id=excluded.resource_id, file_name=excluded.file_name, segment_no=excluded.segment_no, size_bytes=excluded.size_bytes, mtime_ns=excluded.mtime_ns, sort_order=excluded.sort_order`,
					rid, f.Path, f.FileName, seg, f.Size, f.MTimeNS, fi); err != nil {
					return isNew, err
				}
				keepPaths[f.Path] = true
			}
		}
	}

	// Remove stale files.
	frows, err := a.tx.QueryContext(ctx, `SELECT f.id, f.path FROM media_files f JOIN resources r ON r.id = f.resource_id WHERE r.movie_id = ?`, movieID)
	if err != nil {
		return isNew, err
	}
	var staleFileIDs []int64
	for frows.Next() {
		var id int64
		var path string
		if err := frows.Scan(&id, &path); err != nil {
			frows.Close()
			return isNew, err
		}
		if !keepPaths[path] {
			staleFileIDs = append(staleFileIDs, id)
		}
	}
	frows.Close()
	for _, id := range staleFileIDs {
		if _, err := a.exec(ctx, "del_file", "DELETE FROM media_files WHERE id = ?", id); err != nil {
			return isNew, err
		}
	}

	// Remove stale resources and versions (only those not kept).
	rrows2, err := a.tx.QueryContext(ctx, "SELECT id FROM resources WHERE movie_id = ?", movieID)
	if err != nil {
		return isNew, err
	}
	var staleResIDs []int64
	for rrows2.Next() {
		var id int64
		if err := rrows2.Scan(&id); err != nil {
			rrows2.Close()
			return isNew, err
		}
		if !keepResourceIDs[id] {
			staleResIDs = append(staleResIDs, id)
		}
	}
	rrows2.Close()
	for _, id := range staleResIDs {
		if _, err := a.exec(ctx, "del_resource", "DELETE FROM resources WHERE id = ?", id); err != nil {
			return isNew, err
		}
	}

	vrows2, err := a.tx.QueryContext(ctx, "SELECT id FROM versions WHERE movie_id = ?", movieID)
	if err != nil {
		return isNew, err
	}
	var staleVerIDs []int64
	for vrows2.Next() {
		var id int64
		if err := vrows2.Scan(&id); err != nil {
			vrows2.Close()
			return isNew, err
		}
		if !keepVersionIDs[id] {
			staleVerIDs = append(staleVerIDs, id)
		}
	}
	vrows2.Close()
	for _, id := range staleVerIDs {
		if _, err := a.exec(ctx, "del_version", "DELETE FROM versions WHERE id = ?", id); err != nil {
			return isNew, err
		}
	}
	return isNew, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func nullIntPtr(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullInt64Ptr(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullFloatPtr(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

// ParseRuntimeTicks converts minutes to Emby ticks (100ns units).
func ParseRuntimeTicks(minutes int) int64 {
	return int64(minutes) * 60 * 10_000_000
}

// ParseInt helper for tests.
func ParseInt(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}
