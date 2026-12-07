package main

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// outlineBlockFocus is the focus of the outline while lines are selected
// whole: the column of lines, which takes their keys.
const outlineBlockFocus = "outline-block"

// outlineRow is a node shown in the outline, with its depth.
type outlineRow struct {
	node    *model.Node
	depth   int
	summary bool // the topic of its parent's summary
	branch  int  // of a main topic: which of them it is, for its color
}

// outlineRows lists the nodes below the root that the outline shows, in
// order: those under a folded node are left out. A summary's topic comes
// after the children it sums up, at their depth.
func outlineRows(d *model.Document) []outlineRow {
	var rows []outlineRow
	var walk func(n *model.Node, depth int)
	walk = func(n *model.Node, depth int) {
		for i, c := range n.Children {
			rows = append(rows, outlineRow{node: c, depth: depth, branch: i})
			if !c.Collapsed {
				walk(c, depth+1)
			}
		}
		if t := n.SummaryTopic(); t != nil && len(n.Children) > 0 {
			rows = append(rows, outlineRow{node: t, depth: depth, summary: true})
			if !t.Collapsed {
				walk(t, depth+1)
			}
		}
	}
	walk(d.Root, 0)
	return rows
}

// outlineView shows the canvas as text: the root as a heading and every
// node as a line under it, indented by its depth. Its keys edit the tree:
// Enter adds a line, Tab and Shift+Tab indent and outdent, Backspace on an
// empty line deletes it, and the arrows move between lines. Dragging across
// lines, or Shift and the arrows, selects lines whole, which copy as an
// outline, nested as they are.
//
// It is a list (ui.List), which builds the lines in and near the view and
// no others: built every one at every frame, an outline of five thousand
// lines took an eighth of a second a frame. The heading is the list's
// first row. The line with the focus stays built when it is scrolled away
// (the list sees to that), and a line the focus is sent to that is not
// built is scrolled to, where the focus finds it.
func (a *app) outlineView() {
	rows := outlineRows(a.doc)
	if a.outlineBlock && (a.outlineIndex(rows, a.outlineAnchor) < 0 || a.outlineIndex(rows, a.outlineEnd) < 0) {
		a.outlineBlock = false // lines deleted, or folded away
	}
	// Where the lines were drawn: those built in the last frame, and no
	// others.
	was := a.outlineRowAt
	a.outlineRowAt = make(map[string]ui.Rect, len(was))
	st := a.outlineList(a.doc.ID)
	if f := a.outlineFocus; f != a.outlineFocusWas {
		a.outlineFocusWas = f
		if _, built := was[f]; !built && f != "" && f != outlineBlockFocus {
			if i := a.outlineIndex(rows, f); i >= 0 {
				st.ScrollIntoView(i + 1)
			} else if f == a.doc.Root.ID {
				st.ScrollIntoView(0)
			}
		}
	}
	root := a.doc.Root
	// TODO(mygo 1.0): ItemKey is gone: a collection's key is its second argument (ui.List(items, key, row))
	list := ui.List(st, len(rows)+1).Key("outline:"+a.doc.ID).Style(s.Grow(1), s.Padding(32, 0), s.Gap(4)).ObserveInput(a.stepEnds).
		ItemKey(func(i int) any {
			if i == 0 {
				return root.ID
			}
			return rows[i-1].node.ID
		}).
		FocusBind(&a.outlineFocus, outlineBlockFocus).Label("大纲")
	a.outlineBlockKeys(list, rows)
	// Where the pointer is, in the window, which a line dragged from
	// selects to: the list sees it move over the other lines.
	// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
	if _, y, ok := list.PointerPosition(); ok {
		a.outlineDragY = list.Bounds().Y + y
	}
	a.outlineDragSeen = false
	// TODO(mygo 1.0): .Rows is not in 1.0: see docs/ui/migration.md
	list.Rows(func(r ui.ListRow) {
		c := r.Context
		// The lines are a column in the page's middle, as wide as reads
		// well, each row its part of it.
		ui.Box(c).Style(s.Width(s.Fill)).Children(func() {
			side := float32(40)
			if narrowLayout {
				side = pagePad()
			}
			ui.Column(c).Style(s.Padding(0, side), s.Gap(4), s.MaxWidth(860), s.Margin(0, s.AutoMargin), s.Width(s.Fill)).Children(func() {
				if r.Index == 0 {
					a.outlineHead(c, len(rows) == 0)
					return
				}
				a.outlineLine(c.Key(rows[r.Index-1].node.ID), rows, r.Index-1)
			})
		})
	})
	a.outlineDrag(rows)
	if narrowLayout {
		a.outlineKeys()
	}
}

