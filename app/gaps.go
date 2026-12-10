package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// videoGap is one stretch where the video track has no frames.
type videoGap struct {
	Start    float64
	Duration float64
}

type ffprobeGapOutput struct {
	Streams []struct {
		RFrameRate string `json:"r_frame_rate"`
	} `json:"streams"`
	Packets []struct {
		PTSTime      string `json:"pts_time"`
		DurationTime string `json:"duration_time"`
	} `json:"packets"`
}

func findFFprobe() string {
	if p := strings.TrimSpace(os.Getenv("VIDTRAWL_FFPROBE")); p != "" && isExec(p) {
		return p
	}
	if ff := findFFmpeg(); ff != "" {
		p := filepath.Join(filepath.Dir(ff), binaryName("ffprobe"))
		if isExec(p) {
			return p
		}
	}
	for _, p := range []string{
		"/opt/homebrew/bin/" + binaryName("ffprobe"),
		"/usr/local/bin/" + binaryName("ffprobe"),
		"/usr/bin/" + binaryName("ffprobe"),
	} {
		if isExec(p) {
			return p
		}
	}
	if p, err := exec.LookPath(binaryName("ffprobe")); err == nil {
		return p
	}
	return ""
}

// hasVideo reports whether the file has a video stream.
func hasVideo(ffprobe, path string) (bool, error) {
	cmd := exec.Command(ffprobe, "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=codec_type", "-of", "csv=p=0", path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return false, fmt.Errorf("ffprobe: %s", msg)
	}
	return strings.TrimSpace(string(out)) != "", nil
}

// probeGaps reads the video packet durations and returns the long ones:
// a missing segment shows up as a frame held for its whole duration.
func probeGaps(ffprobe, path string) ([]videoGap, error) {
	cmd := exec.Command(ffprobe, "-v", "error", "-select_streams", "v:0",
		"-show_entries", "stream=r_frame_rate:packet=pts_time,duration_time",
		"-of", "json", path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("ffprobe: %s", msg)
	}
	return parseGaps(out)
}

func parseGaps(data []byte) ([]videoGap, error) {
	var out ffprobeGapOutput
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if len(out.Streams) == 0 {
		return nil, fmt.Errorf("no video stream")
	}
	fps := parseRate(out.Streams[0].RFrameRate)
	if fps <= 0 {
		return nil, fmt.Errorf("unknown frame rate")
	}
	nominal := 1 / fps
	threshold := 1.0
	if nominal*5 > threshold {
		threshold = nominal * 5
	}
	var gaps []videoGap
	for _, p := range out.Packets {
		d, err := strconv.ParseFloat(p.DurationTime, 64)
		if err != nil || d <= threshold {
			continue
		}
		start, _ := strconv.ParseFloat(p.PTSTime, 64)
		gaps = append(gaps, videoGap{Start: start, Duration: d})
	}
	return gaps, nil
}

func parseRate(s string) float64 {
	parts := strings.SplitN(s, "/", 2)
	n, err := strconv.ParseFloat(parts[0], 64)
	if err != nil || n == 0 {
		return 0
	}
	if len(parts) == 1 {
		return n
	}
	d, err := strconv.ParseFloat(parts[1], 64)
	if err != nil || d == 0 {
		return 0
	}
	return n / d
}

func totalGap(gaps []videoGap) float64 {
	total := 0.0
	for _, g := range gaps {
		total += g.Duration
	}
	return total
}

func formatGapSummary(gaps []videoGap) string {
	parts := make([]string, 0, len(gaps))
	for _, g := range gaps {
		sec := int(g.Start)
		parts = append(parts, fmt.Sprintf("%d:%02d %.1fs", sec/60, sec%60, g.Duration))
	}
	return strings.Join(parts, " · ")
}
