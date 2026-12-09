package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/alarms"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
)

// Reminders: once a day, a notification of the tasks due today or
// overdue, to do, of every map; and for a task given a time to be
// reminded at (model.Task.Remind), a notification of its own at that time
// of its day, or as soon after as the app runs.
//
// Each is said once. The day's notification is one of the day, told by a
// mark of the day and not of each task: a task written or put on today
// later is no cause to say the day again (today's line to add one dates
// each of its tasks today, and each was notified as it was written). The
// mark is made when the day was said, not when it was looked at: with
// nothing due at the day's first look it was made all the same, and what
// the sync brought for today later was never said. What is no cause to
// say it is a task made or changed here today (remindOwn): the user has
// just seen it. A
// time to remind at that was past already when it was first seen, 9:20
// written at half past nine, is not a time that came, and says nothing.
// And what was said is kept beside the settings (remindedPath), so that
// the app started again, as by an update, does not say it all once more.

// remindTimes are the times offered for a reminder: three as keys, the
// others under one.
var remindTimes = []string{"09:00", "14:00", "18:00", "08:00", "10:00", "12:00", "16:00", "20:00", "21:00"}

// remindedDigest marks, in what was reminded of a day, the day's own
// notification.
const remindedDigest = "day"

// remindedOwn marks, before a task's key, one made or changed here on the
// day: the day is not said for it alone.
const remindedOwn = "own:"

// remindedOf brings what was reminded of today to hand: as kept, on the
// day's first asking.
func (a *app) remindedOf(day time.Time) {
	defer wrote(inTasks)
	if a.reminded == nil || !a.remindedDay.Equal(day) {
		a.reminded, a.remindedDay = remindedLoad(day), day
		a.tasks.dueSeen = nil
	}
}

// remindOwn marks a task as made or changed here today (remindedOwn), by
// its key.
func (a *app) remindOwn(key string) {
	defer wrote(inTasks)
	if a.cfg.NoReminders {
		return
	}
	day := today(a.now())
	a.remindedOf(day)
	if k := remindedOwn + key; !a.reminded[k] {
		a.reminded[k] = true
		remindedSave(day, a.reminded)
	}
}

// remindedPath is the file that keeps what was reminded of today.
func remindedPath() string {
	p := configPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "reminded.json")
}

// remindedFile is what was reminded of on a day: the day's notification
// and each task at its time, by their marks.
type remindedFile struct {
	Day  string   `json:"day"` // 2006-01-02
	Said []string `json:"said"`
}

// remindedLoad is what was reminded of on the day, as kept: nothing of
// another day.
func remindedLoad(day time.Time) map[string]bool {
	said := map[string]bool{}
	p := remindedPath()
	if p == "" {
		return said
	}
	var f remindedFile
	if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &f) == nil && f.Day == day.Format("2006-01-02") {
		for _, k := range f.Said {
			said[k] = true
		}
	}
	return said
}

// remindedSave keeps what was reminded of on the day.
func remindedSave(day time.Time, said map[string]bool) {
	p := remindedPath()
	if p == "" {
		return
	}
	f := remindedFile{Day: day.Format("2006-01-02")}
	for k := range said {
		f.Said = append(f.Said, k)
	}
	slices.Sort(f.Said)
	b, err := json.Marshal(f)
	if err != nil || os.MkdirAll(filepath.Dir(p), 0o755) != nil {
		return
	}
	_ = atomicfile.Write(p, b, 0o600)
}

