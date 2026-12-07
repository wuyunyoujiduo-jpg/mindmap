package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// nodeView draws one node at its box.
func (a *app) nodeView(c *ui.Context, n *model.Node, depth int, box layout.Rect, accent ui.Color) {
	t := c.Theme()
	cam := a.cam()
	z := cam.Zoom
	p := a.parts(n)
	// Under a lens with nothing chosen (lensOver) the middle, which is
	// what is chosen then, shows no ring: nothing is.
	selected := a.isSelected(n.ID) && !(depth == 0 && a.lensQuiet)
	editing := n.ID == a.editing
	side := 0 // where a node dragged over it would go: -1 before it, 1 after

	el := ui.Row(c).Absolute().Left(cam.X+box.X*z).Top(cam.Y+box.Y*z).Size(box.W*z, box.H*z).
		Padding(0, nodePadX*z).Gap(nodeGap * z).AlignItems(ui.Center).Radius(8 * z)
	if sc := a.layerS; sc != 0 { // a pinch: as drawn when it began, scaled to the camera now (pinchLayer)
		x, y := cam.X+box.X*z, cam.Y+box.Y*z
		el.Transform(ui.Scaling(sc, sc).Then(ui.Translation(a.layerO[0]+(sc-1)*x, a.layerO[1]+(sc-1)*y))).TransformOrigin(0, 0)
	}
	iw, ih := thumbSize(n.Image)
	if iw > 0 { // the title's row goes below the picture
		el.Padding((nodePadY+ih+thumbGap)*z, nodePadX*z, nodePadY*z)
	}
	// As XMind draws them: a dark central topic, main topics filled with
	// their branch's color, and subtopics tinted with it; then the node's
	// own style.
	st := styleOf(n)
	var fill ui.Color
	filled := false // with a fill whose text color differs from the canvas's
	// Quietly: the central topic solid, the main topics tinted with their
	// branch's color and written in a deep shade of it, and the topics
	// below them all alike, on a faint gray.
	// The central topic in the ink; the main topics on a pastel of their
	// branch's color, written in the ink; those below on a faint tint.
	branchText := t.Text
	switch depth {
	case 0:
		fill, filled = lookOf(a.doc.Style).root(t), true
		el.Radius(12 * z)
	case 1:
		tint := float32(0.26)
		if t.Dark {
			tint = 0.34
		}
		fill = accent.Alpha(tint)
		el.Radius(10 * z)
	default:
		tint := float32(0.09)
		if t.Dark {
			tint = 0.16
		}
		fill = accent.Alpha(tint)
		el.Radius(8 * z)
	}
	// A summary's topic: a pill outlined in its branch's color, its text
	// in it too, lightly tinted, unlike the topics it sums up.
	summary := a.summaryTopics[n.ID] && st.Fill == "" && st.Shape == "" && st.Border == ""
	if summary {
		fill, filled = accent.Alpha(0.07), false
		el.Radius(999).Border(1.5*z, accent)
	}
	if st.Fill != "" {
		fill, filled = ui.Hex(st.Fill), true
	}
	switch st.Shape {
	case model.ShapeRect:
		el.Radius(2 * z)
	case model.ShapeRounded:
		el.Radius(8 * z)
	case model.ShapePill:
		el.Radius(999)
	case model.ShapeUnderline, model.ShapeNone:
		el.Radius(0)
		if st.Fill == "" {
			fill, filled = ui.Color{}, false
		}
		if st.Shape == model.ShapeUnderline {
			el.BorderWidth(0, 0, 2*z, 0).BorderColor(accent)
		}
	}
	el.Background(fill)
	onFill := t.Text
	if depth == 1 {
		onFill = branchText
	}
	if filled {
		onFill = textOn(fill)
	}
	if summary {
		onFill = accent.MixOklab(t.Text, 0.4) // toward the text, to read on the canvas
	}
	if st.Color != "" {
		onFill = ui.Hex(st.Color)
	}
	el.TextColor(onFill)
	if st.Border != "" {
		el.Border(max(st.BorderWidth, 1)*z, ui.Hex(st.Border))
	}
	// Through a lens (lens.go) a topic is a step of the lens's one hue,
	// whatever its branch's color or its own: its fill, its words in the
	// ink; the step that has none is white with a hairline, its words
	// muted. Its shape stays, and the middle stays in the ink.
	lt, lensed := lensTopic{}, false
	if a.lensShown != nil && depth > 0 {
		lt, lensed = a.lensShown.topics[n.ID]
	}
	if lensed {
		var plain bool
		fill, plain = lensFill(t, a.lensShown.lens, lt.step)
		filled, onFill = false, t.Text
		el.Background(fill).BorderWidth(0, 0, 0, 0)
		if plain {
			onFill = t.TextMuted
			el.Border(1, hairline(t))
		}
		el.TextColor(onFill)
		if el.Hovered() {
			el.Tooltip(a.lensFact(n.ID))
		}
	}
	el.Font(drawnFont(a.doc.Style.Font))
	if selected {
		el.Border(2*z, t.Accent)
	}
	if a.filtering() && !a.highlighted(n) {
		el.Opacity(0.35)
	} else if a.filtering() {
		el.Shadow(0, 0, 0, 3*z, ui.Hex("#facc15").Alpha(0.6))
	}
	if n.Task != nil && n.Task.Status == model.StatusDone {
		el.Opacity(0.7)
	}
	label := n.Title
	if n.Task != nil {
		label += "，" + n.Task.Status.Label()
	}
	el.Label(label)

	// Selecting, editing, dragging.
	if !editing {
		adding := a.mods&(ui.Shift|ui.Cmd) != 0 // adds to the selection, or takes out
		if a.relFrom != "" {                    // drawing a relation line: this node ends it
			if el.Pressed() {
				id := n.ID
				a.later(func() { a.endRelation(id) })
			}
			el.Cursor(ui.CursorCrosshair)
		} else if el.Pressed() && a.selRel != "" {
			a.selRel = "" // a node pressed: the line is no longer selected
			if !adding {
				a.commitEditIfAny()
				a.selected, a.multi = n.ID, nil
			}
		} else if el.Pressed() && !adding && (n.ID != a.selected || len(a.multi) > 0) {
			a.commitEditIfAny()
			a.selected, a.multi = n.ID, nil
		}
		if el.Clicked() && adding {
			a.commitEditIfAny()
			a.toggleSelect(n.ID)
		}
		if el.DoubleClicked() {
			a.startEdit(n.ID)
		}
		if depth == 0 && el.Clicked() {
			a.lensRoot = true // chosen by hand: under a lens its page shows, not the lens's
		}
		if depth == 0 {
			// The central node carries the whole map: dragging it moves
			// the canvas.
			if dx, dy, ok := el.Dragged(); ok {
				cam.X += dx
				cam.Y += dy
			}
			if el.Pressed() {
				el.Cursor(ui.CursorGrabbing)
			} else {
				el.Cursor(ui.CursorGrab)
			}
		} else if n.Pos != nil && a.doc.IsFloating(n.ID) {
			// A floating topic goes where it is dragged, and let go over
			// a topic it goes under it: that topic shows it would take it.
			// The pointer is told from the box as it was laid out last,
			// before what the last frame moved it by.
			if dx, dy, ok := el.Dragged(); ok {
				if a.floatDrag != n.ID && (dx != 0 || dy != 0) {
					a.floatDrag, a.floatMoved = n.ID, [2]float32{}
				}
				if a.floatDrag == n.ID { // moved: a press alone shows nothing
					x, y, _ := el.PointerPosition()
					a.floatOver = a.nodeAt(box.X-a.floatMoved[0]+x/z, box.Y-a.floatMoved[1]+y/z, n)
					a.floatMoved = [2]float32{dx / z, dy / z}
				}
				if dx != 0 || dy != 0 {
					a.mutate("float:"+n.ID, func() { n.Pos.X += dx / z; n.Pos.Y += dy / z })
				}
			}
			if _, _, ok := el.DragEnded(); ok && a.floatDrag == n.ID && a.floatOver != "" {
				id, to := n.ID, a.floatOver
				a.later(func() { a.joinFloating(id, to) })
			}
			if _, held := el.PressedButton(); !held && a.floatDrag == n.ID {
				a.floatDrag, a.floatOver = "", ""
			}
			el.Cursor(ui.CursorGrab)
		} else {
			// Other nodes are dropped on a node to move under it, and on
			// the bare canvas to stand there, out of the tree. On a phone
			// a finger held still takes one up (MyGo's long press), and one
			// that moves at once pans the canvas, as on its blank.
			if narrowLayout {
				a.carryTopic(c, el, n, box, cam)
			} else {
				el.Drag(nodeDrag{n.ID}).Cursor(ui.CursorPointer)
			}
			if at, ok := el.DragMissed(); ok && !summary {
				id := n.ID
				a.later(func() { a.floatDropped(id, at.X, at.Y) })
			}
		}
		// A node dropped on it moves under it, or, near the edge its
		// siblings are on, before or after it; a document or a map from
		// the sidebar is linked to it.
		if d, over := ui.DragOver[canvasDrop](el); over {
			if nd, ok := d.(nodeDrag); !ok || nd.ID != n.ID {
				if !ok {
					el.Border(2*z, t.Accent).BorderStyle(ui.BorderDashed)
				} else if side = a.dropSide(el, n, box, nd.ID); side == 0 {
					el.Border(2*z, t.Accent).BorderStyle(ui.BorderDashed)
				}
			}
		}
		if a.floatOver == n.ID || a.carryOver == n.ID && a.carry != "" {
			el.Border(2*z, t.Accent).BorderStyle(ui.BorderDashed)
		}
		if a.carry == n.ID {
			el.Opacity(0.35) // taken up: its ghost follows the finger (phoneCanvasFoot)
		}
		if d, ok := ui.Drop[canvasDrop](el); ok {
			id := n.ID
			switch d := d.(type) {
			case nodeDrag:
				if side := a.dropSide(el, n, box, d.ID); side != 0 {
					a.later(func() { a.placeNode(d.ID, id, side > 0) })
					break
				}
				a.later(func() { a.moveNode(d.ID, id) })
			case fileDrag:
				a.later(func() { a.dropMaterial(id, d) })
			case clipDrag:
				a.later(func() { a.dropClipOnNode(id, d.id) })
			}
		}
		if !narrowLayout { // a phone's long press takes the topic up; its menu is the bar's ⋯
			el.ContextMenu(func(m *ui.Menu) { a.nodeMenu(m, n, depth) })
		}
		if files := el.DroppedFiles(); len(files) > 0 {
			a.later(func() { a.dropFiles(n, files) })
		}
	}

	// Marks read on the node's fill: on filled topics, in the fill's text
	// color.
	muted := t.TextMuted
	if filled {
		muted = onFill.Alpha(0.75)
	}
	linkCol := accentOn(filled, onFill, t.Accent)
	if lensed {
		linkCol = muted // a lens has one hue: the links' accent would be a second
	}
	el.Children(func() {
		if side != 0 { // a bar on the edge the node dragged would go by
			bar := ui.Box(c.Key("drop-bar")).Absolute().Background(t.Accent).Radius(2 * z).PassThrough()
			const thick, out = 4, 7
			switch across := a.siblingsAcross(n); {
			case across && side < 0:
				bar.Left(-out*z).Top(0).Size(thick*z, box.H*z)
			case across:
				bar.Left((box.W+out-thick)*z).Top(0).Size(thick*z, box.H*z)
			case side < 0:
				bar.Left(0).Top(-out*z).Size(box.W*z, thick*z)
			default:
				bar.Left(0).Top((box.H+out-thick)*z).Size(box.W*z, thick*z)
			}
		}
		if iw > 0 {
			a.thumbnail(c, n, iw*z, ih*z).Absolute().Left((box.W - iw) / 2 * z).Top(nodePadY * z)
			if a.pictureOnly(n) {
				return // the picture alone, no title under it
			}
		}
		if n.Task != nil {
			if !n.HasStatusMarker() { // its progress marker shows the status
				a.taskCheck(c, n, checkSize*z)
			}
		}
		for _, m := range n.Markers {
			// A click goes to the next marker of its group, as in XMind;
			// its menu takes it off.
			mk := markerView(c, m, markerSize(depth)*z).Cursor(ui.CursorPointer).Tooltip(markerName(m) + "（点击切换）")
			if mk.Clicked() {
				a.later(func() {
					a.mutate("", func() {
						if i := slices.Index(n.Markers, m); i >= 0 {
							n.Markers[i] = nextMarker(m)
							n.FollowProgress(a.now())
						}
					})
				})
			}
			mk.ContextMenu(func(menu *ui.Menu) {
				if menu.Item("移除「" + markerName(m) + "」").Chosen() {
					a.later(func() { a.toggleMarker(n, m) })
				}
			})
		}
		size := fontSize(n, depth) * z
		tw, th := a.titleBox(c, n, depth)
		if editing {
			// A text area, wrapping as the title will, rather than a line
			// that scrolls what was typed first out of view. Enter ends
			// the edit; a title has no line breaks.
			// On a light ground of its own, whatever the node's fill: the
			// caret, drawn in the accent color, and the selection show.
			// As high as the title is laid out: should the field wrap a
			// line the title does not, it scrolls rather than spill out
			// of the node.
			// The ground reaches past the title by its padding (the margins
			// pull it back), so the text keeps the title's whole width.
			in := ui.TextAreaBase(c.Key("edit"), &a.editText).FontSize(size).FontWeight(fontWeight(n, depth)).
				Font(drawnFont(a.doc.Style.Font)).Placeholder("新主题").Width((tw+6)*z).Height((th+4)*z).AutoFocus().
				Background(t.Background).TextColor(t.Text).Radius(4*z).Margin(-2*z, -3*z).Padding(2*z, 3*z)
			if c := in.Composing(); c != a.editComposing {
				a.editComposing = c // the node makes room, from the next frame
			}
			// A picture pasted, not text, goes on the node, as on the canvas.
			in.OnPaste(func(text string) bool { return text == "" && a.pasteImage() })
			in.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyTab && ev.Mods == 0 && a.editing == n.ID {
					// A #word begun: Tab makes it the first tag offered.
					if part, tag, ok := a.titleTagTab("canvas:"+n.ID, a.editText); ok {
						a.takeTitleTag(n, part, tag)
						return true
					}
					return false
				}
				if ev.Kind != ui.InputKeyDown || ev.Key != ui.KeyEnter || ev.Mods&^ui.Shift != 0 || a.editing != n.ID {
					return false
				}
				a.commitEdit()
				return true
			})
			// A #word being written: under the title, whether it is to be a
			// tag, a click or Tab making it one; not chosen, it stays words of
			// the title. Every #word a tag was a rule the user could not see,
			// nor say no to (0.98.1).
			offering := a.tagOfferShown("canvas:"+n.ID, a.editText) // as the frame began: Escape below puts it away
			a.titleTagOffer(c, in, "canvas:"+n.ID, a.editText, func(part, tag string) { a.takeTitleTag(n, part, tag) })
			if strings.ContainsAny(a.editText, "\r\n\t") { // pasted lines join
				a.editText = strings.Join(strings.Fields(strings.ReplaceAll(a.editText, "\r", "\n")), " ")
			}
			if in.Changed() {
				a.reveal = true // the node grows as it is typed in: keep it in view
			}
			if in.Shortcut(0, ui.KeyEscape) {
				if offering {
					// The offer of a tag put away, the edit going on: its hint
					// says Esc 收起, and Esc ended the edit, the words lost.
					a.dismissTagOffer("canvas:"+n.ID, a.editText)
				} else {
					a.cancelEdit()
				}
			} else if in.Focused() {
				if !a.editFocus {
					// The caret at the end: a selection replaced by an input
					// method's text puts its candidates at the screen's corner.
					n := utf8.RuneCountInString(a.editText)
					in.SetTextSelection(n, n)
				}
				a.editFocus = true
			} else if a.editFocus {
				a.commitEdit() // the focus went elsewhere
			}
			// Its tags show as it is edited, where they stand, each taken
			// off by a click: they went with the title, and could not be seen
			// nor changed while it was written.
			for _, tag := range n.Tags {
				chip := tagChip(c.Key("edit-tag:"+tag), tag, tag+" ✕", false, markSize*z).KeepFocus().
					Label("去掉标签 " + tag).Tooltip("点一下去掉这个标签")
				if chip.Clicked() {
					tg := tag
					a.later(func() { a.toggleTag(n, tg) })
				}
			}
			return
		}
		// The web addresses written in it show as links: the node's mark
		// opens them.
		var spans []ui.Span
		last := 0
		for _, r := range titleLinks(n.Title) {
			spans = append(spans, ui.Span{Text: n.Title[last:r[0]]},
				ui.Span{Text: n.Title[r[0]:r[1]], Color: linkCol, Underline: true})
			last = r[1]
		}
		spans = append(spans, ui.Span{Text: n.Title[last:]})
		title := ui.RichText(c, spans...).FontSize(size).FontWeight(fontWeight(n, depth)).Width(tw * z).Shrink(0)
		if a.titleOneLine(c, n, depth) {
			title.NoWrap() // as measured, whatever the zoom does to the glyphs
		}
		if n.Task != nil && n.Task.Status == model.StatusDone || st.Strike {
			title.Strikethrough()
		}
		if st.Italic {
			title.Italic()
		}
		if st.Underline {
			title.Underline()
		}
		switch st.Align {
		case "center":
			title.TextAlign(ui.Center)
		case "right":
			title.TextAlign(ui.End)
		}
		for _, tag := range p.tags {
			if filled {
				size := markSize * z
				ui.Box(c.Key("tag:"+tag)).Padding(size*0.15, size*0.55).Radius(999).Background(onFill.Alpha(0.22)).
					PassThrough().Children(func() {
					ui.Text(c, tag).FontSize(size).TextColor(onFill).NoWrap()
				})
				continue
			}
			tagChip(c.Key("tag:"+tag), tag, tag, false, markSize*z).PassThrough()
		}
		if p.more > 0 {
			ui.Text(c, "+"+strconv.Itoa(p.more)).FontSize(markSize * z).TextColor(muted).NoWrap()
		}
		if pg := a.progress[n.ID]; pg[1] > 0 {
			ui.Row(c.Key("progress")).Gap(3 * z).AlignItems(ui.Center).PassThrough().
				Tooltip(fmt.Sprintf("下级任务完成 %d / %d", pg[0], pg[1])).Children(func() {
				progressRing(c, pg, markSize*z, onFill, accent)
				ui.Text(c, progressText(pg)).FontSize(markSize * z).TextColor(muted).NoWrap()
			})
		}
		if p.due != "" {
			col := muted
			if n.Task.Overdue(a.now()) && !filled {
				col = t.Danger
			}
			ui.Text(c, p.due).FontSize(markSize * z).TextColor(col).NoWrap()
		}
		if p.note {
			a.noteMark(c, n, (markSize+3)*z, muted)
		}
		if a.noteEditing == n.ID && !exportingNow(a) {
			a.notePopover(c, el, n)
		}
		if f := a.diaOf(n.ID); f != nil && !exportingNow(a) {
			a.diaMark(c, f, z)
		}
		if m := filesMark(n); m != "" {
			var names []string
			for _, f := range n.Files {
				names = append(names, f.Name)
			}
			clip := ui.Box(c.Key("files")).Cursor(ui.CursorPointer).Label("打开附件").
				Tooltip("附件：" + strings.Join(names, "、") + "（点击打开第一个）")
			if clip.Clicked() {
				f := n.Files[0]
				a.later(func() { a.openAttachment(f) })
			}
			clip.Children(func() { ui.Text(c, m).FontSize(markSize * z).TextColor(muted).NoWrap() })
		}
		if links := nodeLinks(n); len(links) > 0 {
			// One link opens; several are listed. Their names are worked
			// out under the pointer only, as each looks up a clip or a map.
			mark := ui.Box(c.Key("links")).Cursor(ui.CursorPointer).Label("打开链接")
			if mark.Hovered() {
				var tips []string
				for _, l := range links {
					_, label := a.linkLabel(l)
					tips = append(tips, label)
				}
				if len(links) == 1 {
					mark.Tooltip("点击打开：" + tips[0])
				} else {
					mark.Tooltip(fmt.Sprintf("%d 个链接：%s", len(links), strings.Join(tips, "、")))
				}
			}
			if len(links) == 1 {
				if mark.Clicked() {
					link := links[0]
					a.later(func() { a.openLink(link) })
				}
			} else {
				mark.Menu(func(m *ui.Menu) {
					for _, l := range links {
						icon, label := a.linkLabel(l)
						if strings.HasPrefix(label, "（") { // gone
							m.Item("⚠︎ " + label).Disabled(true)
							continue
						}
						if m.Item(strings.TrimSpace(icon + " " + label)).Chosen() {
							link := l
							a.later(func() { a.openLink(link) })
						}
					}
				})
			}
			mark.Children(func() {
				ui.Text(c, linksMark(links)).FontSize((markSize + 1) * z).TextColor(linkCol).NoWrap()
			})
		}
	})

	if lensed && a.lensShown.lens == lensSrc && lt.n > 0 {
		a.lensCount(c, n, [4]float32{box.X, box.Y, box.W, box.H}, a.boxes.Left[n.ID], lt.n)
	}
	// The button opening and closing the children, just right of the box.
	if len(n.Children) > 0 && (n.Collapsed || selected) {
		s := 18 * z
		foldX := cam.X + (box.X+box.W)*z + 3*z
		if a.boxes.Left[n.ID] {
			foldX = cam.X + box.X*z - 3*z - s
		}
		btn := ui.Box(c.Key("fold:"+n.ID)).Absolute().Left(foldX).Top(cam.Y+(box.Y+box.H/2)*z-s/2).
			Size(s, s).Radius(999).Center().Background(t.Background).Border(1, accent).Cursor(ui.CursorPointer)
		text := "−"
		if n.Collapsed {
			text = strconv.Itoa(len(n.Children))
			btn.Label("展开")
		} else {
			btn.Label("折叠")
		}
		btn.Children(func() {
			ui.Text(c, text).FontSize(11 * z).TextColor(accent).Bold()
		})
		if btn.Clicked() {
			a.selected = n.ID
			a.later(func() { a.toggleCollapse(n.ID) })
		}
	}
}

