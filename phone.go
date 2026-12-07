package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The app on a phone (Android, by MyGo 0.10; the same holds for an iPhone).
// The window is the screen, a phone's some 400 wide: the leaf has room for
// one column, the page's. So, in a window narrower than compactWidth:
//   - the places are a row at the window's foot (phoneTabs), each its
//     icon over its name, where the thumb is; the top row keeps the left
//     column's key, the search and the AI's spark (phoneTop), the one bar
//     is at the foot (phoneBar), the settings at the drawer's foot;
//   - the left column slides in over the page from the left
//     (mobile.Drawer), from its key, and goes as what it narrows to is
//     chosen (drawerSubject) or by a finger, a tap beside it or back;
//   - what is chosen (sheet) and a topic's panel cover the page, under a
//     row with the way back (sheetBack), which back also takes.
// What a phone cannot do is not offered there (onPhone): the screenshot,
// the shortcuts of the keyboard, the agents' hooks. Its updates are the
// package's own (apkupdate.go).

// apkURL is where the newest Android package is: beside the desktops'
// updates, under one name whatever the version (the workflow build's
// android-publish).
const apkURL = "https://github.com/wuyunyoujiduo-jpg/mindmap-models/releases/download/desktop-latest/MyMind.apk"

// compactWidth is the width under which the window is laid out as a
// phone's.
const compactWidth = 640

// onPhone tells whether the app runs on a phone or a tablet.
var onPhone = runtime.GOOS == "android" || runtime.GOOS == "ios"

// narrowLayout is whether the frame being built is laid out as a phone's
// (view sets it), for what has no app at hand (sheet).
var narrowLayout bool

// narrow tells whether the window is laid out as a phone's.
func (a *app) narrow() bool {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	return w < compactWidth
}

// phonePlaces are the places at the window's foot, with their icons: not
// 技能, the AI agents' skills, which are of the computers the agents run
// on (the user's, 0.107.1); a phone neither looks for them nor shows them
// (onPhone).
var phonePlaces = []struct {
	place      int
	name, icon string
}{{placeToday, "今天", "calendar"}, {placeMaps, "项目", "folder"}, {placeCollect, "收集", "layers"}}

// phoneTabs is the row of the places at the window's foot: on the
// window's gray under a hairline, the place shown in the accent.
func (a *app) phoneTabs() {
	c := ui.Current()
	t := c.Theme()
	now := a.place()
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Row().Key("phone-tabs").Style(s.Height(56), s.NoShrink(true), s.Width(s.Fill), s.Align(s.Stretch), s.Background(ground(t)), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Style(s.Padding(2, 6, 2)).Label("位置").
		Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, p := range phonePlaces {
				on := p.place == now
				b := ui.Column().Key("tab:"+p.name).Style(s.Grow(1), s.Basis(0), s.Gap(2), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Radius(radiusRow)).Label(p.name)
				b.OnClick(func() {
					a.later(func() { a.goPlace(p.place) })
				})
				press(b, 0.94)
				b.Children(func() {
					kubaiIconOf(p.icon, 26, on, true)
					txt := ui.Text(p.name).Style(s.FontSize(textCaption)).PassThrough(true)
					if on {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
						txt.Style(s.FontWeight(700)).Style(s.TextColor(s.Palette.Accent))
					} else {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						txt.Style(s.TextColor(s.Palette.TextMuted))
					}
				})
			}
		})
}

// goPlace shows a place, as its tab of the top row does.
func (a *app) goPlace(p int) {
	switch p {
	case placeToday:
		a.goToday()
	case placeMaps:
		a.showProjects()
	case placeCollect:
		a.goCollect()
	}
}

