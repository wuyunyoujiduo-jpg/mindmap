package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Every place has a column at the leaf's left that says what of it shows
// (sidePane): 今天's lists and the maps to narrow by, 项目's directory,
// 收集's kinds and tags. It is the one way to narrow a page, where there
// were three (tabs, a menu, chips); it can be put away (config.HideTree).

// sideWidthOf is the width of that column.
const sideWidthOf = 228

// sideShown tells whether the left column shows.
// On a phone it is over the page when shown (phoneDrawer), and takes no
// room from it.
func (a *app) sideShown() bool { return !a.cfg.HideTree && !a.presenting && !narrowLayout }

// sidePane is the left column: what body builds, which scrolls, over what
// foot builds, if anything.
func (a *app) sidePane(key string, body, foot func()) {
	c := ui.Current()
	t := themeNow(c)
	ui.Column().Key(key).Style(style.Width(sideWidthNow()), style.NoShrink(true), style.Height(style.Fill), style.BorderColor(hairline(t)), style.BorderWidth(0, 1, 0, 0)).Children(func() {
		scrollView().Key("scroll").Style(style.Grow(1)).Children(func() {
			ui.Column().Key("list").Style(style.Padding(10, 8, 14)).Style(style.Gap(1), style.Width(style.Fill)).Children(body)
		})
		if foot != nil {
			ui.Column().Key("foot").Style(style.Padding(6, 8, 8)).Style(style.Gap(2), style.NoShrink(true)).Children(foot)
		}
	})
}

// sideRow is a row of the left column: what lead builds, a name, a count
// at its end; the one shown is on a shade. The caller acts on its click.
// The row is a group (Element.Group): what shows under the pointer shows
// by styles (GroupHover), the column not made anew as it comes (0.119.3).
func sideRow(key, name, count string, on bool, lead func()) ui.Element {
	return sideRowTrail(key, name, count, on, lead, nil)
}

// sideMaps is how many projects 今天's left column shows before the rest
// are under 全部项目.
const sideMaps = 4 // four of three lines each (0.114) where six were of one

// sideRowTrail is sideRow with what trail builds at its end in the count's
// place, what shows under the pointer by GroupHover (a key that shows only
// then); with no trail, the count. It is the one body of the two.
func sideRowTrail(key, name, count string, on bool, lead, trail func()) ui.Element {
	return sideRowSub(key, name, sideSub{}, count, on, lead, trail)
}

// sideSub is what a row of the left column says under its name: a
// project's next step (text), whether it is in hand (live: a green dot,
// else an arrow), and how far the project is (bar: a hairline filled to
// done, of col) (0.114, the draft the user chose).
type sideSub struct {
	text      string
	live, bar bool
	done      float32
	col       style.Color
}

