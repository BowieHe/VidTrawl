package main

import (
	"strings"
	"testing"
)

func TestFormatBytes(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, ""},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
	}
	for _, c := range cases {
		if got := formatBytes(c.n); got != c.want {
			t.Errorf("formatBytes(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

func TestBarValue(t *testing.T) {
	if got := barValue(Task{Status: "下载中…"}); got != -1 {
		t.Fatalf("running without progress = %v, want -1", got)
	}
	if got := barValue(Task{Status: "下载中…", Progress: 0.5}); got != 0.5 {
		t.Fatalf("progress = %v", got)
	}
	if got := barValue(Task{Status: "完成"}); got != 0 {
		t.Fatalf("done without progress = %v", got)
	}
}

func TestStatusLine(t *testing.T) {
	if got := statusLine(Task{Status: "完成", ETA: "00:00:00", SpeedBPS: 123}); got != "完成" {
		t.Fatalf("done line = %q", got)
	}
	want := "下载中… · 1.0 MB/s · 剩余 00:01:00"
	if got := statusLine(Task{Status: "下载中…", SpeedBPS: 1024 * 1024, ETA: "00:01:00"}); got != want {
		t.Fatalf("running line = %q, want %q", got, want)
	}
}

func TestMainContentHeight(t *testing.T) {
	cases := []struct {
		n    int
		want int
	}{
		{0, 92},
		{1, 134},
		{5, 390},
		{6, 390},
	}
	for _, c := range cases {
		if got := mainContentHeight(c.n); got != c.want {
			t.Errorf("mainContentHeight(%d) = %d, want %d", c.n, got, c.want)
		}
	}
}

func TestTaskDetailSize(t *testing.T) {
	running := taskDetail(Task{Status: "下载中…", BytesDone: 100, BytesTotal: 200, SegDone: 1, SegTotal: 4})
	if !strings.Contains(running, "≈200 B") {
		t.Fatalf("running detail = %q", running)
	}
	done := taskDetail(Task{Status: "完成", OutputSize: 300, BytesDone: 100, BytesTotal: 200})
	if !strings.Contains(done, "300 B") || strings.Contains(done, "≈") {
		t.Fatalf("done detail = %q", done)
	}
}

func TestTaskDetail(t *testing.T) {
	got := taskDetail(Task{SegDone: 1, SegTotal: 4, BytesDone: 100, BytesTotal: 200, Detail: "x"})
	want := "1/4 · 100 B / 200 B · x"
	if got != want {
		t.Fatalf("detail = %q, want %q", got, want)
	}
}
