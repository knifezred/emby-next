// Package store implements EmbyNext's SQLite persistence layer.
//
// All writes go through a single writer goroutine (one queued writer) while
// reads are served by a small pool of two read-only-intent connections.
// WAL mode lets readers proceed while the writer commits.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps the writer queue and read pool.
type DB struct {
	writeDB *sql.DB
	readDB  *sql.DB

	wch    chan writeReq
	wg     sync.WaitGroup
	closed bool
	mu     sync.Mutex

	seenMu      sync.Mutex
	pendingSeen map[string]string
}

type writeReq struct {
	ctx  context.Context
	fn   func(context.Context, *sql.Tx) error
	done chan error
}

// Options controls connection tuning.
type Options struct {
	CacheKiB int // per connection page cache, negative KiB in SQLite PRAGMA
}

// Open opens and migrates the SQLite database at path.
func Open(path string) (*DB, error) {
	return OpenWithOptions(path, Options{CacheKiB: 8192})
}

// OpenWithOptions opens the database with explicit cache sizing.
func OpenWithOptions(path string, opts Options) (*DB, error) {
	if opts.CacheKiB <= 0 {
		opts.CacheKiB = 8192
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	base := filepath.ToSlash(abs)
	common := fmt.Sprintf("file:%s?_pragma=busy_timeout(8000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)&_pragma=temp_store(MEMORY)&_pragma=cache_size(-%d)", base, opts.CacheKiB)

	writeDB, err := sql.Open("sqlite", common+"&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("open write db: %w", err)
	}
	writeDB.SetMaxOpenConns(1)
	writeDB.SetMaxIdleConns(1)
	writeDB.SetConnMaxLifetime(0)

	readDB, err := sql.Open("sqlite", common+"&_txlock=deferred")
	if err != nil {
		writeDB.Close()
		return nil, fmt.Errorf("open read db: %w", err)
	}
	readDB.SetMaxOpenConns(2)
	readDB.SetMaxIdleConns(2)
	readDB.SetConnMaxLifetime(0)

	if err := writeDB.Ping(); err != nil {
		writeDB.Close()
		readDB.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	db := &DB{writeDB: writeDB, readDB: readDB, pendingSeen: map[string]string{}}
	if err := db.migrate(); err != nil {
		writeDB.Close()
		readDB.Close()
		return nil, err
	}
	db.wch = make(chan writeReq, 128)
	db.wg.Add(1)
	go db.writerLoop()
	return db, nil
}

func (db *DB) writerLoop() {
	defer db.wg.Done()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case req, ok := <-db.wch:
			if !ok {
				db.flushLastSeen()
				return
			}
			req.done <- db.executeWrite(req)
		case <-ticker.C:
			db.flushLastSeen()
		}
	}
}

// executeWrite runs one write transaction. A panic in a callback is converted
// into an error so the single writer goroutine never dies and blocks all
// future writes.
func (db *DB) executeWrite(req writeReq) (err error) {
	var tx *sql.Tx
	defer func() {
		if r := recover(); r != nil {
			// Roll back the open transaction so the single connection is not
			// leaked; otherwise every later write would block forever.
			if tx != nil {
				_ = tx.Rollback()
			}
			err = fmt.Errorf("write panic: %v", r)
		}
	}()
	ctx := req.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	tx, err = db.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err = req.fn(ctx, tx); err == nil {
		err = tx.Commit()
	} else {
		_ = tx.Rollback()
	}
	return err
}

// flushLastSeen persists throttled session activity timestamps in one batch.
// It runs on the writer goroutine only, so no additional write transactions
// compete with request traffic for every token validation.
func (db *DB) flushLastSeen() {
	db.seenMu.Lock()
	if len(db.pendingSeen) == 0 {
		db.seenMu.Unlock()
		return
	}
	pending := db.pendingSeen
	db.pendingSeen = map[string]string{}
	db.seenMu.Unlock()
	ctx := context.Background()
	tx, err := db.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return
	}
	stmt, err := tx.PrepareContext(ctx, "UPDATE tokens SET last_seen_at = ? WHERE token = ?")
	if err != nil {
		_ = tx.Rollback()
		return
	}
	for token, seen := range pending {
		if _, err := stmt.ExecContext(ctx, seen, token); err != nil {
			_ = stmt.Close()
			_ = tx.Rollback()
			return
		}
	}
	_ = stmt.Close()
	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
	}
}

// Write runs fn in a serialized write transaction.
func (db *DB) Write(fn func(context.Context, *sql.Tx) error) error {
	return db.WriteCtx(context.Background(), fn)
}

// WriteCtx runs fn in a serialized write transaction honoring ctx.
func (db *DB) WriteCtx(ctx context.Context, fn func(context.Context, *sql.Tx) error) error {
	db.mu.Lock()
	closed := db.closed
	db.mu.Unlock()
	if closed {
		return errors.New("database closed")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	done := make(chan error, 1)
	req := writeReq{ctx: ctx, fn: fn, done: done}
	select {
	case db.wch <- req:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Read returns the read-pool handle.
func (db *DB) Read() *sql.DB { return db.readDB }

// Query is a convenience wrapper on the read pool.
func (db *DB) Query(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	return db.readDB.QueryContext(ctx, q, args...)
}

// QueryRow is a convenience wrapper on the read pool.
func (db *DB) QueryRow(ctx context.Context, q string, args ...any) *sql.Row {
	return db.readDB.QueryRowContext(ctx, q, args...)
}

// Close drains the writer queue and closes connections.
func (db *DB) Close() error {
	db.mu.Lock()
	if db.closed {
		db.mu.Unlock()
		return nil
	}
	db.closed = true
	db.mu.Unlock()
	close(db.wch)
	db.wg.Wait()
	err1 := db.writeDB.Close()
	err2 := db.readDB.Close()
	if err1 != nil {
		return err1
	}
	return err2
}

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

// Now returns the current UTC time in the canonical storage layout.
func Now() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
}

func isNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// normalizeNameKey folds a collection/user name into a matching key.
func normalizeNameKey(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.Join(strings.Fields(s), " ")))
}
