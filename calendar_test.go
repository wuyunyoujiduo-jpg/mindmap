package main

import (
	"strings"
	"testing"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/syscal"
)

type fakeCalendars struct {
	allow  bool
	asked  int
	read   int
	events []syscal.Event
}

func (f *fakeCalendars) Access(ask bool) (bool, error) {
	if ask {
		f.asked++
	}
	return f.allow, nil
}

func (f *fakeCalendars) Events(from, to time.Time) ([]syscal.Event, error) {
	f.read++
	var out []syscal.Event
	for _, e := range f.events {
		if e.Start.Before(to) && e.End.After(from) {
			out = append(out, e)
		}
	}
	return out, nil
}

// The system's events on the week's hours, read only: off until turned on,
// which asks the system's leave; timed ones among the hours, those of the
// whole day in the band; read again once stale; a click says one whole.
func TestCalendarEvents(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(a.now())
	at := func(h, m int) time.Time { return day.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }
	f := &fakeCalendars{events: []syscal.Event{
		{ID: "1", Title: "周会", Start: at(10, 0), End: at(11, 30), Calendar: "工作", Color: "#3B8FE0", Location: "三楼"},
		{ID: "2", Title: "妈妈生日", Start: day, End: day.AddDate(0, 0, 1), AllDay: true, Calendar: "家"},
		{ID: "3", Title: "下周的事", Start: at(9, 0).AddDate(0, 0, 30), End: at(10, 0).AddDate(0, 0, 30), Calendar: "工作"},
	}}
	a.cal.cals = f
	a.openTasks()
	a.tasks.view = tasksWeek
	tt.Frame()
	if tt.HasText("周会") || f.read != 0 {
		t.Fatal("shown while off")
	}

	// Turned on, refused: said where to allow it.
	a.setShowCalendar(true)
	if a.cfg.ShowCalendar || !strings.Contains(a.notice, "没有读日历的权限") || f.asked != 1 {
		t.Fatalf("refused: on %v, %q", a.cfg.ShowCalendar, a.notice)
	}
	f.allow = true
	a.setShowCalendar(true)
	tt.Frame()
	tt.Frame()
	if !a.cfg.ShowCalendar || f.read != 1 || !tt.HasText("周会") || !tt.HasText("妈妈生日") || tt.HasText("下周的事") {
		t.Fatalf("on %v read %d: %q", a.cfg.ShowCalendar, f.read, tt.Texts())
	}
	snapshot(t, tt, "calendar-week")
	if err := tt.Click("日程 周会"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(a.notice, "「周会」 10:00–11:30 · 三楼 · 日历「工作」") {
		t.Fatalf("notice %q", a.notice)
	}
	for range 3 {
		tt.Frame()
	}
	if f.read != 1 {
		t.Fatalf("read %d times", f.read)
	}
	was := a.now()
	a.now = func() time.Time { return was.Add(calendarStale + time.Second) }
	tt.Frame()
	if f.read != 2 {
		t.Fatalf("not read again: %d", f.read)
	}

	a.setShowCalendar(false)
	tt.Frame()
	if tt.HasText("周会") {
		t.Fatal("shown once off")
	}
}

func TestEventSpan(t *testing.T) {
	d := time.Date(2026, 3, 2, 0, 0, 0, 0, time.Local)
	e := syscal.Event{Start: d.Add(-2 * time.Hour), End: d.Add(90 * time.Minute)}
	if from, to, on := eventSpan(e, d); !on || from != 0 || to != 90 {
		t.Fatalf("%d %d %v", from, to, on)
	}
	if _, _, on := eventSpan(e, d.AddDate(0, 0, 1)); on {
		t.Fatal("on the next day")
	}
}
