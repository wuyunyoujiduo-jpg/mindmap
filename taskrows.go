package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// taskKeys is the list's keys: the arrows go from a task to the next and
// the one before, its details following; the space bar ticks off the one
// chosen. Not while something is written in.
func (a *app) taskKeys(shown func(yield func(taskItem) bool)) {
	c := ui.Current()
	key := func(step int, tick bool) func() {
		return func() {
			if a.barOpen || c.FocusTakesText() {
				return
			}
			a.taskKey(shown, step, tick)
			touch()
		}
	}
	ui.Shortcut(0, ui.KeyDown, key(1, false))
	ui.Shortcut(0, ui.KeyUp, key(-1, false))
	ui.Shortcut(0, ui.KeySpace, key(0, true))
}

// taskKey goes step from the task chosen in the list, or ticks it off.
func (a *app) taskKey(shown func(yield func(taskItem) bool), step int, tick bool) {
	var list []taskItem
	at := -1
	for it := range shown {
		if it.key() == a.tasks.sel {
			at = len(list)
		}
		list = append(list, it)
	}
	if len(list) == 0 {
		return
	}
	if tick && a.picking() {
		items := a.pickedItems(list)
		a.later(func() { a.pickedDone(items) })
		return
	}
	a.later(a.unpick)
	if tick {
		if at >= 0 {
			it := list[at]
			a.later(func() { a.setTaskDone(it, !it.done()) })
		}
		return
	}
	switch {
	case at < 0 && step > 0:
		at = 0
	case at < 0:
		at = len(list) - 1
	default:
		at = min(max(at+step, 0), len(list)-1)
	}
	it := list[at]
	a.later(func() { defer wrote(inTasks); a.showTask(it); a.tasks.reveal = it.key() })
}

// taskRow is a task in a list: its circle, in its priority's color, which
// ticks it off; its title, which opens it in its map; its map and day.
// It is a row of its group's card.
func (a *app) taskRow(it taskItem, overdue bool) { a.taskRowAs(it, overdue, false) }

// doneRow is a task among those done: one ticked off as any row; one
// that repeats, done a time and to do again, as done that time: ticked,
// its words struck, and after them when it comes next, with its ↻. The
// task itself is in its list, on that day, to tick.
// doneRows are the rows of done tasks: all of them in a list, each row
// made only while it shows or is within a screen of it (MadeWhileShown,
// MyGo 1.0's way for a long list). What is done only grows, and every row
// of it was built at every frame (68 ms a frame for 2000), then the first
// hundred and more at 再显示 (till 0.120). The rows are listed in their
// order as the list is made (rowsNow, for ⇧ to choose a run of them),
// made or not.
func (a *app) doneRows(key string, items []taskItem) {
	defer wrote(inTasks)
	for _, it := range items {
		if it.done() {
			a.tasks.rowsNow = append(a.tasks.rowsNow, it.key())
		}
	}
	sites := listSites()
	listCard(key).Children(func() {
		ui.List(items, taskItem.key, func(it taskItem, _ ui.ListRow) {
			defer wrote(inTasks)
			defer rowSites(sites, it.key())()
			n := len(a.tasks.rowsNow)
			a.doneRow(it)
			a.tasks.rowsNow = a.tasks.rowsNow[:n] // listed above, in order
		}).MadeWhileShown(func(taskItem) bool { return true }).EstimatedRowHeight(50).Style(style.Width(style.Fill)).Label("已完成")
	})
}

func (a *app) doneRow(it taskItem) { a.taskRowAs(it, false, !it.done()) }

// taskRowAs is taskRow; once shows a task that repeats as done a time.
// On a phone a finger swipes it aside (phone.go's DESIGN): to the right
// to tick it off, to the left to put it on tomorrow or delete it, each
// said with its 撤销.
func (a *app) taskRowAs(it taskItem, overdue, once bool) {
	defer wrote(inTasks)
	if !once {
		a.tasks.rowsNow = append(a.tasks.rowsNow, it.key())
	}
	// A part of its own: the pointer over it, its menu, a change of its
	// own make it anew, not the page (its key, taskRowKey).
	name := "row:" + it.key()
	if once {
		name = "once:" + it.key()
	}
	region(inServices|inMap|inLib|inTasks|inMemo|inViews, name, func() any { return a.taskRowKey(it, overdue) }, func() { a.taskRowPart(it, overdue, once) })
}

