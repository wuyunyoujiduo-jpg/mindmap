package main

import (
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// 今天's left column says under each project its next step: the task in
// hand first, else the first to do by its day.
func TestNextStepInSide(t *testing.T) {
	a, tt := newTestApp(t)
	day := today(testNow)
	tomorrow := day.AddDate(0, 0, 1)
	a.addTask("明天 交房租", &tomorrow)
	a.addTask("今天 写周报", &day)
	a.goToday()
	tt.Frame()
	tt.Frame()
	all := a.taskItems()
	next := nextSteps(all)
	if len(next) == 0 {
		t.Fatal("no next step")
	}
	var path string
	for _, it := range all {
		if it.node.Title == "写周报" {
			path = it.path
		}
	}
	if it := next[path]; it.node == nil || it.node.Title != "写周报" {
		t.Fatalf("next of %s is %+v", path, it)
	}
	if !tt.HasText("写周报") {
		t.Fatalf("texts %q", tt.Texts())
	}
	// A task in hand comes before one dated earlier.
	for _, it := range all {
		if it.node.Title == "交房租" {
			a.editTask(it, "进行中", func(n *model.Node) { n.SetStatus(model.StatusDoing, a.now()) })
		}
	}
	if it := nextSteps(a.taskItems())[path]; it.node.Title != "交房租" {
		t.Fatalf("next is %q, not the one in hand", it.node.Title)
	}
	tt.Frame()
	snapshot(t, tt, "today-next-step")
}
