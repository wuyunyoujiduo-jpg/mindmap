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

// selectTask shows a task's details, saving what was typed in those of
// the one before.
func (a *app) showTask(it taskItem) {
	defer wrote(inTasks)
	a.saveTaskDrafts()
	a.tasks.sel = it.key()
	a.tasks.title, a.tasks.note, a.tasks.draftOf, a.tasks.subtask = it.node.Title, it.node.Note, it.key(), ""
	a.tasks.titleWas, a.tasks.noteWas = it.node.Title, it.node.Note
}

// saveTaskDrafts saves the title and the note typed in the details.
func (a *app) saveTaskDrafts() {
	defer wrote(inTasks)
	if a.tasks.draftOf == "" {
		return
	}
	for _, it := range a.tasks.items {
		if it.key() != a.tasks.draftOf {
			continue
		}
		// Only what was typed is kept: a draft as it was taken says
		// nothing, and written back it undid what an agent or the sync
		// had changed of the task meanwhile (and, a name that was only
		// trimmed never being the task's, asked for a frame without end).
		title, note := strings.TrimSpace(a.tasks.title), a.tasks.note
		// Trimmed on both sides: a name kept with a space at its end was
		// written again, trimmed, by details merely opened.
		setTitle := title != "" && title != strings.TrimSpace(a.tasks.titleWas) && title != strings.TrimSpace(it.node.Title)
		setNote := note != a.tasks.noteWas && note != it.node.Note
		nowTitle, nowNote := it.node.Title, it.node.Note
		if setTitle || setNote {
			a.editTask(it, "改任务", func(n *model.Node) {
				if setTitle {
					n.Title = title
				}
				if setNote {
					n.Note = note
				}
			})
		}
		// The draft is of the task as it now is: what was not typed
		// follows it, a name emptied is the task's again.
		if setTitle {
			a.tasks.titleWas = title
		} else {
			a.tasks.title, a.tasks.titleWas = nowTitle, nowTitle
		}
		if setNote {
			a.tasks.noteWas = note
		} else {
			a.tasks.note, a.tasks.noteWas = nowNote, nowNote
		}
	}
}