// sideRowSub is sideRowTrail with a line under the name, small and faint:
// a project's next step on 今天 (0.113). The row is taller for it.
func sideRowSub(key, name string, sub sideSub, count string, on bool, lead, trail func()) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	height := float32(treeRowTall) // as the directory's rows (tree.go), the column's figures and words of one size
	row := ui.Row().Key(key).Style(style.Padding(0, 10))
	if sub.text == "" && !sub.bar {
		row.Style(style.Height(height))
	}
	row.Style(style.Gap(8)).Style(style.Radius(radiusRow)).Style(style.Align(style.Center)).Style(style.Width(style.Fill)).
		Style(style.Cursor(style.CursorPointer)).Label(name).Style(style.Background(style.Palette.Text.Alpha(0)))
	hoverLook(row)
	row.Group()
	if on {
		row.Style(style.Background(chosen(t)))
	} else {
		row.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.04))))
	}
	if on && narrowLayout {
		// Let go on it: the row's OnClick is its caller's (one an element).
		onPointer(row, func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease && ev.Button == 0 && ev.X >= 0 && ev.Y >= 0 && ev.X <= row.LayoutBounds().W && ev.Y <= row.LayoutBounds().H {
				drawerChosenAgain = true // the drawer goes, as for another row (phoneDrawer)
				touch()
			}
		})
	}
	trailOf := func() {
		switch {
		case trail != nil:
			ui.Row().Style(style.Gap(6), style.Align(style.Center), style.NoShrink(true)).Children(func() {
				trail()
			})
		case count != "" && count != "0":
			sideCount(count, on, false)
		}
	}
	if sub.text != "" || sub.bar {
		// Two lines and a hairline (0.114, the draft): its square and its
		// name with the count at its end, the hairline of how far under
		// them the row's width, the next step under it.
		row.Style(style.Padding(7, 10)).Style(style.Align(style.Stretch)).Children(func() {
			if on {
				ui.Box().Key("bar").Style(style.Position(style.Absolute), style.Left(0), style.Top(10), style.Radius(2), style.Background(style.Palette.Accent)).Style(style.Width(3), style.Height(14)).PassThrough(true)
			}
			ui.Column().Style(style.Gap(5), style.Grow(1), style.MinWidth(0)).PassThrough(true).Children(func() {
				ui.Row().Style(style.Height(20), style.Gap(8), style.Align(style.Center)).PassThrough(true).Children(func() {
					if lead != nil {
						lead()
					}
					sideName(name, on, t)
					trailOf()
				})
				if sub.bar {
					ui.Box().Key("far").Style(style.Height(2), style.Margin(0, 0, 0, 16), style.Radius(1), style.Background(style.Palette.Text.Alpha(0.08))).PassThrough(true).Children(func() {
						if sub.done > 0 {
							ui.Box().Style(style.Width(style.Percent(100*min(sub.done, 1))), style.Height(style.Fill), style.Radius(1), style.Background(sub.col)).PassThrough(true)
						}
					})
				}
				if sub.text != "" {
					ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Margin(0, 0, 0, 16)).PassThrough(true).Children(func() {
						if sub.live {
							liveDot("live", style.Palette.Success)
						} else {
							ui.Text("→").Style(style.FontSize(11), style.TextColor(faint(t))).PassThrough(true)
						}
						ui.Text(sub.text).Style(style.FontSize(textCaption-0.5), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Shrink(1), style.MinWidth(0)).PassThrough(true)
					})
				}
			})
		})
		return row
	}
	row.Children(func() {
		if on { // the row chosen: a short bar of the accent at its edge (0.114)
			ui.Box().Key("bar").Style(style.Position(style.Absolute), style.Left(0), style.Top(height/2-7), style.Radius(2), style.Background(style.Palette.Accent)).Style(style.Width(3), style.Height(14)).PassThrough(true)
		}
		if lead != nil {
			lead()
		}
		sideName(name, on, t)
		trailOf()
	})
	return row
}

// sideName is a row's name in the left column, as the directory's
// (treeRow): read second until it is chosen or pointed at, the one chosen
// in the accent; a tag's # faint, in the monospace, its name the thing
// read (0.116.1: 「全局都要按这个克制科技风改」).
func sideName(name string, on bool, t *ui.Theme) {
	ui.Row().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(3), style.Align(style.Center)).PassThrough(true).Children(func() {
		if rest, ok := strings.CutPrefix(name, "#"); ok && rest != "" {
			mono(ui.Text("#").Style(style.FontSize(textSmall), style.TextColor(faint(t)), style.NoShrink(true))).PassThrough(true)
			name = rest
		}
		txt := ui.Text(name).Style(style.FontSize(textSmall+0.5), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0)).PassThrough(true)
		switch {
		case on:
			txt.Style(style.FontWeight(600), style.TextColor(style.Palette.Accent))
		default: // read second, until it is chosen or pointed at
			txt.Style(style.TextColor(ink2(t)), style.GroupHover(style.TextColor(style.Palette.Text)))
		}
	})
}

// A count of the left column is a figure at the row's end in the
// monospace, two digits at least, so that they stand in a column: the
// accent's on the row chosen, the danger's for what is late (0.114, the
// draft the user chose). Tablets of a faint shade were before it; bare
// figures of uneven widths, faint, had read as left over.
const (
	sideCountWide = 26
	sideCountTall = 20
)

func sideCount(text string, on, danger bool) {
	ink := style.Palette.TextMuted
	switch {
	case danger:
		ink = style.Palette.Danger
	case on:
		ink = style.Palette.Accent
	}
	if n, err := strconv.Atoi(text); err == nil && n >= 0 && n < 10 {
		text = "0" + text
	}
	b := ui.Box().Style(style.MinWidth(sideCountWide), style.Height(sideCountTall), style.NoShrink(true), style.Align(style.End), style.Justify(style.Center)).PassThrough(true)
	b.Children(func() {
		txt := mono(ui.Text(text).Style(style.FontSize(11), style.TextColor(ink), style.NoWrap(true)).PassThrough(true))
		if on || danger {
			txt.Style(style.FontWeight(700))
		}
	})
}

