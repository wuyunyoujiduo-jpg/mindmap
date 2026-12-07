package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// 任务, as TickTick has it: the tasks of every map in one place, as lists
// (today, the next 7 days, all) and as a calendar (a day, a week, a
// month). A task is ticked off by its circle, dated by dragging it to a
// day or from its menu, and added in a line with its day in words
// ("明天 写周报"), to the inbox.

// Views of the tasks.
const (
	tasksToday = iota
	tasksWeekAhead
	tasksAll
	tasksDay
	tasksWeek
	tasksMonth
	tasksInbox   // the tasks written down, not yet put in a map
	tasksDone    // those done, the last first
	tasksWaiting // what was written down and waits for a place
	tasksOfMap   // not a list of the left column: how a project's tasks are grouped
	tasksReview  // the week looked back on: what was done, what slipped, what was kept
	tasksLate    // what is late and not done, alone
	tasksAgents  // what the AI agents reported, by day and project (agents.go)
)

// The lists of the tasks' page, as its left column shows them (todaySide).
var taskLists = []struct {
	view       int
	name, icon string
}{{tasksToday, "今天", "calendar"}, {tasksWeekAhead, "最近 7 天", "calendar-week"}, {tasksInbox, "收件箱", "inbox"}, {tasksAll, "全部", "list"}, {tasksDone, "已完成", "circle-check"}}

// todayWidth is the width of 今天's column where it is a list: narrower
// than a page's, for it is read down.
const todayWidth = 760