// taskDetail is a task's details beside the list, as TickTick's: its
// title, status, priority, day, note and subtasks, and where it is.
func (a *app) taskDetail(it taskItem) {
	defer wrote(inTasks)
	c := ui.Current()
	task := it.node.Task
	if a.tasks.draftOf != it.key() {
		a.tasks.title, a.tasks.note, a.tasks.draftOf = it.node.Title, it.node.Note, it.key()
		a.tasks.titleWas, a.tasks.noteWas = it.node.Title, it.node.Note
	}
	// Escape puts the details away, as everything that opens; while
	// something is written in it, it first leaves the field (escRest).
	if !a.barOpen {
		ui.Shortcut(0, ui.KeyEscape, func() {
			defer wrote(inTasks | inPlace)
			defer touch()
			if c.FocusTakesText() {
				a.escLeave = true
			} else {
				a.saveTaskDrafts()
				a.tasks.sel, a.tasks.draftOf = "", ""
			}
		})
	}
	a.escRest()
	ui.Column().Key("task-detail").Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		// Its name heads the pane, in the title bar's band: the circle that
		// ticks it off, the name to change, and the way out.
		ui.Row().Key("task-detail-head").Style(style.Height(pageHeadHeight), style.Padding(16, 12, 0, 20), style.Gap(10), style.Align(style.Center), style.NoShrink(true)).Children(func() {
			defer wrote(inTasks)
			a.taskCircle(it, 20)
			in := inlineInput(&a.tasks.title, textTitle, true, "任务名", "任务名").Style(style.Grow(1), style.Shrink(1), style.MinWidth(0))
			fieldEnds(in, nil, a.saveTaskDrafts, nil)
			a.leftSaves(in, a.saveTaskDrafts)
			if !fieldFocused(&a.tasks.title) && (strings.TrimSpace(a.tasks.title) != strings.TrimSpace(a.tasks.titleWas) || it.node.Title != a.tasks.titleWas) {
				a.later(a.saveTaskDrafts)
			}
			// All that can be done with it, as its row's menu (0.114.1): what
			// was keys in its sections stood there for one task in a hundred.
			withMenu(iconButton(iconMore, "任务菜单", "改日期、优先级、移到导图、存为随记…", 26, true), "task-menu:"+it.key(), func(m *ui.Menu) { a.taskMenu(m, it) })
			iconButton(iconClose, "关闭详情", "关闭", 26, true).OnClick(func() {
				defer wrote(inTasks)
				a.saveTaskDrafts()
				a.tasks.sel, a.tasks.draftOf = "", ""
			})
		})
		scrollView().Key("task-detail-scroll").Style(style.Grow(1)).Children(func() {
			ui.Column().Style(style.Padding(6, 20, 24)).Style(style.Gap(16), style.Width(style.Fill)).Children(func() {
				ui.Column().Key("props").Style(style.Gap(4), style.Width(style.Fill)).Children(func() {
					propRow("状态", func() {
						st := slices.Index(model.Statuses, task.Status)
						propChoice("task-status", "状态", []string{"想法", "待做", "进行中", "完成"}, st, func(n int) {
							s := model.Statuses[n]
							if s == model.StatusDone { // ticked off as its circle does: a repeat's next day, 撤销
								a.later(func() { a.setTaskDone(it, true) })
							} else {
								a.later(func() { a.editTask(it, "改状态", func(n *model.Node) { n.SetStatus(s, a.now()) }) })
							}
						})
					})
					propRow("优先级", func() {
						propChoice("task-prio", "优先级", []string{"无", "低", "中", "高"}, int(task.Priority), func(n int) {
							pr := model.Priority(n)
							a.later(func() { a.editTask(it, "改优先级", func(n *model.Node) { n.Task.Priority = pr }) })
						})
					})
					a.dateProp("日期", "截止日期", task.Due, a.now(), func(d *time.Time) { a.later(func() { a.moveTaskDay(it, d) }) }) // said, with 撤销
					a.timeProp(it)
					a.repeatProp(it)
					a.remindProp(it)
				})
				section(iconPencil, "备注", nil, func() {
					defer wrote(inTasks)
					note := areaFace(textAreaBase(&a.tasks.note).Lines(3, 14).Placeholder("写点细节、链接、想法…").Element).Style(style.FontSize(textBody), style.Width(style.Fill)).Label("任务备注")
					a.leftSaves(note, a.saveTaskDrafts)
					if !fieldFocused(&a.tasks.note) && (a.tasks.note != a.tasks.noteWas || it.node.Note != a.tasks.noteWas) {
						a.later(a.saveTaskDrafts)
					}
				})
				a.subtasks(it)
				a.taskThoughts(it)
				section(iconMap, "位置", nil, func() {
					where := it.mapName
					if it.where != "" {
						where += " › " + it.where
					}
					ui.Text(where).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
					ghostButton("在导图中打开", "跳到这个任务在导图里的位置").Style(style.Margin(0, 0, 0, -8)).OnClick(func() {
						a.saveTaskDrafts()
						a.later(func() { defer wrote(inPlace); a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
					})
				})
			})
		})
	})
}

// subtasks are the nodes below a task, ticked off as tasks, and a line to
// add one.
func (a *app) subtasks(it taskItem) {
	done := 0
	for _, ch := range it.node.Children {
		if ch.Task != nil && ch.Task.Status == model.StatusDone {
			done++
		}
	}
	title := "子任务"
	if n := len(it.node.Children); n > 0 {
		title = fmt.Sprintf("子任务 %d/%d", done, n)
	}
	section(iconCheck, title, nil, func() {
		defer wrote(inTasks)
		for _, ch := range it.node.Children {
			ch := ch
			isDone := ch.Task != nil && ch.Task.Status == model.StatusDone
			row := ui.Row().Key("sub:"+ch.ID).Style(style.Gap(8), style.Align(style.Center), style.Padding(3, 0))
			row.Children(func() {
				box := ui.Box().Key("tick").Style(style.Width(16), style.Height(16)).Style(style.NoShrink(true), style.Cursor(style.CursorPointer)).Label("完成子任务 " + ch.Title)
				box.Draw(func(p *ui.Painter, r ui.Rect) {
					rr := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
					if isDone {
						p.Fill(rr, style.Palette.TextMuted.Alpha(0.5), 4)
						drawIcon(p, r, 11, iconCheck, style.Palette.Background)
						return
					}
					p.Border(rr, style.Palette.TextMuted, 1.4, 4)
				})
				box.OnClick(func() {
					st := model.StatusDone
					if isDone {
						st = model.StatusTodo
					}
					id := ch.ID
					a.later(func() {
						a.editTask(it, "完成子任务", func(n *model.Node) {
							for _, k := range n.Children {
								if k.ID == id {
									k.SetStatus(st, a.now())
								}
							}
						})
					})
				})
				txt := ui.Text(ch.Title).Style(style.FontSize(textBody), style.Grow(1), style.Shrink(1), style.MinWidth(0))
				if isDone {
					txt.Style(style.TextColor(style.Palette.TextMuted)).Style(style.Strikethrough(true))
				}
			})
		}
		textInputBase(&a.tasks.subtask).Placeholder("+ 添加子任务").OnSubmit(func() {
			defer wrote(inTasks)
			if strings.TrimSpace(a.tasks.subtask) == "" {
				return
			}
			defer touch()
			title := strings.TrimSpace(a.tasks.subtask)
			a.tasks.subtask = ""
			a.later(func() {
				a.editTask(it, "加子任务", func(n *model.Node) {
					k := model.NewNode(title)
					k.SetStatus(model.StatusTodo, a.now())
					n.Children = append(n.Children, k)
					n.Collapsed = false
				})
			})
		}).Key("sub-add").Style(style.FontSize(textBody), style.Width(style.Fill)).Label("添加子任务")
	})
}

