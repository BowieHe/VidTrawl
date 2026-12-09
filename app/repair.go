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
	"sync"
	"syscall"
	"time"
)

type mediaInfo struct {
	FPS          float64
	VideoSeconds float64
	TotalSeconds float64
	VideoBitrate int64
}

func probeMedia(ffprobe, path string) (mediaInfo, error) {
	cmd := exec.Command(ffprobe, "-v", "error", "-show_entries",
		"stream=codec_type,r_frame_rate,duration,bit_rate:format=duration",
		"-of", "json", path)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return mediaInfo{}, fmt.Errorf("ffprobe: %s", msg)
	}
	var data struct {
		Streams []struct {
			CodecType  string `json:"codec_type"`
			RFrameRate string `json:"r_frame_rate"`
			Duration   string `json:"duration"`
			BitRate    string `json:"bit_rate"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &data); err != nil {
		return mediaInfo{}, err
	}
	info := mediaInfo{}
	info.TotalSeconds, _ = strconv.ParseFloat(data.Format.Duration, 64)
	for _, s := range data.Streams {
		d, _ := strconv.ParseFloat(s.Duration, 64)
		if d > info.TotalSeconds {
			info.TotalSeconds = d
		}
		if s.CodecType != "video" {
			continue
		}
		info.FPS = parseRate(s.RFrameRate)
		info.VideoSeconds = d
		info.VideoBitrate, _ = strconv.ParseInt(s.BitRate, 10, 64)
	}
	if info.FPS <= 0 {
		return mediaInfo{}, fmt.Errorf("unknown video frame rate")
	}
	return info, nil
}

// ffmpegProgressWriter turns `ffmpeg -progress pipe:1` blocks into a
// throttled fraction + speed callback.
type ffmpegProgressWriter struct {
	mu       sync.Mutex
	buf      []byte
	total    float64
	pending  float64
	speed    string
	last     time.Time
	onUpdate func(float64, string)
}

func (w *ffmpegProgressWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			break
		}
		w.line(strings.TrimSpace(string(w.buf[:i])))
		w.buf = w.buf[i+1:]
	}
	return len(p), nil
}

func (w *ffmpegProgressWriter) line(line string) {
	switch {
	case strings.HasPrefix(line, "out_time_us="):
		us, err := strconv.ParseFloat(strings.TrimPrefix(line, "out_time_us="), 64)
		if err == nil {
			w.pending = us / 1e6
		}
	case strings.HasPrefix(line, "speed="):
		w.speed = strings.TrimPrefix(line, "speed=")
	case line == "progress=continue" || line == "progress=end":
		if w.onUpdate == nil {
			return
		}
		frac := 0.0
		if w.total > 0 {
			frac = w.pending / w.total
		}
		if frac > 1 {
			frac = 1
		}
		if frac < 0 {
			frac = 0
		}
		if line == "progress=end" || time.Since(w.last) >= 500*time.Millisecond {
			w.last = time.Now()
			w.onUpdate(frac, w.speed)
		}
	}
}

// repairVideo fills the gaps with the last frame by re-encoding the video
// to a constant frame rate. Audio and subtitles are copied.
func repairVideo(ffmpeg, path string, info mediaInfo, onStart func(*exec.Cmd), onUpdate func(float64, string)) (string, error) {
	out := strings.TrimSuffix(path, filepath.Ext(path)) + ".repair.mp4"
	filter := fmt.Sprintf("fps=%.3f", info.FPS)
	if trail := info.TotalSeconds - info.VideoSeconds; trail > 0.05 {
		filter += fmt.Sprintf(",tpad=stop_mode=clone:stop_duration=%.3f", trail)
	}
	args := []string{
		"-hide_banner", "-nostdin", "-y",
		"-i", path,
		"-map", "0", "-c", "copy",
		"-vf", filter,
		"-c:v", "libx264", "-preset", "ultrafast", "-crf", "18",
	}
	if info.VideoBitrate > 0 {
		capK := info.VideoBitrate * 105 / 100 / 1000
		if capK >= 1000 {
			args = append(args, "-maxrate", fmt.Sprintf("%dk", capK),
				"-bufsize", fmt.Sprintf("%dk", capK*2))
		}
	}
	if info.TotalSeconds > 0 {
		args = append(args, "-t", fmt.Sprintf("%.3f", info.TotalSeconds))
	}
	args = append(args, "-movflags", "+faststart", "-progress", "pipe:1", "-nostats", out)

	cmd := exec.Command(ffmpeg, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	progress := &ffmpegProgressWriter{total: info.TotalSeconds, onUpdate: onUpdate}
	cmd.Stdout = progress
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		_ = os.Remove(out)
		return "", fmt.Errorf("%s", err)
	}
	if onStart != nil {
		onStart(cmd)
	}
	if err := cmd.Wait(); err != nil {
		_ = os.Remove(out)
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("%s", msg)
	}
	return out, nil
}

// recentMP4 finds this task's final MP4, including the "(2)" name used when
// the target already existed.
func recentMP4(saveName string, since time.Time) string {
	dir := downloadsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	best := ""
	var bestTime time.Time
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".mp4") || strings.Contains(name, ".MUX") {
			continue
		}
		if name != saveName+".mp4" && !strings.HasPrefix(name, saveName+" (") {
			continue
		}
		info, err := e.Info()
		if err != nil || info.ModTime().Before(since.Add(-2*time.Second)) {
			continue
		}
		if info.ModTime().After(bestTime) {
			best, bestTime = filepath.Join(dir, name), info.ModTime()
		}
	}
	return best
}

func (a *app) setGaps(id string, gaps []videoGap) {
	a.mu.Lock()
	for i := range a.list {
		if a.list[i].ID == id {
			a.list[i].GapCount = len(gaps)
			a.list[i].GapSummary = formatGapSummary(gaps)
			break
		}
	}
	a.mu.Unlock()
	a.postTasks()
}

func (a *app) updateRepair(id string, frac float64, speed string) {
	detail := fmt.Sprintf("补帧 %d%%", int(frac*100+0.5))
	if speed != "" && speed != "N/A" {
		detail += " · " + speed
	}
	a.mu.Lock()
	for i := range a.list {
		if a.list[i].ID == id {
			if a.stopped[id] != "" || terminalStatus(a.list[i].Status) {
				break
			}
			a.list[i].Status = "修复中…"
			a.list[i].Progress = frac
			a.list[i].SpeedBPS = 0
			a.list[i].ETA = ""
			a.list[i].Detail = detail
			break
		}
	}
	a.mu.Unlock()
	a.postTasks()
}

func (a *app) markRepaired(id string) {
	a.mu.Lock()
	for i := range a.list {
		if a.list[i].ID == id {
			if a.stopped[id] != "" {
				break
			}
			a.list[i].Repaired = true
			a.list[i].Progress = 1
			break
		}
	}
	a.mu.Unlock()
	a.postTasks()
}

// repairIfNeeded detects video gaps and, when the switch is on, fills them
// with repeated frames. It returns the task detail notes.
func (a *app) repairIfNeeded(t Task, saveName string, started time.Time, cfg Config, gen int, notes []string) []string {
	if !a.currentRun(t.ID, gen) {
		return notes
	}
	if !cfg.MergeToMP4 {
		return notes
	}
	final := recentMP4(saveName, started)
	if final == "" {
		return notes
	}
	ffprobe := findFFprobe()
	if ffprobe == "" {
		if cfg.RepairAVSync {
			notes = append(notes, "未找到 ffprobe，跳过音画检测")
		}
		return notes
	}
	gaps, err := probeGaps(ffprobe, final)
	if err != nil {
		notes = append(notes, "音画检测失败："+err.Error())
		return notes
	}
	if len(gaps) == 0 {
		return notes
	}
	if !a.currentRun(t.ID, gen) || a.stopReason(t.ID) != "" {
		return notes
	}
	a.setGaps(t.ID, gaps)
	if !cfg.RepairAVSync {
		notes = append(notes, fmt.Sprintf("检测到 %d 处缺失（%s），画面会定格", len(gaps), formatGapSummary(gaps)))
		return notes
	}
	info, err := probeMedia(ffprobe, final)
	if err != nil {
		notes = append(notes, "修复跳过："+err.Error())
		return notes
	}
	ffmpeg := findFFmpeg()
	if ffmpeg == "" {
		notes = append(notes, "未找到 ffmpeg，无法补帧")
		return notes
	}
	if !a.currentRun(t.ID, gen) || a.stopReason(t.ID) != "" {
		return notes
	}
	a.updateTask(t.ID, "修复中…", fmt.Sprintf("检测到 %d 处缺失（%s），正在补帧…", len(gaps), formatGapSummary(gaps)))
	var repairCmd *exec.Cmd
	onStart := func(c *exec.Cmd) {
		repairCmd = c
		a.mu.Lock()
		a.cmds[t.ID] = c
		stopped := a.stopped[t.ID] != ""
		a.mu.Unlock()
		if stopped {
			_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
		}
	}
	out, err := repairVideo(ffmpeg, final, info, onStart, func(frac float64, speed string) {
		if a.currentRun(t.ID, gen) {
			a.updateRepair(t.ID, frac, speed)
		}
	})
	a.mu.Lock()
	if repairCmd != nil && a.cmds[t.ID] == repairCmd {
		delete(a.cmds, t.ID)
	}
	a.mu.Unlock()
	if !a.currentRun(t.ID, gen) || a.stopReason(t.ID) != "" {
		if out != "" {
			_ = os.Remove(out)
		}
		return notes
	}
	if err != nil {
		a.updateRepair(t.ID, 1, "")
		notes = append(notes, "补帧失败："+err.Error()+"（保留原文件）")
		return notes
	}
	if !a.currentRun(t.ID, gen) || a.stopReason(t.ID) != "" {
		_ = os.Remove(out)
		return notes
	}
	if err := os.Rename(out, final); err != nil {
		_ = os.Remove(out)
		notes = append(notes, "补帧完成但替换失败："+err.Error())
		return notes
	}
	a.markRepaired(t.ID)
	notes = append(notes, fmt.Sprintf("已修复 %d 处缺失（%s）", len(gaps), formatGapSummary(gaps)))
	return notes
}
