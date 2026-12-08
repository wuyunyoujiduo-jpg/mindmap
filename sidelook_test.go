package main

import (
	"testing"
)

// The left columns of every place, held beside the directory's look
// (0.116.1): 今天's, 收集's, 技能's.
func TestSidesLook(t *testing.T) {
	a, tt := newTestApp(t)
	for _, s := range []string{"读书笔记 #阅读 #学习", "https://example.com 设计参考 #设计", "周会记录 #工作", "一个想法 #学习"} {
		if _, err := a.addClipText(s, "手动"); err != nil {
			t.Fatal(err)
		}
	}
	a.lib.Clips[0].Starred = true
	a.addTask("今天 写周报", nil)
	a.openTasks()
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "side-today")
	a.showLibrary()
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "side-collect")
	if !tt.HasText("全部") || !tt.HasText("随记") {
		t.Fatalf("收集's column: %q", tt.Texts())
	}
	a.showSkills()
	tt.Frame()
	tt.Frame()
	snapshot(t, tt, "side-skills")
}
