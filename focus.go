package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Focus, multiple selection, copying branches and opening levels.

// focusNode is the branch the canvas shown is focused on, or nil when it
// shows the whole map.
func (a *app) focusNode() *model.Node {
	if a.doc == nil {
		return nil
	}
	n, _ := a.doc.Find(a.focus[a.doc.ID])
	if n == a.doc.Root {
		return nil
	}
	return n
}

// shownDoc is the canvas as the canvas shows it: the branch focused on as
// its root, or the whole canvas.
func (a *app) shownDoc() *model.Document {
	f := a.focusNode()
	if f == nil {
		return a.doc
	}
	d := *a.doc
	d.Root, d.Floating = f, nil
	return &d
}

// shownRoot is the node the canvas shows in the middle.
func (a *app) shownRoot() *model.Node { return a.shownDoc().Root }

// focusOn shows only the branch of the node, as the middle of the canvas;
// "" or the root shows the whole map again.
func (a *app) focusOn(id string) {
	if a.doc == nil {
		return
	}
	a.commitEditIfAny()
	if id == a.doc.Root.ID {
		id = ""
	}
	if a.focus == nil {
		a.focus = map[string]string{}
	}
	if id == "" {
		delete(a.focus, a.doc.ID)
	} else {
		a.focus[a.doc.ID] = id
		if n, _ := a.doc.Find(id); n != nil && n.Collapsed {
			a.mutate("", func() { n.Collapsed = false })
		}
		a.selected = id
	}
	a.multi = nil
	c := a.cam()
	c.placed = false // centered anew on the new middle
	a.reveal = true
}

// The menus' items that change the open map, or how it shows, were done
// behind whatever page showed: on 今天, 收集 or 技能, ⌘T gave the map a
// canvas, ⌘1–5 turned its view, ⌥0–3 folded it and ⌥↩ showed a branch of
// it alone, none of it seen. They are done to the map seen.

// toMap shows the open map where another place's page is over it, and
// tells whether it was showing already.
func (a *app) toMap() bool {
	if a.doc == nil {
		return false
	}
	if a.libOpen {
		a.libOpen = false
		return false
	}
	return true
}

// menuOnMap is an item that rearranges the map: folds it, opens it to a
// level, shows a branch alone. With another page over the map it shows
// the map, as it is, and does no more: what it would rearrange was not
// being looked at. Chosen again, on the map, it acts.
func (a *app) menuOnMap(fn func()) {
	if a.toMap() {
		fn()
	}
}

// menuView is a view of the map chosen in the menu: a way to the map, so
// the map is shown, in that view.
func (a *app) menuView(mode int) {
	a.toMap()
	a.showView(mode)
}

// menuNewSheet adds a canvas to the open map, which is shown for it: what
// is made is seen being made.
func (a *app) menuNewSheet() {
	if a.file == nil || a.doc == nil {
		return
	}
	a.toMap()
	a.showView(viewMap)
	a.addSheet()
}

// focusBar shows where the branch focused on is in the map, each step a
// link back to it, over the canvas.
func (a *app) focusBar() {
	f := a.focusNode()
	if f == nil {
		return
	}

	path := a.doc.Path(f.ID)
	// TODO(mygo 1.0): .MaxWidth(a.vp.W - 24) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key("focus-bar").Style(style.Position(style.Absolute), style.Top(54), style.Left(12), style.MaxWidth(a.vp.W-24), style.Padding(4, 6, 4, 12), style.Gap(4), style.Align(style.Center), style.Radius(8), style.Background(style.Palette.
		Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).
		Children(func() {
			ui.Text("聚焦").Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent))
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, n := range path {
				title := n.Title
				if title == "" {
					title = "（无标题）"
				}
				if i == len(path)-1 {
					ui.Text(title).Style(style.FontSize(12), style.FontWeight(style.Bold), style.NoWrap(true), style.MaxWidth(200), style.Ellipsis("…"))
					break
				}
				id := n.ID
				crumb := ui.Box().Key("crumb:" + id).Style(style.Cursor(style.CursorPointer)).Label(title)
				crumb.Children(func() {
					ui.Text(title).Style(style.FontSize(12), style.TextColor(style.Palette.Accent), style.NoWrap(true), style.MaxWidth(140), style.Ellipsis("…"))
				})
				crumb.OnClick(func() {
					a.later(func() { a.focusOn(id) })
				})
				ui.Text("›").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			}
			button("退出").Tooltip("显示整张导图 Esc").Style(style.FontSize(12)).OnClick(func() {
				a.later(func() { a.focusOn("") })
			})
		})
}

