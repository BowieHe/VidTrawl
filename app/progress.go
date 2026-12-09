package main

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// progressUpdate is one combined snapshot of the engine's progress.
type progressUpdate struct {
	Progress       float64
	SegDone        int
	SegTotal       int
	BytesDone      int64
	BytesTotal     int64
	SpeedBPS       float64
	ETA            string
	Phase          string
	FailedTotal    int
	FailedSegments int
	CorruptPackets int
}

type trackProgress struct {
	video      bool
	done       int
	total      int
	percent    float64
	bytesDone  int64
	bytesTotal int64
	speed      float64
	eta        string
}

// progressWriter tees the engine's stdout into a log writer and parses its
// progress frames. It is safe for concurrent Write calls.
type progressWriter struct {
	mu        sync.Mutex
	buf       []byte
	video     *trackProgress
	audio     *trackProgress
	phase     string
	failTotal int
	failDone  int
	corrupt   int
	last      time.Time
	every     time.Duration
	notify    func(progressUpdate)
}

var (
	labelRE = regexp.MustCompile(`(?:Vid|Aud) `)
	frameRE = regexp.MustCompile(`^(Vid|Aud)([^━]*)━+\s*(\d+)/(\d+)\s+([0-9.]+)%([^━]*)`)
	sizeRE  = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*([KMG]?)B\s*/\s*([0-9]+(?:\.[0-9]+)?)\s*([KMG]?)B`)
	oneRE   = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*([KMG]?)B`)
	speedRE = regexp.MustCompile(`(-?[0-9]+(?:\.[0-9]+)?)\s*([KMG]?)Bps`)
	etaRE   = regexp.MustCompile(`([0-9]{1,2}:[0-9]{2}:[0-9]{2}|--:--:--)`)
	failRE  = regexp.MustCompile(`分片数量校验不通过[^0-9]*共\s*([0-9]+)\s*个[^0-9]*已下载\s*([0-9]+)|Segment count check not pass[^0-9]*total:\s*([0-9]+)[^0-9]*downloaded:\s*([0-9]+)`)
)

func newProgressWriter(notify func(progressUpdate)) *progressWriter {
	return &progressWriter{every: 500 * time.Millisecond, notify: notify}
}

func (w *progressWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.buf = append(w.buf, p...)
	if len(w.buf) > 32*1024 {
		w.buf = w.buf[len(w.buf)-32*1024:]
	}
	w.parse()
	if w.notify != nil && time.Since(w.last) >= w.every {
		if u, ok := w.snapshot(); ok {
			w.last = time.Now()
			w.notify(u)
		}
	}
	return len(p), nil
}

func (w *progressWriter) parse() {
	s := string(w.buf)
	w.phase = detectPhase(s)
	if m := failRE.FindStringSubmatch(s); m != nil {
		total, done := m[1], m[2]
		if total == "" {
			total, done = m[3], m[4]
		}
		if n, err := strconv.Atoi(total); err == nil {
			w.failTotal = n
		}
		if n, err := strconv.Atoi(done); err == nil {
			w.failDone = n
		}
	}
	if n := strings.Count(s, "Packet corrupt"); n > w.corrupt {
		w.corrupt = n
	}
	locs := labelRE.FindAllStringIndex(s, -1)
	for i, loc := range locs {
		end := len(s)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		w.parseFrame(s[loc[0]:end])
	}
}

var phaseMarkers = []struct {
	marker string
	label  string
}{
	{"Reading media info", "解析中…"},
	{"Start downloading", "下载中…"},
	{"Binary merging", "合并中…"},
	{"ffmpeg merging", "合并中…"},
	{"Muxing to", "混流中…"},
}

func detectPhase(s string) string {
	best, at := "", -1
	for _, m := range phaseMarkers {
		if i := strings.LastIndex(s, m.marker); i > at {
			best, at = m.label, i
		}
	}
	return best
}

