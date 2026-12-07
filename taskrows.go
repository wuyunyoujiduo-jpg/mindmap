package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// taskKeys is the list's keys: the arrows go from a task to the next and
// the one before, its details following; the space bar ticks off the one
// chosen. Not while something is written in.
func (a *app) taskKeys(c *ui.Context, shown func(yield func(taskItem) bool)) {
	if a.barOpen || c.FocusTakesText() {
		return
	}
	step := 0
	switch {
	case c.Shortcut(0, ui.KeyDown):
		step = 1
	case c.Shortcut(0, ui.KeyUp):
		step = -1
	}
	tick := c.Shortcut(0, ui.KeySpace)
	if step == 0 && !tick {
		return
	}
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
	a.later(func() { a.showTask(it); a.tasks.reveal = it.key() })
}

// taskRow is a task in a list: its circle, in its priority's color, which
// ticks it off; its title, which opens it in its map; its map and day.
// It is a row of its group's card.
func (a *app) taskRow(c *ui.Context, it taskItem, overdue bool) { a.taskRowAs(c, it, overdue, false) }

// doneRow is a task among those done: one ticked off as any row; one
// that repeats, done a time and to do again, as done that time: ticked,
// its words struck, and after them when it comes next, with its ↻. The
// task itself is in its list, on that day, to tick.
// doneStep is how many done tasks a list shows at first, and more at a
// time: what is done only grows, and every row of it was built at every
// frame (68 ms a frame for 2000).
const doneStep = 100

// doneRows are the rows of done tasks, the first of them, and the key to
// show more.
func (a *app) doneRows(c *ui.Context, key string, view int, items []taskItem) {
	if a.tasks.doneView != view {
		a.tasks.doneView, a.tasks.doneShown = view, 0
	}
	shown := min(len(items), max(a.tasks.doneShown, doneStep))
	listCard(c, key).Children(func() {
		for _, it := range items[:shown] {
			a.doneRow(c, it)
		}
	})
	if rest := len(items) - shown; rest > 0 {
		ui.Column(c.Key(key+":more")).Padding(10, 0, 4).AlignItems(ui.Center).FillWidth().Children(func() {
			if textKey(c, fmt.Sprintf("再显示 %d 条", min(rest, doneStep)), "再显示", "还有 "+fmt.Sprint(rest)+" 条").Clicked() {
				a.tasks.doneShown = shown + doneStep
			}
		})
	}
}

func (a *app) doneRow(c *ui.Context, it taskItem) { a.taskRowAs(c, it, false, !it.done()) }

// taskRowAs is taskRow; once shows a task that repeats as done a time.
// On a phone a finger swipes it aside (phone.go's DESIGN): to the right
// to tick it off, to the left to put it on tomorrow or delete it, each
// said with its 撤销.
func (a *app) taskRowAs(c *ui.Context, it taskItem, overdue, once bool) {
	if !narrowLayout || once {
		a.taskRowBody(c, it, overdue, once)
		return
	}
	tomorrow := today(a.now()).AddDate(0, 0, 1)
	done := it.done()
	tick := "完成"
	if done {
		tick = "未完成"
	}
	green := c.Theme().Success
	mobile.SwipeRow(c.Key("swipe:"+it.key()), nil, mobile.SwipeOptions{
		Leading: []mobile.SwipeAction{{Label: tick, Color: &green, OnTap: func() { a.later(func() { a.setTaskDone(it, !done) }) }}},
		Trailing: []mobile.SwipeAction{
			{Label: "明天", OnTap: func() { a.later(func() { a.moveTaskDay(it, &tomorrow) }) }},
			{Label: "删除", Destructive: true, OnTap: func() { a.later(func() { a.deleteTask(it) }) }},
		},
	}, func() { a.taskRowBody(c, it, overdue, once) })
}

// deleteTask takes a task off its map, its own topics with it, and says
// so with the way back: put back under the same topic, in the same place.
func (a *app) deleteTask(it taskItem) {
	back, err := a.removeTask(it)
	if err != nil {
		a.tell("没有删掉：" + err.Error())
		return
	}
	a.tasks.read = time.Time{}
	a.tellUndo("已删除「"+it.node.Title+"」", func() {
		back()
		a.tasks.read = time.Time{}
	})
}

