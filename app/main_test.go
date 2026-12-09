package main

import "testing"

func TestParseDeepLink(t *testing.T) {
	req, ok := parseDeepLink("vidtrawl://download?url=https%3A%2F%2Fexample.com%2Fa.m3u8&title=Demo")
	if !ok {
		t.Fatal("deep link not parsed")
	}
	if req.URL != "https://example.com/a.m3u8" || req.Title != "Demo" {
		t.Fatalf("unexpected request: %+v", req)
	}
	if _, ok := parseDeepLink("vidtrawl://open"); ok {
		t.Fatal("open link should not be a download")
	}
	if _, ok := parseDeepLink("https://example.com/a.m3u8"); ok {
		t.Fatal("http link should not be a deep link")
	}
}

func TestEqualTasks(t *testing.T) {
	a := []Task{{ID: "1", Status: "等待中"}}
	b := []Task{{ID: "1", Status: "等待中"}}
	if !equalTasks(a, b) {
		t.Fatal("equal tasks reported different")
	}
	b[0].Status = "完成"
	if equalTasks(a, b) {
		t.Fatal("different tasks reported equal")
	}
}