// reminderCheck shows the reminders not shown today, at most once a minute.
func (a *app) reminderCheck() {
	defer wrote(inServices | inTasks)
	if a.now().Sub(a.remindedAt) < time.Minute {
		return
	}
	if a.cfg.NoReminders {
		a.remindedAt = a.now()
		a.handAlarms(nil) // what was handed to the system taken back
		return
	}
	now := a.now()
	// When it last looked, today: a time to remind at is one that came
	// since. Not looked yet today (the app just started, or the day
	// turned), every time of the day so far is one that came.
	last := ""
	if !a.remindedAt.IsZero() && sameDay(a.remindedAt, now) && !a.remindedAt.After(now) {
		last = a.remindedAt.Format("15:04")
	}
	// The open map changed here since the last look: a task of it that is
	// due now and was not then was dated here, on the canvas or in its
	// panel, and is the user's own as one written on 今天 is.
	edited := last != "" && !a.changed.Before(a.remindedAt)
	a.remindedAt = now
	day := today(now)
	a.remindedOf(day)
	said := len(a.reminded)
	clock := now.Format("15:04")
	var due, overdue []string
	seen, was := map[string]bool{}, a.tasks.dueSeen
	news := false // something is due that was not made or changed here today
	for _, it := range a.taskItems() {
		if !countsAsTask(it) {
			continue
		}
		d := it.date()
		if d == nil {
			continue
		}
		// Its own time: on its day, once that time has come.
		if r, at := it.node.Task.Remind, it.due(); r != "" && at != nil && sameDay(*at, day) && clock >= r && !a.reminded[it.key()+"@"+r] {
			a.reminded[it.key()+"@"+r] = true
			// Not if the system was handed it, and showed it at its time,
			// the app open or not (handAlarms).
			if (last == "" || r > last) && !a.handedAt(it, r, day) {
				a.plat.Notify("task:"+it.key(), "到时间了 · "+strings.TrimPrefix(r, "0"), it.node.Title+"（"+it.mapName+"）")
			}
		}
		switch { // by the lists' own rules (late, date): what it says is what they show
		case it.late(day):
			overdue = append(overdue, it.node.Title)
		case sameDay(*d, day):
			due = append(due, it.node.Title)
		default:
			continue
		}
		seen[it.key()] = true
		if edited && was != nil && !was[it.key()] && it.path == a.path {
			a.reminded[remindedOwn+it.key()] = true
		}
		if !a.reminded[remindedOwn+it.key()] {
			news = true
		}
	}
	a.tasks.dueSeen = seen
	if !a.reminded[remindedDigest] && news {
		a.reminded[remindedDigest] = true
		var body []string
		if len(overdue) > 0 {
			body = append(body, "已逾期："+strings.Join(overdue, "、"))
		}
		if len(due) > 0 {
			body = append(body, "今天到期："+strings.Join(due, "、"))
		}
		a.plat.Notify("today", "MyMind · 今天的任务", strings.Join(body, "\n"))
	}
	if len(a.reminded) != said {
		remindedSave(day, a.reminded)
	}
	a.handAlarms(a.alarmsAhead(now))
}

// Reminders handed to the system (internal/alarms; the user's, 0.112):
// on a Mac a task's time to remind at comes though MyMind is closed, the
// system having been given it, those of the coming week, at most fifty,
// and given them again as they change, at most once a minute. What was
// handed over is kept (alarms.json), for the app not to say it again when
// it opens after its time. Where the system cannot (Windows, a phone, the
// notifications not allowed), the app reminds while it runs, as before.

// alarmsAhead are the reminders of the coming week, by when.
func (a *app) alarmsAhead(now time.Time) []alarms.Alarm {
	var list []alarms.Alarm
	for _, it := range a.taskItems() {
		r, due := it.node.Task.Remind, it.due()
		if r == "" || due == nil || !countsAsTask(it) || it.done() {
			continue
		}
		at, ok := remindTime(*due, r)
		if !ok || !at.After(now) || at.After(now.AddDate(0, 0, 7)) {
			continue
		}
		list = append(list, alarms.Alarm{ID: "task:" + it.key(), Title: "到时间了 · " + strings.TrimPrefix(r, "0"), Body: it.node.Title + "（" + it.mapName + "）", At: at})
	}
	slices.SortFunc(list, func(x, y alarms.Alarm) int { return x.At.Compare(y.At) })
	return list[:min(len(list), 50)]
}

