package main

import (
	"testing"
	"time"
)

// 收工 goes through what is left of today one task at a time, and its
// one 撤销 puts every task back.
func TestWrapUp(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(testNow)
	for _, line := range []string{"今天 写周报", "今天 买菜", "今天 回邮件", "今天 交电费", "今天 打电话"} {
		a.addTask(line, &day)
	}
	a.goToday()
	a.tasks.view = tasksToday
	tt.Frame()
	tt.Frame()
	if err := tt.Click("收工"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	n := len(a.wrap.items)
	if !a.wrap.open || n < 5 || !tt.HasText("收工") {
		t.Fatalf("open %v with %d", a.wrap.open, n)
	}
	snapshot(t, tt, "wrap-up")
	first := a.wrap.items[0]
	if err := tt.Click("做完了（收工）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	second := a.wrap.items[1]
	if err := tt.Click("明天（收工）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	third := a.wrap.items[2]
	if err := tt.Click("不做了（收工）"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("先留着"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("剩下 " + itoa(n-4) + " 件都改到明天"); n-4 > 1 && err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	for a.wrap.at < len(a.wrap.items) {
		a.wrapStep("tomorrow")
	}
	tt.Frame()
	if !tt.HasText("今天的都安排好了。") {
		t.Fatalf("texts %q", tt.Texts())
	}
	snapshot(t, tt, "wrap-up-done")
	if err := tt.Click("好"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.wrap.open {
		t.Fatal("still open")
	}
	a.tasks.read = time.Time{}
	if !taskNamed(t, a, first.node.Title).done() {
		t.Fatal("not done")
	}
	if d := taskNamed(t, a, second.node.Title).due(); d == nil || !d.Equal(day.AddDate(0, 0, 1)) {
		t.Fatalf("not tomorrow: %v", d)
	}
	for _, it := range a.taskItems() {
		if it.key() == third.key() {
			t.Fatal("not deleted")
		}
	}
	if a.notice == "" || a.noticeUndo == nil {
		t.Fatal("no 撤销")
	}
	a.noticeUndo()
	a.tasks.read = time.Time{}
	if taskNamed(t, a, first.node.Title).done() {
		t.Fatal("撤销 left it done")
	}
	if d := taskNamed(t, a, second.node.Title).due(); d == nil || !d.Equal(day) {
		t.Fatalf("撤销 left the day: %v", d)
	}
	taskNamed(t, a, third.node.Title) // back
}

func itoa(n int) string { return string(rune('0' + n%10)) }
