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
	w, _ := winSize(c)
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

// phoneTabs is the row of the places at the window's foot: on the white
// of the page under a hairline, its icons quiet and small, the place shown
// in the accent with a short bar of it at its top, as a row chosen in a
// left column has at its edge (0.116.1: a block of the window's gray
// under the page, the icons filled in lavender, were not restrained).
func (a *app) phoneTabs() {
	c := ui.Current()
	t := themeNow(c)
	now := a.place()
	ui.Row().Key("phone-tabs").Style(s.Height(56), s.NoShrink(true), s.Width(s.Fill), s.Align(s.Stretch), s.Background(cardColor(t)), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Style(s.Padding(0, 6, 2)).Label("位置").
		Children(func() {
			for _, p := range phonePlaces {
				on := p.place == now
				b := ui.Column().Key("tab:"+p.name).Style(s.Grow(1), s.Basis(0), s.Gap(2), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Radius(radiusRow)).Label(p.name)
				b.OnClick(func() {
					a.later(func() { a.goPlace(p.place) })
				})
				press(b, 0.94)
				b.Children(func() {
					if on {
						ui.Row().Key("bar").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(2), s.Justify(s.Center)).PassThrough(true).Children(func() {
							ui.Box().Style(s.Width(18), s.Height(2), s.Radius(1), s.Background(s.Palette.Accent)).PassThrough(true)
						})
					}
					kubaiIconOf(p.icon, 22, on, true)
					txt := ui.Text(p.name).Style(s.FontSize(textCaption)).PassThrough(true)
					if on {
						txt.Style(s.FontWeight(600)).Style(s.TextColor(s.Palette.Accent))
					} else {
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
	defer wrote(inPlace)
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
	mobile.Drawer(bind(&a.drawer), mobile.DrawerOptions{Width: drawerWidth}, func() {
		// It is drawn over the system's bars: what it holds is under them.
		safe := c.SafeArea().Get()
		top, bottom := safe.Top, safe.Bottom
		// A layer over the window, outside the root's input: it is observed
		// of its own (bridge.go), else a press in it was not seen held, the
		// views were made anew under the finger, and no row took a tap
		// (0.117.1: 设置 did nothing on the phone).
		observed(ui.Column().Key("drawer").Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(cardColor(themeNow(c)))).Style(s.Padding(top, 0, bottom))).Children(func() {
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
	t := themeNow(c)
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
	t := themeNow(c)
	ui.Column().Key("drawer-foot").Style(s.Padding(6, 10, 8)).Style(s.Gap(1), s.NoShrink(true), s.Width(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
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
				ui.Text(a.syncWhere()+" "+a.syncLabel()).Style(s.FontSize(textSmall), s.TextColor(ink)).PassThrough(true)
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
		kubaiKey("sidebar", "侧栏", "侧栏", a.drawer, true).OnClick(func() {
			defer wrote(inPlace)
			a.drawer = !a.drawer
		})
		ui.Spacer()
		if a.place() == placeMaps {
			withMenu(iconButton(iconPlus, "新建", "新建导图或文件夹", 34, true), "phone-new", func(m *ui.Menu) {
				m.Item("新建导图").OnClick(func() {
					defer touch()
					a.later(func() { a.newMapIn(cmpOr(a.projFolder, a.dir)) })
				})
				m.Item("从模板新建…").OnClick(func() {
					defer wrote(inWindows)
					defer touch()
					a.templatesOpen = true
				})
				m.Item("新建文件夹").OnClick(func() {
					defer touch()
					a.later(func() { a.newFolder(cmpOr(a.projFolder, a.dir)) })
				})
			})
		}
		kubaiKey("search", "搜索全部", "搜索导图、主题、随记和资料", false, true).OnClick(func() {
			a.later(func() { a.openPalette(paletteAll) })
		})
		kubaiKey("sparkles", "AI 助手", "问 AI：问问导图和资料里的内容", a.aiOpen, false).OnClick(func() {
			defer wrote(inAI)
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
	ui.Column().Key("phone-bar-room").Style(s.Padding(4, 12, 8)).Style(s.Gap(8), s.NoShrink(true), s.Width(s.Fill)).Children(func() {
		a.listeningLine()
		if a.barOpen {
			card := ui.Column().Key("phone-bar-open").Style(s.Gap(8), s.Width(s.Fill))
			card.OnPressOutside(func() {
				defer wrote(inLib)
				if text == "" {
					a.barOpen = false
					touch()
				}
			})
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
			line.OnClick(func() {
				defer wrote(inLib)
				a.barOpen, a.writeRefocus = true, "home-line"
			})
			line.Children(func() {
				glyph(iconPlus, 15, s.Palette.Accent)
				txt := ui.Text(hint).Style(s.FontSize(textTitle), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
				if text == "" {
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
	t := themeNow(c)
	now := today(a.now())
	start := a.weekOf(a.tasks.day)
	ui.Row().Key("phone-week").Style(s.Padding(2, 4, 8)).Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true), s.Width(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		iconButton(iconBack, "上一周", "上一周", 28, true).OnClick(func() {
			defer wrote(inTasks)
			a.tasks.day = a.tasks.day.AddDate(0, 0, -7)
		})
		for i := range 7 {
			d := start.AddDate(0, 0, i)
			on, isToday := sameDay(d, a.tasks.day), sameDay(d, now)
			cell := ui.Column().Key(i).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(6, 0), s.Gap(1), s.Radius(10), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(fmt.Sprintf("%d月%d日", d.Month(), d.Day()))
			switch {
			case on:
				cell.Style(s.Background(s.Palette.Accent.Alpha(0.1)))
			case restDay(d):
				cell.Style(s.Background(restFill(t)))
			}
			cell.OnClick(func() {
				defer wrote(inTasks)
				a.tasks.day = d
			})
			press(cell, 0.95)
			cell.Children(func() {
				ui.Text(weekdayName(d)[len("周"):]).Style(s.FontSize(textCaption-1), s.TextColor(s.Palette.TextMuted)).PassThrough(true)
				day := ui.Text(fmt.Sprint(d.Day())).Style(s.FontSize(17), s.FontFeatures("tnum")).PassThrough(true)
				if on || isToday {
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
			defer wrote(inTasks)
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
	t := themeNow(c)
	counts := a.kindCounts()
	scrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.NoShrink(true), s.Width(s.Fill)).Key("phone-kinds").Children(func() {
		ui.Row().Key("chips").Style(s.Gap(8)).Style(s.Padding(2, 0, 10)).Children(func() {
			chip := func(key, name string, on bool, click func()) {
				b := ui.Box().Key(key).Style(s.Height(32), s.Padding(0, 13), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label(name).
					Style(easeLook)
				if on { // the accent's breath and line; the others a key's face (0.114)
					b.Style(s.Background(s.Palette.Accent.Alpha(0.1))).Style(s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: s.Palette.Accent.Alpha(0.45), Inset: true}))
				} else {
					keyFace(b, t, false)
				}
				b.OnClick(func() {
					a.later(click)
				})
				press(b, 0.96)
				b.Children(func() {
					txt := ui.Text(name).Style(s.FontSize(textBody), s.NoWrap(true)).PassThrough(true)
					if on {
						txt.Style(s.FontWeight(700)).Style(s.TextColor(s.Palette.Accent))
					} else {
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
					defer wrote(inLib)
					a.libKind, a.libReview, a.libSel = k.kind, reviewOff, ""
				})
			}
			chip("star", "★ 星标", a.libCat == "★", func() { defer wrote(inLib); a.libCat, a.libReview = toggled(a.libCat, "★"), reviewOff })
		})
	})
}

// phoneFootKey is what of the hot fields the keys over a phone's canvas
// show: the topic chosen (as it is: a task or not), the one written in,
// many chosen, a lens quiet. The topic carried is the net's (carry).
func (a *app) phoneFootKey() any {
	return [5]any{a.selected, a.editing, len(a.multi), a.lensQuiet, a.edits}
}

// phoneCanvasFoot is the foot of a map's canvas on a phone: with a topic
// chosen, its keys in a bar floating over the canvas, a finger's size
// each (a topic under it, one beside it, its words, a task, its details
// in the sheet from the foot); and a round key back to the middle. The
// zoom is the fingers'; the lenses and the rest are the desktop's.
func (a *app) phoneCanvasFoot() {
	c := ui.Current()
	t := themeNow(c)
	if a.carry != "" { // a topic taken up: its ghost under the finger
		if n, _ := a.doc.Find(a.carry); n != nil {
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
		{"详情", iconPanel, func() { defer wrote(inPlace); a.panelSheet = true }},
	}
	lifted(ui.Row().Key("phone-node-bar").Style(s.Position(s.Absolute), s.Left(12), s.Right(12), s.Bottom(16), s.Height(62), s.Padding(0, 4), s.Radius(16), s.Align(s.Center), s.Background(cardColor(t))).Label("主题操作"), t).Children(func() {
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
		look := phoneMenuLook("topic-more")
		look.Placement = ui.Placement{Side: ui.SideTop, Align: s.End} // over the key, at the bar's end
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
	onPointer(el, func(ev ui.PointerEvent) { a.panPointer(ev, cam) })
}

// panPointer pans the canvas by a finger's press, moves and release.
// Nothing is made anew while it is held (bridge.go's held): the map shows
// moved by canvasPan as the finger moves, and is put there as it lets go,
// gliding on after a flick.
func (a *app) panPointer(ev ui.PointerEvent, cam *camera) {
	defer wrote(inMap)
	switch ev.Kind {
	case ui.PointerPress:
		a.stopGlide(cam) // a finger landing stops a glide
		a.panning, a.panLast, a.panAt, a.panV = true, ev.Window, time.Now(), [2]float32{}
	case ui.PointerMove:
		if !a.panning {
			return
		}
		dx, dy := ev.Window.X-a.panLast.X, ev.Window.Y-a.panLast.Y
		now := time.Now()
		if dt := float32(now.Sub(a.panAt).Seconds()); dt > 0 {
			// How fast, a little smoothed: the glide after a flick goes by it.
			a.panV = [2]float32{0.6*dx/dt + 0.4*a.panV[0], 0.6*dy/dt + 0.4*a.panV[1]}
		}
		a.panLast, a.panAt = ev.Window, now
		p := canvasPan.Peek()
		canvasPan.Set(ui.Point{X: p.X + dx, Y: p.Y + dy})
	case ui.PointerRelease, ui.PointerCancel:
		if !a.panning {
			return
		}
		a.panning = false
		v := a.panV
		a.panV = [2]float32{}
		if time.Since(a.panAt) < 80*time.Millisecond && math.Hypot(float64(v[0]), float64(v[1])) > 250 && !a.noMotion {
			a.glideOn(cam, v)
			return
		}
		a.commitPan(cam)
		touch()
	}
}

// commitPan puts the canvas where it shows moved: the camera takes the
// pan shown, which goes back to none.
func (a *app) commitPan(cam *camera) {
	defer wrote(inMap | inLib)
	p := canvasPan.Peek()
	cam.X += p.X
	cam.Y += p.Y
	canvasPan.Set(ui.Point{})
}

// glideOn carries the canvas on after a flick, slowing as a list does,
// and stops it when slow: moved by canvasPan, a step every frame, and
// the camera set where it stops.
func (a *app) glideOn(cam *camera, v [2]float32) {
	defer wrote(inMap)
	c := redrawCtx.Load()
	if c == nil {
		a.commitPan(cam)
		return
	}
	a.glide = v
	const step = 1.0 / 60
	var next func()
	next = func() {
		defer wrote(inMap)
		if a.glide == [2]float32{} { // stopped (stopGlide)
			return
		}
		p := canvasPan.Peek()
		canvasPan.Set(ui.Point{X: p.X + a.glide[0]*step, Y: p.Y + a.glide[1]*step})
		a.glide[0] *= 0.93
		a.glide[1] *= 0.93
		if math.Hypot(float64(a.glide[0]), float64(a.glide[1])) < 30 {
			a.glide = [2]float32{}
			a.commitPan(cam)
			touch()
			return
		}
		c.After(16*time.Millisecond, next)
	}
	next()
}

// stopGlide stops a glide where it is.
func (a *app) stopGlide(cam *camera) {
	defer wrote(inMap)
	if a.glide != [2]float32{} {
		a.glide = [2]float32{}
		a.commitPan(cam)
	}
}

// panGlide was the glide's step at each frame: it goes by itself now
// (glideOn). The canvas still calls it as it is made.
func (a *app) panGlide(cam *camera) {}

// carryTopic is a topic under a finger on a phone: held still for half a
// second (a long press) it is taken up, its ghost following the finger
// and the topic it would go under outlined, and let go there it goes
// under it, said with 撤销; a finger that moves at once pans the map.
// The desktop's drag of a topic (Drag) would hold every finger on a topic
// till a long press, so that the map could not be panned from one. What
// moves under the finger shows by carryLive, the views made anew as it
// lets go.
func (a *app) carryTopic(el ui.Element, n *model.Node, box layout.Rect, cam *camera) {
	c := ui.Current()
	z := cam.Zoom
	id := n.ID
	onPointer(el, func(ev ui.PointerEvent) {
		defer wrote(inMap)
		switch ev.Kind {
		case ui.PointerPress: // a finger landing on it
			a.hold.id, a.hold.at, a.hold.moved, a.hold.from = id, time.Now(), false, ev.Window
			a.panPointer(ev, cam)
			c.After(carryAfter, func() {
				defer wrote(inMap)
				if a.hold.id != id || a.hold.moved || a.carry != "" || !held() {
					return
				}
				a.carry, a.carryOver = id, ""
				a.carryAt = [2]float32{cam.X + (box.X+box.W/2)*z, cam.Y + (box.Y+box.H/2)*z}
				a.selected, a.multi = id, nil
				a.panning = false
				carryMoved()
			})
		case ui.PointerMove:
			if a.carry == id {
				dx, dy := ev.Window.X-a.panLast.X, ev.Window.Y-a.panLast.Y
				a.panLast = ev.Window
				a.carryAt[0] += dx
				a.carryAt[1] += dy
				a.carryOver = a.nodeAt((a.carryAt[0]-cam.X)/z, (a.carryAt[1]-cam.Y)/z, n)
				carryMoved()
				return
			}
			if !a.hold.moved && math.Hypot(float64(ev.Window.X-a.hold.from.X), float64(ev.Window.Y-a.hold.from.Y)) > 4 {
				a.hold.moved = true
			}
			if a.hold.moved {
				a.panPointer(ev, cam)
			}
		case ui.PointerRelease, ui.PointerCancel:
			a.hold.id = ""
			if a.carry == id { // let go
				to := a.carryOver
				a.carry, a.carryOver = "", ""
				carryMoved()
				if to != "" && ev.Kind == ui.PointerRelease {
					a.carryDrop(id, to)
				}
				touch()
				return
			}
			a.panPointer(ev, cam)
		}
	})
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
	if !*open {
		return ui.Box().Key(key).Style(s.Width(0), s.Height(0))
	}
	t := themeNow(c)
	page := ui.Column().Key(key).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(40), s.Background(cardColor(t)))
	ui.Shortcut(0, ui.KeyEscape, func() {
		defer wroteAt(open)
		*open = false
		touch()
	})
	page.Children(func() {
		sheetBack(func() { defer wroteAt(open); *open = false })
		ui.Column().Key("body").Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Style(s.Padding(12, pagePad(), 0)).Children(fn)
	})
	return page
}

// phoneCovered tells whether what is shown on a phone is a page of its
// own over the place's, with no row of keys, bar nor places round it: a
// clip, read at length, as the draft has it.
func (a *app) phoneCovered() bool {
	defer wrote(inLib | inMemo)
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
		if depth > 0 {
			m.Item("移到其他导图…").OnClick(func() {
				defer touch()
				a.later(func() { a.openPalette(paletteMove) })
			})
		}
		if len(n.Children) > 0 {
			label := "折叠下级"
			if n.Collapsed {
				label = "展开下级"
			}
			id := n.ID
			m.Item(label).OnClick(func() {
				defer touch()
				a.later(func() { a.toggleCollapse(id) })
			})
		}
		m.Item("复制").OnClick(func() {
			defer touch()
			a.later(func() { a.copyNodes(false) })
		})
		m.Item("粘贴为子主题").OnClick(func() {
			defer touch()
			a.later(func() { a.paste() })
		})
		m.Item("AI 拆解成任务").OnClick(func() {
			defer touch()
			a.later(a.aiBreakDown)
		})
		m.Separator()
		m.Item("删除").Danger().Disabled(depth == 0).OnClick(func() {
			defer touch()
			a.later(a.deleteSelection)
		})
	}
}

// phoneBack is Android's back on a phone where nothing open takes it
// (MyGo hands it to Escape, then to the back key, and leaves the app when
// neither is taken): a map goes back to the place it was opened from, a
// clip's page to 收集. It left the app from a map (the user's, 0.108.5).
func (a *app) phoneBack() {
	defer wrote(inPlace)
	if a.libOpen {
		a.backTo = a.place() // where a map opened now is gone back to
	}
	switch {
	case a.phoneCovered():
		ui.Shortcut(0, ui.KeyBack, func() {
			defer wrote(inLib)
			a.libSel = ""
		})
	case a.libOpen && a.barOpen: // the bar open goes back to its line, what is written kept
		ui.Shortcut(0, ui.KeyEscape, func() {
			defer wrote(inLib)
			a.barOpen = false
		})
	case a.libOpen && (a.place() != placeToday || a.tasks.view != tasksToday || a.tasks.onMap != ""):
		// A place or a list other than today's goes back to it, and from
		// there out of the app, as Android's apps with places at their
		// foot do: back on 项目 left the app (0.108.8).
		ui.Shortcut(0, ui.KeyBack, func() {
			a.later(func() {
				defer wrote(inTasks)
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
func phoneMenuLook(key string) ui.PopoverMenuButtonOptions {
	open := menuOpen(key)
	menuGone(open)
	return ui.PopoverMenuButtonOptions{
		Open:  open, // open as the views are made anew
		Panel: s.Of(s.Radius(14), s.Padding(6), s.MinWidth(176)),
		Item:  s.Of(s.Padding(11, 14), s.Radius(10)),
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