// remindProp is when a task reminds of itself: a time of its day, three
// as keys and the others under one, as how it repeats.
func (a *app) remindProp(it taskItem) {
	c := ui.Current()
	t := themeNow(c)
	task := it.node.Task
	set := func(r string) {
		a.later(func() { a.editTask(it, "改提醒", func(n *model.Node) { n.Task.Remind = r }) })
	}
	propRow("提醒", func() {
		if task.Due == nil {
			ui.Text("先定个日期，再选几点提醒").Style(style.FontSize(textSmall), style.TextColor(faint(t)))
			return
		}
		chip := func(key, text, label string, on bool, fn func()) {
			propChip(key, text, label, on).OnClick(func() {
				fn()
				touch()
			})
		}
		chip("remind:none", "不提醒", "提醒 不提醒", task.Remind == "", func() { set("") })
		for _, r := range remindTimes[:3] {
			chip("remind:"+r, strings.TrimPrefix(r, "0"), "提醒 "+r, task.Remind == r, func() { set(r) })
		}
		more := "更多"
		if task.Remind != "" && !slices.Contains(remindTimes[:3], task.Remind) {
			more = strings.TrimPrefix(task.Remind, "0")
		}
		withMenu(quietDrop("remind-more", more, "提醒时间", "别的时间"), "remind-more", func(m *ui.Menu) {
			for _, r := range remindTimes[3:] {
				m.Item(strings.TrimPrefix(r, "0")).Checked(task.Remind == r).OnClick(func() {
					defer touch()
					set(r)
				})
			}
			m.Separator()
			m.Item("自定义…").OnClick(func() {
				defer wrote(inTasks)
				defer touch()
				a.tasks.remindOwn, a.tasks.remindText = it.key(), strings.TrimPrefix(task.Remind, "0")
			})
		})
	})
	// A time of one's own, written: 15:30, 下午3点半.
	if a.tasks.remindOwn == it.key() && task.Due != nil {
		ui.Row().Key("remind-own").Style(style.Padding(0, 0, 0, 52), style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
			defer wrote(inTasks)
			field := textInputBase(&a.tasks.remindText).Placeholder("如 15:30")
			in := field.Key("remind-text").Label("自定义提醒时间").AutoFocus().
				Style(style.FontSize(textSmall), style.Width(96), style.Padding(5, 8), style.Radius(radiusSmall))
			fieldFace(in, t)
			field.OnSubmit(func() {
				defer wrote(inTasks)
				defer touch()
				if _, r := parseRemind(strings.TrimSpace(a.tasks.remindText)); r != "" {
					set(r)
					a.tasks.remindOwn = ""
				} else {
					a.tasks.remindBad = true
				}
			})
			in.OnChange(func() {
				defer wrote(inTasks)
				defer touch()
				a.tasks.remindBad = false
			})
			if a.tasks.remindBad {
				ui.Text("没看懂这个时间，写成 15:30 这样").Style(style.FontSize(textCaption), style.TextColor(style.Palette.Danger))
			} else {
				ui.Text("写好后记下").Style(style.FontSize(textCaption), style.TextColor(faint(t)))
			}
		})
	}
}