// sideIconSize is the room an icon takes before a row's name, a map's dot too.
const sideIconSize = 22

// sideIcon was a row's icon, lit when the row is chosen or pointed at.
// The rows are words and figures alone since 0.114, as the draft the
// user chose has them: the icons, in the accent's lavender down the
// column, were what most set it apart from the draft. Kept a name for
// the callers, it draws nothing.
func sideIcon(name string) func() {
	c := ui.Current()
	_, _ = c, name
	return nil
}

// sideHead is the small name of a part of the left column.
func sideHead(text string) {
	mono(ui.Text(text).Style(style.FontSize(11), style.LetterSpacing(0.9), style.TextColor(style.Palette.TextMuted))).Style(style.Margin(14, 10, 6))
}

// sideLine is the thin line between two parts of the left column.
func sideLine() {
	c := ui.Current()
	ui.Box().Style(style.Height(1), style.Width(style.Fill), style.Margin(8, 4), style.NoShrink(true), style.Background(hairline(themeNow(c))))
}

// todaySide is 今天's column: its lists, what waits for a place, and the
// maps to see the tasks of alone.
func (a *app) todaySide() {
	c := ui.Current()
	all := a.taskItems()
	items := all
	counts := a.taskListCounts(items)
	a.sidePane("today-side", func() {
		// With a project chosen below, no list shows as chosen: the page is
		// that project's tasks, whatever list was shown before, and two
		// rows on a shade read as a fault.
		noMap := a.tasks.onMap == ""
		for _, l := range taskLists {
			sideRow("list:"+l.name, l.name, counts[l.view], noMap && a.tasks.view == l.view, sideIcon(l.icon)).OnClick(func() {
				defer wrote(inTasks)
				a.tasks.view, a.tasks.onMap = l.view, ""
			})
			// What is late, alone, under today's: there only when something is.
			if l.view == tasksToday && (counts[tasksLate] != "" || a.tasks.view == tasksLate) {
				late := sideRowTrail("list:late", "已逾期", "", noMap && a.tasks.view == tasksLate, sideIcon("alarm-clock"), func() {
					sideCount(counts[tasksLate], noMap && a.tasks.view == tasksLate, true)
				})
				late.Label("已逾期 " + counts[tasksLate]).OnClick(func() {
					defer wrote(inTasks)
					a.tasks.view, a.tasks.onMap = tasksLate, ""
				})
			}
		}
		sideRow("list:review", "本周回顾", "", noMap && a.tasks.view == tasksReview, sideIcon("history")).Tooltip("这周做完的、拖着的、记下的").OnClick(func() {
			defer wrote(inTasks)
			a.tasks.view, a.tasks.onMap = tasksReview, ""
		})
		// What the AI agents reported, there once any has; its count is
		// what came since it was last looked at.
		if items := a.agentItems(); len(items) > 0 || a.tasks.view == tasksAgents {
			count := ""
			if n, _ := a.agentsUnseen(); n > 0 && a.tasks.view != tasksAgents {
				count = fmt.Sprint(n)
			}
			sideRow("list:agents", "AI 动态", count, noMap && a.tasks.view == tasksAgents, sideIcon("sparkles")).Tooltip("AI 做了什么、定了什么、留下什么").OnClick(func() {
				a.later(func() { a.showAgents("") })
			})
		}
		if n := len(a.waiting()); n > 0 || a.tasks.view == tasksWaiting {
			sideRow("list:waiting", "等着归位", fmt.Sprint(n), noMap && a.tasks.view == tasksWaiting, sideIcon("import")).OnClick(func() {
				defer wrote(inTasks)
				a.tasks.view, a.tasks.onMap = tasksWaiting, "" // of no one project, as the lists
			})
		}
		// A project's count is the lists' count (countsAsTask), and how far
		// it is, of its tasks: those done among them all.
		open, total := map[string]int{}, map[string]int{}
		next := nextSteps(all)
		for _, it := range all {
			if countsAsTask(it) {
				open[it.path]++
			}
			if it.done() || countsAsTask(it) {
				total[it.path]++
			}
		}
		// A map's row: its dot with how far it is, its name, what is left
		// to do, and under the pointer the key to the map itself.
		mapRow := func(path string, direct bool) {
			n := open[path]
			col := a.mapColor(path)
			done := float32(0)
			if total[path] > 0 {
				done = float32(total[path]-n) / float32(total[path])
			}
			// Under its name, how far it is, a hairline of its color, and
			// its next step (0.114); a starred row goes to its map, kept
			// short, and a phone's drawer has no room for them.
			var sub sideSub
			if !narrowLayout && !direct {
				sub = sideSub{bar: total[path] > 0, done: done, col: col}
				if it, ok := next[path]; ok {
					sub.text, sub.live = it.node.Title, it.node.Task.Status == model.StatusDoing
				}
			}
			row := sideRowSub("map:"+path, mapName(path), sub, "", a.tasks.onMap == path, func() {
				// Its color, a small square: how far it is is the line under
				// its name. A ring round a dot said it before (and, before
				// that, a ring, a count and an arrow in a row, three marks
				// the user found not good to look at).
				ui.Box().Style(style.Width(8), style.Height(8)).Style(style.Radius(2), style.NoShrink(true), style.Background(col)).PassThrough(true)
			}, func() {
				// What is left to do, as every row's count; under the
				// pointer, in the count's own room, the key to its map (a
				// phone need not be as this is, the user said). Both are
				// made, the one shown by the row's hover (GroupHover).
				th := themeNow(c)
				count := func() {
					if n == 0 { // nothing to do: nothing said, its room kept
						ui.Box().Style(style.Width(sideCountWide), style.Height(sideCountTall)).Style(style.NoShrink(true)).PassThrough(true)
						return
					}
					sideCount(fmt.Sprint(n), a.tasks.onMap == path, false)
				}
				if direct || narrowLayout || onPhone { // a row that goes to its map needs no key to it; a finger hovers not
					count()
					return
				}
				ui.Box().Key("count-or-key").Style(style.NoShrink(true)).Children(func() {
					ui.Box().Style(style.GroupHover(style.Opacity(0))).PassThrough(true).Children(count)
					key := ui.Box().Key("to-map").Style(style.Position(style.Absolute), style.Right(0), style.Top(0), style.Width(sideCountWide), style.Height(sideCountTall)).
						Style(style.Radius(sideCountTall/2), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.Text.Alpha(0))).
						Style(style.Opacity(0), style.GroupHover(style.Opacity(1)), style.Hover(style.Background(style.Palette.Accent.Alpha(0.14)))).
						Label("打开导图 " + mapName(path)).Tooltip("打开这张导图")
					hoverLook(key)
					pt := pointedAt(key)
					press(key, 0.9)
					key.Draw(func(p *ui.Painter, r ui.Rect) {
						ink := ink2(th)
						if pt.hot {
							ink = style.Palette.Accent
						}
						drawIcon(p, r, 11, iconForward, ink)
					})
					key.OnClick(func() { // to its map, not to its tasks
						a.later(func() { _ = a.open(path) })
					})
				})
			})
			if direct {
				row.Label("打开 " + mapName(path)).Tooltip("打开这张导图")
			} else {
				row.Label("只看 " + mapName(path))
			}
			// A task dropped on a project goes to it, under its center.
			dropped(row, func(d taskDrag) {
				if d.path != path {
					a.later(func() { a.dropTaskOnMap(d, path) })
				}
			})
			dropLook(row, func(d taskDrag) bool { return d.path != path }, style.Background(style.Palette.Accent.Alpha(0.14)))
			if direct { // to its map, not to its tasks
				row.OnClick(func() { a.later(func() { _ = a.open(path) }) })
			} else {
				row.OnClick(func() {
					defer wrote(inTasks)
					defer touch()
					if a.tasks.onMap == path {
						a.tasks.onMap = ""
					} else {
						a.chooseMap(path)
					}
				})
			}
		}
		// 快捷访问: the maps starred, at the head and in a part of their
		// own, whether or not they have a task to do, as in 项目's
		// directory: the user asked that they stand first, apart, here too.
		var quick []string
		for _, f := range a.recentFiles() {
			if a.starred(f.Path) && f.Path != a.inboxPath() {
				quick = append(quick, f.Path)
			}
		}
		if len(quick) > 0 {
			sideLine()
			sideHead("快捷访问")
			for _, path := range quick {
				mapRow(path, true) // a click goes to the map itself: that is what it is starred for
			}
		}
		sideLine()
		files := slices.DeleteFunc(a.recentFiles(), func(f model.FileInfo) bool {
			return f.Path == a.inboxPath() || a.starred(f.Path) || open[f.Path] == 0 && a.tasks.onMap != f.Path
		})
		// The projects, how many, and the key that makes another.
		ui.Row().Key("head:项目").Style(style.Align(style.Center), style.Width(style.Fill), style.Padding(0, 4, 0, 0)).Children(func() {
			head := "项目"
			if len(files) > 0 {
				head = fmt.Sprintf("项目 · %02d", len(files))
			}
			ui.Box().Style(style.Grow(1)).Children(func() { sideHead(head) })
			ui.Box().Style(style.Margin(8, 0, 0)).Children(func() {
				iconButtonInk(iconPlus, "新建导图", "新建一张导图：一张就是一个项目", 24, true, style.Palette.TextMuted).OnClick(func() {
					a.later(a.newMap)
				})
			})
		})
		// The others with a task to do, by when they were opened last; the
		// inbox is a list above, not a project here. A few show, the rest
		// under 全部项目: a column of every map with a task grew long.
		shown := len(files)
		if !a.tasks.allMaps && shown > sideMaps+1 { // one more is shown rather than hidden alone
			shown = sideMaps
		}
		for i, fi := range files {
			if i >= shown && a.tasks.onMap != fi.Path {
				continue
			}
			mapRow(fi.Path, false)
		}
		if rest := len(files) - shown; rest > 0 || a.tasks.allMaps && len(files) > sideMaps+1 {
			word := fmt.Sprintf("全部项目 %d", len(files))
			if a.tasks.allMaps {
				word = "收起"
			}
			ui.Box().Style(style.Padding(2, 10)).Children(func() {
				textLink(word, "全部项目").OnClick(func() {
					defer wrote(inTasks)
					a.tasks.allMaps = !a.tasks.allMaps
				})
			})
		}
	}, a.syncFootOrNil())
}

