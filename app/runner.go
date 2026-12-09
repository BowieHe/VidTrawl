package main

import (
	"bytes"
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
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}

func tmpDir() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "Library/Application Support/VidTrawl/tmp")
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func (a *app) runTask(t Task) {
	engine := findEngine()
	if engine == "" {
		a.updateTask(t.ID, "失败", "未找到 N_m3u8DL-RE（放到 app/bin 或安装到 PATH）")
		return
	}

	args := []string{
		t.URL,
		"--save-dir", downloadsDir(),
		"--tmp-dir", tmpDir(),
		"--auto-select",
		"--concurrent-download",
		"--download-retry-count", "20",
		"--use-system-proxy",
		"--mux-after-done", "format=mp4",
	}
	if ff := findFFmpeg(); ff != "" {
		args = append(args, "--ffmpeg-binary-path", ff)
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
