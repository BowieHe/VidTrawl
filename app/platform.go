package main

import (
	"os"
	"path/filepath"
	"runtime"
)

// appDataDir is where VidTrawl keeps settings, logs and temporary files:
// Application Support on macOS, %AppData% on Windows and $XDG_CONFIG_HOME
// (or ~/.config) on Linux.
func appDataDir() string {
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", "VidTrawl")
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "VidTrawl")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "VidTrawl")
}

// binaryName adds the Windows extension to a bundled program name.
func binaryName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// replaceFile moves src over dst. Windows cannot rename over a file that
// exists, so remove the destination there first.
func replaceFile(src, dst string) error {
	if runtime.GOOS == "windows" {
		_ = os.Remove(dst)
	}
	return os.Rename(src, dst)
}