func (w *progressWriter) parseFrame(frame string) {
	m := frameRE.FindStringSubmatch(frame)
	if m == nil {
		return
	}
	t := &trackProgress{video: m[1] == "Vid"}
	t.done, _ = strconv.Atoi(m[3])
	t.total, _ = strconv.Atoi(m[4])
	t.percent, _ = strconv.ParseFloat(m[5], 64)
	if t.total > 0 {
		t.percent = float64(t.done) / float64(t.total)
	}

	tail := m[6]
	eta := ""
	if e := etaRE.FindAllStringSubmatch(tail, -1); len(e) > 0 {
		eta = e[len(e)-1][1]
	}
	t.eta = eta

	tailBeforeETA := tail
	if i := strings.LastIndex(tail, eta); i >= 0 && eta != "" {
		tailBeforeETA = tail[:i]
	}
	speeds := speedRE.FindAllStringSubmatch(tailBeforeETA, -1)
	if len(speeds) > 0 {
		last := speeds[len(speeds)-1]
		t.speed = float64(parseAmount(last[1], last[2]))
		if t.speed < 0 {
			t.speed = 0
		}
	}

	tailBeforeSpeed := tailBeforeETA
	if len(speeds) > 0 {
		if i := strings.LastIndex(tailBeforeETA, speeds[len(speeds)-1][0]); i >= 0 {
			tailBeforeSpeed = tailBeforeETA[:i]
		}
	}
	if s := sizeRE.FindStringSubmatch(tailBeforeSpeed); s != nil {
		t.bytesDone = parseAmount(s[1], s[2])
		t.bytesTotal = parseAmount(s[3], s[4])
	} else if s := oneRE.FindStringSubmatch(tailBeforeSpeed); s != nil {
		n := parseAmount(s[1], s[2])
		if t.done >= t.total && t.total > 0 {
			t.bytesDone, t.bytesTotal = n, n
		} else {
			t.bytesDone = n
		}
	}

	if t.video {
		w.video = t
	} else {
		w.audio = t
	}
}

func parseAmount(num, unit string) int64 {
	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0
	}
	switch strings.ToUpper(unit) {
	case "K":
		f *= 1024
	case "M":
		f *= 1024 * 1024
	case "G":
		f *= 1024 * 1024 * 1024
	}
	return int64(f)
}

func (w *progressWriter) snapshot() (progressUpdate, bool) {
	failed := 0
	if w.failTotal > 0 && w.failTotal > w.failDone {
		failed = w.failTotal - w.failDone
	}
	main := w.video
	if main == nil || (w.audio != nil && w.audio.percent < main.percent) {
		main = w.audio
	}
	if main == nil || main.total == 0 {
		if w.failTotal == 0 && w.corrupt == 0 {
			return progressUpdate{}, false
		}
		return progressUpdate{
			Phase:          w.phase,
			FailedTotal:    w.failTotal,
			FailedSegments: failed,
			CorruptPackets: w.corrupt,
		}, true
	}
	u := progressUpdate{
		Progress:       main.percent,
		SegDone:        main.done,
		SegTotal:       main.total,
		ETA:            main.eta,
		Phase:          w.phase,
		FailedTotal:    w.failTotal,
		FailedSegments: failed,
		CorruptPackets: w.corrupt,
	}
	if u.ETA == "" || u.ETA == "--:--:--" {
		if w.video != nil && w.video != main {
			u.ETA = w.video.eta
		} else if w.audio != nil && w.audio != main {
			u.ETA = w.audio.eta
		}
	}
	for _, t := range []*trackProgress{w.video, w.audio} {
		if t == nil {
			continue
		}
		u.BytesDone += t.bytesDone
		u.BytesTotal += t.bytesTotal
		u.SpeedBPS += t.speed
	}
	if u.ETA == "--:--:--" {
		u.ETA = ""
	}
	return u, true
}
