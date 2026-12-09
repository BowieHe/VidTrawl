package main

import (
	"testing"
)

func TestRetryableReason(t *testing.T) {
	for _, s := range []string{
		"CDN 限流（429 Too Many Requests）",
		"分片请求被拒绝（416）",
		"首个分片下载失败，引擎异常退出",
		"视频轨缺失，只下载到了音频",
	} {
		if !retryableReason(s) {
			t.Errorf("%q should be retryable", s)
		}
	}
	if retryableReason("没有权限") {
		t.Fatal("unrelated failure should not retry")
	}
}

func TestScheduleRetry(t *testing.T) {
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", t.TempDir())
	a := newApp()
	a.list = []Task{{ID: "t1", Status: "失败", Detail: "CDN 限流"}}

	a.scheduleRetry("t1", "CDN 限流（429 Too Many Requests）")
	a.mu.Lock()
	status, retries := a.list[0].Status, a.list[0].Retries
	a.mu.Unlock()
	if status != "等待重试" || retries != 1 {
		t.Fatalf("status = %q retries = %d", status, retries)
	}
	a.stopRetry("t1")
	a.cancelTask("t1")
}
