package scanner

import (
	"strings"
	"testing"
)

const sampleNFO = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<movie>
  <title>ABF-403 示例影片</title>
  <originaltitle>Sample Original Title</originaltitle>
  <sorttitle>abf 403 sample</sorttitle>
  <rating></rating>
  <year>2024</year>
  <premiered>2024-03-15</premiered>
  <runtime>120</runtime>
  <plot>一段简介</plot>
  <num>ABF-403</num>
  <studio>Sample Studio</studio>
  <genre>剧情</genre>
  <genre>爱情</genre>
  <tag>高清</tag>
  <tag>中文字幕</tag>
  <uniqueid type="tmdb" default="true">123456</uniqueid>
  <uniqueid type="imdb">tt9999999</uniqueid>
  <actor>
    <name>演员甲</name>
    <role>角色A</role>
    <order>1</order>
    <type>Actor</type>
    <thumb>http://example.invalid/a.jpg</thumb>
    <uniqueid type="imdb">nm0001</uniqueid>
  </actor>
  <actor>
    <name>演员乙</name>
    <role>角色B</role>
    <order>2</order>
    <type>Actor</type>
    <imdbid>nm0002</imdbid>
  </actor>
  <director>导演甲</director>
  <credits>编剧乙</credits>
</movie>`

func TestParseNFOSample(t *testing.T) {
	nfo, err := ParseNFO(strings.NewReader(sampleNFO))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if nfo.Title != "ABF-403 示例影片" || nfo.Num != "ABF-403" {
		t.Errorf("title/num = %q / %q", nfo.Title, nfo.Num)
	}
	if nfo.Rating != nil {
		t.Errorf("empty rating must stay nil, got %v", *nfo.Rating)
	}
	if nfo.Year != 2024 || nfo.Premiered != "2024-03-15" || nfo.RuntimeMinutes != 120 {
		t.Errorf("year/premiered/runtime = %d / %q / %d", nfo.Year, nfo.Premiered, nfo.RuntimeMinutes)
	}
	if len(nfo.Genres) != 2 || len(nfo.Tags) != 2 {
		t.Errorf("genres/tags = %v / %v", nfo.Genres, nfo.Tags)
	}
	if nfo.UniqueIDs["tmdb"] != "123456" || nfo.UniqueIDs["imdb"] != "tt9999999" {
		t.Errorf("unique ids = %v", nfo.UniqueIDs)
	}
	var actors, directors, writers int
	for _, p := range nfo.People {
		switch p.Type {
		case "Actor":
			actors++
		case "Director":
			directors++
			if len(p.ExternalIDs) != 0 {
				t.Errorf("director must not inherit external ids: %+v", p)
			}
		case "Writer":
			writers++
		}
	}
	if actors != 2 || directors != 1 || writers != 1 {
		t.Fatalf("people counts actors=%d directors=%d writers=%d", actors, directors, writers)
	}
	// Actor external IDs belong to the actor, never the movie.
	if len(nfo.UniqueIDs) != 2 {
		t.Errorf("actor external ids leaked into movie unique ids: %v", nfo.UniqueIDs)
	}
	for _, p := range nfo.People {
		if p.Name == "演员甲" {
			if p.ExternalIDs["imdb"] != "nm0001" || p.Role != "角色A" {
				t.Errorf("actor 甲 = %+v", p)
			}
		}
		if p.Name == "演员乙" {
			if p.ExternalIDs["imdb"] != "nm0002" {
				t.Errorf("actor 乙 = %+v", p)
			}
		}
	}
}

func TestParseNFOEmptyRatingAndNoNum(t *testing.T) {
	nfo, err := ParseNFO(strings.NewReader(`<movie><title>No Rating</title><rating>  </rating></movie>`))
	if err != nil {
		t.Fatal(err)
	}
	if nfo.Rating != nil {
		t.Errorf("rating = %v, want nil", *nfo.Rating)
	}
	if nfo.Num != "" || nfo.Title != "No Rating" {
		t.Errorf("nfo = %+v", nfo)
	}
}

func TestParseNFOBadXMLStillBestEffort(t *testing.T) {
	// Stray header text before <movie> is tolerated by the fallback decoder.
	doc := "some junk\n<movie><title>Recovered</title></movie>"
	nfo, err := ParseNFO(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("expected best-effort parse, got %v", err)
	}
	if nfo.Title != "Recovered" {
		t.Errorf("title = %q", nfo.Title)
	}
}

func TestParseNFORatingValue(t *testing.T) {
	nfo, err := ParseNFO(strings.NewReader(`<movie><rating>7.5</rating></movie>`))
	if err != nil {
		t.Fatal(err)
	}
	if nfo.Rating == nil || *nfo.Rating != 7.5 {
		t.Errorf("rating = %v", nfo.Rating)
	}
}
