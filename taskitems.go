package main

import (
	"fmt"
	"hash/maphash"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// tasksState is the tasks' page.
type tasksState struct {
	open bool
	view int
	day  time.Time // the day the calendar shows, or is in
	// todayWas is the day it was when the page was last drawn: the day
	// shown follows it over midnight where it was today.
	todayWas time.Time
	add      string // the task being written
	showDone bool
	// doneShown is how many done tasks a list shows, when more than
	// doneStep, and doneView the list it is of (doneRows).
	doneShown, doneView int
	// repeatOwn is the task whose repeat is being made up in its details.
	repeatOwn string
	items     []taskItem
	// read is what has them gathered again when set to another time: the
	// app's tasksGathered holds the read they were gathered at, and of
	// what, with when every map's file was last looked at (tasksLooked),
	// times of the tick's shown nowhere. serial counts the gatherings
	// that found the items changed (print, of the items and their looks),
	// for what is worked out of them: a save, which has the maps looked
	// at anew, gathers the same items and leaves it.
	read   time.Time
	print  uint64
	serial int
	// remindOwn is the task whose time to remind at is being written,
	// remindText what is written, remindBad that it was not understood.
	remindOwn, remindText string
	remindBad             bool
	// spanOwn is the task whose time of day is being written, as remind's.
	spanOwn, spanText string
	spanBad           bool
	// weekScroll is how far the week's hours are scrolled; weekAt the week
	// it was set for, a week newly shown opening at its first hours.
	weekScroll *ui.ScrollState
	weekAt     time.Time
	weekDays   int
	// On the hours: the span being chosen by pressing (pick), the task
	// being written where it was chosen (draft), and a block's end being
	// dragged (stretch).
	pick    *hourPick
	draft   *hourDraft
	stretch *hourStretch
	// What the agents reported, as last gathered; how far back the list
	// looks (agentRanges); and when it was looked at before this time,
	// what came since being marked as new.
	agents        []agentItem
	agentsRead    time.Time
	agentsOf      tasksOf
	agentRange    int
	agentsFor     agentsOf // what agentsShown is of
	agentsShown   int      // how many entries the page shows, when more than agentsStep
	agentsSeenWas time.Time
	// allMaps has the left column show every project with tasks, not the
	// few starred and opened last.
	allMaps bool
	// reviewBack is how many weeks back the review looks.
	reviewBack int
	// reveal is the task the keyboard went to, to scroll to once.
	reveal string
	// sel is the task whose details show, as path#id; onMap the map whose
	// tasks show alone, "" for all.
	sel, onMap string
	// picked are the tasks chosen together, by their keys (taskpick.go),
	// pickFrom the one a ⇧ click chooses from; rowsWas the order of the
	// rows the list showed last frame, rowsNow this frame's.
	picked           map[string]bool
	pickFrom         string
	rowsWas, rowsNow []string
	// selRail is the task chosen from what waits in the column beside
	// the tasks: while its details show, that column stays.
	selRail string
	// The details edited: the title and the note, kept as they are typed
	// and saved as they are left; the subtask being written.
	title, note, draftOf string
	// titleWas and noteWas are the task's name and note as the draft was
	// taken of them: what is typed is what differs from them, and a task
	// changed meanwhile by an agent or the sync differs from them too.
	titleWas, noteWas string
	subtask           string
	// places are where the AI would put the tasks of the inbox, by their
	// nodes' IDs (sortout.go); placing while it is asked.
	places   map[string]taskPlace
	placing  bool
	placeErr string
	table    bool // the list has room to be a table, with a column for the project and the day
	// dueSeen are the tasks due or late as the reminders last looked, by
	// their keys (reminders.go); nil before the day's first look.
	dueSeen map[string]bool
}

// tasksOf is what the tasks were gathered of: the maps as read, the folder
// as scanned, the open map as edited, and which map is open.
type tasksOf struct {
	maps, scans, edits int
	open               string
}

func (it taskItem) key() string { return it.path + "#" + it.node.ID }

// taskItem is a task of a map.
type taskItem struct {
	path, mapName, sheet string
	node                 *model.Node // the map's, as read: not edited here
	where                string
}

// date is the task's day: the day it is due, or else the one it begins
// on. It is the calendar's day here (calendarDay): what the lists, the
// counts and the calendars all compare.
func (it taskItem) date() *time.Time {
	if t := it.node.Task; t.Due != nil {
		return calendarDay(t.Due)
	}
	return calendarDay(it.node.Task.Start)
}

// due is the day the task is due, the calendar's day here, or nil.
func (it taskItem) due() *time.Time { return calendarDay(it.node.Task.Due) }

// calendarDay is a day kept with a task as the calendar's day here: one
// written where the clocks say otherwise is that day still, not the hour
// of the day before or after that its midnight is here (model.DayIn).
func calendarDay(d *time.Time) *time.Time {
	if d == nil || d.Location() == time.Local {
		return d
	}
	day := model.DayIn(*d, time.Local)
	return &day
}

func (it taskItem) done() bool { return it.node.Task.Status == model.StatusDone }

// late reports whether the task is to do and its day is before day: the
// one rule of what is late, for the left column's count, the lists, the
// projects' figures, the week's review and the day's notification. They
// had each their own, by the day due alone or by either day, and the
// figure of one was not the list of the other.
func (it taskItem) late(day time.Time) bool {
	d := it.date()
	return countsAsTask(it) && d != nil && d.Before(day)
}

// doneAt is when the task was done, for what counts the done: one ticked
// off, or one that repeats and was done a time, which is to do again on
// its next day and was done all the same (it never counted among 做完,
// 已完成 nor the week's review).
func (it taskItem) doneAt() *time.Time {
	if t := it.node.Task; it.done() || t.Repeat != nil {
		return t.DoneAt
	}
	return nil
}

// doneOn reports whether the task was done on the day.
func (it taskItem) doneOn(day time.Time) bool {
	at := it.doneAt()
	return at != nil && sameDay(at.In(day.Location()), day)
}

// taskWhen is when a task is: its days, its time of day and when it
// reminds, kept before they are changed to be given back (撤销).
type taskWhen struct {
	due, start      *time.Time
	at, end, remind string
}

func whenOf(t *model.Task) taskWhen {
	day := func(d *time.Time) *time.Time {
		if d == nil {
			return nil
		}
		c := *d
		return &c
	}
	return taskWhen{day(t.Due), day(t.Start), t.Time, t.EndTime, t.Remind}
}

func (w taskWhen) put(t *model.Task) {
	if t != nil {
		t.Due, t.Start, t.Time, t.EndTime, t.Remind = w.due, w.start, w.at, w.end, w.remind
	}
}

// taskDrag is a task dragged to a day.
type taskDrag struct{ path, id string }

// openTasks shows the tasks in the main area: 今天, gathered anew.
func (a *app) openTasks() {
	a.goToday()
	if a.tasks.day.IsZero() {
		a.tasks.day = today(a.now())
	}
	a.tasks.read = time.Time{}
}

// taskItems are the tasks of all the maps, the open one as it is edited.
// They are gathered again when a map was read anew (every map's file is
// looked at once a tick, indexed), when the folder was scanned, when the
// open map changed (a.edits), and when what changed a task asks for it
// (tasks.read set to another time); else they stand, frame after frame.
// What is given is not to be changed in place.
func (a *app) taskItems() []taskItem {
	if at := a.looked(); at != a.tasksLooked || at.tick.IsZero() {
		a.tasksLooked = at
		for _, fi := range a.files {
			if fi.Path != a.path {
				a.indexed(fi.Path)
			}
		}
	}
	of := tasksOf{a.memo.maps, a.memo.scans, a.edits, a.path}
	if g := &a.tasksGathered; of == g.of && a.tasks.read.Equal(g.read) && !a.tasks.read.IsZero() {
		return a.tasks.items
	}
	if a.tasks.read.IsZero() {
		a.tasks.read = a.now()
	}
	a.tasksGathered = tasksGathered{of, a.tasks.read}
	var items []taskItem
	for _, fi := range a.files {
		f := a.file
		if fi.Path != a.path {
			f = a.indexed(fi.Path)
		}
		if f == nil {
			continue
		}
		for _, tn := range f.Tasks() {
			items = append(items, taskItem{path: fi.Path, mapName: mapName(fi.Path), sheet: tn.Sheet.ID, node: tn.Node,
				where: strings.Join(tn.Parents, " › ")})
		}
	}
	slices.SortStableFunc(items, func(x, y taskItem) int {
		dx, dy := x.date(), y.date()
		switch {
		case dx == nil && dy == nil:
		case dx == nil:
			return 1
		case dy == nil:
			return -1
		case !dx.Equal(*dy):
			return dx.Compare(*dy)
		}
		return int(y.node.Task.Priority) - int(x.node.Task.Priority)
	})
	if p := itemsPrint(items); p != a.tasks.print || a.tasks.serial == 0 {
		a.tasks.print = p
		a.tasks.serial++
		a.tasks.items = items
	}
	return a.tasks.items
}

// tasksGathered is what the tasks were last gathered of (taskItems).
type tasksGathered struct {
	of   tasksOf
	read time.Time
}

// itemsPrint is one number of the items, in their order, with their
// topics' looks: the same for items gathered again of what is unchanged.
func itemsPrint(items []taskItem) uint64 {
	var h maphash.Hash
	h.SetSeed(markSeed)
	for _, it := range items {
		h.WriteString(it.path)
		h.WriteByte(0)
		h.WriteString(it.sheet)
		h.WriteByte(0)
		h.WriteString(it.where)
		h.WriteByte(0)
		maphash.WriteComparable(&h, it.node)
		maphash.WriteComparable(&h, it.node.Look())
	}
	return h.Sum64()
}

// editTask changes a task in its map, saved as an edit of it, and tells
// whether it did: what says the change is not to say it of one not made.
func (a *app) editTask(it taskItem, note string, fn func(n *model.Node)) bool {
	err := a.editMapAt(it.path, note, func(f *model.File) error {
		n := f.Node(it.node.ID)
		if n == nil {
			return fmt.Errorf("找不到任务「%s」", it.node.Title)
		}
		fn(n)
		return nil
	})
	if err != nil {
		a.tell("没有改成：" + err.Error())
	} else {
		a.remindOwn(it.key()) // changed here today: the day is not said for it alone
	}
	a.tasks.read = time.Time{}
	return err == nil
}

// setTaskDone ticks a task off, or back on. Ticked off, it says so with
// the way back, whether it is done or, repeating, to do again on its next
// day: all that the tick changed is as it was, its days, its state, when
// and how many times it was done.
func (a *app) setTaskDone(it taskItem, done bool) {
	st := model.StatusTodo
	if done {
		st = model.StatusDone
	}
	// As it is before the edit, and the day it comes again counted from
	// that: a task of the open map is the map's own node, which the edit
	// changes, and its day read after was the next one's already, the day
	// said the one after next.
	task := it.node.Task
	was, status, times, doneAt := whenOf(task), task.Status, task.Times, task.DoneAt
	now := a.now()
	rep, next := task.Repeat, time.Time{}
	if rep != nil {
		next = rep.Next(it.due(), now)
		if rep.Ended(next, times+1) {
			rep = nil // its last time: done as any task
		}
	}
	if !a.editTask(it, "完成任务", func(n *model.Node) { n.SetStatus(st, now) }) || !done || status == model.StatusDone {
		return
	}
	said := "已完成「" + it.node.Title + "」"
	if rep != nil {
		said = "做完一次，下一次：" + dayLabel(next, now)
	}
	a.tellUndo(said, func() {
		a.editTask(it, "撤销完成", func(n *model.Node) {
			if n.Task == nil {
				return
			}
			n.SetStatus(status, a.now()) // its marker with it
			was.put(n.Task)
			n.Task.Status, n.Task.Times, n.Task.DoneAt = status, times, doneAt
		})
	})
}

// setTaskDay dates a task: its due day, a start after it going; or none,
// its start with it (left, the task stayed on that day, and late, though
// 已清除日期 was said, 0.114.1).
func (a *app) setTaskDay(it taskItem, day *time.Time) bool {
	return a.editTask(it, "改任务日期", func(n *model.Node) {
		if n.Task == nil {
			n.SetStatus(model.StatusTodo, a.now())
		}
		n.Task.Due = day
		if day == nil || n.Task.Start != nil && n.Task.Start.After(*day) {
			n.Task.Start = nil
		}
	})
}

// moveTaskDay dates a task from where it is shown, dropped on a day or by
// its menu or the search's key, and says so with the way back: its days,
// its time and when it reminds as they were. (The hours' moves said so;
// these changed a day and said nothing, or said it with no way back.)
func (a *app) moveTaskDay(it taskItem, day *time.Time) {
	due := it.due()
	if day == nil && it.date() == nil || day != nil && due != nil && sameDay(*due, *day) {
		return // its day already (none: neither due nor started)
	}
	was := whenOf(it.node.Task)
	if !a.setTaskDay(it, day) {
		return
	}
	said := "已清除日期"
	if day != nil {
		said = "已改到" + dayLabel(*day, a.now())
	}
	a.tellUndo(said+"：「"+it.node.Title+"」", func() {
		a.editTask(it, "撤销改日期", func(n *model.Node) { was.put(n.Task) })
	})
}

// postponeToToday puts tasks that are late on today, and says so with the
// way to take it back: each has again the days it had.
func (a *app) postponeToToday(items []taskItem) {
	day := today(a.now())
	type was struct {
		it         taskItem
		due, start *time.Time
	}
	var before []was
	for _, it := range items {
		task := it.node.Task
		if task == nil || it.done() {
			continue
		}
		before = append(before, was{it, task.Due, task.Start})
		late := task.Due == nil // late by the day it starts on: that day moves
		a.editTask(it, "顺延到今天", func(n *model.Node) {
			d := day
			if late {
				n.Task.Start = &d
				return
			}
			n.Task.Due = &d
			if n.Task.Start != nil && n.Task.Start.After(d) {
				n.Task.Start = nil
			}
		})
	}
	if len(before) == 0 {
		return
	}
	a.tellUndo(fmt.Sprintf("%d 件任务顺延到今天", len(before)), func() {
		for _, w := range before {
			a.editTask(w.it, "撤销顺延", func(n *model.Node) {
				if n.Task != nil {
					n.Task.Due, n.Task.Start = w.due, w.start
				}
			})
		}
	})
}

// dayLabel names a day near now: 今天, 明天, 周三, 11月20日.
func dayLabel(d, now time.Time) string {
	day := today(now)
	// In days, not in hours by 24: a day of 23 hours, where the clocks
	// change, made tomorrow today.
	switch n := daysBetween(day, d); {
	case n == 0:
		return "今天"
	case n == 1:
		return "明天"
	case n == -1:
		return "昨天"
	case n > 1 && n < 7:
		return weekdayName(d)
	}
	if d.Year() != day.Year() {
		return d.Format("2006年1月2日")
	}
	return fmt.Sprintf("%d月%d日", d.Month(), d.Day())
}

func weekdayName(d time.Time) string {
	return "周" + []string{"日", "一", "二", "三", "四", "五", "六"}[d.Weekday()]
}

// weekStart is the Monday of the week of d.
// weekOf is the first day of the calendars' week of the day d: Monday,
// or Sunday as the settings say (config.WeekFromSunday).
func (a *app) weekOf(d time.Time) time.Time {
	if a.cfg.WeekFromSunday {
		return today(d).AddDate(0, 0, -int(d.Weekday()))
	}
	return weekStart(d)
}

func weekStart(d time.Time) time.Time {
	wd := int(d.Weekday())
	if wd == 0 {
		wd = 7
	}
	return today(d).AddDate(0, 0, 1-wd)
}

// countsAsTask reports whether a task not done is counted among what is
// to do: an idea with no day is not, wherever it is counted (the lists'
// counts and the projects' are one count: 全部 said 12 beside a project
// of 24).
func countsAsTask(it taskItem) bool {
	return !it.done() && !(it.node.Task.Status == model.StatusIdea && it.date() == nil)
}

// ensureInbox makes the inbox, where tasks and notes written in a line go,
// when there is none.
func (a *app) ensureInbox() error {
	path := a.inboxPath()
	if modTime(path).IsZero() {
		f := model.NewFile(inboxName)
		f.Sheets[0].Root.Note = "随手记下的想法和待办，之后整理到对应的导图里（在主题的菜单里选「移到其他导图…」）。"
		if err := f.Save(path); err != nil {
			return err
		}
		a.refreshFiles()
	}
	return nil
}

// taskListCounts are how many tasks each list of the page holds, open.
func (a *app) taskListCounts(items []taskItem) map[int]string {
	day, inbox := today(a.now()), a.inboxPath()
	n := map[int]int{}
	for _, it := range items {
		if it.done() {
			continue
		}
		if it.path == inbox {
			n[tasksInbox]++
		}
		if !countsAsTask(it) {
			continue
		}
		n[tasksAll]++
		if d := it.date(); d != nil {
			if it.late(day) {
				n[tasksLate]++
			}
			if d.Before(day.AddDate(0, 0, 1)) {
				n[tasksToday]++
			}
			if d.Before(day.AddDate(0, 0, 7)) {
				n[tasksWeekAhead]++
			}
		}
	}
	out := map[int]string{}
	for k, v := range n {
		if v > 0 {
			out[k] = fmt.Sprint(v)
		}
	}
	return out
}

// placeIn is where in its map a task is, without the map's central
// topic: beside the map's name it says little, as on the map's own list
// of tasks (0.114.1; 「ergora · ergora › 架构」 had said it twice, and
// 「使用指南 · 我的项目 › 功能」 said the map two ways).
func (it taskItem) placeIn() string {
	_, w, _ := strings.Cut(it.where, " › ")
	return w
}
