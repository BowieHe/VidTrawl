package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type persistedTask struct {
	ID       string  `json:"id"`
	URL      string  `json:"url"`
	Title    string  `json:"title"`
	Status   string  `json:"status"`
	Detail   string  `json:"detail,omitempty"`
	Progress float64 `json:"progress,omitempty"`

	SegDone    int   `json:"seg_done,omitempty"`
	SegTotal   int   `json:"seg_total,omitempty"`
	BytesDone  int64 `json:"bytes_done,omitempty"`
	BytesTotal int64 `json:"bytes_total,omitempty"`

	FailedSegments int `json:"failed_segments,omitempty"`
	FailedTotal    int `json:"failed_total,omitempty"`
	CorruptPackets int `json:"corrupt_packets,omitempty"`

	GapCount   int    `json:"gap_count,omitempty"`
	GapSummary string `json:"gap_summary,omitempty"`
	Repaired   bool   `json:"repaired,omitempty"`
	Retries    int    `json:"retries,omitempty"`

	LogPath    string `json:"log_path,omitempty"`
	Output     string `json:"output,omitempty"`
	OutputSize int64  `json:"output_size,omitempty"`
	CreatedAt  string `json:"created_at,omitempty"`
	FinishedAt string `json:"finished_at,omitempty"`

	Referer string `json:"referer,omitempty"`
	Origin  string `json:"origin,omitempty"`
	UA      string `json:"ua,omitempty"`
	Cookie  string `json:"cookie,omitempty"`
}

type persistedState struct {
	Seq   int             `json:"seq"`
	Tasks []persistedTask `json:"tasks"`
}

func tasksPath() string {
	return filepath.Join(dataDir(), "tasks.json")
}

func toPersisted(t Task, stripHeaders bool) persistedTask {
	p := persistedTask{
		ID: t.ID, URL: t.URL, Title: t.Title, Status: t.Status, Detail: t.Detail,
		Progress: t.Progress,
		SegDone:  t.SegDone, SegTotal: t.SegTotal,
		BytesDone: t.BytesDone, BytesTotal: t.BytesTotal,
		FailedSegments: t.FailedSegments, FailedTotal: t.FailedTotal, CorruptPackets: t.CorruptPackets,
		GapCount: t.GapCount, GapSummary: t.GapSummary, Repaired: t.Repaired, Retries: t.Retries,
		LogPath: t.LogPath, Output: t.Output, OutputSize: t.OutputSize,
		CreatedAt: t.CreatedAt, FinishedAt: t.FinishedAt,
	}
	if !stripHeaders {
		p.Referer, p.Origin, p.UA, p.Cookie = t.Referer, t.Origin, t.UA, t.Cookie
	}
	return p
}

func fromPersisted(p persistedTask) Task {
	return Task{
		ID: p.ID, URL: p.URL, Title: p.Title, Status: p.Status, Detail: p.Detail,
		Progress: p.Progress,
		SegDone:  p.SegDone, SegTotal: p.SegTotal,
		BytesDone: p.BytesDone, BytesTotal: p.BytesTotal,
		FailedSegments: p.FailedSegments, FailedTotal: p.FailedTotal, CorruptPackets: p.CorruptPackets,
		GapCount: p.GapCount, GapSummary: p.GapSummary, Repaired: p.Repaired, Retries: p.Retries,
		LogPath: p.LogPath, Output: p.Output, OutputSize: p.OutputSize,
		CreatedAt: p.CreatedAt, FinishedAt: p.FinishedAt,
		Referer: p.Referer, Origin: p.Origin, UA: p.UA, Cookie: p.Cookie,
	}
}

func unfinishedStatus(status string) bool {
	switch status {
	case "完成", "失败", "已取消", "已暂停":
		return false
	}
	return true
}

func loadTaskState() (list []Task, history []persistedTask, seq int) {
	b, err := os.ReadFile(tasksPath())
	if err != nil {
		return nil, nil, 0
	}
	var st persistedState
	if json.Unmarshal(b, &st) != nil {
		return nil, nil, 0
	}
	seq = st.Seq
	for _, p := range st.Tasks {
		if p.ID == "" {
			continue
		}
		if n, err := strconv.Atoi(strings.TrimPrefix(p.ID, "t")); err == nil && n > seq {
			seq = n
		}
		t := fromPersisted(p)
		switch p.Status {
		case "完成", "已取消":
			history = append(history, p)
		default:
			if unfinishedStatus(p.Status) {
				t.Status = "已中断"
				t.Detail = "应用重启，下载已中断，可重试"
			}
			list = append(list, t)
		}
	}
	return list, history, seq
}

func (a *app) saveTasks() {
	a.persistMu.Lock()
	defer a.persistMu.Unlock()

	a.mu.Lock()
	list := append([]Task(nil), a.list...)
	history := append([]persistedTask(nil), a.history...)
	seq := a.seq
	a.mu.Unlock()

	st := persistedState{Seq: seq}
	for _, t := range list {
		strip := t.Status == "完成" || t.Status == "已取消"
		st.Tasks = append(st.Tasks, toPersisted(t, strip))
	}
	st.Tasks = append(st.Tasks, history...)
	if len(st.Tasks) > 200 {
		st.Tasks = st.Tasks[:200]
	}

	dir := dataDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	f, err := os.CreateTemp(dir, "tasks-*.tmp")
	if err != nil {
		return
	}
	name := f.Name()
	defer os.Remove(name)
	_ = f.Chmod(0o600)
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(st); err != nil {
		f.Close()
		return
	}
	if err := f.Close(); err != nil {
		return
	}
	_ = replaceFile(name, tasksPath())
}

func (a *app) setOutputInfo(id, path string) {
	if path == "" {
		return
	}
	var size int64
	if info, err := os.Stat(path); err == nil {
		size = info.Size()
	}
	a.mu.Lock()
	for i := range a.list {
		if a.list[i].ID == id {
			a.list[i].Output = path
			a.list[i].OutputSize = size
			break
		}
	}
	a.mu.Unlock()
}

func nowStamp() string {
	return time.Now().Format(time.RFC3339)
}