// taskRowKey is what of the hot fields a task's row shows: its topic as
// it looks, whether it is the one shown or among those chosen, the day
// (what is late, today). The rest makes the page anew (todayKey) or is
// fields the net follows.
func (a *app) taskRowKey(it taskItem, overdue bool) any {
	return [6]any{it.node, it.node.Look(), it.where, overdue, today(a.now()), a.tasks.sel == it.key() || a.tasks.picked[it.key()]}
}

func (a *app) taskRowPart(it taskItem, overdue, once bool) {
	if !narrowLayout || once {
		a.taskRowBody(it, overdue, once)
		return
	}
	tomorrow := today(a.now()).AddDate(0, 0, 1)
	done := it.done()
	tick := "完成"
	if done {
		tick = "未完成"
	}
	green := style.Palette.Success
	mobile.SwipeRow(nil, mobile.SwipeOptions{
		Leading: []mobile.SwipeAction{{Label: tick, Color: green, OnTap: func() { a.later(func() { a.setTaskDone(it, !done) }) }}},
		Trailing: []mobile.SwipeAction{
			{Label: "明天", OnTap: func() { a.later(func() { a.moveTaskDay(it, &tomorrow) }) }},
			{Label: "删除", Destructive: true, OnTap: func() { a.later(func() { a.deleteTask(it) }) }},
		},
	}, func() { a.taskRowBody(it, overdue, once) })
}

// deleteTask takes a task off its map, its own topics with it, and says
// so with the way back: put back under the same topic, in the same place.
func (a *app) deleteTask(it taskItem) {
	defer wrote(inTasks)
	back, err := a.removeTask(it)
	if err != nil {
		a.tell("没有删掉：" + err.Error())
		return
	}
	a.tasks.read = time.Time{}
	a.tellUndo("已删除「"+it.node.Title+"」", func() {
		defer wrote(inTasks)
		back()
		a.tasks.read = time.Time{}
	})
}

