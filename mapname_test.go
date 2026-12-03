package main

import (
	"testing"
)

// Typed in a field, a pause is a save: a new map's name follows the
// central topic to the end of the typing, not the letters of the first
// pause, and then stays.
func TestMapNameFollowsTheTypingToItsEnd(t *testing.T) {
	a, _ := newTestApp(t)
	a.newMap()
	root := a.file.Sheets[0].Root
	key := "title:" + root.ID
	a.mutate(key, func() { root.Title = "2027" })
	a.save()
	a.mutate(key, func() { root.Title = "202701" })
	a.lastEdit = "" // a click elsewhere ends the typing (stepEnds)
	a.save()
	if mapName(a.path) != "202701" {
		t.Fatalf("named %q, not after the whole title", mapName(a.path))
	}
	a.mutate(key, func() { root.Title = "一月迭代" })
	a.save()
	if mapName(a.path) != "202701" {
		t.Fatalf("typed again later, renamed to %q", mapName(a.path))
	}
}

// A canvas is called as its central topic while its name is the app's
// (画布 N, 画布1 as other apps write it) or was the topic's; a name given
// by hand stays.
func TestCanvasNameFollowsItsTopic(t *testing.T) {
	a, tt := newTestApp(t)
	a.addSheet()
	d := a.doc
	a.commitEdit()
	retitle := func(title string) {
		a.mutate("title:"+d.Root.ID, func() { d.Root.Title = title })
	}
	retitle("临促员")
	if d.Name() != "临促员" {
		t.Fatalf("called %q", d.Name())
	}
	a.mutate("", func() { d.Title = "画布1" })
	if d.Name() != "临促员" {
		t.Fatalf("画布1 called %q", d.Name())
	}
	// Named as its topic was: renamed with it.
	a.renameSheet(d.ID, "临促员")
	retitle("临促员招聘\n第二行")
	if d.Title != "临促员招聘" {
		t.Fatalf("named %q after its topic", d.Title)
	}
	// Long, cut short on its tab, whole under the pointer.
	retitle("临促员招聘与培训的全流程安排及每周复盘")
	tt.Frame()
	if tt.HasText("临促员招聘与培训的全流程安排及每周复盘") == false {
		t.Fatal("the long name is not on the tab")
	}
	snapshot(t, tt, "sheet-long-name")
	// By hand: stays.
	a.renameSheet(d.ID, "招聘")
	retitle("别的")
	if d.Name() != "招聘" {
		t.Fatalf("a name given by hand became %q", d.Name())
	}
}

// A new canvas goes at the end of the row, where its + is, whichever
// canvas is shown.
func TestNewCanvasAtTheEnd(t *testing.T) {
	a, _ := newTestApp(t)
	first := a.doc.ID
	a.addSheet()
	a.commitEdit()
	a.showSheet(first)
	a.addSheet()
	a.commitEdit()
	if last := a.file.Sheets[len(a.file.Sheets)-1]; last.ID != a.doc.ID {
		t.Fatalf("the new canvas is not last: %d canvases, shown %q", len(a.file.Sheets), a.doc.Name())
	}
	if a.file.Sheets[0].ID != first {
		t.Fatal("the first canvas moved")
	}
}
