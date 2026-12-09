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
	if info.Mode().Perm()&0o111 == 0 {
		t.Fatal("not executable")
	}
}

func TestFFmpegDownloadURL(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS-only mapping")
	}
	u, err := ffmpegDownloadURL()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(u, "ffmpeg-darwin-") || !strings.HasSuffix(u, ".gz") {
		t.Fatalf("url = %q", u)
	}
}