// removeTask takes a task off its map, its own topics with it, and gives
// what puts it back under the same topic, in the same place.
func (a *app) removeTask(it taskItem) (back func(), err error) {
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
func (a *app) taskRowBody(c *ui.Context, it taskItem, overdue, once bool) {
	t := c.Theme()
	task := it.node.Task
	key, label := "task:", "任务 "
	if once {
		key, label = "once:", "做完一次 "
	}
	row := ui.Row(c.Key(key+it.path+"#"+it.node.ID)).MinHeight(54).Padding(8, 6).Gap(12).AlignItems(ui.Center).
		FillWidth().Cursor(ui.CursorPointer).Label(label+it.node.Title).
		BorderWidth(0, 0, 1, 0).BorderColor(t.Border.Alpha(0.55)).Background(t.Text.Alpha(0)).Transition(rowMotion)
	if !once {
		row.Drag(taskDrag{it.path, it.node.ID})
	}
	if narrowLayout { // a finger's: taller, and on the page's white, which a swipe slides aside
		row.MinHeight(60).Background(cardColor(t))
	}
	if row.Hovered() {
		row.Background(t.Text.Alpha(0.035))
	}
	switch {
	case row.DoubleClicked():
		a.later(func() { a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
	case row.Clicked():
		a.later(func() {
			if !once && a.pickClick(it) {
				return
			}
			a.unpick()
			a.showTask(it)
		})
	}
	if !once {
		a.tasks.rowsNow = append(a.tasks.rowsNow, it.key())
	}
	if a.tasks.picked[it.key()] && !once {
		row.Background(chosen(t)).Radius(radiusRow).BorderColor(t.Text.Alpha(0)).InsetShadow(0, 0, 0, 1, chosenLine(t))
	}
	if a.tasks.sel == it.key() && !once {
		// Chosen, it is a round block in the accent's breath and line; its
		// line under goes, keeping its room.
		row.Background(chosen(t)).Radius(radiusRow).BorderColor(t.Text.Alpha(0)).InsetShadow(0, 0, 0, 1, chosenLine(t))
		if a.tasks.reveal == it.key() { // gone to by the keyboard, it is brought into view
			row.ScrollIntoView()
			a.tasks.reveal = ""
		}
	}
	row.ContextMenu(func(m *ui.Menu) { a.taskMenu(m, it) })
	table := a.tasks.table
	row.Children(func() {
		if once { // done that time: a mark, not a key (the task to tick is in its list)
			ui.Box(c.Key("ticked")).Size(18, 18).Shrink(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) {
				rr := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
				p.Fill(rr, t.TextMuted.Alpha(0.5), rr.W/2)
				drawIcon(p, r, 18*0.62, iconCheck, t.Background)
			})
		} else {
			a.taskCircle(c, it, 18)
		}
		ui.Column(c).Grow(1).Shrink(1).Basis(0).MinWidth(0).Gap(2).PassThrough().Children(func() {
			// Its words, and after them what it is marked with: how
			// pressing, and its state when that is not the plain one.
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				title := ui.Text(c, it.node.Title).FontSize(textBody).SingleLine().Shrink(1).MinWidth(0)
				if narrowLayout {
					title.FontSize(textTitle)
				}
				if it.done() || once {
					title.TextColor(t.TextMuted).Strikethrough()
				}
				if !once {
					taskPills(c, it)
				}
			})
			sub := it.mapName
			if w := it.placeIn(); w != "" {
				sub += " · " + w
			}
			if table { // its map has a column of its own: here only where in it
				if it.where != "" && it.where != it.mapName && a.tasks.onMap == "" {
					ui.Text(c, it.where).FontSize(textCaption).TextColor(t.TextMuted).SingleLine()
				}
				return
			}
			ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
				mapDot(c, a.mapColor(it.path), 6) // its map's color
				ui.Text(c, sub).FontSize(textCaption).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0)
			})
		})
		if table {
			// The column of its project: its map, or, on a project's own
			// page, where in the map.
			ui.Row(c).Width(taskColProject).Shrink(0).Gap(7).AlignItems(ui.Center).PassThrough().Children(func() {
				if a.tasks.onMap != "" {
					ui.Text(c, it.where).FontSize(textSmall).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0)
					return
				}
				mapDot(c, a.mapColor(it.path), 7)
				ui.Text(c, it.mapName).FontSize(textSmall).TextColor(ink2(t)).SingleLine().Shrink(1).MinWidth(0)
			})
		}
		if p, ok := a.tasks.places[it.node.ID]; ok && !once { // where the AI would put it
			ui.Text(c, "→ "+p.label).FontSize(textSmall).TextColor(t.Accent).SingleLine().Shrink(2).MinWidth(60).PassThrough()
			if ghostButton(c.Key("take:"+it.node.ID), "放过去", "移到「"+p.label+"」下").Label("放过去 " + it.node.Title).Clicked() {
				a.later(func() { a.takePlace(it) })
			}
			if iconButton(c.Key("skip:"+it.node.ID), iconClose, "不放 "+it.node.Title, "不采纳这个建议", 22, true).Clicked() {
				delete(a.tasks.places, it.node.ID)
			}
		}
		if d := it.date(); d != nil {
			col := t.TextMuted
			if !once && (overdue || !it.done() && d.Before(today(a.now()))) {
				col = t.Danger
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
				ui.Row(c).Width(taskColDay).Shrink(0).PassThrough().Children(func() {
					ui.Spacer(c)
					mono(ui.Text(c, label).FontSize(textCaption).TextColor(col).NoWrap()) // late: in the danger's ink, no block (0.114)
				})
			} else {
				mono(ui.Text(c, label).FontSize(textCaption).TextColor(col).Shrink(0).PassThrough())
			}
		} else if table {
			// With no day, its column keeps its room: the project's stood
			// in it, out of line with the rows above.
			ui.Box(c).Width(taskColDay).Shrink(0).PassThrough()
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
func taskTableHead(c *ui.Context, ofMap bool) {
	t := c.Theme()
	second := "项目"
	if ofMap {
		second = "位置"
	}
	ui.Row(c.Key("table-head")).Height(28).Padding(0, 6).Gap(12).AlignItems(ui.Center).FillWidth().
		BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Children(func() {
		name := func(s string) ui.Element {
			return mono(ui.Text(c, s).FontSize(10.5).LetterSpacing(0.8).TextColor(faint(t)).NoWrap())
		}
		ui.Box(c).Width(18).Shrink(0)
		ui.Box(c).Grow(1).Basis(0).Children(func() { name("任务") })
		ui.Box(c).Width(taskColProject).Shrink(0).Children(func() { name(second) })
		ui.Row(c).Width(taskColDay).Shrink(0).Children(func() {
			ui.Spacer(c)
			name("日期")
		})
	})
}

// taskPills are the small tags after a task's words: how pressing it is,
// when it is, in its priority's color, and its state when that is not the
// plain one (an idea, or being done).
func taskPills(c *ui.Context, it taskItem) {
	t := c.Theme()
	task := it.node.Task
	if task == nil || it.done() {
		return
	}
	// A priority has its color; a state is gray with a dot of its own, so
	// that a row has one color on it, not three.
	// Each a hairline of its color round its word, no fill (0.114's
	// look); 进行中's dot breathes (liveDot).
	pill := func(key, text string, col ui.Color, dot bool) {
		_, ink := tinted(t, col)
		ui.Row(c.Key("pill:"+key)).Height(19).Padding(0, 6).Gap(5).Radius(4).AlignItems(ui.Center).Shrink(0).
			Border(1, col.Alpha(0.35)).PassThrough().Children(func() {
			if dot {
				if key == "state" && task.Status == model.StatusDoing {
					liveDot(c, "live", col)
				} else {
					ui.Box(c).Size(5, 5).Radius(3).Background(col)
				}
			}
			ui.Text(c, text).FontSize(11).FontWeight(600).TextColor(ink).NoWrap()
		})
	}
	if task.Priority != model.PriorityNone {
		pill("priority", task.Priority.Label(), taskPriorityColor(t, task.Priority), false)
	}
	switch task.Status {
	case model.StatusDoing:
		pill("state", "进行中", t.Success, true)
	case model.StatusIdea:
		pill("state", "想法", t.TextMuted, true)
	}
}

// taskCircle ticks a task off, or back on: an open circle in its
// priority's color, a check when done.
func (a *app) taskCircle(c *ui.Context, it taskItem, size float32) {
	t := c.Theme()
	col := taskPriorityColor(t, it.node.Task.Priority)
	done := it.done()
	box := ui.Box(c.Key("circle")).Size(size, size).Shrink(0).Cursor(ui.CursorPointer).Label("完成 " + it.node.Title)
	// Ticked, it fills from its middle and the check comes after; under
	// the pointer it shows a hint of the fill.
	target := float32(0)
	if done {
		target = 1
	}
	fill := box.AnimateTo("done", target, ui.Animation{Duration: motionFast, Ease: easeDetent, NonMotion: true})
	hint := box.AnimateTo("hover", b2f(box.Hovered() && !done), ui.Animation{Duration: motionQuick, NonMotion: true})
	// A small square of round corners (0.114's look; a circle before),
	// filled with the accent as it is ticked.
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		rr := ui.Rect{X: r.X + 1.5, Y: r.Y + 1.5, W: r.W - 3, H: r.H - 3}
		corner := rr.W * 0.3
		if hint > 0 {
			p.Fill(rr, col.Alpha(0.16*hint), corner)
		}
		if fill < 1 {
			p.Stroke(rr, col.Alpha(1-fill), corner, 1.5)
		}
		if fill > 0 {
			k := 0.5 + 0.5*fill // it grows as it fills
			in := ui.Rect{X: rr.X + rr.W*(1-k)/2, Y: rr.Y + rr.H*(1-k)/2, W: rr.W * k, H: rr.H * k}
			p.Fill(in, t.Accent.Alpha(0.85*fill), corner*k)
			drawIcon(p, r, size*0.62*k, iconCheck, ui.Hex("#FFFFFF").Alpha(fill))
		}
	})
	press(box, 0.88)
	if box.Clicked() {
		a.later(func() { a.setTaskDone(it, !done) })
	}
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func taskPriorityColor(t *ui.Theme, p model.Priority) ui.Color {
	switch p {
	case model.PriorityHigh:
		return ui.Hex("#D9605B")
	case model.PriorityMedium:
		return ui.Hex("#D4A836")
	case model.PriorityLow:
		return ui.Hex("#5B80D6")
	}
	return t.TextMuted
}

