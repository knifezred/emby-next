package store

import (
	"context"
	"database/sql"
	"errors"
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
			var id int64
			err := tx.QueryRowContext(ctx, "SELECT id FROM libraries WHERE path = ?", l.Path).Scan(&id)
			if errors.Is(err, sql.ErrNoRows) {
				if _, err := tx.ExecContext(ctx, "INSERT INTO libraries(name, path, type, created_at, updated_at) VALUES(?,?,?,?,?)", l.Name, l.Path, l.Type, now, now); err != nil {
					// Name collision with another path: fall back to a suffixed display name.
					if _, err2 := tx.ExecContext(ctx, "INSERT INTO libraries(name, path, type, created_at, updated_at) VALUES(?,?,?,?,?)", l.Name+" ("+l.Path+")", l.Path, l.Type, now, now); err2 != nil {
						return err2
					}
				}
				continue
			}
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE libraries SET name = ?, type = ?, updated_at = ? WHERE id = ?", l.Name, l.Type, now, id); err != nil {
				return err
			}
		}
		return nil
	})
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