// phoneDrawer is the left column of the place shown, slid in over the
// page while a.drawer: it goes once what it shows has changed, a list, a
// map or a kind chosen in it, so that the page is seen; a folder opened
// in the directory keeps it.
func (a *app) phoneDrawer() {
	c := ui.Current()
	if a.presenting {
		a.drawer = false
	}
	now := a.drawerSubject()
	if a.drawer && a.drawerWas != "" && now != a.drawerWas {
		a.drawer = false
	}
	a.drawerWas = ""
	if a.drawer {
		a.drawerWas = now
	}
	if drawerChosenAgain { // the row of what the page shows, tapped: the drawer has done its work too
		drawerChosenAgain, a.drawer = false, false
	}
	mobile.Drawer(&a.drawer, mobile.DrawerOptions{Width: drawerWidth}, func() {
		// It is drawn over the system's bars: what it holds is under them.
		// TODO(mygo 1.0): c.SafeArea() returns a ui.Reader[ui.Insets] in 1.0: read it with Get in a binding to follow it
		top, _, bottom, _ := c.SafeArea()
		// TODO(mygo 1.0): .Background(cardColor(c.Theme())) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("drawer").Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(cardColor(c.Theme()))).Style(s.Padding(top, 0, bottom)).Children(func() {
			ui.Column().Key("side").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Children(func() { a.sideColumn() })
			a.drawerFoot()
		})
	})
}

// drawerChosenAgain is set by a row of the left column chosen already and
// tapped: the drawer goes as for another, which it did not, the user's
// tap doing nothing seen (0.108.11).
var drawerChosenAgain bool

// drawerWidth is the left column's width on a phone, wider than beside a
// page: it is over the page, and a finger is broader than a pointer.
const drawerWidth = 288

// sideColumn is the left column of the place shown.
func (a *app) sideColumn() {
	switch a.place() {
	case placeMaps:
		a.mapTree()
	case placeToday:
		a.todaySide()
	case placeSkills:
		a.skillsSide()
	default:
		a.libSide()
	}
}

// sideWidthNow is the left column's width: in the drawer on a phone, else
// beside the page.
func sideWidthNow() float32 {
	if narrowLayout {
		return drawerWidth
	}
	return sideWidthOf
}

// drawerSubject is what the left column narrows the page to: when it
// changes, the drawer has done its work.
func (a *app) drawerSubject() string {
	return fmt.Sprint(a.place(), a.tasks.view, a.tasks.onMap, a.path, a.projFolder,
		a.libKind, a.libCat, a.libTag, a.libReview, a.skills.side, a.skills.tool)
}

// sheetBack is the row over what is chosen when it covers the page on a
// phone: the way back to the page. Escape, and so back, puts it away as
// each page has it do beside the page.
func sheetBack(close func()) { sheetBackTo("返回", close) }

// sheetBackTo is sheetBack saying where it goes back to.
func sheetBackTo(to string, close func()) {
	c := ui.Current()
	t := c.Theme()
	ui.Row().Key("sheet-back").Style(s.Height(44), s.Padding(0, 8), s.NoShrink(true), s.Align(s.Center), s.BorderColor(hairline(t)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		b := ui.Row().Key("back").Style(s.Height(36), s.Padding(0, 10, 0, 4), s.Gap(2), s.Radius(radiusRow), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(to)
		b.OnClick(func() {
			close()
		})
		press(b, 0.96)
		b.Children(func() {
			glyph(iconBack, 18, s.Palette.Accent)
			ui.Text(to).Style(s.FontSize(textTitle), s.TextColor(s.Palette.Accent)).PassThrough(true)
		})
	})
}

// drawerFoot is the drawer's foot: how the sync stands, which opens its
// settings, and the settings, which a phone's top row has no room for.
func (a *app) drawerFoot() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("drawer-foot").Style(s.Padding(6, 10, 8)).Style(s.Gap(1), s.NoShrink(true), s.Width(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.syncReady() {
			ink := s.Palette.TextMuted
			if a.syncErr != "" {
				ink = s.Palette.Danger
			}
			row := ui.Row().Key("sync").Style(s.Height(44), s.Padding(0, 12), s.Gap(12), s.Radius(radiusRow), s.Align(s.Center), s.Width(s.Fill), s.Cursor(s.CursorPointer)).Label("同步：" + a.syncLabel())
			row.OnClick(func() {
				a.later(a.openSyncSettings)
			})
			row.Children(func() {
				glyph(iconCloud, 18, ink)
				ui.Text("GitHub "+a.syncLabel()).Style(s.FontSize(textSmall), s.TextColor(ink)).PassThrough(true)
			})
		}
		sideRow("settings", "设置", "", false, sideIcon("settings")).OnClick(func() {
			a.later(a.openSettings)
		})
	})
}

