package scanner

import (
	"encoding/xml"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var datePrefixRe = regexp.MustCompile(`^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})`)

func timeParse(layout, value string) (time.Time, error) { return time.Parse(layout, value) }

// NFOPerson is an actor/director/writer parsed from movie.nfo.
type NFOPerson struct {
	Name        string
	Role        string
	Type        string // Actor, Director, Writer
	Order       int
	ExternalIDs map[string]string
}

// NFO is the metadata subset read from movie.nfo.
type NFO struct {
	Title          string
	OriginalTitle  string
	SortTitle      string
	Overview       string
	Tagline        string
	Studio         string
	OfficialRating string
	Year           int
	Premiered      string
	RuntimeMinutes int
	Rating         *float64 // nil when absent or empty
	Num            string
	Genres         []string
	Tags           []string
	UniqueIDs      map[string]string
	People         []NFOPerson
}

type nfoUniqueIDXML struct {
	Type  string `xml:"type,attr"`
	Value string `xml:",chardata"`
}

type nfoActorXML struct {
	Name      string           `xml:"name"`
	Role      string           `xml:"role"`
	Type      string           `xml:"type"`
	Order     string           `xml:"order"`
	Thumb     string           `xml:"thumb"`
	UniqueIDs []nfoUniqueIDXML `xml:"uniqueid"`
	IMDBID    string           `xml:"imdbid"`
	TMDBID    string           `xml:"tmdbid"`
	TVDBID    string           `xml:"tvdbid"`
}

type nfoXML struct {
	Title          string           `xml:"title"`
	OriginalTitle  string           `xml:"originaltitle"`
	SortTitle      string           `xml:"sorttitle"`
	Rating         string           `xml:"rating"`
	Year           string           `xml:"year"`
	Premiered      string           `xml:"premiered"`
	ReleaseDate    string           `xml:"releasedate"`
	Runtime        string           `xml:"runtime"`
	Plot           string           `xml:"plot"`
	Outline        string           `xml:"outline"`
	Tagline        string           `xml:"tagline"`
	Num            string           `xml:"num"`
	Studio         string           `xml:"studio"`
	MPAA           string           `xml:"mpaa"`
	Genres         []string         `xml:"genre"`
	Tags           []string         `xml:"tag"`
	UniqueIDs      []nfoUniqueIDXML `xml:"uniqueid"`
	Actors         []nfoActorXML    `xml:"actor"`
	Directors      []string         `xml:"director"`
	Credits        []string         `xml:"credits"`
	OriginalTitle2 string           `xml:"original_title"`
}

const maxNFOSize = 4 << 20 // 4 MiB guard against runaway NFO files

// ParseNFOFile reads and parses movie.nfo. A malformed NFO returns partial
// best-effort metadata without failing the file indexing.
func ParseNFOFile(path string) (NFO, error) {
	info, err := os.Stat(path)
	if err != nil {
		return NFO{}, err
	}
	if info.Size() > maxNFOSize {
		f, err := os.Open(path)
		if err != nil {
			return NFO{}, err
		}
		defer f.Close()
		return ParseNFO(io.LimitReader(f, maxNFOSize))
	}
	f, err := os.Open(path)
	if err != nil {
		return NFO{}, err
	}
	defer f.Close()
	return ParseNFO(f)
}

// ParseNFO parses an NFO XML document tolerantly.
func ParseNFO(r io.Reader) (NFO, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxNFOSize))
	if err != nil {
		return NFO{}, err
	}
	data = stripBOM(data)
	var raw nfoXML
	dec := xml.NewDecoder(strings.NewReader(string(data)))
	dec.Strict = false
	dec.CharsetReader = charsetReader
	if err := dec.Decode(&raw); err != nil {
		// Best-effort: some NFO files have stray leading text or trailing junk.
		// Try from the first opening tag.
		if idx := strings.Index(string(data), "<movie"); idx > 0 {
			dec2 := xml.NewDecoder(strings.NewReader(string(data[idx:])))
			dec2.Strict = false
			dec2.CharsetReader = charsetReader
			if err2 := dec2.Decode(&raw); err2 != nil {
				return NFO{}, err
			}
		} else {
			return NFO{}, err
		}
	}

	n := NFO{
		Title:          cleanText(raw.Title),
		OriginalTitle:  firstNonEmpty(cleanText(raw.OriginalTitle), cleanText(raw.OriginalTitle2)),
		SortTitle:      cleanText(raw.SortTitle),
		Overview:       firstNonEmpty(cleanText(raw.Plot), cleanText(raw.Outline)),
		Tagline:        cleanText(raw.Tagline),
		Studio:         cleanText(raw.Studio),
		OfficialRating: cleanText(raw.MPAA),
		Num:            cleanText(raw.Num),
		Genres:         cleanList(raw.Genres),
		Tags:           cleanList(raw.Tags),
		UniqueIDs:      map[string]string{},
	}
	for _, u := range raw.UniqueIDs {
		t := strings.ToLower(strings.TrimSpace(u.Type))
		v := cleanText(u.Value)
		if t != "" && v != "" {
			n.UniqueIDs[t] = v
		}
	}
	if raw.Rating != "" {
		if f, err := strconv.ParseFloat(strings.TrimSpace(raw.Rating), 64); err == nil {
			v := f
			n.Rating = &v
		}
	}
	if y, err := strconv.Atoi(strings.TrimSpace(raw.Year)); err == nil && y > 0 {
		n.Year = y
	}
	dateRaw := firstNonEmpty(cleanText(raw.Premiered), cleanText(raw.ReleaseDate))
	n.Premiered = normalizeDate(dateRaw)
	if n.Year == 0 && len(n.Premiered) >= 4 {
		if y, err := strconv.Atoi(n.Premiered[:4]); err == nil {
			n.Year = y
		}
	}
	if mins := parseLeadingInt(raw.Runtime); mins > 0 {
		n.RuntimeMinutes = mins
	}

	// People: actors first, then directors and writers.
	order := 0
	for _, a := range raw.Actors {
		name := cleanText(a.Name)
		if name == "" {
			continue
		}
		typ := cleanText(a.Type)
		if typ == "" {
			typ = "Actor"
		}
		ord := order
		if v, err := strconv.Atoi(strings.TrimSpace(a.Order)); err == nil && v >= 0 {
			ord = v
		} else {
			order++
		}
		ext := map[string]string{}
		for _, u := range a.UniqueIDs {
			t := strings.ToLower(strings.TrimSpace(u.Type))
			v := cleanText(u.Value)
			if t != "" && v != "" {
				ext[t] = v
			}
		}
		if v := cleanText(a.IMDBID); v != "" && ext["imdb"] == "" {
			ext["imdb"] = v
		}
		if v := cleanText(a.TMDBID); v != "" && ext["tmdb"] == "" {
			ext["tmdb"] = v
		}
		if v := cleanText(a.TVDBID); v != "" && ext["tvdb"] == "" {
			ext["tvdb"] = v
		}
		n.People = append(n.People, NFOPerson{
			Name:        name,
			Role:        cleanText(a.Role),
			Type:        typ,
			Order:       ord,
			ExternalIDs: ext,
		})
	}
	// De-duplicate directors/credits while keeping first occurrence.
	seen := map[string]bool{}
	for _, d := range cleanList(raw.Directors) {
		key := "dir:" + strings.ToLower(d)
		if seen[key] {
			continue
		}
		seen[key] = true
		n.People = append(n.People, NFOPerson{Name: d, Type: "Director", ExternalIDs: map[string]string{}})
	}
	for _, w := range cleanList(raw.Credits) {
		key := "writer:" + strings.ToLower(w)
		if seen[key] {
			continue
		}
		seen[key] = true
		n.People = append(n.People, NFOPerson{Name: w, Type: "Writer", ExternalIDs: map[string]string{}})
	}
	return n, nil
}

