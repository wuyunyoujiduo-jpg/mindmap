package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/syscal"
)

// The week and the day as hours, as a calendar's (the user's reference
// was TickTick's and Feishu's): a column a day under its weekday, date and
// day of the Chinese calendar (lunar.go), the tasks of the whole day in a
// band over the hours, and those with a time of their day
// (model.Task.Time) as blocks on the hours they take, side by side where
// they meet; the hours down the left, now a line across today's column.
//
// What is done there is done there, the user asked, all of it:
//   - a press on a blank hour writes a task there, of an hour; pressed
//     and drawn down, of the hours drawn over (pick, draft); a click on
//     the band's blank, a task of the whole day;
//   - a task dropped on an hour goes to that day and time, keeping how
//     long it takes, a block showing where as it is dragged; dropped on
//     the band, it is of the whole day (dropTaskAt);
//   - a block's foot drawn down or up is when it ends (stretch).

const (
	hourHeight  = 48 // an hour's height
	hourGutter  = 60 // the room of the hours' names at the left
	weekOpensAt = 7  // the hour a week shows first, earlier tasks aside
	slotMinutes = 30 // what a press or a drop is counted in
	stretchStep = 15 // what a block's end is counted in
	allDayShown = 3  // the tasks of the whole day a day shows, before 还有
)

// weekTask is a task with a time on a day, or one that comes again on it:
// from and to are its minutes in the day, lane its place among those it
// meets, of lanes.
type weekTask struct {
	it          taskItem
	ev          *syscal.Event // an event of the system's calendars, not a task (calendar.go)
	ghost       bool
	from, to    int
	lane, lanes int
}

// hourPick is a span of a day being chosen by pressing on its hours: the
// minutes pressed at and now under the pointer; onBlock when the press
// began on a task, which is then its own.
type hourPick struct {
	day      time.Time
	from, to int
	onBlock  bool
}

// hourDraft is a task being written where it was chosen: its day, and its
// minutes, from -1 for one of the whole day.
type hourDraft struct {
	day      time.Time
	from, to int
	text     string
	focused  bool // it has been written in, and leaving it keeps it
}

// hourStretch is a block's end being dragged, in minutes.
type hourStretch struct {
	key string
	to  float32
}

// hoursLaid is the tasks of some days put on them: those of the whole day,
// those with a time in their lanes, and the earliest minute any begins at.
// It is worked out once for the tasks as gathered, the project they are
// narrowed to, the days and today (of): the pointer moving over the hours
// is a frame each, and each put every task on its day anew and asked of
// every one that repeats, for every day, when it comes again.
type hoursLaid struct {
	of            hoursOf
	allDay, timed [][]weekTask
	earliest      int
}

// hoursOf is what the tasks were put on the days of; holidays is the
// reading of the notices, by which 法定工作日 comes again.
type hoursOf struct {
	tasks    int
	events   int // the calendars' read (calendar.go)
	onMap    string
	first    time.Time
	days     int
	today    time.Time
	holidays int
}

// hoursLaid puts the tasks on the days (hoursLaid the type).
func (a *app) hoursLaid(items []taskItem, days []time.Time) *hoursLaid {
	now := a.now()
	events := a.calendarEvents(days[0], days[len(days)-1].AddDate(0, 0, 1))
	of := hoursOf{a.tasks.serial, a.cal.serial, a.tasks.onMap, days[0], len(days), today(now), holidaysLoads()}
	if l := &a.memo.hours; l.of == of && a.tasks.serial > 0 {
		return l
	}
	a.memo.laid++
	allDay := make([][]weekTask, len(days))
	timed := make([][]weekTask, len(days))
	earliest := 24 * 60
	add := func(i int, it taskItem, ghost bool) {
		task := it.node.Task
		if task.Time == "" || task.Due == nil {
			allDay[i] = append(allDay[i], weekTask{it: it, ghost: ghost})
			return
		}
		from := clockMinutes(task.Time)
		to := from + slotMinutes
		if task.EndTime != "" && clockMinutes(task.EndTime) > from {
			to = max(clockMinutes(task.EndTime), from+stretchStep)
		}
		timed[i] = append(timed[i], weekTask{it: it, ghost: ghost, from: from, to: min(to, 24*60)})
		earliest = min(earliest, from)
	}
	for i, d := range days {
		for _, it := range byTime(items, d) {
			add(i, it, false)
		}
	}
	// Those that come again, asked once for all the days and not a day at
	// a time; on each day as the tasks come, after its own.
	last := days[len(days)-1]
	for _, it := range items {
		task := it.node.Task
		if task.Repeat == nil || task.Due == nil || it.done() {
			continue
		}
		for _, d := range task.Repeat.Coming(*task.Due, task.Times, now, days[0], last) {
			if i := slices.IndexFunc(days, func(day time.Time) bool { return sameDay(day, d) }); i >= 0 {
				add(i, it, true)
			}
		}
	}
	// The calendars' events, after the tasks of the whole day; among the
	// timed in the lanes.
	if a.cfg.ShowCalendar {
		for k := range events {
			e := &events[k]
			for i, d := range days {
				from, to, on := eventSpan(*e, d)
				switch {
				case !on:
				case e.AllDay || from == 0 && to == 24*60:
					allDay[i] = append(allDay[i], weekTask{ev: e})
				default:
					timed[i] = append(timed[i], weekTask{ev: e, from: from, to: to})
					earliest = min(earliest, from)
				}
			}
		}
	}
	for i := range timed {
		timed[i] = lanes(timed[i])
	}
	a.memo.hours = hoursLaid{of, allDay, timed, earliest}
	return &a.memo.hours
}

