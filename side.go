package main

import (
	"fmt"
	"slices"
	"strconv"
	"time"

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
func (a *app) sidePane(c *ui.Context, key string, body, foot func()) {
	t := c.Theme()
	ui.Column(c.Key(key)).Width(sideWidthNow()).Shrink(0).FillHeight().BorderWidth(0, 1, 0, 0).BorderColor(hairline(t)).Children(func() {
		ui.Scroll(c.Key("scroll")).Grow(1).Children(func() {
			ui.Column(c.Key("list")).Padding(10, 8, 14).Gap(1).FillWidth().Children(body)
		})
		if foot != nil {
			ui.Column(c.Key("foot")).Padding(6, 8, 8).Gap(2).Shrink(0).Children(foot)
		}
	})
}

// sideRow is a row of the left column: what lead builds, a name, a count
// at its end; the one shown is on a shade. The caller acts on its click.
func sideRow(c *ui.Context, key, name, count string, on bool, lead func(hot bool)) ui.Element {
	return sideRowTrail(c, key, name, count, on, lead, nil)
}

// sideMaps is how many projects 今天's left column shows before the rest
// are under 全部项目.
const sideMaps = 4 // four of three lines each (0.114) where six were of one

// sideRowTrail is sideRow with what trail builds at its end in the count's
// place, told whether the row is pointed at: a key that shows only then;
// with no trail, the count. It is the one body of the two.
func sideRowTrail(c *ui.Context, key, name, count string, on bool, lead, trail func(hot bool)) ui.Element {
	return sideRowSub(c, key, name, sideSub{}, count, on, lead, trail)
}

// sideSub is what a row of the left column says under its name: a
// project's next step (text), whether it is in hand (live: a green dot,
// else an arrow), and how far the project is (bar: a hairline filled to
// done, of col) (0.114, the draft the user chose).
type sideSub struct {
	text      string
	live, bar bool
	done      float32
	col       ui.Color
}

// sideRowSub is sideRowTrail with a line under the name, small and faint:
// a project's next step on 今天 (0.113). The row is taller for it.
func sideRowSub(c *ui.Context, key, name string, sub sideSub, count string, on bool, lead, trail func(hot bool)) ui.Element {
	t := c.Theme()
	height := float32(36)
	row := ui.Row(c.Key(key)).Padding(0, 10)
	if sub.text == "" && !sub.bar {
		row.Height(height)
	}
	row.Gap(10).Radius(radiusRow).AlignItems(ui.Center).FillWidth().
		Cursor(ui.CursorPointer).Label(name).Background(t.Text.Alpha(0))
	hoverLook(row)
	switch {
	case on:
		row.Background(chosen(t))
	case row.Hovered():
		row.Background(t.Text.Alpha(0.04))
	}
	if on && narrowLayout && row.Clicked() {
		drawerChosenAgain = true // the drawer goes, as for another row (phoneDrawer)
	}
	trailOf := func() {
		switch {
		case trail != nil:
			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() { trail(row.Hovered()) })
		case count != "" && count != "0":
			sideCount(c, count, on, false)
		}
	}
	if sub.text != "" || sub.bar {
		// Two lines and a hairline (0.114, the draft): its square and its
		// name with the count at its end, the hairline of how far under
		// them the row's width, the next step under it.
		row.Padding(7, 10).AlignItems(ui.Stretch).Children(func() {
			if on {
				ui.Box(c.Key("bar")).Absolute().Left(0).Top(9).Size(3, 16).Radius(2).Background(t.Accent).PassThrough()
			}
			ui.Column(c).Gap(5).Grow(1).MinWidth(0).PassThrough().Children(func() {
				ui.Row(c).Height(20).Gap(8).AlignItems(ui.Center).PassThrough().Children(func() {
					if lead != nil {
						lead(on || row.Hovered())
					}
					txt := ui.Text(c, name).FontSize(textBody + 0.5).SingleLine().Grow(1).Shrink(1).MinWidth(0).PassThrough()
					if on {
						txt.FontWeight(700)
					} else if !row.Hovered() {
						txt.TextColor(ink2(t))
					}
					trailOf()
				})
				if sub.bar {
					ui.Box(c.Key("far")).Height(2).Margin(0, 0, 0, 16).Radius(1).Background(t.Text.Alpha(0.08)).PassThrough().Children(func() {
						if sub.done > 0 {
							ui.Box(c).WidthPercent(100 * min(sub.done, 1)).FillHeight().Radius(1).Background(sub.col).PassThrough()
						}
					})
				}
				if sub.text != "" {
					ui.Row(c).Gap(6).AlignItems(ui.Center).Margin(0, 0, 0, 16).PassThrough().Children(func() {
						if sub.live {
							liveDot(c, "live", t.Success)
						} else {
							ui.Text(c, "→").FontSize(11).TextColor(faint(t)).PassThrough()
						}
						ui.Text(c, sub.text).FontSize(textCaption - 0.5).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0).PassThrough()
					})
				}
			})
		})
		return row
	}
	row.Children(func() {
		if on { // the row chosen: a short bar of the accent at its edge (0.114)
			ui.Box(c.Key("bar")).Absolute().Left(0).Top(height/2-8).Size(3, 16).Radius(2).Background(t.Accent).PassThrough()
		}
		if lead != nil {
			lead(on || row.Hovered())
		}
		txt := ui.Text(c, name).FontSize(textBody + 0.5).SingleLine().Grow(1).Shrink(1).MinWidth(0).PassThrough()
		if on {
			txt.FontWeight(700)
		} else if !row.Hovered() {
			txt.TextColor(ink2(t)) // read second, until it is chosen or pointed at
		}
		trailOf()
	})
	return row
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