// selection is the nodes selected, in the canvas's order: the one
// selected and those added with Shift or Cmd.
func (a *app) selection() []*model.Node {
	if a.doc == nil {
		return nil
	}
	var out []*model.Node
	a.doc.Walk(func(n, _ *model.Node, _ int) bool {
		if n.ID == a.selected || a.multi[n.ID] {
			out = append(out, n)
		}
		return true
	})
	return out
}

// isSelected reports whether the node is one of those selected.
func (a *app) isSelected(id string) bool { return id == a.selected || a.multi[id] }

// toggleSelect adds a node to the selection, or takes it out, as a click
// with Shift or Cmd does.
func (a *app) toggleSelect(id string) {
	if a.multi == nil {
		a.multi = map[string]bool{}
	}
	switch {
	case id == a.selected:
		for other := range a.multi { // another becomes the one selected
			delete(a.multi, other)
			a.selected = other
			return
		}
	case a.multi[id]:
		delete(a.multi, id)
	default:
		if a.selected == "" {
			a.selected = id
		} else {
			a.multi[id] = true
		}
	}
}

// topSelection is the selection without the nodes under others of it,
// and without the root: what moves, copies or goes as one.
func (a *app) topSelection() []*model.Node {
	sel := a.selection()
	var out []*model.Node
	for _, n := range sel {
		if n == a.doc.Root {
			continue
		}
		inside := false
		for _, m := range sel {
			// The root holds every topic and is not of what moves or
			// goes: chosen with others, it is not what they are inside.
			if m != n && m != a.doc.Root && m.Contains(n.ID) {
				inside = true
				break
			}
		}
		if !inside {
			out = append(out, n)
		}
	}
	return out
}

// deleteSelection deletes the nodes selected.
func (a *app) deleteSelection() {
	nodes := a.topSelection()
	// One topic chosen: as ever. Several of which one holds the others
	// are that one too, and not the one chosen last, a child of it.
	if len(nodes) == 0 || len(nodes) == 1 && nodes[0].ID == a.selected {
		a.deleteSelected()
		return
	}
	a.mutate("", func() {
		next := ""
		for _, n := range nodes {
			if id, err := a.doc.Delete(n.ID); err == nil {
				next = id
			}
		}
		if n, _ := a.doc.Find(next); n != nil {
			a.selected = next
		} else {
			a.selected = a.shownRoot().ID
		}
	})
	a.multi = nil
}

// setStatusAll gives the nodes selected a status, making them tasks.
func (a *app) setStatusAll(s model.Status) {
	a.mutate("", func() {
		for _, n := range a.selection() {
			n.SetStatus(s, a.now())
		}
	})
}

// toggleTagAll puts a tag on all the nodes selected, or, when all have it,
// takes it off them.
func (a *app) toggleTagAll(tag string) {
	sel := a.selection()
	all := true
	for _, n := range sel {
		all = all && n.HasTag(tag)
	}
	a.mutate("", func() {
		for _, n := range sel {
			i := slices.Index(n.Tags, tag)
			switch {
			case all && i >= 0:
				n.Tags = slices.Delete(slices.Clone(n.Tags), i, i+1)
			case !all && i < 0:
				n.Tags = append(slices.Clone(n.Tags), tag)
			}
			if len(n.Tags) == 0 {
				n.Tags = nil
			}
		}
	})
	a.addTag(tag)
}

// multiPanel is the panel while several nodes are selected: what applies
// to them all.
func (a *app) multiPanel() {
	sel := a.selection()
	ui.Column().Style(style.Padding(12, 16), style.Gap(14)).Children(func() {
		ui.Textf("已选 %d 个主题", len(sel)).Style(style.FontSize(15), style.FontWeight(style.Bold))
		ui.Text("按住 ⇧ 或 ⌘ 点击主题加入或移出选择；Esc 取消多选。").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		ui.Field("任务状态", func() {
			ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
				for _, s := range model.Statuses {
					// TODO(mygo 1.0): button no longer takes a context: give the key to the element it makes with .Key
					button(s.Label()).OnClick(func() {
						a.setStatusAll(s)
					})
				}
			})
		})
		ui.Field("标签（全部有则取消）", func() {
			ui.Row().Style(style.Wrap(true), style.Gap(6)).Children(func() {
				for _, tag := range a.allTags() {
					all := true
					for _, n := range sel {
						all = all && n.HasTag(tag)
					}
					// TODO(mygo 1.0): tagChip no longer takes a context: give the key to the element it makes with .Key
					tagChip(tag, tag, all, 12).Label("标签 " + tag).OnClick(func() {
						a.toggleTagAll(tag)
					})
				}
			})
		})
		ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
			button("复制 ⌘C").OnClick(func() {
				a.copyNodes(false)
			})
			button("剪切 ⌘X").OnClick(func() {
				a.copyNodes(true)
			})
			button("删除").Style(style.TextColor(style.Palette.Danger)).OnClick(func() {
				a.later(a.deleteSelection)
			})
		})
	})
}

