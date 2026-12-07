package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// nodeView draws one node at its box.
func (a *app) nodeView(n *model.Node, depth int, box layout.Rect, accent style.Color) {
	c := ui.Current()
	t := c.Theme()
	cam := a.cam()
	z := cam.Zoom
	p := a.parts(n)
	// Under a lens with nothing chosen (lensOver) the middle, which is
	// what is chosen then, shows no ring: nothing is.
	selected := a.isSelected(n.ID) && !(depth == 0 && a.lensQuiet)
	editing := n.ID == a.editing
	side := 0 // where a node dragged over it would go: -1 before it, 1 after

	// TODO(mygo 1.0): .Left(cam.X + box.X*z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(cam.Y + box.Y*z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(nodePadX * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(nodeGap * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(8 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().Style(style.Position(style.Absolute), style.Left(cam.X+box.X*z), style.Top(cam.Y+box.Y*z), style.Padding(0, nodePadX*z), style.Gap(nodeGap*z), style.Align(style.Center), style.Radius(8*z)).Style(style.Width(box.W*z), style.Height(box.H*z))

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if sc := a.layerS; sc != 0 { // a pinch: as drawn when it began, scaled to the camera now (pinchLayer)
		x, y := cam.X+box.X*z, cam.Y+box.Y*z
		// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
		// TODO(mygo 1.0): an element's transform is attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate, s.Skew…, or s.Pose(s.Transform{…}), or ui.Transforms([]s.Transform{…}) in the order given); painting takes a ui.Matrix (p.Transform)
		el.Transform(ui.Scaling(sc, sc).Then(ui.Translation(a.layerO[0]+(sc-1)*x, a.layerO[1]+(sc-1)*y))).TransformOrigin(0, 0)
	}
	iw, ih := thumbSize(n.Image)
	if iw > 0 { // the title's row goes below the picture
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Padding((nodePadY+ih+thumbGap)*z, nodePadX*z, nodePadY*z))
	}
	// As XMind draws them: a dark central topic, main topics filled with
	// their branch's color, and subtopics tinted with it; then the node's
	// own style.
	st := styleOf(n)
	var fill style.Color
	filled := false // with a fill whose text color differs from the canvas's
	// The central topic in the ink; the main topics on a pastel of their
	// branch's color, written in the ink; those below on a faint tint.
	switch depth {
	case 0:
		fill, filled = lookOf(a.doc.Style).root(t), true
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(12 * z))
	case 1:
		tint := float32(0.26)
		if t.Dark {
			tint = 0.34
		}
		fill = accent.Alpha(tint)
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(10 * z))
	default:
		tint := float32(0.09)
		if t.Dark {
			tint = 0.16
		}
		fill = accent.Alpha(tint)
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(8 * z))
	}
	// A summary's topic: a pill outlined in its branch's color, its text
	// in it too, lightly tinted, unlike the topics it sums up.
	summary := a.summaryTopics[n.ID] && st.Fill == "" && st.Shape == "" && st.Border == ""
	if summary {
		fill, filled = accent.Alpha(0.07), false
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(999)).Style(style.BorderWidth(1.5*z), style.BorderColor(accent))
	}
	if st.Fill != "" {
		fill, filled = style.Hex(st.Fill), true
	}
	switch st.Shape {
	case model.ShapeRect:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(2 * z))
	case model.ShapeRounded:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(8 * z))
	case model.ShapePill:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(999))
	case model.ShapeUnderline, model.ShapeNone:
		// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Radius(0))
		if st.Fill == "" {
			fill, filled = style.Color{}, false
		}
		if st.Shape == model.ShapeUnderline {
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			el.Style(style.BorderWidth(0, 0, 2*z, 0)).Style(style.BorderColor(accent))
		}
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	el.Style(style.Background(fill))
	onFill := style.Palette.Text
	if filled {
		onFill = textOn(fill)
	}
	if summary {
		onFill = accent.MixOklab(t.Text, 0.4) // toward the text, to read on the canvas
	}
	if st.Color != "" {
		onFill = style.Hex(st.Color)
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	el.Style(style.TextColor(onFill))
	if st.Border != "" {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		el.Style(style.BorderWidth(max(st.BorderWidth, 1)*z), style.BorderColor(style.Hex(st.Border)))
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
		filled, onFill = false, style.Palette.Text
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Background(fill)).Style(style.BorderWidth(0, 0, 0, 0))
		if plain {
			onFill = style.Palette.TextMuted
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			el.Style(style.BorderWidth(1), style.BorderColor(hairline(t)))
		}
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		el.Style(style.TextColor(onFill))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if el.Hovered() {
			el.Tooltip(a.lensFact(n.ID))
		}
	}
	// TODO(mygo 1.0): .Font is an attribute now: put s.Font(…) in the element's Style, given a signal or a function of the state
	el.Style(style.Font(drawnFont(style.Resolve(a.doc.Style).Font())))
	if selected {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		el.Style(style.BorderWidth(2*z), style.BorderColor(style.Palette.Accent))
	}
	if a.filtering() && !a.highlighted(n) {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		el.Style(ui.LiveOpacity(0.35))
	} else if a.filtering() {
		// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Shadow(0, 0, 0, 3*z, style.Hex("#facc15").Alpha(0.6)))
	}
	if n.Task != nil && n.Task.Status == model.StatusDone {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		el.Style(ui.LiveOpacity(0.7))
	}
	label := n.Title
	if n.Task != nil {
		label += "，" + n.Task.Status.Label()
	}
	el.Label(label)

	// Selecting, editing, dragging.
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !editing {
		adding := a.mods&(ui.Shift|ui.Cmd) != 0 // adds to the selection, or takes out
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		if a.relFrom != "" { // drawing a relation line: this node ends it
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			if el.Pressed() {
				id := n.ID
				a.later(func() { a.endRelation(id) })
			}
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			el.Style(style.Cursor(style.CursorCrosshair))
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
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if el.Clicked() && adding {
			a.commitEditIfAny()
			a.toggleSelect(n.ID)
		}
		// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
		if el.DoubleClicked() {
			a.startEdit(n.ID)
		}
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if depth == 0 && el.Clicked() {
			a.lensRoot = true // chosen by hand: under a lens its page shows, not the lens's
		}
		if depth == 0 {
			// The central node carries the whole map: dragging it moves
			// the canvas.
			// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
			if dx, dy, ok := el.Dragged(); ok {
				cam.X += dx
				cam.Y += dy
			}
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			if el.Pressed() {
				// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
				el.Style(style.Cursor(style.CursorGrabbing))
			} else {
				// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
				el.Style(style.Cursor(style.CursorGrab))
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
					// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
					x, y, _ := el.PointerPosition()
					a.floatOver = a.nodeAt(box.X-a.floatMoved[0]+x/z, box.Y-a.floatMoved[1]+y/z, n)
					a.floatMoved = [2]float32{dx / z, dy / z}
				}
				if dx != 0 || dy != 0 {
					a.mutate("float:"+n.ID, func() { n.Pos.X += dx / z; n.Pos.Y += dy / z })
				}
			}
			// TODO(mygo 1.0): DragEnded() is gone: use .OnDragging(func(bool) { … })
			if _, _, ok := el.DragEnded(); ok && a.floatDrag == n.ID && a.floatOver != "" {
				id, to := n.ID, a.floatOver
				a.later(func() { a.joinFloating(id, to) })
			}
			// TODO(mygo 1.0): PressedButton is gone: read Button of .OnPointer's ui.PointerEvent
			if _, held := el.PressedButton(); !held && a.floatDrag == n.ID {
				a.floatDrag, a.floatOver = "", ""
			}
			// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
			el.Style(style.Cursor(style.CursorGrab))
		} else {
			// Other nodes are dropped on a node to move under it, and on
			// the bare canvas to stand there, out of the tree. On a phone
			// a finger held still takes one up (MyGo's long press), and one
			// that moves at once pans the canvas, as on its blank.
			if narrowLayout {
				a.carryTopic(el, n, box, cam)
			} else {
				// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
				el.Drag(nodeDrag{n.ID}).Style(style.Cursor(style.CursorPointer))
			}
			// TODO(mygo 1.0): DragMissed() is gone: use .OnDragMissed(func(at ui.Point) { … })
			if at, ok := el.DragMissed(); ok && !summary {
				id := n.ID
				a.later(func() { a.floatDropped(id, at.X, at.Y) })
			}
		}
		// A node dropped on it moves under it, or, near the edge its
		// siblings are on, before or after it; a document or a map from
		// the sidebar is linked to it.
		// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
		if d, over := ui.DragOver[canvasDrop](el); over {
			if nd, ok := d.(nodeDrag); !ok || nd.ID != n.ID {
				if !ok {
					// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					el.Style(style.BorderWidth(2*z), style.BorderColor(style.Palette.Accent)).BorderStyle(style.Dashed)
				} else if side = a.dropSide(el, n, box, nd.ID); side == 0 {
					// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					el.Style(style.BorderWidth(2*z), style.BorderColor(style.Palette.Accent)).BorderStyle(style.Dashed)
				}
			}
		}
		if a.floatOver == n.ID || a.carryOver == n.ID && a.carry != "" {
			// TODO(mygo 1.0): .BorderStyle is an attribute now: put s.BorderStyle(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			el.Style(style.BorderWidth(2*z), style.BorderColor(style.Palette.Accent)).BorderStyle(style.Dashed)
		}
		if a.carry == n.ID {
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			el.Style(ui.LiveOpacity(0.35)) // taken up: its ghost follows the finger (phoneCanvasFoot)
		}
		// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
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
		// TODO(mygo 1.0): DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })
		if files := el.DroppedFiles(); len(files) > 0 {
			a.later(func() { a.dropFiles(n, files) })
		}
	}

	// Marks read on the node's fill: on filled topics, in the fill's text
	// color.
	muted := style.Palette.TextMuted
	if filled {
		muted = onFill.Alpha(0.75)
	}
	linkCol := accentOn(filled, onFill, style.Palette.Accent)
	if lensed {
		linkCol = muted // a lens has one hue: the links' accent would be a second
	}
	el.Children(func() {
		if side != 0 { // a bar on the edge the node dragged would go by
			// TODO(mygo 1.0): .Radius(2 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Key("drop-bar").Style(style.Position(style.Absolute), style.Background(style.Palette.Accent), style.Radius(2*z)).PassThrough(true)
			const thick, out = 4, 7
			switch across := a.siblingsAcross(n); {
			case across && side < 0:
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				bar.Style(style.Left(-out*z)).Style(style.Top(0)).Style(style.Width(thick*z), style.Height(box.H*z))
			case across:
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				bar.Style(style.Left((box.W+out-thick)*z)).Style(style.Top(0)).Style(style.Width(thick*z), style.Height(box.H*z))
			case side < 0:
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				bar.Style(style.Left(0)).Style(style.Top(-out*z)).Style(style.Width(box.W*z), style.Height(thick*z))
			default:
				// TODO(mygo 1.0): .Top is an attribute now: put s.Top(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
				bar.Style(style.Left(0)).Style(style.Top((box.H+out-thick)*z)).Style(style.Width(box.W*z), style.Height(thick*z))
			}
		}
		if iw > 0 {
			// TODO(mygo 1.0): .Left((box.W - iw) / 2 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(nodePadY * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			a.thumbnail(n, iw*z, ih*z).Style(style.Position(style.Absolute), style.Left((box.W-iw)/2*z), style.Top(nodePadY*z))
			if a.pictureOnly(n) {
				return // the picture alone, no title under it
			}
		}
		if n.Task != nil {
			if !n.HasStatusMarker() { // its progress marker shows the status
				a.taskCheck(n, checkSize*z)
			}
		}
		for _, m := range n.Markers {
			// A click goes to the next marker of its group, as in XMind;
			// its menu takes it off.
			mk := markerView(m, markerSize(depth)*z).Style(style.Cursor(style.CursorPointer)).Tooltip(markerName(m) + "（点击切换）")
			mk.OnClick(func() {
				a.later(func() {
					a.mutate("", func() {
						if i := slices.Index(n.Markers, m); i >= 0 {
							n.Markers[i] = nextMarker(m)
							n.FollowProgress(a.now())
						}
					})
				})
			})
			mk.ContextMenu(func(menu *ui.Menu) {
				if menu.Item("移除「" + markerName(m) + "」").Chosen() {
					a.later(func() { a.toggleMarker(n, m) })
				}
			})
		}
		size := fontSize(n, depth) * z
		tw, th := a.titleBox(n, depth)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
			// TODO(mygo 1.0): ui.TextAreaBase takes a signal in 1.0, not a pointer: keep a.editText in a *ui.Signal and pass it
			// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Font(drawnFont(a.doc.Style.Font)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Font(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width((tw + 6) * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height((th + 4) * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(4 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Margin(-2 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(2 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in := ui.TextAreaBase(&a.editText).
				Placeholder("新主题").Key("edit").Style(style.FontSize(size), style.FontWeight(style.Weight(fontWeight(n, depth))), style.Font(drawnFont(style.Resolve(a.doc.Style).Font())), style.Width((tw+6)*z), style.Height((th+4)*z), style.Background(style.Palette.
				Background), style.TextColor(style.Palette.
				Text), style.Radius(4*z), style.Margin(-2*z, -3*z), style.Padding(2*z, 3*z)).AutoFocus()

			if c := in.Composing(); c != a.editComposing {
				a.editComposing = c // the node makes room, from the next frame
			}
			// A picture pasted, not text, goes on the node, as on the canvas.
			in.OnPaste(func(text string) bool { return text == "" && a.pasteImage() })
			// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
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
			a.titleTagOffer(in, "canvas:"+n.ID, a.editText, func(part, tag string) { a.takeTitleTag(n, part, tag) })
			if strings.ContainsAny(a.editText, "\r\n\t") { // pasted lines join
				a.editText = strings.Join(strings.Fields(strings.ReplaceAll(a.editText, "\r", "\n")), " ")
			}
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				a.reveal = true // the node grows as it is typed in: keep it in view
			}
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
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
				// TODO(mygo 1.0): tagChip no longer takes a context: give the key to the element it makes with .Key
				chip := tagChip(tag, tag+" ✕", false, markSize*z).KeepFocus().
					Label("去掉标签 " + tag).Tooltip("点一下去掉这个标签")
				chip.OnClick(func() {
					tg := tag
					a.later(func() { a.toggleTag(n, tg) })
				})
			}
			return
		}
		// The web addresses written in it show as links: the node's mark
		// opens them.
		var spans []ui.Span
		last := 0
		for _, r := range titleLinks(n.Title) {
			spans = append(spans, ui.Span{Text: n.Title[last:r[0]]},
				ui.Span{Text: n.Title[r[0]:r[1]], Style: style.Of(style.TextColor(linkCol), style.Underline(true))})
			last = r[1]
		}
		spans = append(spans, ui.Span{Text: n.Title[last:]})
		// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Width(tw * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		title := ui.Spans(spans).Style(style.FontSize(size), style.FontWeight(style.Weight(fontWeight(n, depth))), style.Width(tw*z), style.NoShrink(true))
		if a.titleOneLine(n, depth) {
			// TODO(mygo 1.0): .NoWrap is an attribute now: put s.NoWrap(…) in the element's Style, given a signal or a function of the state
			title.Style(style.NoWrap(true)) // as measured, whatever the zoom does to the glyphs
		}
		if n.Task != nil && n.Task.Status == model.StatusDone || st.Strike {
			// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
			title.Style(style.Strikethrough(true))
		}
		if st.Italic {
			// TODO(mygo 1.0): .Italic is an attribute now: put s.Italic(…) in the element's Style, given a signal or a function of the state
			title.Style(style.Italic(true))
		}
		if st.Underline {
			// TODO(mygo 1.0): .Underline is an attribute now: put s.Underline(…) in the element's Style, given a signal or a function of the state
			title.Style(style.Underline(true))
		}
		switch st.Align {
		case "center":
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			title.Style(style.TextAlign(style.Center))
		case "right":
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			title.Style(style.TextAlign(style.End))
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, tag := range p.tags {
			if filled {
				size := markSize * z
				// TODO(mygo 1.0): .Padding(size * 0.15) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(onFill.Alpha(0.22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Key("tag:"+tag).Style(style.Padding(size*0.15, size*0.55), style.Radius(999), style.Background(onFill.Alpha(0.22))).
					PassThrough(true).Children(func() {
					// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(tag).Style(style.FontSize(size), style.TextColor(onFill), style.NoWrap(true))
				})
				continue
			}
			// TODO(mygo 1.0): tagChip no longer takes a context: give the key to the element it makes with .Key
			tagChip(tag, tag, false, markSize*z).PassThrough(true)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if p.more > 0 {
			// TODO(mygo 1.0): .FontSize(markSize * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("+"+strconv.Itoa(p.more)).Style(style.FontSize(markSize*z), style.TextColor(muted), style.NoWrap(true))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if pg := a.progress[n.ID]; pg[1] > 0 {
			// TODO(mygo 1.0): .Gap(3 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Key("progress").Style(style.Gap(3*z), style.Align(style.Center)).PassThrough(true).
				Tooltip(fmt.Sprintf("下级任务完成 %d / %d", pg[0], pg[1])).Children(func() {
				progressRing(pg, markSize*z, onFill, accent)
				// TODO(mygo 1.0): .FontSize(markSize * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(progressText(pg)).Style(style.FontSize(markSize*z), style.TextColor(muted), style.NoWrap(true))
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if p.due != "" {
			col := muted
			if n.Task.Overdue(a.now()) && !filled {
				col = style.Palette.Danger
			}
			// TODO(mygo 1.0): .FontSize(markSize * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(p.due).Style(style.FontSize(markSize*z), style.TextColor(col), style.NoWrap(true))
		}
		if p.note {
			a.noteMark(n, (markSize+3)*z, muted)
		}
		if a.noteEditing == n.ID && !exportingNow(a) {
			a.notePopover(el, n)
		}
		if f := a.diaOf(n.ID); f != nil && !exportingNow(a) {
			a.diaMark(f, z)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if m := filesMark(n); m != "" {
			var names []string
			for _, f := range n.Files {
				names = append(names, f.Name)
			}
			clip := ui.Box().Key("files").Style(style.Cursor(style.CursorPointer)).Label("打开附件").
				Tooltip("附件：" + strings.Join(names, "、") + "（点击打开第一个）")
			clip.OnClick(func() {
				f := n.Files[0]
				a.later(func() { a.openAttachment(f) })
			})
			clip.Children(func() {
				// TODO(mygo 1.0): .FontSize(markSize * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(m).Style(style.FontSize(markSize*z), style.TextColor(muted), style.NoWrap(true))
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if links := nodeLinks(n); len(links) > 0 {
			// One link opens; several are listed. Their names are worked
			// out under the pointer only, as each looks up a clip or a map.
			mark := ui.Box().Key("links").Style(style.Cursor(style.CursorPointer)).Label("打开链接")
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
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
				mark.OnClick(func() {
					link := links[0]
					a.later(func() { a.openLink(link) })
				})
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
				// TODO(mygo 1.0): .FontSize((markSize + 1) * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(linkCol) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(linksMark(links)).Style(style.FontSize((markSize+1)*z), style.TextColor(linkCol), style.NoWrap(true))
			})
		}
	})

	if lensed && a.lensShown.lens == lensSrc && lt.n > 0 {
		a.lensCount(n, [4]float32{box.X, box.Y, box.W, box.H}, a.boxes.Left[n.ID], lt.n)
	}
	// The button opening and closing the children, just right of the box.
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(n.Children) > 0 && (n.Collapsed || selected) {
		s := 18 * z
		foldX := cam.X + (box.X+box.W)*z + 3*z
		if a.boxes.Left[n.ID] {
			foldX = cam.X + box.X*z - 3*z - s
		}
		// TODO(mygo 1.0): .Left(foldX) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Top(cam.Y + (box.Y+box.H/2)*z - s/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn := ui.Box().Key("fold:"+n.ID).Style(style.Position(style.Absolute), style.Left(foldX), style.Top(cam.Y+(box.Y+box.H/2)*z-s/2), style.Radius(999), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.
			Background), style.BorderWidth(1), style.BorderColor(accent), style.Cursor(style.CursorPointer)).Style(style.Width(s), style.Height(s))
		text := "−"
		if n.Collapsed {
			text = strconv.Itoa(len(n.Children))
			btn.Label("展开")
		} else {
			btn.Label("折叠")
		}
		btn.Children(func() {
			// TODO(mygo 1.0): .FontSize(11 * z) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(style.FontSize(11*z), style.TextColor(accent), style.FontWeight(style.Bold))
		})
		// TODO(mygo 1.0): this handler changes a.selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		btn.OnClick(func() {
			a.selected = n.ID
			a.later(func() { a.toggleCollapse(n.ID) })
		})
	}
}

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
func accentOn(filled bool, onFill, accent style.Color) style.Color {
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
func progressRing(pg [2]int, size float32, on, accent style.Color) {
	frac := float32(pg[0]) / float32(pg[1])
	ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2
		p.FillPath(new(ui.Path).Circle(cx, cy, rad), on.Alpha(0.18))
		if frac <= 0 {
			return
		}
		col := style.Hex("#22c55e")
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
