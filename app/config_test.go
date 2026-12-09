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
	if !cfg.RepairAVSync {
		t.Fatal("repair A/V sync should default to true")
	}
	if cfg.AllowMissingSegments {
		t.Fatal("allow missing segments should default to false")
	}
	if cfg.DownloadDir != "~/Downloads" {
		t.Fatalf("download dir default = %q", cfg.DownloadDir)
	}
	if cfg.MaxConcurrent != 2 {
		t.Fatalf("max concurrent default = %d", cfg.MaxConcurrent)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DATA_DIR", dir)
	if err := saveConfig(Config{
		MergeToMP4:           false,
		RepairAVSync:         false,
		AllowMissingSegments: true,
		DownloadDir:          "/tmp/vidtrawl-dl",
		MaxConcurrent:        3,
	}); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); err != nil {
		t.Fatalf("config not written: %v", err)
	}
	got := loadConfig()
	if got.MergeToMP4 || got.RepairAVSync || !got.AllowMissingSegments {
		t.Fatalf("saved settings not loaded: %+v", got)
	}
	if got.DownloadDir != "/tmp/vidtrawl-dl" {
		t.Fatalf("download dir not loaded: %q", got.DownloadDir)
	}
	if got.MaxConcurrent != 3 {
		t.Fatalf("max concurrent not loaded: %d", got.MaxConcurrent)
	}
}

func TestConfigMalformedFallsBack(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DATA_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := loadConfig()
	if !got.MergeToMP4 || !got.RepairAVSync || got.AllowMissingSegments {
		t.Fatalf("malformed config should fall back to defaults: %+v", got)
	}
	if got.DownloadDir != "~/Downloads" {
		t.Fatalf("download dir default = %q", got.DownloadDir)
	}
	if got.MaxConcurrent != 2 {
		t.Fatalf("max concurrent default = %d", got.MaxConcurrent)
	}
}
