package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
)

func isExec(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true // Windows does not use the Unix execute bits.
	}
	return info.Mode()&0111 != 0
}

func findEngine() string {
	if p := strings.TrimSpace(os.Getenv("VIDTRAWL_N_M3U8DL_RE")); p != "" && isExec(p) {
		return p
	}
	name := binaryName("N_m3u8DL-RE")
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "bin", name))
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(cwd, "bin", name))
	}
	if mygo.App.IsReady() {
		if dir, err := mygo.App.Path(mygo.PathResources); err == nil {
			candidates = append(candidates, filepath.Join(dir, "bin", name))
		}
	}
	for _, p := range candidates {
		if isExec(p) {
			return p
		}
	}
	if p, err := exec.LookPath(binaryName("N_m3u8DL-RE")); err == nil {
		return p
	}
	return ""
}

func findFFmpeg() string {
	if p := strings.TrimSpace(os.Getenv("VIDTRAWL_FFMPEG")); p != "" && isExec(p) {
		return p
	}
	if p := ffmpegInstallPath(); isExec(p) {
		return p
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, "Library/Application Support/m3u8-merge/node_modules/ffmpeg-static/ffmpeg"),
		"/opt/homebrew/bin/ffmpeg",
		"/usr/local/bin/ffmpeg",
		"/usr/bin/ffmpeg",
	}
	for _, p := range candidates {
		if isExec(p) {
			return p
		}
	}
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		return p
	}
	return ""
}

func downloadsDir() string {
	if d := strings.TrimSpace(os.Getenv("VIDTRAWL_DOWNLOADS_DIR")); d != "" {
		return d
	}
	if d := downloadDirSetting(); d != "" {
		return expandHome(d)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}

func tmpDir() string {
	dir := filepath.Join(dataDir(), "tmp")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func logDir() string {
	return filepath.Join(dataDir(), "logs")
}

// openTaskLog records engine output so a failure can be traced after the
// detail line is trimmed.
func openTaskLog(id string) (*os.File, string) {
	if err := os.MkdirAll(logDir(), 0o755); err != nil {
		return nil, ""
	}
	path := filepath.Join(logDir(), id+".log")
	f, err := os.Create(path)
	if err != nil {
		return nil, ""
	}
	return f, path
}

func tailFile(path string, n int) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	if len(b) > n {
		b = b[len(b)-n:]
	}
	return strings.TrimSpace(string(b))
}

// safeSaveName turns a page title into a file name the engine can use,
// and adds the task ID so concurrent downloads never share a prefix.
func safeSaveName(title, id string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(title) {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			b.WriteRune('_')
		default:
			if r < 0x20 || r == 0x7f {
				b.WriteRune('_')
			} else {
				b.WriteRune(r)
			}
		}
	}
	name := strings.Join(strings.Fields(b.String()), " ")
	name = strings.Trim(name, " ._")
	if name == "" {
		name = "video"
	}
	if r := []rune(name); len(r) > 80 {
		name = strings.Trim(string(r[:80]), " ._")
	}
	return name + "_" + id
}

// freeOutputPath returns a path in Downloads that no file uses yet, so a
// muxed download never overwrites an earlier one.
func freeOutputPath(saveName string) string {
	dir := downloadsDir()
	p := filepath.Join(dir, saveName+".mp4")
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	for i := 2; i < 1000; i++ {
		q := filepath.Join(dir, fmt.Sprintf("%s (%d).mp4", saveName, i))
		if _, err := os.Stat(q); os.IsNotExist(err) {
			return q
		}
	}
	return p
}

func outputPathFor(saveName string, overwrite bool) string {
	if overwrite {
		return filepath.Join(downloadsDir(), saveName+".mp4")
	}
	return freeOutputPath(saveName)
}

// renameMuxOutput turns the engine's "<name>.MUX.mp4" into "<name>.mp4",
// replacing the old target when the user chose overwrite.
func (a *app) renameMuxOutput(t Task, saveName string) {
	src := filepath.Join(downloadsDir(), saveName+".MUX.mp4")
	if _, err := os.Stat(src); err != nil {
		return
	}
	_ = replaceFile(src, outputPathFor(saveName, a.overwriteTask(t.ID)))
}

func buildArgs(t Task, saveName, ffmpeg string, cfg Config) []string {
	args := []string{
		t.URL,
		"--save-dir", downloadsDir(),
		"--tmp-dir", tmpDir(),
		"--save-name", saveName,
		"--auto-select",
		"--no-log",
		"--concurrent-download",
		"--download-retry-count", "20",
		"--use-system-proxy",
	}
	if cfg.MergeToMP4 {
		args = append(args, "--mux-after-done", "format=mp4")
	}
	if cfg.AllowMissingSegments {
		args = append(args, "--check-segments-count", "false")
	}
	if ffmpeg != "" {
		args = append(args, "--ffmpeg-binary-path", ffmpeg)
	}
	addHeader := func(name, value string) {
		if strings.TrimSpace(value) != "" {
			args = append(args, "-H", name+": "+value)
		}
	}
	addHeader("Referer", t.Referer)
	addHeader("Origin", t.Origin)
	addHeader("User-Agent", t.UA)
	addHeader("Cookie", t.Cookie)
	return args
}

