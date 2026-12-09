package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain keeps every test out of the user's real Application Support and
// Downloads folders; tests that need their own dirs still override these.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "vidtrawl-test-*")
	if err == nil {
		_ = os.Setenv("VIDTRAWL_DATA_DIR", filepath.Join(dir, "data"))
		_ = os.Setenv("VIDTRAWL_DOWNLOADS_DIR", filepath.Join(dir, "downloads"))
		_ = os.MkdirAll(filepath.Join(dir, "downloads"), 0o755)
	}
	code := m.Run()
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
	os.Exit(code)
}
