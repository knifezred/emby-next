package store

import (
	"context"
	"database/sql"
	"fmt"
)

const schemaVersion = 3

const schemaSQL = `
CREATE TABLE IF NOT EXISTS settings (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS libraries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	path TEXT NOT NULL UNIQUE,
	type TEXT NOT NULL DEFAULT 'movies',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS movies (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	library_id INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
	dir_path TEXT NOT NULL,
	dir_key TEXT NOT NULL,
	has_nfo INTEGER NOT NULL DEFAULT 0,
	nfo_dirty INTEGER NOT NULL DEFAULT 0,
	code TEXT NOT NULL DEFAULT '',
	nfo_num TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL DEFAULT '',
	original_title TEXT NOT NULL DEFAULT '',
	sort_title TEXT NOT NULL DEFAULT '',
	year INTEGER,
	premiered TEXT NOT NULL DEFAULT '',
	runtime_ticks INTEGER,
	overview TEXT NOT NULL DEFAULT '',
	rating REAL,
	official_rating TEXT NOT NULL DEFAULT '',
	studio TEXT NOT NULL DEFAULT '',
	genres TEXT NOT NULL DEFAULT '',
	tags TEXT NOT NULL DEFAULT '',
	provider_ids TEXT NOT NULL DEFAULT '{}',
	poster_ver TEXT NOT NULL DEFAULT '',
	thumb_ver TEXT NOT NULL DEFAULT '',
	fanart_ver TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	UNIQUE(library_id, dir_key)
);
CREATE INDEX IF NOT EXISTS idx_movies_library_created ON movies(library_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_movies_library_sort ON movies(library_id, sort_title COLLATE NOCASE, id);
CREATE INDEX IF NOT EXISTS idx_movies_library_year ON movies(library_id, year, id);
CREATE INDEX IF NOT EXISTS idx_movies_code ON movies(code);
CREATE INDEX IF NOT EXISTS idx_movies_title ON movies(title COLLATE NOCASE);
CREATE INDEX IF NOT EXISTS idx_movies_sort_global ON movies(sort_title, id);
CREATE INDEX IF NOT EXISTS idx_movies_created_global ON movies(created_at, id);
CREATE INDEX IF NOT EXISTS idx_movies_year_sort ON movies(COALESCE(year, 0), id);
CREATE INDEX IF NOT EXISTS idx_movies_rating_sort ON movies(COALESCE(rating, 0), id);
CREATE INDEX IF NOT EXISTS idx_movies_runtime_sort ON movies(COALESCE(runtime_ticks, 0), id);
CREATE INDEX IF NOT EXISTS idx_movies_premiered_sort ON movies(premiered, id);
CREATE INDEX IF NOT EXISTS idx_movies_missing_nfo ON movies(id) WHERE has_nfo = 0;
CREATE INDEX IF NOT EXISTS idx_movies_missing_poster ON movies(id) WHERE poster_ver = '';

CREATE TABLE IF NOT EXISTS persons (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE
);

CREATE TABLE IF NOT EXISTS movie_people (
	movie_id INTEGER NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
	person_id INTEGER NOT NULL REFERENCES persons(id) ON DELETE CASCADE,
	kind TEXT NOT NULL DEFAULT 'Actor',
	role TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0,
	external_ids TEXT NOT NULL DEFAULT '{}',
	PRIMARY KEY(movie_id, person_id, kind, role)
);
CREATE INDEX IF NOT EXISTS idx_movie_people_person ON movie_people(person_id, movie_id);
CREATE INDEX IF NOT EXISTS idx_movie_people_movie ON movie_people(movie_id, sort_order);

CREATE TABLE IF NOT EXISTS versions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	movie_id INTEGER NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	normalized TEXT NOT NULL,
	sort_order INTEGER NOT NULL DEFAULT 0,
	UNIQUE(movie_id, normalized)
);
CREATE INDEX IF NOT EXISTS idx_versions_movie ON versions(movie_id, sort_order, id);

CREATE TABLE IF NOT EXISTS resources (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	movie_id INTEGER NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
	version_id INTEGER NOT NULL REFERENCES versions(id) ON DELETE CASCADE,
	label TEXT NOT NULL,
	normalized TEXT NOT NULL,
	segmented INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'ok',
	anomaly_reason TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0,
	UNIQUE(version_id, normalized)
);
CREATE INDEX IF NOT EXISTS idx_resources_movie ON resources(movie_id);
CREATE INDEX IF NOT EXISTS idx_resources_version ON resources(version_id, sort_order, id);
CREATE INDEX IF NOT EXISTS idx_resources_status ON resources(status);
CREATE INDEX IF NOT EXISTS idx_resources_segmented ON resources(segmented, status);

CREATE TABLE IF NOT EXISTS media_files (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	resource_id INTEGER NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
	path TEXT NOT NULL UNIQUE,
	file_name TEXT NOT NULL,
	segment_no INTEGER,
	size_bytes INTEGER NOT NULL DEFAULT 0,
	mtime_ns INTEGER NOT NULL DEFAULT 0,
	sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_media_files_resource ON media_files(resource_id, sort_order, id);

CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	password_hash TEXT NOT NULL,
	is_admin INTEGER NOT NULL DEFAULT 0,
	created_at TEXT NOT NULL,
	last_login_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS tokens (
	token TEXT PRIMARY KEY,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	device_id TEXT NOT NULL DEFAULT '',
	device_name TEXT NOT NULL DEFAULT '',
	client TEXT NOT NULL DEFAULT '',
	app_version TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	last_seen_at TEXT NOT NULL DEFAULT '',
	expires_at TEXT NOT NULL,
	revoked INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_tokens_user ON tokens(user_id);

CREATE TABLE IF NOT EXISTS user_data (
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	movie_id INTEGER NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
	favorite INTEGER NOT NULL DEFAULT 0,
	played INTEGER NOT NULL DEFAULT 0,
	play_count INTEGER NOT NULL DEFAULT 0,
	position_ticks INTEGER NOT NULL DEFAULT 0,
	last_played_at TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL,
	PRIMARY KEY(user_id, movie_id)
);
CREATE INDEX IF NOT EXISTS idx_user_data_favorite ON user_data(user_id, favorite, updated_at DESC, movie_id);
CREATE INDEX IF NOT EXISTS idx_user_data_played ON user_data(user_id, played, movie_id);
CREATE INDEX IF NOT EXISTS idx_user_data_resume ON user_data(user_id, position_ticks, last_played_at DESC, movie_id);

CREATE TABLE IF NOT EXISTS collections (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	name_key TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	created_by INTEGER
);

CREATE TABLE IF NOT EXISTS collection_items (
	collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
	movie_id INTEGER NOT NULL REFERENCES movies(id) ON DELETE CASCADE,
	sort_order INTEGER NOT NULL DEFAULT 0,
	added_at TEXT NOT NULL,
	PRIMARY KEY(collection_id, movie_id)
);
CREATE INDEX IF NOT EXISTS idx_collection_items_movie ON collection_items(movie_id, collection_id);

CREATE TABLE IF NOT EXISTS dir_state (
	library_id INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
	dir_key TEXT NOT NULL,
	dir_mtime_ns INTEGER NOT NULL DEFAULT 0,
	file_count INTEGER NOT NULL DEFAULT 0,
	signature TEXT NOT NULL DEFAULT '',
	last_scan_at TEXT NOT NULL,
	last_scan_id INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY(library_id, dir_key)
);

CREATE TABLE IF NOT EXISTS scan_runs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	library_id INTEGER NOT NULL DEFAULT 0,
	started_at TEXT NOT NULL,
	finished_at TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'running',
	movies_added INTEGER NOT NULL DEFAULT 0,
	movies_updated INTEGER NOT NULL DEFAULT 0,
	movies_removed INTEGER NOT NULL DEFAULT 0,
	dirs_seen INTEGER NOT NULL DEFAULT 0,
	dirs_skipped INTEGER NOT NULL DEFAULT 0,
	files_seen INTEGER NOT NULL DEFAULT 0,
	resources_seen INTEGER NOT NULL DEFAULT 0,
	segmented_anomalies INTEGER NOT NULL DEFAULT 0,
	error_text TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS compat_misses (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	created_at TEXT NOT NULL,
	method TEXT NOT NULL,
	path_template TEXT NOT NULL,
	query_keys TEXT NOT NULL DEFAULT '',
	client TEXT NOT NULL DEFAULT '',
	app_version TEXT NOT NULL DEFAULT '',
	status INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_compat_misses_created ON compat_misses(created_at DESC);
`

