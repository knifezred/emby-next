package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// Collection is a named BoxSet.
type Collection struct {
	ID        int64
	Name      string
	CreatedBy int64
	CreatedAt string
	UpdatedAt string
}

// CreateCollection creates a collection; names are unique case-insensitively.
func (db *DB) CreateCollection(ctx context.Context, name string, createdBy int64) (Collection, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Collection{}, errors.New("collection name is required")
	}
	key := normalizeNameKey(name)
	var c Collection
	err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		var existing int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM collections WHERE name_key = ?", key).Scan(&existing)
		if err == nil {
			return ErrCollectionExists
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		now := Now()
		res, err := tx.ExecContext(ctx, "INSERT INTO collections(name, name_key, created_at, updated_at, created_by) VALUES(?,?,?,?,?)", name, key, now, now, createdBy)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		c = Collection{ID: id, Name: name, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now}
		return nil
	})
	return c, err
}

// GetCollection loads a collection by id.
func (db *DB) GetCollection(ctx context.Context, id int64) (Collection, error) {
	var c Collection
	err := db.QueryRow(ctx, "SELECT id, name, COALESCE(created_by, 0), created_at, updated_at FROM collections WHERE id = ?", id).
		Scan(&c.ID, &c.Name, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt)
	if isNoRows(err) {
		return Collection{}, ErrNotFound
	}
	return c, err
}

// RenameCollection changes a collection name.
func (db *DB) RenameCollection(ctx context.Context, id int64, name string) (Collection, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Collection{}, errors.New("collection name is required")
	}
	key := normalizeNameKey(name)
	err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		var existing int64
		err := tx.QueryRowContext(ctx, "SELECT id FROM collections WHERE name_key = ? AND id <> ?", key, id).Scan(&existing)
		if err == nil {
			return ErrCollectionExists
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		res, err := tx.ExecContext(ctx, "UPDATE collections SET name = ?, name_key = ?, updated_at = ? WHERE id = ?", name, key, Now(), id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
	if err != nil {
		return Collection{}, err
	}
	return db.GetCollection(ctx, id)
}

// AddCollectionItems adds movies to a collection; duplicates and unknown movie
// ids are ignored while existing member relations stay untouched.
func (db *DB) AddCollectionItems(ctx context.Context, collectionID int64, movieIDs []int64) (int, error) {
	added := 0
	err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM collections WHERE id = ?", collectionID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}
		var maxOrder int
		_ = tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(sort_order), -1) FROM collection_items WHERE collection_id = ?", collectionID).Scan(&maxOrder)
		now := Now()
		stmt, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO collection_items(collection_id, movie_id, sort_order, added_at)
			SELECT ?, m.id, ?, ? FROM movies m WHERE m.id = ?`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		for _, mid := range movieIDs {
			res, err := stmt.ExecContext(ctx, collectionID, maxOrder+1, now, mid)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n > 0 {
				added++
				maxOrder++
			}
		}
		if added > 0 {
			if _, err := tx.ExecContext(ctx, "UPDATE collections SET updated_at = ? WHERE id = ?", now, collectionID); err != nil {
				return err
			}
		}
		return nil
	})
	return added, err
}

// RemoveCollectionItems removes members from a collection without touching the
// movies themselves.
func (db *DB) RemoveCollectionItems(ctx context.Context, collectionID int64, movieIDs []int64) (int, error) {
	removed := 0
	err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM collections WHERE id = ?", collectionID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}
		if len(movieIDs) > 0 {
			ph := strings.TrimSuffix(strings.Repeat("?,", len(movieIDs)), ",")
			args := make([]any, 0, len(movieIDs)+1)
			args = append(args, collectionID)
			for _, mid := range movieIDs {
				args = append(args, mid)
			}
			res, err := tx.ExecContext(ctx, "DELETE FROM collection_items WHERE collection_id = ? AND movie_id IN ("+ph+")", args...)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n > 0 {
				removed = int(n)
			}
		}
		if removed > 0 {
			if _, err := tx.ExecContext(ctx, "UPDATE collections SET updated_at = ? WHERE id = ?", Now(), collectionID); err != nil {
				return err
			}
		}
		return nil
	})
	return removed, err
}

// DeleteCollection deletes a collection and its member links (movies stay).
func (db *DB) DeleteCollection(ctx context.Context, collectionID int64) error {
	return db.Write(func(ctx context.Context, tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "DELETE FROM collections WHERE id = ?", collectionID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}