// removeTask takes a task off its map, its own topics with it, and gives
// what puts it back under the same topic, in the same place.
func (a *app) removeTask(it taskItem) (back func(), err error) {
	defer wrote(inTasks)
	var parent, sheet string
	var index int
	var floating bool
	var kept *model.Node
	err = a.editMapAt(it.path, "删除任务", func(f *model.File) error {
		d := f.SheetOf(it.node.ID)
		if d == nil {
			return fmt.Errorf("找不到任务「%s」", it.node.Title)
		}
		n, p := d.Find(it.node.ID)
		kept, sheet = n.Clone(), d.ID
		if p == nil {
			floating = true
		} else {
			parent, index = p.ID, slices.Index(p.Children, n)
		}
		_, err := d.Delete(it.node.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	if a.tasks.sel == it.key() {
		a.tasks.sel, a.tasks.draftOf = "", ""
	}
	return func() {
		_ = a.editMapAt(it.path, "撤销删除任务", func(f *model.File) error {
			d, _ := f.Sheet(sheet)
			if d == nil {
				return nil
			}
			if n, _ := d.Find(kept.ID); n != nil {
				return nil // back already
			}
			if floating {
				d.Floating = append(d.Floating, kept)
				return nil
			}
			if p, _ := d.Find(parent); p != nil {
				p.Children = slices.Insert(p.Children, min(index, len(p.Children)), kept)
			}
			return nil
		})
	}, nil
}

// taskRowBody is a task's row itself.
func (a *app) taskRowBody(it taskItem, overdue, once bool) {
	defer wrote(inTasks)
	c := ui.Current()
	t := themeNow(c)
	task := it.node.Task
	key, label := "task:", "任务 "
	if once {
		key, label = "once:", "做完一次 "
	}
	row := ui.Row().Key(key+it.path+"#"+it.node.ID).Style(style.MinHeight(54), style.Padding(8, 6), style.Gap(12), style.Align(style.Center), style.Width(style.Fill), style.Cursor(style.CursorPointer), style.BorderColor(style.Palette.
		Border.Alpha(0.55)), style.Background(style.Palette.
		Text.Alpha(0)), style.BorderWidth(0, 0, 1, 0)).Label(label + it.node.Title).
		Style(rowMotion)
	if !once {
		row.Drag(taskDrag{it.path, it.node.ID})
	}
	if narrowLayout { // a finger's: taller, and on the page's white, which a swipe slides aside
		row.Style(style.MinHeight(60)).Style(style.Background(cardColor(t)))
	}
	row.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.035))))
	onDouble(row, func() { defer wrote(inPlace); a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
	row.OnClick(func() {
		defer touch()
		a.mods = ui.Current().Modifiers() // the click's (taskpick.go)
		if !once && a.pickClick(it) {
			return
		}
		a.unpick()
		a.showTask(it)
	})
	if a.tasks.picked[it.key()] && !once {
		row.Style(style.Background(chosen(t))).Style(style.Radius(radiusRow)).Style(style.BorderColor(style.Palette.Text.Alpha(0))).Style(style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: chosenLine(t), Inset: true}))
	}
	if a.tasks.sel == it.key() && !once {
		// Chosen, it is a round block in the accent's breath and line; its
		// line under goes, keeping its room.
		row.Style(style.Background(chosen(t))).Style(style.Radius(radiusRow)).Style(style.BorderColor(style.Palette.Text.Alpha(0))).Style(style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: chosenLine(t), Inset: true}))
		if a.tasks.reveal == it.key() { // gone to by the keyboard, it is brought into view
			c.Post(func() { // once it is laid out
				if row.Valid() {
					row.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}
			})
			a.tasks.reveal = ""
		}
	}
	contextMenu(row, func(m *ui.Menu) { a.taskMenu(m, it) })
	table := a.tasks.table
	row.Children(func() {
		defer wrote(inMap | inLib)
		if once { // done that time: a mark, not a key (the task to tick is in its list)
			ui.Box().Key("ticked").Style(style.Width(18), style.Height(18)).Style(style.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
				rr := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
				p.Fill(rr, style.Palette.TextMuted.Alpha(0.5), rr.W/2)
				drawIcon(p, r, 18*0.62, iconCheck, style.Palette.Background)
			})
		} else {
			a.taskCircle(it, 18)
		}
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0), style.Gap(2)).PassThrough(true).Children(func() {
			// Its words, and after them what it is marked with: how
			// pressing, and its state when that is not the plain one.
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				title := ui.Text(it.node.Title).Style(style.FontSize(textBody), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
				if narrowLayout {
					title.Style(style.FontSize(textTitle))
				}
				if it.done() || once {
					title.Style(style.TextColor(style.Palette.TextMuted)).Style(style.Strikethrough(true))
				}
				if !once {
					taskPills(it)
				}
			})
			sub := it.mapName
			if w := it.placeIn(); w != "" {
				sub += " · " + w
			}
			if table { // its map has a column of its own: here only where in it
				if w := it.placeIn(); w != "" && a.tasks.onMap == "" {
					ui.Text(w).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
				}
				return
			}
			ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
				mapDot(a.mapColor(it.path), 6) // its map's color
				ui.Text(sub).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
			})
		})
		if table {
			// The column of its project: its map, or, on a project's own
			// page, where in the map.
			ui.Row().Style(style.Width(taskColProject), style.NoShrink(true), style.Gap(7), style.Align(style.Center)).PassThrough(true).Children(func() {
				if a.tasks.onMap != "" {
					ui.Text(it.placeIn()).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
					return
				}
				mapDot(a.mapColor(it.path), 7)
				ui.Text(it.mapName).Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
			})
		}
		if p, ok := a.tasks.places[it.node.ID]; ok && !once { // where the AI would put it
			ui.Text("→ "+p.label).Style(style.FontSize(textSmall), style.TextColor(style.Palette.Accent), style.SingleLine(true), style.Shrink(2), style.MinWidth(60)).PassThrough(true)
			ghostButton("放过去", "移到「"+p.label+"」下").Label("放过去 " + it.node.Title).OnClick(func() {
				a.later(func() { a.takePlace(it) })
			})
			iconButton(iconClose, "不放 "+it.node.Title, "不采纳这个建议", 22, true).OnClick(func() {
				defer wrote(inTasks)
				delete(a.tasks.places, it.node.ID)
			})
		}
		if d := it.date(); d != nil {
			col := style.Palette.TextMuted
			if !once && (overdue || !it.done() && d.Before(today(a.now()))) {
				col = style.Palette.Danger
			}
			label := rowDay(*d, a.now())
			switch {
			case once: // done this time: the day it comes next
				label = "下次 " + label
			case task.Due == nil:
				label = "开始 " + label
			}
			if span := task.Span(); span != "" && task.Due != nil && !once {
				label += " " + span // when in its day
			} else if task.Remind != "" && task.Due != nil && !it.done() && !once {
				label += " " + strings.TrimPrefix(task.Remind, "0") // when it reminds
			}
			if task.Repeat != nil {
				label += " ↻"
			}
			if table { // the column of its day, its words at the column's end
				ui.Row().Style(style.Width(taskColDay), style.NoShrink(true)).PassThrough(true).Children(func() {
					ui.Spacer()
					mono(ui.Text(label).Style(style.FontSize(textCaption), style.TextColor(col), style.NoWrap(true))) // late: in the danger's ink, no block (0.114)
				})
			} else {
				mono(ui.Text(label).Style(style.FontSize(textCaption), style.TextColor(col), style.NoShrink(true)).PassThrough(true))
			}
		} else if table {
			// With no day, its column keeps its room: the project's stood
			// in it, out of line with the rows above.
			ui.Box().Style(style.Width(taskColDay), style.NoShrink(true)).PassThrough(true)
		}
	})
}

