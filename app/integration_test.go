package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// makeHLS writes a small VOD playlist with TS segments to dir.
func makeHLS(t *testing.T, ffmpeg, dir string) {
	t.Helper()
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(ffmpeg,
		"-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=10",
		"-f", "lavfi", "-i", "sine=frequency=440",
		"-t", "3", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac",
		"-f", "hls", "-hls_time", "1", "-hls_playlist_type", "vod",
		"-hls_segment_filename", filepath.Join(src, "seg%03d.ts"),
		filepath.Join(src, "index.m3u8"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("cannot make a test HLS: %v: %s", err, out)
	}
}

func TestRunTaskMergesToMP4(t *testing.T) {
	engine, ffmpeg := findEngine(), findFFmpeg()
	if engine == "" || ffmpeg == "" {
		t.Skip("engine or ffmpeg not installed")
	}
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", dir)
	t.Setenv("VIDTRAWL_FFMPEG", ffmpeg)
	makeHLS(t, ffmpeg, dir)

	srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Join(dir, "src"))))
	defer srv.Close()

	a := newApp()
	if _, added := a.addTask(downloadRequest{URL: srv.URL + "/index.m3u8", Title: "Smoke Test"}); !added {
		t.Fatal("task not added")
	}

	deadline := time.Now().Add(90 * time.Second)
	for {
		a.mu.Lock()
		status, detail := a.list[0].Status, a.list[0].Detail
		a.mu.Unlock()
		if status == "完成" || status == "失败" {
			if status != "完成" {
				t.Fatalf("status = %q, detail = %q", status, detail)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out; status = %q, files: %s", status, strings.Join(dirEntries(t, dir), ", "))
		}
		time.Sleep(100 * time.Millisecond)
	}

	if _, err := os.Stat(filepath.Join(dir, "Smoke Test_t1.mp4")); err != nil {
		t.Fatalf("mp4 missing: %v (dir: %s)", err, strings.Join(dirEntries(t, dir), ", "))
	}
}

// TestFinalizeCombinesLeftoverTracks covers the fallback: tracks the engine
// left as TS become one MP4.
func TestFinalizeCombinesLeftoverTracks(t *testing.T) {
	ffmpeg := findFFmpeg()
	if ffmpeg == "" {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", dir)

	src := filepath.Join(dir, "src.ts")
	make := exec.Command(ffmpeg,
		"-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=10",
		"-f", "lavfi", "-i", "sine=frequency=440",
		"-t", "2", "-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac",
		"-f", "mpegts", src)
	if out, err := make.CombinedOutput(); err != nil {
		t.Skipf("cannot make a test TS: %v: %s", err, out)
	}
	video := filepath.Join(dir, "Local_t1.video.ts")
	audio := filepath.Join(dir, "Local_t1.audio.ts")
	split := exec.Command(ffmpeg,
		"-hide_banner", "-loglevel", "error", "-y", "-i", src,
		"-map", "0:v", "-c", "copy", video,
		"-map", "0:a", "-c", "copy", audio)
	if out, err := split.CombinedOutput(); err != nil {
		t.Skipf("cannot split the test TS: %v: %s", err, out)
	}
	os.Remove(src)

	a := newApp()
	ok, _, note := a.finalize(Task{ID: "t1"}, "Local_t1", ffmpeg, []string{video, audio})
	if !ok {
		t.Fatalf("finalize failed: %s", note)
	}
	if _, err := os.Stat(filepath.Join(dir, "Local_t1.mp4")); err != nil {
		t.Fatalf("mp4 missing: %v (dir: %s)", err, strings.Join(dirEntries(t, dir), ", "))
	}
	for _, p := range []string{video, audio} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("leftover %s was not removed", filepath.Base(p))
		}
	}
}

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