// remindTime is the time r ("09:30") of the day of due.
func remindTime(due time.Time, r string) (time.Time, bool) {
	c, err := time.Parse("15:04", r)
	if err != nil {
		return time.Time{}, false
	}
	return time.Date(due.Year(), due.Month(), due.Day(), c.Hour(), c.Minute(), 0, 0, due.Location()), true
}

// handAlarms gives the system the reminders to come, when they are not
// what it was given last; off the window's thread, the system asking the
// user the first time.
func (a *app) handAlarms(list []alarms.Alarm) {
	defer wrote(inTasks)
	if a.handed == nil {
		a.handed = alarmsLoad()
	}
	var key strings.Builder
	for _, al := range list {
		fmt.Fprintf(&key, "%s|%s|%s|%d\n", al.ID, al.Title, al.Body, al.At.Unix())
	}
	if a.alarmsBusy || key.String() == a.alarmsKey || len(list) == 0 && len(a.handedAhead()) == 0 {
		a.alarmsKey = key.String() // nothing to give nor to take back: the user is not asked
		return
	}
	a.alarmsBusy = true
	sent := key.String()
	a.async(func() (any, error) { defer wrote(inServices); return a.plat.SetAlarms(list), nil }, func(v any, _ error) {
		defer wrote(inTasks)
		a.alarmsBusy, a.alarmsKey = false, sent
		if ok, _ := v.(bool); !ok {
			a.handed = map[string]time.Time{} // the app reminds of all, as it runs
			return
		}
		// What came already stays handed (the system showed it); the rest
		// is what was given now.
		now, kept := a.now(), map[string]time.Time{}
		for id, at := range a.handed {
			if !at.After(now) && sameDay(at, now) {
				kept[id] = at
			}
		}
		for _, al := range list {
			kept[al.ID] = al.At
		}
		a.handed = kept
		alarmsSave(kept)
	})
}

// handedAhead are what was handed over and is still to come.
func (a *app) handedAhead() map[string]time.Time {
	ahead := map[string]time.Time{}
	for id, at := range a.handed {
		if at.After(a.now()) {
			ahead[id] = at
		}
	}
	return ahead
}

// handedAt tells whether the system was given a task's reminder at r on
// the day, and so showed it.
func (a *app) handedAt(it taskItem, r string, day time.Time) bool {
	defer wrote(inTasks)
	if a.handed == nil {
		a.handed = alarmsLoad()
	}
	at, ok := a.handed["task:"+it.key()]
	want, ok2 := remindTime(day, r)
	return ok && ok2 && at.Equal(want)
}

// alarmsPath keeps what was handed to the system, beside the settings.
func alarmsPath() string {
	p := configPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "alarms.json")
}

func alarmsLoad() map[string]time.Time {
	m := map[string]time.Time{}
	if p := alarmsPath(); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &m)
		}
	}
	return m
}

func alarmsSave(m map[string]time.Time) {
	p := alarmsPath()
	b, err := json.Marshal(m)
	if p == "" || err != nil || os.MkdirAll(filepath.Dir(p), 0o755) != nil {
		return
	}
	_ = atomicfile.Write(p, b, 0o600)
}

// alarmPrefix begins the identifiers of what the system was handed
// (internal/alarms' Swift).
const alarmPrefix = "mymind.alarm|"

// openNotified opens what a notification clicked was of (Notify's id):
// today's list, a task chosen in it, a clip in 收集, a file in its folder.
func (a *app) openNotified(id string) {
	defer wrote(inServices | inTasks)
	id = strings.TrimPrefix(id, alarmPrefix) // one the system was handed (handAlarms)
	kind, what, _ := strings.Cut(id, ":")
	switch kind {
	case "today", "task":
		a.goToday()
		a.tasks.view, a.tasks.onMap = tasksToday, "" // late or of today, it is on today's list
		if kind == "today" {
			return
		}
		for _, it := range a.taskItems() {
			if it.key() == what {
				a.showTask(it)
				return
			}
		}
		a.tell("这条任务已经不在了")
	case "clip":
		a.showClip(what)
	case "file":
		a.plat.ShowInFolder(what)
	}
}
