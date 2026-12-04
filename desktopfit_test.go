package main

import (
	"fmt"
	"testing"
)

// TestSmallWindowSheets: in a window as small as a computer's may be
// (900 points, MyMind's least), what is chosen shows whole. The details
// of a task ran out of the window's right, the list beside them not
// shrinking under its head; now the details lie over the page there, and
// 收集's wall, one column of cards, keeps them beside it, its search
// under its name. In an ordinary window the two stand side by side.
func TestSmallWindowSheets(t *testing.T) {
	for _, w := range []int{900, 1000, 1280} {
		a, tt := newTestApp(t)
		tt.SetSize(w, 640)
		phoneSeed(t, a)
		inWindow := func(what, name string) {
			t.Helper()
			for _, e := range tt.AccessAll() {
				if e.Name == name && e.Bounds.W > 0 && e.Bounds.X+e.Bounds.W > float32(w)-6 {
					t.Fatalf("%d, %s: %q runs out of the window: %v", w, what, name, e.Bounds)
				}
			}
			if !tt.HasText(name) {
				t.Fatalf("%d, %s: no %q in %q", w, what, name, tt.Texts())
			}
		}
		a.goToday()
		tt.Frame()
		if err := tt.Click("访销订单详情页"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
		inWindow("a task", "完成")
		inWindow("a task", "高")
		snapshot(t, tt, fmt.Sprint("small-window-task-", w))
		var row, check float32
		for _, e := range tt.AccessAll() {
			switch e.Name {
			case "任务 访销订单详情页":
				row = e.Bounds.X + e.Bounds.W
			case "完成 访销订单详情页":
				check = e.Bounds.X
			}
		}
		if beside := row <= check; beside != (w >= 1100) { // over the page in a small window only
			t.Fatalf("%d: the list ends at %v, the details begin at %v", w, row, check)
		}
		a.tasks.sel = ""
		a.goCollect()
		tt.Frame()
		a.libSel = a.lib.Clips[0].ID
		tt.Frame()
		tt.Frame()
		inWindow("a clip", "放到导图…")
		snapshot(t, tt, fmt.Sprint("small-window-clip-", w))
	}
}