// outlineKeys are, on a phone, the outline's keys of a keyboard that has
// none of them: a row over the keyboard while a line is written in, to
// put it out or in, up or down among its own, make it a task, and be done
// (Shift-Tab, Tab, ⌘↑, ⌘↓ beside the page).
func (a *app) outlineKeys() {
	c := ui.Current()
	n, _ := a.doc.Find(a.outlineFocus)
	if n == nil || n == a.doc.Root {
		return
	}
	t := c.Theme()
	id := n.ID
	step := func(fn func()) {
		a.later(func() { a.mutate("", fn); a.outlineFocus = id })
	}
	ui.Row().Key("outline-keys").Style(s.Height(48), s.Padding(0, 12, 0, 6), s.Gap(2), s.Align(s.Center), s.NoShrink(true), s.Width(s.Fill), s.Background(ground(t)), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Label("大纲的键").Children(func() {
		key := func(label string, ic icon, do func()) {
			iconButton(ic, label, label, 44, true).OnClick(func() {
				do()
			})
		}
		key("反缩进", iconBack, func() { step(func() { _ = a.doc.Outdent(id) }) })
		key("缩进", iconForward, func() { step(func() { _ = a.doc.Indent(id) }) })
		key("上移", iconUp, func() { step(func() { _ = a.doc.Shift(id, -1) }) })
		key("下移", iconDown, func() { step(func() { _ = a.doc.Shift(id, 1) }) })
		task := "设为任务" // as the canvas's bar says it: a key that took a task off, named as one to make
		if n.Task != nil {
			task = "取消任务"
		}
		key(task, iconCheck, func() { a.later(func() { a.toggleTask(n); a.outlineFocus = id }) })
		ui.Spacer()
		// TODO(mygo 1.0): this handler changes a.outlineFocus, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		accentButton("完成", "写完了，收起键盘").OnClick(func() {
			a.outlineFocus = ""
		})
	})
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// outlineList is the list of a canvas's outline: where it is scrolled to,
// each canvas its own.
func (a *app) outlineList(id string) *ui.ListState {
	if a.outlineLists == nil || len(a.outlineLists) > 64 && a.outlineLists[id] == nil { // of canvases long left
		a.outlineLists = map[string]*ui.ListState{}
	}
	if a.outlineLists[id] == nil {
		a.outlineLists[id] = &ui.ListState{}
	}
	return a.outlineLists[id]
}

// outlineHead is the outline's first row: the root as a heading, and,
// with no line under it, how to write the first.
func (a *app) outlineHead(empty bool) {
	root := a.doc.Root
	title := root.Title
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	head := ui.Box().Style(s.Padding(0, 0, 4))
	head.Children(func() {
		// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep title in a *ui.Signal and pass it
		in := ui.TextInputBase(&title).
			Placeholder("中心主题").Key("outline-root").Style(s.FontSize(26), s.FontWeight(700), s.LetterSpacing(-0.7), s.Width(s.Fill)).
			FocusBind(&a.outlineFocus, root.ID)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if in.Changed() {
			a.mutate("title:"+root.ID, func() { root.Title = title })
		}
		if in.Focused() {
			a.selected = root.ID
		}
		// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		if in.Submitted() || in.Shortcut(0, ui.KeyDown) {
			if len(root.Children) == 0 {
				a.outlineAdd(root.ID, true)
			} else {
				a.outlineFocus = root.Children[0].ID
			}
		}
	})
	ui.Box().Style(s.Height(8))
	if empty {
		ui.Text("在标题后另起一行，写下第一行").Style(s.TextColor(s.Palette.TextMuted), s.Margin(8, 14))
	}
}

