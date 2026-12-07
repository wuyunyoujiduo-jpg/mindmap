package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The small calendar a day is chosen in (a task's day, when a repeat
// ends) is the app's own, as the calendars of 今天 are: the system's
// (MyGo's DateInput) knows nothing of the days of rest. It goes by their
// two rules: a day of rest on its ground with its figure in the muted
// ink (restDay, restFill), and a mark for what is not as the week has
// it, 休 on a day the notice gives off and 班 on a weekend day worked; its
// weeks begin as the settings say.

// datePick is a date field's calendar: open or not, and the day the keys
// are on.
type datePick struct {
	open   bool
	cursor time.Time
}

const (
	pickCellW = 36
	pickCellH = 32
)

// dateField is a day to change: a key that says it, and under it, opened,
// the month to choose another in. It reports whether one was chosen, and
// then *d is that day, with the time of day it had.
func (a *app) dateField(key, label string, d *time.Time) bool {
	c := ui.Current()
	t := c.Theme()
	text := fmt.Sprintf("%d月%d日 %s", d.Month(), d.Day(), weekdays[d.Weekday()])
	if d.Year() != a.now().Year() {
		text = fmt.Sprintf("%d年%s", d.Year(), text)
	}
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	b := ui.Row().Key(key).Style(style.Height(28), style.Padding(0, 9, 0, 10), style.Gap(8), style.Radius(radiusSmall), style.Align(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer)).Transition(easeLook).Focusable().Label(label).Tooltip("换一天")
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	st := ui.Local(b, "pick", func() datePick { return datePick{} })
	fieldFace(b, t)
	if st.open {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		b.Style(style.BorderColor(style.Palette.Accent.Alpha(0.6)))
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	if b.Clicked() || !st.open && (b.Shortcut(0, ui.KeyEnter) || b.Shortcut(0, ui.KeySpace)) {
		st.open = !st.open
		st.cursor = *d
	}
	b.Children(func() {
		ui.Text(text).Style(style.FontSize(textSmall), style.FontFeatures("tnum"), style.NoWrap(true)).PassThrough(true)
		ui.Box().Style(style.Width(14), style.Height(14)).Style(style.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { // a calendar's page
			p.Border(ui.Rect{X: r.X + 1, Y: r.Y + 2, W: r.W - 2, H: r.H - 3}, style.Palette.TextMuted, 1.2, 2)
			p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 5, W: r.W - 2, H: 1.2}, style.Palette.TextMuted, 0)
		})
	})
	changed := false
	// TODO(mygo 1.0): ui.PopoverBase takes a signal in 1.0, not a pointer: keep st.open in a *ui.Signal and pass it
	ui.PopoverBase(b, &st.open, func(panel ui.Element) {
		lifted(panel.Style(style.Padding(10)).Style(style.Radius(radiusCard)).Style(style.Background(cardColor(t))), t).Children(func() {
			if day, ok := a.monthPick(*d, &st.cursor); ok {
				h, m, s := d.Clock()
				*d = time.Date(day.Year(), day.Month(), day.Day(), h, m, s, d.Nanosecond(), d.Location())
				st.open, changed = false, true
			}
		})
	}).Key(key + ":calendar")

	return changed
}

