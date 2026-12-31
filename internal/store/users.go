package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// Errors returned by user operations.
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserExists         = errors.New("user already exists")
	ErrInvalidToken       = errors.New("invalid token")
)

// User is an EmbyNext local account.
type User struct {
	ID           int64
	Name         string
	PasswordHash string
	IsAdmin      bool
	CreatedAt    string
	LastLoginAt  string
}

// Session is a login token bound to a user and client device.
type Session struct {
	Token      string
	UserID     int64
	DeviceID   string
	DeviceName string
	Client     string
	AppVersion string
	CreatedAt  string
	LastSeenAt string
	ExpiresAt  string
	Revoked    bool
}

// Password policy constants. bcrypt only uses the first 72 bytes.
const (
	MinPasswordChars = 8
	MaxPasswordBytes = 72
)

// ValidatePassword enforces the local password policy.
func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < MinPasswordChars {
		return errors.New("password must be at least 8 characters")
	}
	if len(password) > MaxPasswordBytes {
		return errors.New("password must be at most 72 bytes")
	}
	if strings.TrimSpace(password) == "" {
		return errors.New("password cannot be blank")
	}
	return nil
}

// CreateUser creates a local user with a bcrypt password hash.
func (db *DB) CreateUser(ctx context.Context, name, password string, admin bool) (User, error) {
	name = strings.TrimSpace(name)
	if name == "" || password == "" {
		return User{}, errors.New("username and password are required")
	}
	if err := ValidatePassword(password); err != nil {
		return User{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	var u User
	err = db.Write(func(ctx context.Context, tx *sql.Tx) error {
		var existing int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE name = ? COLLATE NOCASE", name).Scan(&existing); err != nil {
			return err
		}
		if existing > 0 {
			return ErrUserExists
		}
		now := Now()
		res, err := tx.ExecContext(ctx, "INSERT INTO users(name, password_hash, is_admin, created_at) VALUES(?,?,?,?)", name, string(hash), boolInt(admin), now)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		u = User{ID: id, Name: name, PasswordHash: string(hash), IsAdmin: admin, CreatedAt: now}
		return nil
	})
	return u, err
}

// GetUserByID loads a user.
func (db *DB) GetUserByID(ctx context.Context, id int64) (User, error) {
	return scanUser(db.QueryRow(ctx, "SELECT id, name, password_hash, is_admin, created_at, last_login_at FROM users WHERE id = ?", id))
}

// GetUserByName loads a user by name (case-insensitive).
func (db *DB) GetUserByName(ctx context.Context, name string) (User, error) {
	return scanUser(db.QueryRow(ctx, "SELECT id, name, password_hash, is_admin, created_at, last_login_at FROM users WHERE name = ? COLLATE NOCASE", strings.TrimSpace(name)))
}

// ListUsers returns all users ordered by name.
func (db *DB) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := db.Query(ctx, "SELECT id, name, password_hash, is_admin, created_at, last_login_at FROM users ORDER BY name COLLATE NOCASE, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// UpdatePassword replaces a user's password and revokes existing tokens.
func (db *DB) UpdatePassword(ctx context.Context, userID int64, password string) error {
	if err := ValidatePassword(password); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.Write(func(ctx context.Context, tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE users SET password_hash = ? WHERE id = ?", string(hash), userID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		_, err = tx.ExecContext(ctx, "UPDATE tokens SET revoked = 1 WHERE user_id = ?", userID)
		return err
	})
}

// DeleteUser removes a user and its tokens/state.
func (db *DB) DeleteUser(ctx context.Context, userID int64) error {
	return db.Write(func(ctx context.Context, tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "DELETE FROM users WHERE id = ?", userID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// VerifyPassword checks a plaintext password against the stored hash.
func VerifyPassword(hash, password string) bool {
	if hash == "" || len(password) > 72 {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// Authenticate verifies credentials and updates the last login timestamp.
func (db *DB) Authenticate(ctx context.Context, name, password string) (User, error) {
	u, err := db.GetUserByName(ctx, name)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// Burn comparable time for unknown users to reduce enumeration signal.
			_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$7EqJtq98hPqEX7fNZaFWoOhi5B0v5f5b5f5b5f5b5f5b5f5b5f5b5"), []byte(password))
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}
	if !VerifyPassword(u.PasswordHash, password) {
		return User{}, ErrInvalidCredentials
	}
	now := Now()
	if err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "UPDATE users SET last_login_at = ? WHERE id = ?", now, u.ID)
		return err
	}); err != nil {
		return User{}, err
	}
	u.LastLoginAt = now
	return u, nil
}

// CreateSession issues a persistent access token.
func (db *DB) CreateSession(ctx context.Context, userID int64, deviceID, deviceName, client, appVersion string, ttl time.Duration) (Session, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return Session{}, err
	}
	token := hex.EncodeToString(buf)
	now := time.Now().UTC()
	s := Session{
		Token:      token,
		UserID:     userID,
		DeviceID:   deviceID,
		DeviceName: deviceName,
		Client:     client,
		AppVersion: appVersion,
		CreatedAt:  now.Format("2006-01-02T15:04:05.000Z"),
		ExpiresAt:  now.Add(ttl).Format("2006-01-02T15:04:05.000Z"),
	}
	err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, `INSERT INTO tokens(token, user_id, device_id, device_name, client, app_version, created_at, last_seen_at, expires_at, revoked)
			VALUES(?,?,?,?,?,?,?,?,?,0)`, s.Token, s.UserID, s.DeviceID, s.DeviceName, s.Client, s.AppVersion, s.CreatedAt, s.CreatedAt, s.ExpiresAt)
		return err
	})
	return s, err
}