// copyNodes puts the nodes selected on the clipboard: this app's, to
// paste as nodes here or in another map, and the system's, as a Markdown
// outline for other apps. cut deletes them then.
func (a *app) copyNodes(cut bool) {
	nodes := a.topSelection()
	if len(nodes) == 0 {
		if n, _ := a.selectedNode(); n != nil {
			nodes = []*model.Node{n} // the root copies; it does not cut
			cut = false
		} else {
			return
		}
	}
	a.clip, a.clipCut = nil, nil
	for _, n := range nodes {
		c := n.Copy()
		a.clip = append(a.clip, c)
		if cut {
			if a.clipCut == nil {
				a.clipCut = map[string]string{}
			}
			pairIDs(a.clipCut, c, n) // the clipboard's ID to the one it had
		}
	}
	a.clipAssets, a.clipFrom = model.AssetsDir(a.path), a.path
	a.clipText = model.MarkdownNodes(nodes)
	a.plat.CopyText(a.clipText)
	if cut {
		a.deleteSelection()
		a.tell("已剪切 " + strconv.Itoa(len(nodes)) + " 个主题")
	} else {
		a.tell("已复制 " + strconv.Itoa(len(nodes)) + " 个主题")
	}
}

// paste puts what is on the clipboard under the node selected: nodes
// copied in this app, a picture, or text, a node a line, nested by its
// indentation as an outline is.
func (a *app) paste() bool {
	parent, _ := a.selectedNode()
	if parent == nil {
		return false
	}
	text := a.plat.ClipboardText()
	var nodes []*model.Node
	switch {
	case a.clip != nil && text == a.clipText:
		var carry func()
		nodes, carry = a.clipNodes()
		defer carry()
	case a.pasteImage():
		return true
	case strings.TrimSpace(text) != "":
		nodes = model.ParseOutline(text)
	}
	if len(nodes) == 0 {
		return false
	}
	a.mutate("", func() {
		parent.Children = append(parent.Children, nodes...)
		parent.Collapsed = false
	})
	a.multi = nil
	a.selected = nodes[0].ID
	for _, n := range nodes[1:] {
		a.toggleSelect(n.ID)
	}
	a.reveal = true
	return true
}

// clipNodes are the clipboard's topics, to put into the open map: copies,
// with IDs of their own. Topics cut come back the first time as
// themselves, by the IDs they had, as a branch moved to another map does:
// what links to them (mindmap:…#id on a topic, <mindmap:…> in a thought)
// still finds them, where a cut and a paste, which is how a branch is
// moved by the keys, left every such link pointing at nothing. Pasted
// again they are copies; and copies the first time too when one of those
// IDs is in the map, the cut having been undone, or when the map is not
// the one they were cut from: that map's steps outlive its being left,
// and ⌘Z there brought the topics back by the IDs another map had by
// then, one 图解 and one place in the links' index serving both. carry,
// run once they are in the map, has what was drawn of them follow them
// (carryDias).
func (a *app) clipNodes() (nodes []*model.Node, carry func()) {
	cut := a.clipCut
	a.clipCut = nil // moved once
	same := cut != nil && a.clipFrom == a.path
	for _, had := range cut {
		if a.file.Node(had) != nil {
			same = false
			break
		}
	}
	ids := map[string]string{} // of topics cut: the ID each had to the one it has now
	for _, n := range a.clip {
		c := n.Copy()
		if same {
			c = n.Clone()
			var back func(m *model.Node)
			back = func(m *model.Node) {
				if had, ok := cut[m.ID]; ok {
					m.ID = had
					ids[had] = had
				}
				for _, ch := range m.Children {
					back(ch)
				}
				if t := m.SummaryTopic(); t != nil {
					back(t)
				}
			}
			back(c)
		} else if cut != nil {
			now := map[string]string{}
			pairIDs(now, n, c)
			for clip, to := range now {
				if had, ok := cut[clip]; ok {
					ids[had] = to
				}
			}
		}
		copyAssets(c, a.clipAssets, model.AssetsDir(a.path))
		nodes = append(nodes, c)
	}
	return nodes, func() {
		if len(ids) > 0 {
			a.carryDias(ids)
		}
	}
}

