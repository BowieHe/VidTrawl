package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRepairVideoFillsGaps(t *testing.T) {
	ffmpeg, ffprobe := findFFmpeg(), findFFprobe()
	if ffmpeg == "" || ffprobe == "" {
		t.Skip("ffmpeg or ffprobe not installed")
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
	dir := t.TempDir()
	in := filepath.Join(dir, "gap.mp4")
	cmd := exec.Command(creator, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=10:duration=4",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=5.5",
		"-vf", "setpts='if(gte(T,2),PTS+1.5/TB,PTS)'",
		"-c:v", "libx264", "-preset", "ultrafast", "-c:a", "aac", in)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("cannot make a gap clip: %v: %s", err, out)
	}
	gaps, err := probeGaps(ffprobe, in)
	if err != nil {
		t.Fatal(err)
	}
	if len(gaps) == 0 {
		t.Skip("this ffmpeg normalized the synthetic gap")
	}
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
