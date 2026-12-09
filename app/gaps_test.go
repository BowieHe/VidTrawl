package main

import (
	"os"
	"testing"
)

const gapSample = `{
  "streams": [{"r_frame_rate": "30/1"}],
  "packets": [
    {"pts_time": "0.000", "duration_time": "0.033"},
    {"pts_time": "125.900", "duration_time": "6.033"},
    {"pts_time": "131.933", "duration_time": "0.033"},
    {"pts_time": "796.300", "duration_time": "4.033"}
  ]
}`

func TestParseGaps(t *testing.T) {
	gaps, err := parseGaps([]byte(gapSample))
	if err != nil {
		t.Fatal(err)
	}
	if len(gaps) != 2 {
		t.Fatalf("gaps = %d, want 2", len(gaps))
	}
	if gaps[0].Start != 125.9 || gaps[0].Duration != 6.033 {
		t.Fatalf("first gap = %+v", gaps[0])
	}
	if totalGap(gaps) < 10.0 || totalGap(gaps) > 10.1 {
		t.Fatalf("total gap = %v", totalGap(gaps))
	}
	if got := formatGapSummary(gaps); got != "2:05 6.0s · 13:16 4.0s" {
		t.Fatalf("summary = %q", got)
	}
}

func TestParseRate(t *testing.T) {
	if got := parseRate("30000/1001"); got < 29.97 || got > 29.98 {
		t.Fatalf("rate = %v", got)
	}
	if got := parseRate("30/1"); got != 30 {
		t.Fatalf("rate = %v", got)
	}
}

// TestProbeGapsRealVideo checks a real file when VIDTRAWL_TEST_VIDEO is set.
func TestProbeGapsRealVideo(t *testing.T) {
	path := os.Getenv("VIDTRAWL_TEST_VIDEO")
	if path == "" {
		t.Skip("set VIDTRAWL_TEST_VIDEO to probe a file")
	}
	ffprobe := findFFprobe()
	if ffprobe == "" {
		t.Skip("ffprobe not installed")
	}
	gaps, err := probeGaps(ffprobe, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("gaps=%d total=%.1fs %s", len(gaps), totalGap(gaps), formatGapSummary(gaps))
}
