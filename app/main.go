package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14), s.Gap(10))
	muted = s.TextColor(s.Palette.TextMuted)
	row   = s.Of(s.Width(s.Fill), s.Padding(8), s.Gap(10))
)

func (a *app) view() {
	a.ctx = ui.Current()
	a.apiOnce.Do(a.startAPI)

	ui.Column().Style(page).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			ui.TextInput(a.draft).
				Placeholder("粘贴 m3u8 链接").
				OnSubmit(func() { a.addFromDraft() }).
				Style(s.Width(s.Fill)).
				AutoFocus()
			ui.PrimaryButton("下载").OnClick(func() { a.addFromDraft() })
		})

		ui.Show(func() bool { return a.notice.Get() != "" }, func() {
			ui.Text(a.notice).Style(muted, s.FontSize(11))
		})

		ui.Show(func() bool { return len(a.tasks.Get()) == 0 }, func() {
			ui.Text("粘贴 m3u8 链接，点击下载。").Style(muted, s.FontSize(12))
		})

		ui.For(a.tasks, func(t Task) string { return t.ID }, func(t Task) {
			ui.Row().Style(row).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					ui.Text(t.Title).Style(s.FontWeight(s.Bold), s.FontSize(13))
					ui.Text(t.Status).Style(muted, s.FontSize(11))
					ui.Show(t.Detail != "", func() {
						ui.Text(t.Detail).Style(muted, s.FontSize(11))
					})
				})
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
			Width:     520,
			Height:    360,
			MinWidth:  420,
			MinHeight: 240,
			StateKey:  "main-v2",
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
