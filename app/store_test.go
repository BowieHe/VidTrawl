package main

import (
	"encoding/json"
	"os"
	"runtime"
	"testing"
)

func TestTaskStateRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DATA_DIR", dir)

	a := newApp()
	a.list = []Task{
		{ID: "t1", Title: "Failed", URL: "https://e/a", Status: "失败", Detail: "429", Cookie: "secret", CreatedAt: "now"},
		{ID: "t2", Title: "Done", URL: "https://e/b", Status: "完成", Cookie: "secret", CreatedAt: "now"},
		{ID: "t3", Title: "Running", URL: "https://e/c", Status: "下载中…", Cookie: "keep", CreatedAt: "now"},
		{ID: "t4", Title: "Old", URL: "https://e/d", Status: "完成", CreatedAt: "old"},
	}
	a.history = []persistedTask{{ID: "t0", Title: "History", URL: "https://e/old", Status: "完成"}}
	a.seq = 4
	a.saveTasks()

	info, err := os.Stat(tasksPath())
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}

	list, history, seq := loadTaskState()
	if seq != 4 {
		t.Fatalf("seq = %d", seq)
	}
	if len(list) != 2 {
		t.Fatalf("list = %+v", list)
	}
	if list[0].Status != "失败" || list[0].Cookie != "secret" {
		t.Fatalf("failed task not kept: %+v", list[0])
	}
	if list[1].Status != "已中断" || list[1].Cookie != "keep" {
		t.Fatalf("running task not interrupted: %+v", list[1])
	}
	if len(history) != 3 {
		t.Fatalf("history = %+v", history)
	}

	// Completed records must not keep request headers.
	for _, h := range history {
		if h.Cookie != "" || h.Referer != "" {
			t.Fatalf("completed record kept headers: %+v", h)
		}
	}

	b, _ := os.ReadFile(tasksPath())
	var st persistedState
	if err := json.Unmarshal(b, &st); err != nil {
		t.Fatal(err)
	}
	for _, p := range st.Tasks {
		if p.Status == "完成" && p.Cookie != "" {
			t.Fatalf("completed task kept cookie: %+v", p)
		}
	}
}