// tasksView is 今天, the tasks' page.
func (a *app) tasksView(c *ui.Context) {
	a.tasks.rowsWas, a.tasks.rowsNow = a.tasks.rowsNow, a.tasks.rowsWas[:0]
	a.mods = c.Modifiers() // ⌘ or ⇧ with a click chooses several (taskpick.go)
	// The day shown follows midnight where it was today: the app left open
	// over a night, the calendars showed yesterday as their day, and a
	// line with no day was kept on it, late as it was written.
	if d := today(a.now()); !a.tasks.todayWas.Equal(d) {
		if a.tasks.day.IsZero() || a.tasks.day.Equal(a.tasks.todayWas) {
			a.tasks.day = d
		}
		a.tasks.todayWas = d
	}
	// Off the hours, nothing is being chosen or drawn there: a press held
	// as the page was left wrote a task where it began, on coming back.
	if a.tasks.view != tasksWeek && a.tasks.view != tasksDay {
		a.tasks.pick, a.tasks.stretch = nil, nil
	}
	all := a.taskItems()
	items := all
	if a.tasks.onMap != "" {
		items = slices.DeleteFunc(slices.Clone(all), func(it taskItem) bool { return it.path != a.tasks.onMap })
	}
	now := a.now()
	// The page's column, as every page's: its heading, the line to add a
	// task, then the lists with the week beside them. The week and the
	// month take the page's width under the heading. The details of the
	// task chosen stand on the right, the page's height.
	calendar := a.tasks.view == tasksWeek || a.tasks.view == tasksMonth || a.tasks.view == tasksDay
	// What waits for a place stands with today's tasks, of no one project:
	// under them, cut from them by a band; in a wide window beside them, in
	// a column of its own, the tasks' column wider for the room there is.
	band := a.tasks.view == tasksToday && a.tasks.onMap == ""
	roomy := band && a.todayRoom(c) >= railRoom
	// A task chosen in the list has its details beside the list: what
	// waits gives its column up and is under the tasks meanwhile. It stood
	// between the two, the user found, the details of a task a column away
	// from the task. Chosen from what waits, it stays, the details beside
	// it: a click does not take away what was clicked.
	rail := roomy && (a.tasks.sel == "" || a.tasks.sel == a.tasks.selRail)
	// With room, the list is a table: a column for a task's project and
	// one for its day, named once over them.
	plain := a.tasks.view == tasksWaiting || a.tasks.view == tasksReview || a.tasks.view == tasksAgents // a page of its own, not a list of tasks
	a.tasks.table = !calendar && !plain && a.todayRoom(c) >= tableRoom
	listWidth := float32(todayWidth)
	switch {
	case a.tasks.sel != "" && !rail && !calendar:
		// With a task chosen the list takes all the room up to its
		// details, as TickTick's does: capped, on a large screen it left a
		// blank column between the two, which the user asked about.
		listWidth = 4000
	case roomy:
		listWidth = 920
	}
	ui.Row(c.Key("tasks")).Grow(1).AlignItems(ui.Stretch).Label("任务").Children(func() {
		ui.Column(c).Grow(3).Basis(0).MinWidth(0).Children(func() {
			top := pageColumn(c, "tasks-top", false)
			if !calendar {
				top.MaxWidth(listWidth + 56) // one calm column, as what is under it
			}
			top.Children(func() {
				a.tasksHead(c, all)
				if !plain && !narrowLayout { // a phone's is the bar at the window's foot (phoneBar)
					a.tasksAdd(c, now) // onto the day chosen; a list's, onto its own
				}
			})
			if calendar {
				ui.Column(c).Grow(1).Basis(0).MinHeight(0).FillWidth().Margin(10, 0, 0).Children(func() {
					switch a.tasks.view {
					case tasksWeek:
						a.weekView(c, items)
					case tasksDay:
						if narrowLayout {
							a.phoneWeek(c)
						}
						a.hoursView(c, items, []time.Time{today(a.tasks.day)})
					default:
						a.monthView(c, items)
					}
				})
				return
			}
			// One column, read down: what is to do, by its lists, then what was
			// written down and waits for a place.
			ui.Scroll(c.Key(fmt.Sprint("today-scroll:", a.tasks.view))).Grow(1).Basis(0).MinHeight(0).Children(func() {
				foot := float32(40)
				if band && !rail {
					foot = 22
				}
				pageColumn(c, "tasks-column", false).MaxWidth(listWidth+56).Padding(4, pagePad(), foot).Gap(6).Children(func() {
					// Which list shows is chosen in the left column (todaySide).
					if a.tasks.view == tasksWaiting {
						a.homeWaiting(c)
						return
					}
					if a.tasks.view == tasksReview {
						a.weekReview(c, all)
						return
					}
					if a.tasks.view == tasksAgents {
						a.agentsView(c)
						return
					}
					if band { // what the agents reported since it was last looked at
						a.agentsLine(c)
						a.diaLine(c)
					}
					a.taskList(c, items)
				})
				if band && !rail {
					a.waitingBand(c, items)
				}
			})
		})
		if rail {
			a.waitingRail(c, items)
		}
		if a.picking() {
			if items := a.pickedItems(all); len(items) > 1 {
				sheet(c, "task-sheet", 400, a.unpick, func() { a.pickedSheet(c, items) })
			}
		}
		for _, it := range all {
			if it.key() == a.tasks.sel && !a.picking() {
				// The task chosen, in a sheet over the page's right.
				sheet(c, "task-sheet", 400, func() { a.saveTaskDrafts(); a.tasks.sel, a.tasks.draftOf = "", "" }, func() { a.taskDetail(c, it) })
			}
		}
	})
}

