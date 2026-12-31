package scanner

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// nfoWriteActorXML matches the actor subset read by ParseNFO. Directors and
// writers are written to their conventional tags instead.
type nfoWriteActorXML struct {
	Name      string           `xml:"name"`
	Role      string           `xml:"role,omitempty"`
	Type      string           `xml:"type,omitempty"`
	Order     string           `xml:"order,omitempty"`
	UniqueIDs []nfoUniqueIDXML `xml:"uniqueid,omitempty"`
}

type nfoWriteXML struct {
	XMLName       xml.Name           `xml:"movie"`
	Title         string             `xml:"title,omitempty"`
	OriginalTitle string             `xml:"originaltitle,omitempty"`
	SortTitle     string             `xml:"sorttitle,omitempty"`
	Rating        string             `xml:"rating,omitempty"`
	Year          string             `xml:"year,omitempty"`
	Premiered     string             `xml:"premiered,omitempty"`
	Runtime       string             `xml:"runtime,omitempty"`
	Plot          string             `xml:"plot,omitempty"`
	Tagline       string             `xml:"tagline,omitempty"`
	Num           string             `xml:"num,omitempty"`
	Studio        string             `xml:"studio,omitempty"`
	MPAA          string             `xml:"mpaa,omitempty"`
	Genres        []string           `xml:"genre,omitempty"`
	Tags          []string           `xml:"tag,omitempty"`
	UniqueIDs     []nfoUniqueIDXML   `xml:"uniqueid,omitempty"`
	Actors        []nfoWriteActorXML `xml:"actor,omitempty"`
	Directors     []string           `xml:"director,omitempty"`
	Credits       []string           `xml:"credits,omitempty"`
}

// RenderNFO serializes metadata in the Kodi/Emby movie.nfo dialect that
// ParseNFO reads. Unknown fields in an existing NFO are not preserved; callers
// that need round-trip fidelity should treat the index as the source of truth.
func RenderNFO(n NFO) ([]byte, error) {
	doc := nfoWriteXML{
		Title:         strings.TrimSpace(n.Title),
		OriginalTitle: strings.TrimSpace(n.OriginalTitle),
		SortTitle:     strings.TrimSpace(n.SortTitle),
		Year:          formatPositiveInt(n.Year),
		Premiered:     strings.TrimSpace(n.Premiered),
		Runtime:       formatPositiveInt(n.RuntimeMinutes),
		Plot:          strings.TrimSpace(n.Overview),
		Tagline:       strings.TrimSpace(n.Tagline),
		Num:           strings.TrimSpace(n.Num),
		Studio:        strings.TrimSpace(n.Studio),
		MPAA:          strings.TrimSpace(n.OfficialRating),
		Genres:        uniqueClean(n.Genres),
		Tags:          uniqueClean(n.Tags),
	}
	if n.Rating != nil {
		doc.Rating = strconv.FormatFloat(*n.Rating, 'f', -1, 64)
	}
	if len(n.UniqueIDs) > 0 {
		keys := make([]string, 0, len(n.UniqueIDs))
		for k := range n.UniqueIDs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			t := strings.ToLower(strings.TrimSpace(k))
			v := strings.TrimSpace(n.UniqueIDs[k])
			if t == "" || v == "" {
				continue
			}
			doc.UniqueIDs = append(doc.UniqueIDs, nfoUniqueIDXML{Type: t, Value: v})
		}
	}
	actorOrder := 0
	seenDirector := map[string]bool{}
	seenWriter := map[string]bool{}
	for _, p := range n.People {
		name := strings.TrimSpace(p.Name)
		if name == "" {
			continue
		}
		kind := strings.TrimSpace(p.Type)
		if kind == "" {
			kind = "Actor"
		}
		switch {
		case strings.EqualFold(kind, "Director"):
			key := strings.ToLower(name)
			if !seenDirector[key] {
				seenDirector[key] = true
				doc.Directors = append(doc.Directors, name)
			}
		case strings.EqualFold(kind, "Writer"):
			key := strings.ToLower(name)
			if !seenWriter[key] {
				seenWriter[key] = true
				doc.Credits = append(doc.Credits, name)
			}
		default:
			a := nfoWriteActorXML{
				Name:  name,
				Role:  strings.TrimSpace(p.Role),
				Order: strconv.Itoa(actorOrder),
			}
			actorOrder++
			if !strings.EqualFold(kind, "Actor") {
				a.Type = kind
			}
			if len(p.ExternalIDs) > 0 {
				ekeys := make([]string, 0, len(p.ExternalIDs))
				for k := range p.ExternalIDs {
					ekeys = append(ekeys, k)
				}
				sort.Strings(ekeys)
				for _, k := range ekeys {
					t := strings.ToLower(strings.TrimSpace(k))
					v := strings.TrimSpace(p.ExternalIDs[k])
					if t != "" && v != "" {
						a.UniqueIDs = append(a.UniqueIDs, nfoUniqueIDXML{Type: t, Value: v})
					}
				}
			}
			doc.Actors = append(doc.Actors, a)
		}
	}
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(&buf)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	if err := enc.Flush(); err != nil {
		return nil, err
	}
	buf.WriteString("\n")
	return buf.Bytes(), nil
}

func formatPositiveInt(v int) string {
	if v <= 0 {
		return ""
	}
	return strconv.Itoa(v)
}

func uniqueClean(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, raw := range items {
		v := cleanText(raw)
		if v == "" {
			continue
		}
		key := strings.ToLower(v)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, v)
	}
	return out
}

// NFOPath returns the existing movie.nfo path in dir (case-insensitive) or the
// default path when no NFO is present yet.
func NFOPath(dir string) string {
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(e.Name(), "movie.nfo") {
				return filepath.Join(dir, e.Name())
			}
		}
	}
	return filepath.Join(dir, "movie.nfo")
}

// WriteNFOFile renders metadata and atomically replaces movie.nfo inside dir.
// It fails cleanly without leaving temp files when the directory is missing or
// read-only (for example a read-only NAS mount).
func WriteNFOFile(dir string, n NFO) (string, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return "", fmt.Errorf("media directory unavailable: %w", err)
	}
	if !info.IsDir() {
		return "", errors.New("media path is not a directory")
	}
	target := NFOPath(dir)
	data, err := RenderNFO(n)
	if err != nil {
		return "", err
	}
	// Keep the previous NFO as <name>.bak before replacing: the writer only
	// serializes indexed fields and would otherwise permanently drop any
	// extra metadata maintained by other tools.
	if existing, readErr := os.ReadFile(target); readErr == nil {
		if err := os.WriteFile(target+".bak", existing, 0o644); err != nil {
			return "", fmt.Errorf("backup existing NFO: %w", err)
		}
	} else if !os.IsNotExist(readErr) {
		return "", fmt.Errorf("read existing NFO: %w", readErr)
	}
	tmp, err := os.CreateTemp(dir, ".movie.nfo-*.tmp")
	if err != nil {
		return "", fmt.Errorf("create temp NFO: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		cleanup()
		return "", fmt.Errorf("write NFO: %w", err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return "", fmt.Errorf("close NFO: %w", err)
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		// Best effort; some filesystems do not support chmod.
		_ = err
	}
	if err := os.Rename(tmpName, target); err != nil {
		cleanup()
		return "", fmt.Errorf("replace NFO: %w", err)
	}
	return target, nil
}