// monthPick is the month of *cursor to choose a day in, chosen being the
// day that is: a click chooses, as Enter does of the day the arrows are
// on; the keys at its head, Page Up and Page Down turn the months.
func (a *app) monthPick(chosen time.Time, cursor *time.Time) (day time.Time, ok bool) {
	c := ui.Current()
	t := c.Theme()
	cur := *cursor
	now := a.now()
	month := time.Date(cur.Year(), cur.Month(), 1, 0, 0, 0, 0, cur.Location())
	turn := func(by int) {
		// The same day of the month turned to, or its last.
		last := time.Date(cur.Year(), cur.Month()+time.Month(by)+1, 0, 0, 0, 0, 0, cur.Location())
		*cursor = time.Date(last.Year(), last.Month(), min(cur.Day(), last.Day()), 0, 0, 0, 0, cur.Location())
	}
	grid := ui.Column().Key("month-pick").Style(style.Gap(2), style.NoShrink(true)).Focusable().AutoFocus().Label(fmt.Sprintf("%d年%d月", month.Year(), month.Month()))
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	switch {
	case grid.Shortcut(0, ui.KeyLeft):
		*cursor = cur.AddDate(0, 0, -1)
	case grid.Shortcut(0, ui.KeyRight):
		*cursor = cur.AddDate(0, 0, 1)
	case grid.Shortcut(0, ui.KeyUp):
		*cursor = cur.AddDate(0, 0, -7)
	case grid.Shortcut(0, ui.KeyDown):
		*cursor = cur.AddDate(0, 0, 7)
	case grid.Shortcut(0, ui.KeyPageUp):
		turn(-1)
	case grid.Shortcut(0, ui.KeyPageDown):
		turn(1)
	case grid.Shortcut(0, ui.KeyEnter), grid.Shortcut(0, ui.KeySpace):
		day, ok = cur, true
	}
	grid.Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Padding(0, 2, 4, 8)).Children(func() {
			ui.Textf("%d年%d月", month.Year(), month.Month()).Style(style.FontSize(textBody), style.FontWeight(700), style.FontFeatures("tnum"), style.Grow(1))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if !sameDay(cur, now) {
				// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				back := ui.Box().Key("pick-today").Style(style.Height(24), style.Padding(0, 8), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.NoShrink(true), style.Background(style.Palette.
					Accent.Alpha(0))).Label("回到今天")
				hoverLook(back)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				back.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.09))))
				// TODO(mygo 1.0): this handler changes *cursor, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				back.OnClick(func() {
					*cursor = today(now)
				})
				back.Children(func() {
					ui.Text("今天").Style(style.FontSize(textCaption), style.FontWeight(700), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
				})
			}
			iconButton(iconBack, "上个月", "上个月", 26, true).OnClick(func() {
				turn(-1)
			})
			iconButton(iconForward, "下个月", "下个月", 26, true).OnClick(func() {
				turn(1)
			})
		})
		start := a.weekOf(month)
		ui.Row().Children(func() {
			for i := range 7 {
				// Saturday and Sunday named faintly, as the month's are.
				wd, ink := start.AddDate(0, 0, i).Weekday(), style.Palette.TextMuted
				if wd == time.Saturday || wd == time.Sunday {
					ink = faint(t)
				}
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Text(weekdays[wd][len("周"):]).Style(style.Width(pickCellW), style.TextAlign(style.Center), style.FontSize(textCaption), style.TextColor(ink)).Style(style.Padding(0, 0, 4))
			}
		})
		for w := range 6 {
			ui.Row().Key(fmt.Sprint("pick-week:", w)).Children(func() {
				for i := range 7 {
					d := start.AddDate(0, 0, w*7+i)
					if a.pickDay(d, d.Month() == month.Month(), sameDay(d, chosen), sameDay(d, cur), sameDay(d, now)) {
						day, ok = d, true
					}
				}
			})
		}
	})
	return day, ok
}

// pickDay is a day of the small calendar: its figure, on the ground of
// rest if it is a day of rest, and at its corner 休 or 班 where the
// notice names it. The day chosen is on the accent, today's figure in it.
func (a *app) pickDay(d time.Time, in, chosen, atCursor, isToday bool) bool {
	c := ui.Current()
	t := c.Theme()
	rest := restDay(d)
	h, named := holidayOn(d)
	says := fmt.Sprintf("%d月%d日 %s", d.Month(), d.Day(), weekdays[d.Weekday()])
	mark, markInk := "", style.Palette.Success
	if named {
		mark, says = "休", says+" "+h.Name+"假期"
		if !h.Off {
			mark, markInk, says = "班", style.Palette.Danger, fmt.Sprintf("%d月%d日 %s %s调休，上班", d.Month(), d.Day(), weekdays[d.Weekday()], h.Name)
		}
	}
	// A cell is a little apart from the next, so that the grounds of the
	// days of rest read as days and the day chosen as one of them.
	cell := ui.Box().Key(d.Format("pick:2006-01-02")).Style(style.Width(pickCellW), style.Height(pickCellH)).Style(style.Padding(1), style.Cursor(style.CursorPointer)).Label(says).Tooltip(says)
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	clicked := cell.Clicked()
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hovered := cell.Hovered()
	cell.Children(func() {
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		face := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Transition(easeLook)
		ink := style.Palette.Text
		switch {
		case !in:
			ink = faint(t)
		case rest:
			ink = style.Palette.TextMuted
		}
		switch {
		case chosen:
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			face.Style(style.Background(style.Palette.Accent))
			ink, markInk = style.Palette.AccentText, style.Palette.AccentText
		case hovered || atCursor:
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			face.Style(style.Background(style.Palette.Text.Alpha(0.09)))
		case rest:
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			face.Style(style.Background(restFill(t)))
		}
		if isToday && !chosen {
			ink = style.Palette.Accent
		}
		face.Children(func() {
			num := ui.Text(fmt.Sprint(d.Day())).Style(style.FontSize(textSmall), style.FontFeatures("tnum"), style.TextColor(ink))
			if isToday || chosen {
				// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
				num.Style(style.FontWeight(700))
			}
			if mark != "" {
				ui.Text(mark).Style(style.Position(style.Absolute), style.Top(1), style.Right(2), style.FontSize(9), style.FontWeight(700), style.TextColor(markInk))
			}
		})
	})
	return clicked
}
