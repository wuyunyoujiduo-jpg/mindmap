package main

import (
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The work of each common action, counted (0.119, MyGo 1.0's way: "the
// cost of a frame follows what changed, not how many elements are in the
// window", docs/ui/performance.md). Before 0.119 every input made the
// whole window anew through the bridge: on a map of 200 topics a click
// made 358 elements, a letter of a title 1050, of a note 370, and reused
// none. max is the most an action may make and shape (some half again
// over what it makes now); MINDMAP_BUDGET=1 prints the table, =why what
// was made anew and what touched.

type cost struct {
	rebuilds, made, shaped, painted, reused int
}

func (c cost) String() string {
	return fmt.Sprintf("rebuilds %d  made %4d  shaped %4d  painted %4d  reused %4d", c.rebuilds, c.made, c.shaped, c.painted, c.reused)
}

// costOf counts what do makes the window do.
func costOf(tt *tester, do func()) cost {
	before, r0 := tt.Stats(), redraw.Peek()
	do()
	after := tt.Stats()
	return cost{redraw.Peek() - r0, after.Made - before.Made, after.Shaped - before.Shaped, after.Painted - before.Painted, after.Reused - before.Reused}
}

// budgetMap is a map of some 200 topics, open on the canvas.
func budgetMap(t *testing.T) (*app, *tester) {
	t.Helper()
	a, tt := newTestApp(t)
	f := model.NewFile("预算")
	root := f.Sheets[0].Root
	for b := range 10 {
		branch := model.NewNode(fmt.Sprintf("分支 %d", b))
		for k := range 18 {
			n := model.NewNode(fmt.Sprintf("主题 %d-%d 写几个字", b, k))
			if k == 0 {
				n.Note = "一段备注"
			}
			branch.Children = append(branch.Children, n)
		}
		root.Children = append(root.Children, branch)
	}
	path := a.dir + "/预算.mindmap.json"
	if err := f.Save(path); err != nil {
		t.Fatal(err)
	}
	a.refreshFiles()
	a.foldersTouched() // as a running app has them: its saves are noted, not read anew
	if err := a.open(path); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		tt.Frame()
	}
	return a, tt
}

func TestActionBudgets(t *testing.T) {
	a, tt := budgetMap(t)
	type action struct {
		name string
		do   func()
		max  cost // made and shaped at most; zero: not yet held to one
	}
	topic := func(title string) ui.Point {
		el, ok := tt.Find(title)
		if !ok {
			t.Fatalf("no %q: %q", title, tt.Texts())
		}
		return ui.Point{X: el.X + el.W/2, Y: el.Y + el.H/2}
	}
	// later lets the time go by, as the ticks see it.
	at := a.now()
	a.now = func() time.Time { return at }
	rescanned := false // the save's row read the maps' list anew
	later := func(d time.Duration) {
		at = at.Add(d)
		tt.Advance(d)
		nudge()
		tt.Frame()
	}
	actions := []action{
		{"nothing changed (touch)", func() { touch(); tt.Frame() }, cost{}},
		{"pointer onto a topic", func() { tt.MoveTo(topic("主题 2-3 写几个字")) }, cost{}},
		{"click a topic", func() { tt.ClickAt(topic("主题 2-4 写几个字")) }, cost{made: 160, shaped: 40}},
		{"type a letter in its title", func() {
			a.startEdit(a.selected)
			tt.Frame()
			tt.Type("x")
		}, cost{made: 200, shaped: 50}},
		{"Escape", func() { tt.Key(0, ui.KeyEscape) }, cost{made: 160, shaped: 40}},
		{"open a note", func() { // by its mark, as the user does (noteMark)
			el, _ := tt.Find("主题 2-0 写几个字")
			for range 20 { // scrolled into view
				if el.Y > 150 && el.Y < 600 {
					break
				}
				dy := float32(-60)
				if el.Y > 600 {
					dy = 60
				}
				tt.Scroll(ui.Point{X: 700, Y: 400}, 0, dy)
				el, _ = tt.Find("主题 2-0 写几个字")
			}
			for dx := float32(10); a.noteEditing == "" && dx < 50; dx += 4 { // its mark, at its right end
				tt.ClickAt(ui.Point{X: el.X + el.W - dx, Y: el.Y + el.H/2})
			}
			if a.noteEditing == "" {
				t.Fatalf("no note open: %+v", el)
			}
			tt.Frame() // the frame the app makes next: its editor's focus told
		}, cost{}},
		{"type a letter in the note", func() { tt.Type("y") }, cost{made: 200, shaped: 50}},
		{"type another in the note", func() { tt.Type("y") }, cost{made: 160, shaped: 40}},
		{"close the note", func() { tt.Key(0, ui.KeyEscape) }, cost{made: 120, shaped: 35}},
		{"scroll the canvas", func() { tt.Scroll(ui.Point{X: 700, Y: 400}, 0, 40) }, cost{made: 80, shaped: 20}},
		{"Tab: a child topic", func() {
			tt.ClickAt(topic("主题 2-4 写几个字"))
			tt.Key(0, ui.KeyTab)
		}, cost{made: 300, shaped: 80}},
		{"type its title", func() { tt.Type("子") }, cost{}},
		{"Enter: kept", func() { tt.Key(0, ui.KeyEnter) }, cost{made: 200, shaped: 50}},
		{"the save after a pause", func() {
			if !a.dirty {
				t.Fatal("nothing to save")
			}
			// The folders as a running app has them. On Windows the
			// folders' times, at times, still changed after (CI, twice):
			// the save read the maps' list anew, as it is to for a folder
			// written in by something else, and all is made anew. The
			// budget is of a save noted in the list (noteSaved).
			a.foldersTouched()
			scans := a.memo.scans
			later(autosaveDelay + time.Millisecond)
			if a.dirty {
				t.Fatal("not saved")
			}
			if rescanned = a.memo.scans != scans; rescanned {
				t.Log("the save read the maps' list anew: a folder's time changed, not held to the budget")
			}
		}, cost{made: 160, shaped: 40}},
		// The map's first save moves it to the head of the maps' list,
		// and the tasks of a day with it: gathered again at the next look.
		{"the tick after it", func() { later(2 * time.Second) }, cost{}},
		{"a tick at rest", func() { later(2 * time.Second) }, cost{made: 1, shaped: 1}},
		{"Enter: a sibling", func() { tt.Key(0, ui.KeyEnter) }, cost{}},
		{"Escape again", func() { tt.Key(0, ui.KeyEscape) }, cost{}},
		{"undo", func() { tt.Key(ui.Cmd, ui.KeyZ) }, cost{}},
		{"drag a topic", func() {
			p := topic("主题 2-3 写几个字")
			tt.Drag(p, ui.Point{X: p.X + 60, Y: p.Y + 80})
		}, cost{}},
		{"open the bar", func() { a.openBar(); touch(); tt.Frame(); tt.Frame() }, cost{}},
		{"type a letter in the bar", func() {
			tt.Type("z")
			if !strings.HasSuffix(a.homeDraft, "z") {
				t.Errorf("the bar has %q, focus %v", a.homeDraft, focusKey())
			}
		}, cost{made: 100, shaped: 25}},
		{"close the bar", func() { tt.Key(0, ui.KeyEscape) }, cost{}},
		{"go to 大纲", func() { a.mode = viewOutline; touch(); tt.Frame() }, cost{}},
		{"click a line of 大纲", func() { tt.ClickAt(topic("大纲 主题 0-4 写几个字")) }, cost{}},
		{"type a letter in 大纲", func() { tt.Type("w") }, cost{made: 100, shaped: 25}},
		{"go to 导图", func() { a.mode = viewMap; touch(); tt.Frame() }, cost{}},
		{"go to 今天", func() {
			a.flush() // the map's edits kept: no save to come in the actions after
			a.goToday()
			touch()
			tt.Frame()
		}, cost{}},
		{"click 今天's line", func() {
			if err := tt.Click("添加任务"); err != nil {
				t.Fatal(err)
			}
		}, cost{}},
		{"type a letter in 今天's line", func() { tt.Type("v") }, cost{made: 160, shaped: 40}},
		{"open a clip", func() {
			for i := range 300 {
				if _, err := a.addClipText("一条收集 "+strconv.Itoa(i)+" 写了几句话，长一点", "手动"); err != nil {
					t.Fatal(err)
				}
			}
			cl, err := a.addClipText("登录接口要改", "手动")
			if err != nil {
				t.Fatal(err)
			}
			a.showClip(cl.ID)
			touch()
			tt.Frame()
			if err := tt.Click("资料内容"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
		}, cost{}},
		{"type a letter in the clip", func() { tt.Type("u") }, cost{made: 120, shaped: 30}}, // beside 300 clips
		{"go to 收集", func() { a.showLibrary(); touch(); tt.Frame() }, cost{}},
		{"go to 项目", func() { a.showProjects(); touch(); tt.Frame() }, cost{}},
		// A nudge with nothing changed, as a key or a hover elsewhere: the
		// page was made anew at each, 76 elements on 项目, 74 on 看板 (0.119.3).
		{"a nudge on 项目", func() { nudge(); tt.Frame() }, cost{made: 1, shaped: 1}},
		// Its ⋯ shows by a style (groupMore): the page of cards was made
		// anew as the pointer came onto one.
		{"pointer onto a card on 项目", func() {
			for _, in := range tt.AccessAll() {
				if in.Name == "预算" && in.Bounds.H > 100 {
					tt.MoveTo(in.Bounds.Center())
					tt.Frame()
					return
				}
			}
			t.Fatal("no card of 预算 on 项目")
		}, cost{made: 1, shaped: 1}},
		{"go to 看板", func() { a.libOpen = false; a.mode = viewBoard; touch(); tt.Frame() }, cost{}},
		{"a nudge on 看板", func() { nudge(); tt.Frame() }, cost{made: 1, shaped: 1}},
		{"go to 概览", func() { a.mode = viewOverview; touch(); tt.Frame() }, cost{}},
		{"a nudge on 概览", func() { nudge(); tt.Frame() }, cost{made: 1, shaped: 1}},
	}
	var out strings.Builder
	why := os.Getenv("MINDMAP_BUDGET") == "why" // what touched, and which parts were made anew
	var touched []string
	if why {
		touchTrace = func() {
			pcs := make([]uintptr, 4)
			n := runtime.Callers(3, pcs)
			f, _ := runtime.CallersFrames(pcs[:n]).Next()
			touched = append(touched, fmt.Sprintf("%s:%d", f.Function, f.Line))
		}
		markTrace = func(fields []string) { touched = append(touched, "fields "+strings.Join(fields, ",")) }
		defer func() { touchTrace, markTrace = nil, nil }()
	}
	for _, ac := range actions {
		before := maps.Clone(builds)
		touched = nil
		c := costOf(tt, ac.do)
		fmt.Fprintf(&out, "%-28s %s\n", ac.name, c)
		if why {
			var parts []string
			rows := 0
			for k, v := range builds {
				switch {
				case v == before[k]:
				case strings.Contains(k, "/row:"):
					rows++
				default:
					parts = append(parts, k)
				}
			}
			slices.Sort(parts)
			fmt.Fprintf(&out, "    made anew: %s, %d rows\n    touched by: %s\n", strings.Join(parts, " "), rows, strings.Join(touched, " "))
		}
		if rescanned {
			rescanned = false
			continue
		}
		if ac.max != (cost{}) && (c.made > ac.max.made || c.shaped > ac.max.shaped) {
			t.Errorf("%s: %s, at most made %d shaped %d", ac.name, c, ac.max.made, ac.max.shaped)
		}
	}
	if os.Getenv("MINDMAP_BUDGET") != "" {
		fmt.Print(out.String())
	}
	// What the views read of a signal, they follow, or read once on
	// purpose (ui.Untrack): MyGo's check, which the real app logs.
	if u := tt.Untracked(); len(u) > 0 {
		slices.Sort(u)
		t.Errorf("read outside any binding: %q", slices.Compact(u))
	}
}

// ⌘Z undoes one step of the map whether the canvas has the focus or
// nothing has: after Escape on the canvas nothing had, and it did nothing
// (0.119); with the canvas's own key and the window's, not two.
func TestUndoWhereverTheFocus(t *testing.T) {
	a, tt := budgetMap(t)
	el, _ := tt.Find("主题 2-4 写几个字")
	tt.ClickAt(ui.Point{X: el.X + el.W/2, Y: el.Y + el.H/2})
	n, _ := a.selectedNode()
	for _, title := range []string{"一", "二"} {
		a.mutate(n.ID, func() { n.Title = title })
		a.lastEdit = "" // each a step of its own
		tt.Frame()
	}
	if f := fmt.Sprint(focusKey()); !strings.HasPrefix(f, "[canvas") {
		t.Fatalf("the canvas has not the focus: %v", f)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if n, _ = a.selectedNode(); n == nil || n.Title != "一" {
		t.Fatalf("one ⌘Z on the canvas: %v", n)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Cmd, ui.KeyZ)
	if n, _ = a.doc.Find(n.ID); n == nil || n.Title != "主题 2-4 写几个字" {
		t.Fatalf("⌘Z after Escape: %v", n)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	if n, _ = a.doc.Find(n.ID); n == nil || n.Title != "一" {
		t.Fatalf("⇧⌘Z: %v", n)
	}
}
