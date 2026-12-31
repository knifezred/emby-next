// Package scanner implements EmbyNext's read-only STRM library indexing.
//
// The scanner never opens STRM files: only file names, sizes and mtimes are
// recorded. Movie identity is anchored to (library, directory); versions,
// resources and CD segments are derived from file names and movie.nfo.
package scanner

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Parsed is the classification of a single .strm file name.
type Parsed struct {
	Stem          string // original stem without .strm
	Code          string // canonical movie code, e.g. IPX-967
	VersionName   string // display name, e.g. LTX / 中文字幕 / Default
	VersionKey    string // normalized version key
	Segment       int    // 0 = not a CD segment
	BaseStem      string // stem with CD marker removed
	ResourceLabel string // original resource base name (for display)
	ResourceKey   string // grouping key: file:<filename> or cd:<base>
	Segmented     bool
	Ambiguous     bool
	Note          string
}

var (
	// codePrefixRe matches a canonical code: letters/digits prefix, separator, 2-6 digits.
	codePrefixRe = regexp.MustCompile(`(?i)^([a-z0-9]+)[-_ ](\d{2,6})(?:$|[^0-9])`)
	// cdMarkerRe matches a terminal positive-integer CD marker preceded by a separator.
	cdMarkerRe = regexp.MustCompile(`(?i)(?:^|[-_.\s(]+)cd\s*([0-9]+)$`)
	// Parser helpers are compiled once; NormalizeCode/ExtractCode/stripCode run
	// for every file during scans.
	fallbackCodeRe = regexp.MustCompile(`(?i)^([a-z]+)(\d{2,6})$`)
	codeTokenRe    = regexp.MustCompile(`(?i)([a-z0-9]+)[-_ ](\d{2,6})(?:$|[^0-9])`)
)

type versionAlias struct {
	alias string
	name  string
}

// knownVersions maps file-name aliases to canonical version display names.
// Longest aliases are matched first. Unrecognized names fall back to the
// default version and only distinguish resources.
var knownVersions = func() []versionAlias {
	raw := []versionAlias{
		{"中文字幕", "中文字幕"},
		{"中文字幕版", "中文字幕"},
		{"中字", "中文字幕"},
		{"chinese", "中文字幕"},
		{"chs", "中文字幕"},
		{"cht", "中文字幕"},
		{"ltx", "LTX"},
	}
	sort.SliceStable(raw, func(i, j int) bool { return len([]rune(raw[i].alias)) > len([]rune(raw[j].alias)) })
	return raw
}()

// NormalizeCode canonicalizes a code candidate such as "ipx 967" to "IPX-967".
// It returns "" when no code is recognized.
func NormalizeCode(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Strip a trailing extension if present.
	s = strings.TrimSuffix(s, filepath.Ext(s))
	// Normalize common separators.
	norm := strings.NewReplacer("_", "-", " ", "-", "　", "-").Replace(s)
	norm = strings.Trim(norm, "-")
	m := codePrefixRe.FindStringSubmatch(norm)
	if m == nil {
		// Fallback: letters directly followed by digits, e.g. IPX967.
		if m2 := fallbackCodeRe.FindStringSubmatch(norm); m2 != nil {
			return strings.ToUpper(m2[1]) + "-" + m2[2]
		}
		return ""
	}
	return strings.ToUpper(m[1]) + "-" + m[2]
}

// ExtractCode finds a code in arbitrary text (directory names, file names).
func ExtractCode(s string) string {
	if c := NormalizeCode(s); c != "" {
		return c
	}
	// Look for a code token inside a longer string, e.g. "IPX-967 无码".
	for _, idx := range codeTokenRe.FindAllStringSubmatchIndex(s, -1) {
		cand := s[idx[2]:idx[3]] + "-" + s[idx[4]:idx[5]]
		if c := NormalizeCode(cand); c != "" {
			return c
		}
	}
	return ""
}

// CodePrefixParts splits a canonical code ("IPX-967") into its prefix and digits.
func CodePrefixParts(code string) (prefix, digits string) {
	idx := strings.LastIndex(code, "-")
	if idx <= 0 || idx == len(code)-1 {
		return code, ""
	}
	return code[:idx], code[idx+1:]
}

