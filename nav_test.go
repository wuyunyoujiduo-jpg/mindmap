package main

import (
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// ⌘[ goes back through where the window was: a topic jumped to in the
// map, 今天, a clip; ⌘] forward again. A click on a topic is no step.
func TestBackAndForward(t *testing.T) {
	a, tt := newTestApp(t)
	clip := &library.Clip{Kind: library.KindText, Text: "缓存方案的笔记"}
	if err := a.lib.Add(clip, a.now()); err != nil {
		t.Fatal(err)
	}
	path := a.path
	tt.Frame()
	if a.canBack() {
		t.Fatal("a way back before any move")
	}
	slow, arch := find(t, a, "列表加载慢"), find(t, a, "架构")
	a.selectNode(arch.ID) // a click: no step
	tt.Frame()
	if a.canBack() {
		t.Fatal("a topic chosen is a step")
	}
	a.goToNode(path, a.doc.ID, slow.ID) // a link followed: a step
	tt.Frame()
	a.goToday()
	tt.Frame()
	a.showClip(clip.ID)
	tt.Frame()

	a.goBack()
	tt.Frame()
	if a.place() != placeToday {
		t.Fatalf("back from the clip went to %d", a.place())
	}
	a.goBack()
	tt.Frame()
	if a.libOpen || a.path != path || a.selected != slow.ID {
		t.Fatalf("back to the map: open %v, chosen %q", a.libOpen, a.selected)
	}
	a.goBack()
	tt.Frame()
	if a.selected != arch.ID {
		t.Fatalf("back before the jump chose %q", a.selected)
	}
	a.goBack()
	tt.Frame()
	if !tt.HasText("已经是最早的位置") {
		t.Fatal("no word at the first spot")
	}
	for range 3 {
		a.goForward()
		tt.Frame()
	}
	if a.place() != placeCollect || a.libSel != clip.ID {
		t.Fatalf("forward ended at %d, clip %q", a.place(), a.libSel)
	}
	// A move after going back drops what was ahead.
	a.goBack()
	tt.Frame()
	a.showProjects()
	tt.Frame()
	if a.canForward() {
		t.Fatal("forward kept after a new move")
	}
	// A clip gone is passed over.
	a.showClip(clip.ID)
	tt.Frame()
	a.goToday()
	tt.Frame()
	if err := a.lib.Delete(clip.ID); err != nil {
		t.Fatal(err)
	}
	a.goBack()
	tt.Frame()
	if a.place() != placeCollect || a.libSel != "" {
		t.Fatalf("a clip gone: place %d, clip %q", a.place(), a.libSel)
	}
}
