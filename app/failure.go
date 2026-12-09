package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var engineLogLine = regexp.MustCompile(`(?m)\d{2}:\d{2}:\d{2}\.\d{3}\s+(ERROR|WARN)\s*:\s*([^\n]*)`)

func oneLine(s string, max int) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	var b strings.Builder
	for _, r := range s {
		if r == '\t' || r == '\ufffd' {
			r = ' '
		}
		if r < 0x20 && r != ' ' {
			continue
		}
		b.WriteRune(r)
	}
	s = strings.Join(strings.Fields(b.String()), " ")
	if max > 0 && len([]rune(s)) > max {
		r := []rune(s)
		s = string(r[:max]) + "…"
	}
	return s
}

func readLogTail(path string, max int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return ""
	}
	if info.Size() > max {
		_, _ = f.Seek(info.Size()-max, 0)
	}
	b := make([]byte, max)
	n, _ := f.Read(b)
	return string(b[:n])
}

// failureReason turns the engine log and exit error into one short line.
func failureReason(logPath string, runErr error, failed, failedTotal int) string {
	if failed > 0 {
		if failedTotal > 0 {
			return fmt.Sprintf("%d 个分片下载失败（共 %d 个）", failed, failedTotal)
		}
		return fmt.Sprintf("%d 个分片下载失败", failed)
	}
	log := readLogTail(logPath, 256*1024)
	switch {
	case strings.Contains(log, "429") || strings.Contains(log, "Too Many Requests"):
		return "CDN 限流（429 Too Many Requests），请稍后重试"
	case strings.Contains(log, "416") || strings.Contains(log, "Range Not Satisfiable"):
		return "分片请求被拒绝（416），链接可能已过期或分片不可用"
	case strings.Contains(log, "403") || strings.Contains(log, "Forbidden"):
		return "链接被拒绝（403 Forbidden），可能已过期或需要 Cookie，请回网页重新发送"
	case strings.Contains(log, "401") || strings.Contains(log, "Unauthorized"):
		return "需要登录（401 Unauthorized），请回网页重新发送"
	case strings.Contains(log, "404") || strings.Contains(log, "Not Found"):
		return "链接不存在（404 Not Found），请回网页重新发送"
	case strings.Contains(log, "SSL connection could not be established"):
		return "TLS 连接失败，请检查网络或代理"
	case strings.Contains(log, "Unhandled exception"):
		if msg := exceptionMessage(log); msg != "" {
			return "引擎异常退出：" + oneLine(msg, 90)
		}
		return "引擎异常退出（未处理异常）"
	case strings.Contains(log, "Download first segment failed"):
		return "首个分片下载失败，引擎异常退出"
	case strings.Contains(log, "Download speed too slow"):
		return "下载速度过低，引擎已中止"
	case strings.Contains(log, "Segment count check not pass"):
		return "分片数量校验未通过，部分分片下载失败"
	case strings.Contains(log, "Mux failed") || strings.Contains(log, "mux failed"):
		return "混流失败，未生成完整文件"
	case strings.Contains(log, "no video stream"):
		return "视频轨缺失，只下载到了音频"
	}
	if msg := lastErrorLine(log); msg != "" {
		return oneLine(msg, 110)
	}
	if runErr != nil {
		e := runErr.Error()
		switch {
		case strings.Contains(e, "signal:"):
			return "下载进程被终止：" + oneLine(e, 100)
		case strings.Contains(e, "exit status"):
			return "引擎异常退出，日志中没有错误信息（可能被系统终止或网络中断）"
		}
		return "下载进程异常退出：" + oneLine(e, 100)
	}
	return "下载失败（原因未知，请查看日志）"
}

func exceptionMessage(log string) string {
	i := strings.LastIndex(log, "Unhandled exception:")
	if i < 0 {
		return ""
	}
	msg := log[i+len("Unhandled exception:"):]
	if j := strings.IndexByte(msg, '\n'); j >= 0 {
		msg = msg[:j]
	}
	msg = strings.TrimSpace(msg)
	if k := strings.Index(msg, " at "); k >= 0 {
		msg = msg[:k]
	}
	return msg
}

func lastErrorLine(log string) string {
	matches := engineLogLine.FindAllStringSubmatch(log, -1)
	for i := len(matches) - 1; i >= 0; i-- {
		m := matches[i]
		msg := strings.TrimSpace(m[2])
		if msg == "" {
			continue
		}
		switch {
		case strings.Contains(msg, "Writing meta json"),
			strings.Contains(msg, "Master List detected"),
			strings.Contains(msg, "MuxAfterDone"),
			strings.Contains(msg, "Reading media info"):
			continue
		}
		return msg
	}
	return ""
}