// ValidateToken loads an active session for token.
func (db *DB) ValidateToken(ctx context.Context, token string) (Session, User, error) {
	var s Session
	var revoked int
	var u User
	var admin int
	err := db.QueryRow(ctx, `SELECT t.token, t.user_id, t.device_id, t.device_name, t.client, t.app_version, t.created_at, t.last_seen_at, t.expires_at, t.revoked,
		u.id, u.name, u.password_hash, u.is_admin, u.created_at, u.last_login_at
		FROM tokens t JOIN users u ON u.id = t.user_id WHERE t.token = ?`, token).Scan(
		&s.Token, &s.UserID, &s.DeviceID, &s.DeviceName, &s.Client, &s.AppVersion, &s.CreatedAt, &s.LastSeenAt, &s.ExpiresAt, &revoked,
		&u.ID, &u.Name, &u.PasswordHash, &admin, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		if isNoRows(err) {
			return Session{}, User{}, ErrInvalidToken
		}
		return Session{}, User{}, err
	}
	s.Revoked = revoked != 0
	u.IsAdmin = admin != 0
	if s.Revoked {
		return Session{}, User{}, ErrInvalidToken
	}
	if exp, err := time.Parse("2006-01-02T15:04:05.000Z", s.ExpiresAt); err == nil && time.Now().UTC().After(exp) {
		return Session{}, User{}, ErrInvalidToken
	}
	// Throttled last-seen update (at most once every 5 minutes per token).
	// The write is queued in memory and flushed in batches by the writer loop
	// so ordinary requests never contend for the single writer.
	if last, err := time.Parse("2006-01-02T15:04:05.000Z", s.LastSeenAt); err != nil || time.Since(last) > 5*time.Minute {
		now := Now()
		db.seenMu.Lock()
		db.pendingSeen[token] = now
		db.seenMu.Unlock()
		s.LastSeenAt = now
	}
	return s, u, nil
}

// TokenActive performs a lightweight token check for long-lived WebSocket
// writers: it avoids the user join and activity timestamp writes, only
// verifying that the token still belongs to userID, is not revoked and has
// not expired.
func (db *DB) TokenActive(ctx context.Context, token string, userID int64) bool {
	var uid int64
	var revoked int
	var expires string
	if err := db.QueryRow(ctx, "SELECT user_id, revoked, expires_at FROM tokens WHERE token = ?", token).Scan(&uid, &revoked, &expires); err != nil {
		return false
	}
	if uid != userID || revoked != 0 {
		return false
	}
	if exp, err := time.Parse("2006-01-02T15:04:05.000Z", expires); err == nil && time.Now().UTC().After(exp) {
		return false
	}
	return true
}

// RevokeToken invalidates a single token.
func (db *DB) RevokeToken(ctx context.Context, token string) error {
	return db.Write(func(ctx context.Context, tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "UPDATE tokens SET revoked = 1 WHERE token = ? AND revoked = 0", token)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrInvalidToken
		}
		return nil
	})
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanUser(row rowScanner) (User, error) {
	var u User
	var admin int
	err := row.Scan(&u.ID, &u.Name, &u.PasswordHash, &admin, &u.CreatedAt, &u.LastLoginAt)
	if err != nil {
		if isNoRows(err) {
			return User{}, ErrNotFound
		}
		return User{}, err
	}
	u.IsAdmin = admin != 0
	return u, nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