// weekView is the week of the day shown, as hours.
func (a *app) weekView(items []taskItem) {
	start := a.weekOf(a.tasks.day)
	var days []time.Time
	for i := range 7 {
		days = append(days, start.AddDate(0, 0, i))
	}
	a.hoursView(items, days)
}

// hoursView is days as hours: the week's seven, or the day's one.
func (a *app) hoursView(items []taskItem, days []time.Time) {
	c := ui.Current()
	now := a.now()
	laid := a.hoursLaid(items, days)
	allDay, timed, earliest := laid.allDay, laid.timed, laid.earliest
	// Days newly shown open at their first hours: seven, or earlier for
	// what is earlier, or with now in sight.
	start, end := days[0], days[len(days)-1].AddDate(0, 0, 1)
	if !a.tasks.weekAt.Equal(start) || a.tasks.weekDays != len(days) {
		a.tasks.weekAt, a.tasks.weekDays = start, len(days)
		// What was being chosen or drawn was of the days shown before: the
		// days turned with the press held (← and →), its day or its block
		// is not here to end it, and it stayed, the next press taken as its
		// own.
		a.tasks.pick, a.tasks.stretch = nil, nil
		first := min(weekOpensAt*60, earliest)
		if !now.Before(start) && now.Before(end) {
			if m := now.Hour()*60 + now.Minute(); m < first+60 || m > first+9*60 {
				first = max(m-60, 0)
			}
		}
		a.tasks.weekScroll.X, a.tasks.weekScroll.Y = 0, max(float32(first/60*hourHeight)-12, 0) // its name in sight
	}
	if !now.Before(start) && now.Before(end) { // now's line goes on with the minutes
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(time.Minute - time.Duration(now.Second())*time.Second)
	}
	// Leaving the hours, what was being written is let go.
	if d := a.tasks.draft; d != nil && (d.day.Before(start) || !d.day.Before(end)) {
		a.tasks.draft = nil
	}
	if p := a.tasks.pick; p != nil && (p.day.Before(start) || !p.day.Before(end)) {
		a.tasks.pick = nil
	}
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	week := ui.Column().Key("week").Style(style.Grow(1), style.MinHeight(0)).Style(style.Margin(10, 28, 0))
	if narrowLayout {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		week.Style(style.Margin(0, 8, 0)) // a phone's strip over it says the day (phoneWeek)
	}
	week.Children(func() {
		if !narrowLayout {
			a.weekHead(days, now)
		}
		a.weekAllDay(days, allDay)
		ui.ScrollView().Key("week-hours").Style(style.Grow(1), style.MinHeight(0)).TrackScroll(&a.tasks.weekScroll).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(24*hourHeight)).Children(func() {
				a.weekHours(days, now)
				for i, d := range days {
					a.weekDay(i, d, timed[i], now)
				}
			})
		})
	})
}

