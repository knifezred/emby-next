package store

import (
	"context"
	"database/sql"
	"errors"
)

// UserData is per-user movie state.
type UserData struct {
	Played     bool
	Favorite   bool
	PlayCount  int
	Position   int64
	LastPlayed string
}

// GetUserData loads state for one user/movie pair.
func (db *DB) GetUserData(ctx context.Context, userID, movieID int64) (UserData, error) {
	var ud UserData
	var played, fav int
	err := db.QueryRow(ctx, "SELECT played, favorite, play_count, position_ticks, last_played_at FROM user_data WHERE user_id = ? AND movie_id = ?", userID, movieID).
		Scan(&played, &fav, &ud.PlayCount, &ud.Position, &ud.LastPlayed)
	if isNoRows(err) {
		return UserData{}, nil
	}
	if err != nil {
		return UserData{}, err
	}
	ud.Played = played != 0
	ud.Favorite = fav != 0
	return ud, nil
}

// SetPlayed marks a movie played or unplayed for a user. Repeated calls are
// stable and never touch other users' rows.
func (db *DB) SetPlayed(ctx context.Context, userID, movieID int64, played bool) (UserData, error) {
	err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		// Ensure the movie exists so state cannot reference stale ids.
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM movies WHERE id = ?", movieID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}
		now := Now()
		if played {
			_, err := tx.ExecContext(ctx, `INSERT INTO user_data(user_id, movie_id, favorite, played, play_count, position_ticks, last_played_at, updated_at)
				VALUES(?, ?, 0, 1, 1, 0, ?, ?)
				ON CONFLICT(user_id, movie_id) DO UPDATE SET
					played = 1,
					play_count = CASE WHEN user_data.played = 1 THEN user_data.play_count ELSE user_data.play_count + 1 END,
					position_ticks = 0,
					last_played_at = CASE WHEN user_data.played = 1 THEN user_data.last_played_at ELSE excluded.last_played_at END,
					updated_at = excluded.updated_at`, userID, movieID, now, now)
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO user_data(user_id, movie_id, favorite, played, play_count, position_ticks, last_played_at, updated_at)
			VALUES(?, ?, 0, 0, 0, 0, '', ?)
			ON CONFLICT(user_id, movie_id) DO UPDATE SET played = 0, position_ticks = 0, updated_at = excluded.updated_at`, userID, movieID, now)
		return err
	})
	if err != nil {
		return UserData{}, err
	}
	return db.GetUserData(ctx, userID, movieID)
}

// SetFavorite adds or removes a favorite for one user.
func (db *DB) SetFavorite(ctx context.Context, userID, movieID int64, favorite bool) (UserData, error) {
	err := db.Write(func(ctx context.Context, tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM movies WHERE id = ?", movieID).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrNotFound
		}
		now := Now()
		if favorite {
			_, err := tx.ExecContext(ctx, `INSERT INTO user_data(user_id, movie_id, favorite, played, play_count, position_ticks, last_played_at, updated_at)
				VALUES(?, ?, 1, 0, 0, 0, '', ?)
				ON CONFLICT(user_id, movie_id) DO UPDATE SET favorite = 1, updated_at = excluded.updated_at`, userID, movieID, now)
			return err
		}
		_, err := tx.ExecContext(ctx, `UPDATE user_data SET favorite = 0, updated_at = ? WHERE user_id = ? AND movie_id = ?`, now, userID, movieID)
		return err
	})
	if err != nil {
		return UserData{}, err
	}
	return db.GetUserData(ctx, userID, movieID)
}

// ErrCollectionExists is returned when a collection name is already used.
var ErrCollectionExists = errors.New("collection already exists")
