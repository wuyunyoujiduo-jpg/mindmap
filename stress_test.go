package main

import (
	"fmt"
	"os"
	"runtime/pprof"
	"strings"
	"testing"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"

	"github.com/egoist/mygo/ui"
)

// TestStressCollect (MINDMAP_STRESS=1) is 收集 with five thousand clips:
// how long a frame of its pages takes, opened and as it is searched and
// narrowed. It prints and profiles; it fails on nothing.
func TestStressCollect(t *testing.T) {
	if os.Getenv("MINDMAP_STRESS") == "" {
		t.Skip("MINDMAP_STRESS=1")
	}
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	words := []string{"产品", "设计", "会议", "读书", "方法", "架构", "测试", "发布", "用户", "数据", "增长", "复盘"}
	start := time.Now()
	for i := range 5000 {
		w := words[i%len(words)]
		text := fmt.Sprintf("第 %d 条：关于%s的想法，%s和%s之间的关系。#%s #标签%d\n%s", i, w, words[(i+3)%12], words[(i+5)%12], w, i%80, strings.Repeat("一些正文内容，", 8+i%20))
		c := &library.Clip{Kind: library.KindText, Text: text, Tags: memoTags(text), Created: testNow.Add(-time.Duration(i) * time.Hour)}
		if i%7 == 0 {
			c.Kind, c.Text, c.URL, c.Title = library.KindLink, text, fmt.Sprintf("https://example.com/%d", i), "网页 "+w
		}
		if err := a.lib.Add(c, testNow); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("add 5000: %v", time.Since(start))
	start = time.Now()
	lib, err := library.Open(a.lib.Dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("open: %v (%d)", time.Since(start), len(lib.Clips))
	a.lib = lib
	a.indexLibrary() // as the app does, away from the window

	phase := os.Getenv("MINDMAP_STRESS_PHASE") // the step profiled, else all
	prof, _ := os.Create(os.Getenv("MINDMAP_STRESS_PROF"))
	if prof != nil && phase == "" {
		pprof.StartCPUProfile(prof)
		defer pprof.StopCPUProfile()
	}
	frame := func(what string, n int) {
		start := time.Now()
		if prof != nil && what == phase {
			pprof.StartCPUProfile(prof)
			defer pprof.StopCPUProfile()
			n = 1
		}
		for range n {
			tt.Frame()
		}
		t.Logf("%-24s %v a frame", what, time.Since(start)/time.Duration(n))
	}
	a.showLibrary()
	frame("收集 first", 1)
	frame("收集", 10)
	tt.MoveTo(ui.Point{X: 500, Y: 300})
	frame("收集 pointer moved", 10)
	a.libQuery = "架构"
	frame("search first", 1)
	frame("search", 10)
	for _, q := range []string{"架", "设计", "设计 会", "复盘方法"} {
		a.libQuery = q
		frame("search "+q, 1)
	}
	a.libQuery = ""
	a.libTag = "读书"
	frame("tag first", 1)
	frame("tag", 10)
	a.libTag = "方法"
	frame("tag another", 1)
	a.libTag = ""
	a.libSel = a.lib.Clips[100].ID
	frame("details first", 1)
	frame("details", 10)
	a.libSel = a.lib.Clips[200].ID
	frame("details another", 1)
	a.libSel = a.lib.Clips[201].ID
	frame("details a third", 1)
	a.libSel = ""
	a.goToday()
	frame("今天 first", 1)
	frame("今天", 10)
	a.openPalette(paletteAll)
	a.paletteQuery = "复盘"
	frame("palette first", 1)
	frame("palette", 10)
}