// libSide is 收集's column: its kinds, the ways to look back, and its
// tags, every one of them.
func (a *app) libSide() {
	l := a.lib
	a.sidePane("lib-side", func() {
		defer wrote(inLib | inMemo)
		for _, k := range []struct {
			kind       int
			name, icon string
		}{{kindAll, "全部", "layers"}, {kindMemos, "随记", "lightbulb"}, {kindLinks, "链接", "link"}, {kindDocs, "文档", "file-text"}, {kindImages, "图片", "image"}, {kindVideos, "视频", "video"}} {
			n := a.kindCounts()[k.kind]
			if k.kind == kindVideos && n == 0 && a.libKind != kindVideos {
				continue // a row of its own once there is a video
			}
			// A kind goes with a tag and with 星标, 未整理 or 含密钥 chosen
			// below it: each narrows what the other leaves, and each row
			// chosen shows so. The page's head says them all (libFilters).
			on := a.libKind == k.kind && a.libReview == reviewOff
			row := sideRow("kind:"+k.name, k.name, fmt.Sprint(n), on, sideIcon(k.icon))
			row.OnClick(func() {
				defer wrote(inLib)
				a.libKind, a.libReview = k.kind, reviewOff
			})
		}
		sideLine()
		if hasStarred(l) {
			sideRow("cat:★", "星标", "", a.libCat == "★", sideIcon("star")).OnClick(func() {
				defer wrote(inLib)
				a.libCat, a.libReview = toggled(a.libCat, "★"), reviewOff
			})
		}
		if k := a.secretCount(); k > 0 || a.libCat == secretCat {
			sideRow("cat:secret", "含密钥", fmt.Sprint(k), a.libCat == secretCat, sideIcon("key-round")).
				Tooltip("里面有看起来像密钥或密码的内容：已遮住，在这里集中清理").Label(fmt.Sprintf("含密钥 %d", k)).OnClick(func() {
				defer wrote(inLib)
				a.libCat, a.libReview = toggled(a.libCat, secretCat), reviewOff
			})
		}
		if k := len(l.Unorganized()); k > 0 {
			sideRow("cat:-", "未整理", fmt.Sprint(k), a.libCat == "-", sideIcon("archive")).Label(fmt.Sprintf("未整理 %d", k)).OnClick(func() {
				defer wrote(inLib)
				a.libCat, a.libReview = toggled(a.libCat, "-"), reviewOff
			})
		}
		// Looking back at the old notes, as flomo does.
		sideRow("review:daily", "每日回顾", "", a.libReview == reviewDaily, sideIcon("history")).Tooltip("几条以前的随记，每天换").OnClick(func() {
			defer wrote(inLib)
			a.libReview, a.libSel = reviewDaily, ""
		})
		sideRow("review:walk", "随机漫步", "", a.libReview == reviewWalk, sideIcon("shuffle")).Tooltip("一次看一条以前的随记").OnClick(func() {
			defer wrote(inLib)
			a.libReview, a.libSel = reviewWalk, ""
		})
		if tags := a.clipTags(); len(tags) > 0 {
			sideLine()
			sideHead("标签")
			for i, tc := range tags {
				if i == 80 {
					break
				}
				name := tc.name
				row := sideRow("tag:"+name, "#"+name, fmt.Sprint(tc.n), a.libTag == name, nil)
				row.Label(fmt.Sprintf("#%s %d", name, tc.n))
				// A clip dropped on a tag takes it.
				dropped(row, func(d clipDrag) { a.later(func() { a.tagClipUndoably(d.id, name) }) })
				dropLook[clipDrag](row, nil, style.Background(style.Palette.Accent.Alpha(0.14)))
				row.OnClick(func() {
					defer wrote(inLib)
					a.libTag, a.libReview = toggled(a.libTag, name), reviewOff
				})
			}
		}
	}, nil)
}

