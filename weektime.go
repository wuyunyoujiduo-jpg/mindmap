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
	defer wrote(inLib | inMemo)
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
	defer wrote(inTasks)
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
		a.weekScrolls().ScrollTo(0, max(float32(first/60*hourHeight)-12, 0)) // its name in sight
	}
	if !now.Before(start) && now.Before(end) { // now's line goes on with the minutes
		wake(c, time.Minute-time.Duration(now.Second())*time.Second)
	}
	// Leaving the hours, what was being written is let go.
	if d := a.tasks.draft; d != nil && (d.day.Before(start) || !d.day.Before(end)) {
		a.tasks.draft = nil
	}
	if p := a.tasks.pick; p != nil && (p.day.Before(start) || !p.day.Before(end)) {
		a.tasks.pick = nil
	}
	week := ui.Column().Key("week").Style(style.Grow(1), style.MinHeight(0)).Style(style.Margin(10, 28, 0))
	if narrowLayout {
		week.Style(style.Margin(0, 8, 0)) // a phone's strip over it says the day (phoneWeek)
	}
	week.Children(func() {
		if !narrowLayout {
			a.weekHead(days, now)
		}
		a.weekAllDay(days, allDay)
		ui.ScrollView().TrackScroll(a.weekScrolls()).Key("week-hours").Style(style.Grow(1), style.MinHeight(0)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(24*hourHeight)).Children(func() {
				a.weekHours(days, now)
				for i, d := range days {
					a.weekDay(i, d, timed[i], now)
				}
			})
		})
	})
}

// weekScrolls is where the week's hours are scrolled to.
func (a *app) weekScrolls() *ui.ScrollState {
	defer wrote(inTasks)
	if a.tasks.weekScroll == nil {
		a.tasks.weekScroll = ui.NewScrollState()
	}
	return a.tasks.weekScroll
}