// The widths of a task's columns, where the list has room to be a table.
const (
	taskColProject = 180
	taskColDay     = 104
	tableRoom      = 1000 // the room today's page needs for it
)

// taskTableHead names the columns of the tasks' table, once, over its
// groups: the task, its project (or, on a project's page, where in the
// map), its day.
func taskTableHead(ofMap bool) {
	c := ui.Current()
	t := themeNow(c)
	second := "项目"
	if ofMap {
		second = "位置"
	}
	ui.Row().Key("table-head").Style(style.Height(28), style.Padding(0, 6), style.Gap(12), style.Align(style.Center), style.Width(style.Fill), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		name := func(s string) ui.Element {
			return mono(ui.Text(s).Style(style.FontSize(10.5), style.LetterSpacing(0.8), style.TextColor(faint(t)), style.NoWrap(true)))
		}
		ui.Box().Style(style.Width(18), style.NoShrink(true))
		ui.Box().Style(style.Grow(1), style.Basis(0)).Children(func() { name("任务") })
		ui.Box().Style(style.Width(taskColProject), style.NoShrink(true)).Children(func() { name(second) })
		ui.Row().Style(style.Width(taskColDay), style.NoShrink(true)).Children(func() {
			ui.Spacer()
			name("日期")
		})
	})
}

// taskPills are the small tags after a task's words: how pressing it is,
// when it is, in its priority's color, and its state when that is not the
// plain one (an idea, or being done).
func taskPills(it taskItem) {
	c := ui.Current()
	t := themeNow(c)
	task := it.node.Task
	if task == nil || it.done() {
		return
	}
	// A priority has its color; a state is gray with a dot of its own, so
	// that a row has one color on it, not three.
	// Each its word in its color, no line round it (0.118.3: a ring on
	// every tag read as a row of keys); 进行中's dot breathes (liveDot).
	pill := func(key, text string, col style.Color, dot bool) {
		_, ink := tinted(t, col)
		ui.Row().Key("pill:"+key).Style(style.Height(19), style.Padding(0, 2), style.Gap(5), style.Align(style.Center), style.NoShrink(true)).PassThrough(true).Children(func() {
			if dot {
				if key == "state" && task.Status == model.StatusDoing {
					liveDot("live", col)
				} else {
					ui.Box().Style(style.Width(5), style.Height(5)).Style(style.Radius(3), style.Background(col))
				}
			}
			ui.Text(text).Style(style.FontSize(11), style.FontWeight(600), style.TextColor(ink), style.NoWrap(true))
		})
	}
	if task.Priority != model.PriorityNone {
		pill("priority", task.Priority.Label(), taskPriorityColor(t, task.Priority), false)
	}
	switch task.Status {
	case model.StatusDoing:
		pill("state", "进行中", style.Palette.Success, true)
	case model.StatusIdea:
		pill("state", "想法", style.Palette.TextMuted, true)
	}
}