// setTaskTime gives a task its time of day, from and until as 15:04, or
// none (from ""): of the whole day. When it reminds follows where it was
// the time it had, or nothing: to the new time, or, of the whole day, off.
// A time to remind at chosen apart from it stays.
func setTaskTime(task *model.Task, from, until string) {
	was := task.Time
	task.Time, task.EndTime = from, until
	switch {
	case from == "" && was != "" && task.Remind == was:
		task.Remind = ""
	case from != "" && (task.Remind == "" || task.Remind == was):
		task.Remind = from
	}
}

// clockMinutes is a time of day written 15:04 as minutes from midnight,
// and clockText the other way.
func clockMinutes(s string) int {
	var h, m int
	fmt.Sscanf(s, "%d:%d", &h, &m)
	return h*60 + m
}

func clockText(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

// spanLengths are the lengths offered for a task's time, in minutes.
var spanLengths = []int{30, 60, 90, 120, 180}

func spanLengthName(m int) string {
	switch {
	case m < 60:
		return fmt.Sprintf("%d 分钟", m)
	case m%60 == 0:
		return fmt.Sprintf("%d 小时", m/60)
	}
	return fmt.Sprintf("%.1f 小时", float64(m)/60)
}

// timeProp is when in its day a task is done: the whole day, or from a
// time, to another or not, as TickTick's: the beginning chosen by the half
// hour, morning, afternoon and evening each a submenu, the end by how long
// it takes; or written, 9:00-10:30, 下午3点到5点. A time newly given is
// when it reminds too, where it reminded of nothing or of the time before;
// and made of the whole day, it reminds no more at the time it had (it
// went on saying 今天 9:00 on its row, and reminding then).
func (a *app) timeProp(it taskItem) {
	c := ui.Current()
	t := themeNow(c)
	task := it.node.Task
	set := func(from, until string) {
		a.later(func() {
			a.editTask(it, "改时间", func(n *model.Node) { setTaskTime(n.Task, from, until) })
		})
	}
	propRow("时间", func() {
		if task.Due == nil {
			ui.Text("先定个日期，再定几点").Style(style.FontSize(textSmall), style.TextColor(faint(t)))
			return
		}
		allDay := task.Time == "" && a.tasks.spanOwn != it.key()
		propChip("chip:时间 全天", "全天", "时间 全天", allDay).Tooltip("不定几点，这一天做").OnClick(func() {
			defer wrote(inTasks)
			if !allDay {
				a.tasks.spanOwn = ""
				set("", "")
			}
		})
		from := "几点开始"
		if task.Time != "" {
			from = strings.TrimPrefix(task.Time, "0")
		}
		withMenu(quietDrop("time-from", from, "开始时间", "从几点开始"), "time-from", func(m *ui.Menu) {
			for _, part := range []struct {
				name     string
				from, to int
			}{{"上午", 6, 12}, {"下午", 12, 18}, {"晚上", 18, 24}} {
				m.Submenu(part.name, func(m *ui.Menu) {
					for h := part.from; h < part.to; h++ {
						for _, mm := range []int{0, 30} {
							at := clockText(h*60 + mm)
							m.Item(strings.TrimPrefix(at, "0")).Checked(task.Time == at).OnClick(func() {
								defer touch()
								until := ""
								if task.EndTime != "" { // as long as it was
									if e := clockMinutes(at) + clockMinutes(task.EndTime) - clockMinutes(task.Time); e < 24*60 {
										until = clockText(e)
									}
								}
								set(at, until)
							})
						}
					}
				})
			}
			m.Separator()
			m.Item("自定义…").OnClick(func() {
				defer wrote(inMap | inLib | inTasks)
				defer touch()
				a.tasks.spanOwn, a.tasks.spanText, a.tasks.spanBad = it.key(), task.Span(), false
			})
		})
		if task.Time == "" {
			return
		}
		ui.Text("到").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
		until := "不定结束"
		if task.EndTime != "" {
			until = strings.TrimPrefix(task.EndTime, "0")
		}
		withMenu(quietDrop("time-until", until, "结束时间", "做多久"), "time-until", func(m *ui.Menu) {
			begin := clockMinutes(task.Time)
			for _, l := range spanLengths {
				if begin+l >= 24*60 {
					break
				}
				at := clockText(begin + l)
				m.Item(strings.TrimPrefix(at, "0") + "（" + spanLengthName(l) + "）").Checked(task.EndTime == at).OnClick(func() {
					defer touch()
					set(task.Time, at)
				})
			}
			m.Separator()
			m.Item("不定结束").Checked(task.EndTime == "").OnClick(func() {
				defer touch()
				set(task.Time, "")
			})
		})
	})
	// A time of one's own, written: 9:00-10:30, 下午3点到5点.
	if a.tasks.spanOwn == it.key() && task.Due != nil {
		ui.Row().Key("span-own").Style(style.Padding(0, 0, 0, 52), style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
			defer wrote(inTasks)
			field := textInputBase(&a.tasks.spanText).Placeholder("如 9:00-10:30")
			in := field.Key("span-text").Label("自定义时间").AutoFocus().
				Style(style.FontSize(textSmall), style.Width(132), style.Padding(5, 8), style.Radius(radiusSmall))
			fieldFace(in, t)
			field.OnSubmit(func() {
				defer wrote(inTasks)
				defer touch()
				if _, from, until := parseClock(strings.TrimSpace(a.tasks.spanText)); from != "" {
					set(from, until)
					a.tasks.spanOwn = ""
				} else {
					a.tasks.spanBad = true
				}
			})
			in.OnChange(func() {
				defer wrote(inTasks)
				defer touch()
				a.tasks.spanBad = false
			})
			if a.tasks.spanBad {
				ui.Text("没看懂，写成 9:00-10:30 这样").Style(style.FontSize(textCaption), style.TextColor(style.Palette.Danger))
			} else {
				ui.Text("写好后记下").Style(style.FontSize(textCaption), style.TextColor(faint(t)))
			}
		})
	}
}