// stripCode removes the leading movie code from stem (if present) and trims
// leading separators. It returns the remaining suffix.
func stripCode(stem, code string) string {
	prefix, digits := CodePrefixParts(code)
	if digits == "" {
		return trimSep(stem)
	}
	// Match prefix + optional separator + digits at the start, case-insensitively,
	// without compiling a regexp for every scanned file.
	if len(stem) >= len(prefix)+len(digits) && strings.EqualFold(stem[:len(prefix)], prefix) {
		pos := len(prefix)
		matched := false
		// optional single separator followed by digits
		if pos < len(stem) && (stem[pos] == '-' || stem[pos] == '_' || stem[pos] == ' ') {
			if len(stem) >= pos+1+len(digits) && stem[pos+1:pos+1+len(digits)] == digits {
				pos += 1 + len(digits)
				matched = true
			}
		}
		if !matched && len(stem) >= pos+len(digits) && stem[pos:pos+len(digits)] == digits {
			pos += len(digits)
			matched = true
		}
		if matched {
			rest := stem[pos:]
			// A code match must end at a boundary (end or a separator).
			if rest == "" || isSep(rune(rest[0])) {
				return trimSep(rest)
			}
		}
	}
	// Also accept a bare suffix equal to the prefix (e.g. "IPX-967-strm").
	return trimSep(stem)
}

func isSep(r rune) bool {
	return r == '-' || r == '_' || r == '.' || r == ' ' || r == '　' || r == '(' || r == '[' || r == '+'
}

func trimSep(s string) string {
	return strings.TrimLeftFunc(s, isSep)
}

func trimSepRight(s string) string {
	return strings.TrimRightFunc(s, func(r rune) bool { return r == '-' || r == '_' || r == '.' || r == ' ' || r == '　' })
}

// ParseFileName classifies one .strm file. code is the movie's canonical code
// resolved from movie.nfo, the movie directory, or the file name.
func ParseFileName(fileName, code string) Parsed {
	stem := fileName
	if strings.EqualFold(filepath.Ext(stem), ".strm") {
		stem = stem[:len(stem)-len(filepath.Ext(stem))]
	}
	p := Parsed{Stem: stem, Code: code}
	if p.Code == "" {
		p.Code = ExtractCode(stem)
	}

	// Detect a terminal CD marker. Only an explicit positive integer "CD<n>"
	// token at the end of the name counts as a segment.
	seg := 0
	base := stem
	ambiguous := false
	note := ""
	if loc := cdMarkerRe.FindStringSubmatchIndex(stem); loc != nil {
		markerStart := loc[0]
		digits := stem[loc[2]:loc[3]]
		n, err := strconv.Atoi(digits)
		if err == nil && n > 0 {
			seg = n
			base = trimSepRight(stem[:markerStart])
			// Multiple CD markers make grouping ambiguous.
			if hasNonTerminalCD(base) {
				seg = 0
				base = stem
				ambiguous = true
				note = "multiple CD markers"
			}
		} else {
			ambiguous = true
			note = "invalid CD segment number"
		}
	} else if hasNonTerminalCD(stem) {
		ambiguous = true
		note = "CD marker is not a terminal segment token"
	}

	// Version detection happens on the base name (CD marker stripped).
	remainder := stripCode(base, p.Code)
	versionName := "Default"
	versionKey := "default"
	for _, v := range knownVersions {
		if matchVersionAlias(remainder, v.alias) {
			versionName = v.name
			versionKey = strings.ToLower(v.name)
			break
		}
	}
	// A non-terminal or invalid CD token still counts as review-worthy; the
	// resource itself remains independent and usable.

	p.VersionName = versionName
	p.VersionKey = versionKey
	p.Segment = seg
	p.Segmented = seg > 0
	p.BaseStem = base
	p.ResourceLabel = base
	// Version aliases are case-insensitive, independent filenames are not.
	// Use the full on-disk name, including the original extension.
	p.ResourceKey = "file:" + fileName
	if p.Segmented {
		p.ResourceKey = "cd:" + strings.ToLower(strings.TrimSpace(base))
	}
	p.Ambiguous = ambiguous
	p.Note = note
	return p
}

