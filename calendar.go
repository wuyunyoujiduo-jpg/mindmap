package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/syscal"
)

// The events of the system's calendars beside the tasks (0.110, the
// user's: a day's meetings were in the calendar and its tasks here, and
// the two were looked at apart). Read only, nothing written: the week's
// and the day's hours show them, as blocks of their calendar's color and
// those of the whole day in the band, quieter than the tasks, which are
// what is done here (internal/syscal: EventKit on a Mac, the calendar
// provider on Android). Off until turned on in the settings' 日历, which
// asks the system's leave.

// calendarState is the calendars' events read, of the days from and to,
// when, and whether a read is under way.
type calendarState struct {
	cals     syscal.Calendars
	events   []syscal.Event
	from, to time.Time
	at       time.Time
	loading  bool
	serial   int // counted at each read, for the hours laid (hoursOf)
}

// calendarStale is how long the events read are shown before they are
// read again: the calendar may have changed meanwhile.
const calendarStale = 5 * time.Minute

// systemCalendars are the calendars where there are any: a Mac, Android.
func systemCalendars() syscal.Calendars {
	cals, err := syscal.NewCalendars()
	if err != nil {
		return nil
	}
	return cals
}

// calendarEvents are the events of the days from to to, read again when
// those days were not read or were read a while ago; nil while they are
// off.
func (a *app) calendarEvents(from, to time.Time) []syscal.Event {
	cal := &a.cal
	if !a.cfg.ShowCalendar || cal.cals == nil {
		return nil
	}
	covered := !from.Before(cal.from) && !to.After(cal.to)
	if (!covered || a.now().Sub(cal.at) > calendarStale) && !cal.loading {
		cal.loading = true
		lo, hi := from.AddDate(0, 0, -7), to.AddDate(0, 0, 7) // the weeks beside, turned to next
		cals := cal.cals
		a.async(func() (any, error) {
			return cals.Events(lo, hi)
		}, func(v any, err error) {
			cal.loading = false
			cal.at = a.now()
			if err != nil {
				// Said nothing: the hours show the tasks as ever. The days are
				// taken as read till calendarStale, or each frame asked again
				// (a permission taken back asked the calendar in a loop).
				cal.from, cal.to = lo, hi
				return
			}
			cal.events, _ = v.([]syscal.Event)
			cal.from, cal.to = lo, hi
			cal.serial++
		})
	}
	if from.Before(cal.from) || to.After(cal.to) { // as now: a read may have ended at once
		return nil
	}
	return cal.events
}

// setShowCalendar turns the calendars' events on, asking the system's
// leave first, or off.
func (a *app) setShowCalendar(on bool) {
	if !on {
		a.cfg.ShowCalendar = false
		a.cfg.save()
		a.cal.serial++
		return
	}
	cals := a.cal.cals
	a.async(func() (any, error) {
		return cals.Access(true)
	}, func(v any, err error) {
		if ok, _ := v.(bool); !ok || err != nil {
			where := "系统设置 › 隐私与安全性 › 日历"
			if onPhone {
				where = "系统设置 › 应用 › MyMind › 权限"
			}
			a.tell("没有读日历的权限：在" + where + "里允许 MyMind")
			return
		}
		a.cfg.ShowCalendar = true
		a.cfg.save()
		a.cal.at = time.Time{} // read now
		a.cal.serial++
	})
}

// eventSpan is an event's minutes on day d: from and to, and whether it
// is on d at all.
func eventSpan(e syscal.Event, d time.Time) (from, to int, on bool) {
	start, end := today(d), today(d).AddDate(0, 0, 1)
	if !e.Start.Before(end) || !e.End.After(start) {
		return 0, 0, e.Start.Equal(start) && e.End.Equal(start) // a moment at midnight
	}
	from, to = 0, 24*60
	if e.Start.After(start) {
		from = int(e.Start.Sub(start).Minutes())
	}
	if e.End.Before(end) {
		to = int(e.End.Sub(start).Minutes())
	}
	return from, max(to, from+stretchStep), true
}