func (db *DB) migrate() error {
	var version int
	if err := db.writeDB.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if _, err := db.writeDB.Exec(schemaSQL); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}
	if version < schemaVersion {
		tx, err := db.writeDB.Begin()
		if err != nil {
			return err
		}
		defer tx.Rollback()
		if version == 1 {
			// v1 folded case and dropped extensions for ordinary files. Keep
			// existing IDs, but force a rescan of any merged groups for splitting.
			if _, err := tx.Exec(`UPDATE dir_state SET signature='' WHERE (library_id,dir_key) IN (
				SELECT m.library_id,m.dir_key FROM movies m JOIN resources r ON r.movie_id=m.id
				JOIN media_files f ON f.resource_id=r.id WHERE r.segmented=0
				GROUP BY r.id HAVING COUNT(*)>1);
				UPDATE resources SET normalized='file:' || (
					SELECT f.file_name FROM media_files f WHERE f.resource_id=resources.id ORDER BY f.id LIMIT 1)
				WHERE segmented=0 AND EXISTS(SELECT 1 FROM media_files f WHERE f.resource_id=resources.id)`); err != nil {
				return fmt.Errorf("migrate file resource keys: %w", err)
			}
		}
		if version >= 1 {
			// v3 adds movies.nfo_dirty so metadata edits can be flagged as
			// stale relative to the on-disk movie.nfo.
			hasDirty := false
			infoRows, err := tx.Query("PRAGMA table_info(movies)")
			if err != nil {
				return fmt.Errorf("inspect movies columns: %w", err)
			}
			for infoRows.Next() {
				var cid int
				var name, typ string
				var notnull, pk int
				var dflt any
				if err := infoRows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
					infoRows.Close()
					return err
				}
				if name == "nfo_dirty" {
					hasDirty = true
				}
			}
			if err := infoRows.Err(); err != nil {
				infoRows.Close()
				return err
			}
			infoRows.Close()
			if !hasDirty {
				if _, err := tx.Exec("ALTER TABLE movies ADD COLUMN nfo_dirty INTEGER NOT NULL DEFAULT 0"); err != nil {
					return fmt.Errorf("add movies.nfo_dirty: %w", err)
				}
			}
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
			return fmt.Errorf("set user_version: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	// Verify WAL is active; the plan requires SQLite WAL on local disk.
	var journal string
	if err := db.writeDB.QueryRow("PRAGMA journal_mode").Scan(&journal); err != nil {
		return fmt.Errorf("query journal_mode: %w", err)
	}
	if journal != "wal" {
		if _, err := db.writeDB.Exec("PRAGMA journal_mode = WAL"); err != nil {
			return fmt.Errorf("enable WAL: %w", err)
		}
	}
	return nil
}

// ExecWrite is a helper for tests and one-off maintenance statements.
func (db *DB) ExecWrite(ctx context.Context, q string, args ...any) error {
	return db.WriteCtx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, q, args...)
		return err
	})
}
