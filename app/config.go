package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Config is the persisted user settings of VidTrawl.
type Config struct {
	// MergeToMP4 makes a finished download a single MP4 file: the engine
	// muxes audio and video, and leftover TS tracks are converted.
	MergeToMP4 bool `json:"merge_to_mp4"`
	// RepairAVSync fills video gaps left by missing segments with the last
	// frame, so the audio keeps playing and the picture resumes in sync.
	RepairAVSync bool `json:"repair_av_sync"`
	// AllowMissingSegments lets a track finish when some segments never
	// downloaded, instead of failing the whole task.
	AllowMissingSegments bool `json:"allow_missing_segments"`
	// DownloadDir is where finished files go; "~/Downloads" by default.
	DownloadDir string `json:"download_dir"`
	// MaxConcurrent is the number of downloads allowed to run at once.
	MaxConcurrent int `json:"max_concurrent"`
}

func defaultConfig() Config {
	return Config{
		MergeToMP4:           true,
		RepairAVSync:         true,
		AllowMissingSegments: false,
		DownloadDir:          "~/Downloads",
		MaxConcurrent:        2,
	}
}

var (
	downloadDirMu    sync.RWMutex
	downloadDirValue string
)

func setDownloadDir(d string) {
	downloadDirMu.Lock()
	downloadDirValue = strings.TrimSpace(d)
	downloadDirMu.Unlock()
}

func downloadDirSetting() string {
	downloadDirMu.RLock()
	defer downloadDirMu.RUnlock()
	return downloadDirValue
}

func expandHome(p string) string {
	p = strings.TrimSpace(p)
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		if p == "~" {
			return home
		}
		return filepath.Join(home, p[2:])
	}
	return p
}

// dataDir is where VidTrawl keeps files that are not downloads.
// VIDTRAWL_DATA_DIR overrides it, for tests.
func dataDir() string {
	if d := strings.TrimSpace(os.Getenv("VIDTRAWL_DATA_DIR")); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Library/Application Support/VidTrawl")
}

func configPath() string {
	return filepath.Join(dataDir(), "config.json")
}

// loadConfig reads the settings, falling back to the defaults when the
// file is missing or malformed.
func loadConfig() Config {
	cfg := defaultConfig()
	b, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return defaultConfig()
	}
	return cfg
}

// saveConfig writes the settings atomically, so a crash never leaves a
// half-written config behind.
func saveConfig(cfg Config) error {
	dir := dataDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, configPath())
}
