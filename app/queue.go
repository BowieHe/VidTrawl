package main

import "os"

// startTask runs a task now or queues it behind the active limit.
func (a *app) startTask(t Task) {
	_ = os.MkdirAll(downloadsDir(), 0o755)
	a.mu.Lock()
	limit := a.maxActive
	if limit < 1 {
		limit = 1
	}
	if a.active >= limit {
		a.queue = append(a.queue, t.ID)
		a.mu.Unlock()
		a.updateTask(t.ID, "等待中", "")
		return
	}
	a.active++
	a.mu.Unlock()

	a.updateTask(t.ID, "等待中", "")
	go func() {
		a.runTask(t, a.settings())
		a.finishTask()
	}()
}

// finishTask releases a slot and starts the next waiting task.
func (a *app) finishTask() {
	a.mu.Lock()
	if a.active > 0 {
		a.active--
	}
	limit := a.maxActive
	if limit < 1 {
		limit = 1
	}
	var next Task
	found := false
	for a.active < limit && len(a.queue) > 0 {
		id := a.queue[0]
		a.queue = a.queue[1:]
		for _, t := range a.list {
			if t.ID == id && t.Status == "等待中" {
				next, found = t, true
				break
			}
		}
		if found {
			break
		}
	}
	if found {
		a.active++
	}
	a.mu.Unlock()

	if found {
		go func() {
			a.runTask(next, a.settings())
			a.finishTask()
		}()
	}
}
