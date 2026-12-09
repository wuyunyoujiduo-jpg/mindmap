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
	st := ui.NewSignal(a.outlinePrep())
	// At each change of the app's: worked out once, ahead of the lines,
	// each made anew only as what it shows changes (outlineItem).
	ui.Watch(func() int { return redraw.Get() }, func(int, int) { st.Set(a.outlinePrep()) })
	now := st.Peek()
	// The lines built when the views were made last: one the focus goes
	// to that is not is scrolled to.
	was := outlineEls
	outlineEls = make(map[string]ui.Element, len(was))
	sites := listSites()
	a.outlineSites = sites
	list := ui.List(func() []outlineItem { return a.outlineItems(st.Get()) }, func(it outlineItem) string { return it.id }, func(it outlineItem, _ ui.ListRow) {
		defer rowSites(sites, it.id)()
		ui.Untrack(func() struct{} { a.outlineItemView(st.Peek(), it); return struct{}{} })
	})
	// The line with the focus stays built scrolled away, as the list
	// would lose it, and the focus with it, at the next key; and the line
	// the focus is sent to is built wherever it is, its focus scrolling
	// the list to it (focusAs). Asked as the list lays out: the focus
	// moves by a nudge, the list kept (outlineItem's focus).
	list.Keep(func() []int {
		if i, ok := st.Peek().at[a.outlineFocus]; ok {
			return []int{i}
		}
		return nil
	})
	list.TrackScroll(a.outlineList(a.doc.ID))
	list.Key("outline:"+a.doc.ID).Style(s.Grow(1), s.Padding(32, 0), s.Gap(4)).ObserveInput(a.stepEnds).Label("大纲")
	keepBox("outline-list", list.Element)
	focusAs(list.Element, &a.outlineFocus, outlineBlockFocus)
	a.outlineBlockKeys(list.Element, now.rows)
	a.outlineDrag()
	if narrowLayout {
		// Its own part: the focus moves by a nudge, the outline kept.
		region(inMap|inLib, "outline-keys", func() any { return [2]any{a.outlineFocus, a.edits} }, a.outlineKeys)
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
	t := themeNow(c)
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
		accentButton("完成", "写完了，收起键盘").OnClick(func() {
			a.outlineFocus = ""
		})
	})
}

// outlineList is where the list of a canvas's outline is scrolled to,
// each canvas its own.
func (a *app) outlineList(id string) *ui.ScrollState {
	defer wrote(inMap)
	if a.outlineLists == nil || len(a.outlineLists) > 64 && a.outlineLists[id] == nil { // of canvases long left
		a.outlineLists = map[string]*ui.ScrollState{}
	}
	if a.outlineLists[id] == nil {
		a.outlineLists[id] = ui.NewScrollState()
	}
	return a.outlineLists[id]
}

