package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Several topics chosen, of which one holds the others: Delete takes that
// one, not the child chosen last; and the root chosen with others does
// not stand for them.
func TestDeleteSelectionOfABranch(t *testing.T) {
	a, tt := newTestApp(t)
	root := a.doc.Root
	p, _ := a.doc.AddChild(root.ID, "要删的分支")
	c1, _ := a.doc.AddChild(p.ID, "甲")
	c2, _ := a.doc.AddChild(p.ID, "乙")
	a.selected = c2.ID
	a.multi = map[string]bool{p.ID: true, c1.ID: true}
	a.deleteSelection()
	tt.Frame()
	if n, _ := a.doc.Find(p.ID); n != nil {
		t.Fatal("the branch chosen stayed, and its last child went alone")
	}
	other, _ := a.doc.AddChild(root.ID, "另一个")
	a.selected = other.ID
	a.multi = map[string]bool{root.ID: true}
	if got := a.topSelection(); len(got) != 1 || got[0] != other {
		t.Fatalf("with the root chosen too: %d topics", len(got))
	}
}

// A branch is moved under a topic of another canvas of the same map.
func TestMoveToAnotherCanvas(t *testing.T) {
	a, tt := newTestApp(t)
	n, _ := a.doc.AddChild(a.doc.Root.ID, "要搬的")
	first := a.doc
	second := a.file.AddSheet(0)
	a.selected, a.multi = n.ID, nil
	a.moveToMap(a.path, second.ID, second.Root.ID)
	tt.Frame()
	if got, _ := first.Find(n.ID); got != nil {
		t.Fatal("still on the first canvas")
	}
	if got, p := second.Find(n.ID); got == nil || p != second.Root {
		t.Fatal("not under the other canvas's topic")
	}
}

// A template is of no project, whatever map it was saved from; a view
// chosen keeps the title being written.
func TestTemplateIsOfNoProject(t *testing.T) {
	a, tt := newTestApp(t)
	a.file.Project, a.file.Repo = "/code/ergora", "github.com/o/ergora"
	a.file.Baseline = &model.Baseline{Commit: "abcdef1"}
	a.file.Log = []model.LogEntry{{}}
	a.saveAsTemplate()
	files, _ := filepath.Glob(filepath.Join(templatesDir(), "*.mindmap.json"))
	if len(files) != 1 {
		t.Fatalf("templates %v", files)
	}
	f, err := model.Load(files[0])
	if err != nil || f.Project != "" || f.Repo != "" || f.Baseline != nil || len(f.Log) != 0 {
		t.Fatalf("the template is a project's: %+v (%v)", f, err)
	}
	if a.file.Project == "" {
		t.Fatal("the map itself lost its project")
	}
	_ = os.Remove(files[0])

	n, _ := a.doc.AddChild(a.doc.Root.ID, "")
	a.selected = n.ID
	a.startEdit(n.ID)
	a.editText = "写到一半的标题"
	a.showView(viewOutline)
	tt.Frame()
	if a.editing != "" || n.Title != "写到一半的标题" {
		t.Fatalf("the title being written: editing %q, title %q", a.editing, n.Title)
	}
}

// A map left, changed by another program, and opened again: ⌘Z does not
// put it back to before that change.
func TestUndoDoesNotCrossAnOutsideChange(t *testing.T) {
	a, tt := newTestApp(t)
	first := a.path
	a.mutate("", func() { a.doc.AddChild(a.doc.Root.ID, "我加的") })
	a.flush()
	a.newMap()
	tt.Frame()
	if a.path == first {
		t.Fatal("no other map opened")
	}
	f, err := model.Load(first)
	if err != nil {
		t.Fatal(err)
	}
	f.Sheets[0].AddChild(f.Sheets[0].Root.ID, "外面加的")
	if err := f.Save(first); err != nil {
		t.Fatal(err)
	}
	later := testNow.Add(time.Hour)
	os.Chtimes(first, later, later)
	if err := a.open(first); err != nil {
		t.Fatal(err)
	}
	a.undo()
	a.flush()
	f, _ = model.Load(first)
	found := false
	f.Sheets[0].Walk(func(n, _ *model.Node, _ int) bool {
		found = found || n.Title == "外面加的"
		return true
	})
	if !found {
		t.Fatal("undo took away what was added outside")
	}
}