// outlineDrag follows a drag from a line: onto others it selects the
// lines whole; back on the line, its text is selected again. It is seen to
// once the lines are built, by where they are.
//
// The line it began on is kept by its topic (outlineDragFrom), not by its
// row: scrolled out of view, by the wheel or as the pointer nears the
// list's edge, the row is built no more, and the drag ended there, the
// selection no longer growing. While it is not built, the press lasts
// till the pointer is let go (outlineLetGo).
func (a *app) outlineDrag(rows []outlineRow) {
	c := ui.Current()
	from := a.outlineDragFrom
	if from == "" {
		return
	}
	if !a.outlineDragSeen {
		a.outlinePressed = !a.outlineLetGo && a.outlineIndex(rows, from) >= 0
	}
	// Up to where it was let go: the pointer's place may come a frame
	// after the press it moves with.
	block := a.outlineBlock
	if over := a.outlineRowUnder(a.outlineDragY); over != "" && over != from {
		a.outlineSelect(rows, from, over)
	} else if over == from && a.outlineBlock {
		a.outlineBlock, a.multi, a.selected = false, nil, from
	}
	if !a.outlinePressed {
		a.outlineDragFrom, a.outlineLetGo = "", false
		if a.outlineBlock {
			a.outlineFocus = outlineBlockFocus // the drag ended: the lines take the keys
		}
	}
	if a.outlineBlock != block {
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate() // the lines are drawn again, as selected or not
	}
}

// outlineBuilt counts the lines built, for the tests.
var outlineBuilt int

