package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExistingFilePrompts(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", dir)
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())

	target := filepath.Join(dir, "Existing_t1.mp4")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newApp()
	task, added := a.addTask(downloadRequest{URL: "https://example.com/a.m3u8", Title: "Existing"})
	if !added {
		t.Fatal("task not added")
	}
	if task.Status != "等待确认" {
		t.Fatalf("status = %q", task.Status)
	}
	a.mu.Lock()
	pending := len(a.pendingConfirm)
	got := a.list[0].Status
	a.mu.Unlock()
	if pending != 1 || got != "等待确认" {
		t.Fatalf("pending = %d, status = %q", pending, got)
	}
	a.dismissConfirm()
	a.mu.Lock()
	got = a.list[0].Status
	a.mu.Unlock()
	if got != "已取消" {
		t.Fatalf("after dismiss status = %q", got)
	}
}