// taskCircle ticks a task off, or back on: an open circle in its
// priority's color, a check when done.
func (a *app) taskCircle(it taskItem, size float32) {
	defer wrote(inViews)
	c := ui.Current()
	t := themeNow(c)
	col := taskPriorityColor(t, it.node.Task.Priority)
	done := it.done()
	box := ui.Box().Key("circle").Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Cursor(style.CursorPointer)).Label("完成 " + it.node.Title)
	// Ticked, it fills from its middle and the check comes after; under
	// the pointer it shows a hint of the fill.
	target := float32(0)
	if done {
		target = 1
	}
	// The box is made anew as it is ticked (bridge.go): the fill starts
	// from how it was if it was ticked a moment ago.
	from := target
	if at, ok := circleTicked[it.key()]; ok {
		if time.Since(at) < time.Second {
			from = 1 - target
		}
		delete(circleTicked, it.key())
	}
	fillA := ui.NewAnimated(from, ui.Animation{Duration: motionFast, Ease: easeDetent, NonMotion: true})
	if target != from {
		fillA.Set(target)
	}
	over := ui.NewSignal(false)
	box.OnHover(func(in bool) { over.Set(in) })
	hintA := ui.AnimateTo(func() float32 { return b2f(over.Get() && !done) }, ui.Animation{Duration: motionQuick, NonMotion: true})
	ui.Effect(func() {
		fillA.Get()
		hintA.Get()
		box.Repaint()
	})
	// A small square of round corners (0.114's look; a circle before),
	// filled with the accent as it is ticked.
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		fill, hint := fillA.Peek(), hintA.Peek()
		rr := ui.Rect{X: r.X + 1.5, Y: r.Y + 1.5, W: r.W - 3, H: r.H - 3}
		corner := rr.W * 0.3
		if hint > 0 {
			p.Fill(rr, col.Alpha(0.16*hint), corner)
		}
		if fill < 1 {
			p.Border(rr, col.Alpha(1-fill), 1.5, corner)
		}
		if fill > 0 {
			k := 0.5 + 0.5*fill // it grows as it fills
			in := ui.Rect{X: rr.X + rr.W*(1-k)/2, Y: rr.Y + rr.H*(1-k)/2, W: rr.W * k, H: rr.H * k}
			p.Fill(in, style.Palette.Accent.Alpha(0.85*fill), corner*k)
			drawIcon(p, r, size*0.62*k, iconCheck, style.Hex("#FFFFFF").Alpha(fill))
		}
	})
	press(box, 0.88)
	box.OnClick(func() {
		defer wrote(inViews)
		circleTicked[it.key()] = time.Now()
		a.later(func() { a.setTaskDone(it, !done) })
	})
}

// circleTicked is when each task's circle was clicked, for its fill to
// go on from where it was as the circle is made anew (taskCircle).
var circleTicked = map[string]time.Time{}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func taskPriorityColor(t *ui.Theme, p model.Priority) style.Color {
	switch p {
	case model.PriorityHigh:
		return style.Hex("#D9605B")
	case model.PriorityMedium:
		return style.Hex("#D4A836")
	case model.PriorityLow:
		return style.Hex("#5B80D6")
	}
	return t.TextMuted
}

