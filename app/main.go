package main

import (
	"fmt"
	"log"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var downloadIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 4v11"/><path d="m7 10 5 5 5-5"/><path d="M5 20h14"/></svg>`))

var (
	playIcon  = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M8 5.1v13.8a1 1 0 0 0 1.5.9l11-6.9a1 1 0 0 0 0-1.8l-11-6.9A1 1 0 0 0 8 5.1Z" fill="currentColor"/></svg>`))
	pauseIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><rect x="6" y="4.5" width="4.2" height="15" rx="1.3" fill="currentColor"/><rect x="13.8" y="4.5" width="4.2" height="15" rx="1.3" fill="currentColor"/></svg>`))
	copyIcon  = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11.5" height="11.5" rx="2.5"/><path d="M5.5 15H4.8A1.8 1.8 0 0 1 3 13.2V4.8A1.8 1.8 0 0 1 4.8 3h8.4A1.8 1.8 0 0 1 15 4.8v.7"/></svg>`))
	retryIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20.5 12a8.5 8.5 0 1 1-2.5-6"/><path d="M20.5 3.5V9H15"/></svg>`))
	closeIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
	checkIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12.5 4.5 4.5L19 6.5"/></svg>`))
	clockIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/></svg>`))
	alertIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M12 7.5v6"/><circle cx="12" cy="17" r="1.15" fill="currentColor" stroke="none"/></svg>`))

	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10), s.PaddingTop(0), s.Gap(8))
	muted = s.TextColor(s.Palette.TextMuted)
	row   = s.Of(s.Width(s.Fill), s.Padding(6), s.Gap(8), s.Align(s.Center))
	icon  = s.Of(
		s.Width(28), s.Height(28), s.Radius(14),
		s.Background(s.Palette.Border),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
)

// iconButtonStyle is a 28px circular action button in a task row.
func iconButtonStyle(danger bool) s.Attr {
	hoverBg := s.Palette.SurfaceHover
	hoverText := s.Palette.Text
	if danger {
		hoverBg = s.Palette.Danger
		hoverText = s.Hex("#ffffff")
	}
	return s.Of(
		s.Width(28), s.Height(28), s.Radius(14),
		s.Background(s.Palette.Surface),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(hoverBg), s.TextColor(hoverText)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
}

func taskAction(ic *ui.SVG, tip string, danger bool, fn func()) {
	ui.Column().Style(iconButtonStyle(danger)).Tooltip(tip).OnClick(fn).Children(func() {
		ui.Icon(ic).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Text))
	})
}

// statusIcon labels a row with its state instead of a fake play button.
func statusIcon(status string) *ui.SVG {
	switch {
	case runningStatus(status):
		return pauseIcon
	case status == "已暂停":
		return playIcon
	case status == "等待重试":
		return retryIcon
	case status == "完成":
		return checkIcon
	case status == "失败", status == "已中断":
		return alertIcon
	case status == "已取消":
		return closeIcon
	default:
		return clockIcon
	}
}

const (
	mainWidth       = 400
	mainRowHeight   = 64
	mainVisibleRows = 5
	mainHeader      = 70
	mainNotice      = 22
	mainMinHeight   = 92
)

// mainContentHeight fits up to mainVisibleRows rows; more rows scroll.
func mainContentHeight(n int) int {
	if n > mainVisibleRows {
		n = mainVisibleRows
	}
	h := mainHeader + n*mainRowHeight
	if h < mainMinHeight {
		h = mainMinHeight
	}
	return h
}

func (a *app) resizeMain(n int, notice bool) {
	if a.win == nil {
		return
	}
	h := mainContentHeight(n)
	if notice {
		h += mainNotice
	}
	if h == a.winHeight {
		return
	}
	a.winHeight = h
	a.win.SetContentSize(mainWidth, h)
}

