package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/egoist/mygo/ui"
)

// toast reports a short result when a window context exists. Outside one
// (tests, background work) it does nothing.
func toast(text string) {
	defer func() { _ = recover() }()
	if c := ui.Current(); c != nil {
		c.Toast(text)
	}
}

func (a *app) copyLink(t Task) {
	if t.URL == "" {
		return
	}
	if c := ui.Current(); c != nil {
		c.Clipboard().SetText(t.URL)
		toast("链接已复制")
	}
}

func runningStatus(status string) bool {
	switch status {
	case "等待中", "解析中…", "下载中…", "合并中…", "混流中…", "转换中…", "修复中…":
		return true
	}
	return false
}

func terminalStatus(status string) bool {
	switch status {
	case "完成", "失败", "已取消", "已暂停":
		return true
	}
	return false
}

func (a *app) stopReason(id string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.stopped[id]
}

func (a *app) beginRun(id string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.runs[id]++
	return a.runs[id]
}

func (a *app) currentRun(id string, gen int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.runs[id] == gen
}

func (a *app) pauseTask(id string) {
	a.stopTask(id, "已暂停", "paused")
}

func (a *app) cancelTask(id string) {
	a.stopTask(id, "已取消", "canceled")
}

// deleteTask stops the task, removes its record and deletes anything it
// already wrote: the engine's temp directory, partial tracks in Downloads,
// a half-written MP4 and the engine log.
func (a *app) deleteTask(id string) {
	a.stopRetry(id)
	a.mu.Lock()
	var c *exec.Cmd
	var title string
	for i := range a.list {
		if a.list[i].ID == id {
			c = a.cmds[id]
			title = a.list[i].Title
			a.list = append(a.list[:i], a.list[i+1:]...)
			break
		}
	}
	a.stopped[id] = "deleted"
	a.runs[id]++
	delete(a.cmds, id)
	delete(a.overwrite, id)
	q := a.queue[:0]
	for _, qid := range a.queue {
		if qid != id {
			q = append(q, qid)
		}
	}
	a.queue = q
	history := a.history[:0]
	for _, h := range a.history {
		if h.ID != id {
			history = append(history, h)
		}
	}
	a.history = history
	a.mu.Unlock()
	a.postTasks()
	a.saveTasks()
	if c != nil && c.Process != nil {
		_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	}
	if title != "" {
		removeTaskArtifacts(title, id)
	}
	toast("已删除任务和文件")
}

// isTaskArtifact reports whether name is an output this task wrote. The save
// name is unique per task (title + task ID), so a sibling task's files never
// match, including IDs such as t5 and t50.
func isTaskArtifact(name, saveName string) bool {
	if !strings.HasPrefix(name, saveName) {
		return false
	}
	rest := strings.TrimPrefix(name, saveName)
	if rest == "" {
		return true
	}
	if rest[0] != '.' && !strings.HasPrefix(rest, " (") {
		return false
	}
	switch strings.ToLower(filepath.Ext(rest)) {
	case ".mp4", ".m4a", ".aac", ".ts", ".mkv", ".mov":
		return true
	}
	return false
}

// removeTaskArtifacts deletes the task's temp directory, partial media in
// Downloads and its log. It is safe to call more than once.
func removeTaskArtifacts(title, id string) {
	saveName := safeSaveName(title, id)
	_ = os.RemoveAll(filepath.Join(tmpDir(), saveName))

	dir := downloadsDir()
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !isTaskArtifact(e.Name(), saveName) {
				continue
			}
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	_ = os.Remove(filepath.Join(logDir(), id+".log"))
}

func (a *app) stopTask(id, status, reason string) {
	a.stopRetry(id)
	a.mu.Lock()
	var c = a.cmds[id]
	for i := range a.list {
		if a.list[i].ID == id {
			a.list[i].Status = status
			a.list[i].Detail = ""
			break
		}
	}
	a.stopped[id] = reason
	if status == "已取消" {
		for i := range a.list {
			if a.list[i].ID == id {
				a.list[i].FinishedAt = nowStamp()
				break
			}
		}
	}
	a.mu.Unlock()
	a.postTasks()
	a.saveTasks()
	if c != nil && c.Process != nil {
		_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	}
}

// retryTask runs a paused, canceled or failed task again with the same
// save name, so the engine skips segments it already downloaded.
func (a *app) retryTask(id string) {
	a.stopRetry(id)
	a.mu.Lock()
	var t Task
	found := false
	for i := range a.list {
		if a.list[i].ID != id {
			continue
		}
		if runningStatus(a.list[i].Status) {
			a.mu.Unlock()
			return
		}
		t = a.list[i]
		a.list[i] = Task{
			ID:        t.ID,
			URL:       t.URL,
			Title:     t.Title,
			Status:    "等待中",
			CreatedAt: nowStamp(),
			Retries:   t.Retries,
			Referer:   t.Referer,
			Origin:    t.Origin,
			UA:        t.UA,
			Cookie:    t.Cookie,
		}
		found = true
		break
	}
	delete(a.stopped, id)
	a.runs[id]++
	a.mu.Unlock()
	if !found {
		return
	}
	a.postTasks()
	a.saveTasks()
	a.startTask(t)
}