// tasksHead is the tasks' heading: the map whose tasks show, the weeks or
// months to go through, and how they show.
func (a *app) tasksHead(c *ui.Context, all []taskItem) {
	now := a.now()
	th := c.Theme()
	// The day, large, and under it how it stands; at the end what narrows
	// the tasks and how they show.
	line := ui.Row
	if narrowLayout {
		line = ui.Column // on a phone, how they show goes under the day's figures
	}
	// What is at its end stands level with the day's name, as in the draft
	// (0.114): under it the strip of figures takes the page's width.
	var under func() // the strip of figures, under the whole head (0.114)
	head := line(c.Key("tasks-head")).MinHeight(64).Padding(16, 0, 12).Gap(10).AlignItems(ui.Start).Shrink(0).FillWidth().DragWindow()
	if narrowLayout {
		head.AlignItems(ui.Stretch).MinHeight(0).Padding(2, 0, 8)
	}
	head.Children(func() {
		ui.Column(c).Gap(3).Grow(1).Shrink(1).MinWidth(0).Children(func() {
			name := "今天"
			for _, l := range taskLists {
				if l.view == a.tasks.view {
					name = l.name
				}
			}
			switch a.tasks.view {
			case tasksWaiting:
				name = "等着归位"
			case tasksReview:
				name = "本周回顾"
			case tasksLate:
				name = "已逾期"
			case tasksAgents:
				name = "AI 动态"
			case tasksWeek, tasksMonth, tasksDay:
				name = "日程"
			}
			if a.tasks.onMap != "" {
				name = mapName(a.tasks.onMap)
			}
			ui.Row(c).Gap(10).AlignItems(ui.End).Children(func() {
				ui.Text(c, name).FontSize(26).FontWeight(700).LetterSpacing(-0.7).LineHeight(1.2).NoWrap()
				if path := a.tasks.onMap; path != "" { // a project's tasks: the way to its map, and to its record
					record := a.tasks.view == tasksAgents
					if record {
						ui.Text(c, "项目记录").FontSize(textBody).TextColor(ink2(th)).Margin(0, 0, 4).NoWrap()
					}
					ui.Row(c).Gap(4).Margin(0, 0, 2).Children(func() {
						if textLink(c, "打开导图 ›", "打开导图").Clicked() {
							a.later(func() { _ = a.open(path) })
						}
						switch {
						case record:
							if textLink(c, "任务 ›", "看这个项目的任务").Clicked() {
								a.tasks.view = tasksAll
							}
						case len(a.mapFile(path).LogOrNil()) > 0:
							if textLink(c, "项目记录 ›", "AI 在这个项目上做过什么、定过什么").Clicked() {
								a.later(func() { a.showAgents(path) })
							}
						}
					})
					return
				}
				// The day in the monospace, with its week of the year (0.114).
				_, wk := now.ISOWeek()
				mono(ui.Text(c, fmt.Sprintf("%s · %s · W%02d", now.Format("2006-01-02"), weekdays[now.Weekday()], wk)).FontSize(textSmall).TextColor(th.TextMuted)).
					Margin(0, 0, 5).NoWrap()
			})
			if path := a.tasks.onMap; path != "" {
				open, done := 0, 0
				for _, it := range all { // as the left column counts them (countsAsTask)
					switch {
					case it.path != path:
					case it.done():
						done++
					case countsAsTask(it):
						open++
					}
				}
				if a.tasks.view != tasksAgents { // the record's figures head its own page
					under = func() {
						figureStrip(c, []figureCell{{figure{open, "要做"}, toneInk}, {figure{done, "做完"}, toneDone}}, nil)
						meter(c, "meter", done, open+done)
					}
				}
				return
			}
			if !a.tasks.ofDay() { // the day's figures are the day's lists' and the calendars', not another list's (0.114.1)
				return
			}
			// The day in figures, one strip, and under it a meter of what
			// is done of it (0.114, the draft the user chose): to do, done,
			// late, waiting for a place; at its end 收工.
			due, doneN := a.dueToday(now), len(a.doneToday(now))
			lateN := 0
			for _, it := range due {
				if it.late(today(now)) { // the one count of what is late
					lateN++
				}
			}
			cells := []figureCell{{figure{len(due), "要做"}, toneInk}, {figure{doneN, "做完"}, toneDone}}
			if lateN > 0 {
				cells = append(cells, figureCell{figure{lateN, "逾期"}, toneLate})
			}
			var tail func()
			// The day's end: what is left of it gone through (wrapup.go).
			if a.tasks.view == tasksToday && len(due) > 0 && !narrowLayout {
				tail = func() {
					if accentLink(c, "收工", "收工", "把今天没做完的逐条安排好：做完、明天、下周一、放回项目或不做了").Clicked() {
						a.later(a.startWrapUp)
					}
				}
			}
			// What waits for a place is counted where it is gone to (the
			// left column's row, the band at the list's foot), not a third
			// time here (0.114.1).
			said := fmt.Sprintf("%d 件要做，做完 %d 件", len(due), doneN)
			if a.tasks.view == tasksWeek || a.tasks.view == tasksMonth || a.tasks.view == tasksDay {
				// The calendars keep their room for the hours: the figures
				// in a line, as before the strip.
				figs := make([]figure, len(cells))
				for i, f := range cells {
					figs[i] = f.figure
				}
				figures(c, figs...).Margin(6, 0, 0).Label(said)
				return
			}
			under = func() {
				figureStrip(c, cells, tail).Label(said)
				meter(c, "meter", doneN, len(due)+doneN)
			}
		})
		if narrowLayout {
			// A phone's: the list, or a day's hours (日程) under a strip of
			// its week (phoneWeek); no week nor month, too narrow there.
			if a.tasks.view == tasksWeek || a.tasks.view == tasksMonth {
				a.tasks.view = tasksDay
			}
			mode := 0
			if a.tasks.view == tasksDay {
				mode = 1
			}
			if a.tasks.view != tasksToday && a.tasks.view != tasksDay {
				return // of today's list alone: 等着归位 and 本周回顾 showed it, chosen as 列表
			}
			ui.Row(c.Key("tasks-mode-row")).FillWidth().Margin(4, 0, 0).Children(func() {
				if m := segmented(c, "tasks-mode", "列表或日程", []string{"列表", "日程"}, mode); m != mode {
					a.tasks.view = []int{tasksToday, tasksDay}[m]
				}
			})
			return
		}
		if a.cfg.HideTree { // with no left column, the map to narrow by is here
			a.taskMapMenu(c, all)
		}
		if a.tasks.view == tasksWeek || a.tasks.view == tasksMonth || a.tasks.view == tasksDay {
			a.calendarNav(c)
		}
		if !a.tasks.ofDay() { // how today shows: on another list it would say 列表 chosen of a list it is not
			return
		}
		mode := 0
		switch a.tasks.view {
		case tasksDay:
			mode = 1
		case tasksWeek:
			mode = 2
		case tasksMonth:
			mode = 3
		}
		if m := tabGroup(c, "tasks-mode", []string{"列表", "日", "周", "月"}, mode); m != mode {
			a.tasks.view = []int{tasksToday, tasksDay, tasksWeek, tasksMonth}[m]
		}

	})
	if under != nil {
		ui.Column(c.Key("tasks-figures")).Gap(8).FillWidth().Shrink(0).Margin(0, 0, 14).Children(under)
	}
}

