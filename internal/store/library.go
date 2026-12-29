package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
)

// Library is an indexed media root.
type Library struct {
	ID        int64
	Name      string
	Path      string
	Type      string
	CreatedAt string
	UpdatedAt string
}

// SyncLibraries ensures every configured library exists in the database and
// updates names/types for existing paths.
func (db *DB) SyncLibraries(ctx context.Context, libs []Library) error {
	return db.Write(func(ctx context.Context, tx *sql.Tx) error {
		now := Now()
		for _, l := range libs {
			if l.Type == "" {
				l.Type = "movies"
			}
			// A display name is not proof that two roots contain the same
			// movies. Keep the old library and resolve collisions on every sync,
			// including restarts with an already registered path.
			name := l.Name
			for suffix := 2; ; suffix++ {
				var taken bool
				if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM libraries WHERE name=? AND path<>?)", name, l.Path).Scan(&taken); err != nil {
					return err
				}
				if !taken {
					break
				}
				name = fmt.Sprintf("%s (%d)", l.Name, suffix)
			}
			_, err := tx.ExecContext(ctx, `INSERT INTO libraries(name,path,type,created_at,updated_at)
				VALUES(?,?,?,?,?) ON CONFLICT(path) DO UPDATE SET
				name=excluded.name, type=excluded.type, updated_at=excluded.updated_at
				WHERE libraries.name<>excluded.name OR libraries.type<>excluded.type`, name, l.Path, l.Type, now, now)
			if err != nil {
				return err
			}
		}
		// ScanAll includes previously registered roots. Validate the resulting
		// set in this transaction so a conflict rolls back the entire sync.
		rows, err := tx.QueryContext(ctx, "SELECT path FROM libraries ORDER BY id")
		if err != nil {
			return err
		}
		defer rows.Close()
		var roots []string
		for rows.Next() {
			var root string
			if err := rows.Scan(&root); err != nil {
				return err
			}
			if resolved, err := filepath.EvalSymlinks(root); err == nil {
				root = resolved
			}
			for _, other := range roots {
				if containsRoot(root, other) || containsRoot(other, root) {
					return fmt.Errorf("overlapping library roots: %q and %q", other, root)
				}
			}
			roots = append(roots, root)
		}
		return rows.Err()
	})
}

func containsRoot(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// ListLibraries returns all libraries ordered by id.
func (db *DB) ListLibraries(ctx context.Context) ([]Library, error) {
	rows, err := db.Query(ctx, "SELECT id, name, path, type, created_at, updated_at FROM libraries ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Library
	for rows.Next() {
		var l Library
		if err := rows.Scan(&l.ID, &l.Name, &l.Path, &l.Type, &l.CreatedAt, &l.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// GetLibrary loads one library by id.
func (db *DB) GetLibrary(ctx context.Context, id int64) (Library, error) {
	var l Library
	err := db.QueryRow(ctx, "SELECT id, name, path, type, created_at, updated_at FROM libraries WHERE id = ?", id).
		Scan(&l.ID, &l.Name, &l.Path, &l.Type, &l.CreatedAt, &l.UpdatedAt)
	if isNoRows(err) {
		return Library{}, ErrNotFound
	}
	return l, err
}

// Stats holds global index counts.
type Stats struct {
	Movies             int64 `json:"movies"`
	Versions           int64 `json:"versions"`
	Resources          int64 `json:"resources"`
	Files              int64 `json:"files"`
	SegmentedResources int64 `json:"segmentedResources"`
	SegmentedAnomalies int64 `json:"segmentedAnomalies"`
	MissingNFO         int64 `json:"missingNfo"`
	MissingPoster      int64 `json:"missingPoster"`
}

// GlobalStats computes index totals (movies/versions/resources/files/segments).
func (db *DB) GlobalStats(ctx context.Context) (Stats, error) {
	var s Stats
	q := func(query string) (int64, error) {
		var n int64
		err := db.QueryRow(ctx, query).Scan(&n)
		return n, err
	}
	var err error
	if s.Movies, err = q("SELECT COUNT(*) FROM movies"); err != nil {
		return s, err
	}
	if s.Versions, err = q("SELECT COUNT(*) FROM versions"); err != nil {
		return s, err
	}
	if s.Resources, err = q("SELECT COUNT(*) FROM resources"); err != nil {
		return s, err
	}
	if s.Files, err = q("SELECT COUNT(*) FROM media_files"); err != nil {
		return s, err
	}
	if s.SegmentedResources, err = q("SELECT COUNT(*) FROM resources WHERE segmented = 1"); err != nil {
		return s, err
	}
	if s.SegmentedAnomalies, err = q("SELECT COUNT(*) FROM resources WHERE segmented = 1 AND status <> 'ok'"); err != nil {
		return s, err
	}
	if s.MissingNFO, err = q("SELECT COUNT(*) FROM movies WHERE has_nfo = 0"); err != nil {
		return s, err
	}
	if s.MissingPoster, err = q("SELECT COUNT(*) FROM movies WHERE poster_ver = ''"); err != nil {
		return s, err
	}
	return s, nil
}

// ScanRun is one scan execution record.
type ScanRun struct {
	ID                 int64  `json:"id"`
	LibraryID          int64  `json:"libraryId"`
	LibraryName        string `json:"libraryName,omitempty"`
	StartedAt          string `json:"startedAt"`
	FinishedAt         string `json:"finishedAt"`
	Status             string `json:"status"`
	MoviesAdded        int64  `json:"moviesAdded"`
	MoviesUpdated      int64  `json:"moviesUpdated"`
	MoviesRemoved      int64  `json:"moviesRemoved"`
	DirsSeen           int64  `json:"dirsSeen"`
	DirsSkipped        int64  `json:"dirsSkipped"`
	FilesSeen          int64  `json:"filesSeen"`
	ResourcesSeen      int64  `json:"resourcesSeen"`
	SegmentedAnomalies int64  `json:"segmentedAnomalies"`
	ErrorText          string `json:"errorText"`
}

// ListScanRuns returns the most recent scan runs.
func (db *DB) ListScanRuns(ctx context.Context, limit int) ([]ScanRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := db.Query(ctx, `SELECT r.id, r.library_id, COALESCE(l.name, ''), r.started_at, r.finished_at, r.status,
		r.movies_added, r.movies_updated, r.movies_removed, r.dirs_seen, r.dirs_skipped, r.files_seen, r.resources_seen, r.segmented_anomalies, r.error_text
		FROM scan_runs r LEFT JOIN libraries l ON l.id = r.library_id ORDER BY r.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ScanRun
	for rows.Next() {
		var r ScanRun
		if err := rows.Scan(&r.ID, &r.LibraryID, &r.LibraryName, &r.StartedAt, &r.FinishedAt, &r.Status,
			&r.MoviesAdded, &r.MoviesUpdated, &r.MoviesRemoved, &r.DirsSeen, &r.DirsSkipped, &r.FilesSeen,
			&r.ResourcesSeen, &r.SegmentedAnomalies, &r.ErrorText); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
