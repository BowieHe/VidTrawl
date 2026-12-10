package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

	args := buildArgs(task, "Demo_t1", "/opt/homebrew/bin/ffmpeg", Config{MergeToMP4: true})
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--save-name Demo_t1") {
		t.Fatalf("missing save name: %s", joined)
	}
	if !strings.Contains(joined, "--mux-after-done format=mp4") {
		t.Fatalf("missing mux option: %s", joined)
	}
	if !strings.Contains(joined, "--no-log") {
		t.Fatalf("missing --no-log: %s", joined)
	}
	if !strings.Contains(joined, "--ffmpeg-binary-path /opt/homebrew/bin/ffmpeg") {
		t.Fatalf("missing ffmpeg path: %s", joined)
	}
}

func TestBuildArgsAllowsMissing(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	task := Task{ID: "t1", URL: "https://example.com/a.m3u8"}

	on := strings.Join(buildArgs(task, "a_t1", "", Config{AllowMissingSegments: true}), " ")
	if !strings.Contains(on, "--check-segments-count false") {
		t.Fatalf("missing allow-missing option: %s", on)
	}
	off := strings.Join(buildArgs(task, "a_t1", "", Config{}), " ")
	if strings.Contains(off, "--check-segments-count") {
		t.Fatalf("allow-missing should be off: %s", off)
	}
}

func TestBuildArgsWithoutMerge(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	task := Task{ID: "t1", URL: "https://example.com/a.m3u8"}

	joined := strings.Join(buildArgs(task, "a_t1", "", Config{}), " ")
	if strings.Contains(joined, "--mux-after-done") {
		t.Fatalf("mux should be off: %s", joined)
	}
	if strings.Contains(joined, "--ffmpeg-binary-path") {
		t.Fatalf("no ffmpeg path should be passed: %s", joined)
	}
}

func TestLeftoverMedia(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", dir)
	since := time.Now()

	recent := []string{"Demo_t1.ts", "Demo_t1.eng.ts", "Demo_t1.eng.m4a", "Demo_t1.MUX.mp4", "Demo_t1.txt"}
	for _, name := range recent {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := filepath.Join(dir, "Demo_t1.old.ts")
	if err := os.WriteFile(old, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(old, since.Add(-time.Hour), since.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "Demo_t1.dir"), 0o755); err != nil {
		t.Fatal(err)
	}

	got := leftoverMedia("Demo_t1", since)
	var names []string
	for _, p := range got {
		names = append(names, filepath.Base(p))
	}
	want := []string{"Demo_t1.eng.m4a", "Demo_t1.eng.ts", "Demo_t1.ts"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("leftovers = %v, want %v", names, want)
	}
}

func TestTailFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.log")
	if err := os.WriteFile(path, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := tailFile(path, 4); got != "6789" {
		t.Fatalf("tail = %q", got)
	}
	if got := tailFile(filepath.Join(t.TempDir(), "missing"), 4); got != "" {
		t.Fatalf("missing tail = %q", got)
	}
}

func TestMuxMediaConvertsTS(t *testing.T) {
	ffmpeg := findFFmpeg()
	if ffmpeg == "" {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	ts := filepath.Join(dir, "in.ts")
	make := exec.Command(ffmpeg,
		"-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=10",
		"-f", "lavfi", "-i", "sine=frequency=440",
		"-t", "1", "-c:v", "libx264", "-c:a", "aac", "-f", "mpegts", ts)
	if err := make.Run(); err != nil {
		t.Skipf("cannot make a test TS: %v", err)
	}
	out := filepath.Join(dir, "out.mp4")
	if msg := muxMedia(ffmpeg, []string{ts}, out, nil); msg != "" {
		t.Fatalf("mux failed: %s", msg)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatalf("output missing: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("output is empty")
	}
}

func TestFinalizeLeavesEngineOutput(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", dir)
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	p := filepath.Join(dir, "Demo_t1.mp4")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	ok, did, note := a.finalize(Task{ID: "t1"}, "Demo_t1", "", []string{p})
	if !ok || did || note != "" {
		t.Fatalf("finalize(engine output) = ok=%v did=%v note=%q", ok, did, note)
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
