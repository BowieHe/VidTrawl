package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/egoist/mygo"
)

func isExec(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return info.Mode()&0111 != 0
}

func findEngine() string {
	if p := strings.TrimSpace(os.Getenv("VIDTRAWL_N_M3U8DL_RE")); p != "" && isExec(p) {
		return p
	}
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "bin", "N_m3u8DL-RE"))
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(cwd, "bin", "N_m3u8DL-RE"))
	}
	if mygo.App.IsReady() {
		if dir, err := mygo.App.Path(mygo.PathResources); err == nil {
			candidates = append(candidates, filepath.Join(dir, "bin", "N_m3u8DL-RE"))
		}
	}
	for _, p := range candidates {
		if isExec(p) {
			return p
		}
	}
	if p, err := exec.LookPath("N_m3u8DL-RE"); err == nil {
		return p
	}
	return ""
}

func findFFmpeg() string {
	if p := strings.TrimSpace(os.Getenv("VIDTRAWL_FFMPEG")); p != "" && isExec(p) {
		return p
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, "Library/Application Support/m3u8-merge/node_modules/ffmpeg-static/ffmpeg"),
		"/opt/homebrew/bin/ffmpeg",
		"/usr/local/bin/ffmpeg",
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
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}

func tmpDir() string {
	dir := filepath.Join(dataDir(), "tmp")
	_ = os.MkdirAll(dir, 0o755)
	return dir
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

// renameMuxOutput turns the engine's "<name>.MUX.mp4" into "<name>.mp4".
func renameMuxOutput(saveName string) {
	src := filepath.Join(downloadsDir(), saveName+".MUX.mp4")
	if _, err := os.Stat(src); err != nil {
		return
	}
	_ = os.Rename(src, freeOutputPath(saveName))
}

func buildArgs(t Task, saveName, ffmpeg string, mergeMP4 bool) []string {
	args := []string{
		t.URL,
		"--save-dir", downloadsDir(),
		"--tmp-dir", tmpDir(),
		"--save-name", saveName,
		"--auto-select",
		"--concurrent-download",
		"--download-retry-count", "20",
		"--use-system-proxy",
	}
	if mergeMP4 {
		args = append(args, "--mux-after-done", "format=mp4")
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

func (a *app) runTask(t Task) {
	engine := findEngine()
	if engine == "" {
		a.updateTask(t.ID, "失败", "未找到 N_m3u8DL-RE（放到 app/bin 或安装到 PATH）")
		return
	}

	ffmpeg := findFFmpeg()
	saveName := safeSaveName(t.Title, t.ID)
	args := buildArgs(t, saveName, ffmpeg, true)

	cmd := exec.Command(engine, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Env = append(os.Environ(), "PATH="+os.Getenv("PATH")+":/opt/homebrew/bin:/usr/local/bin")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	a.mu.Lock()
	a.cmds[t.ID] = cmd
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		delete(a.cmds, t.ID)
		a.mu.Unlock()
	}()

	a.updateTask(t.ID, "下载中…", "")
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		if msg == "" {
			msg = err.Error()
		}
		a.updateTask(t.ID, "失败", msg)
		return
	}
	renameMuxOutput(saveName)
	a.updateTask(t.ID, "完成", "")
}

func (a *app) killTasks() {
	a.mu.Lock()
	cmds := make([]*exec.Cmd, 0, len(a.cmds))
	for _, c := range a.cmds {
		cmds = append(cmds, c)
	}
	a.mu.Unlock()
	for _, c := range cmds {
		if c.Process != nil {
			_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
		}
	}
}
