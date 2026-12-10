package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func (a *app) downloadFFmpeg() {
	a.mu.Lock()
	if a.ffmpegDownloading {
		a.mu.Unlock()
		return
	}
	a.ffmpegDownloading = true
	a.mu.Unlock()
	a.ffmpegStatus.Set("下载中…")

	go func() {
		defer func() {
			a.mu.Lock()
			a.ffmpegDownloading = false
			a.mu.Unlock()
		}()
		var last time.Time
		path, err := installFFmpeg(func(done, _ int64) {
			if time.Since(last) < 300*time.Millisecond {
				return
			}
			last = time.Now()
			if a.ctx != nil {
				msg := "下载中 " + formatBytes(done)
				a.ctx.Post(func() { a.ffmpegStatus.Set(msg) })
			}
		})
		if a.ctx == nil {
			return
		}
		if err != nil {
			msg := "下载失败：" + err.Error()
			a.ctx.Post(func() { a.ffmpegStatus.Set(msg) })
			return
		}
		msg := "已下载：" + path
		a.ctx.Post(func() { a.ffmpegStatus.Set(msg) })
	}()
}

func ffmpegStatusText() string {
	if p := findFFmpeg(); p != "" {
		return "已找到：" + p
	}
	return "未找到 ffmpeg，可自动下载"
}

func ffmpegInstallPath() string {
	return filepath.Join(dataDir(), "bin", binaryName("ffmpeg"))
}

func ffprobeInstallPath() string {
	return filepath.Join(dataDir(), "bin", binaryName("ffprobe"))
}

const ffmpegStaticBase = "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.1.1"

// staticAsset maps this build to the ffmpeg-static asset name, e.g. linux-x64.
func staticAsset(prefix string) (string, error) {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "darwin/arm64":
		return prefix + "-darwin-arm64.gz", nil
	case "darwin/amd64":
		return prefix + "-darwin-x64.gz", nil
	case "linux/arm64":
		return prefix + "-linux-arm64.gz", nil
	case "linux/amd64":
		return prefix + "-linux-x64.gz", nil
	case "windows/amd64":
		return prefix + "-win32-x64.gz", nil
	}
	return "", fmt.Errorf("no automatic %s build for %s/%s", prefix, runtime.GOOS, runtime.GOARCH)
}

func ffmpegDownloadURL() (string, error) {
	name, err := staticAsset("ffmpeg")
	if err != nil {
		return "", err
	}
	return ffmpegStaticBase + "/" + name, nil
}

func ffprobeDownloadURL() (string, error) {
	name, err := staticAsset("ffprobe")
	if err != nil {
		return "", err
	}
	return ffmpegStaticBase + "/" + name, nil
}

// systemProxyURL reads the macOS system proxy, or the environment's.
func systemProxyURL() *url.URL {
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if !strings.Contains(v, "://") {
				v = "http://" + v
			}
			if u, err := url.Parse(v); err == nil {
				return u
			}
		}
	}
	if runtime.GOOS != "darwin" {
		return nil
	}
	out, err := exec.Command("scutil", "--proxy").Output()
	if err != nil {
		return nil
	}
	values := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), " : ", 2)
		if len(parts) == 2 {
			values[parts[0]] = parts[1]
		}
	}
	if values["HTTPSEnable"] == "1" && values["HTTPSProxy"] != "" && values["HTTPSPort"] != "" {
		return &url.URL{Scheme: "http", Host: values["HTTPSProxy"] + ":" + values["HTTPSPort"]}
	}
	if values["HTTPEnable"] == "1" && values["HTTPProxy"] != "" && values["HTTPPort"] != "" {
		return &url.URL{Scheme: "http", Host: values["HTTPProxy"] + ":" + values["HTTPPort"]}
	}
	return nil
}

func ffmpegHTTPClient() *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if p := systemProxyURL(); p != nil {
		tr.Proxy = http.ProxyURL(p)
	}
	return &http.Client{Transport: tr, Timeout: 10 * time.Minute}
}

// downloadGzipTo fetches a .gz and writes its contents, atomically.
func downloadGzipTo(client *http.Client, src, dest string, progress func(done, total int64)) error {
	resp, err := client.Get(src)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}
	defer gz.Close()

	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(dest), "media-*.tmp")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)

	var done int64
	buf := make([]byte, 64*1024)
	for {
		n, rerr := gz.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			done += int64(n)
			if progress != nil {
				progress(done, resp.ContentLength)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	_ = os.Chmod(name, 0o755)
	return replaceFile(name, dest)
}

func installFFmpeg(progress func(done, total int64)) (string, error) {
	src, err := ffmpegDownloadURL()
	if err != nil {
		return "", err
	}
	dest := ffmpegInstallPath()
	if err := downloadGzipTo(ffmpegHTTPClient(), src, dest, progress); err != nil {
		return "", err
	}
	out, err := exec.Command(dest, "-version").CombinedOutput()
	if err != nil {
		_ = os.Remove(dest)
		return "", fmt.Errorf("downloaded ffmpeg does not run: %v %s", err, strings.TrimSpace(string(out)))
	}
	// Gap detection and audio-only checks need ffprobe as well; fetch it when
	// this Mac or PC has neither next to ffmpeg nor on PATH.
	if findFFprobe() == "" {
		if probeSrc, err := ffprobeDownloadURL(); err == nil {
			_ = downloadGzipTo(ffmpegHTTPClient(), probeSrc, ffprobeInstallPath(), nil)
		}
	}
	return dest, nil
}