func (a *app) outlineLine(rows []outlineRow, i int) {
	outlineBuilt++

	n, depth := rows[i].node, rows[i].depth
	title := n.Title
	// TODO(mygo 1.0): .Padding(float32(depth) * 26) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	line := ui.Row().Style(s.Padding(3, 0, 3, float32(depth)*26), s.Gap(8), s.Align(s.Start), s.Radius(6))
	a.outlineRowAt[n.ID] = line.Bounds()
	if a.outlineBlock && a.isSelected(n.ID) {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		line.Style(s.Background(s.Palette.Accent.Alpha(0.18)))
	}
	line.Children(func() {
		// The bullet: a dot, or, for a line with lines under it, an arrow
		// that folds them.
		bullet := ui.Box().Style(s.Width(18), s.Height(18)).Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
		if len(n.Children) > 0 {
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			bullet.Style(s.Cursor(s.CursorPointer)).Label("折叠")
			bullet.OnClick(func() {
				a.later(func() { a.toggleCollapse(n.ID) })
			})
		}
		bullet.Children(func() {
			switch {
			case rows[i].summary: // a brace, as the map draws it
				ui.Text("}").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
			case len(n.Children) > 0 && n.Collapsed:
				ui.Text("▸").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			case len(n.Children) > 0:
				ui.Text("▾").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			case depth == 0: // a main topic: a dot of its branch's color
				// TODO(mygo 1.0): .Background(lookOf(a.doc.Style).branch(rows[i].branch)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(7), s.Height(7)).Style(s.Radius(999), s.Background(lookOf(a.doc.Style).branch(rows[i].branch)))
			default:
				// TODO(mygo 1.0): .Background(s.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(5), s.Height(5)).Style(s.Radius(999), s.Background(s.Palette.TextMuted.Alpha(0.6)))
			}
		})
		if rows[i].summary {
			pill("概要", s.Palette.Accent.Alpha(0.14), s.Palette.Accent)
		}
		if n.Task != nil {
			a.taskCheck(n, 15)
		}
		for _, m := range n.Markers {
			if n.Task != nil && strings.HasPrefix(m, "task:") {
				continue // the task's box above shows its status
			}
			markerView(m, 16)
		}
		if n.Image != nil {
			// TODO(mygo 1.0): this handler changes a.lightbox, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			ui.Text("🖼").Style(s.FontSize(14), s.Cursor(s.CursorPointer)).Tooltip("查看图片").OnClick(func() {
				a.lightbox = n.ID
			})
		}
		size := float32(15)
		if depth == 0 {
			size = 16
		}
		// A long line wraps: the field grows to show it all.
		// TODO(mygo 1.0): ui.TextAreaBase takes a signal in 1.0, not a pointer: keep title in a *ui.Signal and pass it
		in := ui.TextAreaBase(&title).Lines(1, 30).
			Placeholder("输入内容").Key("line").Style(s.FontSize(size), s.Grow(1), s.Shrink(1), s.MinWidth(40)).
			Label("大纲 "+n.Title).FocusBind(&a.outlineFocus, n.ID)
		if depth == 0 {
			// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
			in.Style(s.FontWeight(700))
		}
		if n.Task != nil && n.Task.Status == model.StatusDone {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			in.Style(s.TextColor(s.Palette.TextMuted))
		}
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if in.Changed() {
			title = strings.ReplaceAll(strings.ReplaceAll(title, "\r", ""), "\n", " ") // a title is one line
			a.mutate("title:"+n.ID, func() { n.Title = title })
		}
		if in.Focused() && !a.outlineBlock {
			a.selected, a.multi = n.ID, nil
			a.titleTagOffer(in, "outline:"+n.ID, title, func(part, tag string) { a.takeFieldTag(n, part, tag) })
		}
		a.fieldTitleTags(in, "outline:"+n.ID, n, title, false)
		// Its tags after it, each taken off by a click, as on the canvas.
		for _, tag := range n.Tags {
			// TODO(mygo 1.0): tagChip no longer takes a context: give the key to the element it makes with .Key
			chip := tagChip(tag, tag+" ✕", false, 12).KeepFocus().Style(s.NoShrink(true)).
				Label("去掉「" + n.Title + "」的标签 " + tag).Tooltip("点一下去掉这个标签")
			chip.OnClick(func() {
				tg := tag
				a.later(func() { a.toggleTag(n, tg) })
			})
		}
		// A drag from the line selects lines whole (outlineDrag): pressed
		// as it begins, held wherever the pointer goes after.
		// TODO(mygo 1.0): PressedButton is gone: read Button of .OnPointer's ui.PointerEvent
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		switch button, held := in.PressedButton(); {
		case in.Pressed() && a.outlineDragFrom != n.ID:
			a.outlineDragFrom, a.outlineLetGo = n.ID, false
			a.outlineDragSeen, a.outlinePressed = true, true
		case n.ID == a.outlineDragFrom:
			a.outlineDragSeen, a.outlinePressed = true, held && button == 0
		}
		// Lines pasted, as copied from here or another outliner, come in
		// as lines after this one, nested as they were.
		in.OnPaste(func(text string) bool {
			if !strings.Contains(strings.TrimSpace(text), "\n") {
				return false
			}
			a.later(func() { a.outlinePaste(n.ID) })
			return true
		})
		prev, next := "", ""
		if i > 0 {
			prev = rows[i-1].node.ID
		} else {
			prev = a.doc.Root.ID
		}
		if i+1 < len(rows) {
			next = rows[i+1].node.ID
		}
		// The field takes keys before shortcuts: its key handler, which
		// comes first, makes the outline's keys. Return adds a line, Tab
		// indents, the arrows go to the line above or below, Backspace on
		// an empty line deletes it.
		// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
		in.HandleInput(func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputKeyDown {
				return false
			}
			switch {
			case ev.Mods == ui.Shift && ev.Key == ui.KeyUp && i > 0:
				a.outlineSelect(rows, n.ID, prev)
			case ev.Mods == ui.Shift && ev.Key == ui.KeyDown && next != "":
				a.outlineSelect(rows, n.ID, next)
			case ev.Mods == 0 && ev.Key == ui.KeyBackspace && n.Title == "" && len(n.Children) == 0:
				a.mutate("", func() { _, _ = a.doc.Delete(n.ID) })
				a.outlineFocus = prev
			case ev.Mods == 0 && ev.Key == ui.KeyEnter:
				a.later(func() { a.outlineAdd(n.ID, false) })
			case ev.Mods == 0 && ev.Key == ui.KeyTab && a.outlineTagTab(n):
				// A #word begun: Tab makes it a tag, not the line indented.
			case ev.Mods == 0 && ev.Key == ui.KeyTab:
				a.later(func() {
					a.mutate("", func() { _ = a.doc.Indent(n.ID) })
					a.outlineFocus = n.ID
				})
			case ev.Mods == ui.Shift && ev.Key == ui.KeyTab:
				a.later(func() {
					a.mutate("", func() { _ = a.doc.Outdent(n.ID) })
					a.outlineFocus = n.ID
				})
			case ev.Mods == 0 && ev.Key == ui.KeyUp:
				a.outlineFocus = prev
			case ev.Mods == 0 && ev.Key == ui.KeyDown && next != "":
				a.outlineFocus = next
			case ev.Mods == ui.Cmd && ev.Key == ui.KeyUp:
				a.later(func() { a.mutate("", func() { _ = a.doc.Shift(n.ID, -1) }); a.outlineFocus = n.ID })
			case ev.Mods == ui.Cmd && ev.Key == ui.KeyDown:
				a.later(func() { a.mutate("", func() { _ = a.doc.Shift(n.ID, 1) }); a.outlineFocus = n.ID })
			default:
				return false
			}
			return true
		})
	})
}