// weekHead names the days: the weekday, small, over the date and its day
// of the Chinese calendar; today's in the accent. A double click on a day
// of the week shows it alone.
func (a *app) weekHead(days []time.Time, now time.Time) {
	c := ui.Current()
	t := c.Theme()
	_, offset := now.Zone()
	zone := fmt.Sprintf("GMT%+03d", offset/3600)
	if offset%3600 != 0 {
		zone += fmt.Sprintf(":%02d", absInt(offset%3600)/60)
	}
	ui.Row().Key("week-head").Style(style.Width(style.Fill), style.NoShrink(true), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Column().Style(style.Width(hourGutter), style.NoShrink(true), style.Padding(0, 8, 10, 0), style.Justify(style.End), style.Align(style.End)).Children(func() {
			ui.Text(zone).Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.FontFeatures("tnum"), style.NoWrap(true))
		})
		for i, d := range days {
			isToday := sameDay(d, now)
			rest := restDay(d)
			// TODO(mygo 1.0): .BorderColor(style.Palette.Border.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			col := ui.Column().Key(fmt.Sprint("week-day:", i)).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(4), style.BorderColor(style.Palette.
				Border.Alpha(0.55)), style.BorderWidth(0, 0, 0, 1)).Style(style.Padding(6, 10, 10))

			if rest {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				col.Style(style.Background(restFill(t)))
			}
			if len(days) > 1 {
				// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
				col.Style(style.Cursor(style.CursorPointer)).Tooltip("只看这一天")
				// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
				if col.DoubleClicked() {
					day := d
					a.later(func() { a.tasks.day, a.tasks.view = day, tasksDay })
				}
			}
			// A day of rest is on its ground, its date in the muted ink; a
			// weekend day worked is as any day. Today's is the accent's on
			// either.
			ink, word := style.Palette.Text, style.Palette.TextMuted
			switch {
			case isToday:
				ink, word = style.Palette.Accent, style.Palette.Accent
			case rest:
				ink = style.Palette.TextMuted
			}
			col.Children(func() {
				ui.Text(weekdays[d.Weekday()]).Style(style.FontSize(textCaption), style.TextColor(word), style.NoWrap(true))
				ui.Row().Style(style.Gap(6), style.Align(style.Baseline)).Children(func() {
					ui.Text(fmt.Sprint(d.Day())).Style(style.FontSize(textTitle), style.FontWeight(700), style.FontFeatures("tnum"), style.TextColor(ink), style.NoWrap(true))
					lunarText(d, false)
				})
			})
		}
	})
}

// dayGround is the ground of a day's column under its head: a day of
// rest's (restFill), and today's breath of the accent over it.
func dayGround(col ui.Element, t *ui.Theme, d, now time.Time) {
	switch rest, isToday := restDay(d), sameDay(d, now); {
	case rest && isToday:
		col.Style(style.Background(t.Accent.Alpha(0.045).Over(restFill(t))))
	case isToday:
		col.Style(style.Background(todayFill(t)))
	case rest:
		col.Style(style.Background(restFill(t)))
	}
}

// lunarText is the day's word of the Chinese calendar, small: a feast or a
// holiday in the accent.
func lunarText(d time.Time, faded bool) {
	c := ui.Current()
	t := c.Theme()
	word, feast := lunarLabel(d)
	if word == "" {
		return
	}
	col := style.Palette.TextMuted
	switch {
	case feast:
		col = t.Accent.MixOklab(t.Text, 0.2)
	case faded:
		col = faint(t)
	}
	ui.Text(word).Style(style.FontSize(textCaption), style.TextColor(col), style.NoWrap(true), style.Shrink(1), style.MinWidth(0), style.SingleLine(true))
	holidayMark(d)
}