// tasksAdd is the line to add a task, which says the day and the
// priority it reads as it is written.
func (a *app) tasksAdd(c *ui.Context, now time.Time) {
	t := c.Theme()
	box := captureBox(c, "tasks-add")
	box.Children(func() {
		glyph(c, iconPlus, 15, t.Accent)
		// The day a line with none goes on, said where it is not today's
		// list's own: the calendars each have one, and the week's was
		// nowhere to be read.
		day := a.addDay(now)
		ph := "添加任务，如「明天 写周报 !高」"
		switch a.tasks.view {
		case tasksDay, tasksWeek:
			ph = "添加任务，不写日期就记在" + dayLabel(*day, now) + "，时间格里也能直接新建"
		case tasksMonth:
			ph = "添加任务，不写日期就记在" + dayLabel(*day, now)
		}
		in := ui.TextInputBase(c.Key("task-add"), &a.tasks.add).Placeholder(ph).FontSize(textBody + 1).Grow(1).Label("添加任务")
		captureFocus(c, box, in)
		// What the line says, as it is written: its day and time, how it
		// repeats, its priority, each as it will be kept (readTaskLine).
		if strings.TrimSpace(a.tasks.add) != "" {
			tl := readTaskLine(a.tasks.add, now, day, "", "")
			if when := tl.day(now); when != "" {
				pill(c, when, t.Background, t.Text)
			}
			if tl.repeat != nil {
				pill(c, tl.repeat.Label(), t.Background, t.Text)
			}
			if tl.prio != model.PriorityNone {
				pill(c, tl.prio.Label(), t.Background, taskPriorityColor(t, tl.prio))
			}
		}
		if in.Submitted() && strings.TrimSpace(a.tasks.add) != "" {
			line := a.tasks.add
			a.tasks.add = ""
			a.later(func() { a.addTask(line, day) })
		}
	})
}

// addDay is the day a task written in the line to add one goes on where
// its line says none: on today's list, today; in the day shown, that day;
// in the week, today when it is in the week shown, else the week's first
// day (it was the day last looked at, which the week does not show); in
// the month, the day chosen, said on the line; on the other lists, none.
func (a *app) addDay(now time.Time) *time.Time {
	var d time.Time
	switch a.tasks.view {
	case tasksToday:
		d = today(now)
	case tasksDay, tasksMonth:
		d = a.tasks.day
	case tasksWeek:
		d = a.weekOf(a.tasks.day)
		if t := today(now); !t.Before(d) && t.Before(d.AddDate(0, 0, 7)) {
			d = t
		}
	default:
		return nil
	}
	return &d
}

