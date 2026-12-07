package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// monthView is the month of the day shown: a cell a day, a few of its
// tasks in it and how many more; a double click on a day shows it.
func (a *app) monthView(c *ui.Context, items []taskItem) {
	t := c.Theme()
	first := time.Date(a.tasks.day.Year(), a.tasks.day.Month(), 1, 0, 0, 0, 0, a.tasks.day.Location())
	start := a.weekOf(first)
	laid := a.monthLaid(items, start)
	chipTight = a.daysTight(c, 7, 24)
	defer func() { chipTight = false }()
	ui.Column(c.Key("month")).Grow(1).Padding(0, 12, 12).Children(func() {
		ui.Row(c).Shrink(0).Children(func() {
			for i := range 7 {
				// Saturday and Sunday are named faintly: the week's days of rest.
				wd, ink := start.AddDate(0, 0, i).Weekday(), t.TextMuted
				if wd == time.Saturday || wd == time.Sunday {
					ink = faint(t)
				}
				ui.Text(c, weekdays[wd]).FontSize(textCaption).TextColor(ink).Grow(1).Basis(0).Padding(8, 8, 4)
			}
		})
		for week := range 6 {
			ui.Row(c.Key(fmt.Sprint("month-week:", week))).Grow(1).Basis(0).MinHeight(0).AlignItems(ui.Stretch).
				BorderWidth(1, 0, 0, 0).BorderColor(hairline(t)).Children(func() {
				for i := range 7 {
					d := start.AddDate(0, 0, week*7+i)
					in := d.Month() == first.Month()
					cell := ui.Column(c.Key(d.Format("cell:2006-01-02"))).Grow(1).Basis(0).MinWidth(0).Padding(4).Gap(2).Clip()
					if i > 0 {
						cell.BorderWidth(0, 0, 0, 1).BorderColor(hairline(t))
					}
					// The ground says a day of rest, and that alone: a day of
					// another month is told by its faint figures.
					rest := restDay(d)
					if rest {
						cell.Background(restFill(t))
					}
					a.dropTaskAt(cell, d, dropDayAlone)
					if cell.DoubleClicked() {
						day := d
						a.later(func() { a.tasks.day, a.tasks.view = day, tasksDay })
					}
					list := laid.list[week*7+i]
					cell.Children(func() {
						ui.Row(c).Padding(2, 4).Gap(6).AlignItems(ui.Baseline).Children(func() {
							num := ui.Text(c, fmt.Sprint(d.Day())).FontSize(textSmall)
							switch {
							case sameDay(d, a.now()):
								num.TextColor(t.Accent).FontWeight(700)
							case !in:
								num.TextColor(faint(t))
							case rest:
								num.TextColor(t.TextMuted)
							}
							lunarText(c, d, !in)
						})
						for j, it := range list {
							if j == 3 && len(list) > 4 {
								more := ui.Text(c, fmt.Sprintf("还有 %d 项", len(list)-3)).FontSize(textCaption).
									TextColor(t.TextMuted).Padding(0, 6).Cursor(ui.CursorPointer)
								if more.Clicked() {
									day := d
									a.later(func() { a.tasks.day, a.tasks.view = day, tasksDay })
								}
								break
							}
							a.taskChip(c, it, false)
						}
						if len(list) < 3 {
							for j, it := range laid.again[week*7+i] {
								if len(list)+j < 3 {
									a.taskGhost(c, it, d)
								}
							}
						}
					})
				}
			})
		}
	})
}

// monthLaid is the tasks of the month's forty-two days put on them: each
// day's own, as a calendar orders them (byTime), and those that come
// again on it. As the hours' (hoursLaid), it is worked out once for the
// tasks as gathered, the project they are narrowed to, the first day and
// today, not at each frame.
type monthLaid struct {
	of          hoursOf
	list, again [42][]taskItem
}

// monthLaid puts the tasks on the days from start (monthLaid the type).
func (a *app) monthLaid(items []taskItem, start time.Time) *monthLaid {
	of := hoursOf{a.tasks.serial, 0, a.tasks.onMap, start, 42, today(a.now()), holidaysLoads()}
	if l := &a.memo.month; l.of == of && a.tasks.serial > 0 {
		return l
	}
	a.memo.laid++
	byDay := map[string][]taskItem{}
	again := map[string][]taskItem{} // those that come again on a day
	for _, it := range items {
		if d := it.date(); d != nil {
			k := d.Format("2006-01-02")
			byDay[k] = append(byDay[k], it)
		}
		if rp := it.node.Task.Repeat; rp != nil && it.node.Task.Due != nil && !it.done() {
			for _, d := range rp.Coming(*it.node.Task.Due, it.node.Task.Times, a.now(), start, start.AddDate(0, 0, 41)) {
				k := d.Format("2006-01-02")
				again[k] = append(again[k], it)
			}
		}
	}
	l := monthLaid{of: of}
	for i := range l.list {
		d := start.AddDate(0, 0, i)
		k := d.Format("2006-01-02")
		l.list[i], l.again[i] = byTime(byDay[k], d), again[k]
	}
	a.memo.month = l
	return &a.memo.month
}