// liveDot is a small dot of col that breathes: a thing in hand now (a
// task 进行中). A ring grows from it and fades, three times, then the dot
// is still; with the motion turned off it is still from the first.
// liveBreath is a breath of liveDot's, and liveFrom when its breaths
// began: at the change of the app's state they are counted from.
const liveBreath = 1800 * time.Millisecond

var liveFrom struct {
	epoch, gen int
	at         time.Time
}

func liveDot(key string, col style.Color) {
	dot := ui.Box().Key(key).Style(style.Width(9), style.Height(9)).Style(style.NoShrink(true)).PassThrough(true)
	var loop *ui.Animated
	// Three breaths, then still: a loop drew the whole window sixty times
	// a second while 今天 lay open, idle (0.115.2, TestLiveDotRests). They
	// are counted from the app's state changed (what the user did, the
	// fields no key names, printsGen; all made anew, epoch), not from the
	// dot made: 今天 is made again at each nudge, the 2 s look's among
	// them, and its dots breathed from the start each time, never still.
	if liveFrom.epoch != epoch || liveFrom.gen != printsGen || liveFrom.at.IsZero() {
		liveFrom.epoch, liveFrom.gen, liveFrom.at = epoch, printsGen, ui.Current().Now()
	}
	left := 3*liveBreath - ui.Current().Now().Sub(liveFrom.at)
	if !motionOff && left > 0 {
		loop = ui.Keyframes([]ui.Keyframe{{At: 0, Value: 0}, {At: liveBreath, Value: 1, Ease: ui.EaseOut}}, ui.KeyframeOptions{Repeat: int((left - 1) / liveBreath)})
		ui.Effect(func() {
			loop.Get()
			dot.Repaint()
		})
	}
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
		f := float32(-1)
		if loop != nil {
			f = loop.Peek()
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		p.FillPath(new(ui.Path).Circle(cx, cy, 2.5), col)
		if f >= 0 {
			p.StrokePath(new(ui.Path).Circle(cx, cy, 2.5+2*f), 1.2, col.Alpha(0.5*(1-f)))
		}
	})
}