// taskMapMenu chooses the map whose tasks show alone, as TickTick's lists.
func (a *app) taskMapMenu(c *ui.Context, items []taskItem) {
	open := map[string]int{}
	for _, it := range items {
		if countsAsTask(it) {
			open[it.path]++
		}
	}
	label := "全部导图"
	if a.tasks.onMap != "" {
		label = mapName(a.tasks.onMap)
	}
	dropButton(c, "tasks-map", label, "按导图筛选", "只看一张导图的任务").Menu(func(m *ui.Menu) {
		if m.Item("全部导图").Checked(a.tasks.onMap == "").Chosen() {
			a.tasks.onMap = ""
		}
		m.Separator()
		for _, fi := range a.files {
			if n := open[fi.Path]; n > 0 || a.tasks.onMap == fi.Path {
				path := fi.Path
				if m.Item(fmt.Sprintf("%s  %d", mapName(path), n)).Checked(a.tasks.onMap == path).Chosen() {
					a.chooseMap(path)
				}
			}
		}
	})
}

// calendarNav goes back and forth by a day, a week or a month, and back to
// today.
func (a *app) calendarNav(c *ui.Context) {
	t := c.Theme()
	step := func(n int) {
		switch a.tasks.view {
		case tasksDay:
			a.tasks.day = a.tasks.day.AddDate(0, 0, n)
		case tasksWeek:
			a.tasks.day = a.tasks.day.AddDate(0, 0, 7*n)
		default:
			first := time.Date(a.tasks.day.Year(), a.tasks.day.Month(), 1, 0, 0, 0, 0, a.tasks.day.Location())
			a.tasks.day = first.AddDate(0, n, 0)
		}
	}
	d := a.tasks.day
	var label string
	switch a.tasks.view {
	case tasksDay:
		label = fmt.Sprintf("%d月%d日 %s", d.Month(), d.Day(), weekdayName(d))
	case tasksWeek:
		s := a.weekOf(d)
		e := s.AddDate(0, 0, 6)
		label = fmt.Sprintf("%d月%d日 – %d月%d日", s.Month(), s.Day(), e.Month(), e.Day())
	default:
		label = fmt.Sprintf("%d年%d月", d.Year(), d.Month())
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		if iconButton(c, iconBack, "上一个", "往前", 26, true).Clicked() {
			step(-1)
		}
		ui.Text(c, label).FontSize(textBody).FontWeight(700).MinWidth(120).TextAlign(ui.Center)
		if iconButton(c, iconForward, "下一个", "往后", 26, true).Clicked() {
			step(1)
		}
		if ghostButton(c, "今天", "回到今天").Clicked() {
			a.tasks.day = today(a.now())
		}
	})
	// ← and → go back and forth, while nothing is written in.
	if !c.FocusTakesText() && a.tasks.draft == nil {
		if c.Shortcut(0, ui.KeyLeft) {
			step(-1)
		}
		if c.Shortcut(0, ui.KeyRight) {
			step(1)
		}
	}
	_ = t
}

