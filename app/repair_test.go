package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// makeGapFixture writes a 5.5s clip with a 1.5s video gap at 2s.
func makeGapFixture(t *testing.T, dir, name string) string {
	t.Helper()
	if dir == "" {
		dir = t.TempDir()
	}
	// findFFmpeg may prefer an older static build that normalizes a
	// synthetic gap; use a current ffmpeg to write the fixture.
	creator := "/opt/homebrew/bin/ffmpeg"
	if !isExec(creator) {
		creator, _ = exec.LookPath("ffmpeg")
	}
	if creator == "" {
		t.Skip("no ffmpeg to create a fixture")
	}
	in := filepath.Join(dir, name)
	cmd := exec.Command(creator, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=10:duration=4",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=5.5",
		"-vf", "setpts='if(gte(T,2),PTS+1.5/TB,PTS)'",
		"-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac", in)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("cannot make a gap clip: %v: %s", err, out)
	}
	ffprobe := findFFprobe()
	if ffprobe == "" {
		t.Skip("ffprobe not installed")
	}
	gaps, err := probeGaps(ffprobe, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(gaps) == 0 {
		t.Skip("this ffmpeg normalized the synthetic gap")
	}
	return in
}

func TestRepairVideoFillsGaps(t *testing.T) {
	ffmpeg, ffprobe := findFFmpeg(), findFFprobe()
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("ffmpeg or ffprobe not installed")
	}
	in := makeGapFixture(t, "", "gap.mp4")
	info, err := probeMedia(ffprobe, in)
	if err != nil {
		t.Fatal(err)
	}
	out, err := repairVideo(ffmpeg, in, info, nil, nil)
	if err != nil {
		t.Fatalf("repair: %v", err)
	}
	after, err := probeGaps(ffprobe, out)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 0 {
		t.Fatalf("gaps remain after repair: %+v", after)
	}
	repaired, err := probeMedia(ffprobe, out)
	if err != nil {
		t.Fatal(err)
	}
	if repaired.TotalSeconds < info.TotalSeconds-0.2 || repaired.TotalSeconds > info.TotalSeconds+0.2 {
		t.Fatalf("duration changed: before %v after %v", info.TotalSeconds, repaired.TotalSeconds)
	}
}

func TestRepairIfNeededSwitch(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("VIDTRAWL_DOWNLOADS_DIR", dir)
	t.Setenv("VIDTRAWL_DATA_DIR", t.TempDir())
	in := makeGapFixture(t, dir, "Local_t1.mp4")
	ffprobe := findFFprobe()
	if ffprobe == "" {
		t.Skip("ffprobe not installed")
	}

	a := newApp()
	since := time.Now().Add(-time.Minute)
	notes := a.repairIfNeeded(Task{ID: "t1"}, "Local_t1", since, Config{
		MergeToMP4: true, RepairAVSync: false,
	}, 0, nil)
	if len(notes) == 0 || !strings.Contains(notes[0], "检测到 1 处缺失") {
		t.Fatalf("repair-off notes = %v", notes)
	}
	if gaps, _ := probeGaps(ffprobe, in); len(gaps) == 0 {
		t.Fatal("repair off should keep the gap")
	}

	notes = a.repairIfNeeded(Task{ID: "t1"}, "Local_t1", since, Config{
		MergeToMP4: true, RepairAVSync: true,
	}, 0, nil)
	if len(notes) == 0 || !strings.Contains(notes[len(notes)-1], "已修复 1 处缺失") {
		t.Fatalf("repair-on notes = %v", notes)
	}
	if gaps, _ := probeGaps(ffprobe, in); len(gaps) != 0 {
		t.Fatalf("gaps remain after repairIfNeeded: %+v", gaps)
	}
}
