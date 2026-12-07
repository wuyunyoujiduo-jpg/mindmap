package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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

// Cleared while typed, the topic's name is still followed: the map is
// called by what is typed after, not stuck on the part of before.
func TestMapNameFollowsAfterTheTitleCleared(t *testing.T) {
	a, _ := newTestApp(t)
	a.newMap()
	root := a.file.Sheets[0].Root
	key := "title:" + root.ID
	for _, typed := range []string{"新导", "", "2026"} {
		a.mutate(key, func() { root.Title = typed })
		a.save()
	}
	if mapName(a.path) != "2026" {
		t.Fatalf("named %q", mapName(a.path))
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

// A canvas's tab is dragged to another place in the row: let go on a tab,
// it takes that tab's place, and 撤销 puts it back.
func TestCanvasTabDragged(t *testing.T) {
	a, tt := newTestApp(t)
	a.addSheet()
	a.commitEdit()
	third := a.doc
	a.mutate("", func() { third.Title = "第三张" })
	tt.Frame()
	order := func() (names []string) {
		for _, d := range a.file.Sheets {
			names = append(names, d.Name())
		}
		return names
	}
	from, ok := tt.Find("第三张")
	to, ok2 := tt.Find("项目结构")
	if !ok || !ok2 {
		t.Fatalf("tabs %q", tt.Texts())
	}
	x0, y0 := from.X+from.W/2, from.Y+from.H/2
	x1, y1 := to.X+to.W/2, to.Y+to.H/2
	tt.Press(ui.Point{X: x0, Y: y0}, 0)
	for i := 1; i <= 8; i++ {
		f := float32(i) / 8
		tt.MoveTo(ui.Point{X: x0 + (x1-x0)*f, Y: y0 + (y1-y0)*f})
	}
	snapshot(t, tt, "sheet-drag")
	tt.Release(ui.Point{X: x1, Y: y1})
	tt.Frame()
	tt.Frame()
	if got := order(); got[0] != "第三张" || got[1] != "项目结构" || got[2] != "迭代计划" {
		t.Fatalf("after the drag: %q", got)
	}
	if a.noticeUndo == nil || !strings.Contains(a.notice, "第三张") {
		t.Fatalf("not said, or no 撤销: %q", a.notice)
	}
	a.noticeUndo()
	if got := order(); got[2] != "第三张" {
		t.Fatalf("after 撤销: %q", got)
	}
}

// On a phone a finger held on a canvas's tab opens its menu: the drag of
// a desktop's tabs would take the long press first, and 复制 and 删除 had
// no other way in there.
func TestPhoneCanvasTabHeld(t *testing.T) {
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	a, tt := newTestApp(t)
	tt.Resize(390, 844)
	for range 3 {
		tt.Frame()
	}
	if len(a.file.Sheets) < 2 {
		t.Fatal("the test's map has one canvas")
	}
	r, ok := tt.Find("迭代计划")
	if !ok {
		t.Fatalf("no tab: %q", tt.Texts())
	}
	tt.FingerDown(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	tt.Advance(900 * time.Millisecond)
	tt.Frame()
	if !slices.Contains(tt.Menu(), "删除画布") {
		t.Fatalf("held, the tab's menu is %q", tt.Menu())
	}
}

// The canvas shown deleted, what was chosen and begun on it goes with it:
// a relation begun there was ended on the next canvas, from a topic that
// was no more.
func TestDeletedCanvasLeavesNothingBegun(t *testing.T) {
	a, _ := newTestApp(t)
	a.addSheet()
	a.commitEdit()
	d := a.doc
	a.relFrom, a.selRel = d.Root.ID, "r"
	a.multi = map[string]bool{d.Root.ID: true}
	a.deleteSheet(d.ID)
	if a.doc == d || a.relFrom != "" || a.selRel != "" || a.multi != nil {
		t.Fatalf("left: relation from %q, %d chosen", a.relFrom, len(a.multi))
	}
}

// 撤销 on a toast follows the map renamed meanwhile: a new map is named
// after its first canvas's topic once the one before it is deleted, and
// the deletion's 撤销 did nothing at the path of before.
func TestUndoFollowsTheMapRenamed(t *testing.T) {
	a, _ := newTestApp(t)
	a.newMap()
	first := a.doc.ID
	a.addSheet()
	a.commitEdit()
	second := a.doc
	a.mutate("", func() { second.Root.Title = "临促员" })
	a.save()
	was := a.path
	a.removeSheet(first)
	undo := a.noticeUndo
	a.save()
	if a.path == was {
		t.Fatalf("not renamed: %q", mapName(a.path))
	}
	undo()
	if d, at := a.file.Sheet(first); d == nil || at != 0 {
		t.Fatalf("撤销 did not bring the canvas back (at %d) in %q", at, mapName(a.path))
	}
}
