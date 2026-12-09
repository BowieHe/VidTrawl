package main

import (
	"fmt"
	"strings"
	"time"
)

// scheduleRetry retries transient failures after a short backoff, twice.
func (a *app) scheduleRetry(id, reason string) {
	if !retryableReason(reason) {
		return
	}
	var delay time.Duration
	a.mu.Lock()
	found := false
	for i := range a.list {
		if a.list[i].ID != id {
			continue
		}
		if a.list[i].Status != "失败" || a.list[i].Retries >= 2 {
			break
		}
		a.list[i].Retries++
		delay = 15 * time.Second
		if a.list[i].Retries == 2 {
			delay = 30 * time.Second
		}
		a.list[i].Status = "等待重试"
		a.list[i].Detail = fmt.Sprintf("%s；%d 秒后自动重试（%d/2）", reason, int(delay.Seconds()), a.list[i].Retries)
		found = true
		break
	}
	a.mu.Unlock()
	if !found {
		return
	}
	a.postTasks()
	a.saveTasks()

	timer := time.AfterFunc(delay, func() { a.scheduledRetry(id) })
	a.mu.Lock()
	if old := a.retryTimers[id]; old != nil {
		old.Stop()
	}
	a.retryTimers[id] = timer
	a.mu.Unlock()
}

func (a *app) scheduledRetry(id string) {
	a.mu.Lock()
	delete(a.retryTimers, id)
	ok := false
	for i := range a.list {
		if a.list[i].ID == id && a.list[i].Status == "等待重试" {
			ok = true
			break
		}
	}
	a.mu.Unlock()
	if ok {
		a.retryTask(id)
	}
}

func (a *app) stopRetry(id string) {
	a.mu.Lock()
	if t := a.retryTimers[id]; t != nil {
		t.Stop()
		delete(a.retryTimers, id)
	}
	a.mu.Unlock()
}

func retryableReason(s string) bool {
	for _, part := range []string{
		"429", "416", "首个分片", "速度过低", "个分片下载失败",
		"视频轨缺失", "没有生成输出文件", "引擎异常退出",
	} {
		if strings.Contains(s, part) {
			return true
		}
	}
	return false
}