func sideCount(c *ui.Context, text string, on, danger bool) {
	t := c.Theme()
	ink := t.TextMuted
	switch {
	case danger:
		ink = t.Danger
	case on:
		ink = t.Accent
	}
	if n, err := strconv.Atoi(text); err == nil && n >= 0 && n < 10 {
		text = "0" + text
	}
	b := ui.Box(c).MinWidth(sideCountWide).Height(sideCountTall).Shrink(0).AlignItems(ui.End).Justify(ui.Center).PassThrough()
	b.Children(func() {
		txt := mono(ui.Text(c, text).FontSize(11).TextColor(ink).NoWrap().PassThrough())
		if on || danger {
			txt.FontWeight(700)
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
func sideIcon(c *ui.Context, name string) func(bool) {
	_, _ = c, name
	return nil
}

// sideHead is the small name of a part of the left column.
func sideHead(c *ui.Context, text string) {
	mono(ui.Text(c, text).FontSize(11).LetterSpacing(0.9).TextColor(c.Theme().TextMuted)).Margin(14, 10, 6)
}

// sideLine is the thin line between two parts of the left column.
func sideLine(c *ui.Context) {
	ui.Box(c).Height(1).FillWidth().Margin(8, 4).Shrink(0).Background(hairline(c.Theme()))
}

// todaySide is 今天's column: its lists, what waits for a place, and the
// maps to see the tasks of alone.
func (a *app) todaySide(c *ui.Context) {
	all := a.taskItems()
	items := all
	counts := a.taskListCounts(items)
	a.sidePane(c, "today-side", func() {
		// With a project chosen below, no list shows as chosen: the page is
		// that project's tasks, whatever list was shown before, and two
		// rows on a shade read as a fault.
		noMap := a.tasks.onMap == ""
		for _, l := range taskLists {
			if sideRow(c, "list:"+l.name, l.name, counts[l.view], noMap && a.tasks.view == l.view, sideIcon(c, l.icon)).Clicked() {
				a.tasks.view, a.tasks.onMap = l.view, ""
			}
			// What is late, alone, under today's: there only when something is.
			if l.view == tasksToday && (counts[tasksLate] != "" || a.tasks.view == tasksLate) {
				late := sideRowTrail(c, "list:late", "已逾期", "", noMap && a.tasks.view == tasksLate, sideIcon(c, "alarm-clock"), func(bool) {
					sideCount(c, counts[tasksLate], noMap && a.tasks.view == tasksLate, true)
				})
				if late.Label("已逾期 " + counts[tasksLate]).Clicked() {
					a.tasks.view, a.tasks.onMap = tasksLate, ""
				}
			}
		}
		if sideRow(c, "list:review", "本周回顾", "", noMap && a.tasks.view == tasksReview, sideIcon(c, "history")).Tooltip("这周做完的、拖着的、记下的").Clicked() {
			a.tasks.view, a.tasks.onMap = tasksReview, ""
		}
		// What the AI agents reported, there once any has; its count is
		// what came since it was last looked at.
		if items := a.agentItems(); len(items) > 0 || a.tasks.view == tasksAgents {
			count := ""
			if n, _ := a.agentsUnseen(); n > 0 && a.tasks.view != tasksAgents {
				count = fmt.Sprint(n)
			}
			if sideRow(c, "list:agents", "AI 动态", count, noMap && a.tasks.view == tasksAgents, sideIcon(c, "sparkles")).Tooltip("AI 做了什么、定了什么、留下什么").Clicked() {
				a.later(func() { a.showAgents("") })
			}
		}
		if n := len(a.waiting()); n > 0 || a.tasks.view == tasksWaiting {
			if sideRow(c, "list:waiting", "等着归位", fmt.Sprint(n), noMap && a.tasks.view == tasksWaiting, sideIcon(c, "import")).Clicked() {
				a.tasks.view, a.tasks.onMap = tasksWaiting, "" // of no one project, as the lists
			}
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
			toMap := false // its key under the pointer was pressed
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
			row := sideRowSub(c, "map:"+path, mapName(path), sub, "", a.tasks.onMap == path, func(bool) {
				// Its color, a small square: how far it is is the line under
				// its name. A ring round a dot said it before (and, before
				// that, a ring, a count and an arrow in a row, three marks
				// the user found not good to look at).
				ui.Box(c).Size(8, 8).Radius(2).Shrink(0).Background(col).PassThrough()
			}, func(hot bool) {
				// What is left to do, as every row's count; under the
				// pointer, in the count's own room, the key to its map (a
				// phone need not be as this is, the user said).
				th := c.Theme()
				if !hot || direct { // at the row's edge, as the lists' counts above; a row that goes to its map needs no key to it
					if n == 0 { // nothing to do: nothing said, its room kept
						ui.Box(c).Size(sideCountWide, sideCountTall).Shrink(0).PassThrough()
						return
					}
					sideCount(c, fmt.Sprint(n), a.tasks.onMap == path, false)
					return
				}
				key := ui.Box(c.Key("to-map")).Size(sideCountWide, sideCountTall).Radius(sideCountTall / 2).Center().Shrink(0).Cursor(ui.CursorPointer).
					Label("打开导图 " + mapName(path)).Tooltip("打开这张导图").Background(th.Text.Alpha(0))
				hoverLook(key)
				ink := ink2(th)
				if key.Hovered() {
					key.Background(th.Accent.Alpha(0.14))
					ink = th.Accent
				}
				press(key, 0.9)
				key.Children(func() { glyph(c, iconForward, 11, ink) })
				toMap = key.Clicked()
			})
			if direct {
				row.Label("打开 " + mapName(path)).Tooltip("打开这张导图")
			} else {
				row.Label("只看 " + mapName(path))
			}
			// A task dropped on a project goes to it, under its center.
			if d, over := ui.DragOver[taskDrag](row); over && d.path != path {
				row.Background(c.Theme().Accent.Alpha(0.14))
			}
			if d, ok := ui.Drop[taskDrag](row); ok && d.path != path {
				a.later(func() { a.dropTaskOnMap(d, path) })
			}
			if toMap || direct && row.Clicked() { // to its map, not to its tasks
				a.later(func() { _ = a.open(path) })
			} else if row.Clicked() {
				if a.tasks.onMap == path {
					a.tasks.onMap = ""
				} else {
					a.chooseMap(path)
				}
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
			sideLine(c)
			sideHead(c, "快捷访问")
			for _, path := range quick {
				mapRow(path, true) // a click goes to the map itself: that is what it is starred for
			}
		}
		sideLine(c)
		files := slices.DeleteFunc(a.recentFiles(), func(f model.FileInfo) bool {
			return f.Path == a.inboxPath() || a.starred(f.Path) || open[f.Path] == 0 && a.tasks.onMap != f.Path
		})
		// The projects, how many, and the key that makes another.
		ui.Row(c.Key("head:项目")).AlignItems(ui.Center).FillWidth().Padding(0, 4, 0, 0).Children(func() {
			head := "项目"
			if len(files) > 0 {
				head = fmt.Sprintf("项目 · %02d", len(files))
			}
			ui.Box(c).Grow(1).Children(func() { sideHead(c, head) })
			ui.Box(c).Margin(8, 0, 0).Children(func() {
				if iconButton(c, iconPlus, "新建导图", "新建一张导图：一张就是一个项目", 24, true).Clicked() {
					a.later(a.newMap)
				}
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
			ui.Box(c).Padding(2, 10).Children(func() {
				if textLink(c, word, "全部项目").Clicked() {
					a.tasks.allMaps = !a.tasks.allMaps
				}
			})
		}
	}, a.syncFootOrNil(c))
}

// libSide is 收集's column: its kinds, the ways to look back, and its
// tags, every one of them.
func (a *app) libSide(c *ui.Context) {
	l := a.lib
	a.sidePane(c, "lib-side", func() {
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
			row := sideRow(c, "kind:"+k.name, k.name, fmt.Sprint(n), on, sideIcon(c, k.icon))
			if row.Clicked() {
				a.libKind, a.libReview = k.kind, reviewOff
			}
		}
		sideLine(c)
		if hasStarred(l) {
			if sideRow(c, "cat:★", "星标", "", a.libCat == "★", sideIcon(c, "star")).Clicked() {
				a.libCat, a.libReview = toggled(a.libCat, "★"), reviewOff
			}
		}
		if k := a.secretCount(); k > 0 || a.libCat == secretCat {
			if sideRow(c, "cat:secret", "含密钥", fmt.Sprint(k), a.libCat == secretCat, sideIcon(c, "key-round")).
				Tooltip("里面有看起来像密钥或密码的内容：已遮住，在这里集中清理").Label(fmt.Sprintf("含密钥 %d", k)).Clicked() {
				a.libCat, a.libReview = toggled(a.libCat, secretCat), reviewOff
			}
		}
		if k := len(l.Unorganized()); k > 0 {
			if sideRow(c, "cat:-", "未整理", fmt.Sprint(k), a.libCat == "-", sideIcon(c, "archive")).Label(fmt.Sprintf("未整理 %d", k)).Clicked() {
				a.libCat, a.libReview = toggled(a.libCat, "-"), reviewOff
			}
		}
		// Looking back at the old notes, as flomo does.
		if sideRow(c, "review:daily", "每日回顾", "", a.libReview == reviewDaily, sideIcon(c, "history")).Tooltip("几条以前的随记，每天换").Clicked() {
			a.libReview, a.libSel = reviewDaily, ""
		}
		if sideRow(c, "review:walk", "随机漫步", "", a.libReview == reviewWalk, sideIcon(c, "shuffle")).Tooltip("一次看一条以前的随记").Clicked() {
			a.libReview, a.libSel = reviewWalk, ""
		}
		if tags := a.clipTags(); len(tags) > 0 {
			sideLine(c)
			sideHead(c, "标签")
			for i, tc := range tags {
				if i == 80 {
					break
				}
				name := tc.name
				row := sideRow(c, "tag:"+name, "#"+name, fmt.Sprint(tc.n), a.libTag == name, nil)
				row.Label(fmt.Sprintf("#%s %d", name, tc.n))
				// A clip dropped on a tag takes it.
				if _, over := ui.DragOver[clipDrag](row); over {
					row.Background(c.Theme().Accent.Alpha(0.14))
				}
				if d, ok := ui.Drop[clipDrag](row); ok {
					a.later(func() { a.tagClipUndoably(d.id, name) })
				}
				if row.Clicked() {
					a.libTag, a.libReview = toggled(a.libTag, name), reviewOff
				}
			}
		}
	}, nil)
}

// liveDot is a small dot of col that breathes: a thing in hand now (a
// task 进行中). A ring grows from it and fades, over and over; with the
// motion turned off it is a still dot.
func liveDot(c *ui.Context, key string, col ui.Color) {
	dot := ui.Box(c.Key(key)).Size(9, 9).Shrink(0).PassThrough()
	f := float32(-1)
	if !motionOff {
		f = dot.Loop("breath", 1800*time.Millisecond, ui.EaseOut)
	}
	dot.Draw(func(p *ui.Painter, r ui.Rect) {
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
	a.tasks.onMap = path
	if a.tasks.view == tasksWaiting || a.tasks.view == tasksInbox || a.tasks.view == tasksReview || a.tasks.view == tasksLate {
		a.tasks.view = tasksAll
	}
}