// A task on a floating topic, made a thought, leaves the map as any other.
func TestFloatingTaskToMemo(t *testing.T) {
	a, tt := newTestApp(t)
	n := &model.Node{ID: model.NewID(), Title: "漂着的事", Task: &model.Task{Status: model.StatusTodo}, Pos: &model.Point{X: 300, Y: 40}}
	a.mutate("", func() { a.doc.Floating = append(a.doc.Floating, n) })
	a.flush()
	a.openTasks()
	tt.Frame()
	for _, it := range a.taskItems() {
		if it.node.ID == n.ID {
			a.taskToMemo(it, false)
			tt.Frame()
			a.flush()
			f, _ := model.Load(it.path)
			if f.Node(n.ID) != nil || a.file.Node(n.ID) != nil {
				t.Fatal("made a thought, and still a task of the map")
			}
			return
		}
	}
	t.Fatal("a floating topic's task is not in the lists")
}

// A map is put in the trash from its card's ··· on 项目, the pointer gone
// off the card into the menu (the card made anew without its ···); and
// one whose file is gone says so and leaves the list, as one the trash
// refuses says why, not nothing (the user's "点移到废纸篓没反应", 0.119.1).
func TestDeleteMapFromCard(t *testing.T) {
	a, tt := newTestApp(t)
	dir := filepath.Join(a.dir, "AI")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	paths := []string{filepath.Join(dir, model.FileName("新导图")), filepath.Join(dir, model.FileName("另一张"))}
	for _, p := range paths {
		if err := model.NewFile(mapName(p)).Save(p); err != nil {
			t.Fatal(err)
		}
	}
	a.refreshFiles()
	a.showProjects()
	touch()
	tt.Frame()
	trash := func(name string) {
		t.Helper()
		var card ui.Rect
		for _, in := range tt.AccessAll() {
			if in.Name == name && in.Bounds.X > 250 && in.Bounds.H > 100 {
				card = in.Bounds
			}
		}
		if card.W == 0 {
			t.Fatalf("no card of %q", name)
		}
		tt.MoveTo(ui.Point{X: card.X + 20, Y: card.Y + 20})
		tt.Frame()
		var more ui.Rect
		for _, in := range tt.AccessAll() {
			b := in.Bounds
			if in.Name == "导图菜单" && b.W > 0 && b.X > card.X && b.X < card.X+card.W && b.Y > card.Y && b.Y < card.Y+card.H {
				more = b
			}
		}
		// Pressed and not let go, as on a Mac: the menu opens as the
		// pointer goes down, and the system's menu takes the release.
		tt.Press(ui.Point{X: more.X + more.W/2, Y: more.Y + more.H/2}, 0)
		tt.MoveTo(ui.Point{X: 5, Y: 5}) // into the menu, off the card
		tt.Frame()
		if err := tt.ChooseMenuItem("移到" + trashWord()); err != nil {
			t.Fatalf("%v: menu %q", err, tt.Menu())
		}
		tt.Frame()
	}
	shown := func(name string) bool {
		for _, in := range tt.AccessAll() {
			if in.Name == name && in.Bounds.X > 250 && in.Bounds.H > 100 {
				return true
			}
		}
		return false
	}
	trash("新导图")
	if !modTime(paths[0]).IsZero() || !strings.Contains(a.notice, "移到") {
		t.Fatalf("not trashed: there %v, told %q", !modTime(paths[0]).IsZero(), a.notice)
	}
	// Shown at once, not at the next click: the card gone, its 撤销 there.
	if shown("新导图") || !tt.HasText("撤销") {
		t.Fatalf("the page shows nothing of it: card %v, 撤销 %v", shown("新导图"), tt.HasText("撤销"))
	}
	// The system's menu's release, which observed never sees.
	tt.CancelPress()
	if err := os.Remove(paths[1]); err != nil { // by another program, the list not yet read again
		t.Fatal(err)
	}
	trash("另一张")
	if !strings.Contains(a.notice, "已经不在") || slices.ContainsFunc(a.files, func(f model.FileInfo) bool { return f.Path == paths[1] }) {
		t.Fatalf("a map gone: told %q, listed %v", a.notice, a.files)
	}
}