// weekHead names the days: the weekday, small, over the date and its day
// of the Chinese calendar; today's in the accent. A double click on a day
// of the week shows it alone.
func (a *app) weekHead(days []time.Time, now time.Time) {
	c := ui.Current()
	t := themeNow(c)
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
			col := ui.Column().Key(fmt.Sprint("week-day:", i)).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(4), style.BorderColor(style.Palette.
				Border.Alpha(0.55)), style.BorderWidth(0, 0, 0, 1)).Style(style.Padding(6, 10, 10))

			if rest {
				col.Style(style.Background(restFill(t)))
			}
			if len(days) > 1 {
				col.Style(style.Cursor(style.CursorPointer)).Tooltip("只看这一天")
				day := d
				onDouble(col, func() { defer wrote(inTasks); a.tasks.day, a.tasks.view = day, tasksDay })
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
	t := themeNow(c)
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
	t := themeNow(c)
	chipTight = a.daysTight(len(days), hourGutter)
	defer func() { chipTight = false }()
	ui.Row().Key("week-allday").Style(style.Width(style.Fill), style.NoShrink(true), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Row().Style(style.Width(hourGutter), style.NoShrink(true), style.Padding(9, 8, 0, 0), style.Justify(style.End), style.Align(style.Start)).Children(func() {
			ui.Text("全天").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true))
		})
		for i, d := range days {
			col := ui.Column().Key(fmt.Sprint("allday:", i)).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(34), style.Padding(4), style.Gap(3), style.BorderColor(style.Palette.
				Border.Alpha(0.55)), style.Background(style.Palette.
				Text.Alpha(0)), style.BorderWidth(0, 0, 0, 1)).Style(easeLook)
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
							a.later(func() { defer wrote(inTasks); a.tasks.day, a.tasks.view = day, tasksDay })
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
				blank := ui.Box().Key("allday-blank").Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(22), style.Radius(radiusSmall), style.Cursor(style.CursorPointer), style.Background(style.Palette.
					Text.Alpha(0))).Label(fmt.Sprintf("新建全天任务 %d月%d日", d.Month(), d.Day())).
					Tooltip("新建这天的全天任务")
				hoverLook(blank)
				blank.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.04))))
				blank.OnClick(func() {
					day := d
					a.later(func() { defer wrote(inTasks); a.tasks.draft = &hourDraft{day: day, from: -1, to: -1} })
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
	t := themeNow(c)
	col := ui.Box().Key(fmt.Sprint("hours:", i)).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(style.Fill), style.BorderColor(style.Palette.
		Border.Alpha(0.55)), style.BorderWidth(0, 0, 0, 1))
	isToday := sameDay(d, now)
	dayGround(col, t, d, now)
	// Nothing is made anew while the pointer is held (bridge.go): where a
	// task dragged would go, and the span a press chooses, are shaded by
	// signals of their own. dropAt is the minute it would go at, -1 none.
	dropAt, dropLong := ui.NewSignal(-1), ui.NewSignal(slotMinutes)
	local := func(at ui.Point) float32 { // a point of the window, down the column
		_, y0 := col.LocalToWindow(0, 0)
		return at.Y - y0
	}
	col.OnDragOver(func(dd taskDrag, over bool) {
		if !over {
			dropAt.Set(-1)
			return
		}
		long := slotMinutes
		if it, ok := a.dragged(dd); ok && it.node.Task.Time != "" && it.node.Task.EndTime != "" {
			long = max(clockMinutes(it.node.Task.EndTime)-clockMinutes(it.node.Task.Time), stretchStep)
		}
		dropLong.Set(long)
	})
	col.OnDragMove(func(dd taskDrag, at ui.Point) {
		dropAt.Set(minuteAt(local(at)) / slotMinutes * slotMinutes)
	})
	col.OnDrop(func(dd taskDrag, at ui.Point) {
		dropAt.Set(-1)
		a.moveTaskWhen(dd, d, minuteAt(local(at))/slotMinutes*slotMinutes)
		touch()
	})
	pick := ui.NewSignal[*hourPick](nil)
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
			a.weekBlock(w, d)
		}
		// Where a press is choosing, or a task dragged would go.
		a.hourShade("pick", func() (int, int, string) {
			p := pick.Get()
			if p == nil {
				return -1, -1, ""
			}
			from, to := pickSpan(*p)
			return from, to, clockText(from) + "–" + clockText(to)
		})
		a.hourShade("drop", func() (int, int, string) {
			from := dropAt.Get()
			if from < 0 {
				return -1, -1, ""
			}
			return from, min(from+dropLong.Get(), 24*60), "移到 " + strings.TrimPrefix(clockText(from), "0")
		})
		if dr := a.tasks.draft; dr != nil && dr.from >= 0 && sameDay(dr.day, d) {
			ui.Box().Key("draft").Style(style.Position(style.Absolute), style.Top(float32(dr.from*hourHeight)/60+1), style.Height(max(float32((dr.to-dr.from)*hourHeight)/60-2, 30)), style.Left(2), style.Right(2), style.Padding(3, 4), style.Radius(radiusSmall), style.Background(style.Palette.
				Background), style.BorderWidth(1), style.BorderColor(style.Palette.
				Accent.Alpha(0.6)), style.ZIndex(5)).Children(func() {
				ui.Text(strings.TrimPrefix(clockText(dr.from), "0")+"–"+strings.TrimPrefix(clockText(dr.to), "0")).
					Style(style.FontSize(textCaption), style.TextColor(style.Palette.Accent), style.FontFeatures("tnum"), style.Padding(0, 4))
				a.hourDraftInput(dr)
			})
		}
		if isToday {
			y := float32((now.Hour()*60+now.Minute())*hourHeight) / 60
			ui.Box().Key("now-line").Style(style.Position(style.Absolute), style.Top(y), style.Left(0), style.Right(0), style.Height(1.5), style.Background(style.Palette.Danger), style.ZIndex(4)).PassThrough(true)
			ui.Box().Key("now-dot").Style(style.Position(style.Absolute), style.Top(y-3.25), style.Left(-4), style.Radius(4), style.Background(style.Palette.Danger), style.ZIndex(4)).Style(style.Width(8), style.Height(8)).PassThrough(true)
		}
	})
	// A press on the blank chooses a span; let go, a task is written there
	// (a click, pressed and let go at once, the hour from it).
	onPointer(blank, func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		m := minuteAt(ev.Y)
		switch ev.Kind {
		case ui.PointerPress:
			pick.Set(&hourPick{day: d, from: m, to: m})
		case ui.PointerMove:
			if p := pick.Peek(); p != nil {
				pick.Set(&hourPick{day: d, from: p.from, to: m})
			}
		case ui.PointerRelease:
			if p := pick.Peek(); p != nil {
				pick.Set(nil)
				a.hourDraftAt(d, *p)
				touch()
			}
		case ui.PointerCancel:
			pick.Set(nil)
		}
	})
}

