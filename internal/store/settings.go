package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

// Setting returns a value from the settings table or "" when absent.
func (db *DB) Setting(ctx context.Context, key string) (string, error) {
	var v string
	err := db.QueryRow(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&v)
	if isNoRows(err) {
		return "", nil
	}
	return v, err
}

// SetSetting upserts a settings value.
func (db *DB) SetSetting(ctx context.Context, key, value string) error {
	return db.Write(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value", key, value)
		return err
	})
}

// EnsureServerID returns a persistent random server ID. It is independent of
// any legacy Emby installation and survives restarts.
func (db *DB) EnsureServerID(ctx context.Context) (string, error) {
	id, err := db.Setting(ctx, "server_id")
	if err != nil {
		return "", err
	}
	if id != "" {
		return id, nil
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	id = hex.EncodeToString(buf)
	if err := db.SetSetting(ctx, "server_id", id); err != nil {
		return "", err
	}
	return id, nil
}

// EnsureAdmin creates the bootstrap admin account if it does not exist.
// It is a no-op when username is empty.
func (db *DB) EnsureAdmin(ctx context.Context, username, password string) (created bool, err error) {
	if username == "" || password == "" {
		return false, nil
	}
	var count int
	if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE name = ? COLLATE NOCASE", username).Scan(&count); err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}
	_, err = db.CreateUser(ctx, username, password, true)
	return err == nil, err
}

// NextRunID returns a timestamp-based run identifier for logging.
func NextRunID() string {
	return time.Now().UTC().Format("20060102T150405.000")
}

// ErrConflict is returned for duplicate names.
var ErrConflict = errors.New("conflict")

// SetSettings upserts several settings atomically in one write transaction.
func (db *DB) SetSettings(ctx context.Context, values map[string]string) error {
	if len(values) == 0 {
		return nil
	}
	return db.WriteCtx(ctx, func(ctx context.Context, tx *sql.Tx) error {
		stmt, err := tx.PrepareContext(ctx, "INSERT INTO settings(key, value) VALUES(?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value")
		if err != nil {
			return err
		}
		defer stmt.Close()
		for k, v := range values {
			if _, err := stmt.ExecContext(ctx, k, v); err != nil {
				return err
			}
		}
		return nil
	})
}
