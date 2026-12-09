package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	a := newApp()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	a.handleHealth(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"app":"VidTrawl"`) {
		t.Fatalf("body %s", rec.Body.String())
	}
}

func TestDownloadRejectsNonHTTP(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	a := newApp()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/download", strings.NewReader(`{"url":"file:///tmp/x.m3u8"}`))
	a.handleDownload(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
}