// phoneTop is a place's row of keys on a phone, over its page: the left
// column's, and at the right the search of everything and the AI's spark
// (the settings are at the drawer's foot, the one bar at the window's,
// phoneBar).
func (a *app) phoneTop() {
	ui.Row().Key("phone-top").Style(s.Height(44), s.Padding(0, 8), s.Gap(4), s.Align(s.Center), s.NoShrink(true), s.Width(s.Fill)).Children(func() {
		// TODO(mygo 1.0): this handler changes a.drawer, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		kubaiKey("sidebar", "侧栏", "侧栏", a.drawer, true).OnClick(func() {
			a.drawer = !a.drawer
		})
		ui.Spacer()
		if a.place() == placeMaps {
			iconButton(iconPlus, "新建", "新建导图或文件夹", 34, true).Menu(func(m *ui.Menu) {
				if m.Item("新建导图").Chosen() {
					a.later(func() { a.newMapIn(cmpOr(a.projFolder, a.dir)) })
				}
				if m.Item("从模板新建…").Chosen() {
					a.templatesOpen = true
				}
				if m.Item("新建文件夹").Chosen() {
					a.later(func() { a.newFolder(cmpOr(a.projFolder, a.dir)) })
				}
			})
		}
		kubaiKey("search", "搜索全部", "搜索导图、主题、随记和资料", false, true).OnClick(func() {
			a.later(func() { a.openPalette(paletteAll) })
		})
		// TODO(mygo 1.0): this handler changes a.aiOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		kubaiKey("sparkles", "AI 助手", "问 AI：问问导图和资料里的内容", a.aiOpen, false).OnClick(func() {
			a.aiOpen = !a.aiOpen
		})
	})
}

// phoneBar is the one bar on a phone: a line at the window's foot, over
// the places, where the thumb is, saying what a line is kept as there (a
// task on 今天, else a note of 随记; barTask). A tap grows it upward where
// it is into the card to write in, its tools and what it is kept as, the
// keyboard under it and the places put away meanwhile (view): not a
// sheet over a dimmed page, which the user found not good to look at.
// A tap beside it with nothing written puts it back.
func (a *app) phoneBar() {
	text := strings.TrimSpace(a.homeDraft)
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("phone-bar-room").Style(s.Padding(4, 12, 8)).Style(s.Gap(8), s.NoShrink(true), s.Width(s.Fill)).Children(func() {
		a.listeningLine()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.barOpen {
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			card := ui.Column().Key("phone-bar-open").Style(s.Gap(8), s.Width(s.Fill)).
				Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 12}})
			// TODO(mygo 1.0): PressedOutside() is gone: run the code in .OnPressOutside(func() { … })
			if card.PressedOutside() && text == "" {
				a.barOpen = false
			}
			card.Children(func() { a.barCard(text) })
			return
		}
		hint, kind := "记一条随记、加任务…", "随记"
		if a.barTask(text) {
			hint, kind = "加任务，如「明天 9点 写周报」", "任务"
		}
		if text != "" {
			hint = text // what was written and not kept, waiting
		}
		ui.Row().Key("phone-bar-line").Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			line := captureBox("phone-bar").Style(s.MinHeight(46), s.Radius(radiusCard), s.Cursor(s.CursorText), s.Grow(1), s.MinWidth(0)).Label("记一条随记或任务")
			// TODO(mygo 1.0): this handler changes a.barOpen, a.writeRefocus, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			line.OnClick(func() {
				a.barOpen, a.writeRefocus = true, "home-line"
			})
			line.Children(func() {
				glyph(iconPlus, 15, s.Palette.Accent)
				txt := ui.Text(hint).Style(s.FontSize(textTitle), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
				if text == "" {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					txt.Style(s.TextColor(s.Palette.TextMuted))
				}
				pill(kind, s.Palette.Accent.Alpha(0.1), s.Palette.Accent)
			})
			a.micKey() // a thought said (voice.go)
		})
	})
}