// leftoverMedia lists the files this task left in Downloads: TS tracks, or
// separate MP4/M4A/AAC tracks when a mux failed. The save name is unique per
// task, and the modification time keeps older downloads of the same title out.
func leftoverMedia(saveName string, since time.Time) []string {
	dir := downloadsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".MUX.mp4") {
			continue
		}
		if name != saveName && !strings.HasPrefix(name, saveName+".") {
			continue
		}
		switch strings.ToLower(filepath.Ext(name)) {
		case ".ts", ".mp4", ".m4a", ".aac":
		default:
			continue
		}
		info, err := e.Info()
		if err != nil || info.ModTime().Before(since.Add(-2*time.Second)) {
			continue
		}
		out = append(out, filepath.Join(dir, name))
	}
	sort.Strings(out)
	return out
}

// muxMedia copies the given tracks into one MP4, without re-encoding.
func muxMedia(ffmpeg string, inputs []string, out string, onStart func(*exec.Cmd)) string {
	args := []string{"-hide_banner", "-loglevel", "error", "-nostdin", "-y"}
	for _, in := range inputs {
		args = append(args, "-i", in)
	}
	for i := range inputs {
		args = append(args, "-map", strconv.Itoa(i))
	}
	args = append(args, "-c", "copy", "-movflags", "+faststart", out)

	cmd := exec.Command(ffmpeg, args...)
	configureProcess(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		_ = os.Remove(out)
		return err.Error()
	}
	if onStart != nil {
		onStart(cmd)
	}
	if err := cmd.Wait(); err != nil {
		_ = os.Remove(out)
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 300 {
			msg = msg[len(msg)-300:]
		}
		if msg == "" {
			msg = err.Error()
		}
		return msg
	}
	return ""
}

// finalize turns this task's leftover tracks into a single MP4. It reports
// whether the result is a finished MP4, whether it did any work, and a note
// for the task detail.
func (a *app) finalize(t Task, saveName, ffmpeg string, leftovers []string) (ok, did bool, note string) {
	overwrite := a.overwriteTask(t.ID)
	dir := downloadsDir()
	final := filepath.Join(dir, saveName+".mp4")
	if len(leftovers) == 1 && strings.EqualFold(filepath.Ext(leftovers[0]), ".mp4") {
		if leftovers[0] == final {
			// The engine already produced the final file; leave it alone.
			return true, false, ""
		}
		if err := replaceFile(leftovers[0], outputPathFor(saveName, overwrite)); err != nil {
			return false, false, err.Error()
		}
		return true, true, ""
	}
	if ffmpeg == "" {
		return false, false, "未找到 ffmpeg，已保留分轨文件"
	}
	a.updateTask(t.ID, "转换中…", "")
	var muxCmd *exec.Cmd
	onStart := func(c *exec.Cmd) {
		muxCmd = c
		a.mu.Lock()
		a.cmds[t.ID] = c
		stopped := a.stopped[t.ID] != ""
		a.mu.Unlock()
		if stopped {
			killCommand(c)
		}
	}
	target := outputPathFor(saveName, overwrite)
	out := target
	if overwrite {
		out = target + ".new.mp4"
	}
	msg := muxMedia(ffmpeg, leftovers, out, onStart)
	a.mu.Lock()
	if muxCmd != nil && a.cmds[t.ID] == muxCmd {
		delete(a.cmds, t.ID)
	}
	a.mu.Unlock()
	if msg != "" {
		return false, false, msg
	}
	if overwrite {
		if err := replaceFile(out, target); err != nil {
			_ = os.Remove(out)
			return false, false, err.Error()
		}
	}
	for _, f := range leftovers {
		_ = os.Remove(f)
	}
	return true, true, ""
}

