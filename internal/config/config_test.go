package config

import (
	"testing"
)

func TestParseDefaultsAreInBytes(t *testing.T) {
	cfg, err := Parse(nil, func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ImageCacheBytes != 256<<20 {
		t.Errorf("ImageCacheBytes = %d, want %d", cfg.ImageCacheBytes, 256<<20)
	}
	if cfg.MemLimitBytes != 256<<20 {
		t.Errorf("MemLimitBytes = %d, want %d", cfg.MemLimitBytes, 256<<20)
	}
	if cfg.ImageMaxDimension != 480 || cfg.DefaultLimit != 100 {
		t.Errorf("defaults = %+v", cfg)
	}
}

func TestParseEnvAndFlags(t *testing.T) {
	env := map[string]string{
		"EMBYNEXT_ADDR":           "127.0.0.1:9000",
		"EMBYNEXT_MEM_LIMIT_MB":   "128",
		"EMBYNEXT_IMAGE_CACHE_MB": "64",
		"EMBYNEXT_LIBRARIES":      "电影=/media/movies,动漫=/media/anime",
		"EMBYNEXT_SERVER_NAME":    "MyNAS",
	}
	getenv := func(k string) string { return env[k] }
	cfg, err := Parse(nil, getenv)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:9000" || cfg.ServerName != "MyNAS" {
		t.Errorf("env parse = %+v", cfg)
	}
	if cfg.MemLimitBytes != 128<<20 || cfg.ImageCacheBytes != 64<<20 {
		t.Errorf("byte conversions = mem %d cache %d", cfg.MemLimitBytes, cfg.ImageCacheBytes)
	}
	if len(cfg.Libraries) != 2 || cfg.Libraries[0].Name != "电影" || cfg.Libraries[1].Name != "动漫" {
		t.Errorf("libraries = %+v", cfg.Libraries)
	}
	// Flag overrides env.
	cfg2, err := Parse([]string{"-addr", ":8097", "-image-cache-mb", "32", "-library", "Test=/tmp/lib"}, getenv)
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.Addr != ":8097" || cfg2.ImageCacheBytes != 32<<20 {
		t.Errorf("flag override = addr %s cache %d", cfg2.Addr, cfg2.ImageCacheBytes)
	}
	if len(cfg2.Libraries) != 1 || cfg2.Libraries[0].Name != "Test" {
		t.Errorf("flag libraries = %+v", cfg2.Libraries)
	}
}

func TestParseInvalidLibrary(t *testing.T) {
	if _, err := Parse([]string{"-library", "badformat"}, func(string) string { return "" }); err == nil {
		t.Errorf("expected error for invalid library flag")
	}
}
