package main

import (
	"fmt"
	"path/filepath"
)

type confirmRequest struct {
	Task Task
	Path string
	Size int64
}

func (a *app) overwriteTask(id string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.overwrite[id]
}

func (a *app) enqueueConfirm(t Task, path string, size int64) {
	a.mu.Lock()
	a.pendingConfirm = append(a.pendingConfirm, confirmRequest{Task: t, Path: path, Size: size})
	a.mu.Unlock()
	if a.ctx != nil {
		a.ctx.Post(func() { a.nextConfirm() })
	}
}

func (a *app) nextConfirm() {
	if a.confirmOpen.Peek() {
		return
	}
	a.mu.Lock()
	if len(a.pendingConfirm) == 0 {
		a.mu.Unlock()
		return
	}
	req := a.pendingConfirm[0]
	a.mu.Unlock()

	size := formatBytes(req.Size)
	if size == "" {
		size = "0 B"
	}
	a.confirmName.Set(filepath.Base(req.Path))
	a.confirmInfo.Set(fmt.Sprintf("%s\n已存在文件大小：%s", req.Path, size))
	a.confirmOpen.Set(true)
	if a.win != nil {
		a.win.Show()
		a.win.Focus()
	}
}

func (a *app) resolveConfirm(overwrite, cancel bool) {
	a.mu.Lock()
	if len(a.pendingConfirm) == 0 {
		a.mu.Unlock()
		return
	}
	req := a.pendingConfirm[0]
	a.pendingConfirm = a.pendingConfirm[1:]
	a.overwrite[req.Task.ID] = overwrite
	a.mu.Unlock()

	a.confirmHandled = true
	a.confirmOpen.Set(false)
	if cancel {
		a.updateTask(req.Task.ID, "已取消", "文件已存在，已取消")
		return
	}
	a.updateTask(req.Task.ID, "等待中", "")
	a.startTask(req.Task)
}

// dismissConfirm handles Escape or a click outside the dialog.
func (a *app) dismissConfirm() {
	a.mu.Lock()
	if len(a.pendingConfirm) == 0 {
		a.mu.Unlock()
		return
	}
	req := a.pendingConfirm[0]
	a.pendingConfirm = a.pendingConfirm[1:]
	a.mu.Unlock()
	a.updateTask(req.Task.ID, "已取消", "文件已存在，已取消")
}