var dateLayouts = []string{
	"2006-01-02", "2006-1-2", "2006/01/02", "2006/1/2",
	"2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04:05Z07:00",
	"20060102",
}

func normalizeDate(s string) string {
	s = cleanText(s)
	if s == "" {
		return ""
	}
	for _, layout := range dateLayouts {
		if t, err := parseLayout(s, layout); err == nil {
			return t
		}
	}
	if len(s) >= 10 {
		if m := datePrefixRe.FindStringSubmatch(s); m != nil {
			mm, _ := strconv.Atoi(m[2])
			dd, _ := strconv.Atoi(m[3])
			return formatDate(m[1], mm, dd)
		}
	}
	return ""
}

func parseLayout(s, layout string) (string, error) {
	t, err := timeParse(layout, s)
	if err != nil {
		return "", err
	}
	return t.Format("2006-01-02"), nil
}

func formatDate(y string, m, d int) string {
	if m < 1 || m > 12 || d < 1 || d > 31 {
		return ""
	}
	mm := strconv.Itoa(m)
	if len(mm) == 1 {
		mm = "0" + mm
	}
	dd := strconv.Itoa(d)
	if len(dd) == 1 {
		dd = "0" + dd
	}
	return y + "-" + mm + "-" + dd
}

func parseLeadingInt(s string) int {
	s = strings.TrimSpace(s)
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0
	}
	n, _ := strconv.Atoi(s[:i])
	return n
}

func cleanText(s string) string {
	return strings.TrimSpace(strings.Join(strings.Fields(s), " "))
}

func cleanList(items []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, it := range items {
		v := cleanText(it)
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func stripBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

// charsetReader accepts UTF-8 (and treats iso-8859-1 as bytes passthrough so
// declarations in older NFO files do not fail decoding).
func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "utf-8", "utf8", "us-ascii", "ascii":
		return input, nil
	case "iso-8859-1", "latin1", "windows-1252":
		return input, nil
	default:
		// Unknown encodings: keep raw bytes; title text may contain replacement
		// characters but indexing proceeds.
		return input, nil
	}
}
