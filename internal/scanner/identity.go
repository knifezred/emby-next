package scanner

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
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

// Only a missing leaf of a live branch is a possible move or removal.
// An empty directory can be a temporarily unmounted share.
func missingBranches(root string, signatures map[string]string, seen map[string]struct{}) map[string]bool {
	missing := make(map[string]bool)
	for key := range signatures {
		if _, ok := seen[key]; !ok {
			missing[key] = false
		}
	}
	if len(missing) == 0 {
		return missing
	}
	active := map[string]bool{".": true}
	for key := range seen {
		for dir := path.Dir(key); !active[dir]; dir = path.Dir(dir) {
			active[dir] = true
		}
	}
	for key := range missing {
		_, err := os.Stat(filepath.Join(root, filepath.FromSlash(key)))
		missing[key] = os.IsNotExist(err) && active[path.Dir(key)]
	}
	return missing
}

// Only a mixed add/remove scan needs a move plan. Resolve all candidates
// before committing a batch so a second copy cannot steal the first one's ID.
func (s *Scanner) planMoves(ctx context.Context, libID int64, dirs []discoveredDir, signatures map[string]string, missing map[string]bool) (map[string]*pendingMovie, error) {
	if len(missing) == 0 {
		return nil, nil
	}
	var added []int
	for i := range dirs {
		if _, known := signatures[dirs[i].DirKey]; !known {
			added = append(added, i)
		}
	}
	if len(added) == 0 {
		return nil, nil
	}

	rows, err := s.db.Query(ctx, "SELECT dir_key, code, provider_ids FROM movies WHERE library_id=?", libID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	owners := make(map[externalID][]string)
	missingByCode := make(map[string][]string)
	for rows.Next() {
		var key, code, raw string
		if err := rows.Scan(&key, &code, &raw); err != nil {
			return nil, err
		}
		if _, absent := missing[key]; absent && code != "" {
			missingByCode[code] = append(missingByCode[code], key)
		}
		if raw == "{}" {
			continue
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
		pm := s.buildPendingMovie(d)
		prepared[d.DirKey] = pm
		for _, id := range movieIDs(pm.ProviderIDs) {
			for _, key := range owners[id] {
				eligible, absent := missing[key]
				if !absent {
					continue
				}
				if !eligible {
					return nil, fmt.Errorf("%w: unavailable source %q for %q", errReview, key, d.DirKey)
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
	// Two missing codes do not match. If the incoming NFO and the file name
	// give us no code, look for an unchanged STRM name among missing movies.
	var byFile map[string][]string
	for _, i := range added {
		pm := prepared[dirs[i].DirKey]
		if pm.previousDir == nil && pm.Code == "" {
			byFile, err = s.missingFiles(ctx, libID, missing)
			if err != nil {
				return nil, err
			}
			break
		}
	}
	// A matching code or name only signals a possible move. Do not assign a new ID
	// or delete the source while waiting for a usable NFO. Independent adds
	// still proceed, including copies of a separately verified move.
	for _, i := range added {
		pm := prepared[dirs[i].DirKey]
		if pm.previousDir != nil {
			continue
		}
		candidates := missingByCode[pm.Code]
		if pm.Code == "" {
			for _, f := range dirs[i].Files {
				candidates = append(candidates, byFile[f.Name]...)
			}
		}
		for _, key := range candidates {
			if _, verified := claimed[key]; verified {
				continue
			}
			missing[key] = false
			pm.review = fmt.Errorf("%w: cannot confirm move from %q to %q", errReview, key, pm.DirKey)
		}
	}
	return prepared, nil
}

func (s *Scanner) missingFiles(ctx context.Context, libID int64, missing map[string]bool) (map[string][]string, error) {
	rows, err := s.db.Query(ctx, `SELECT m.dir_key, f.file_name FROM movies m
		JOIN resources r ON r.movie_id=m.id JOIN media_files f ON f.resource_id=r.id
		WHERE m.library_id=?`, libID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][]string)
	for rows.Next() {
		var key, name string
		if err := rows.Scan(&key, &name); err != nil {
			return nil, err
		}
		if _, absent := missing[key]; absent {
			out[name] = append(out[name], key)
		}
	}
	return out, rows.Err()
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
		// A temporarily missing or partially written NFO must not erase the
		// evidence used to check future rescans.
		if old != "" && pm.ProviderIDs[k] == "" {
			pm.ProviderIDs[k] = old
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