// taskGhost is a task that repeats on a day it comes again, in the week
// and the month: faint, for it is not to do yet; a click shows the task.
func (a *app) taskGhost(c *ui.Context, it taskItem, d time.Time) {
	t := c.Theme()
	chip := ui.Row(c.Key("again:"+it.path+"#"+it.node.ID+d.Format("0102"))).Padding(5, 8).Gap(6).Radius(radiusSmall).AlignItems(ui.Center).FillWidth().MinWidth(0).
		Background(t.Text.Alpha(0)).Cursor(ui.CursorPointer).Label("到时再做 " + it.node.Title).
		Tooltip(it.node.Task.Repeat.Label() + "：做完上一次，这一天再出现")
	if chipTight {
		chip.Padding(4, 5).Gap(4)
	}
	hoverLook(chip)
	if chip.Hovered() {
		chip.Background(t.Text.Alpha(0.07))
	}
	if chip.Clicked() {
		a.later(func() { a.showTask(it) })
	}
	chip.Children(func() {
		ui.Text(c, "↻").FontSize(textCaption).TextColor(t.TextMuted).PassThrough()
		ui.Text(c, it.node.Title).FontSize(textSmall).TextColor(t.TextMuted).SingleLine().Grow(1).Shrink(1).MinWidth(0).PassThrough()
		if !chipTight {
			mapDot(c, a.mapColor(it.path).Alpha(0.5), 6)
		}
	})
}

// byTime are the tasks of the day d, as a calendar's: those of the whole
// day first, as they come, then those with a time, by it.
func byTime(items []taskItem, d time.Time) []taskItem {
	var out []taskItem
	for _, it := range items {
		if dd := it.date(); dd != nil && sameDay(*dd, d) {
			out = append(out, it)
		}
	}
	slices.SortStableFunc(out, func(x, y taskItem) int {
		tx, ty := x.node.Task.Time, y.node.Task.Time
		if x.node.Task.Due == nil {
			tx = ""
		}
		if y.node.Task.Due == nil {
			ty = ""
		}
		return strings.Compare(tx, ty)
	})
	return out
}

// taskChip is a task in the calendar: a small circle and its title, on a
// faint fill; dragged to another day, it goes there. One with a time of
// its day says it: over its title in the week (span), before it in the
// month's small cells.
func (a *app) taskChip(c *ui.Context, it taskItem, span bool) {
	t := c.Theme()
	// A white card, as the lists' are: its circle says its priority, a dot
	// its map.
	chip := ui.Row(c.Key("chip:"+it.path+"#"+it.node.ID)).Padding(5, 8).Gap(6).Radius(radiusSmall).AlignItems(ui.Center).FillWidth().MinWidth(0).
		Background(blockFill(t)).Transition(easeLook).Cursor(ui.CursorPointer).
		Label("任务 " + it.node.Title).Tooltip(it.mapName + " · " + it.node.Title).Drag(taskDrag{it.path, it.node.ID})
	switch {
	case a.tasks.sel == it.key():
		chosenCard(chip, t)
	case chip.Hovered():
		chip.Background(t.Text.Alpha(0.08))
	}
	switch {
	case chip.DoubleClicked():
		a.later(func() { a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
	case chip.Clicked():
		a.later(func() { a.showTask(it) })
	}
	chip.ContextMenu(func(m *ui.Menu) { a.taskMenu(m, it) })
	when := ""
	if it.node.Task.Due != nil {
		when = it.node.Task.Span()
	}
	if chipTight {
		chip.Padding(4, 5).Gap(4)
	}
	chip.Children(func() {
		a.taskCircle(c, it, 13)
		words := func() {
			if when != "" && !span {
				ui.Text(c, strings.SplitN(when, "–", 2)[0]).FontSize(textCaption).TextColor(t.TextMuted).FontFeatures("tnum").NoWrap().Shrink(0).PassThrough()
			}
			title := ui.Text(c, it.node.Title).FontSize(textSmall).SingleLine().Grow(1).Shrink(1).MinWidth(0).PassThrough()
			if it.done() {
				title.TextColor(t.TextMuted).Strikethrough()
			}
		}
		if when != "" && span {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(1).PassThrough().Children(func() {
				ui.Text(c, when).FontSize(textCaption).TextColor(t.Accent.MixOklab(t.Text, 0.25)).FontFeatures("tnum").SingleLine().PassThrough()
				words()
			})
		} else {
			words()
		}
		if !chipTight { // in a narrow day its words before its map's dot
			mapDot(c, a.mapColor(it.path), 6)
		}
	})
}

// chipTight is set while the days of a week or a month are drawn too
// narrow for a task's chip as it is: its edges less, and no dot of its
// map, which left a task at 900 points nothing but "…" (daysTight).
var chipTight bool

// daysTight tells whether n days side by side, besides what is at their
// left, leave a day less than a chip reads in: the window less the left
// column, the page's sides and the details of a task chosen beside it.
func (a *app) daysTight(c *ui.Context, n int, left float32) bool {
	w, _ := c.Size()
	room := w - 12 - sideBeside - 2*pagePad() - left
	if a.tasks.sel != "" {
		room -= sheetTakes(c, "task-sheet", 400)
	}
	return room/float32(n) < 120
}
