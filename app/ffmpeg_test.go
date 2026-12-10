package main

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestDownloadGzipTo(t *testing.T) {
	payload := []byte("hello ffmpeg")
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "bin", "ffmpeg")
	if err := downloadGzipTo(srv.Client(), srv.URL, dest, nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("content = %q", got)
	}
	info, _ := os.Stat(dest)
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		t.Fatal("not executable")
	}
}

func TestFFmpegDownloadURL(t *testing.T) {
	names := map[string]string{
		"darwin/arm64":  "ffmpeg-darwin-arm64.gz",
		"darwin/amd64":  "ffmpeg-darwin-x64.gz",
		"linux/arm64":   "ffmpeg-linux-arm64.gz",
		"linux/amd64":   "ffmpeg-linux-x64.gz",
		"windows/amd64": "ffmpeg-win32-x64.gz",
	}
	name, ok := names[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		t.Skip("no static ffmpeg build for this platform")
	}
	u, err := ffmpegDownloadURL()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(u, "/"+name) {
		t.Fatalf("ffmpeg url = %q, want suffix %q", u, name)
	}
	probe, err := ffprobeDownloadURL()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(probe, "/"+strings.Replace(name, "ffmpeg", "ffprobe", 1)) {
		t.Fatalf("ffprobe url = %q", probe)
	}
}
