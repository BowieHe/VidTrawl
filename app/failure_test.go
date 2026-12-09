package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOneLine(t *testing.T) {
	if got := oneLine("a\nb\r\nc", 10); got != "a b c" {
		t.Fatalf("oneLine = %q", got)
	}
	if got := oneLine(strings.Repeat("字", 20), 5); got != "字字字字字…" {
		t.Fatalf("truncate = %q", got)
	}
}

func TestFailureReasonRealLogs(t *testing.T) {
	dir := os.Getenv("VIDTRAWL_TEST_LOGS_DIR")
	if dir == "" {
		t.Skip("set VIDTRAWL_TEST_LOGS_DIR to inspect real logs")
	}
	for _, name := range []string{"t8.log", "t9.log", "t12.log", "t14.log", "t15.log"} {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err != nil {
			continue
		}
		t.Logf("%s: %s", name, failureReason(path, errors.New("exit status 1"), 0, 0))
	}
}

func TestFailureReason(t *testing.T) {
	if got := failureReason("", errors.New("signal: killed"), 0, 0); !strings.Contains(got, "终止") {
		t.Fatalf("exit reason = %q", got)
	}
	if got := failureReason("", nil, 2, 167); got != "2 个分片下载失败（共 167 个）" {
		t.Fatalf("count reason = %q", got)
	}
	for _, c := range []struct {
		log  string
		want string
	}{
		{"429 (Too Many Requests)", "限流"},
		{"416 (Range Not Satisfiable)", "416"},
		{"403 (Forbidden)", "403"},
		{"401 (Unauthorized)", "401"},
		{"404 (Not Found)", "404"},
		{"Unhandled exception: System.Exception: Download first segment failed!\n at X", "引擎异常退出"},
		{"Download speed too slow!", "速度过低"},
		{"no video stream", "视频轨缺失"},
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "t.log")
		if err := os.WriteFile(path, []byte(c.log), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := failureReason(path, nil, 0, 0); !strings.Contains(got, c.want) {
			t.Errorf("failureReason(%q) = %q, want contains %q", c.log, got, c.want)
		}
	}
}