func (a *app) view() {
	a.ctx = ui.Current()
	a.apiOnce.Do(a.startAPI)

	ui.Column().Style(page).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(24), s.NoShrink(true)).DragWindow()
		ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			ui.TextInput(a.draft).
				Placeholder("粘贴 m3u8 链接").
				OnSubmit(func() { a.addFromDraft() }).
				Style(s.Width(s.Fill), s.Height(26), s.FontSize(12)).
				AutoFocus()
			ui.Column().Style(
				s.Width(28), s.Height(28), s.Radius(14),
				s.Background(s.Hex("#0a84ff")),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(s.Hex("#ffffff")), s.NoShrink(true),
				s.Hover(s.Background(s.Hex("#0070e0"))),
				s.Pressed(s.Background(s.Hex("#005bb8"))),
			).Label("下载").OnClick(func() { a.addFromDraft() }).Children(func() {
				ui.Icon(downloadIcon).Style(s.Width(15), s.Height(15), s.TextColor(s.Hex("#ffffff")))
			})
		})

		ui.Show(func() bool { return a.notice.Get() != "" }, func() {
			ui.Text(a.notice).Style(muted, s.FontSize(10), s.MaxLines(1))
		})

		ui.Show(func() bool { return len(a.tasks.Get()) == 0 }, func() {
			ui.Text("粘贴 m3u8 链接，点击下载。").Style(muted, s.FontSize(11))
		})

		ui.List(a.tasks, func(t Task) string { return t.ID }, func(t Task, _ ui.ListRow) {
			ui.Row().Style(row).Children(func() {
				ui.Column().Style(icon).Children(func() {
					ui.Icon(statusIcon(t.Status)).Style(s.Width(13), s.Height(13), statusColor(t.Status))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.MinWidth(0)).Children(func() {
					ui.Text(t.Title).Style(s.FontWeight(s.Bold), s.FontSize(12), s.SingleLine(true))
					ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.ProgressBar(barValue(t)).Style(
							s.Grow(1), s.Height(5), s.TextColor(s.Hex("#f28b25")),
						)
						if t.Progress > 0 {
							ui.Textf("%d%%", int(t.Progress*100+0.5)).Style(muted, s.FontSize(9))
						}
					})
					ui.Text(statusLine(t)).Style(statusColor(t.Status), s.FontSize(10), s.SingleLine(true))
					detail := taskDetail(t)
					ui.Show(detail != "", func() {
						ui.Text(detail).Style(muted, s.FontSize(10), s.SingleLine(true))
					})
				})
				ui.Row().Style(s.Gap(5), s.NoShrink(true)).Children(func() {
					switch {
					case runningStatus(t.Status):
						taskAction(pauseIcon, "暂停", false, func() { a.pauseTask(t.ID) })
						taskAction(closeIcon, "删除任务和文件", true, func() { a.deleteTask(t.ID) })
					case t.Status == "已暂停":
						taskAction(playIcon, "继续", false, func() { a.retryTask(t.ID) })
						taskAction(closeIcon, "删除任务和文件", true, func() { a.deleteTask(t.ID) })
					case t.Status == "等待重试":
						taskAction(retryIcon, "立即重试", false, func() { a.retryTask(t.ID) })
						taskAction(closeIcon, "删除任务和文件", true, func() { a.deleteTask(t.ID) })
					case t.Status == "失败" || t.Status == "已取消" || t.Status == "已中断":
						taskAction(copyIcon, "复制链接", false, func() { a.copyLink(t) })
						taskAction(retryIcon, "重试", false, func() { a.retryTask(t.ID) })
						taskAction(closeIcon, "删除任务和文件", true, func() { a.deleteTask(t.ID) })
					}
				})
			})
		}).RowHeight(mainRowHeight).Overscan(4).Style(s.Grow(1))

		ui.Effect(func() {
			a.resizeMain(len(a.tasks.Get()), a.notice.Get() != "")
		})
		ui.Effect(func() {
			a.applySettings(Config{
				MergeToMP4:           a.mergeMP4.Get(),
				RepairAVSync:         a.repairAVSync.Get(),
				AllowMissingSegments: a.allowMissing.Get(),
				DownloadDir:          a.downloadDir.Get(),
				MaxConcurrent:        int(a.maxConcurrent.Get() + 0.5),
			})
		})

		ui.Dialog(a.confirmOpen, func(ui.Element) {
			ui.Column().Style(s.Width(320), s.Gap(10)).Children(func() {
				ui.Text("文件已存在").Style(s.FontSize(15), s.FontWeight(s.Bold))
				ui.Text(a.confirmName).Style(s.FontSize(12), s.MaxLines(2))
				ui.Text(a.confirmInfo).Style(muted, s.FontSize(10), s.MaxLines(2))
				ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Button("取消").OnClick(func() { a.resolveConfirm(false, true) })
					ui.Button("改名保存").OnClick(func() { a.resolveConfirm(false, false) })
					ui.PrimaryButton("覆盖").OnClick(func() { a.resolveConfirm(true, false) })
				})
			})
		})
		ui.Watch(a.confirmOpen.Get, func(open, prev bool) {
			if prev && !open {
				if a.confirmHandled {
					a.confirmHandled = false
				} else {
					a.dismissConfirm()
				}
				a.nextConfirm()
			}
		})
	})
}