// hourDraftAt opens the line to write a task in where p chose.
func (a *app) hourDraftAt(d time.Time, p hourPick) {
	from, to := pickSpan(p)
	a.later(func() { defer wrote(inTasks); a.tasks.draft, a.tasks.sel = &hourDraft{day: d, from: from, to: to}, "" })
}

// hourShade is a span of a day's hours shown as chosen: where a task will
// be written, or go. span gives it as it changes under the pointer, and
// from -1 while there is none.
func (a *app) hourShade(key string, span func() (from, to int, label string)) {
	c := ui.Current()
	t := themeNow(c)
	ui.Box().Key("shade:"+key).Style(style.Position(style.Absolute),
		style.Top(func() float32 { from, _, _ := span(); return float32(from*hourHeight)/60 + 1 }),
		style.Height(func() float32 { from, to, _ := span(); return max(float32((to-from)*hourHeight)/60-2, 0) }),
		style.Left(2), style.Right(2), style.Padding(3, 6), style.Radius(radiusSmall), style.Background(style.Palette.
			Accent.Alpha(0.14)), style.ZIndex(3)).Hidden(func() bool { from, _, _ := span(); return from < 0 }).PassThrough(true).Children(func() {
		ui.Text(func() string { _, _, label := span(); return label }).Style(style.FontSize(textCaption), style.FontWeight(600), style.TextColor(t.Accent.MixOklab(t.Text, 0.25)), style.FontFeatures("tnum"), style.NoWrap(true))
	})
}