func matchVersionAlias(remainder, alias string) bool {
	if remainder == "" {
		return false
	}
	lr := strings.ToLower(remainder)
	la := strings.ToLower(alias)
	if !strings.HasPrefix(lr, la) {
		return false
	}
	rest := remainder[len(alias):]
	if rest == "" {
		return true
	}
	// Must be followed by a separator, not another letter/digit/CJK char.
	r := []rune(rest)[0]
	if isSep(r) {
		return true
	}
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

// hasNonTerminalCD reports whether a token like CD1.. appears but is not a
// valid terminal marker.
func hasNonTerminalCD(stem string) bool {
	re := regexp.MustCompile(`(?i)(?:^|[-_.\s(])cd\s*[0-9]+`)
	all := re.FindAllStringIndex(stem, -1)
	if len(all) == 0 {
		return false
	}
	if len(all) > 1 {
		return true
	}
	// Single occurrence already handled by cdMarkerRe when terminal.
	return true
}

// naturalLess compares strings with embedded numbers ordered numerically.
func naturalLess(a, b string) bool {
	ar, br := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	i, j := 0, 0
	for i < len(ar) && j < len(br) {
		ca, cb := ar[i], br[j]
		if isDigit(ca) && isDigit(cb) {
			si, sj := i, j
			for i < len(ar) && isDigit(ar[i]) {
				i++
			}
			for j < len(br) && isDigit(br[j]) {
				j++
			}
			na := strings.TrimLeft(string(ar[si:i]), "0")
			nb := strings.TrimLeft(string(br[sj:j]), "0")
			if na != nb {
				if len(na) != len(nb) {
					return len(na) < len(nb)
				}
				return na < nb
			}
			continue
		}
		if ca != cb {
			return ca < cb
		}
		i++
		j++
	}
	return len(ar)-i < len(br)-j
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// NaturalLess exposes natural ordering for callers.
func NaturalLess(a, b string) bool { return naturalLess(a, b) }

// ResourceGroup aggregates files that belong to one resource within a version.
type ResourceGroup struct {
	Key           string
	Label         string
	VersionName   string
	VersionKey    string
	Segmented     bool
	Ambiguous     bool
	Status        string // "ok" or "needs_review"
	AnomalyReason string
	Files         []GroupFile
}

// GroupFile is one distinct STRM file in a group.
type GroupFile struct {
	FileName  string
	RelPath   string
	Path      string
	Size      int64
	MTimeNS   int64
	Segment   int
	Ambiguous bool
	Note      string
}

// FileInput is a discovered .strm file.
type FileInput struct {
	Name    string
	RelPath string
	Path    string
	Size    int64
	MTimeNS int64
}

// GroupResult is the classification outcome for one movie directory.
type GroupResult struct {
	Versions []VersionGroup
	Files    int
}

// VersionGroup groups resources under one version.
type VersionGroup struct {
	Name      string
	Key       string
	Resources []*ResourceGroup
}

// GroupFiles groups all .strm files of one movie directory into
// version -> resource -> segment structure, applying the plan's rules:
//   - only terminal CD<n> (n>0) marks segments;
//   - CD segments only merge when movie, version and the CD-stripped base
//     name are identical;
//   - a complete file and a same-base CD group are kept as separate resources;
//   - missing CD1, gaps and duplicate segment numbers mark the resource
//     needs_review while keeping every file.
func GroupFiles(movieCode string, files []FileInput) GroupResult {
	type versionBucket struct {
		name      string
		key       string
		resources map[string]*ResourceGroup
	}
	versions := map[string]*versionBucket{}
	var versionOrder []string

	for _, f := range files {
		p := ParseFileName(f.Name, movieCode)
		vb := versions[p.VersionKey]
		if vb == nil {
			vb = &versionBucket{name: p.VersionName, key: p.VersionKey, resources: map[string]*ResourceGroup{}}
			versions[p.VersionKey] = vb
			versionOrder = append(versionOrder, p.VersionKey)
		}
		rg := vb.resources[p.ResourceKey]
		if rg == nil {
			rg = &ResourceGroup{
				Key:           p.ResourceKey,
				Label:         p.ResourceLabel,
				VersionName:   p.VersionName,
				VersionKey:    p.VersionKey,
				Segmented:     p.Segmented,
				Ambiguous:     p.Ambiguous,
				Status:        "ok",
				AnomalyReason: "",
			}
			if p.Ambiguous {
				rg.Status = "needs_review"
				rg.AnomalyReason = p.Note
			}
			vb.resources[p.ResourceKey] = rg
		}
		rg.Files = append(rg.Files, GroupFile{
			FileName:  f.Name,
			RelPath:   f.RelPath,
			Path:      f.Path,
			Size:      f.Size,
			MTimeNS:   f.MTimeNS,
			Segment:   p.Segment,
			Ambiguous: p.Ambiguous,
			Note:      p.Note,
		})
	}

	result := GroupResult{Files: len(files)}
	// Stable version order: default first, then natural order of names.
	sort.SliceStable(versionOrder, func(i, j int) bool {
		a, b := versions[versionOrder[i]], versions[versionOrder[j]]
		if (a.key == "default") != (b.key == "default") {
			return a.key == "default"
		}
		if a.name != b.name {
			return naturalLess(a.name, b.name)
		}
		return a.key < b.key
	})

	for _, vk := range versionOrder {
		vb := versions[vk]
		vg := VersionGroup{Name: vb.name, Key: vb.key}
		for _, rg := range vb.resources {
			annotateSegments(rg)
			sort.SliceStable(rg.Files, func(i, j int) bool {
				fi, fj := rg.Files[i], rg.Files[j]
				if fi.Segment != fj.Segment {
					return fi.Segment < fj.Segment
				}
				return naturalLess(fi.FileName, fj.FileName)
			})
			vg.Resources = append(vg.Resources, rg)
		}
		// Resource order: natural by label; for identical labels the complete
		// (non-segmented) resource sorts before the CD group.
		sort.SliceStable(vg.Resources, func(i, j int) bool {
			a, b := vg.Resources[i], vg.Resources[j]
			if a.Label != b.Label {
				if naturalLess(a.Label, b.Label) {
					return true
				}
				if naturalLess(b.Label, a.Label) {
					return false
				}
				return a.Label < b.Label
			}
			if a.Segmented != b.Segmented {
				return !a.Segmented
			}
			return a.Key < b.Key
		})
		result.Versions = append(result.Versions, vg)
	}
	return result
}

// annotateSegments validates CD segment continuity and duplicates.
func annotateSegments(rg *ResourceGroup) {
	if !rg.Segmented {
		// Flag ambiguous non-segmented names.
		for _, f := range rg.Files {
			if f.Ambiguous && rg.Status == "ok" {
				rg.Status = "needs_review"
				rg.AnomalyReason = f.Note
			}
		}
		return
	}
	seen := map[int]int{}
	hasAmbiguous := false
	for _, f := range rg.Files {
		seen[f.Segment]++
		if f.Ambiguous {
			hasAmbiguous = true
		}
	}
	maxSeg := 0
	for seg := range seen {
		if seg > maxSeg {
			maxSeg = seg
		}
	}
	switch {
	case hasAmbiguous:
		rg.Status = "needs_review"
		rg.AnomalyReason = "ambiguous CD marker"
	case seen[0] > 0:
		rg.Status = "needs_review"
		rg.AnomalyReason = "invalid CD segment number"
	case seen[1] == 0:
		rg.Status = "needs_review"
		rg.AnomalyReason = fmt.Sprintf("missing CD1")
	default:
		for seg, count := range seen {
			if count > 1 {
				rg.Status = "needs_review"
				rg.AnomalyReason = fmt.Sprintf("duplicate CD%d", seg)
				return
			}
		}
		for seg := 1; seg <= maxSeg; seg++ {
			if seen[seg] == 0 {
				rg.Status = "needs_review"
				rg.AnomalyReason = fmt.Sprintf("missing CD%d", seg)
				return
			}
		}
	}
}
