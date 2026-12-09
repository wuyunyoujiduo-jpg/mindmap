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

// datePick is a date field's calendar: open or not, the day the keys
// are on, and the day chosen in it, given to the field the next time the
// view is made (dateField).
type datePick struct {
	open   bool
	cursor time.Time
	picked *time.Time
}

// datePicks are the date fields' calendars, by the fields' keys.
var datePicks = map[string]*datePick{}

const (
	pickCellW = 36
	pickCellH = 32
)

// dateField is a day to change: a key that says it, and under it, opened,
// the month to choose another in. It reports whether one was chosen, and
// then *d is that day, with the time of day it had.
func (a *app) dateField(key, label string, d *time.Time) bool {
	defer wrote(inLib | inViews)
	defer wroteAt(d)
	c := ui.Current()
	t := themeNow(c)
	text := fmt.Sprintf("%d月%d日 %s", d.Month(), d.Day(), weekdays[d.Weekday()])
	if d.Year() != a.now().Year() {
		text = fmt.Sprintf("%d年%s", d.Year(), text)
	}
	b := ui.Row().Key(key).Style(style.Height(28), style.Padding(0, 9, 0, 10), style.Gap(8), style.Radius(radiusSmall), style.Align(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer)).Style(easeLook).Focusable().Label(label).Tooltip("换一天")
	st := datePicks[key]
	if st == nil {
		st = &datePick{}
		datePicks[key] = st
	}
	changed := false
	if st.picked != nil { // chosen in the calendar since the view was made
		h, m, s := d.Clock()
		day := *st.picked
		*d = time.Date(day.Year(), day.Month(), day.Day(), h, m, s, d.Nanosecond(), d.Location())
		st.picked, changed = nil, true
		touch()
	}
	fieldFace(b, t)
	if st.open {
		b.Style(style.BorderColor(style.Palette.Accent.Alpha(0.6)))
	}
	cur := *d
	toggle := func() {
		defer wrote(inLib | inViews)
		st.open = !st.open
		st.cursor = cur
		touch()
	}
	b.OnClick(toggle)
	b.OnKey(func(ev ui.KeyEvent) bool {
		if !st.open && ev.Mods == 0 && (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) {
			toggle()
			return true
		}
		return false
	})
	b.Children(func() {
		ui.Text(text).Style(style.FontSize(textSmall), style.FontFeatures("tnum"), style.NoWrap(true)).PassThrough(true)
		ui.Box().Style(style.Width(14), style.Height(14)).Style(style.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { // a calendar's page
			p.Border(ui.Rect{X: r.X + 1, Y: r.Y + 2, W: r.W - 2, H: r.H - 3}, style.Palette.TextMuted, 1.2, 2)
			p.Fill(ui.Rect{X: r.X + 1, Y: r.Y + 5, W: r.W - 2, H: 1.2}, style.Palette.TextMuted, 0)
		})
	})
	ui.PopoverBase(b, bind(&st.open), func(panel ui.Element) {
		lifted(panel.Key(key+":calendar").Style(style.Padding(10)).Style(style.Radius(radiusCard)).Style(style.Background(cardColor(t))), t).Children(func() {
			defer wrote(inLib | inViews)
			a.monthPick(cur, &st.cursor, func(day time.Time) {
				defer wrote(inLib | inViews)
				st.picked, st.open = &day, false
			})
		})
	})
	return changed
}

