package main

import (
	"slices"
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// A clip dropped on a topic is linked to it, with the way back. The card
// is a native drag (DragData), which the headless tester only starts: that
// its value reaches the typed drops of its own window and of the others
// is MyGo's (data_drag_test.go), not tried here.
func TestClipDroppedOnTopic(t *testing.T) {
	a, _ := newTestApp(t)
	cl := &library.Clip{Kind: library.KindText, Text: "Redis 缓存的过期策略", Tags: []string{"缓存"}}
	if err := a.lib.Add(cl, a.now()); err != nil {
		t.Fatal(err)
	}
	slow := find(t, a, "列表加载慢")
	a.dropClipOnNode(slow.ID, cl.ID)
	if !slices.Contains(a.file.Node(slow.ID).Links, clipScheme+cl.ID) || a.selected != slow.ID {
		t.Fatalf("links %v", a.file.Node(slow.ID).Links)
	}
	if a.noticeUndo == nil {
		t.Fatal("no 撤销")
	}
	a.dropClipOnNode(slow.ID, cl.ID)
	if n := len(a.file.Node(slow.ID).Links); n != 1 {
		t.Fatalf("linked twice: %d", n)
	}
	a.dropClipOnNode(slow.ID, cl.ID)
	a.addLink(a.file.Node(slow.ID), "https://example.com")
	a.dropClipOnNode(find(t, a, "架构").ID, cl.ID)
	a.noticeUndo()
	if slices.Contains(find(t, a, "架构").Links, clipScheme+cl.ID) {
		t.Fatal("撤销 left the link")
	}
	if !slices.Contains(a.file.Node(slow.ID).Links, clipScheme+cl.ID) {
		t.Fatal("撤销 took another link")
	}

}