func (a *app) runTask(t Task, cfg Config) {
	gen := a.beginRun(t.ID)
	if a.stopReason(t.ID) != "" {
		return
	}
	engine := findEngine()
	if engine == "" {
		a.updateTask(t.ID, "失败", "未找到 N_m3u8DL-RE（放到 app/bin 或安装到 PATH）")
		return
	}

	ffmpeg := findFFmpeg()
	saveName := safeSaveName(t.Title, t.ID)
	args := buildArgs(t, saveName, ffmpeg, cfg)

	cmd := exec.Command(engine, args...)
	configureProcess(cmd)
	cmd.Env = os.Environ()
	if runtime.GOOS != "windows" {
		cmd.Env = append(cmd.Env, "PATH="+os.Getenv("PATH")+":/opt/homebrew/bin:/usr/local/bin")
	}
	var stderr bytes.Buffer
	progress := newProgressWriter(func(p progressUpdate) {
		if a.currentRun(t.ID, gen) {
			a.updateProgress(t.ID, p)
		}
	})
	logFile, logPath := openTaskLog(t.ID)
	if logFile != nil {
		defer logFile.Close()
		cmd.Stdout = io.MultiWriter(logFile, progress)
		cmd.Stderr = io.MultiWriter(logFile, &stderr)
	} else {
		cmd.Stdout = progress
		cmd.Stderr = &stderr
	}

	defer func() {
		a.mu.Lock()
		if a.cmds[t.ID] == cmd {
			delete(a.cmds, t.ID)
		}
		a.mu.Unlock()
	}()

	started := time.Now()
	a.updateTask(t.ID, "下载中…", "")
	if err := cmd.Start(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		if logPath != "" {
			msg += "（日志：" + logPath + "）"
		}
		a.updateTask(t.ID, "失败", msg)
		return
	}
	a.mu.Lock()
	a.cmds[t.ID] = cmd
	stopped := a.stopped[t.ID] != ""
	a.mu.Unlock()
	if stopped {
		killCommand(cmd)
	}
	err := cmd.Wait()
	if !a.currentRun(t.ID, gen) {
		return
	}
	if a.stopReason(t.ID) != "" {
		return
	}
	// Find the tracks before renaming the muxed file, so the muxed output
	// is not mistaken for a leftover.
	leftovers := leftoverMedia(saveName, started)
	if err == nil {
		a.renameMuxOutput(t, saveName)
	} else {
		_ = os.Remove(filepath.Join(downloadsDir(), saveName+".MUX.mp4"))
	}

	note := ""
	converted, didWork := false, false
	if cfg.MergeToMP4 && len(leftovers) > 0 {
		converted, didWork, note = a.finalize(t, saveName, ffmpeg, leftovers)
	}
	failed, failedTotal, corrupt := a.taskCounts(t.ID)
	if !a.currentRun(t.ID, gen) || a.stopReason(t.ID) != "" {
		return
	}

	fallback := err != nil && converted && didWork
	success := err == nil || fallback
	if !success {
		msg := ""
		if logPath == "" {
			msg = oneLine(strings.TrimSpace(stderr.String()), 120)
		}
		if msg == "" {
			msg = failureReason(logPath, err, failed, failedTotal)
		}
		if corrupt > 0 {
			msg += fmt.Sprintf("；检测到 %d 处损坏数据", corrupt)
		}
		if note != "" {
			msg += "；" + note
		}
		a.setLogPath(t.ID, logPath)
		a.updateTask(t.ID, "失败", msg)
		a.scheduleRetry(t.ID, msg)
		return
	}

	var notes []string
	if fallback {
		notes = append(notes, "已合并分轨为 MP4（引擎混流失败后兜底）")
	} else if converted && didWork {
		notes = append(notes, "已合并分轨为 MP4")
	}
	if failed > 0 {
		notes = append(notes, fmt.Sprintf("已跳过 %d 个缺失分片", failed))
	}
	if corrupt > 0 {
		notes = append(notes, fmt.Sprintf("检测到 %d 处损坏数据，画面可能卡顿/花屏", corrupt))
	}
	if note != "" {
		notes = append(notes, note)
	}
	if cfg.MergeToMP4 {
		final := recentMP4(saveName, started)
		if final == "" {
			a.setLogPath(t.ID, logPath)
			a.updateTask(t.ID, "失败", "没有生成输出文件")
			a.scheduleRetry(t.ID, "没有生成输出文件")
			return
		}
		a.setOutputInfo(t.ID, final)
		if ffprobe := findFFprobe(); ffprobe != "" {
			ok, verr := hasVideo(ffprobe, final)
			if verr == nil && !ok {
				a.setLogPath(t.ID, logPath)
				a.failNoVideo(t.ID)
				a.scheduleRetry(t.ID, "视频轨缺失，只下载到了音频")
				return
			}
		} else {
			notes = append(notes, "未找到 ffprobe，未校验视频轨")
		}
	}
	notes = a.repairIfNeeded(t, saveName, started, cfg, gen, notes)
	if !a.currentRun(t.ID, gen) {
		return
	}
	if a.stopReason(t.ID) != "" {
		return
	}
	if cfg.MergeToMP4 {
		if final := recentMP4(saveName, started); final != "" {
			a.setOutputInfo(t.ID, final)
		}
	}
	a.markDone(t.ID, strings.Join(notes, "；"))
}

func (a *app) killTasks() {
	a.mu.Lock()
	cmds := make([]*exec.Cmd, 0, len(a.cmds))
	for _, c := range a.cmds {
		cmds = append(cmds, c)
	}
	a.mu.Unlock()
	for _, c := range cmds {
		killCommand(c)
	}
}
