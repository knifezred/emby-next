package scanner

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// A directory alone identifies a location, not the movie after a move.
// Match only movie-level provider IDs. A code or title alone is not proof.
type externalID struct{ provider, value string }

func movieIDs(ids map[string]string) []externalID {
	var out []externalID
	for _, provider := range []string{"tmdb", "imdb", "tvdb"} {
		value := strings.TrimSpace(ids[provider])
		if value != "" && value != "0" {
			out = append(out, externalID{provider, value})
		}
	}
	return out
}

var errReview = errors.New("movie identity needs review")

// Only a mixed add/remove scan needs a move plan. Resolve all candidates
// before committing a batch so a second copy cannot steal the first one's ID.
func (s *Scanner) planMoves(ctx context.Context, libID int64, dirs []discoveredDir, signatures map[string]string, seen map[string]struct{}) (map[string]*pendingMovie, error) {
	var added []int
	for i := range dirs {
		if _, known := signatures[dirs[i].DirKey]; !known {
			added = append(added, i)
		}
	}
	if len(added) == 0 || len(signatures) == len(dirs)-len(added) {
		return nil, nil
	}

	rows, err := s.db.Query(ctx, "SELECT dir_key, provider_ids FROM movies WHERE library_id=? AND provider_ids<>'{}'", libID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	owners := make(map[externalID][]string)
	for rows.Next() {
		var key, raw string
		if err := rows.Scan(&key, &raw); err != nil {
			return nil, err
		}
		var ids map[string]string
		if err := json.Unmarshal([]byte(raw), &ids); err != nil {
			return nil, err
		}
		for _, id := range movieIDs(ids) {
			owners[id] = append(owners[id], key)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	prepared := make(map[string]*pendingMovie)
	claimed := make(map[string]string)
	for _, i := range added {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		d := dirs[i]
		if !d.NFOExists {
			continue
		}
		pm := s.buildPendingMovie(d)
		prepared[d.DirKey] = pm
		for _, id := range movieIDs(pm.ProviderIDs) {
			for _, key := range owners[id] {
				if _, stillHere := seen[key]; stillHere {
					continue
				}
				if len(owners[id]) != 1 || (pm.previousDir != nil && *pm.previousDir != key) {
					return nil, fmt.Errorf("%w: multiple sources for %q", errReview, d.DirKey)
				}
				if other, ok := claimed[key]; ok && other != d.DirKey {
					return nil, fmt.Errorf("%w: %q matches both %q and %q", errReview, key, other, d.DirKey)
				}
				claimed[key] = d.DirKey
				pm.previousDir = &key
			}
		}
	}
	return prepared, nil
}

// Compare all shared identifiers, even when one identifier matched. Never
// replace the movie owning user state on contradicting evidence.
func checkIdentity(code, raw string, pm *pendingMovie) error {
	if code != "" && pm.Code != "" && code != pm.Code {
		return fmt.Errorf("%w: code changed from %s to %s", errReview, code, pm.Code)
	}
	var ids map[string]string
	if err := json.Unmarshal([]byte(raw), &ids); err != nil {
		return err
	}
	for k, old := range ids {
		if current := pm.ProviderIDs[k]; old != "" && current != "" && current != old {
			return fmt.Errorf("%w: %s ID changed", errReview, k)
		}
	}
	return nil
}

// Move the original file rows before upserting their new metadata. This
// keeps the IDs of unchanged files as well as the movie, versions and resources.
func moveMovie(ctx context.Context, tx *sql.Tx, libID, movieID int64, pm *pendingMovie) error {
	if _, err := tx.ExecContext(ctx, "UPDATE movies SET dir_key=? WHERE id=?", pm.DirKey, movieID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE media_files SET path=? || file_name
		WHERE resource_id IN (SELECT id FROM resources WHERE movie_id=?)`, pm.DirPath+string(filepath.Separator), movieID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM dir_state WHERE library_id=? AND dir_key=?", libID, *pm.previousDir)
	return err
}