// weekAllDay is the band of the tasks of the whole day, over the hours:
// a few a day and how many more, and under them a blank to click to write
// one there.
func (a *app) weekAllDay(days []time.Time, allDay [][]weekTask) {
	c := ui.Current()
	t := c.Theme()
	chipTight = a.daysTight(len(days), hourGutter)
	defer func() { chipTight = false }()
	ui.Row().Key("week-allday").Style(style.Width(style.Fill), style.NoShrink(true), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Row().Style(style.Width(hourGutter), style.NoShrink(true), style.Padding(9, 8, 0, 0), style.Justify(style.End), style.Align(style.Start)).Children(func() {
			ui.Text("全天").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true))
		})
		for i, d := range days {
			// TODO(mygo 1.0): .BorderColor(style.Palette.Border.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			col := ui.Column().Key(fmt.Sprint("allday:", i)).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(34), style.Padding(4), style.Gap(3), style.BorderColor(style.Palette.
				Border.Alpha(0.55)), style.Background(style.Palette.
				Text.Alpha(0)), style.BorderWidth(0, 0, 0, 1)).Transition(easeLook)
			dayGround(col, t, d, a.now())
			a.dropTaskAt(col, d, dropWholeDay)
			list := allDay[i]
			col.Children(func() {
				for j, w := range list {
					if j == allDayShown && len(list) > allDayShown+1 {
						more := ui.Textf("还有 %d 项", len(list)-allDayShown).Key("more").Style(style.FontSize(textCaption), style.TextColor(style.Palette.
							TextMuted), style.Padding(0, 6), style.Cursor(style.CursorPointer))
						more.OnClick(func() {
							day := d
							a.later(func() { a.tasks.day, a.tasks.view = day, tasksDay })
						})
						break
					}
					if w.ev != nil {
						a.eventChip(w.ev, d)
					} else if w.ghost {
						a.taskGhost(w.it, d)
					} else {
						a.taskChip(w.it, false)
					}
				}
				if dr := a.tasks.draft; dr != nil && dr.from < 0 && sameDay(dr.day, d) {
					a.hourDraftInput(dr)
					return
				}
				// The blank under them: a click writes a task of the day.
				// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				blank := ui.Box().Key("allday-blank").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(22), style.Radius(radiusSmall), style.Cursor(style.CursorPointer), style.Background(style.Palette.
					Text.Alpha(0))).Label(fmt.Sprintf("新建全天任务 %d月%d日", d.Month(), d.Day())).
					Tooltip("新建这天的全天任务")
				hoverLook(blank)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				blank.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.04))))
				blank.OnClick(func() {
					day := d
					a.later(func() { a.tasks.draft = &hourDraft{day: day, from: -1, to: -1} })
				})
			})
		}
	})
}

// weekHours names the hours down the left, each at its line; now's time
// in the danger's color, the hour by it given way.
func (a *app) weekHours(days []time.Time, now time.Time) {
	nowAt := -1
	if !now.Before(days[0]) && now.Before(days[len(days)-1].AddDate(0, 0, 1)) {
		nowAt = now.Hour()*60 + now.Minute()
	}
	ui.Box().Key("week-gutter").Style(style.Width(hourGutter), style.NoShrink(true), style.Height(style.Fill)).Children(func() {
		for h := 1; h < 24; h++ {
			if nowAt >= 0 && absInt(nowAt-h*60) < 15 {
				continue
			}
			ui.Textf("%02d:00", h).Key(fmt.Sprint("hour:", h)).Style(style.Position(style.Absolute), style.Top(float32(h*hourHeight)-8), style.Right(10), style.FontSize(textCaption), style.TextColor(style.Palette.
				TextMuted), style.FontFeatures("tnum"), style.NoWrap(true))
		}
		if nowAt >= 0 {
			// TODO(mygo 1.0): .Top(float32(nowAt*hourHeight)/60 - 8) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(now.Format("15:04")).Key("now").Style(style.Position(style.Absolute), style.Top(float32(nowAt*hourHeight)/60-8), style.Right(10), style.FontSize(textCaption), style.FontWeight(600), style.TextColor(style.Palette.
				Danger), style.FontFeatures("tnum"), style.NoWrap(true))
		}
	})
}

// minuteAt is the minute of the day at y down a day's hours.
func minuteAt(y float32) int {
	return min(max(int(y*60/hourHeight), 0), 24*60-1)
}

// pickSpan is the span a press chose: the half hours it was drawn over,
// or, clicked, the hour from the half hour clicked.
func pickSpan(p hourPick) (from, to int) {
	lo, hi := min(p.from, p.to), max(p.from, p.to)
	from = lo / slotMinutes * slotMinutes
	to = (hi/slotMinutes + 1) * slotMinutes
	if hi-lo < slotMinutes/3 {
		to = from + 60
	}
	return from, min(to, 24*60)
}

