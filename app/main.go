package main

import (
	"log"
	"os/exec"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(12))
	title = s.Of(s.FontSize(24), s.FontWeight(s.Bold))
	muted = s.TextColor(s.Palette.TextMuted)
	row   = s.Of(s.Width(s.Fill), s.Padding(8), s.Gap(10))
)

func (a *app) view() {
	a.ctx = ui.Current()
	a.apiOnce.Do(a.startAPI)

	ui.Column().Style(page).Children(func() {
		ui.Text("VidTrawl").Style(title)
		ui.Text("把 m3u8 链接发给本机，下载与合并交给 VidTrawl。").Style(muted, s.FontSize(12))

		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.TextInput(a.draft).Placeholder("https://...m3u8").Style(s.Width(s.Fill))
			ui.PrimaryButton("添加").OnClick(func() { a.addFromDraft() })
			ui.Button("打开 Downloads").OnClick(func() {
				_ = exec.Command("open", downloadsDir()).Start()
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.Switch(a.mergeMP4, "下载后合并为 MP4")
			ui.Text("关闭后保留原始 TS 和分轨文件").Style(muted, s.FontSize(11))
		})
		ui.Effect(func() {
			v := a.mergeMP4.Get()
			a.mu.Lock()
			a.mergeMP4Value = v
			a.mu.Unlock()
			_ = saveConfig(Config{MergeToMP4: v})
		})

		ui.Text(a.notice).Style(muted, s.FontSize(11))

		ui.For(a.tasks, func(t Task) string { return t.ID }, func(t Task) {
			ui.Row().Style(row).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					ui.Text(t.Title).Style(s.FontWeight(s.Bold))
					ui.Text(t.URL).Style(muted, s.FontSize(11))
					ui.Show(t.Detail != "", func() {
						ui.Text(t.Detail).Style(muted, s.FontSize(11))
					})
				})
				ui.Text(t.Status).Style(muted, s.FontSize(12))
			})
		})
	})
}

func main() {
	a := newApp()
	var win *mygo.Window

	mygo.App.OnQuit(a.killTasks)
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
			Title:     "VidTrawl",
			Width:     680,
			Height:    540,
			MinWidth:  520,
			MinHeight: 380,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})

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