// taskMenu dates a task, sets its priority, or opens it.
func (a *app) taskMenu(m *ui.Menu, it taskItem) {
	day := today(a.now())
	set := func(d *time.Time) { a.later(func() { a.moveTaskDay(it, d) }) } // said, with the way back
	at := func(d time.Time) *time.Time { return &d }
	if m.Item("今天").Chosen() {
		set(at(day))
	}
	if m.Item("明天").Chosen() {
		set(at(day.AddDate(0, 0, 1)))
	}
	if m.Item("下周一").Chosen() {
		set(at(weekStart(day).AddDate(0, 0, 7)))
	}
	if m.Item("清除日期").Disabled(it.node.Task.Due == nil).Chosen() {
		set(nil)
	}
	m.Separator()
	if !onPhone { // no submenu on a phone, whose menu lays it out in the list (a task's priority is in its details)
		m.Submenu("优先级", func(m *ui.Menu) {
			for _, p := range []model.Priority{model.PriorityHigh, model.PriorityMedium, model.PriorityLow, model.PriorityNone} {
				if m.Item(p.Label()).Checked(it.node.Task.Priority == p).Chosen() {
					a.later(func() { a.editTask(it, "改优先级", func(n *model.Node) { n.Task.Priority = p }) })
				}
			}
		})
		m.Separator()
	}
	if m.Item("移到导图…").Chosen() {
		a.later(func() { a.moveTaskTo(it) })
	}
	if m.Item("存为随记").Disabled(len(a.taskClips(it.node)) > 0).Chosen() {
		a.later(func() { a.taskToMemo(it, true) })
	}
	if m.Item("改成随记（去掉任务）").Chosen() {
		a.later(func() { a.taskToMemo(it, false) })
	}
	m.Separator()
	if m.Item("在导图中打开").Chosen() {
		a.later(func() { a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
	}
}

// moveTaskTo asks which topic of which map a task goes under, and moves
// it there, its own topics with it: the way out of the inbox, without
// leaving the tasks' page.
func (a *app) moveTaskTo(it taskItem) {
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
