package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// TestPhoneTaps taps every key of a phone's pages with a finger, motion
// on and frames in time, as on a phone, and fails on a key whose tap
// changes nothing: 更多 under a topic flashed and did nothing on the
// user's phone (0.108.11). MINDMAP_TAPS=1 runs it: it taps some hundreds.
func TestPhoneTaps(t *testing.T) {
	if os.Getenv("MINDMAP_TAPS") == "" {
		t.Skip("MINDMAP_TAPS=1 taps every key")
	}
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	a, tt := newTestApp(t)
	a.noMotion = false
	const W, H = 390, 844
	tt.Resize(W, H)
	tt.SetInsets(47, 0, 34, 0)
	phoneSeed(t, a)
	ergora := filepath.Join(a.dir, model.FileName("ergora"))
	step := func(n int) {
		for range n {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	home := func() {
		tt.CloseMenu()
		a.settingsOpen, a.paletteOpen, a.historyOpen, a.templatesOpen, a.aiOpen = false, false, false, false, false
		a.cardOpen, a.fromTextOpen = false, false
		a.drawer, a.barOpen, a.panelSheet, a.tourStep = false, false, false, 0
		a.libSel, a.tasks.sel, a.homeDraft = "", "", ""
		a.goToday()
		a.tasks.view, a.tasks.onMap = tasksToday, ""
		step(30)
	}
	sign := func() string {
		cam := a.cam()
		return fmt.Sprint(strings.Join(tt.Texts(), "|"), tt.Menu(), a.selected, a.mode, a.libOpen, a.place(), a.drawer, a.panelSheet,
			a.settingsOpen, a.settingsHome, a.settingsTab, a.paletteOpen, a.aiOpen, a.barOpen, a.tasks.view, a.tasks.sel, a.libSel, a.libCat,
			cam.X, cam.Y, cam.Zoom, a.editing, a.tourStep, a.lib.Version, a.notice, a.libNeedKey, a.paletteMode, mapSteps(a))
	}
	type state struct {
		name string
		open func()
	}
	inMap := func(then func()) func() {
		return func() {
			_ = a.open(ergora)
			step(20)
			if then != nil {
				then()
			}
		}
	}
	states := []state{
		{"today", func() {}},
		{"today-day", func() { a.tasks.view = tasksDay }},
		{"projects", a.showProjects},
		{"collect", a.goCollect},
		{"drawer", func() { a.drawer = true }},
		{"task", func() { _ = tt.Click("访销订单详情页") }},
		{"clip", func() { a.goCollect(); step(10); a.libSel = a.lib.Clips[0].ID }},
		{"map", inMap(nil)},
		{"map-topic", inMap(func() { a.selectNode(a.doc.Root.Children[0].ID) })},
		{"map-panel", inMap(func() { a.selectNode(a.doc.Root.Children[0].ID); a.panelSheet = true })},
		{"outline", inMap(func() { a.showView(viewOutline) })},
		{"settings", a.openSettings},
	}
	skip := []string{"删除", "回收站", "清除", "恢复到这个版本", "下载", "安装", "重新查看", "再看一遍", "导出", "AI 拆解", "立即", "检查"}
	var dead []string
	tapped := 0
	for _, s := range states {
		home()
		s.open()
		step(30)
		type key struct {
			name string
			at   ui.Rect
		}
		var keys []key
		seen := map[string]bool{}
		for _, e := range tt.AccessAll() {
			b := e.Bounds
			switch e.Role {
			case ui.RoleGroup, ui.RoleButton, ui.RoleLink, ui.RolePopUpButton, ui.RoleMenuButton, ui.RoleTab, ui.RoleSwitch, ui.RoleCheckBox, ui.RoleRadio:
			default:
				continue
			}
			id := fmt.Sprint(e.Name, b)
			if e.Name == "" || seen[id] || e.Disabled || b.W < 4 || b.H < 4 || b.H > 120 || b.X < 0 || b.X+b.W > W || b.Y < 47 || b.Y+b.H > H-20 {
				continue
			}
			if slicesContainsAny(e.Name, skip) {
				continue
			}
			seen[id] = true
			keys = append(keys, key{e.Name, b})
		}
		for _, k := range keys {
			home()
			s.open()
			step(30)
			before := sign()
			x, y := k.at.X+k.at.W/2, k.at.Y+k.at.H/2
			tt.FingerDown(ui.Point{X: x, Y: y})
			step(4)
			tt.FingerUp(ui.Point{X: x, Y: y})
			step(30)
			tapped++
			if sign() == before {
				dead = append(dead, fmt.Sprintf("%s: %s at %.0f,%.0f", s.name, k.name, x, y))
			}
		}
	}
	t.Logf("tapped %d keys", tapped)
	for _, d := range dead {
		t.Error("a tap changed nothing: " + d)
	}
}

func slicesContainsAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// mapSteps is how many steps the open map's history holds: a tap that
// changed the map changed it.
func mapSteps(a *app) int {
	if a.hist == nil {
		return 0
	}
	return a.hist.Steps()
}

// TestPhoneDrawerTap: a finger's tap on the drawer's rows does what they
// say. The drawer is a layer over the window, outside the root's input:
// not observed, a press in it was not seen held, the views were made
// anew under the finger, and the press lost its release: 设置 and every
// row did nothing on the phone (0.117.1). A slow press is a finger's.
func TestPhoneDrawerTap(t *testing.T) {
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	a, tt := newTestApp(t)
	a.noMotion = false
	tt.Resize(390, 844)
	tt.SetInsets(47, 0, 34, 0)
	phoneSeed(t, a)
	step := func(n int) {
		for range n {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	tap := func(name string) {
		t.Helper()
		for _, e := range tt.AccessAll() {
			if e.Name == name && e.Bounds.X < drawerWidth && e.Bounds.W > 0 {
				p := ui.Point{X: e.Bounds.X + e.Bounds.W/2, Y: e.Bounds.Y + e.Bounds.H/2}
				tt.FingerDown(p)
				step(10)
				tt.FingerUp(p)
				step(30)
				return
			}
		}
		t.Fatalf("no %q in the drawer: %q", name, tt.Texts())
	}
	a.drawer = true
	step(30)
	tap("设置")
	if !a.settingsOpen || a.drawer {
		t.Fatalf("设置 tapped: settings %v, drawer %v", a.settingsOpen, a.drawer)
	}
	a.settingsOpen = false
	a.goToday()
	a.tasks.view = tasksToday
	a.drawer = true
	step(30)
	tap("最近 7 天")
	if a.tasks.view == tasksToday || a.drawer {
		t.Fatalf("最近 7 天 tapped: view %v, drawer %v", a.tasks.view, a.drawer)
	}
}
