package scanner

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderNFORoundTrip(t *testing.T) {
	rating := 7.5
	in := NFO{
		Title:          "标题 & <示例>",
		OriginalTitle:  "Original",
		SortTitle:      "sort",
		Overview:       "第一行\n第二行",
		Studio:         "片商",
		OfficialRating: "PG-13",
		Year:           2024,
		Premiered:      "2024-03-15",
		RuntimeMinutes: 125,
		Rating:         &rating,
		Num:            "IPX-967",
		Genres:         []string{"剧情", "爱情", "剧情", " "},
		Tags:           []string{"高清", "高清"},
		UniqueIDs:      map[string]string{"tmdb": "123456", "imdb": "tt1234567", "": "skip"},
		People: []NFOPerson{
			{Name: "演员甲", Role: "角色A", Type: "Actor", ExternalIDs: map[string]string{"imdb": "nm0001"}},
			{Name: "演员乙", Role: "角色B", Type: "Actor"},
			{Name: "导演甲", Type: "Director"},
			{Name: "编剧甲", Type: "Writer"},
		},
	}
	data, err := RenderNFO(in)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(data), "<?xml") {
		t.Fatalf("missing xml header: %s", data[:min(40, len(data))])
	}
	out, err := ParseNFO(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if out.Title != in.Title || out.OriginalTitle != in.OriginalTitle || out.SortTitle != in.SortTitle {
		t.Errorf("titles mismatch: %+v", out)
	}
	if out.Overview != "第一行 第二行" {
		t.Errorf("overview = %q (parser collapses whitespace)", out.Overview)
	}
	if out.Year != 2024 || out.Premiered != "2024-03-15" || out.RuntimeMinutes != 125 {
		t.Errorf("year/date/runtime = %d/%s/%d", out.Year, out.Premiered, out.RuntimeMinutes)
	}
	if out.Rating == nil || *out.Rating != 7.5 {
		t.Errorf("rating = %v", out.Rating)
	}
	if out.Num != "IPX-967" || out.Studio != "片商" || out.OfficialRating != "PG-13" {
		t.Errorf("num/studio/rating = %q/%q/%q", out.Num, out.Studio, out.OfficialRating)
	}
	if strings.Join(out.Genres, ",") != "剧情,爱情" || strings.Join(out.Tags, ",") != "高清" {
		t.Errorf("genres/tags = %v/%v", out.Genres, out.Tags)
	}
	if out.UniqueIDs["tmdb"] != "123456" || out.UniqueIDs["imdb"] != "tt1234567" || len(out.UniqueIDs) != 2 {
		t.Errorf("unique ids = %v", out.UniqueIDs)
	}
	if len(out.People) != 4 {
		t.Fatalf("people = %+v", out.People)
	}
	if out.People[0].Name != "演员甲" || out.People[0].Role != "角色A" || out.People[0].Type != "Actor" || out.People[0].ExternalIDs["imdb"] != "nm0001" {
		t.Errorf("actor 0 = %+v", out.People[0])
	}
	if out.People[1].Name != "演员乙" || out.People[2].Name != "导演甲" || out.People[2].Type != "Director" || out.People[3].Type != "Writer" {
		t.Errorf("people = %+v", out.People)
	}

	// Nil rating / empty fields round-trip without inventing values.
	bare, err := RenderNFO(NFO{Title: "仅标题"})
	if err != nil {
		t.Fatal(err)
	}
	outBare, err := ParseNFO(bytes.NewReader(bare))
	if err != nil {
		t.Fatal(err)
	}
	if outBare.Title != "仅标题" || outBare.Rating != nil || outBare.Year != 0 || len(outBare.People) != 0 {
		t.Errorf("bare round trip = %+v", outBare)
	}
}

func TestWriteNFOFile(t *testing.T) {
	dir := t.TempDir()
	// Existing NFO with different casing must be replaced in place.
	existing := filepath.Join(dir, "Movie.NFO")
	if err := os.WriteFile(existing, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	path, err := WriteNFOFile(dir, NFO{Title: "新标题", Genres: []string{"剧情"}})
	if err != nil {
		t.Fatal(err)
	}
	if path != existing {
		t.Errorf("path = %q, want existing %q", path, existing)
	}
	parsed, err := ParseNFOFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Title != "新标题" || len(parsed.Genres) != 1 {
		t.Errorf("written NFO = %+v", parsed)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	if len(entries) != 2 || !names["Movie.NFO"] || !names["Movie.NFO.bak"] {
		t.Errorf("expected rewritten NFO plus backup, got %v", entries)
	}
	if backup, err := os.ReadFile(filepath.Join(dir, "Movie.NFO.bak")); err != nil || string(backup) != "old" {
		t.Errorf("backup = %q, err=%v", backup, err)
	}

	// Default name when no NFO exists.
	dir2 := t.TempDir()
	path2, err := WriteNFOFile(dir2, NFO{Title: "新建"})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path2) != "movie.nfo" {
		t.Errorf("default path = %q", path2)
	}
	if _, err := os.Stat(path2 + ".bak"); !os.IsNotExist(err) {
		t.Errorf("backup must not be created when no NFO existed: %v", err)
	}

	// Missing directory fails without creating files.
	if _, err := WriteNFOFile(filepath.Join(dir, "missing"), NFO{Title: "x"}); err == nil {
		t.Error("expected error for missing directory")
	}
}