// nextSteps is each project's next step, the task to do first: the first
// in hand (进行中), else the first to do by its day, as the lists order
// them (taskItems: by day, then priority). No AI asked: a glance at the
// left column says where each project stands, where a count said only
// how much was left (the user's, 0.113).
func nextSteps(all []taskItem) map[string]taskItem {
	out := map[string]taskItem{}
	for _, it := range all {
		if !it.done() && it.node.Task.Status == model.StatusDoing {
			if _, ok := out[it.path]; !ok {
				out[it.path] = it
			}
		}
	}
	for _, it := range all {
		if _, ok := out[it.path]; !ok && countsAsTask(it) {
			out[it.path] = it
		}
	}
	return out
}

// toggled is what a choice becomes when one is clicked: it, or none when
// it was the one chosen.
func toggled(now, clicked string) string {
	if now == clicked {
		return ""
	}
	return clicked
}

// hasStarred tells whether any clip is starred.
func hasStarred(l *library.Library) bool {
	for _, cl := range l.Clips {
		if cl.Starred {
			return true
		}
	}
	return false
}

// A clipDrag is a clip of the wall being dragged, to a tag of the left
// column.
type clipDrag struct{ id string }

// dropTaskOnMap moves a task dragged on a project of the left column to
// that map, under its center, with the way back.
func (a *app) dropTaskOnMap(d taskDrag, path string) {
	defer wrote(inMap)
	f := a.file
	if path != a.path {
		f = a.indexed(path)
	}
	if f == nil || len(f.Sheets) == 0 || f.Sheets[0].Root == nil {
		a.tell("没有移过去：打不开「" + mapName(path) + "」")
		return
	}
	if it, ok := a.dragged(d); ok {
		a.moveTaskUndoably(it, path, f.Sheets[0].Root.ID, mapName(path))
	}
}