// phoneWeek is 日程's strip on a phone, over the hours of the day shown:
// the seven days of its week, each its weekday, its date and its word of
// the Chinese calendar, the day shown on the accent's tint, today in the
// accent, a day of rest on the rest's ground (restFill); the weeks before
// and after at its ends.
func (a *app) phoneWeek() {
	c := ui.Current()
	t := c.Theme()
	now := today(a.now())
	start := a.weekOf(a.tasks.day)
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Row().Key("phone-week").Style(s.Padding(2, 4, 8)).Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true), s.Width(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		// TODO(mygo 1.0): this handler changes a.tasks.day, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		iconButton(iconBack, "上一周", "上一周", 28, true).OnClick(func() {
			a.tasks.day = a.tasks.day.AddDate(0, 0, -7)
		})
		for i := range 7 {
			d := start.AddDate(0, 0, i)
			on, isToday := sameDay(d, a.tasks.day), sameDay(d, now)
			cell := ui.Column().Key(i).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(6, 0), s.Gap(1), s.Radius(10), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(fmt.Sprintf("%d月%d日", d.Month(), d.Day()))
			switch {
			case on:
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				cell.Style(s.Background(s.Palette.Accent.Alpha(0.1)))
			case restDay(d):
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				cell.Style(s.Background(restFill(t)))
			}
			cell.OnClick(func() {
				a.tasks.day = d
			})
			press(cell, 0.95)
			cell.Children(func() {
				ui.Text(weekdayName(d)[len("周"):]).Style(s.FontSize(textCaption-1), s.TextColor(s.Palette.TextMuted)).PassThrough(true)
				day := ui.Text(fmt.Sprint(d.Day())).Style(s.FontSize(17), s.FontFeatures("tnum")).PassThrough(true)
				if on || isToday {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
					day.Style(s.FontWeight(700)).Style(s.TextColor(s.Palette.Accent))
				}
				word, feast := lunarLabel(d)
				ink := faint(t)
				if feast {
					ink = t.Accent.MixOklab(t.Text, 0.2)
				}
				ui.Text(word).Style(s.FontSize(10), s.TextColor(ink), s.SingleLine(true)).PassThrough(true)
			})
		}
		iconButton(iconForward, "下一周", "下一周", 28, true).OnClick(func() {
			a.tasks.day = a.tasks.day.AddDate(0, 0, 7)
		})
	})
}