// weekDay is a day's column of hours: a line an hour, its timed tasks as
// blocks, now across it if today, and under them the blank pressed on to
// write a task there.
func (a *app) weekDay(i int, d time.Time, timed []weekTask, now time.Time) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .BorderColor(style.Palette.Border.Alpha(0.55)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	col := ui.Box().Key(fmt.Sprint("hours:", i)).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(style.Fill), style.BorderColor(style.Palette.
		Border.Alpha(0.55)), style.BorderWidth(0, 0, 0, 1))
	isToday := sameDay(d, now)
	dayGround(col, t, d, now)
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	_, py, _ := col.PointerPosition()
	at := minuteAt(py)
	dragOver := false
	// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if _, over := ui.DragOver[taskDrag](col); over {
		dragOver = true
	}
	// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dd, ok := ui.Drop[taskDrag](col); ok {
		a.moveTaskWhen(dd, d, at/slotMinutes*slotMinutes)
	}
	onBlock := false
	var blank ui.Element
	col.Children(func() {
		// The blank, under all: pressed, it chooses where to write a task.
		blank = ui.Box().Key("blank").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0)).
			Label(fmt.Sprintf("时间格 %d月%d日", d.Month(), d.Day())).Tooltip("在这个时间新建任务；选多长，就是多长")
		// The hours' lines, drawn in one box: a box a line was 161 of them
		// a week, each built and keyed at every frame.
		line := hairline(t).Alpha(0.6)
		ui.Box().Key("lines").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
			for h := 1; h < 24; h++ {
				p.Fill(ui.Rect{X: r.X, Y: r.Y + float32(h*hourHeight), W: r.W, H: 1}, line, 0)
			}
		})
		for _, w := range timed {
			if w.ev != nil {
				a.eventBlock(w, d)
				continue
			}
			if a.weekBlock(w, d) {
				onBlock = true
			}
		}
		// Where a press is choosing, or a task dragged would go.
		if p := a.tasks.pick; p != nil && !p.onBlock && sameDay(p.day, d) {
			from, to := pickSpan(*p)
			a.hourShade(from, to, clockText(from)+"–"+clockText(to))
		}
		if dragOver {
			from := at / slotMinutes * slotMinutes
			long := slotMinutes
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if dd, ok := ui.DragOver[taskDrag](col); ok {
				if it, ok := a.dragged(dd); ok && it.node.Task.Time != "" && it.node.Task.EndTime != "" {
					long = max(clockMinutes(it.node.Task.EndTime)-clockMinutes(it.node.Task.Time), stretchStep)
				}
			}
			a.hourShade(from, min(from+long, 24*60), "移到 "+strings.TrimPrefix(clockText(from), "0"))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if dr := a.tasks.draft; dr != nil && dr.from >= 0 && sameDay(dr.day, d) {
			// TODO(mygo 1.0): .Top(float32(dr.from*hourHeight)/60 + 1) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(max(float32((dr.to-dr.from)*hourHeight)/60-2, 30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(style.Palette.Accent.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Key("draft").Style(style.Position(style.Absolute), style.Top(float32(dr.from*hourHeight)/60+1), style.Height(max(float32((dr.to-dr.from)*hourHeight)/60-2, 30)), style.Left(2), style.Right(2), style.Padding(3, 4), style.Radius(radiusSmall), style.Background(style.Palette.
				Background), style.BorderWidth(1), style.BorderColor(style.Palette.
				Accent.Alpha(0.6)), style.ZIndex(5)).Children(func() {
				ui.Text(strings.TrimPrefix(clockText(dr.from), "0")+"–"+strings.TrimPrefix(clockText(dr.to), "0")).
					Style(style.FontSize(textCaption), style.TextColor(style.Palette.Accent), style.FontFeatures("tnum"), style.Padding(0, 4))
				a.hourDraftInput(dr)
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if isToday {
			y := float32((now.Hour()*60+now.Minute())*hourHeight) / 60
			// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Key("now-line").Style(style.Position(style.Absolute), style.Top(y), style.Left(0), style.Right(0), style.Height(1.5), style.Background(style.Palette.Danger), style.ZIndex(4)).PassThrough(true)
			// TODO(mygo 1.0): .Top(y - 3.25) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Key("now-dot").Style(style.Position(style.Absolute), style.Top(y-3.25), style.Left(-4), style.Radius(4), style.Background(style.Palette.Danger), style.ZIndex(4)).Style(style.Width(8), style.Height(8)).PassThrough(true)
		}
	})
	// A press on the blank chooses a span; let go, a task is written there.
	_, by, _ := blank.PointerPosition()
	m := minuteAt(by)
	p := a.tasks.pick
	switch pressed := blank.Pressed(); {
	case pressed && p == nil:
		a.tasks.pick = &hourPick{day: d, from: m, to: m, onBlock: onBlock || a.tasks.stretch != nil}
	case pressed && sameDay(p.day, d):
		p.to = m
	case !pressed && p != nil && sameDay(p.day, d):
		a.tasks.pick = nil
		if !p.onBlock {
			a.hourDraftAt(d, *p)
		}
	case p == nil && blank.Clicked() && !onBlock: // a click, pressed and let go at once
		a.hourDraftAt(d, hourPick{day: d, from: m, to: m})
	}
}