// eventColor is its calendar's color, or the text's faint where it has
// none.
func eventColor(t *ui.Theme, e *syscal.Event) ui.Color {
	if strings.HasPrefix(e.Color, "#") && len(e.Color) == 7 {
		return ui.Hex(e.Color)
	}
	return t.TextMuted
}

// eventSaid is what an event is, in a line: its title, when, where and
// its calendar.
func eventSaid(e *syscal.Event) string {
	s := "「" + cmpOr(e.Title, "无标题") + "」"
	if !e.AllDay {
		s += " " + e.Start.Format("15:04") + "–" + e.End.Format("15:04")
	}
	if e.Location != "" {
		s += " · " + e.Location
	}
	return s + " · 日历「" + e.Calendar + "」"
}

// eventBlock is an event among a day's hours: its calendar's color, quieter
// than a task's, its title and when; a click says it whole.
func (a *app) eventBlock(c *ui.Context, w weekTask, d time.Time) {
	t := c.Theme()
	e := w.ev
	col := eventColor(t, e)
	top := float32(w.from*hourHeight) / 60
	height := float32(w.to-w.from)*hourHeight/60 - 2
	left, width := 100*float32(w.lane)/float32(w.lanes), 100/float32(w.lanes)
	b := ui.Column(c.Key("event:"+e.ID+d.Format("0102"))).Absolute().Top(top+1).Height(height).LeftPercent(left).WidthPercent(width).
		Padding(3, 6).Radius(radiusSmall).Clip().Cursor(ui.CursorPointer).Background(t.Background.MixOklab(col, 0.07)).ZIndex(1).
		BorderWidth(0, 0, 0, 2).BorderColor(col.Alpha(0.6)).Label("日程 " + e.Title).Tooltip(eventSaid(e))
	hoverLook(b)
	if b.Hovered() {
		b.Background(t.Background.MixOklab(col, 0.12))
	}
	if b.Clicked() {
		a.tell(eventSaid(e))
	}
	b.Children(func() {
		ui.Text(c, cmpOr(e.Title, "无标题")).FontSize(textCaption).TextColor(t.TextMuted).SingleLine().PassThrough()
		if height >= 34 {
			ui.Text(c, e.Start.Format("15:04")+"–"+e.End.Format("15:04")).FontSize(textCaption).TextColor(faint(t)).FontFeatures("tnum").SingleLine().PassThrough()
		}
	})
}

// eventChip is an event of the whole day in the band.
func (a *app) eventChip(c *ui.Context, e *syscal.Event, d time.Time) {
	t := c.Theme()
	col := eventColor(t, e)
	b := ui.Row(c.Key("event:"+e.ID+d.Format("0102"))).Gap(5).Padding(2, 6).Radius(radiusSmall).AlignItems(ui.Center).
		Cursor(ui.CursorPointer).Background(t.Background.MixOklab(col, 0.07)).Label("日程 " + e.Title).Tooltip(eventSaid(e))
	hoverLook(b)
	if b.Clicked() {
		a.tell(eventSaid(e))
	}
	b.Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(col).Shrink(0)
		ui.Text(c, cmpOr(e.Title, "无标题")).FontSize(textCaption).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0).PassThrough()
	})
}

// calendarSettings is the switch of the calendars' events, in the
// settings' 日历.
func (a *app) calendarSettings(c *ui.Context) {
	if a.cal.cals == nil {
		return
	}
	setLine(c)
	on := a.cfg.ShowCalendar
	switchRow(c, &on, "显示系统日历的日程", fmt.Sprintf("周视图和日视图里显示%s日历里的日程，只读，不会修改", map[bool]string{true: "手机", false: "系统"}[onPhone]), func() {
		a.setShowCalendar(on)
	})
}
