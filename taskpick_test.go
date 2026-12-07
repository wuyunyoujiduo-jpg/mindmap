package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// ⌘ and ⇧ with a click choose several tasks of 今天's list; the column at
// the right changes them all, and one 撤销 puts them all back.
func TestPickSeveralTasks(t *testing.T) {
	a, tt := newTestApp(t)
	for _, line := range []string{"写周报", "买菜", "回邮件", "交电费"} {
		a.addTask(line, nil)
	}
	a.goToday()
	a.tasks.view = tasksAll
	a.notice = "" // the toast of the last added lies over the last rows
	tt.Frame()
	tt.Frame()
	if err := tt.Click("任务 写周报"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := clickWith(tt, ui.Cmd, "任务 买菜"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.tasks.picked) != 2 || !tt.HasText("已选 2 个任务") {
		t.Fatalf("picked %v, texts %q", a.tasks.picked, tt.Texts())
	}
	// ⇧ chooses the rows between the last chosen and this one.
	rows := a.tasks.rowsWas
	from, to := slices.Index(rows, taskNamed(t, a, "买菜").key()), slices.Index(rows, taskNamed(t, a, "回邮件").key())
	if err := clickWith(tt, ui.Shift, "任务 回邮件"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, k := range rows[min(from, to) : max(from, to)+1] {
		if !a.tasks.picked[k] {
			t.Fatalf("a range %d..%d of %v: %v", from, to, rows, a.tasks.picked)
		}
	}
	snapshot(t, tt, "tasks-picked")

	if err := tt.Click("明天（所选任务）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tomorrow := today(testNow).AddDate(0, 0, 1)
	for _, name := range []string{"写周报", "买菜", "回邮件"} {
		if d := taskNamed(t, a, name).due(); d == nil || !d.Equal(tomorrow) {
			t.Fatalf("%s on %v", name, d)
		}
	}
	if a.picking() || a.notice != "已改到明天：3 个任务" || a.noticeUndo == nil {
		t.Fatalf("after: picking %v, said %q", a.picking(), a.notice)
	}
	a.noticeUndo() // the toast's 撤销 (the tests' clock stands, and a toast of the same time is not shown again)
	tt.Frame()
	if d := taskNamed(t, a, "回邮件").due(); d != nil && d.Equal(tomorrow) {
		t.Fatal("撤销 did not put the days back")
	}

	// ⌘ again on one chosen takes it out; one left is the task shown.
	a.tasks.picked = map[string]bool{taskNamed(t, a, "写周报").key(): true, taskNamed(t, a, "买菜").key(): true}
	tt.Frame()
	if err := clickWith(tt, ui.Cmd, "任务 买菜"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.picking() || a.tasks.sel != taskNamed(t, a, "写周报").key() {
		t.Fatalf("one left: picked %v, shown %q", a.tasks.picked, a.tasks.sel)
	}

	// Done and deleted alike, each with its 撤销.
	a.tasks.picked = map[string]bool{taskNamed(t, a, "写周报").key(): true, taskNamed(t, a, "买菜").key(): true}
	tt.Frame()
	if err := tt.Click("完成（所选任务）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !taskNamed(t, a, "买菜").done() || !taskNamed(t, a, "写周报").done() {
		t.Fatal("not done")
	}
	a.tasks.picked = map[string]bool{taskNamed(t, a, "买菜").key(): true, taskNamed(t, a, "交电费").key(): true}
	tt.Frame()
	if err := tt.Click("删除这些任务"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, it := range a.taskItems() {
		if it.node.Title == "买菜" || it.node.Title == "交电费" {
			t.Fatalf("%s not deleted", it.node.Title)
		}
	}
	if a.notice != "已删除 2 个任务" {
		t.Fatalf("said %q", a.notice)
	}
	a.noticeUndo()
	tt.Frame()
	a.tasks.read = time.Time{}
	taskNamed(t, a, "买菜")
	if task := taskNamed(t, a, "交电费").node.Task; task.Status == model.StatusDone {
		t.Fatal("put back changed")
	}
}