// outlineHead is the outline's first row: the root as a heading, and,
// with no line under it, how to write the first.
func (a *app) outlineHead(empty bool) {
	root := a.doc.Root
	title := a.outlineWords(root)
	head := ui.Box().Style(s.Padding(0, 0, 4))
	head.Children(func() {
		down := func() {
			defer touch()
			if len(root.Children) == 0 {
				a.outlineAdd(root.ID, true)
			} else {
				a.outlineFocus = root.Children[0].ID
			}
		}
		ti := textInputBase(title).Placeholder("中心主题").OnSubmit(down)
		in := ti.Key("outline-root").Style(s.FontSize(26), s.FontWeight(700), s.LetterSpacing(-0.7), s.Width(s.Fill))
		focusAs(in, &a.outlineFocus, root.ID)
		in.OnChange(func() {
			defer nudge() // its row follows the title (outlineItem)
			a.mutate("title:"+root.ID, func() { root.Title = *title })
		})
		onFocus(in, func(on bool) {
			if on && a.outlineFocus == root.ID && a.selected != root.ID {
				a.selected = root.ID
				nudge()
			}
		})
		in.OnShortcut(0, ui.KeyDown, down)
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
//
// The line's field hears the drag (outlineLineDrag), and the lines it
// selects show it at once (outlineLive). The views are made anew only as
// it is let go (bridge.go's held), when this ends it: there, or, the line
// it began on gone from view, wherever.
func (a *app) outlineDrag() {
	defer wrote(inMap)
	if a.outlineDragFrom == "" || held() {
		return
	}
	a.outlineDragFrom, a.outlineLetGo = "", false
	a.later(func() { outlineLive.Set(outlineSpan{}) }) // not in the making: after it
	if a.outlineBlock {
		a.outlineFocus = outlineBlockFocus // the drag ended: the lines take the keys
	}
}

// outlineSpan is what a drag from a line selects as it goes: the rows
// from lo to hi, once it has said (set).
type outlineSpan struct {
	lo, hi   int
	set, any bool
}

// What the outline keeps outside the views made anew: each line's words,
// by its topic, so that its field stays the same field to the bridge (its
// caret kept); the lines built, whose places outlineRects reads; and the
// lines a drag selects, shown as it goes.
var (
	outlineWordsOf = map[string]*string{}
	outlineEls     = map[string]ui.Element{}
	outlineLive    = ui.NewSignal(outlineSpan{})
)

// outlineWords is the words of the field of n's line, as its title says.
func (a *app) outlineWords(n *model.Node) *string {
	p := outlineWordsOf[n.ID]
	if p == nil {
		if len(outlineWordsOf) > 4096 {
			clear(outlineWordsOf)
		}
		p = new(string)
		outlineWordsOf[n.ID] = p
	}
	*p = n.Title
	if a.outlineFocus != n.ID && focusField == p {
		leaveField() // the focus went to another line: this one does not take it back
	}
	return p
}

// outlineRects reads where the lines built are, in the window.
func (a *app) outlineRects() {
	defer wrote(inMap)
	a.outlineRowAt = make(map[string]ui.Rect, len(outlineEls))
	for id, el := range outlineEls {
		if el.Valid() {
			a.outlineRowAt[id] = el.Bounds()
		}
	}
}

// outlineLineDrag is a drag from the line of from, at a height of the
// window: onto others it selects the lines whole; back on the line, its
// text is selected again.
func (a *app) outlineLineDrag(rows []outlineRow, from string, y float32) {
	defer wrote(inMap)
	a.outlineDragY = y
	a.outlineRects()
	over := a.outlineRowUnder(y)
	switch {
	case over != "" && over != from:
		a.outlineSelect(rows, from, over)
		i, j := a.outlineIndex(rows, from), a.outlineIndex(rows, over)
		outlineLive.Set(outlineSpan{lo: min(i, j), hi: max(i, j), set: true, any: true})
	case over == from:
		if a.outlineBlock {
			a.outlineBlock, a.multi, a.selected = false, nil, from
		}
		outlineLive.Set(outlineSpan{set: true})
	}
}

// outlineState is what the outline shows, worked out once a change.
type outlineState struct {
	rows  []outlineRow
	at    map[string]int // the row of each line, the heading's 0
	rowW  float32        // the list's width, each row's
	epoch int
}

// outlineNow is the outline's state as last worked out, for what its
// lines' keys and drags read as they come.
var outlineNow = &outlineState{}

// outlinePrep works out what the outline shows.
func (a *app) outlinePrep() *outlineState {
	defer wrote(inMap)
	rows := outlineRows(a.doc)
	if a.outlineBlock && (a.outlineIndex(rows, a.outlineAnchor) < 0 || a.outlineIndex(rows, a.outlineEnd) < 0) {
		a.outlineBlock = false // lines deleted, or folded away
	}
	at := make(map[string]int, len(rows)+1)
	at[a.doc.Root.ID] = 0 // the heading, the first row
	for i, r := range rows {
		at[r.node.ID] = i + 1
	}
	// A row is as wide as the list, a width it is given: the list
	// measures a row at the width its content asks, and a text area asks
	// for none, its words measured a few a line and its line too high
	// (MyGo 1.0's List).
	st := &outlineState{rows: rows, at: at, rowW: boxOf("outline-list").W, epoch: epoch}
	outlineNow = st
	return st
}

// outlineItem is what a row of the outline shows: the row is made anew
// only as it changes (ui.List, as For).
type outlineItem struct {
	id            string
	node          *model.Node
	look          uint64
	style         model.CanvasStyle // its branches' colors
	i             int               // its row, the heading's 0
	depth, branch int
	summary       bool
	prev, next    string
	focus, chosen bool
	block, empty  bool
	rowW          float32
	epoch         int
	hover         string
	narrow        bool
}

// outlineItems are the outline's rows: the heading, then the lines.
func (a *app) outlineItems(st *outlineState) []outlineItem {
	style := a.doc.Style
	item := func(n *model.Node, i int) outlineItem {
		return outlineItem{id: n.ID, node: n, look: n.Look(), style: style, i: i, rowW: st.rowW, epoch: st.epoch,
			focus: a.outlineFocus == n.ID, block: a.outlineBlock, chosen: a.outlineBlock && a.isSelected(n.ID),
			hover: hoversOf(a.outlineSites + "/row:" + n.ID), narrow: narrowLayout}
	}
	out := make([]outlineItem, 0, len(st.rows)+1)
	head := item(a.doc.Root, 0)
	head.empty = len(st.rows) == 0
	out = append(out, head)
	for i, r := range st.rows {
		it := item(r.node, i+1)
		it.depth, it.branch, it.summary = r.depth, r.branch, r.summary
		if i > 0 {
			it.prev = st.rows[i-1].node.ID
		} else {
			it.prev = a.doc.Root.ID
		}
		if i+1 < len(st.rows) {
			it.next = st.rows[i+1].node.ID
		}
		out = append(out, it)
	}
	return out
}

// outlineItemView makes a row of the outline: in the page's middle, as
// wide as reads well.
func (a *app) outlineItemView(st *outlineState, it outlineItem) {
	row := ui.Box().Style(s.Width(s.Fill))
	if it.rowW > 0 {
		row.Style(s.Width(it.rowW))
	}
	row.Children(func() {
		side := float32(40)
		if narrowLayout {
			side = pagePad()
		}
		ui.Column().Style(s.Padding(0, side), s.Gap(4), s.MaxWidth(860), s.Margin(0, s.AutoMargin), s.Width(s.Fill)).Children(func() {
			if it.i == 0 {
				a.outlineHead(it.empty)
				return
			}
			a.outlineLine(st.rows, it.i-1)
		})
	})
}

// outlineBuilt counts the lines built, for the tests.
var outlineBuilt int

func (a *app) outlineLine(rows []outlineRow, i int) {
	outlineBuilt++

	n, depth := rows[i].node, rows[i].depth
	title := a.outlineWords(n)
	line := ui.Row().Style(s.Padding(3, 0, 3, float32(depth)*26), s.Gap(8), s.Align(s.Start), s.Radius(6))
	outlineEls[n.ID] = line
	chosen := a.outlineBlock && a.isSelected(n.ID)
	line.Style(s.When(func() bool {
		if l := outlineLive.Get(); l.set {
			return l.any && l.lo <= i && i <= l.hi
		}
		return chosen
	}, s.Background(s.Palette.Accent.Alpha(0.18))))
	line.Children(func() {
		// The bullet: a dot, or, for a line with lines under it, an arrow
		// that folds them.
		bullet := ui.Box().Style(s.Width(18), s.Height(18)).Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
		if len(n.Children) > 0 {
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
				ui.Box().Style(s.Width(7), s.Height(7)).Style(s.Radius(999), s.Background(lookOf(a.doc.Style).branch(rows[i].branch)))
			default:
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
			ui.Box().Style(s.Cursor(s.CursorPointer)).Tooltip("查看图片").Label("查看图片").Children(func() { glyph(iconImage, 15, s.Palette.TextMuted) }).OnClick(func() {
				defer wrote(inMap)
				a.lightbox = n.ID
			})
		}
		size := float32(15)
		if depth == 0 {
			size = 16
		}
		// A long line wraps: the field grows to show it all.
		// Lines pasted, as copied from here or another outliner, come in
		// as lines after this one, nested as they were.
		ta := textAreaBase(title).Lines(1, 30).Placeholder("输入内容").OnPaste(func(text string) bool {
			if !strings.Contains(strings.TrimSpace(text), "\n") {
				return false
			}
			a.later(func() { a.outlinePaste(n.ID) })
			return true
		})
		in := ta.Key("line").Style(s.FontSize(size), s.Grow(1), s.Shrink(1), s.MinWidth(40)).Label("大纲 " + n.Title)
		focusAs(in, &a.outlineFocus, n.ID)
		if depth == 0 {
			in.Style(s.FontWeight(700))
		}
		if n.Task != nil && n.Task.Status == model.StatusDone {
			in.Style(s.TextColor(s.Palette.TextMuted))
		}
		in.OnChange(func() {
			defer wroteAt(title)
			defer nudge()                                                                // its row follows the title (outlineItem)
			*title = strings.ReplaceAll(strings.ReplaceAll(*title, "\r", ""), "\n", " ") // a title is one line
			a.mutate("title:"+n.ID, func() { n.Title = *title })
		})
		// The line written in is the topic chosen, as it gets the focus: so
		// the right column shows it (said by a handler, not as the line is
		// made: a part made before it would not see it).
		onFocus(in, func(on bool) {
			if on && a.outlineFocus == n.ID && !a.outlineBlock && (a.selected != n.ID || a.multi != nil) {
				a.selected, a.multi = n.ID, nil
				nudge()
			}
		})
		if a.outlineFocus == n.ID && !a.outlineBlock {
			a.titleTagOffer(in, "outline:"+n.ID, *title, func(part, tag string) { a.takeFieldTag(n, part, tag) })
		}
		a.fieldTitleTags(in, "outline:"+n.ID, n, *title, false)
		// Its tags after it, each taken off by a click, as on the canvas.
		for _, tag := range n.Tags {
			chip := tagChip(tag, tag+" ✕", false, 12).KeepFocus().Style(s.NoShrink(true)).
				Label("去掉「" + n.Title + "」的标签 " + tag).Tooltip("点一下去掉这个标签")
			chip.OnClick(func() {
				tg := tag
				a.later(func() { a.toggleTag(n, tg) })
			})
		}
		// A drag from the line selects lines whole (outlineDrag): pressed
		// as it begins, the field holding the pointer wherever it goes.
		onPointer(in, func(ev ui.PointerEvent) {
			defer wrote(inMap)
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					a.outlineDragFrom, a.outlineLetGo = n.ID, false
					outlineLive.Set(outlineSpan{})
				}
			case ui.PointerMove:
				if a.outlineDragFrom == n.ID && ev.Button == 0 {
					a.outlineLineDrag(outlineNow.rows, n.ID, ev.Window.Y)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if a.outlineDragFrom == n.ID {
					a.outlineDragFrom = ""
					outlineLive.Set(outlineSpan{})
					if a.outlineBlock {
						a.outlineFocus = outlineBlockFocus
					}
					touch()
				}
			}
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
		handleInput(in, func(ev ui.InputEvent) bool {
			if ev.Kind != ui.InputKeyDown {
				return false
			}
			switch {
			case ev.Mods == ui.Shift && ev.Key == ui.KeyUp && i > 0:
				a.outlineSelect(outlineNow.rows, n.ID, prev)
			case ev.Mods == ui.Shift && ev.Key == ui.KeyDown && next != "":
				a.outlineSelect(outlineNow.rows, n.ID, next)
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
	defer wrote(inMap)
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
	handleInput(col, func(ev ui.InputEvent) bool {
		defer wrote(inMap)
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
	}, a.stepEnds) // the list's own observer, which this one takes the place of
	end := a.outlineIndex(rows, a.outlineEnd)
	edit := func(id string) {
		defer wrote(inMap)
		a.outlineBlock, a.multi, a.selected = false, nil, id
		a.outlineFocus = id
	}
	on := func(mods ui.Modifiers, k ui.Key, fn func()) {
		col.OnShortcut(mods, k, func() {
			defer touch()
			fn()
		})
	}
	on(ui.Shift, ui.KeyUp, func() {
		if end > 0 {
			a.outlineSelect(rows, a.outlineAnchor, rows[end-1].node.ID)
		}
	})
	on(ui.Shift, ui.KeyDown, func() {
		if end+1 < len(rows) {
			a.outlineSelect(rows, a.outlineAnchor, rows[end+1].node.ID)
		}
	})
	on(ui.Cmd, ui.KeyC, func() { a.copyNodes(false) })
	on(ui.Cmd, ui.KeyX, func() {
		defer wrote(inMap)
		a.copyNodes(true)
		a.outlineBlock = false
		a.outlineFocus = a.selected
	})
	for _, k := range []ui.Key{ui.KeyBackspace, ui.KeyDelete} {
		on(0, k, func() {
			defer wrote(inMap)
			a.deleteSelection()
			a.outlineBlock = false
			a.outlineFocus = a.selected
		})
	}
	on(ui.Cmd, ui.KeyA, func() {
		if len(rows) > 0 {
			a.outlineSelect(rows, rows[0].node.ID, rows[len(rows)-1].node.ID)
		}
	})
	on(0, ui.KeyEscape, func() { edit(a.outlineEnd) })
	on(0, ui.KeyEnter, func() { edit(a.outlineEnd) })
	on(0, ui.KeyUp, func() { edit(rows[max(end-1, 0)].node.ID) })
	on(0, ui.KeyDown, func() { edit(rows[min(end+1, len(rows)-1)].node.ID) })
}

// outlinePaste puts what is on the clipboard after a line, as lines at its
// depth: nodes copied here, or text, a line a node, nested by indentation.
func (a *app) outlinePaste(id string) {
	defer wrote(inServices)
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