// nodeMenu is a node's context menu. Its actions wait until the map is
// built, as they change the nodes being walked.
// nodeMenu is what can be done with a topic, under the pointer's other
// key. The things done every day stand at its head and alone; the rest is
// in a submenu of its kind (插入, 任务, AI, 展开/折叠, 图片), and what a key
// does as well and nobody looks for here (编辑标题, F2 and a double click)
// is not in it: the user found it too long, with some thirty rows.
func (a *app) nodeMenu(m *ui.Menu, n *model.Node, depth int) {
	if !a.isSelected(n.ID) {
		a.selected, a.multi = n.ID, nil
	}
	if m.Item("添加子主题").Shortcut(0, ui.KeyTab).Chosen() {
		a.later(func() { a.addChild() })
	}
	if m.Item("添加同级主题").Shortcut(0, ui.KeyEnter).Chosen() {
		a.later(func() { a.addSibling() })
	}
	a.annotationMenu(m, n, depth)
	m.Separator()
	if m.Item("编辑备注…").Chosen() {
		a.noteEditing = n.ID
	}
	a.tagMenu(m, n)
	if m.Item("作为任务").Checked(n.Task != nil).Chosen() {
		a.later(func() { a.toggleTask(n) })
	}
	if n.Task != nil {
		m.Submenu("任务状态", func(m *ui.Menu) {
			for _, s := range model.Statuses {
				if m.Item(s.Label()).Checked(n.Task.Status == s).Chosen() {
					a.later(func() { a.setStatus(n, s) })
				}
			}
			m.Separator()
			if m.Item("在看板中显示").Chosen() {
				a.later(func() { a.showOnBoard(n.ID) })
			}
		})
	}
	m.Separator()
	if m.Item("复制").Shortcut(ui.Cmd, ui.KeyC).Chosen() {
		a.later(func() { a.copyNodes(false) })
	}
	if m.Item("剪切").Shortcut(ui.Cmd, ui.KeyX).Disabled(depth == 0).Chosen() {
		a.later(func() { a.copyNodes(true) })
	}
	if m.Item("粘贴为子主题").Chosen() {
		a.later(func() { a.paste() })
	}
	m.Separator()
	m.Submenu("AI", func(m *ui.Menu) {
		if m.Item("问 AI 关于这个主题…").Chosen() {
			id := n.ID
			a.later(func() { a.askAboutTopic(id) })
		}
		if m.Item("拆解成任务").Chosen() {
			a.later(a.aiBreakDown)
		}
		if a.diaOf(n.ID) != nil {
			if m.Item("看图解").Chosen() {
				a.later(func() { a.openDia(n.ID, "") })
			}
		} else if m.Item("画成图解").Disabled(!diaWorth(n)).Chosen() {
			a.later(func() { a.drawDia(n.ID, "") })
		}
	})
	if depth > 0 && m.Item("移到其他导图…").Chosen() {
		a.later(func() { a.openPalette(paletteMove) })
	}
	if a.shownRoot() == n && a.focusNode() != nil {
		if m.Item("退出聚焦").Shortcut(0, ui.KeyEscape).Chosen() {
			a.later(func() { a.focusOn("") })
		}
	} else if depth > 0 && m.Item("聚焦此分支").Shortcut(ui.Alt, ui.KeyEnter).Chosen() {
		id := n.ID
		a.later(func() { a.focusOn(id) })
	}
	if len(n.Children) > 0 {
		m.Submenu("展开/折叠", func(m *ui.Menu) {
			label := "折叠"
			if n.Collapsed {
				label = "展开"
			}
			if m.Item(label).Chosen() {
				a.later(func() { a.toggleCollapse(n.ID) })
			}
			if m.Item("展开全部下级").Chosen() {
				a.later(func() { a.setCollapsedBelow(n, false) })
			}
			if m.Item("折叠全部下级").Chosen() {
				a.later(func() { a.setCollapsedBelow(n, true) })
			}
		})
	}
	if n.Image != nil {
		m.Submenu("图片", func(m *ui.Menu) {
			if m.Item("查看大图").Chosen() {
				a.lightbox = n.ID
			}
			if img := n.Image; m.Item("复制图片").Chosen() {
				a.copyImage(img)
			}
			if m.Item("删除图片").Chosen() {
				a.later(func() { a.removeImage(n) })
			}
		})
	}
	m.Separator()
	label := "删除"
	if len(a.multi) > 0 {
		label = fmt.Sprintf("删除所选 %d 个主题", len(a.selection()))
	}
	if m.Item(label).Shortcut(0, ui.KeyDelete).Disabled(depth == 0 && len(a.multi) == 0).Chosen() {
		a.later(a.deleteSelection)
	}
}

