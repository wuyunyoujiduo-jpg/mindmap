package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The settings on a phone are its own, as its draft has them (the user's,
// 0.108.6: the parts as six pills over the page, its name said twice, and
// a block cut at the screen's side): a list of the parts, each a row that
// opens a page of its own, ‹ 设置 to come back, and the version at the
// list's foot, where it is looked for. A part's page scrolls as one; none
// holds what a computer's alone has (the ground, the menu bar, the
// shortcuts, the screenshot, the icons, the agents).

// settingsIcons are the parts' icons, of Kubai's.
var settingsIcons = map[string]string{"通用": "sliders", "资料整理": "sparkles", "备份": "save", "同步": "sync",
	"加密": "key-round", "连接": "plug", "AI 助手": "sparkles", "当前导图": "sitemap"}

// phoneSettings is the settings as a page of a phone's: the list of the
// parts while a.settingsHome, else the part a.settingsTab.
func (a *app) phoneSettings(tabs []string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !a.settingsOpen {
		ui.Box().Key("settings").Style(s.Width(0), s.Height(0))
		return
	}
	home := a.settingsHome
	back := func() {
		if home {
			a.settingsOpen = false
		} else {
			a.settingsHome = true
		}
	}
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	page := ui.Column().Key("settings").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(40), s.Background(cardColor(t))).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{X: 24}})
	ui.Shortcut(0, ui.KeyEscape, func // a phone's back: a part to the list, the list away
	() {
		back()
	})
	page.Children(func() {
		to := "返回"
		if !home {
			to = "设置"
		}
		sheetBackTo(to, back)
		name := "设置"
		if !home {
			name = tabs[a.settingsTab]
		}
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.ScrollView().Key("settings-page:"+name).Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill), s.Gap(22)).Style(s.Padding(14, 16, 30)).Label(name).Children(func() {
			ui.Text(name).Style(s.FontSize(30), s.FontWeight(700), s.LetterSpacing(-0.7), s.Margin(0, 4))
			if home {
				a.settingsList(tabs)
				a.updateSettings()
				return
			}
			a.settingsPart(tabs[a.settingsTab])
		})
	})
}

// settingsList is the list of the parts: what is set once, what keeps
// the maps, what reaches out; each with how it stands, said short.
func (a *app) settingsList(tabs []string) {
	c := ui.Current()
	at := func(name string) int {
		for i, n := range tabs {
			if n == name {
				return i
			}
		}
		return -1
	}
	open := func(name string) func() {
		return func() { a.settingsTab, a.settingsHome = at(name), false }
	}
	type part struct {
		name, says string
		tap        func()
	}
	libSays := "自动"
	if a.cfg.LibraryManual {
		libSays = "手动"
	}
	syncSays := "未设置"
	if a.syncReady() {
		syncSays = a.syncLabel()
	}
	backupSays := "未设置"
	if a.backupDir() != "" {
		backupSays = "每天"
	}
	vaultSays := "未开启"
	if a.vault.On() {
		vaultSays = "已开启"
	}
	groups := [][]part{
		{{"通用", "", open("通用")}, {"资料整理", libSays, open("资料整理")}},
		{{"同步", syncSays, open("同步")}, {"备份", backupSays, open("备份")}, {"加密", vaultSays, open("加密")}},
	}
	if onPhone { // 连接 holds the AI alone on a phone: its row opens it
		groups = append(groups, []part{{"AI 助手", providerModelName(a.cfg), func() {
			a.settingsOpen, a.aiOpen, a.ai.settings = false, true, true
			a.loadKeyDrafts()
		}}})
	} else {
		last := []part{{"连接", "", open("连接")}}
		if at("当前导图") >= 0 {
			last = append(last, part{"当前导图", "", open("当前导图")})
		}
		groups = append(groups, last)
	}
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for gi, g := range groups {
		raise(ui.Column().Key(fmt.Sprint("parts", gi)).Style(s.Radius(radiusCard), s.Width(s.Fill)), c.Theme()).Children(func() {
			for i, p := range g {
				navRow(settingsIcons[p.name], p.name, p.says, i == len(g)-1).OnClick(func() {
					p.tap()
				})
			}
		})
	}
}

// navRow is a row of a phone's list that opens a page: its icon, its
// name, how it stands, and a chevron; the line under it starts at its name.
func navRow(icon, name, says string, last bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	row := ui.Row().Key("nav:"+name).Style(s.Gap(12), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer)).Label(name)
	in := float32(14)
	if icon == "" { // in a block of rows, which has its own sides (rowsField)
		in = 0
	}
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	row.Style(s.Padding(0, 0, 0, in))
	press(row, 0.985)
	row.Children(func() {
		if icon != "" {
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(30), s.Height(30)).Style(s.Radius(8), s.Background(s.Palette.Accent.Alpha(0.1)), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).PassThrough(true).Children(func() {
				kubaiIcon(icon, 20, false)
			})
		}
		line := ui.Row().Style(s.MinHeight(52), s.Padding(0, in, 0, 0), s.Gap(8), s.Align(s.Center), s.Grow(1), s.MinWidth(0)).PassThrough(true)
		if !last {
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			line.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(hairline(t)))
		}
		line.Children(func() {
			ui.Text(name).Style(s.FontSize(textBody+1), s.Grow(1), s.Shrink(1), s.MinWidth(0))
			if says != "" {
				ui.Text(says).Style(s.FontSize(textBody), s.TextColor(s.Palette.TextMuted), s.MaxLines(1), s.Shrink(1), s.MinWidth(0))
			}
			glyph(iconForward, 14, faint(t))
		})
	})
	return row
}