// taskMenu dates a task, sets its priority, or opens it.
func (a *app) taskMenu(m *ui.Menu, it taskItem) {
	day := today(a.now())
	set := func(d *time.Time) { a.later(func() { a.moveTaskDay(it, d) }) } // said, with the way back
	at := func(d time.Time) *time.Time { return &d }
	m.Item("今天").OnClick(func() {
		defer touch()
		set(at(day))
	})
	m.Item("明天").OnClick(func() {
		defer touch()
		set(at(day.AddDate(0, 0, 1)))
	})
	m.Item("下周一").OnClick(func() {
		defer touch()
		set(at(weekStart(day).AddDate(0, 0, 7)))
	})
	m.Item("清除日期").Disabled(it.date() == nil).OnClick(func() {
		defer touch()
		set(nil)
	})
	m.Separator()
	if !onPhone { // no submenu on a phone, whose menu lays it out in the list (a task's priority is in its details)
		m.Submenu("优先级", func(m *ui.Menu) {
			for _, p := range []model.Priority{model.PriorityHigh, model.PriorityMedium, model.PriorityLow, model.PriorityNone} {
				m.Item(p.Label()).Checked(it.node.Task.Priority == p).OnClick(func() {
					defer touch()
					a.later(func() { a.editTask(it, "改优先级", func(n *model.Node) { n.Task.Priority = p }) })
				})
			}
		})
		m.Separator()
	}
	m.Item("移到导图…").OnClick(func() {
		defer touch()
		a.later(func() { a.moveTaskTo(it) })
	})
	m.Item("存为随记").Disabled(len(a.taskClips(it.node)) > 0).OnClick(func() {
		defer touch()
		a.later(func() { a.taskToMemo(it, true) })
	})
	m.Item("改成随记（去掉任务）").OnClick(func() {
		defer touch()
		a.later(func() { a.taskToMemo(it, false) })
	})
	m.Separator()
	m.Item("在导图中打开").OnClick(func() {
		defer touch()
		a.later(func() { defer wrote(inPlace); a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
	})
}

// moveTaskTo asks which topic of which map a task goes under, and moves
// it there, its own topics with it: the way out of the inbox, without
// leaving the tasks' page.
func (a *app) moveTaskTo(it taskItem) {
	defer wrote(inTasks)
	a.saveTaskDrafts()
	a.goToNode(it.path, it.sheet, it.node.ID)
	if a.path != it.path || a.selected != it.node.ID {
		a.tell("没有找到这个任务")
		return
	}
	a.openTasks()
	a.tasks.sel, a.tasks.draftOf = "", ""
	a.openPalette(paletteMove)
}

// dragged is the task a drag carries, as the tasks were last gathered.
func (a *app) dragged(d taskDrag) (taskItem, bool) {
	for _, it := range a.tasks.items {
		if it.path == d.path && it.node.ID == d.id {
			return it, true
		}
	}
	return taskItem{}, false
}

// foldTasks folds a group of 今天's lists, or unfolds it, and keeps which.
func (a *app) foldTasks(group string, fold bool) {
	defer wrote(inCfg)
	a.cfg.TasksFolded = slices.DeleteFunc(a.cfg.TasksFolded, func(g string) bool { return g == group })
	if fold {
		a.cfg.TasksFolded = append(a.cfg.TasksFolded, group)
	}
	a.cfg.save()
}

// rowDay is a task's day on its row, in the monospace's way (0.114, the
// draft the user chose): 今天, 明天 and 昨天 in words, another day as
// 12-08, and with it how far it is, +3d ahead or −3d late, within a
// month; of another year, its year too.
func rowDay(d, now time.Time) string {
	n := daysBetween(today(now), d)
	switch n {
	case 0:
		return "今天"
	case 1:
		return "明天"
	case -1:
		return "昨天"
	}
	s := d.Format("01-02")
	if d.Year() != now.Year() {
		s = d.Format("2006-01-02")
	}
	switch {
	case n > 0 && n <= 31:
		s += fmt.Sprintf(" +%dd", n)
	case n < 0 && n >= -31:
		s += fmt.Sprintf(" −%dd", -n)
	}
	return s
}