// accentOn is the color of a link's mark on a node: the node's text on a
// fill, else the accent.
func accentOn(filled bool, onFill, accent ui.Color) ui.Color {
	if filled {
		return onFill
	}
	return accent
}

// progressOf counts the tasks under every node below root: done and all.
func progressOf(roots ...*model.Node) map[string][2]int {
	out := map[string][2]int{}
	var walk func(n *model.Node) [2]int
	walk = func(n *model.Node) [2]int {
		var sum [2]int
		for _, c := range n.Children {
			below := walk(c)
			sum[0] += below[0]
			sum[1] += below[1]
			if c.Task.Counted() { // as 今天 counts, an idea with no day not among them
				sum[1]++
				if c.Task.Status == model.StatusDone {
					sum[0]++
				}
			}
		}
		if sum[1] > 0 {
			out[n.ID] = sum
		}
		return sum
	}
	for _, root := range roots {
		walk(root)
	}
	return out
}

func progressText(pg [2]int) string { return fmt.Sprintf("%d/%d", pg[0], pg[1]) }

// progressRing draws how much of a node's tasks are done, as a pie.
func progressRing(c *ui.Context, pg [2]int, size float32, on, accent ui.Color) {
	frac := float32(pg[0]) / float32(pg[1])
	ui.Box(c).Size(size, size).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2
		p.FillPath(new(ui.Path).Circle(cx, cy, rad), on.Alpha(0.18))
		if frac <= 0 {
			return
		}
		col := ui.Hex("#22c55e")
		if frac >= 1 {
			p.FillPath(new(ui.Path).Circle(cx, cy, rad), col)
			return
		}
		path := new(ui.Path).MoveTo(cx, cy)
		const steps = 24
		for i := 0; i <= steps; i++ {
			ang := -math.Pi/2 + 2*math.Pi*float64(frac)*float64(i)/steps
			path.LineTo(cx+rad*float32(math.Cos(ang)), cy+rad*float32(math.Sin(ang)))
		}
		p.FillPath(path.Close(), col)
	})
}
