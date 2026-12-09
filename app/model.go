package main

import (
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type Task struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`

	Progress   float64 `json:"progress,omitempty"`
	SegDone    int     `json:"seg_done,omitempty"`
	SegTotal   int     `json:"seg_total,omitempty"`
	BytesDone  int64   `json:"bytes_done,omitempty"`
	BytesTotal int64   `json:"bytes_total,omitempty"`
	SpeedBPS   float64 `json:"speed_bps,omitempty"`
	ETA        string  `json:"eta,omitempty"`

	FailedSegments int `json:"failed_segments,omitempty"`
	FailedTotal    int `json:"failed_total,omitempty"`
	CorruptPackets int `json:"corrupt_packets,omitempty"`

	GapCount   int    `json:"gap_count,omitempty"`
	GapSummary string `json:"gap_summary,omitempty"`
	Repaired   bool   `json:"repaired,omitempty"`

	Referer string `json:"-"`
	Origin  string `json:"-"`
	UA      string `json:"-"`
	Cookie  string `json:"-"`
}

type app struct {
	draft  *ui.Signal[string]
	tasks  *ui.Signal[[]Task]
	notice *ui.Signal[string]

	mergeMP4     *ui.Signal[bool]
	repairAVSync *ui.Signal[bool]
	allowMissing *ui.Signal[bool]

	mu                sync.Mutex
	list              []Task
	cmds              map[string]*exec.Cmd
	stopped           map[string]string
	runs              map[string]int
	mergeMP4Value     bool
	repairAVSyncValue bool
	allowMissingValue bool
	ctx               *ui.Context
	win               *mygo.Window
	settingsWin       *mygo.Window
	winHeight         int
	seq               int
	apiOnce           sync.Once
}

func newApp() *app {
	cfg := loadConfig()
	return &app{
		draft:             ui.NewSignal(""),
		tasks:             ui.NewSignalFunc([]Task{}, equalTasks),
		notice:            ui.NewSignal(""),
		mergeMP4:          ui.NewSignal(cfg.MergeToMP4),
		repairAVSync:      ui.NewSignal(cfg.RepairAVSync),
		allowMissing:      ui.NewSignal(cfg.AllowMissingSegments),
		mergeMP4Value:     cfg.MergeToMP4,
		repairAVSyncValue: cfg.RepairAVSync,
		allowMissingValue: cfg.AllowMissingSegments,
		cmds:              map[string]*exec.Cmd{},
		stopped:           map[string]string{},
		runs:              map[string]int{},
	}
}

func equalTasks(a, b []Task) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func hostOf(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		return u.Host
	}
	return raw
}

func (a *app) postTasks() {
	a.mu.Lock()
	cp := append([]Task(nil), a.list...)
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		ctx.Post(func() { a.tasks.Set(cp) })
	}
}

func (a *app) setNotice(text string) {
	a.mu.Lock()
	ctx := a.ctx
	a.mu.Unlock()
	if ctx != nil {
		ctx.Post(func() { a.notice.Set(text) })
	}
}

// applySettings copies the UI switches to the values download goroutines
// read, and persists them.
func (a *app) applySettings(cfg Config) {
	a.mu.Lock()
	a.mergeMP4Value = cfg.MergeToMP4
	a.repairAVSyncValue = cfg.RepairAVSync
	a.allowMissingValue = cfg.AllowMissingSegments
	a.mu.Unlock()
	_ = saveConfig(cfg)
}

func (a *app) settings() Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return Config{
		MergeToMP4:           a.mergeMP4Value,
		RepairAVSync:         a.repairAVSyncValue,
		AllowMissingSegments: a.allowMissingValue,
	}
}

func (a *app) taskCounts(id string) (failed, total, corrupt int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, t := range a.list {
		if t.ID == id {
			return t.FailedSegments, t.FailedTotal, t.CorruptPackets
		}
	}
	return 0, 0, 0
}

func (a *app) addTask(req downloadRequest) (Task, bool) {
	a.mu.Lock()
	for _, t := range a.list {
		if t.URL == req.URL && t.Status != "失败" {
			a.mu.Unlock()
			return t, false
		}
	}
	a.seq++
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = hostOf(req.URL)
	}
	t := Task{
		ID:      fmt.Sprintf("t%d", a.seq),
		URL:     req.URL,
		Title:   title,
		Status:  "等待中",
		Referer: req.Referer,
		Origin:  req.Origin,
		UA:      req.UA,
		Cookie:  req.Cookie,
	}
	a.list = append(a.list, t)
	a.mu.Unlock()

	a.postTasks()
	go a.runTask(t, a.settings())
	return t, true
}

func (a *app) updateTask(id, status, detail string) {
	a.mu.Lock()
	for i := range a.list {
		if a.list[i].ID == id {
			if a.stopped[id] != "" {
				break
			}
			a.list[i].Status = status
			a.list[i].Detail = detail
			break
		}
	}
	a.mu.Unlock()
	a.postTasks()
}

// updateProgress merges a parsed engine snapshot into the task.
func (a *app) updateProgress(id string, p progressUpdate) {
	a.mu.Lock()
	for i := range a.list {
		if a.list[i].ID != id {
			continue
		}
		if a.stopped[id] != "" || terminalStatus(a.list[i].Status) {
			break
		}
		a.list[i].Progress = p.Progress
		a.list[i].SegDone = p.SegDone
		a.list[i].SegTotal = p.SegTotal
		a.list[i].BytesDone = p.BytesDone
		a.list[i].BytesTotal = p.BytesTotal
		a.list[i].SpeedBPS = p.SpeedBPS
		a.list[i].ETA = p.ETA
		a.list[i].FailedSegments = p.FailedSegments
		a.list[i].FailedTotal = p.FailedTotal
		a.list[i].CorruptPackets = p.CorruptPackets
		if p.Phase != "" {
			a.list[i].Status = p.Phase
		}
		break
	}
	a.mu.Unlock()
	a.postTasks()
}

func (a *app) addFromDraft() {
	raw := strings.TrimSpace(a.draft.Get())
	if raw == "" {
		return
	}
	// A pasted link has no page title; addTask falls back to its host.
	a.addTask(downloadRequest{URL: raw})
	a.draft.Set("")
}

func parseDeepLink(raw string) (downloadRequest, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "vidtrawl" {
		return downloadRequest{}, false
	}
	if u.Host != "download" {
		return downloadRequest{}, false
	}
	q := u.Query()
	target := strings.TrimSpace(q.Get("url"))
	if target == "" {
		return downloadRequest{}, false
	}
	return downloadRequest{
		URL:     target,
		Title:   q.Get("title"),
		Referer: q.Get("referer"),
		Origin:  q.Get("origin"),
	}, true
}