// propChip is a choice among a task's details' few (its status, when it
// reminds, how it repeats, a date of the month): a quiet word, the one
// chosen on the accent's tint. A key with a line round every choice, and
// the chosen ringed and bold, read as a form, the user found (0.118.3).
// The caller acts on its click.
func propChip(key, text, label string, on bool, dot ...style.Color) ui.Element {
	c := ui.Current()
	t := themeNow(c)
	b := ui.Row().Key(key).Style(style.Height(26), style.Padding(0, 9), style.Gap(6), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.NoShrink(true)).Label(label)
	hoverLook(b)
	if on {
		// The chosen is ink on a pale gray, no color of its own: the color
		// is kept for what means something, its dot (0.118.3; the accent's
		// tint on every chosen read as candy, six of them in a column).
		b.Style(style.Background(pickedFill(t)))
	} else {
		b.Style(style.Background(style.Palette.Text.Alpha(0))).Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.05))))
	}
	press(b, 0.96)
	b.Children(func() {
		if on && len(dot) > 0 {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot[0]), style.NoShrink(true)).PassThrough(true)
		}
		txt := ui.Text(text).Style(style.FontSize(textSmall), style.NoWrap(true), style.FontFeatures("tnum")).PassThrough(true)
		if on {
			txt.Style(style.FontWeight(600)).Style(style.TextColor(t.Text))
		} else {
			txt.Style(style.TextColor(style.Palette.TextMuted))
		}
	})
	return b
}

// pickedFill is the ground of a quiet choice that is chosen: a pale gray.
func pickedFill(t *ui.Theme) style.Color {
	if t.Dark {
		return t.Text.Alpha(0.1)
	}
	return t.Text.Alpha(0.06)
}

// propChoice is a row of propChips, one of names chosen; pick is told the
// one clicked. A state being done and a priority have their color's dot
// when chosen.
func propChoice(key, label string, names []string, at int, pick func(int)) {
	c := ui.Current()
	t := themeNow(c)
	for i, name := range names {
		var dot []style.Color
		switch {
		case key == "task-status" && name == model.StatusDoing.Label():
			dot = []style.Color{style.Palette.Success}
		case key == "task-prio" && i > 0 && i < len(model.Priorities):
			dot = []style.Color{taskPriorityColor(t, model.Priorities[i])}
		}
		propChip(key+":"+name, name, label+" "+name, i == at, dot...).OnClick(func() {
			defer touch()
			if i != at {
				pick(i)
			}
		})
	}
}