// phoneKinds are 收集's kinds as a row of chips under its head on a
// phone, where the left column is a drawer away: 全部, the kinds, and 星标;
// the one chosen on the accent's tint. The tags and the rest stay in the
// drawer.
func (a *app) phoneKinds() {
	c := ui.Current()
	t := c.Theme()
	counts := a.kindCounts()
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.NoShrink(true), s.Width(s.Fill)).Key("phone-kinds").Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Row().Key("chips").Style(s.Gap(8)).Style(s.Padding(2, 0, 10)).Children(func() {
			chip := func(key, name string, on bool, click func()) {
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				b := ui.Box().Key(key).Style(s.Height(32), s.Padding(0, 13), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(name).
					Transition(easeLook)
				if on { // the accent's breath and line; the others a key's face (0.114)
					// TODO(mygo 1.0): .InsetShadow is an attribute now: put s.InsetShadow(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					b.Style(s.Background(s.Palette.Accent.Alpha(0.1))).InsetShadow(0, 0, 0, 1, s.Palette.Accent.Alpha(0.45))
				} else {
					// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
					keyFace(b, t, false, b.Pressed())
				}
				b.OnClick(func() {
					a.later(click)
				})
				press(b, 0.96)
				b.Children(func() {
					txt := ui.Text(name).Style(s.FontSize(textBody), s.NoWrap(true)).PassThrough(true)
					if on {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
						txt.Style(s.FontWeight(700)).Style(s.TextColor(s.Palette.Accent))
					} else {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						txt.Style(s.TextColor(ink2(t)))
					}
				})
			}
			for _, k := range []struct {
				kind int
				name string
			}{{kindAll, "全部"}, {kindMemos, "随记"}, {kindLinks, "链接"}, {kindDocs, "文档"}, {kindImages, "图片"}, {kindVideos, "视频"}} {
				if k.kind == kindVideos && counts[k.kind] == 0 {
					continue
				}
				chip("kind:"+k.name, k.name, a.libKind == k.kind && a.libReview == reviewOff, func() {
					a.libKind, a.libReview, a.libSel = k.kind, reviewOff, ""
				})
			}
			chip("star", "★ 星标", a.libCat == "★", func() { a.libCat, a.libReview = toggled(a.libCat, "★"), reviewOff })
		})
	})
}

// phoneCanvasFoot is the foot of a map's canvas on a phone: with a topic
// chosen, its keys in a bar floating over the canvas, a finger's size
// each (a topic under it, one beside it, its words, a task, its details
// in the sheet from the foot); and a round key back to the middle. The
// zoom is the fingers'; the lenses and the rest are the desktop's.
func (a *app) phoneCanvasFoot() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.carry != "" { // a topic taken up: its ghost under the finger
		if n, _ := a.doc.Find(a.carry); n != nil {
			// TODO(mygo 1.0): .Left(a.carryAt[0] - 60) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(a.carryAt[1] - 44) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			lifted(ui.Box().Key("carried").Style(s.Position(s.Absolute), s.Left(a.carryAt[0]-60), s.Top(a.carryAt[1]-44), s.Width(120), s.Height(36), s.Padding(0, 12), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Background(cardColor(t))).PassThrough(true).Label("拿起的主题"), t).Children(func() {
				ui.Text(n.Title).Style(s.FontSize(textBody), s.FontWeight(700), s.SingleLine(true)).PassThrough(true)
			})
		}
		return
	}
	n, _ := a.selectedNode()
	bar := n != nil && a.editing == "" && len(a.multi) == 0 && !a.lensQuiet
	foot := float32(16)
	if bar {
		foot = 88
	}
	home := lifted(ui.Box().Key("recenter").Style(s.Position(s.Absolute), s.Right(14), s.Bottom(foot), s.Radius(22), s.Align(s.Center), s.Justify(s.Center), s.Background(cardColor(t)), s.Cursor(s.CursorPointer)).Style(s.Width(44), s.Height(44)).
		Label("回到中心"), t)
	home.OnClick(func() {
		a.recenter()
	})
	press(home, 0.94)
	home.Children(func() { glyph(iconTarget, 18, ink2(t)) })
	if !bar {
		return
	}
	task := "任务"
	if n.Task != nil {
		task = "取消任务"
	}
	keys := []struct {
		name string
		ic   icon
		do   func()
	}{
		{"子主题", iconPlus, a.addChild},
		{"同级", iconLevels, a.addSibling},
		{"改字", iconPencil, func() { a.startEdit(n.ID) }},
		{task, iconCheck, func() { a.toggleTask(n) }},
		{"详情", iconPanel, func() { a.panelSheet = true }},
	}
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	lifted(ui.Row().Key("phone-node-bar").Style(s.Position(s.Absolute), s.Left(12), s.Right(12), s.Bottom(16), s.Height(62), s.Padding(0, 4), s.Radius(16), s.Align(s.Center), s.Background(cardColor(t))).Label("主题操作"), t).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{Y: 16}}).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, k := range keys {
			b := ui.Column().Key(k.name).Style(s.Grow(1), s.Basis(0), s.Height(54), s.Gap(3), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(k.name)
			b.OnClick(func() {
				a.later(k.do)
			})
			press(b, 0.94)
			b.Children(func() {
				ink := s.Palette.Text
				if k.name == "详情" {
					ink = s.Palette.Accent
				}
				glyph(k.ic, 18, ink)
				ui.Text(k.name).Style(s.FontSize(textCaption-1), s.TextColor(ink)).PassThrough(true)
			})
		}
		// The rest of what is done to a topic, in a short menu over the key
		// (topicMoreMenu).
		look := phoneMenuLook()
		look.At, look.Self = s.AnchorTopEnd, s.AnchorBottomEnd // over the key, at the bar's end
		more := ui.Column().Key("更多").Style(s.Grow(1), s.Basis(0), s.Height(54), s.Gap(3), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label("更多").
			PopoverMenuButton(a.topicMoreMenu(n), look)
		press(more, 0.94)
		more.Children(func() {
			glyph(iconMore, 18, s.Palette.Text)
			ui.Text("更多").Style(s.FontSize(textCaption - 1)).PassThrough(true)
		})
	})
}