func settingRow(label, desc string, on *ui.Signal[bool]) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Children(func() {
			ui.Text(label).Style(s.FontSize(12))
			ui.Text(desc).Style(muted, s.FontSize(10), s.MaxLines(2))
		})
		ui.Switch(on, "")
	})
}

func (a *app) settingsView() {
	ui.Column().Style(s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(10))).Children(func() {
		ui.Text("设置").Style(s.FontSize(16), s.FontWeight(s.Bold))
		settingRow("下载后合并为 MP4", "关闭后保留引擎原始分轨文件", a.mergeMP4)
		settingRow("自动修复缺失片段", "检测到视频缺失时重复最后一帧；会重新编码视频", a.repairAVSync)
		settingRow("允许缺失分片继续下载", "跳过重试耗尽的分片；成片可能卡顿或花屏", a.allowMissing)
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text("下载目录").Style(s.FontSize(12))
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				ui.TextInput(a.downloadDir).Style(s.Width(s.Fill), s.Height(28), s.FontSize(11))
				ui.Button("浏览…").Style(s.Height(24), s.FontSize(10)).OnClick(func() { a.browseDownloadDir() })
			})
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Text("同时下载数").Style(s.FontSize(12))
				ui.Text(func() string { return fmt.Sprintf("%.0f", a.maxConcurrent.Get()) }).Style(muted, s.FontSize(10))
			})
			ui.StepSlider(a.maxConcurrent, 1, 5, 1).Style(s.Width(s.Fill))
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			ui.Text("ffmpeg / ffprobe").Style(s.FontSize(12))
			ui.Text(a.ffmpegStatus).Style(muted, s.FontSize(10), s.MaxLines(2))
			ui.Button("下载 ffmpeg / ffprobe").Style(s.Height(24), s.FontSize(10)).OnClick(func() { a.downloadFFmpeg() })
		})
	})
}

func (a *app) browseDownloadDir() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    a.settingsWin,
			Title:     "选择下载目录",
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if a.ctx != nil {
			a.ctx.Post(func() { a.downloadDir.Set(paths[0]) })
		}
	}()
}

func (a *app) showSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Show()
		a.settingsWin.Focus()
	}
}

