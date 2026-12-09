package main

import (
	"slices"
	"strings"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// mutate changes the map, recording the state before for undo. Edits with
// the same non-empty key one after another, as the keys typed into one
// field or the moves of one drag, make one step: until the pointer is
// pressed again or the field is left (stepEnds), so that two drags of a
// thing, or a title written, left and written again, are two.
func (a *app) mutate(key string, fn func()) {

	if a.doc == nil {
		return
	}
	step := key == "" || key != a.lastEdit
	if step {
		a.hist.Record(a.state())
		// What the topics say now, to tell after the change which of them
		// it changed (model.Prints): taken again only when the file is
		// another, or changed by another way than this.
		if a.printsOf != a.file || a.printsAt != a.edits {
			a.prints = model.PrintsOf(a.file)
		}
	}
	a.lastEdit = key
	sums := a.summarized()
	roots := a.file.SheetRoots()
	fn()
	a.file.FollowRoots(roots) // a canvas named after its central topic stays so
	a.dirty = true
	a.changed = a.now()
	a.edits++
	a.settleSummaries(sums)
	if step {
		// Once a step, not a key: the next keys of a step are of the
		// topics its first changed, a title's letters of that title.
		a.stepTopics = a.prints.Stamp(a.file, a.changed)
		a.printsOf, a.printsAt = a.file, a.edits
	} else {
		at := a.changed.Truncate(time.Second)
		for _, n := range a.stepTopics {
			n.Changed = at
		}
	}
}

func (a *app) undo() {
	if s, ok := a.hist.Undo(a.state()); ok {
		a.restoreStep(s)
		a.dirty, a.changed = true, a.now()
		a.movesFollow() // a branch moved to another map is taken out of it
	}
}

func (a *app) redo() {
	if s, ok := a.hist.Redo(a.state()); ok {
		a.restoreStep(s)
		a.dirty, a.changed = true, a.now()
		a.movesFollow()
	}
}

func (a *app) state() model.State {
	return model.State{File: a.file, Sheet: a.doc.ID, Selected: a.selected}
}

// restoreStep shows a step of the history undone or made again, in the
// file shown (Adopt): its topics the same things, a topic's row is made
// anew only if the step changed it, not the whole window with every topic
// (0.119.1).
func (a *app) restoreStep(s model.State) {
	if a.file != nil && s.File != nil {
		a.file.Adopt(s.File)
		s.File = a.file
	}
	a.restore(s)
}

// restore shows a state of the history, or a file read again.
func (a *app) restore(s model.State) {
	defer wrote(inMap)
	a.edits++
	a.file, a.doc = s.File, nil
	a.healSummaries(true) // of a file read again, or a merge's
	a.editing, a.lastEdit = "", ""
	if d, _ := a.file.Sheet(s.Sheet); d == nil {
		s.Sheet = a.file.Sheets[0].ID
	}
	a.showSheet(s.Sheet)
	if n, _ := a.doc.Find(s.Selected); n != nil {
		a.selected = s.Selected
	}
}

// selectedNode returns the selected node and its parent.
func (a *app) selectedNode() (n, parent *model.Node) {
	if a.doc == nil {
		return nil, nil
	}
	return a.doc.Find(a.selected)
}

// selectNode selects a node, opening the nodes above it, and scrolls it
// into view.
func (a *app) selectNode(id string) {
	if a.doc == nil {
		return
	}
	path := a.doc.Path(id)
	if path == nil {
		return
	}
	for _, n := range path[:len(path)-1] {
		n.Collapsed = false
	}
	a.selected, a.reveal = id, true
}

func (a *app) startEdit(id string) {
	n, _ := a.doc.Find(id)
	if n == nil {
		return
	}
	a.selected, a.editing, a.editText, a.editFocus, a.editW, a.editComposing = id, id, n.Title, false, 0, false
	if n.Title == "新主题" || n.Title == "中心主题" || n.Title == "新导图" || strings.HasPrefix(n.Title, "新导图 ") {
		a.editText = "" // a title given for now: typing starts it afresh, the old one kept if none is typed
	}
	a.reveal = true
}

// commitEdit keeps the title typed on the canvas.
func (a *app) commitEdit() {
	id := a.editing
	a.editing = ""
	n, _ := a.doc.Find(id)
	if n == nil {
		return
	}
	// A #word is words of the title unless made a tag as it was written
	// (takeTitleTag): no rule turns it into one here.
	title := strings.TrimRight(a.editText, " 　") // a space left where a #word was taken
	if title == "" {
		title = cmpOr(n.Title, "新主题")
	}
	if title != n.Title {
		a.mutate("", func() { n.Title = title })
	}
	a.canvas.Focus()
}

func (a *app) cancelEdit() {
	a.editing = ""
	a.canvas.Focus()
}

func (a *app) addChild() {
	if a.doc == nil {
		return
	}
	var n *model.Node
	a.mutate("", func() { n, _ = a.doc.AddChild(a.selected, "") })
	if n != nil {
		a.startEdit(n.ID)
	}
}

func (a *app) addSibling() {
	a.addSiblingAt(true)
}

// addSiblingAt adds a node after the one selected, or before it.
func (a *app) addSiblingAt(after bool) {
	if a.doc == nil {
		return
	}
	var n *model.Node
	a.mutate("", func() {
		if after {
			n, _ = a.doc.AddSibling(a.selected, "")
		} else {
			n, _ = a.doc.AddSiblingBefore(a.selected, "")
		}
	})
	if n != nil {
		a.startEdit(n.ID)
	}
}

func (a *app) deleteSelected() {
	if n, p := a.selectedNode(); n == nil || p == nil && !a.doc.IsFloating(n.ID) {
		return // the root stays
	}
	a.mutate("", func() {
		if next, err := a.doc.Delete(a.selected); err == nil {
			a.selected = next
		}
	})
	a.reveal = true
}

func (a *app) toggleCollapse(id string) {
	n, _ := a.doc.Find(id)
	if n == nil || len(n.Children) == 0 {
		return
	}
	a.mutate("", func() { n.Collapsed = !n.Collapsed })
}

func (a *app) toggleTask(n *model.Node) {
	a.mutate("", func() {
		if n.Task == nil {
			n.Task = &model.Task{Status: model.StatusTodo}
		} else {
			n.DropTask()
		}
	})
}

func (a *app) setStatus(n *model.Node, s model.Status) {
	a.mutate("", func() { n.SetStatus(s, a.now()) })
}

// moveNode puts a dragged node under another, as its last child.
func (a *app) moveNode(id, parent string) {
	if id == parent || a.doc == nil {
		return
	}
	n, _ := a.doc.Find(id)
	if n == nil || n.Contains(parent) {
		return
	}
	a.mutate("", func() { _ = a.doc.Move(id, parent, -1) })
	a.selectNode(id)
}

// placeNode puts a dragged node next to another, before or after it,
// among that node's siblings.
func (a *app) placeNode(id, by string, after bool) {
	if id == by || a.doc == nil {
		return
	}
	n, _ := a.doc.Find(id)
	b, p := a.doc.Find(by)
	if n == nil || b == nil || p == nil || n.Contains(by) {
		return
	}
	i := slices.Index(p.Children, b)
	if after {
		i++
	}
	a.mutate("", func() { _ = a.doc.Move(id, p.ID, i) })
	a.selectNode(id)
}

// Keyboard navigation on the canvas.

func (a *app) navParent() {
	if n, p := a.selectedNode(); p != nil && n != a.shownRoot() {
		a.selectNode(p.ID)
	}
}

func (a *app) navChild() {
	n, _ := a.selectedNode()
	if n == nil || len(n.Children) == 0 {
		return
	}
	if n.Collapsed {
		a.mutate("", func() { n.Collapsed = false })
	}
	a.selectNode(n.Children[0].ID)
}

// navSide handles Left (left true) and Right: toward the root goes to the
// parent, away from it to the first child. From the root, it goes to the
// first branch on that side.
func (a *app) navSide(left bool) {
	n, p := a.selectedNode()
	if n == nil {
		return
	}
	if p == nil || n == a.shownRoot() {
		for _, c := range n.Children {
			if a.boxes.Left[c.ID] == left {
				a.selectNode(c.ID)
				return
			}
		}
		if n.Collapsed && !left {
			a.navChild()
		}
		return
	}
	if a.boxes.Left[n.ID] == left {
		a.navChild()
	} else {
		a.navParent()
	}
}

// navSibling moves the selection by delta among the nodes shown at the
// same depth, from top to bottom, so it goes on into cousins.
func (a *app) navSibling(delta int) {
	if a.doc == nil {
		return
	}
	var depthOf int
	var row []string
	shown := a.shownDoc()
	shown.Walk(func(n, _ *model.Node, depth int) bool {
		if n.ID == a.selected {
			depthOf = depth
		}
		return true
	})
	var walk func(n *model.Node, depth int)
	left := a.boxes.Left[a.selected]
	walk = func(n *model.Node, depth int) {
		if depth == depthOf {
			if a.boxes.Left[n.ID] == left { // stay on the selected node's side
				row = append(row, n.ID)
			}
			return
		}
		if n.Collapsed {
			return
		}
		for _, c := range n.Children {
			walk(c, depth+1)
		}
	}
	walk(shown.Root, 0)
	i := slices.Index(row, a.selected)
	if j := i + delta; i >= 0 && j >= 0 && j < len(row) {
		a.selectNode(row[j])
	}
}

func (a *app) shiftSelected(delta int) {
	if _, p := a.selectedNode(); p == nil {
		return
	}
	a.mutate("", func() { _ = a.doc.Shift(a.selected, delta) })
	a.reveal = true
}