// monthPick is the month of *cursor to choose a day in, chosen being the
// day that is: a click chooses (pick), as Enter does of the day the arrows
// are on; the keys at its head, Page Up and Page Down turn the months.
func (a *app) monthPick(chosen time.Time, cursor *time.Time, pick func(time.Time)) {
	c := ui.Current()
	t := themeNow(c)
	cur := *cursor
	now := a.now()
	month := time.Date(cur.Year(), cur.Month(), 1, 0, 0, 0, 0, cur.Location())
	turn := func(by int) {
		defer wroteAt(cursor)
		// The same day of the month turned to, or its last.
		last := time.Date(cur.Year(), cur.Month()+time.Month(by)+1, 0, 0, 0, 0, 0, cur.Location())
		*cursor = time.Date(last.Year(), last.Month(), min(cur.Day(), last.Day()), 0, 0, 0, 0, cur.Location())
	}
	grid := ui.Column().Key("month-pick").Style(style.Gap(2), style.NoShrink(true)).Focusable().AutoFocus().Label(fmt.Sprintf("%d年%d月", month.Year(), month.Month()))
	grid.OnKey(func(ev ui.KeyEvent) bool {
		defer wroteAt(cursor)
		if ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyLeft:
			*cursor = cur.AddDate(0, 0, -1)
		case ui.KeyRight:
			*cursor = cur.AddDate(0, 0, 1)
		case ui.KeyUp:
			*cursor = cur.AddDate(0, 0, -7)
		case ui.KeyDown:
			*cursor = cur.AddDate(0, 0, 7)
		case ui.KeyPageUp:
			turn(-1)
		case ui.KeyPageDown:
			turn(1)
		case ui.KeyEnter, ui.KeySpace:
			pick(cur)
		default:
			return false
		}
		touch()
		return true
	})
	grid.Children(func() {
		ui.Row().Style(style.Align(style.Center), style.Padding(0, 2, 4, 8)).Children(func() {
			ui.Textf("%d年%d月", month.Year(), month.Month()).Style(style.FontSize(textBody), style.FontWeight(700), style.FontFeatures("tnum"), style.Grow(1))
			if !sameDay(cur, now) {
				back := ui.Box().Key("pick-today").Style(style.Height(24), style.Padding(0, 8), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.NoShrink(true), style.Background(style.Palette.
					Accent.Alpha(0))).Label("回到今天")
				hoverLook(back)
				back.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.09))))
				back.OnClick(func() {
					defer wroteAt(cursor)
					*cursor = today(now)
					touch()
				})
				back.Children(func() {
					ui.Text("今天").Style(style.FontSize(textCaption), style.FontWeight(700), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
				})
			}
			iconButton(iconBack, "上个月", "上个月", 26, true).OnClick(func() {
				turn(-1)
				touch()
			})
			iconButton(iconForward, "下个月", "下个月", 26, true).OnClick(func() {
				turn(1)
				touch()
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
				ui.Text(weekdays[wd][len("周"):]).Style(style.Width(pickCellW), style.TextAlign(style.Center), style.FontSize(textCaption), style.TextColor(ink)).Style(style.Padding(0, 0, 4))
			}
		})
		for w := range 6 {
			ui.Row().Key(fmt.Sprint("pick-week:", w)).Children(func() {
				for i := range 7 {
					d := start.AddDate(0, 0, w*7+i)
					a.pickDay(d, d.Month() == month.Month(), sameDay(d, chosen), sameDay(d, cur), sameDay(d, now)).OnClick(func() {
						pick(d)
						touch()
					})
				}
			})
		}
	})
}

// pickDay is a day of the small calendar: its figure, on the ground of
// rest if it is a day of rest, and at its corner 休 or 班 where the
// notice names it. The day chosen is on the accent, today's figure in it.
func (a *app) pickDay(d time.Time, in, chosen, atCursor, isToday bool) ui.Element {
	c := ui.Current()
	t := themeNow(c)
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
	cell.Group()
	cell.Children(func() {
		face := ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Style(easeLook)
		ink := style.Palette.Text
		switch {
		case !in:
			ink = faint(t)
		case rest:
			ink = style.Palette.TextMuted
		}
		switch {
		case chosen:
			face.Style(style.Background(style.Palette.Accent))
			ink, markInk = style.Palette.AccentText, style.Palette.AccentText
		case atCursor:
			face.Style(style.Background(style.Palette.Text.Alpha(0.09)))
		case rest:
			face.Style(style.Background(restFill(t)), style.GroupHover(style.Background(style.Palette.Text.Alpha(0.09))))
		default:
			face.Style(style.GroupHover(style.Background(style.Palette.Text.Alpha(0.09))))
		}
		if isToday && !chosen {
			ink = style.Palette.Accent
		}
		face.Children(func() {
			num := ui.Text(fmt.Sprint(d.Day())).Style(style.FontSize(textSmall), style.FontFeatures("tnum"), style.TextColor(ink))
			if isToday || chosen {
				num.Style(style.FontWeight(700))
			}
			if mark != "" {
				ui.Text(mark).Style(style.Position(style.Absolute), style.Top(1), style.Right(2), style.FontSize(9), style.FontWeight(700), style.TextColor(markInk))
			}
		})
	})
	return cell
}