// copyAssets copies the pictures of nodes from one map's assets folder to
// another's, as they are pasted or moved there.
func copyAssets(n *model.Node, from, to string) {
	var walk func(n *model.Node)
	walk = func(n *model.Node) {
		if from != to {
			for _, f := range n.Files {
				copyAsset(from, to, f.File)
			}
		}
		if n.Image != nil && from != to {
			src := filepath.Join(from, n.Image.File)
			dst := filepath.Join(to, n.Image.File)
			if data, err := os.ReadFile(src); err == nil {
				if _, err := os.Stat(dst); err != nil {
					_ = os.MkdirAll(to, 0o755)
					_ = os.WriteFile(dst, data, 0o644)
				}
			}
		}
		// The pictures in its note too: left behind, the note of a branch
		// moved to another map showed a picture missing.
		if from != to {
			for _, m := range notePictureFile.FindAllStringSubmatch(n.Note, -1) {
				copyAsset(from, to, m[1])
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
		if t := n.SummaryTopic(); t != nil {
			walk(t)
		}
	}
	walk(n)
}

// notePictureFile finds the file of each picture in a note's Markdown.
var notePictureFile = regexp.MustCompile(`!\[[^\]]*\]\(` + assetScheme + `([^)\s]+)[^)]*\)`)

// expandTo opens the canvas down to the depth (0: all) below the middle.
func (a *app) expandTo(depth int) {
	if a.doc == nil {
		return
	}
	d := a.shownDoc()
	a.mutate("", func() { d.ExpandTo(depth) })
	a.cam().placed = false
	a.multi = nil
	// The node selected may now be folded away: the nearest node shown
	// above it is selected instead.
	path := a.doc.Path(a.selected)
	for i, n := range path {
		if n.Collapsed && i < len(path)-1 && d.Root.Contains(n.ID) {
			a.selected = n.ID
			break
		}
	}
}

// levelMenu folds the map to a level, or opens it all (⌥1–9, ⌥0).
func (a *app) levelMenu(m *ui.Menu) {
	if m.Item("全部折叠（只看中心主题）").Chosen() {
		a.later(a.foldAll)
	}
	for i := 1; i <= 4; i++ {
		if m.Item(fmt.Sprintf("展开到第 %d 层", i)).Shortcut(ui.Alt, ui.Key0+ui.Key(i)).Chosen() {
			a.later(func() { a.expandTo(i) })
		}
	}
	if m.Item("全部展开").Shortcut(ui.Alt, ui.Key0).Chosen() {
		a.later(func() { a.expandTo(0) })
	}
}

// foldAll folds the map to its center topic.
func (a *app) foldAll() {
	if a.doc == nil {
		return
	}
	d := a.shownDoc()
	a.mutate("", func() {
		d.ExpandTo(1)
		d.Root.Collapsed = len(d.Root.Children) > 0
	})
	a.cam().placed = false
	a.multi = nil
	a.selected = d.Root.ID
}

// setCollapsedBelow opens or folds every node under one.
func (a *app) setCollapsedBelow(n *model.Node, collapsed bool) {
	a.mutate("", func() {
		var walk func(m *model.Node)
		walk = func(m *model.Node) {
			for _, c := range m.Children {
				c.Collapsed = collapsed && len(c.Children) > 0
				walk(c)
			}
		}
		walk(n)
		n.Collapsed = false
	})
}

// copyAsset copies a file of one assets folder to another, unless there.
func copyAsset(from, to, name string) {
	dst := filepath.Join(to, name)
	if _, err := os.Stat(dst); err == nil {
		return
	}
	if data, err := os.ReadFile(filepath.Join(from, name)); err == nil {
		_ = os.MkdirAll(to, 0o755)
		_ = os.WriteFile(dst, data, 0o644)
	}
}