// repeatProp is how a task repeats, in its details, as TickTick's: not,
// by the day, the week, the working days, the month or the year, or as
// made up below: every so many days, weeks, months or years; by the week
// on which days; by the month on which dates (the last too) or on the
// first to the last of a weekday. Whatever it is, it may end on a day or
// after so many times, and be counted from the day it was done.
func (a *app) repeatProp(it taskItem) {
	defer wrote(inLib)
	task := it.node.Task
	rep := task.Repeat
	set := func(r *model.Repeat) {
		a.later(func() {
			a.editTask(it, "改重复", func(n *model.Node) {
				n.Task.Repeat = r
				if r != nil && n.Task.Due == nil { // what repeats has a day
					d := today(a.now())
					n.Task.Due = &d
				}
			})
		})
	}
	// change sets a copy of the repeat, changed by fn.
	change := func(fn func(r *model.Repeat)) {
		defer wrote(inLib)
		r := rep.Clone()
		fn(r)
		set(r)
	}
	due := today(a.now())
	if task.Due != nil {
		due = *task.Due
	}
	wd := int(due.Weekday())
	if wd == 0 {
		wd = 7
	}
	const (
		kindNone = iota
		kindDay
		kindWeek
		kindWorkdays
		kindMonth
		kindYear
		kindOwn
		kindLegal
	)
	kinds := []string{"不重复", "每天", "每周", "工作日", "每月", "每年", "自定义", "法定工作日"}
	kind := kindNone
	switch {
	case rep == nil:
	case a.tasks.repeatOwn == it.key():
		kind = kindOwn
	case rep.Unit == model.RepeatWorkday:
		kind = kindLegal
	case rep.Workdays():
		kind = kindWorkdays
	case rep.Every > 1 || rep.Unit == model.RepeatWeek && len(rep.Days) > 1 ||
		rep.Unit == model.RepeatMonth && (len(rep.MonthDays) > 0 || rep.Nth != 0):
		kind = kindOwn
	case rep.Unit == model.RepeatDay:
		kind = kindDay
	case rep.Unit == model.RepeatWeek:
		kind = kindWeek
	case rep.Unit == model.RepeatMonth:
		kind = kindMonth
	case rep.Unit == model.RepeatYear:
		kind = kindYear
	}
	chip := func(key, text, label string, on bool) ui.Element { return propChip(key, text, label, on) }
	// day is a date's small square key, of a grid of the month's dates.
	day := func(key, text, label string, on bool) ui.Element {
		return chip(key, text, label, on).Style(style.Padding(0)).Style(style.Width(30))
	}
	// What a kind chosen does: run by the click, as the view was made
	// before it (1.0 makes it anew after).
	var apply func(chosen int)
	// The three most used are a key each, one click; the others are under
	// one key that opens them: six chips in two rows were too heavy, and
	// all six in a menu a click more for the common ones.
	propRow("重复", func() {
		for _, i := range []int{kindNone, kindDay, kindWeek} {
			chip("repeat:"+kinds[i], kinds[i], "重复 "+kinds[i], i == kind).OnClick(func() {
				defer touch()
				apply(i)
			})
		}
		more := "更多"
		if kind >= kindWorkdays {
			more = kinds[kind]
		}
		withMenu(quietDrop("repeat", more, "重复方式", "工作日、每月、每年，或自己定"), "repeat-more", func(m *ui.Menu) {
			for _, i := range []int{kindWorkdays, kindLegal, kindMonth, kindYear, kindOwn} {
				name := kinds[i]
				switch i {
				case kindMonth:
					name = fmt.Sprintf("每月（%d 日）", due.Day())
				case kindYear:
					name = fmt.Sprintf("每年（%d月%d日）", due.Month(), due.Day())
				case kindLegal:
					name = "法定工作日（跳过节假日，调休上班照常）"
				}
				m.Item(name).Checked(i == kind).OnClick(func() {
					defer touch()
					apply(i)
				})
			}
		})
	})
	apply = func(chosen int) {
		defer wrote(inTasks)
		a.tasks.repeatOwn = ""
		// What it ends by and counts from stays as the kind changes.
		keep := func(r *model.Repeat) *model.Repeat {
			defer wrote(inLib)
			if rep != nil {
				r.Until, r.Count, r.FromDone = rep.Clone().Until, rep.Count, rep.FromDone
			}
			return r
		}
		switch chosen {
		case kindNone:
			set(nil)
		case kindDay:
			set(keep(&model.Repeat{Unit: model.RepeatDay}))
		case kindWorkdays:
			set(keep(&model.Repeat{Unit: model.RepeatWeek, Days: []int{1, 2, 3, 4, 5}}))
		case kindWeek:
			set(keep(&model.Repeat{Unit: model.RepeatWeek}))
		case kindMonth:
			set(keep(&model.Repeat{Unit: model.RepeatMonth}))
		case kindYear:
			set(keep(&model.Repeat{Unit: model.RepeatYear}))
		case kindLegal:
			set(keep(&model.Repeat{Unit: model.RepeatWorkday}))
		case kindOwn:
			a.tasks.repeatOwn = it.key()
			if rep == nil {
				set(&model.Repeat{Unit: model.RepeatWeek, Days: []int{wd}})
			}
		}
	}
	if rep == nil {
		return
	}
	// What is under the row of its kinds, in line with them.
	sub := func(key string, fn func()) {
		ui.Row().Key(key).Style(style.Padding(0, 0, 0, 52), style.Gap(6), style.Wrap(true), style.GapY(6), style.Align(style.Center), style.Width(style.Fill)).Children(fn)
	}
	word := func(s string) { ui.Text(s).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted)) }
	stepper := func(key, label string, n, least int, fn func(int)) {
		iconButton(iconMinus, label+" 减一", "少一", 24, true).OnClick(func() {
			if n > least {
				fn(n - 1)
				touch()
			}
		})
		ui.Text(fmt.Sprint(n)).Style(style.FontSize(textSmall), style.FontWeight(700), style.FontFeatures("tnum"), style.MinWidth(16), style.TextAlign(style.Center))
		iconButton(iconPlus, label+" 加一", "多一", 24, true).OnClick(func() {
			if n < 99 {
				fn(n + 1)
				touch()
			}
		})
	}
	if kind == kindOwn {
		sub("repeat-every", func() {
			word("每")
			stepper("every", "间隔", max(rep.Every, 1), 1, func(n int) { change(func(r *model.Repeat) { r.Every = n }) })
			for _, u := range []struct{ unit, name string }{{model.RepeatDay, "天"}, {model.RepeatWeek, "周"}, {model.RepeatMonth, "月"}, {model.RepeatYear, "年"}} {
				chip("unit:"+u.unit, u.name, "按"+u.name+"重复", rep.Unit == u.unit).OnClick(func() {
					defer touch()
					change(func(r *model.Repeat) {
						r.Unit, r.Days, r.MonthDays, r.Nth = u.unit, nil, nil, 0
						if u.unit == model.RepeatWeek {
							r.Days = []int{wd}
						}
					})
				})
			}
		})
		switch rep.Unit {
		case model.RepeatWeek:
			sub("repeat-days", func() {
				for d, name := range []string{"一", "二", "三", "四", "五", "六", "日"} {
					d++
					on := slices.Contains(rep.Days, d)
					chip("on:"+name, name, "周"+name, on).OnClick(func() {
						defer touch()
						change(func(r *model.Repeat) {
							if on {
								r.Days = slices.DeleteFunc(r.Days, func(x int) bool { return x == d })
							} else {
								r.Days = append(r.Days, d)
								slices.Sort(r.Days)
							}
						})
					})
				}
			})
		case model.RepeatMonth:
			byWeekday := rep.Nth != 0
			sub("repeat-month-by", func() {
				chip("month:dates", "按日期", "每月按日期", !byWeekday).OnClick(func() {
					if byWeekday {
						change(func(r *model.Repeat) { r.Nth, r.Days, r.MonthDays = 0, nil, []int{due.Day()} })
						touch()
					}
				})
				chip("month:weekday", "按星期", "每月按星期", byWeekday).OnClick(func() {
					if byWeekday {
						return
					}
					defer touch()
					nth := (due.Day()-1)/7 + 1
					if nth > 4 {
						nth = -1
					}
					change(func(r *model.Repeat) { r.Nth, r.Days, r.MonthDays = nth, []int{wd}, nil })
				})
			})
			if byWeekday {
				sub("repeat-nth", func() {
					for i, name := range []string{"第一个", "第二个", "第三个", "第四个", "最后一个"} {
						n := i + 1
						if n == 5 {
							n = -1
						}
						chip("nth:"+name, name, "每月"+name, rep.Nth == n).OnClick(func() {
							defer touch()
							change(func(r *model.Repeat) { r.Nth = n })
						})
					}
				})
				sub("repeat-nth-day", func() {
					for d, name := range []string{"一", "二", "三", "四", "五", "六", "日"} {
						d++
						chip("nthday:"+name, "周"+name, "每月的周"+name, len(rep.Days) > 0 && rep.Days[0] == d).OnClick(func() {
							defer touch()
							change(func(r *model.Repeat) { r.Days = []int{d} })
						})
					}
				})
				break
			}
			sub("repeat-dates", func() {
				days := rep.MonthDays
				if len(days) == 0 {
					days = []int{due.Day()}
				}
				for d := 1; d <= 31; d++ {
					on := slices.Contains(days, d)
					day(fmt.Sprint("date:", d), fmt.Sprint(d), fmt.Sprintf("每月 %d 日", d), on).OnClick(func() {
						defer touch()
						change(func(r *model.Repeat) { r.MonthDays = toggleDay(days, d) })
					})
				}
				chip("date:last", "最后一天", "每月最后一天", slices.Contains(days, -1)).OnClick(func() {
					defer touch()
					change(func(r *model.Repeat) { r.MonthDays = toggleDay(days, -1) })
				})
			})
		case model.RepeatYear:
			sub("repeat-year", func() { word(fmt.Sprintf("每年的 %d月%d日，跟着任务的日期", due.Month(), due.Day())) })
		}
	}
	// How it ends, and from which day it counts, whatever its kind.
	sub("repeat-end", func() {
		word("结束")
		chip("end:never", "永不", "重复 永不结束", rep.Until == nil && rep.Count == 0).OnClick(func() {
			defer touch()
			change(func(r *model.Repeat) { r.Until, r.Count = nil, 0 })
		})
		chip("end:day", "到某天", "重复到某天结束", rep.Until != nil).OnClick(func() {
			if rep.Until == nil {
				end := due.AddDate(0, 1, 0)
				change(func(r *model.Repeat) { r.Until, r.Count = &end, 0 })
				touch()
			}
		})
		chip("end:count", "按次数", "重复几次后结束", rep.Count > 0).OnClick(func() {
			if rep.Count == 0 {
				change(func(r *model.Repeat) { r.Until, r.Count = nil, max(task.Times+1, 10) })
				touch()
			}
		})
		switch {
		case rep.Until != nil:
			end := *rep.Until
			if a.dateField("repeat-until", "重复结束日期", &end) {
				end = today(end)
				change(func(r *model.Repeat) { r.Until = &end })
			}
		case rep.Count > 0:
			word("共")
			stepper("count", "重复次数", rep.Count, max(task.Times+1, 1), func(n int) { change(func(r *model.Repeat) { r.Count = n }) })
			word(fmt.Sprintf("次，已做 %d 次", task.Times))
		}
	})
	sub("repeat-from", func() {
		chip("from-done", "从做完那天算", "重复从做完那天算", rep.FromDone).Tooltip("下一次从做完的那天往后数，而不是从原定的日期").OnClick(func() {
			defer touch()
			change(func(r *model.Repeat) { r.FromDone = !r.FromDone })
		})
	})
	// By the notices: where the next day's year has none yet, it is by the
	// week, and said so.
	if rep.Unit == model.RepeatWorkday && task.Due != nil {
		if y := rep.Next(task.Due, a.now()).Year(); !holidayYearKnown(y) {
			sub("repeat-legal", func() {
				says := fmt.Sprintf("%d 年的放假安排还没拿到，先按周一到周五算", y)
				if a.cfg.NoHolidays {
					says = "设置里关了节假日，先按周一到周五算"
				}
				ui.Text(says).Style(style.FontSize(textSmall), style.TextColor(style.Palette.Warning))
			})
		}
	}
	sub("repeat-says", func() {
		defer wrote(inLib)
		says := rep.Label()
		if task.Due != nil {
			if next := rep.Next(task.Due, a.now()); rep.Ended(next, task.Times+1) {
				says += "；这是最后一次"
			} else {
				says += "；做完一次，下一次是 " + dayLabel(next, a.now())
			}
		}
		ui.Text(says).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
	})
}

// toggleDay is days with d put in, or taken out; never none: the last
// taken out leaves the one there was.
func toggleDay(days []int, d int) []int {
	if slices.Contains(days, d) {
		if len(days) == 1 {
			return slices.Clone(days)
		}
		return slices.DeleteFunc(slices.Clone(days), func(x int) bool { return x == d })
	}
	return append(slices.Clone(days), d)
}

// leftSaves keeps what was written in el as the focus leaves it: told by
// the focus, as the page is not made anew for it (0.119.1). The check as
// it is made stays, for a field made anew without it.
func (a *app) leftSaves(el ui.Element, save func()) {
	onFocus(el, func(in bool) {
		if !in {
			a.later(save)
		}
	})
}