func formatBytes(n int64) string {
	if n <= 0 {
		return ""
	}
	units := []string{"B", "KB", "MB", "GB", "TB"}
	f := float64(n)
	i := 0
	for f >= 1024 && i < len(units)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

func formatSpeed(bps float64) string {
	if bps <= 0 {
		return ""
	}
	return formatBytes(int64(bps)) + "/s"
}

func barValue(t Task) float64 {
	if t.Progress > 0 {
		return t.Progress
	}
	switch t.Status {
	case "等待中", "等待确认", "等待重试", "完成", "失败", "已取消", "已中断":
		return 0
	default:
		return -1
	}
}

func statusLine(t Task) string {
	parts := []string{t.Status}
	running := t.Status == "解析中…" || t.Status == "下载中…" || t.Status == "合并中…" ||
		t.Status == "混流中…" || t.Status == "转换中…" || t.Status == "修复中…"
	if running {
		if v := formatSpeed(t.SpeedBPS); v != "" {
			parts = append(parts, v)
		}
		if t.ETA != "" && t.ETA != "00:00:00" && t.ETA != "--:--:--" {
			parts = append(parts, "剩余 "+t.ETA)
		}
	}
	return strings.Join(parts, " · ")
}

func taskDetail(t Task) string {
	var parts []string
	if t.SegTotal > 0 {
		parts = append(parts, fmt.Sprintf("%d/%d", t.SegDone, t.SegTotal))
	}
	total := t.BytesTotal
	done := t.BytesDone
	approx := runningStatus(t.Status)
	if t.Status == "完成" && t.OutputSize > 0 {
		total, done, approx = t.OutputSize, t.OutputSize, false
	}
	if total > 0 {
		totalStr := formatBytes(total)
		if approx {
			totalStr = "≈" + totalStr
		}
		if done > 0 && done != total {
			parts = append(parts, formatBytes(done)+" / "+totalStr)
		} else {
			parts = append(parts, totalStr)
		}
	}
	if t.Detail != "" {
		parts = append(parts, t.Detail)
	}
	return oneLine(strings.Join(parts, " · "), 120)
}

func statusColor(status string) s.Attr {
	switch status {
	case "完成":
		return s.TextColor(s.Hex("#4ade80"))
	case "失败":
		return s.TextColor(s.Hex("#f87171"))
	case "已中断", "等待重试":
		return s.TextColor(s.Hex("#fbbf24"))
	default:
		return muted
	}
}

func main() {
	// macOS delivers URL events to the running app; Windows and Linux start a
	// new instance, which must hand its arguments to the first one.
	if runtime.GOOS != "darwin" && !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := newApp()
	var win *mygo.Window
	var quitting bool
	var trayAvailable bool

	mygo.App.OnSecondInstance(func([]string, string) {
		if win != nil {
			win.Show()
			win.Focus()
		}
	})
	mygo.App.OnQuit(func() { a.saveTasks(); a.killTasks() })
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	mygo.App.RegisterURLScheme("vidtrawl")
	mygo.App.OnOpenURL(func(raw string) {
		if win != nil {
			win.Show()
			win.Focus()
		}
		if req, ok := parseDeepLink(raw); ok {
			a.addTask(req)
		}
	})

	mygo.App.WhenReady(func() {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:          "VidTrawl",
			Width:          mainWidth,
			Height:         mainMinHeight,
			UseContentSize: true,
			MinWidth:       380,
			MinHeight:      mainMinHeight,
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 32,
			StateKey:       "main-v4",
			Content:        ui.View(a.view),
		})
		a.win = win
		mygo.App.OnActivate(func(bool) {
			win.Show()
			win.Focus()
		})
		a.resizeMain(len(a.list), false)
		win.OnClose(func(e *mygo.CloseEvent) {
			if quitting {
				return
			}
			if !trayAvailable {
				mygo.App.Quit() // no tray: there would be no way back to the window
				return
			}
			e.PreventDefault()
			win.Hide()
		})

		a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
			Title:          "VidTrawl 设置",
			Width:          380,
			Height:         330,
			UseContentSize: true,
			MinWidth:       340,
			MinHeight:      280,
			Hidden:         true,
			StateKey:       "settings-v5",
			Content:        ui.View(a.settingsView),
		})
		a.settingsWin.OnClose(func(e *mygo.CloseEvent) {
			if quitting {
				return
			}
			e.PreventDefault()
			a.settingsWin.Hide()
		})

		settings := &mygo.MenuItem{
			Label: "设置…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.showSettings()
			},
		}
		if runtime.GOOS == "darwin" {
			mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
				{Label: "VidTrawl", Submenu: []*mygo.MenuItem{
					{Role: mygo.RoleAbout},
					mygo.Separator(),
					settings,
					mygo.Separator(),
					{Role: mygo.RoleHide},
					{Role: mygo.RoleHideOthers},
					{Role: mygo.RoleUnhide},
					mygo.Separator(),
					{Role: mygo.RoleQuit},
				}},
				{Role: mygo.RoleEditMenu},
				{Role: mygo.RoleWindow},
				{Role: mygo.RoleHelp},
			}))
		} else {
			mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
				{Label: "VidTrawl", Submenu: []*mygo.MenuItem{
					settings,
					mygo.Separator(),
					{Role: mygo.RoleQuit},
				}},
				{Role: mygo.RoleEditMenu},
				{Role: mygo.RoleWindowMenu},
			}))
		}

		menu := mygo.NewMenu([]*mygo.MenuItem{
			{
				Label: "打开 VidTrawl",
				Click: func(*mygo.MenuItem, *mygo.Window) {
					win.Show()
					win.Focus()
				},
			},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		})
		tray, err := mygo.NewTray(mygo.TrayOptions{
			ID:      "main",
			Title:   "VidTrawl",
			ToolTip: "VidTrawl",
			Menu:    menu,
		})
		if err == nil {
			trayAvailable = true
			tray.OnClick(func() {
				win.Show()
				win.Focus()
			})
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