// outlineAdd adds an empty line after the node with the ID, or as its
// first child, and moves the focus to it. A line with lines open under it
// gets its new line first among them, as in other outliners.
func (a *app) outlineAdd(id string, child bool) {
	n, _ := a.doc.Find(id)
	if n == nil {
		return
	}
	if !child && len(n.Children) > 0 && !n.Collapsed {
		child = true
	}
	var added *model.Node
	a.mutate("", func() {
		if child {
			added = model.NewNode("")
			n.Children = append([]*model.Node{added}, n.Children...)
			n.Collapsed = false
		} else {
			added, _ = a.doc.AddSibling(id, "")
		}
	})
	if added != nil {
		a.outlineFocus = added.ID
		a.selected = added.ID
	}
}

func (a *app) outlineIndex(rows []outlineRow, id string) int {
	return slices.IndexFunc(rows, func(r outlineRow) bool { return r.node.ID == id })
}

// outlineRowUnder is the line at a height of the window, of those built,
// or the first or last of them when it is above or below them all.
func (a *app) outlineRowUnder(y float32) string {
	var first, last string
	var top, bottom float32
	for id, b := range a.outlineRowAt {
		if b.W <= 0 || b.H <= 0 {
			continue // not laid out yet
		}
		if y >= b.Y && y < b.Y+b.H+4 { // the gap below a line is its
			return id
		}
		if first == "" || b.Y < top {
			first, top = id, b.Y
		}
		if last == "" || b.Y+b.H > bottom {
			last, bottom = id, b.Y+b.H
		}
	}
	switch {
	case first != "" && y < top:
		return first
	case last != "" && y >= bottom:
		return last
	}
	return ""
}

// outlineSelect selects the lines from one to another, whole: they are
// the nodes selected, which copy, cut and delete together.
func (a *app) outlineSelect(rows []outlineRow, from, to string) {
	i, j := a.outlineIndex(rows, from), a.outlineIndex(rows, to)
	if i < 0 || j < 0 {
		return
	}
	if !a.outlineBlock {
		a.outlineFocus = outlineBlockFocus
	}
	a.outlineBlock, a.outlineAnchor, a.outlineEnd = true, from, to
	a.selected, a.multi = to, map[string]bool{}
	for k := min(i, j); k <= max(i, j); k++ {
		if id := rows[k].node.ID; id != to {
			a.multi[id] = true
		}
	}
}

