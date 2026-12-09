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
	icon  = s.Of(
		s.Width(36), s.Height(36), s.Radius(9),
		s.Background(s.Palette.Border),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	)
)

const (
	mainWidth       = 520
	mainRowHeight   = 76
	mainVisibleRows = 5
	mainHeader      = 70
	mainMinHeight   = 180
)

// mainContentHeight fits up to mainVisibleRows rows; more rows scroll.
func mainContentHeight(n int) int {
	if n > mainVisibleRows {
		n = mainVisibleRows
	}
	h := mainHeader + n*mainRowHeight
	if n == 0 {
		h = 120
	}
	if h < mainMinHeight {
		h = mainMinHeight
	}
	return h
}

func (a *app) resizeMain(n int) {
	if a.win == nil {
		return
	}
	h := mainContentHeight(n)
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

		ui.List(a.tasks, func(t Task) string { return t.ID }, func(t Task, _ ui.ListRow) {
			ui.Row().Style(row).Children(func() {
				ui.Column().Style(icon).Children(func() {
					ui.Text("▶").Style(muted, s.FontSize(12))
				})
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					ui.Text(t.Title).Style(s.FontWeight(s.Bold), s.FontSize(13), s.MaxLines(1))
					ui.Text(t.Status).Style(muted, s.FontSize(11))
					ui.Show(t.Detail != "", func() {
						ui.Text(t.Detail).Style(muted, s.FontSize(11), s.MaxLines(1))
					})
				})
			})
		}).RowHeight(mainRowHeight).Overscan(4).Style(s.Grow(1))

		ui.Effect(func() {
			a.resizeMain(len(a.tasks.Get()))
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
			Width:     mainWidth,
			Height:    360,
			MinWidth:  420,
			MinHeight: mainMinHeight,
			StateKey:  "main-v2",
			Content:   ui.View(a.view),
		})
		a.win = win
		a.resizeMain(0)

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