// tagClipUndoably gives a clip a tag and says so, with the way back.
func (a *app) tagClipUndoably(id, tag string) {
	defer wrote(inLib | inMemo)
	cl := a.lib.Find(id)
	if cl == nil {
		return
	}
	if slices.Contains(cl.Tags, tag) {
		a.tell("已经有 #" + tag + " 了")
		return
	}
	cl.Tags = append(slices.Clone(cl.Tags), tag)
	a.saveClip(cl)
	a.tellUndo("已加上 #"+tag, func() {
		defer wrote(inLib | inMemo)
		if cl := a.lib.Find(id); cl != nil {
			cl.Tags = slices.DeleteFunc(slices.Clone(cl.Tags), func(s string) bool { return s == tag })
			a.saveClip(cl)
		}
	})
}

// secretCat is the choice of the left column that shows the clips holding
// what looks like a key or a password (app.libCat).
const secretCat = "\x00secret"

// secretCount is how many clips hold what looks like a secret. Each clip
// keeps whether it does for its words as they are (library.Clip.Secret),
// so they are counted as they are asked: counted once for a state of the
// library, every clip was tried by the rules again at each change of it,
// and a secret typed was not counted till the clip was kept.
func (a *app) secretCount() int {
	defer wrote(inLib | inMemo)
	n := 0
	for _, cl := range a.lib.Clips {
		if cl.Secret() {
			n++
		}
	}
	return n
}

// kindCounts are how many clips are of each kind the left column lists,
// counted once for a state of the library: they were counted at every
// frame, a pass over all the clips for each kind.
func (a *app) kindCounts() map[int]int {
	defer wrote(inLib)
	k := &a.collect.kinds
	if k.lib != a.lib || k.version != a.lib.Version || k.n == nil {
		*k = kindsCounted{lib: a.lib, version: a.lib.Version, n: map[int]int{}}
		for _, cl := range a.lib.Clips {
			for _, kind := range []int{kindAll, kindMemos, kindLinks, kindDocs, kindImages, kindVideos} {
				if ofKind(cl, kind) {
					k.n[kind]++
				}
			}
		}
	}
	return k.n
}

// kindsCounted is kindCounts' count, with the library it is of.
type kindsCounted struct {
	lib     *library.Library
	version int
	n       map[int]int
}

// chooseMap shows the tasks of one map: on a list that is of every map
// (what waits, the inbox, the review, what is late) on all of its tasks
// instead, as the left column and the menu over the list both do.
func (a *app) chooseMap(path string) {
	defer wrote(inTasks)
	a.tasks.onMap = path
	if a.tasks.view == tasksWaiting || a.tasks.view == tasksInbox || a.tasks.view == tasksReview || a.tasks.view == tasksLate {
		a.tasks.view = tasksAll
	}
}