// hourDraftAt opens the line to write a task in where p chose.
func (a *app) hourDraftAt(d time.Time, p hourPick) {
	from, to := pickSpan(p)
	a.later(func() { a.tasks.draft, a.tasks.sel = &hourDraft{day: d, from: from, to: to}, "" })
}

// hourShade is a span of a day's hours shown as chosen: where a task will
// be written, or go.
func (a *app) hourShade(from, to int, label string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(float32((to-from)*hourHeight)/60 - 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Key("shade").Style(style.Position(style.Absolute), style.Top(float32(from*hourHeight)/60+1), style.Height(float32((to-from)*hourHeight)/60-2), style.Left(2), style.Right(2), style.Padding(3, 6), style.Radius(radiusSmall), style.Background(style.Palette.
		Accent.Alpha(0.14)), style.ZIndex(3)).PassThrough(true).Children(func() {
		// TODO(mygo 1.0): .TextColor(t.Accent.MixOklab(t.Text, 0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(textCaption), style.FontWeight(600), style.TextColor(t.Accent.MixOklab(t.Text, 0.25)), style.FontFeatures("tnum"), style.NoWrap(true))
	})
}

// hourDraftInput is the line a task is written in where it was chosen:
// kept as it is written (记下) or when it is left with words in it; let go
// by Escape or left blank.
func (a *app) hourDraftInput(dr *hourDraft) {
	c := ui.Current()
	// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep dr.text in a *ui.Signal and pass it
	in := ui.TextInputBase(&dr.text).Placeholder("写下要做的事").Key("draft-text").Label("新任务").AutoFocus().
		Style(style.FontSize(textSmall), style.Width(style.Fill), style.Padding(3, 4), style.Radius(radiusSmall), style.Background(style.Palette.Background))
	keep := func() {
		text := strings.TrimSpace(dr.text)
		a.tasks.draft = nil
		if text == "" {
			return
		}
		day := dr.day
		at, till := "", ""
		if dr.from >= 0 {
			at, till = clockText(dr.from), clockText(dr.to)
			if dr.to >= 24*60 {
				till = "23:59"
			}
		}
		a.later(func() { a.addTaskAt(text, &day, at, till) })
	}
	// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
	// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
	switch {
	case in.Focused() && c.Shortcut(0, ui.KeyEscape):
		a.tasks.draft = nil
	case in.Submitted():
		keep()
	case in.Focused():
		dr.focused = true
	case dr.focused: // left
		keep()
	}
}

// weekBlock is a timed task on its hours: on its map's pastel, its title
// and, with room, its time; a click shows it, dragged it goes to another
// hour, and its foot drawn is when it ends. One that comes again is faint,
// its title after ↻. It tells whether the pointer is on it.
func (a *app) weekBlock(w weekTask, d time.Time) bool {
	c := ui.Current()
	t := c.Theme()
	it := w.it
	to := float32(w.to)
	if s := a.tasks.stretch; s != nil && s.key == it.key() && !w.ghost {
		to = s.to
	}
	top := float32(w.from*hourHeight) / 60
	height := (to-float32(w.from))*hourHeight/60 - 2
	key := "block:" + it.key()
	if w.ghost {
		key = "again:" + it.key() + d.Format("0102")
	}
	left, width := 100*float32(w.lane)/float32(w.lanes), 100/float32(w.lanes)
	_, ink := tinted(t, a.mapColor(it.path))
	// Its pastel laid on the page's white, whole: the hours' lines are not
	// to be seen through it.
	strength := float32(0.14) // tinted's
	if t.Dark {
		strength = 0.22
	}
	bg := t.Background.MixOklab(a.mapColor(it.path), strength)
	// TODO(mygo 1.0): .Top(top + 1) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .LeftPercent(left) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.LeftPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .WidthPercent(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(a.mapColor(it.path)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.Column().Key(key).Style(style.Position(style.Absolute), style.Top(top+1), style.Height(height), style.Left(style.Percent(left)), style.Width(style.Percent(width)), style.Padding(3, 6), style.Radius(radiusSmall), style.Overflow(style.Clip), style.Cursor(style.CursorPointer), style.Background(bg), style.ZIndex(1), style.BorderColor(a.mapColor(it.path)), style.BorderWidth(0, 0, 0, 3))
	hoverLook(b)
	span := it.node.Task.Span()
	if s := a.tasks.stretch; s != nil && s.key == it.key() && !w.ghost {
		span = strings.TrimPrefix(it.node.Task.Time, "0") + "–" + strings.TrimPrefix(clockText(stretchTo(s.to, w.from)), "0")
	}
	b.Tooltip(it.mapName + " · " + it.node.Title + "  " + span)
	if w.ghost {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(bg.Alpha(0.35))).Style(style.BorderColor(a.mapColor(it.path).Alpha(0.4))).Label("到时再做 " + it.node.Title)
	} else {
		b.Label("任务 " + it.node.Title).Drag(taskDrag{it.path, it.node.ID})
		b.ContextMenu(func(m *ui.Menu) { a.taskMenu(m, it) })
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if a.tasks.sel == it.key() && !w.ghost {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(bg.MixOklab(ink, 0.12)))
	} else {
		b.Style(style.Hover(style.Background(bg.MixOklab(ink, 0.06))))
	}
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	switch {
	case b.DoubleClicked() && !w.ghost:
		a.later(func() { a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
	case b.Clicked():
		a.later(func() { a.showTask(it) })
	}
	title := it.node.Title
	if w.ghost {
		title = "↻ " + title
	}
	b.Children(func() {
		roomy := height >= 34
		ui.Row().Style(style.Gap(5), style.Align(style.Center)).PassThrough(true).Children(func() {
			// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			txt := ui.Text(title).Style(style.FontSize(textCaption), style.FontWeight(600), style.TextColor(ink), style.SingleLine(true), style.Shrink(1), style.MinWidth(0)).PassThrough(true)
			if it.done() || w.ghost {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				txt.Style(style.TextColor(ink.Alpha(0.6)))
			}
			if it.done() {
				// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
				txt.Style(style.Strikethrough(true))
			}
			if !roomy {
				// TODO(mygo 1.0): .TextColor(ink.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(span).Style(style.FontSize(textCaption), style.TextColor(ink.Alpha(0.7)), style.FontFeatures("tnum"), style.NoWrap(true), style.NoShrink(true)).PassThrough(true)
			}
		})
		if roomy {
			// TODO(mygo 1.0): .TextColor(ink.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(span).Style(style.FontSize(textCaption), style.TextColor(ink.Alpha(0.7)), style.FontFeatures("tnum"), style.SingleLine(true)).PassThrough(true)
		}
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	on := b.Hovered() || b.Pressed()
	if w.ghost || it.node.Task.Time == "" {
		return on
	}
	// Its foot, drawn: when it ends, by the quarter hour.
	// TODO(mygo 1.0): .Top(top + height - 4) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .LeftPercent(left) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.LeftPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .WidthPercent(width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	foot := ui.Box().Key("foot:"+it.key()).Style(style.Position(style.Absolute), style.Top(top+height-4), style.Height(8), style.Left(style.Percent(left)), style.Width(style.Percent(width)), style.Cursor(style.CursorResizeNS), style.ZIndex(2)).Label("调整结束时间 " + it.node.Title).Tooltip("调整结束时间")
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if _, dy, ok := foot.Dragged(); ok {
		if a.tasks.stretch == nil || a.tasks.stretch.key != it.key() {
			a.tasks.stretch = &hourStretch{key: it.key(), to: float32(w.to)}
		}
		a.tasks.stretch.to += dy * 60 / hourHeight
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if s := a.tasks.stretch; s != nil && s.key == it.key() && !foot.Pressed() {
		a.tasks.stretch = nil
		end := stretchTo(s.to, w.from)
		if end != clockMinutes(it.node.Task.EndTime) {
			was := whenOf(it.node.Task)
			a.later(func() {
				till := clockText(min(end, 24*60-1))
				if !a.editTask(it, "改结束时间", func(n *model.Node) { n.Task.EndTime = till }) {
					return
				}
				// Said, with the way back, as a move on the hours is.
				span := strings.TrimPrefix(was.at, "0") + "–" + strings.TrimPrefix(till, "0")
				a.tellUndo("已改到 "+span+"：「"+it.node.Title+"」", func() {
					a.editTask(it, "撤销改结束时间", func(n *model.Node) { was.put(n.Task) })
				})
			})
		}
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	return on || foot.Hovered() || foot.Pressed()
}

// stretchTo is where a block's end drawn to to rests: on the quarter
// hour, a quarter after its beginning at least, and in its day.
func stretchTo(to float32, from int) int {
	end := int(math.Round(float64(to)/stretchStep)) * stretchStep
	return min(max(end, from+stretchStep), 24*60)
}

// lanes places the timed tasks of a day side by side where they meet:
// each in the first lane free at its beginning, and those that meet,
// directly or through others, sharing the column in as many lanes as
// the most of them at once.
func lanes(ws []weekTask) []weekTask {
	slices.SortStableFunc(ws, func(x, y weekTask) int {
		if x.from != y.from {
			return x.from - y.from
		}
		return y.to - x.to
	})
	for i := 0; i < len(ws); {
		// A group: those that meet one another, through others too.
		end, j := ws[i].to, i+1
		for j < len(ws) && ws[j].from < end {
			end = max(end, ws[j].to)
			j++
		}
		var free []int // the minute each lane is free from
		for k := i; k < j; k++ {
			lane := slices.IndexFunc(free, func(f int) bool { return f <= ws[k].from })
			if lane < 0 {
				lane = len(free)
				free = append(free, 0)
			}
			free[lane] = ws[k].to
			ws[k].lane = lane
		}
		for k := i; k < j; k++ {
			ws[k].lanes = len(free)
		}
		i = j
	}
	return ws
}

// Where a task dropped on a day goes, when not at a minute of it.
const (
	dropWholeDay = -1 // of the whole day: its time goes
	dropDayAlone = -2 // to the day, its time of day kept: the lists' groups, the month's cells
)

// dropTaskAt makes el take tasks dropped on it, which go to the day: at
// the minute at, of the whole day (dropWholeDay), or the day alone
// changed (dropDayAlone); each said with the way back. It is the one way a
// task is dropped on a day, of the lists, the month and the hours (the
// first two had a copy of it).
func (a *app) dropTaskAt(el ui.Element, day time.Time, at int) {
	t := a.theme()
	// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
	if _, over := ui.DragOver[taskDrag](el); over {
		el.Style(style.Background(t.Accent.Alpha(0.12)))
	}
	// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
	if d, ok := ui.Drop[taskDrag](el); ok {
		a.moveTaskWhen(d, day, at)
	}
}

// moveTaskWhen puts the task dragged on the day: at the minute at,
// keeping how long it takes, of the whole day or the day alone changed
// (dropWholeDay, dropDayAlone); with the way back.
func (a *app) moveTaskWhen(d taskDrag, day time.Time, at int) {
	it, ok := a.dragged(d)
	if !ok {
		return
	}
	if at == dropDayAlone {
		a.later(func() { a.moveTaskDay(it, &day) })
		return
	}
	was := whenOf(it.node.Task) // the move takes its start off when that is after the new day
	a.later(func() {
		ok := a.editTask(it, "改任务时间", func(n *model.Node) {
			if n.Task == nil {
				n.SetStatus(model.StatusTodo, a.now())
			}
			day := day
			n.Task.Due = &day
			if n.Task.Start != nil && n.Task.Start.After(day) {
				n.Task.Start = nil
			}
			if at < 0 { // of the whole day: it reminds no more at the hour it had
				setTaskTime(n.Task, "", "")
				return
			}
			long := 0
			if n.Task.Time != "" && n.Task.EndTime != "" {
				long = clockMinutes(n.Task.EndTime) - clockMinutes(n.Task.Time)
			}
			until := ""
			if long > 0 && at+long < 24*60 {
				until = clockText(at + long)
			}
			setTaskTime(n.Task, clockText(at), until)
		})
		if !ok {
			return
		}
		when := fmt.Sprintf("%d月%d日", day.Month(), day.Day())
		if at >= 0 {
			when += " " + strings.TrimPrefix(clockText(at), "0")
		} else {
			when += " 全天"
		}
		a.tellUndo("已移到 "+when+"：「"+it.node.Title+"」", func() {
			a.editTask(it, "撤销移动", func(n *model.Node) { was.put(n.Task) })
		})
	})
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
