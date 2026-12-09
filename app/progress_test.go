package main

import (
	"math"
	"os"
	"testing"
)

const progressSample = "Vid 8210 Kbps     ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  116/167 69.46% 483.58MB/696.19MB3.36MBps00:00:53" +
	"Aud Default | und ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━167/167 100.00%13.98MB    -     00:00:00" +
	"Vid 8210 Kbps     ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━  117/167 70.06% 489.14MB/704.20MB5.56MBps00:00:51"

func TestProgressWriterCombinesTracks(t *testing.T) {
	w := newProgressWriter(nil)
	w.every = 0
	if _, err := w.Write([]byte(progressSample)); err != nil {
		t.Fatal(err)
	}
	u, ok := w.snapshot()
	if !ok {
		t.Fatal("no snapshot")
	}
	if u.SegDone != 117 || u.SegTotal != 167 {
		t.Fatalf("segments = %d/%d", u.SegDone, u.SegTotal)
	}
	if math.Abs(u.Progress-117.0/167.0) > 0.0001 {
		t.Fatalf("progress = %v", u.Progress)
	}
	wantDone := parseAmount("489.14", "M") + parseAmount("13.98", "M")
	wantTotal := parseAmount("704.20", "M") + parseAmount("13.98", "M")
	if u.BytesDone != wantDone || u.BytesTotal != wantTotal {
		t.Fatalf("bytes = %d/%d, want %d/%d", u.BytesDone, u.BytesTotal, wantDone, wantTotal)
	}
	if math.Abs(u.SpeedBPS-5.56*1024*1024) > 1 {
		t.Fatalf("speed = %v", u.SpeedBPS)
	}
	if u.ETA != "00:00:51" {
		t.Fatalf("eta = %q", u.ETA)
	}
}

func TestProgressWriterIgnoresPartialFrame(t *testing.T) {
	w := newProgressWriter(nil)
	w.every = 0
	w.Write([]byte("Vid 8210 Kbps     ━━━━━━━━━━  12"))
	if _, ok := w.snapshot(); ok {
		t.Fatal("partial frame produced a snapshot")
	}
}

func TestProgressWriterAudioOnly(t *testing.T) {
	w := newProgressWriter(nil)
	w.every = 0
	w.Write([]byte("Aud Default | und ━━━━━━━━━━ 50/100 50.00% 10.00MB/20.00MB1.00MBps00:01:00"))
	u, ok := w.snapshot()
	if !ok {
		t.Fatal("no snapshot")
	}
	if u.Progress != 0.5 || u.SegDone != 50 || u.SegTotal != 100 {
		t.Fatalf("unexpected snapshot: %+v", u)
	}
	if u.ETA != "00:01:00" {
		t.Fatalf("eta = %q", u.ETA)
	}
}

func TestProgressWriterFailureAndCorruption(t *testing.T) {
	w := newProgressWriter(nil)
	w.every = 0
	w.Write([]byte("18:57:05.953 ERROR : 分片数量校验不通过, 共167个,已下载165." +
		"18:57:07.594 WARN : [mpegts @ 0x1] Packet corrupt (stream = 0, dts = 11457688)." +
		"18:57:07.710 WARN : [mpegts @ 0x1] Packet corrupt (stream = 0, dts = 26235758)."))
	u, ok := w.snapshot()
	if !ok {
		t.Fatal("no snapshot")
	}
	if u.FailedTotal != 167 || u.FailedSegments != 2 {
		t.Fatalf("failed = %d/%d", u.FailedSegments, u.FailedTotal)
	}
	if u.CorruptPackets != 2 {
		t.Fatalf("corrupt = %d", u.CorruptPackets)
	}
}

// TestProgressWriterRealLog replays a captured engine log when
// VIDTRAWL_TEST_LOG points at one; it is skipped otherwise.
func TestProgressWriterRealLog(t *testing.T) {
	path := os.Getenv("VIDTRAWL_TEST_LOG")
	if path == "" {
		t.Skip("set VIDTRAWL_TEST_LOG to replay a log")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	w := newProgressWriter(nil)
	w.every = 0
	w.Write(b)
	u, ok := w.snapshot()
	if !ok {
		t.Fatal("no snapshot from the real log")
	}
	t.Logf("progress=%v segments=%d/%d bytes=%d/%d speed=%v eta=%s",
		u.Progress, u.SegDone, u.SegTotal, u.BytesDone, u.BytesTotal, u.SpeedBPS, u.ETA)
}