// taskList is the lists: today (with what is overdue), the next 7 days a
// day each, all by when, a project's, the inbox, what is late, what is
// done.
func (a *app) taskList(c *ui.Context, items []taskItem) {
	t := c.Theme()
	now := a.now()
	day := today(now)
	type group struct {
		title  string
		danger bool
		drop   *time.Time // the day a task dropped on the group goes to
		day    *time.Time // the day it is, where it is one day
		items  []taskItem
	}
	var groups []*group
	var done []taskItem
	add := func(title string, danger bool, drop *time.Time) *group {
		g := &group{title: title, danger: danger, drop: drop}
		groups = append(groups, g)
		return g
	}
	at := func(d time.Time) *time.Time { return &d }
	view := a.tasks.view
	if a.tasks.onMap != "" && (view == tasksToday || view == tasksWeekAhead || view == tasksAll) {
		view = tasksOfMap // a project's: all that is not done, by when
	}
	// What is listed is what is counted: a task to do (countsAsTask: an
	// idea with no day is none yet), late by the one rule (late), and done
	// today whether it has a day or not, one that repeats and was done a
	// time among them (doneOn), as the page's head and the left column
	// count them.
	switch view {
	case tasksOfMap:
		over, todayG, later, undated := add("已逾期", true, at(day)), add("今天", false, at(day)), add("之后", false, nil), add("没定日期", false, nil)
		for _, it := range items {
			if it.doneOn(now) {
				done = append(done, it)
			}
			d := it.date()
			switch {
			case !countsAsTask(it):
			case d == nil:
				undated.items = append(undated.items, it)
			case d.Before(day):
				over.items = append(over.items, it)
			case sameDay(*d, day):
				todayG.items = append(todayG.items, it)
			default:
				later.items = append(later.items, it)
			}
		}
	case tasksToday:
		over, todayG := add("已逾期", true, at(day)), add("今天", false, at(day))
		var next []taskItem
		for _, it := range items {
			if it.doneOn(now) {
				done = append(done, it)
			}
			d := it.date()
			switch {
			case d == nil || !countsAsTask(it):
			case d.Before(day):
				over.items = append(over.items, it)
			case sameDay(*d, day):
				todayG.items = append(todayG.items, it)
			case d.Before(day.AddDate(0, 0, 8)): // tomorrow and the six days after it: seven
				next = append(next, it)
			}
		}
		// What comes in the days after, under today's: the page is not
		// left half empty, and tomorrow is seen coming.
		if len(next) > 0 {
			add("接下来 7 天", false, at(day.AddDate(0, 0, 1))).items = next // dropped there, a task is tomorrow's
		}
	case tasksWeekAhead:
		over := add("已逾期", true, at(day))
		days := make([]*group, 7)
		for i := range days {
			d := day.AddDate(0, 0, i)
			title := dayLabel(d, now)
			if i > 1 {
				title = fmt.Sprintf("%s  %d月%d日", weekdayName(d), d.Month(), d.Day())
			}
			days[i] = add(title, false, at(d))
			days[i].day = at(d)
		}
		for _, it := range items {
			d := it.date()
			if d == nil {
				continue
			}
			if it.done() {
				if !d.Before(day) && d.Before(day.AddDate(0, 0, 7)) {
					done = append(done, it)
				}
				continue
			}
			if d.Before(day) {
				over.items = append(over.items, it)
			} else if i := daysBetween(day, *d); i < 7 {
				days[i].items = append(days[i].items, it)
			}
		}
	case tasksLate:
		g := add("已逾期", true, at(day))
		for _, it := range items {
			if it.late(day) {
				g.items = append(g.items, it)
			}
		}
	case tasksInbox:
		g := add("收件箱", false, nil)
		for _, it := range items {
			if it.path != a.inboxPath() {
				continue
			}
			if it.done() {
				done = append(done, it)
			} else {
				g.items = append(g.items, it)
			}
		}
	case tasksDone:
		g := add("已完成", false, nil)
		for _, it := range items {
			if it.done() || it.doneAt() != nil { // one that repeats, by when it was last done
				g.items = append(g.items, it)
			}
		}
		slices.SortStableFunc(g.items, func(x, y taskItem) int {
			dx, dy := x.node.Task.DoneAt, y.node.Task.DoneAt
			switch {
			case dx == nil && dy == nil:
				return 0
			case dx == nil:
				return 1
			case dy == nil:
				return -1
			}
			return dy.Compare(*dx)
		})
	default: // all, by when
		over, todayG := add("已逾期", true, at(day)), add("今天", false, at(day))
		// After tomorrow, the rest of the seven days from today on, by
		// their name: it said 未来 7 天 and held six.
		tomorrow, week := add("明天", false, at(day.AddDate(0, 0, 1))), add("7 天内", false, nil)
		todayG.day, tomorrow.day = todayG.drop, tomorrow.drop
		later, none := add("之后", false, nil), add("没定日期", false, nil)
		for _, it := range items {
			if it.done() || it.doneAt() != nil {
				done = append(done, it)
			}
			if !countsAsTask(it) {
				continue // done, or an idea, not yet a task to do
			}
			d := it.date()
			switch {
			case d == nil:
				none.items = append(none.items, it)
			case d.Before(day):
				over.items = append(over.items, it)
			case sameDay(*d, day):
				todayG.items = append(todayG.items, it)
			case sameDay(*d, day.AddDate(0, 0, 1)):
				tomorrow.items = append(tomorrow.items, it)
			case d.Before(day.AddDate(0, 0, 8)):
				week.items = append(week.items, it)
			default:
				later.items = append(later.items, it)
			}
		}
	}
	empty := true
	for _, g := range groups {
		empty = empty && len(g.items) == 0
	}
	ui.Box(c.Key(fmt.Sprint("task-list:", a.tasks.view))).FillWidth().Children(func() {
		ui.Column(c).Padding(6, 0, 8).Gap(10).FillWidth().Children(func() {
			if empty && len(done) == 0 {
				emptyState(c, "tasks", "circle-check", "没有要做的事", "在上面写一句加任务，或在导图里把主题设为任务、给它一个日期", nil)
				return
			}
			if a.tasks.view == tasksInbox {
				a.placeBar(c, len(groups[0].items))
			}
			if a.tasks.table {
				taskTableHead(c, a.tasks.onMap != "")
			}
			for _, g := range groups {
				// Empty, a group of a day still shows, quietly: a place to drop
				// a task on; others empty do not.
				if len(g.items) == 0 && (g.danger || g.drop == nil) && len(groups) > 1 {
					continue
				}
				// On today's list and a project's, a group with nothing is not
				// named: only the week ahead keeps its empty days, to drop on.
				if len(g.items) == 0 && (view == tasksToday || view == tasksOfMap) && !empty {
					continue
				}
				// The whole group, its heading and its tasks, takes a task
				// dropped on it, to its day.
				box := tray(c, "group:"+g.title)
				if g.drop != nil {
					a.dropTaskAt(box, *g.drop, dropDayAlone)
				}
				folded := len(g.items) > 0 && slices.Contains(a.cfg.TasksFolded, g.title)
				box.Children(func() {
					ui.Row(c).Height(32).Padding(6, 8, 0).Gap(6).AlignItems(ui.Center).FillWidth().Children(func() {
						// A day of rest's name is on the ground of rest, as its
						// column of the week is (restDay).
						if g.day != nil && restDay(*g.day) {
							ui.Box(c.Key("rest")).Absolute().Top(6).Left(0).Right(0).Bottom(0).Radius(radiusSmall).Background(restFill(t)).PassThrough()
						}
						// A group's name is small and quiet: the tasks are what is read.
						col := t.TextMuted
						switch {
						case g.danger:
							col = t.Danger
						case len(g.items) == 0:
							col = faint(t)
						}
						// Its name, with what it holds, folds it and unfolds it,
						// a chevron before them saying which.
						name := ui.Row(c.Key("fold")).Gap(5).AlignItems(ui.Center).Radius(radiusSmall).Padding(2, 4).Margin(0, 0, 0, -4)
						if len(g.items) > 0 {
							word := "收起"
							if folded {
								word = "展开"
							}
							name.Cursor(ui.CursorPointer).Label(word + g.title).Tooltip(word)
							if name.Hovered() {
								name.Background(t.Text.Alpha(0.04))
							}
							if name.Clicked() {
								a.foldTasks(g.title, !folded)
							}
						}
						name.Children(func() {
							if len(g.items) > 0 {
								ic := iconDown
								if folded {
									ic = iconForward
								}
								glyph(c, ic, 10, col)
							}
							mono(ui.Text(c, g.title).FontSize(11).FontWeight(600).LetterSpacing(0.8).TextColor(col).PassThrough())
							if len(g.items) > 0 {
								ncol := faint(t)
								if g.danger {
									ncol = col
								}
								mono(ui.Text(c, fmt.Sprintf("%02d", len(g.items))).FontSize(11).TextColor(ncol).PassThrough())
							}
						})
						// A hairline runs on from its name to the row's end
						// (0.114's look), of the danger's tint for what is late.
						rule := hairline(t)
						if g.danger {
							rule = t.Danger.Alpha(0.2)
						}
						ui.Box(c.Key("rule")).Height(1).Grow(1).Basis(0).MinWidth(12).Background(rule).PassThrough()
						if g.day != nil {
							holidayMark(c, *g.day)
						}
						if g.danger && len(g.items) > 0 {
							// What is late is put on today in one go, as TickTick's 顺延.
							items := g.items
							move := ui.Box(c.Key("postpone")).Height(24).Padding(0, 8).Radius(radiusSmall).Center().Cursor(ui.CursorPointer).Shrink(0).
								Label("顺延到今天").Tooltip(fmt.Sprintf("把这 %d 件逾期的任务都改到今天", len(items))).
								Background(t.Accent.Alpha(0))
							hoverLook(move)
							if move.Hovered() {
								move.Background(t.Accent.Alpha(0.09))
							}
							if move.Clicked() {
								a.later(func() { a.postponeToToday(items) })
							}
							move.Children(func() {
								ui.Text(c, "顺延到今天").FontSize(textCaption).FontWeight(700).TextColor(t.Accent).NoWrap().PassThrough()
							})
						}
					})
					if len(g.items) > 0 && !folded {
						if view == tasksDone {
							a.doneRows(c, "rows", view, g.items)
						} else {
							listCard(c, "rows").Children(func() {
								for _, it := range g.items {
									a.taskRow(c, it, g.danger)
								}
							})
						}
					}
				})
			}
			if len(done) > 0 {
				tray(c, "done-tray").Children(func() {
					head := ui.Row(c.Key("group:done")).Height(34).Padding(0, 10, 2).Gap(6).AlignItems(ui.Center).FillWidth().Cursor(ui.CursorPointer).
						Label(fmt.Sprintf("已完成 %d", len(done)))
					if head.Clicked() {
						a.tasks.showDone = !a.tasks.showDone
					}
					head.Children(func() {
						// As a group's head (0.114): its name and count in the
						// monospace, a hairline on to the word that opens it.
						mono(ui.Text(c, "已完成").FontSize(11).FontWeight(600).LetterSpacing(0.8).TextColor(t.TextMuted))
						mono(ui.Text(c, fmt.Sprintf("%02d", len(done))).FontSize(11).TextColor(faint(t)))
						ui.Box(c).Height(1).Grow(1).Basis(0).MinWidth(12).Background(hairline(t)).PassThrough()
						word := "展开"
						if a.tasks.showDone {
							word = "收起"
						}
						ui.Text(c, word).FontSize(textSmall).TextColor(t.TextMuted)
					})
					if a.tasks.showDone {
						a.doneRows(c, "done-rows", view, done)
					}
				})
			}
			a.taskKeys(c, func(yield func(taskItem) bool) {
				for _, g := range groups {
					for _, it := range g.items {
						if view == tasksDone && !it.done() {
							continue // done a time: not a task of this list to tick
						}
						if !yield(it) {
							return
						}
					}
				}
				if a.tasks.showDone {
					for _, it := range done {
						if it.done() && !yield(it) {
							return
						}
					}
				}
			})
			// The list's foot says how much it holds, as a table's does.
			// One that repeats, done a time and listed again to do, is one.
			listed := map[string]bool{}
			for _, g := range groups {
				for _, it := range g.items {
					listed[it.key()] = true
				}
			}
			for _, it := range done {
				listed[it.key()] = true
			}
			// Today's figures head it, and a project's: two counts of 做完
			// that differed, the head's of all and the foot's of the list.
			if len(listed) > 0 && a.tasks.view != tasksToday && a.tasks.onMap == "" {
				foot := fmt.Sprintf("共 %d 件", len(listed))
				if len(done) > 0 {
					foot += fmt.Sprintf(" · 做完 %d 件", len(done))
				}
				ui.Row(c).Height(36).Padding(0, 8).AlignItems(ui.Center).FillWidth().Children(func() {
					mono(ui.Text(c, foot).FontSize(11).TextColor(faint(t)))
				})
			}
		})
	})
}

// theme is the theme the window was last drawn in.
func (a *app) theme() *ui.Theme {
	if a.lastTheme != nil {
		return a.lastTheme
	}
	return ui.LightTheme()
}

// A map renamed or moved is followed by the project chosen on 今天 and by
// the task whose details show (sidebar.go's pathFollowers): left at the
// old path, the project's page was empty under its old name.
func init() {
	pathFollowers = append(pathFollowers, func(a *app, follow func(string) string) {
		a.tasks.onMap = follow(a.tasks.onMap)
		if i := strings.LastIndex(a.tasks.sel, "#"); i >= 0 {
			a.tasks.sel = follow(a.tasks.sel[:i]) + a.tasks.sel[i:]
		}
	})
}

// ofDay is whether the page is of the day: its list or a calendar, which
// the day's figures head and the tabs of how it shows go between.
func (t *tasksState) ofDay() bool {
	switch t.view {
	case tasksToday, tasksDay, tasksWeek, tasksMonth:
		return true
	}
	return false
}
