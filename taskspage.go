package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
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
func (a *app) tasksView() {
	c := ui.Current()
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
	roomy := band && a.todayRoom() >= railRoom
	// A task chosen in the list has its details beside the list: what
	// waits gives its column up and is under the tasks meanwhile. It stood
	// between the two, the user found, the details of a task a column away
	// from the task. Chosen from what waits, it stays, the details beside
	// it: a click does not take away what was clicked.
	rail := roomy && (a.tasks.sel == "" || a.tasks.sel == a.tasks.selRail)
	// With room, the list is a table: a column for a task's project and
	// one for its day, named once over them.
	plain := a.tasks.view == tasksWaiting || a.tasks.view == tasksReview || a.tasks.view == tasksAgents // a page of its own, not a list of tasks
	a.tasks.table = !calendar && !plain && a.todayRoom() >= tableRoom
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
	ui.Row().Key("tasks").Style(style.Grow(1), style.Align(style.Stretch)).Label("任务").Children(func() {
		ui.Column().Style(style.Grow(3), style.Basis(0), style.MinWidth(0)).Children(func() {
			top := pageColumn("tasks-top", false)
			if !calendar {
				// TODO(mygo 1.0): .MaxWidth is an attribute now: put s.MaxWidth(…) in the element's Style, given a signal or a function of the state
				top.Style(style.MaxWidth(listWidth + 56)) // one calm column, as what is under it
			}
			top.Children(func() {
				a.tasksHead(all)
				if !plain && !narrowLayout { // a phone's is the bar at the window's foot (phoneBar)
					a.tasksAdd(now) // onto the day chosen; a list's, onto its own
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if calendar {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Width(style.Fill)).Style(style.Margin(10, 0, 0)).Children(func() {
					switch a.tasks.view {
					case tasksWeek:
						a.weekView(items)
					case tasksDay:
						if narrowLayout {
							a.phoneWeek()
						}
						a.hoursView(items, []time.Time{today(a.tasks.day)})
					default:
						a.monthView(items)
					}
				})
				return
			}
			// One column, read down: what is to do, by its lists, then what was
			// written down and waits for a place.
			ui.ScrollView().Key(fmt.Sprint("today-scroll:", a.tasks.view)).Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Children(func() {
				foot := float32(40)
				if band && !rail {
					foot = 22
				}
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				pageColumn("tasks-column", false).Style(style.MaxWidth(listWidth+56), style.Gap(6)).Style(style.Padding(4, pagePad(), foot)).Children(func() {
					// Which list shows is chosen in the left column (todaySide).
					if a.tasks.view == tasksWaiting {
						a.homeWaiting()
						return
					}
					if a.tasks.view == tasksReview {
						a.weekReview(all)
						return
					}
					if a.tasks.view == tasksAgents {
						a.agentsView()
						return
					}
					if band { // what the agents reported since it was last looked at
						a.agentsLine()
						a.diaLine()
					}
					a.taskList(items)
				})
				if band && !rail {
					a.waitingBand(items)
				}
			})
		})
		if rail {
			a.waitingRail(items)
		}
		if a.picking() {
			if items := a.pickedItems(all); len(items) > 1 {
				sheet("task-sheet", 400, a.unpick, func() { a.pickedSheet(items) })
			}
		}
		for _, it := range all {
			if it.key() == a.tasks.sel && !a.picking() {
				// The task chosen, in a sheet over the page's right.
				sheet("task-sheet", 400, func() { a.saveTaskDrafts(); a.tasks.sel, a.tasks.draftOf = "", "" }, func() { a.taskDetail(it) })
			}
		}
	})
}

// tasksHead is the tasks' heading: the map whose tasks show, the weeks or
// months to go through, and how they show.
func (a *app) tasksHead(all []taskItem) {
	c := ui.Current()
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
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	head := line(c.Key("tasks-head")).Style(style.MinHeight(64)).Style(style.Padding(16, 0, 12)).Style(style.Gap(10)).Style(style.Align(style.Start)).Style(style.NoShrink(true)).Style(style.Width(style.Fill)).DragWindow()
	if narrowLayout {
		head.Style(style.Align(style.Stretch)).Style(style.MinHeight(0)).Style(style.Padding(2, 0, 8))
	}
	head.Children(func() {
		ui.Column().Style(style.Gap(3), style.Grow(1), style.Shrink(1), style.MinWidth(0)).Children(func() {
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
			ui.Row().Style(style.Gap(10), style.Align(style.End)).Children(func() {
				ui.Text(name).Style(style.FontSize(26), style.FontWeight(700), style.LetterSpacing(-0.7), style.LineHeight(1.2), style.NoWrap(true))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if path := a.tasks.onMap; path != "" { // a project's tasks: the way to its map, and to its record
					record := a.tasks.view == tasksAgents
					if record {
						// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
						ui.Text("项目记录").Style(style.FontSize(textBody), style.TextColor(ink2(th)), style.NoWrap(true)).Style(style.Margin(0, 0, 4))
					}
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					ui.Row().Style(style.Gap(4)).Style(style.Margin(0, 0, 2)).Children(func() {
						textLink("打开导图 ›", "打开导图").OnClick(func() {
							a.later(func() { _ = a.open(path) })
						})
						switch {
						case record:
							// TODO(mygo 1.0): this handler changes a.tasks.view, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
							textLink("任务 ›", "看这个项目的任务").OnClick(func() {
								a.tasks.view = tasksAll
							})
						case len(a.mapFile(path).LogOrNil()) > 0:
							textLink("项目记录 ›", "AI 在这个项目上做过什么、定过什么").OnClick(func() {
								a.later(func() { a.showAgents(path) })
							})
						}
					})
					return
				}
				// The day in the monospace, with its week of the year (0.114).
				_, wk := now.ISOWeek()
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				mono(ui.Textf("%s · %s · W%02d", now.Format("2006-01-02"), weekdays[now.Weekday()], wk).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))).
					Style(style.Margin(0, 0, 5)).Style(style.NoWrap(true))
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
						figureStrip([]figureCell{{figure{open, "要做"}, toneInk}, {figure{done, "做完"}, toneDone}}, nil)
						meter("meter", done, open+done)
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
					accentLink("收工", "收工", "把今天没做完的逐条安排好：做完、明天、下周一、放回项目或不做了").OnClick(func() {
						a.later(a.startWrapUp)
					})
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
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				figures(figs...).Style(style.Margin(6, 0, 0)).Label(said)
				return
			}
			under = func() {
				figureStrip(cells, tail).Label(said)
				meter("meter", doneN, len(due)+doneN)
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Row().Key("tasks-mode-row").Style(style.Width(style.Fill)).Style(style.Margin(4, 0, 0)).Children(func() {
				if m := segmented("tasks-mode", "列表或日程", []string{"列表", "日程"}, mode); m != mode {
					a.tasks.view = []int{tasksToday, tasksDay}[m]
				}
			})
			return
		}
		if a.cfg.HideTree { // with no left column, the map to narrow by is here
			a.taskMapMenu(all)
		}
		if a.tasks.view == tasksWeek || a.tasks.view == tasksMonth || a.tasks.view == tasksDay {
			a.calendarNav()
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
		if m := tabGroup("tasks-mode", []string{"列表", "日", "周", "月"}, mode); m != mode {
			a.tasks.view = []int{tasksToday, tasksDay, tasksWeek, tasksMonth}[m]
		}

	})
	if under != nil {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("tasks-figures").Style(style.Gap(8), style.Width(style.Fill), style.NoShrink(true)).Style(style.Margin(0, 0, 14)).Children(under)
	}
}

// tasksAdd is the line to add a task, which says the day and the
// priority it reads as it is written.
func (a *app) tasksAdd(now time.Time) {
	c := ui.Current()
	t := c.Theme()
	box := captureBox("tasks-add")
	box.Children(func() {
		glyph(iconPlus, 15, style.Palette.Accent)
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
		// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep a.tasks.add in a *ui.Signal and pass it
		in := ui.TextInputBase(&a.tasks.add).Placeholder(ph).Key("task-add").Style(style.FontSize(textBody+1), style.Grow(1)).Label("添加任务")
		captureFocus(box, in)
		// What the line says, as it is written: its day and time, how it
		// repeats, its priority, each as it will be kept (readTaskLine).
		if strings.TrimSpace(a.tasks.add) != "" {
			tl := readTaskLine(a.tasks.add, now, day, "", "")
			if when := tl.day(now); when != "" {
				pill(when, style.Palette.Background, style.Palette.Text)
			}
			if tl.repeat != nil {
				pill(tl.repeat.Label(), style.Palette.Background, style.Palette.Text)
			}
			if tl.prio != model.PriorityNone {
				pill(tl.prio.Label(), style.Palette.Background, taskPriorityColor(t, tl.prio))
			}
		}
		// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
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
func (a *app) taskMapMenu(items []taskItem) {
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
	dropButton("tasks-map", label, "按导图筛选", "只看一张导图的任务").Menu(func(m *ui.Menu) {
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
func (a *app) calendarNav() {
	c := ui.Current()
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
	ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
		iconButton(iconBack, "上一个", "往前", 26, true).OnClick(func() {
			step(-1)
		})
		ui.Text(label).Style(style.FontSize(textBody), style.FontWeight(700), style.MinWidth(120), style.TextAlign(style.Center))
		iconButton(iconForward, "下一个", "往后", 26, true).OnClick(func() {
			step(1)
		})
		// TODO(mygo 1.0): this handler changes a.tasks.day, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		ghostButton("今天", "回到今天").OnClick(func() {
			a.tasks.day = today(a.now())
		})
	})
	// ← and → go back and forth, while nothing is written in.
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !c.FocusTakesText() && a.tasks.draft == nil {
		ui.Shortcut(0, ui.KeyLeft, func() {
			step(-1)
		})
		ui.Shortcut(0, ui.KeyRight, func() {
			step(1)
		})
	}
	_ = t
}

// taskList is the lists: today (with what is overdue), the next 7 days a
// day each, all by when, a project's, the inbox, what is late, what is
// done.
func (a *app) taskList(items []taskItem) {
	c := ui.Current()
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
	ui.Box().Key(fmt.Sprint("task-list:", a.tasks.view)).Style(style.Width(style.Fill)).Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Style(style.Padding(6, 0, 8)).Style(style.Gap(10), style.Width(style.Fill)).Children(func() {
			if empty && len(done) == 0 {
				emptyState("tasks", "circle-check", "没有要做的事", "在上面写一句加任务，或在导图里把主题设为任务、给它一个日期", nil)
				return
			}
			if a.tasks.view == tasksInbox {
				a.placeBar(len(groups[0].items))
			}
			if a.tasks.table {
				taskTableHead(a.tasks.onMap != "")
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
				box := tray("group:" + g.title)
				if g.drop != nil {
					a.dropTaskAt(box, *g.drop, dropDayAlone)
				}
				folded := len(g.items) > 0 && slices.Contains(a.cfg.TasksFolded, g.title)
				box.Children(func() {
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					ui.Row().Style(style.Height(32), style.Gap(6), style.Align(style.Center), style.Width(style.Fill)).Style(style.Padding(6, 8, 0)).Children(func() {
						// A day of rest's name is on the ground of rest, as its
						// column of the week is (restDay).
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if g.day != nil && restDay(*g.day) {
							ui.Box().Key("rest").Style(style.Position(style.Absolute), style.Top(6), style.Left(0), style.Right(0), style.Bottom(0), style.Radius(radiusSmall), style.Background(restFill(t))).PassThrough(true)
						}
						// A group's name is small and quiet: the tasks are what is read.
						col := style.Palette.TextMuted
						switch {
						case g.danger:
							col = style.Palette.Danger
						case len(g.items) == 0:
							col = faint(t)
						}
						// Its name, with what it holds, folds it and unfolds it,
						// a chevron before them saying which.
						name := ui.Row().Key("fold").Style(style.Gap(5), style.Align(style.Center), style.Radius(radiusSmall), style.Padding(2, 4), style.Margin(0, 0, 0, -4))
						if len(g.items) > 0 {
							word := "收起"
							if folded {
								word = "展开"
							}
							// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
							name.Style(style.Cursor(style.CursorPointer)).Label(word + g.title).Tooltip(word)
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							name.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.04))))
							name.OnClick(func() {
								a.foldTasks(g.title, !folded)
							})
						}
						name.Children(func() {
							if len(g.items) > 0 {
								ic := iconDown
								if folded {
									ic = iconForward
								}
								glyph(ic, 10, col)
							}
							mono(ui.Text(g.title).Style(style.FontSize(11), style.FontWeight(600), style.LetterSpacing(0.8), style.TextColor(col)).PassThrough(true))
							if len(g.items) > 0 {
								ncol := faint(t)
								if g.danger {
									ncol = col
								}
								mono(ui.Textf("%02d", len(g.items)).Style(style.FontSize(11), style.TextColor(ncol)).PassThrough(true))
							}
						})
						// A hairline runs on from its name to the row's end
						// (0.114's look), of the danger's tint for what is late.
						rule := hairline(t)
						if g.danger {
							rule = style.Palette.Danger.Alpha(0.2)
						}
						ui.Box().Key("rule").Style(style.Height(1), style.Grow(1), style.Basis(0), style.MinWidth(12), style.Background(rule)).PassThrough(true)
						if g.day != nil {
							holidayMark(*g.day)
						}
						if g.danger && len(g.items) > 0 {
							// What is late is put on today in one go, as TickTick's 顺延.
							items := g.items
							// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							move := ui.Box().Key("postpone").Style(style.Height(24), style.Padding(0, 8), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.NoShrink(true), style.Background(style.Palette.
								Accent.Alpha(0))).Label("顺延到今天").Tooltip(fmt.Sprintf("把这 %d 件逾期的任务都改到今天", len(items)))

							hoverLook(move)
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							move.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.09))))
							move.OnClick(func() {
								a.later(func() { a.postponeToToday(items) })
							})
							move.Children(func() {
								ui.Text("顺延到今天").Style(style.FontSize(textCaption), style.FontWeight(700), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
							})
						}
					})
					if len(g.items) > 0 && !folded {
						if view == tasksDone {
							a.doneRows("rows", view, g.items)
						} else {
							listCard("rows").Children(func() {
								for _, it := range g.items {
									a.taskRow(it, g.danger)
								}
							})
						}
					}
				})
			}
			if len(done) > 0 {
				tray("done-tray").Children(func() {
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					head := ui.Row().Key("group:done").Style(style.Height(34), style.Gap(6), style.Align(style.Center), style.Width(style.Fill), style.Cursor(style.CursorPointer)).Style(style.Padding(0, 10, 2)).
						Label(fmt.Sprintf("已完成 %d", len(done)))
					// TODO(mygo 1.0): this handler changes a.tasks.showDone, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					head.OnClick(func() {
						a.tasks.showDone = !a.tasks.showDone
					})
					head.Children(func() {
						// As a group's head (0.114): its name and count in the
						// monospace, a hairline on to the word that opens it.
						mono(ui.Text("已完成").Style(style.FontSize(11), style.FontWeight(600), style.LetterSpacing(0.8), style.TextColor(style.Palette.TextMuted)))
						mono(ui.Textf("%02d", len(done)).Style(style.FontSize(11), style.TextColor(faint(t))))
						ui.Box().Style(style.Height(1), style.Grow(1), style.Basis(0), style.MinWidth(12), style.Background(hairline(t))).PassThrough(true)
						word := "展开"
						if a.tasks.showDone {
							word = "收起"
						}
						ui.Text(word).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
					})
					if a.tasks.showDone {
						a.doneRows("done-rows", view, done)
					}
				})
			}
			a.taskKeys(func(yield func(taskItem) bool) {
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
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(listed) > 0 && a.tasks.view != tasksToday && a.tasks.onMap == "" {
				foot := fmt.Sprintf("共 %d 件", len(listed))
				if len(done) > 0 {
					foot += fmt.Sprintf(" · 做完 %d 件", len(done))
				}
				ui.Row().Style(style.Height(36), style.Padding(0, 8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
					mono(ui.Text(foot).Style(style.FontSize(11), style.TextColor(faint(t))))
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
