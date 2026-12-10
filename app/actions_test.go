package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func waitStatus(t *testing.T, a *app, id, want string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	last := ""
	for time.Now().Before(deadline) {
		a.mu.Lock()
		got := ""
		for _, task := range a.list {
			if task.ID == id {
				got = task.Status
				break
			}
		}
		a.mu.Unlock()
		last = got
		if got == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("task %s did not reach %q (last %q)", id, want, last)
}

func TestDeleteTask(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	a := newApp()
	a.list = []Task{{ID: "t1", Status: "失败"}, {ID: "t2", Status: "完成"}}
	a.queue = []string{"t1"}
	a.deleteTask("t1")
	a.mu.Lock()
	n := len(a.list)
	queued := len(a.queue)
	a.mu.Unlock()
	if n != 1 || queued != 0 || a.list[0].ID != "t2" {
		t.Fatalf("list=%d queue=%d", n, queued)
	}
}

func TestDeleteTaskRemovesFiles(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	a := newApp()
	title := "Demo"
	a.list = []Task{
		{ID: "t5", Title: title, Status: "失败"},
		{ID: "t6", Title: title, Status: "失败"},
	}
	save := safeSaveName(title, "t5")
	other := save + "0" // an ID that shares the t5 prefix, like t50

	dl := downloadsDir()
	if err := os.MkdirAll(dl, 0o755); err != nil {
		t.Fatal(err)
	}
	tmpTask := filepath.Join(tmpDir(), save)
	if err := os.MkdirAll(tmpTask, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpTask, "segment.ts"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(logDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(logDir(), "t5.log")
	if err := os.WriteFile(logPath, []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}

	partials := []string{
		save + ".ts",
		save + ".mp4",
		save + ".MUX.mp4",
		save + " (2).mp4",
	}
	for _, name := range partials {
		if err := os.WriteFile(filepath.Join(dl, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	keep := []string{
		filepath.Join(dl, other+".mp4"), // t50 must survive deleting t5
		filepath.Join(dl, safeSaveName(title, "t6")+".mp4"),
	}
	for _, path := range keep {
		if err := os.WriteFile(path, []byte("keep"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	a.deleteTask("t5")

	if _, err := os.Stat(tmpTask); !os.IsNotExist(err) {
		t.Fatalf("temp dir still exists: %v", err)
	}
	if _, err := os.Stat(logPath); !os.IsNotExist(err) {
		t.Fatalf("log still exists: %v", err)
	}
	for _, name := range partials {
		if _, err := os.Stat(filepath.Join(dl, name)); !os.IsNotExist(err) {
			t.Errorf("partial %s still exists: %v", name, err)
		}
	}
	for _, path := range keep {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("kept file %s was removed: %v", path, err)
		}
	}
}

func TestConcurrencyQueue(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake engine is a shell script")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "engine.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIDTRAWL_N_M3U8DL_RE", script)
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())

	a := newApp()
	for i := 1; i <= 4; i++ {
		a.addTask(downloadRequest{
			URL:   fmt.Sprintf("https://example.com/%d.m3u8", i),
			Title: fmt.Sprintf("Queue %d", i),
		})
	}
	waitStatus(t, a, "t1", "下载中…")
	waitStatus(t, a, "t2", "下载中…")
	waitStatus(t, a, "t3", "等待中")
	waitStatus(t, a, "t4", "等待中")

	a.cancelTask("t1")
	a.cancelTask("t2")
	a.cancelTask("t3")
	a.cancelTask("t4")
	a.killTasks()
}

func TestPauseRetryCancel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake engine is a shell script")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "engine.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIDTRAWL_N_M3U8DL_RE", script)
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())

	a := newApp()
	if _, added := a.addTask(downloadRequest{URL: "https://example.com/a.m3u8", Title: "Fake"}); !added {
		t.Fatal("task not added")
	}
	waitStatus(t, a, "t1", "下载中…")

	a.pauseTask("t1")
	waitStatus(t, a, "t1", "已暂停")
	if got := a.stopReason("t1"); got != "paused" {
		t.Fatalf("stop reason = %q", got)
	}

	a.retryTask("t1")
	waitStatus(t, a, "t1", "下载中…")

	a.cancelTask("t1")
	waitStatus(t, a, "t1", "已取消")
	if got := a.stopReason("t1"); got != "canceled" {
		t.Fatalf("stop reason = %q", got)
	}
	a.killTasks()
}