// outlineBlockKeys are the keys of the lines selected whole: Shift and the
// arrows grow or shrink the selection, ⌘C and ⌘X copy and cut the lines,
// Delete deletes them, Escape, the arrows and Enter go back to editing.
func (a *app) outlineBlockKeys(col ui.Element, rows []outlineRow) {
	if !a.outlineBlock {
		return
	}
	// ⌘C, ⌘X and ⌘A come as the Edit menu's commands, which take the keys
	// first, as Delete may.
	col.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputCommand || !a.outlineBlock {
			return false
		}
		switch ev.Text {
		case "copy":
			a.copyNodes(false)
		case "cut":
			a.copyNodes(true)
			a.outlineBlock, a.outlineFocus = false, a.selected
		case "delete":
			a.deleteSelection()
			a.outlineBlock, a.outlineFocus = false, a.selected
		case "selectAll":
			if len(rows) > 0 {
				a.outlineSelect(rows, rows[0].node.ID, rows[len(rows)-1].node.ID)
			}
		default:
			return false
		}
		return true
	})
	end := a.outlineIndex(rows, a.outlineEnd)
	edit := func(id string) {
		a.outlineBlock, a.multi, a.selected = false, nil, id
		a.outlineFocus = id
	}
	switch {
	case col.Shortcut(ui.Shift, ui.KeyUp) && end > 0:
		a.outlineSelect(rows, a.outlineAnchor, rows[end-1].node.ID)
	case col.Shortcut(ui.Shift, ui.KeyDown) && end+1 < len(rows):
		a.outlineSelect(rows, a.outlineAnchor, rows[end+1].node.ID)
	case col.Shortcut(ui.Cmd, ui.KeyC):
		a.copyNodes(false)
	case col.Shortcut(ui.Cmd, ui.KeyX):
		a.copyNodes(true)
		a.outlineBlock = false
		a.outlineFocus = a.selected
	case col.Shortcut(0, ui.KeyBackspace), col.Shortcut(0, ui.KeyDelete):
		a.deleteSelection()
		a.outlineBlock = false
		a.outlineFocus = a.selected
	case col.Shortcut(ui.Cmd, ui.KeyA):
		if len(rows) > 0 {
			a.outlineSelect(rows, rows[0].node.ID, rows[len(rows)-1].node.ID)
		}
	case col.Shortcut(0, ui.KeyEscape), col.Shortcut(0, ui.KeyEnter):
		edit(a.outlineEnd)
	case col.Shortcut(0, ui.KeyUp):
		edit(rows[max(end-1, 0)].node.ID)
	case col.Shortcut(0, ui.KeyDown):
		edit(rows[min(end+1, len(rows)-1)].node.ID)
	}
}

// outlinePaste puts what is on the clipboard after a line, as lines at its
// depth: nodes copied here, or text, a line a node, nested by indentation.
func (a *app) outlinePaste(id string) {
	n, parent := a.doc.Find(id)
	if n == nil || parent == nil {
		return
	}
	text := a.plat.ClipboardText()
	var nodes []*model.Node
	if a.clip != nil && text == a.clipText {
		// As the canvas pastes them: topics cut by their own IDs, once,
		// and what was drawn of them with them. (Here every paste made
		// copies, and a branch cut and pasted lost its 图解.)
		var carry func()
		nodes, carry = a.clipNodes()
		defer carry()
	} else {
		nodes = model.ParseOutline(text)
	}
	if len(nodes) == 0 {
		return
	}
	under := a.doc.IsSummaryTopic(n.ID) // a summary's topic has no siblings: its lines go under it
	a.mutate("", func() {
		if under {
			n.Children = append(n.Children, nodes...)
			n.Collapsed = false
			return
		}
		at := slices.Index(parent.Children, n) + 1
		if n.Title == "" && len(n.Children) == 0 { // an empty line takes the first
			at--
			parent.Children = slices.Delete(parent.Children, at, at+1)
		}
		parent.Children = slices.Insert(parent.Children, at, nodes...)
	})
	last := nodes[len(nodes)-1]
	a.outlineFocus, a.selected, a.multi = last.ID, last.ID, nil
	a.tell("已粘贴 " + strconv.Itoa(len(nodes)) + " 行")
}

// branchColor is the color of the branch a node is on, as the map draws it.
func (a *app) branchColor(id string) s.Color {
	lk := lookOf(a.doc.Style)
	if p := a.doc.Path(id); len(p) > 1 {
		for i, ch := range p[0].Children {
			if ch == p[1] {
				return lk.branch(i)
			}
		}
	}
	return lk.branch(0)
}
