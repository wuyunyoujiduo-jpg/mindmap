package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// monthView is the month of the day shown: a cell a day, a few of its
// tasks in it and how many more; a double click on a day shows it.
func (a *app) monthView(items []taskItem) {
	c := ui.Current()
	t := c.Theme()
	first := time.Date(a.tasks.day.Year(), a.tasks.day.Month(), 1, 0, 0, 0, 0, a.tasks.day.Location())
	start := a.weekOf(first)
	laid := a.monthLaid(items, start)
	chipTight = a.daysTight(7, 24)
	defer func() { chipTight = false }()
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("month").Style(s.Grow(1)).Style(s.Padding(0, 12, 12)).Children(func() {
		ui.Row().Style(s.NoShrink(true)).Children(func() {
			for i := range 7 {
				// Saturday and Sunday are named faintly: the week's days of rest.
				wd, ink := start.AddDate(0, 0, i).Weekday(), s.Palette.TextMuted
				if wd == time.Saturday || wd == time.Sunday {
					ink = faint(t)
				}
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Text(weekdays[wd]).Style(s.FontSize(textCaption), s.TextColor(ink), s.Grow(1), s.Basis(0)).Style(s.Padding(8, 8, 4))
			}
		})
		for week := range 6 {
			ui.Row().Key(fmt.Sprint("month-week:", week)).Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Align(s.Stretch), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				for i := range 7 {
					d := start.AddDate(0, 0, week*7+i)
					in := d.Month() == first.Month()
					cell := ui.Column().Key(d.Format("cell:2006-01-02")).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(4), s.Gap(2), s.Overflow(s.Clip))
					if i > 0 {
						// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
						cell.Style(s.BorderWidth(0, 0, 0, 1)).Style(s.BorderColor(hairline(t)))
					}
					// The ground says a day of rest, and that alone: a day of
					// another month is told by its faint figures.
					rest := restDay(d)
					if rest {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						cell.Style(s.Background(restFill(t)))
					}
					a.dropTaskAt(cell, d, dropDayAlone)
					// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
					if cell.DoubleClicked() {
						day := d
						a.later(func() { a.tasks.day, a.tasks.view = day, tasksDay })
					}
					list := laid.list[week*7+i]
					cell.Children(func() {
						ui.Row().Style(s.Padding(2, 4), s.Gap(6), s.Align(s.Baseline)).Children(func() {
							num := ui.Text(fmt.Sprint(d.Day())).Style(s.FontSize(textSmall))
							switch {
							case sameDay(d, a.now()):
								// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
								// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
								num.Style(s.TextColor(s.Palette.Accent)).Style(s.FontWeight(700))
							case !in:
								// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
								num.Style(s.TextColor(faint(t)))
							case rest:
								// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
								num.Style(s.TextColor(s.Palette.TextMuted))
							}
							lunarText(d, !in)
						})
						// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						for j, it := range list {
							if j == 3 && len(list) > 4 {
								more := ui.Textf("还有 %d 项", len(list)-3).Style(s.FontSize(textCaption), s.TextColor(s.Palette.
									TextMuted), s.Padding(0, 6), s.Cursor(s.CursorPointer))
								more.OnClick(func() {
									day := d
									a.later(func() { a.tasks.day, a.tasks.view = day, tasksDay })
								})
								break
							}
							a.taskChip(it, false)
						}
						if len(list) < 3 {
							for j, it := range laid.again[week*7+i] {
								if len(list)+j < 3 {
									a.taskGhost(it, d)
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
func (a *app) taskGhost(it taskItem, d time.Time) {
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	chip := ui.Row().Key("again:"+it.path+"#"+it.node.ID+d.Format("0102")).Style(s.Padding(5, 8), s.Gap(6), s.Radius(radiusSmall), s.Align(s.Center), s.Width(s.Fill), s.MinWidth(0), s.Background(s.Palette.
		Text.Alpha(0)), s.Cursor(s.CursorPointer)).Label("到时再做 " + it.node.Title).
		Tooltip(it.node.Task.Repeat.Label() + "：做完上一次，这一天再出现")
	if chipTight {
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		chip.Style(s.Padding(4, 5)).Style(s.Gap(4))
	}
	hoverLook(chip)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	chip.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.07))))
	chip.OnClick(func() {
		a.later(func() { a.showTask(it) })
	})
	chip.Children(func() {
		ui.Text("↻").Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted)).PassThrough(true)
		ui.Text(it.node.Title).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
		if !chipTight {
			mapDot(a.mapColor(it.path).Alpha(0.5), 6)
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
func (a *app) taskChip(it taskItem, span bool) {
	c := ui.Current()
	t := c.Theme()
	// A white card, as the lists' are: its circle says its priority, a dot
	// its map.
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	chip := ui.Row().Key("chip:"+it.path+"#"+it.node.ID).Style(s.Padding(5, 8), s.Gap(6), s.Radius(radiusSmall), s.Align(s.Center), s.Width(s.Fill), s.MinWidth(0), s.Background(blockFill(t)), s.Cursor(s.CursorPointer)).Transition(easeLook).
		Label("任务 " + it.node.Title).Tooltip(it.mapName + " · " + it.node.Title).Drag(taskDrag{it.path, it.node.ID})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case a.tasks.sel == it.key():
		chosenCard(chip, t)
	case chip.Hovered():
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		chip.Style(s.Background(s.Palette.Text.Alpha(0.08)))
	}
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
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
		// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		chip.Style(s.Padding(4, 5)).Style(s.Gap(4))
	}
	chip.Children(func() {
		a.taskCircle(it, 13)
		words := func() {
			if when != "" && !span {
				ui.Text(strings.SplitN(when, "–", 2)[0]).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true), s.NoShrink(true)).PassThrough(true)
			}
			title := ui.Text(it.node.Title).Style(s.FontSize(textSmall), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
			if it.done() {
				// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				title.Style(s.TextColor(s.Palette.TextMuted)).Style(s.Strikethrough(true))
			}
		}
		if when != "" && span {
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(1)).PassThrough(true).Children(func() {
				// TODO(mygo 1.0): .TextColor(t.Accent.MixOklab(t.Text, 0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(when).Style(s.FontSize(textCaption), s.TextColor(t.Accent.MixOklab(t.Text, 0.25)), s.FontFeatures("tnum"), s.SingleLine(true)).PassThrough(true)
				words()
			})
		} else {
			words()
		}
		if !chipTight { // in a narrow day its words before its map's dot
			mapDot(a.mapColor(it.path), 6)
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
func (a *app) daysTight(n int, left float32) bool {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	room := w - 12 - sideBeside - 2*pagePad() - left
	if a.tasks.sel != "" {
		room -= sheetTakes("task-sheet", 400)
	}
	return room/float32(n) < 120
}
