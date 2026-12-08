package main

import (
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// TestPhoneTaps taps every key of a phone's pages with a finger, motion
// on and frames in time, as on a phone, and fails on a key whose tap
// changes nothing: 更多 under a topic flashed and did nothing on the
// user's phone (0.108.11). MINDMAP_TAPS=1 runs it, as CI's test job does.
//
// Each tap is of an app of its own, seeded anew: a tap that ticked a
// task was kept on the disk, and the taps after read it ticked, so the
// list moved from run to run (0.117.2, some twenty of a hundred lines).
// A state's keys are those its page brings, not those of 今天 under it,
// which "today" taps: a page over another leaves the keys under it in the
// tree, and a tap through the page changed nothing, rightly.
func TestPhoneTaps(t *testing.T) {
	if os.Getenv("MINDMAP_TAPS") == "" {
		t.Skip("MINDMAP_TAPS=1 taps every key")
	}
	was := onPhone
	onPhone = true
	defer func() { onPhone = was }()
	const W, H = 390, 844
	var (
		a  *app
		tt *tester
	)
	step := func(n int) {
		for range n {
			tt.Advance(16 * time.Millisecond)
			tt.Frame()
		}
	}
	// fresh is an app as a phone shows it, on 今天, seeded.
	fresh := func() {
		a, tt = newTestApp(t)
		a.noMotion = false
		tt.Resize(W, H)
		tt.SetInsets(47, 0, 34, 0)
		phoneSeed(t, a)
		a.goToday()
		a.tasks.view, a.tasks.onMap = tasksToday, ""
		step(30)
	}
	sign := func() string {
		cam := a.cam()
		// What each element shows of itself, as a choice made in a task
		// of a map not open: its words stay, its segment is chosen.
		var shown strings.Builder
		for _, e := range tt.AccessAll() {
			fmt.Fprint(&shown, e.Name, e.Value, e.Selected, e.Checked, e.Expanded, e.Current, "|")
		}
		// And the maps on the disk: a task of a map not open, changed in
		// its detail (重复 每天), changes no word shown.
		for _, f := range a.files {
			b, _ := os.ReadFile(f.Path)
			fmt.Fprint(&shown, len(b), crc32.ChecksumIEEE(b), "|")
		}
		return fmt.Sprint(shown.String(), strings.Join(tt.Texts(), "|"), tt.Menu(), a.selected, a.mode, a.libOpen, a.place(), a.drawer, a.panelSheet,
			a.settingsOpen, a.settingsHome, a.settingsTab, a.paletteOpen, a.aiOpen, a.barOpen, a.tasks.view, a.tasks.sel, a.libSel, a.libCat,
			cam.X, cam.Y, cam.Zoom, a.editing, a.tourStep, a.lib.Version, a.notice, a.libNeedKey, a.paletteMode, mapSteps(a))
	}
	// under is the state whose page lies under this one's: its keys are
	// tapped there, not through the page over them.
	type state struct {
		name, under string
		open        func()
	}
	inMap := func(then func()) func() {
		return func() {
			_ = a.open(filepath.Join(a.dir, model.FileName("ergora")))
			step(20)
			if then != nil {
				then()
			}
		}
	}
	states := []state{
		{"today", "", func() {}},
		{"today-day", "today", func() { a.tasks.view = tasksDay }},
		{"projects", "today", func() { a.showProjects() }},
		{"collect", "today", func() { a.goCollect() }},
		{"drawer", "today", func() { a.drawer = true }},
		{"task", "today", func() { _ = tt.Click("访销订单详情页") }},
		{"clip", "collect", func() { a.goCollect(); step(10); a.libSel = a.lib.Clips[0].ID }},
		{"map", "today", inMap(nil)},
		{"map-topic", "map", inMap(func() { a.selectNode(a.doc.Root.Children[0].ID) })},
		{"map-panel", "map-topic", inMap(func() { a.selectNode(a.doc.Root.Children[0].ID); a.panelSheet = true })},
		{"outline", "map", inMap(func() { a.showView(viewOutline) })},
		{"settings", "today", func() { a.openSettings() }},
	}
	skip := []string{"删除", "回收站", "清除", "恢复到这个版本", "下载", "安装", "重新查看", "再看一遍", "导出", "AI 拆解", "立即", "检查"}
	type key struct {
		name string
		at   ui.Rect
	}
	keysOf := func() []key {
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
		// What holds other keys (the bar of 主题操作) is tapped in them:
		// its middle is the room between two.
		var out []key
		for _, k := range keys {
			holds := false
			for _, o := range keys {
				holds = holds || o != k && o.at.X >= k.at.X && o.at.Y >= k.at.Y && o.at.X+o.at.W <= k.at.X+k.at.W && o.at.Y+o.at.H <= k.at.Y+k.at.H
			}
			if !holds {
				out = append(out, k)
			}
		}
		return out
	}
	keysIn := map[string]map[string]bool{} // by name: a page under another is laid out anew (收集's chips moved up under a clip)
	var dead []string
	tapped := 0
	for _, s := range states {
		if o := os.Getenv("STATE"); o != "" && o != s.name {
			continue
		}
		fresh()
		s.open()
		step(30)
		keysIn[s.name] = map[string]bool{}
		for _, k := range keysOf() {
			keysIn[s.name][k.name] = true
			if keysIn[s.under][k.name] {
				continue // the page's under this one, tapped there
			}
			if _, ok := rightly[s.name+": "+k.name]; ok || countShown.MatchString(k.name) {
				continue
			}
			if o := os.Getenv("ONLY"); o != "" && !strings.Contains(o, "<"+k.name+">") {
				continue
			}
			fresh()
			s.open()
			step(30)
			before := sign()
			x, y := k.at.X+k.at.W/2, k.at.Y+k.at.H/2
			tt.FingerDown(ui.Point{X: x, Y: y})
			step(4)
			tt.FingerUp(ui.Point{X: x, Y: y})
			step(30)
			tapped++
			if os.Getenv("STATE") != "" {
				t.Logf("tap %q changed %v", k.name, sign() != before)
			}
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

// countShown is a count a page shows, which a tap leaves be (3 要做, 4 张导图).
var countShown = regexp.MustCompile(`^\d+ (件要做，做完 \d+ 件|要做|做完|逾期|条|条随记|条未整理|张导图|件要做|件做完)$`)

// rightly are the keys of the sweep whose tap changes nothing, and why:
// each looked at on its page (0.117.3).
var rightly = map[string]string{
	"today: 列表或日程 列表":     "the view shown",
	"today-day: 列表或日程 日程": "the view shown",
	"today: 今天":           "the place shown",
	"today-day: 10月10日":   "the day shown",
	"collect: 全部":         "the kind shown",
	"task: 状态 待做":         "the status the task has",
	"task: 优先级 无":         "the priority the task has",
	"task: 时间 全天":         "the time the task has, a choice among its words since 0.118.3",
	"map: ergora":         "the topic chosen, the root as a map opens",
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

// TestPhoneMenusByFinger: a key with a menu opens it to a finger's tap on
// a phone, and its item does what it says, the finger held some frames as
// a finger is. A phone's menus are drawn in the window: Menu's was closed
// by its key made anew as the tap let go, so 新建, every ⋯ and ▾ did
// nothing (withMenu); and a press on a row was not seen held, the views
// were made anew under it and the row with them, so no item did anything
// but to a click of one frame, 更多's too (menuShows; 0.117.3).
func TestPhoneMenusByFinger(t *testing.T) {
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
	tapAt := func(p ui.Point) {
		tt.FingerDown(p)
		step(6)
		tt.FingerUp(p)
		step(30)
	}
	tap := func(name string) {
		t.Helper()
		for _, e := range tt.AccessAll() {
			if e.Name == name && e.Bounds.W > 0 {
				tapAt(ui.Point{X: e.Bounds.X + e.Bounds.W/2, Y: e.Bounds.Y + e.Bounds.H/2})
				return
			}
		}
		t.Fatalf("no %q: %q", name, tt.Texts())
	}
	a.showProjects()
	step(30)
	maps := len(a.files)
	tap("新建")
	if m := tt.Menu(); !slices.Contains(m, "新建导图") {
		t.Fatalf("新建 tapped: menu %q", m)
	}
	tap("新建导图")
	if len(a.files) != maps+1 || len(tt.Menu()) > 0 {
		t.Fatalf("新建导图 tapped: maps %d → %d, menu %q", maps, len(a.files), tt.Menu())
	}

	// 更多 of a topic, made a menu in the window at 0.108.
	_ = a.open(filepath.Join(a.dir, model.FileName("ergora")))
	step(30)
	id := a.doc.Root.Children[0].ID
	a.selectNode(id)
	step(30)
	tap("更多")
	tap("折叠下级")
	if n, _ := a.doc.Find(id); !n.Collapsed || len(tt.Menu()) > 0 {
		t.Fatalf("折叠下级 tapped: collapsed %v, menu %q", n.Collapsed, tt.Menu())
	}

	// A menu tapped away from goes, and the views are made anew again.
	tap("切换导图")
	if len(tt.Menu()) == 0 {
		t.Fatal("切换导图 tapped: no menu")
	}
	tapAt(ui.Point{X: 195, Y: 600})
	if len(tt.Menu()) > 0 || held() {
		t.Fatalf("tapped away: menu %q, held %v", tt.Menu(), held())
	}
	a.showProjects()
	touch()
	step(30)
	if a.place() != placeMaps || !tt.HasText("一张导图就是一个项目") {
		t.Fatalf("the views were not made anew after the menu: %q", tt.Texts())
	}
}
