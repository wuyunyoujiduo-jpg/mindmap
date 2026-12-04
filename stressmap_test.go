package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// TestStressMap (MINDMAP_STRESS=1) is a map of some three thousand
// topics on a computer's window: how long a frame takes as it opens, is
// panned, zoomed, chosen in and written in, and as its outline. It prints
// and profiles (MINDMAP_STRESS_PROF, MINDMAP_STRESS_PHASE); it fails on
// nothing.
func TestStressMap(t *testing.T) {
	if os.Getenv("MINDMAP_STRESS") == "" {
		t.Skip("MINDMAP_STRESS=1")
	}
	a, tt := newTestApp(t)
	tt.SetSize(1440, 900)
	path := filepath.Join(a.dir, model.FileName("大导图"))
	f := model.NewFile("大导图")
	s := f.Sheets[0]
	n := 0
	var last *model.Node
	for i := range 30 {
		top, _ := s.AddChild(s.Root.ID, fmt.Sprintf("模块 %d 的设计与实现", i))
		n++
		for j := range 10 {
			mid, _ := s.AddChild(top.ID, fmt.Sprintf("子功能 %d.%d：需求、接口和测试", i, j))
			n++
			for k := range 10 {
				last, _ = s.AddChild(mid.ID, fmt.Sprintf("要点 %d.%d.%d 记一下细节", i, j, k))
				n++
			}
		}
	}
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()

	phase := os.Getenv("MINDMAP_STRESS_PHASE")
	prof, _ := os.Create(os.Getenv("MINDMAP_STRESS_PROF"))
	frame := func(what string, k int, each func()) {
		start := time.Now()
		if prof != nil && what == phase {
			pprof.StartCPUProfile(prof)
			defer pprof.StopCPUProfile()
		}
		for range k {
			if each != nil {
				each()
			}
			tt.Frame()
		}
		t.Logf("%-24s %v a frame", what, time.Since(start)/time.Duration(k))
	}
	start := time.Now()
	if err := a.open(path); err != nil {
		t.Fatal(err)
	}
	t.Logf("open %d topics: %v", n, time.Since(start))
	frame("map first", 1, nil)
	frame("map", 10, nil)
	frame("map pointer moved", 10, func() { tt.Move(700, 400) })
	frame("map panned", 20, func() { a.cam().X -= 40 })
	frame("map zoomed out", 10, func() { a.cam().Zoom *= 0.85 })
	frame("map zoomed out, still", 10, nil)
	a.recenter()
	a.cam().Zoom = 1
	frame("recentered", 1, nil)
	a.selectNode(last.ID)
	frame("a topic chosen", 1, nil)
	frame("chosen", 10, nil)
	a.startEdit(last.ID)
	frame("editing", 1, nil)
	frame("typing", 10, func() { tt.Type("字") })
	tt.Key(0, ui.KeyEscape)
	frame("edited", 1, nil)
	frame("after edit", 10, nil)
	tt.Key(0, ui.KeyTab)
	frame("child added", 1, nil)
	tt.Key(0, ui.KeyEscape)
	a.showView(viewOutline)
	frame("outline first", 1, nil)
	frame("outline", 10, nil)
	a.showView(viewMap)
	frame("back to the map", 1, nil)
	a.goToday()
	frame("今天 first", 1, nil)
	frame("今天", 10, nil)
	a.showProjects()
	frame("项目 first", 1, nil)
	frame("项目", 10, nil)
}

// TestStressMapKept (MINDMAP_STRESS=1) is TestStressMap's map opened by a
// launch after one that measured it: the sizes read from the cache.
func TestStressMapKept(t *testing.T) {
	if os.Getenv("MINDMAP_STRESS") == "" {
		t.Skip("MINDMAP_STRESS=1")
	}
	cache := ""
	for _, kept := range []bool{false, true} {
		a, tt := newTestApp(t)
		if cache == "" {
			cache = os.Getenv("XDG_CACHE_HOME")
		}
		t.Setenv("XDG_CACHE_HOME", cache) // the launch before's
		tt.SetSize(1440, 900)
		path := filepath.Join(a.dir, model.FileName("大导图"))
		f := model.NewFile("大导图")
		s := f.Sheets[0]
		for i := range 30 {
			top, _ := s.AddChild(s.Root.ID, fmt.Sprintf("模块 %d 的设计与实现", i))
			for j := range 10 {
				mid, _ := s.AddChild(top.ID, fmt.Sprintf("子功能 %d.%d：需求、接口和测试", i, j))
				for k := range 10 {
					s.AddChild(mid.ID, fmt.Sprintf("要点 %d.%d.%d 记一下细节", i, j, k))
				}
			}
		}
		if err := f.Save(path); err != nil {
			t.Fatal(err)
		}
		a.refreshFiles()
		if kept {
			a.loadMeasured()
			tt.Frame()
			if a.measuredKept == 0 {
				t.Fatal("nothing read")
			}
		}
		_ = a.open(path)
		start := time.Now()
		tt.Frame()
		t.Logf("kept %v: first frame %v (%d measured)", kept, time.Since(start), len(a.measured))
		a.keepMeasured(time.Now().Add(time.Hour))
	}
}