// fingerPan moves the canvas with a finger dragging its blank: the map
// follows the finger, as a list follows it, and a finger landing stops a
// glide. (A topic does the same, carryTopic.)
func (a *app) fingerPan(el ui.Element, cam *camera) {
	if dx, dy, pressed := el.Dragged(); pressed {
		a.panBy(cam, dx, dy, el)
	}
}

// panBy moves the canvas by what a finger pressing el moved since the
// last frame, keeping how fast for the glide after it lets go.
func (a *app) panBy(cam *camera, dx, dy float32, el ui.Element) {
	if !a.panning || a.panSeen < a.frameN-1 { // a finger landing
		a.glide, a.panV = [2]float32{}, [2]float32{}
	}
	cam.X += dx
	cam.Y += dy
	if vx, vy := el.DragVelocity(); vx != 0 || vy != 0 {
		a.panV = [2]float32{vx, vy}
	}
	a.panning, a.panSeen = true, a.frameN
}

// panGlide carries the canvas on after a flick, slowing as a list does,
// and stops it when slow. A pan let go is one no frame since moved.
func (a *app) panGlide(cam *camera) {
	c := ui.Current()
	if a.panning && a.panSeen < a.frameN-1 {
		a.panning = false
		if math.Hypot(float64(a.panV[0]), float64(a.panV[1])) > 250 {
			a.glide = a.panV
		}
		a.panV = [2]float32{}
	}
	if a.glide == [2]float32{} || a.noMotion {
		a.glide = [2]float32{}
		return
	}
	const step = 1.0 / 60
	cam.X += a.glide[0] * step
	cam.Y += a.glide[1] * step
	a.glide[0] *= 0.93
	a.glide[1] *= 0.93
	if math.Hypot(float64(a.glide[0]), float64(a.glide[1])) < 30 {
		a.glide = [2]float32{}
	}
	// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
	c.Invalidate()
}

