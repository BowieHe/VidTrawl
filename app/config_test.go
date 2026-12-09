package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDefaultsWhenMissing(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	cfg := loadConfig()
	if !cfg.MergeToMP4 {
		t.Fatal("merge to MP4 should default to true")
	}
}

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DATA_DIR", dir)
	if err := saveConfig(Config{MergeToMP4: false}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatalf("config not written: %v", err)
	}
	if loadConfig().MergeToMP4 {
		t.Fatal("saved setting not loaded")
	}
}

func TestConfigMalformedFallsBack(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DATA_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !loadConfig().MergeToMP4 {
		t.Fatal("malformed config should fall back to defaults")
	}
}