// hourDraftInput is the line a task is written in where it was chosen:
// kept as it is written (记下) or when it is left with words in it; let go
// by Escape or left blank.
func (a *app) hourDraftInput(dr *hourDraft) {
	defer wrote(inLib | inTasks)
	in := textInputBase(&dr.text).Placeholder("写下要做的事").Key("draft-text").Label("新任务").AutoFocus().
		Style(style.FontSize(textSmall), style.Width(style.Fill), style.Padding(3, 4), style.Radius(radiusSmall), style.Background(style.Palette.Background))
	keep := func() {
		defer wrote(inTasks)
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
	fieldEnds(in, func() { defer wrote(inTasks); a.tasks.draft = nil }, keep, nil)
	switch {
	case fieldFocused(&dr.text):
		dr.focused = true
	case dr.focused: // left
		keep()
	}
}

// weekBlock is a timed task on its hours: on its map's pastel, its title
// and, with room, its time; a click shows it, dragged it goes to another
// hour, and its foot drawn is when it ends. One that comes again is faint,
// its title after ↻.
func (a *app) weekBlock(w weekTask, d time.Time) {
	defer wrote(inMap | inLib | inTasks)
	c := ui.Current()
	t := themeNow(c)
	it := w.it
	to := float32(w.to)
	if s := a.tasks.stretch; s != nil && s.key == it.key() && !w.ghost {
		to = s.to
	}
	top := float32(w.from*hourHeight) / 60
	height := (to-float32(w.from))*hourHeight/60 - 2
	// Its foot drawn, it grows by minutes (grow) as the pointer moves:
	// nothing is made anew while the pointer is held (bridge.go).
	grow := ui.NewSignal(float32(0))
	tall := func() float32 { return max(height+grow.Get()*hourHeight/60, 10) }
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
	b := ui.Column().Key(key).Style(style.Position(style.Absolute), style.Top(top+1), style.Height(tall), style.Left(style.Percent(left)), style.Width(style.Percent(width)), style.Padding(3, 6), style.Radius(radiusSmall), style.Overflow(style.Clip), style.Cursor(style.CursorPointer), style.Background(bg), style.ZIndex(1), style.BorderColor(a.mapColor(it.path)), style.BorderWidth(0, 0, 0, 3))
	hoverLook(b)
	span := it.node.Task.Span()
	spanNow := func() string { // as its foot is drawn
		if g := grow.Get(); g != 0 {
			return strings.TrimPrefix(it.node.Task.Time, "0") + "–" + strings.TrimPrefix(clockText(stretchTo(to+g, w.from)), "0")
		}
		return span
	}
	b.Tooltip(it.mapName + " · " + it.node.Title + "  " + span)
	if w.ghost {
		b.Style(style.Background(bg.Alpha(0.35))).Style(style.BorderColor(a.mapColor(it.path).Alpha(0.4))).Label("到时再做 " + it.node.Title)
	} else {
		b.Label("任务 " + it.node.Title).Drag(taskDrag{it.path, it.node.ID})
		contextMenu(b, func(m *ui.Menu) { a.taskMenu(m, it) })
	}
	if a.tasks.sel == it.key() && !w.ghost {
		b.Style(style.Background(bg.MixOklab(ink, 0.12)))
	} else {
		b.Style(style.Hover(style.Background(bg.MixOklab(ink, 0.06))))
	}
	if !w.ghost {
		onDouble(b, func() { defer wrote(inPlace); a.libOpen = false; a.goToNode(it.path, it.sheet, it.node.ID) })
	}
	b.OnClick(func() {
		a.showTask(it)
		touch()
	})
	title := it.node.Title
	if w.ghost {
		title = "↻ " + title
	}
	b.Children(func() {
		roomy := height >= 34
		ui.Row().Style(style.Gap(5), style.Align(style.Center)).PassThrough(true).Children(func() {
			txt := ui.Text(title).Style(style.FontSize(textCaption), style.FontWeight(600), style.TextColor(ink), style.SingleLine(true), style.Shrink(1), style.MinWidth(0)).PassThrough(true)
			if it.done() || w.ghost {
				txt.Style(style.TextColor(ink.Alpha(0.6)))
			}
			if it.done() {
				txt.Style(style.Strikethrough(true))
			}
			if !roomy {
				ui.Text(spanNow).Style(style.FontSize(textCaption), style.TextColor(ink.Alpha(0.7)), style.FontFeatures("tnum"), style.NoWrap(true), style.NoShrink(true)).PassThrough(true)
			}
		})
		if roomy {
			ui.Text(spanNow).Style(style.FontSize(textCaption), style.TextColor(ink.Alpha(0.7)), style.FontFeatures("tnum"), style.SingleLine(true)).PassThrough(true)
		}
	})
	if w.ghost || it.node.Task.Time == "" {
		return
	}
	// Its foot, drawn: when it ends, by the quarter hour. Let go, the end
	// drawn to is a stretch, which the view made anew keeps.
	foot := ui.Box().Key("foot:"+it.key()).Style(style.Position(style.Absolute), style.Top(func() float32 { return top + tall() - 2 }), style.Height(8), style.Left(style.Percent(left)), style.Width(style.Percent(width)), style.Cursor(style.CursorResizeNS), style.ZIndex(2)).Label("调整结束时间 " + it.node.Title).Tooltip("调整结束时间")
	var startY float32
	onPointer(foot, func(ev ui.PointerEvent) {
		defer wrote(inTasks)
		switch ev.Kind {
		case ui.PointerPress:
			startY = ev.Window.Y
		case ui.PointerMove:
			grow.Set((ev.Window.Y - startY) * 60 / hourHeight)
		case ui.PointerRelease:
			a.tasks.stretch = &hourStretch{key: it.key(), to: to + grow.Peek()}
			grow.Set(0)
			touch()
		case ui.PointerCancel:
			grow.Set(0)
		}
	})
	if s := a.tasks.stretch; s != nil && s.key == it.key() {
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
	overLook[taskDrag](el, nil, style.Background(t.Accent.Alpha(0.12)))
	onDrop(el, func(d taskDrag, _ ui.Point) { a.moveTaskWhen(d, day, at) })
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