// carryTopic is a topic under a finger on a phone: held still for half a
// second (a long press) it is taken up, its ghost following the finger
// and the topic it would go under outlined, and let go there it goes
// under it, said with 撤销; a finger that moves at once pans the map.
// The desktop's drag of a topic (Drag) would hold every finger on a topic
// till a long press, so that the map could not be panned from one.
func (a *app) carryTopic(el ui.Element, n *model.Node, box layout.Rect, cam *camera) {
	c := ui.Current()
	z := cam.Zoom
	// Asked every frame, so that MyGo hands the topic a finger's moves,
	// and, held still, its moves after (rather than scrolling what is
	// under it, or taking the press for a long press of its own, which
	// would leave no move to carry the topic by).
	dx, dy, pressed := el.Dragged()
	if !pressed {
		if a.hold.id == n.ID {
			a.hold.id = ""
		}
		if a.carry == n.ID { // let go
			id, to := n.ID, a.carryOver
			a.carry, a.carryOver = "", ""
			if to != "" {
				a.later(func() { a.carryDrop(id, to) })
			}
		}
		return
	}
	if a.hold.id != n.ID { // a finger landing on it
		a.hold.id, a.hold.at, a.hold.moved = n.ID, c.Now(), false
	}
	switch {
	case a.carry == n.ID:
		a.carryAt[0] += dx
		a.carryAt[1] += dy
		a.carryOver = a.nodeAt((a.carryAt[0]-cam.X)/z, (a.carryAt[1]-cam.Y)/z, n)
	case dx != 0 || dy != 0:
		a.hold.moved = true
		a.panBy(cam, dx, dy, el)
	case !a.hold.moved && a.carry == "" && c.Now().Sub(a.hold.at) >= carryAfter:
		a.carry, a.carryOver = n.ID, ""
		a.carryAt = [2]float32{cam.X + (box.X+box.W/2)*z, cam.Y + (box.Y+box.H/2)*z}
		a.selected, a.multi = n.ID, nil
		a.glide = [2]float32{}
	case !a.hold.moved:
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate() // till the half second is up
	}
}

// carryAfter is how long a finger holds a topic still to take it up: a
// long press's, as the systems have it.
const carryAfter = 500 * time.Millisecond

// carryDrop puts a topic a finger carried under the topic it was let go
// over, and says so with the way back.
func (a *app) carryDrop(id, to string) {
	n, _ := a.doc.Find(id)
	t, _ := a.doc.Find(to)
	if n == nil || t == nil {
		return
	}
	edits := a.edits
	a.moveNode(id, to)
	if a.edits != edits {
		a.tellUndo("已移到「"+t.Title+"」下", a.stepBack())
	}
}

// phonePage is on a phone what a window over the page is on a desktop
// (modal): a page of its own over the place's, under a row with the way
// back, which back and Escape take too. A window there ran past the
// screen's edge with what it held, the user saw (0.108.1).
func phonePage(key string, open *bool, fn func()) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !*open {
		return ui.Box().Key(key).Style(s.Width(0), s.Height(0))
	}
	t := c.Theme()
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	page := ui.Column().Key(key).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(40), s.Background(cardColor(t))).
		Transition(ui.ElementTransition{Animation: &springMove, Enter: &ui.Motion{X: 24}})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	ui.Shortcut(0, ui.KeyEscape, func() {
		*open = false
	})
	page.Children(func() {
		sheetBack(func() { *open = false })
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("body").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Style(s.Padding(12, pagePad(), 0)).Children(fn)
	})
	return page
}

// phoneCovered tells whether what is shown on a phone is a page of its
// own over the place's, with no row of keys, bar nor places round it: a
// clip, read at length, as the draft has it.
func (a *app) phoneCovered() bool {
	return narrowLayout && a.libOpen && a.place() == placeCollect && !a.growShown() && a.lib.Find(a.libSel) != nil
}

