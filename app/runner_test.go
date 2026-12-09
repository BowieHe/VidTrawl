package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSafeSaveName(t *testing.T) {
	cases := []struct {
		title string
		id    string
		want  string
	}{
		{"Demo Video", "t1", "Demo Video_t1"},
		{"a/b:c*d?e", "t2", "a_b_c_d_e_t2"},
		{"   ", "t3", "video_t3"},
		{"名称 很长的标题", "t4", "名称 很长的标题_t4"},
		{"trailing... ", "t5", "trailing_t5"},
	}
	for _, c := range cases {
		if got := safeSaveName(c.title, c.id); got != c.want {
			t.Errorf("safeSaveName(%q, %q) = %q, want %q", c.title, c.id, got, c.want)
		}
	}
	long := strings.Repeat("字", 100)
	if got := safeSaveName(long, "t9"); len([]rune(got)) > 84 {
		t.Errorf("name not truncated: %d runes", len([]rune(got)))
	}
}

func TestBuildArgsUsesSaveName(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	task := Task{ID: "t1", Title: "Demo", URL: "https://example.com/a.m3u8"}

	args := buildArgs(task, "Demo_t1", "/opt/homebrew/bin/ffmpeg", true)
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--save-name Demo_t1") {
		t.Fatalf("missing save name: %s", joined)
	}
	if !strings.Contains(joined, "--mux-after-done format=mp4") {
		t.Fatalf("missing mux option: %s", joined)
	}
	if !strings.Contains(joined, "--ffmpeg-binary-path /opt/homebrew/bin/ffmpeg") {
		t.Fatalf("missing ffmpeg path: %s", joined)
	}
}

func TestFreeOutputPathAvoidsExisting(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", dir)
	if err := os.WriteFile(filepath.Join(dir, "Demo_t1.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := freeOutputPath("Demo_t1")
	if filepath.Base(got) != "Demo_t1 (2).mp4" {
		t.Fatalf("got %q", got)
	}
}