// topicMoreMenu is a topic's 更多 on a phone: what its bar has not, as a
// short menu above the key, drawn in the app's look (phoneMenuLook). The
// desktop's menu, laid out by Android, put each submenu's every row in one
// list past the screen's foot (0.108.5); then a sheet from the foot rose
// under the finger that had tapped and went with it, showing a moment and
// nothing (the user's, 0.108.11).
func (a *app) topicMoreMenu(n *model.Node) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		depth := max(len(a.shownDoc().Path(n.ID))-1, 0)
		if a.doc.IsFloating(n.ID) {
			depth++
		}
		// Six, the user's (0.108.5): what a phone does to a topic now and
		// then, with neither the bar's (子主题, 同级, 改字, 任务, 详情, where
		// its note, tags and links are) nor a desktop's (剪切, 聚焦此分支;
		// 图解 is among the views of 导图 ▼).
		if depth > 0 && m.Item("移到其他导图…").Chosen() {
			a.later(func() { a.openPalette(paletteMove) })
		}
		if len(n.Children) > 0 {
			label := "折叠下级"
			if n.Collapsed {
				label = "展开下级"
			}
			id := n.ID
			if m.Item(label).Chosen() {
				a.later(func() { a.toggleCollapse(id) })
			}
		}
		if m.Item("复制").Chosen() {
			a.later(func() { a.copyNodes(false) })
		}
		if m.Item("粘贴为子主题").Chosen() {
			a.later(func() { a.paste() })
		}
		if m.Item("AI 拆解成任务").Chosen() {
			a.later(a.aiBreakDown)
		}
		m.Separator()
		if m.Item("删除").Danger().Disabled(depth == 0).Chosen() {
			a.later(a.deleteSelection)
		}
	}
}

// phoneBack is Android's back on a phone where nothing open takes it
// (MyGo hands it to Escape, then to the back key, and leaves the app when
// neither is taken): a map goes back to the place it was opened from, a
// clip's page to 收集. It left the app from a map (the user's, 0.108.5).
func (a *app) phoneBack() {
	if a.libOpen {
		a.backTo = a.place() // where a map opened now is gone back to
	}
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch {
	case a.phoneCovered():
		// TODO(mygo 1.0): this handler changes a.libSel, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Shortcut(0, ui.KeyBack, func() {
			a.libSel = ""
		})
	case a.libOpen && a.barOpen: // the bar open goes back to its line, what is written kept
		// TODO(mygo 1.0): this handler changes a.barOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ui.Shortcut(0, ui.KeyEscape, func() {
			a.barOpen = false
		})
	case a.libOpen && (a.place() != placeToday || a.tasks.view != tasksToday || a.tasks.onMap != ""):
		// A place or a list other than today's goes back to it, and from
		// there out of the app, as Android's apps with places at their
		// foot do: back on 项目 left the app (0.108.8).
		ui.Shortcut(0, ui.KeyBack, func() {
			a.later(func() {
				a.goPlace(placeToday)
				a.tasks.view, a.tasks.onMap = tasksToday, ""
			})
		})
	case !a.libOpen && a.doc != nil && !a.presenting && a.editing == "":
		ui.Shortcut(0, ui.KeyBack, func() {
			to := a.backTo
			a.later(func() {
				if to == placeToday || to == placeCollect {
					a.goPlace(to)
					return
				}
				a.showProjects()
			})
		})
	}
}

// phoneMenuLook is a menu's look on a phone, drawn in the window (view
// sets every menu so): a card of the app's corners, rows a finger's height.
func phoneMenuLook() ui.PopoverMenuButtonOptions {
	return ui.PopoverMenuButtonOptions{
		Panel: func(panel ui.Element) { panel.Style(s.Radius(14)).Style(s.Padding(6)).Style(s.MinWidth(176)) },
		Item:  func(item ui.Element) { item.Style(s.Padding(11, 14)).Style(s.Radius(10)) },
	}
}

// fingerRow is the least height of a small row that is tapped (a link's,
// 前往 a topic) on a phone, and fingerPad what pads a small word tapped
// to it: a row of 16 was a tap missed (the taps' sweep, 0.108.11).
func fingerRow() float32 {
	if narrowLayout {
		return 36
	}
	return 0
}

func fingerPad() float32 {
	if narrowLayout {
		return 10
	}
	return 0
}
