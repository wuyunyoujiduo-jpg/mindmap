package main

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// nodeDrag is the value a node carries while it is dragged onto another.
type nodeDrag struct{ ID string }

// Sizes of a node's box at zoom 1.
const (
	nodePadX   = 14
	nodePadY   = 8
	nodeGap    = 6
	nodeHeight = 34
	rootHeight = 46
	titleMax   = 260
	titleMin   = 24
	markSize   = 11
	checkSize  = 15 // a task's check box
)

func titleSize(depth int) float32 {
	switch depth {
	case 0:
		return 18
	case 1:
		return 15
	}
	return 14
}

// nodeParts are what a node shows besides its title.
type nodeParts struct {
	title string
	tags  []string // at most two shown
	more  int      // tags not shown
	due   string
	note  bool
}

func (a *app) parts(n *model.Node) nodeParts {
	p := nodeParts{title: n.Title, note: n.Note != ""}
	if a.editing == n.ID {
		p.title = a.editText
	}
	if p.title == "" {
		p.title = " "
	}
	p.tags = n.Tags
	if len(p.tags) > 2 {
		p.tags, p.more = p.tags[:2], len(p.tags)-2
	}
	if n.Task != nil && n.Task.Due != nil {
		p.due = n.Task.Due.Format("1/2")
	}
	return p
}

// measureKey is a text measured, with how.
type measureKey struct {
	text, font string
	size, wrap float32
	weight     int
	italic     bool
}

// measureText is c.MeasureText, kept: the layout measures every node of
// the map at every frame, and their titles seldom change.
func (a *app) measureText(wrap float32, span ui.Span) (float32, float32) {
	c := ui.Current()
	k := measureKey{text: span.Text, font: span.Font, size: span.Size, wrap: wrap, weight: int(span.Weight), italic: span.Italic}
	if v, ok := a.measured[k]; ok {
		return v[0], v[1]
	}
	// TODO(mygo 1.0): c.MeasureText is gone: lay the text out with ui.ShapeText, or its spans with ui.ShapeRichText, and read its Width and Height
	w, h := c.MeasureText(wrap, span)
	if a.measured == nil || len(a.measured) > 50000 {
		a.measured = map[measureKey][2]float32{}
	}
	a.measured[k] = [2]float32{w, h}
	return w, h
}

// pictureOnly tells whether a node shows its picture alone: one with a
// picture and nothing else, its title the one given for now (新主题) or
// none, shows no title under it.
func (a *app) pictureOnly(n *model.Node) bool {
	if n.Image == nil || a.editing == n.ID {
		return false
	}
	if t := strings.TrimSpace(n.Title); t != "" && t != "新主题" {
		return false
	}
	return n.Task == nil && len(n.Markers) == 0 && len(n.Tags) == 0 && n.Note == "" && len(n.Links) == 0 &&
		filesMark(n) == "" && a.progress[n.ID][1] == 0
}

// measure sizes a node's box at zoom 1, as nodeView draws it.
func (a *app) measure() layout.Measure {
	return func(n *model.Node, depth int) (float32, float32) {
		if a.pictureOnly(n) {
			iw, ih := thumbSize(n.Image)
			return iw + 2*nodePadX, ih + 2*nodePadY
		}
		p := a.parts(n)
		tw, th := a.titleBox(n, depth)
		w := 2*nodePadX + tw
		if n.Task != nil {
			if !n.HasStatusMarker() {
				w += checkSize + nodeGap
			}
		}
		w += float32(len(n.Markers)) * (markerSize(depth) + nodeGap)
		for _, tag := range p.tags {
			mw, _ := a.measureText(0, ui.Span{Text: tag, Style: style.FontSize(markSize)})
			w += nodeGap + mw + markSize*1.1
		}
		if p.more > 0 {
			mw, _ := a.measureText(0, ui.Span{Text: fmt.Sprintf("+%d", p.more), Style: style.FontSize(markSize)})
			w += nodeGap + mw
		}
		if p.due != "" {
			mw, _ := a.measureText(0, ui.Span{Text: p.due, Style: style.FontSize(markSize)})
			w += nodeGap + mw
		}
		if pg := a.progress[n.ID]; pg[1] > 0 {
			mw, _ := a.measureText(0, ui.Span{Text: progressText(pg), Style: style.FontSize(markSize)})
			w += nodeGap + markSize + 3 + mw
		}
		if p.note {
			w += nodeGap + markSize + 3
		}
		if links := nodeLinks(n); len(links) > 0 {
			mw, _ := a.measureText(0, ui.Span{Text: linksMark(links), Style: style.FontSize(markSize + 1)})
			w += nodeGap + mw
		}
		if m := filesMark(n); m != "" {
			mw, _ := a.measureText(0, ui.Span{Text: m, Style: style.FontSize(markSize)})
			w += nodeGap + mw
		}
		h := float32(nodeHeight)
		if depth == 0 {
			h = rootHeight
		}
		h = max(h, th+2*nodePadY)
		if iw, ih := thumbSize(n.Image); iw > 0 { // the picture above the title
			w = max(w, iw+2*nodePadX)
			h += ih + thumbGap
		}
		return w, h
	}
}

// titleBox is the size of a node's title: one line up to titleMax wide,
// and longer titles wrapped onto more lines at that width. A title being
// edited wraps the same way, so what is typed first stays in view.
func (a *app) titleBox(n *model.Node, depth int) (w, h float32) {
	st := styleOf(n)
	span := ui.Span{Text: a.parts(n).title, Style: style.Of(style.FontSize(fontSize(n, depth)), style.FontWeight(style.Weight(fontWeight(n, depth))),
		style.Italic(st.Italic), style.Font(drawnFont(style.Resolve(a.doc.Style).Font())))}
	if a.editing == n.ID {
		// As wide as what is typed (or the placeholder), with room for the
		// caret: the node keeps its size as editing starts, and grows as
		// the title does.
		if a.editText == "" {
			span.Text = "新主题"
		}
		wrap := float32(titleMax)
		if st.Width > 0 {
			wrap = st.Width
		}
		w, h = a.measureText(0, span)
		if a.editComposing {
			// An input method's text, not in the title until chosen, has
			// room too: a few characters more, rather than a new line.
			w += 6 * span.Size
		}
		if w > wrap {
			_, h = a.measureText(wrap, span)
			w = wrap
		}
		// It grows by steps, and never narrows while edited: the map does
		// not shift with every character typed.
		const step = 32
		switch {
		case a.editW == 0: // as it was
			a.editW = float32(math.Ceil(float64(w))) + 1
		case w > a.editW: // room for the next characters too
			a.editW = min(w+step, max(wrap, titleMin))
		}
		return max(a.editW, titleMin) + 4, h
	}
	w, h = a.measureText(0, span)
	if st.Width > 0 { // a width of its own, at which the title wraps
		_, h = a.measureText(st.Width, span)
		return st.Width, h
	}
	if w > titleMax {
		_, h = a.measureText(titleMax, span)
		w = titleMax
	}
	// A point to spare: laid out at its very width, a title of glyphs of
	// fractional widths (a "+" among Chinese) wraps its last character.
	return max(float32(math.Ceil(float64(w)))+1, titleMin), h
}

// titleOneLine tells whether the node's title fits on one line, as it is
// not to wrap.
func (a *app) titleOneLine(n *model.Node, depth int) bool {
	st := styleOf(n)
	if st.Width > 0 {
		return false
	}
	w, _ := a.measureText(0, ui.Span{Text: a.parts(n).title, Style: style.Of(style.FontSize(fontSize(n, depth)), style.FontWeight(style.Weight(fontWeight(n, depth))),
		style.Italic(st.Italic), style.Font(drawnFont(style.Resolve(a.doc.Style).Font())))})
	return w <= titleMax
}

// dropSide is where the node dragged, id, dropped on n at the pointer
// goes: before n (-1) or after it (1) among its siblings, when near the
// edge they are on, or under it (0). Among its own siblings, it is mostly
// moved: only n's middle third takes it under it. The root and floating
// topics have no siblings.
func (a *app) dropSide(el ui.Element, n *model.Node, box layout.Rect, id string) int {
	_, p := a.doc.Find(n.ID)
	if p == nil {
		return 0
	}
	_, from := a.doc.Find(id)
	x, y, _ := el.PointerPosition()
	pos, size := y, box.H*a.cam().Zoom
	if a.siblingsAcross(n) {
		pos, size = x, box.W*a.cam().Zoom
	}
	edge := min(size*0.3, 14*a.cam().Zoom)
	if from == p {
		edge = size / 3
	}
	switch {
	case pos < edge:
		return -1
	case pos > size-edge:
		return 1
	}
	return 0
}

// siblingsAcross tells whether n's siblings sit side by side (as in the
// org chart) rather than one above another.
func (a *app) siblingsAcross(n *model.Node) bool {
	_, p := a.doc.Find(n.ID)
	if p == nil {
		return false
	}
	b, ok := a.boxes.Boxes[n.ID]
	if !ok {
		return false
	}
	for _, s := range p.Children {
		if o, ok := a.boxes.Boxes[s.ID]; ok && s != n && a.boxes.Left[s.ID] == a.boxes.Left[n.ID] {
			dx := (o.X + o.W/2) - (b.X + b.W/2)
			dy := (o.Y + o.H/2) - (b.Y + b.H/2)
			return dx*dx > dy*dy
		}
	}
	return a.drawnStructure() == model.StructureOrg
}

// styleOf is the node's own style, zero where it follows the canvas.
func styleOf(n *model.Node) model.NodeStyle {
	if n.Style == nil {
		return model.NodeStyle{}
	}
	return *n.Style
}

func fontSize(n *model.Node, depth int) float32 {
	if s := styleOf(n).FontSize; s > 0 {
		return s
	}
	return titleSize(depth)
}

func fontWeight(n *model.Node, depth int) int {
	if styleOf(n).Bold {
		return 700
	}
	return weight(depth)
}

// markerSize is the size of a node's markers at zoom 1.
func markerSize(depth int) float32 {
	if depth <= 1 {
		return 20
	}
	return 18
}

func weight(depth int) int {
	if depth == 0 {
		return 700
	}
	if depth == 1 {
		return 600
	}
	return 400
}

// taskSummary describes a task in a line, as the dot of its node shows it
// on hover: "任务：进行中 · 优先级 高 · 截止 10/12（已逾期）".
func (a *app) taskSummary(task *model.Task) string {
	parts := []string{"任务：" + task.Status.Label()}
	if task.Priority != model.PriorityNone {
		parts = append(parts, "优先级 "+task.Priority.Label())
	}
	if task.Start != nil {
		parts = append(parts, "开始 "+task.Start.Format("1/2"))
	}
	if task.Due != nil {
		due := "截止 " + task.Due.Format("1/2")
		if task.Overdue(a.now()) {
			due += "（已逾期）"
		}
		parts = append(parts, due)
	}
	return strings.Join(parts, " · ")
}

func statusColor(s model.Status) style.Color {
	switch s {
	case model.StatusIdea:
		return style.Hex("#a78bfa")
	case model.StatusTodo:
		return style.Hex("#3b82f6")
	case model.StatusDoing:
		return style.Hex("#f59e0b")
	case model.StatusDone:
		return style.Hex("#22c55e")
	}
	return style.Hex("#9ca3af")
}

// canvasView is the map on an endless canvas: dragging the central node,
// the wheel or the touchpad move it, and Cmd with the wheel zooms. Below it are
// the tabs of the file's canvases.
func (a *app) canvasView() {
	ui.Column().Style(style.Grow(1)).ObserveInput(a.stepEnds).Children(func() {
		ui.Column().Key("canvas-room").Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Children(func() {
			a.canvasArea()
			if narrowLayout {
				// A phone's keys over the canvas, beside it and not in it:
				// in it, under its finger's moves, 更多's menu showed a
				// moment and went on the user's phone (0.108.11).
				a.phoneCanvasFoot()
			}
		})
		a.sheetTabs()
	})
}

// stepEnds ends the step that edits of one key make together (mutate), as
// the canvas, the outline and the topic's column see their input: at a
// press of the pointer, which begins another drag or leaves a field (or
// comes back to it), and at the keys that leave one. Without an end, a
// floating topic dragged twice was one step to undo, and a title written,
// left and written again.
func (a *app) stepEnds(ev ui.InputEvent) {
	if ev.Kind == ui.InputPointerUp && ev.Button == 0 {
		a.outlineLetGo = true // a drag from an outline's line scrolled away ends (outlineDrag)
	}
	if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyTab || ev.Key == ui.KeyEscape) {
		a.lastEdit = ""
	}
}

func (a *app) canvasArea() {
	c := ui.Current()
	t := c.Theme()
	cam := a.cam()
	z := cam.Zoom
	lk := lookOf(a.doc.Style)
	shown := a.shownDoc()
	// Not while a picture is made of it, with nothing chosen: its central
	// topic was drawn chosen in every picture saved.
	if a.exportCam == nil && shown.Path(a.selected) == nil && a.editing == "" { // left outside the branch focused on
		a.selected, a.multi = shown.Root.ID, nil
	}
	a.progress = progressOf(append([]*model.Node{shown.Root}, shown.Floating...)...) // a floating topic's tasks too
	lens := a.lensLooks()                                                            // nil by the branches, and in a picture
	a.lensShown, a.lensQuiet = lens, lens != nil && a.lensOver()
	r := layout.Compute(shown, a.measure(), layoutOptions(a.drawnStructure()))
	if shown == a.doc {
		r = a.layoutFloating(r, a.measure(), layoutOptions(a.drawnStructure()))
	}
	a.boxes = r
	exporting := a.exportCam != nil // drawn into an image, off screen
	if exporting {
		a.reveal = false
	} else {
		a.vp = a.canvas.Bounds() // the canvas's box, as of the last frame
		a.mods = c.Modifiers()   // held now; the view builds again as they change
	}

	// Put the map at the left middle the first time, and keep the node
	// selected by keys in view.
	if !exporting && a.vp.W > 0 {
		if root, ok := r.Boxes[shown.Root.ID]; ok && (!cam.placed || cam.placedAs != a.drawnStructure()) {
			// The mind map centers its root; the one-sided structures
			// center the whole map while it fits, else start at the left.
			cam.X = a.vp.W/2 - (root.X+root.W/2)*z
			cam.Y = a.vp.H/2 - (root.Y+root.H/2)*z
			switch a.drawnStructure() {
			case model.StructureMindMap, model.StructureOrg:
			case model.StructureFishbone: // the head on the right
				cam.X = min((a.vp.W-r.Width*z)/2, a.vp.W-20-r.Width*z)
			default:
				cam.X = max((a.vp.W-r.Width*z)/2, 20)
			}
			if a.drawnStructure() == model.StructureOrg {
				cam.Y = max((a.vp.H-r.Height*z)/2, 60) // from the top
			}
			if narrowLayout && a.drawnStructure() == model.StructureLogic {
				// A phone's: a step smaller where the map is wider than the
				// screen, so that the topics after the main ones show, and
				// its center at the screen's left edge, the map growing
				// away from it (the user found it bare and cut, 0.108.4).
				if r.Width*z > a.vp.W-24 {
					cam.Zoom = max(0.8, min(1, (a.vp.W-24)/r.Width))
					z = cam.Zoom
				}
				cam.X = 12 - root.X*z
				cam.Y = a.vp.H/2 - (root.Y+root.H/2)*z
			}
			cam.placed, cam.placedAs = true, a.drawnStructure()
		}
		target := a.selected
		if a.editing != "" {
			target = a.editing
		}
		if b, ok := r.Boxes[target]; ok && a.reveal {
			a.reveal = false
			cam.X += keepIn(cam.X+b.X*z, b.W*z, a.vp.W)
			cam.Y += keepIn(cam.Y+b.Y*z, b.H*z, a.vp.H)
		}
	} else {
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate() // lay out once more, with the canvas's size
	}

	if !exporting && a.pinchLayer(cam) {
		cam = a.drawnCam
		z = cam.Zoom
		defer func() { a.drawnCam = nil }()
	}

	branch := map[string]int{}
	a.summaryTopics = map[string]bool{}
	shown.Walk(func(n, p *model.Node, _ int) bool {
		if p != nil && p.SummaryTopic() == n {
			a.summaryTopics[n.ID] = true // styled as summaries (nodeView)
		}
		switch {
		case p == nil && n != shown.Root: // a floating topic: a color after the branches'
			branch[n.ID] = len(shown.Root.Children) + slices.Index(shown.Floating, n)
		case p == nil:
		case p == shown.Root:
			// The topic of the middle's own summary is no child of it: a
			// color after the branches', as a floating topic's. (It had the
			// index -1, and a logic chart with one would not draw at all.)
			if branch[n.ID] = slices.Index(p.Children, n); branch[n.ID] < 0 {
				branch[n.ID] = len(p.Children)
			}
		default:
			branch[n.ID] = branch[p.ID]
		}
		return true
	})

	cv := ui.Box().Key("canvas").Style(style.Grow(1), style.Overflow(style.Clip), style.Background(style.Palette.Background)).Label("导图画布")
	if exporting {
		// TODO(mygo 1.0): .Fill is an attribute now: put s.Fill(…) in the element's Style, given a signal or a function of the state
		cv.Style(style.Width(style.Fill), style.Height(style.Fill))
	} else {
		// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
		cv.Focusable().FocusRing(false).Bind(&a.canvas)
	}
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	cv.HandleInput(a.canvasInput)
	if !exporting {
		a.wheelGlide(cam)
	}
	if narrowLayout && !exporting { // a finger pans the canvas, and a flick glides on (phone.go)
		a.panGlide(cam)
		a.fingerPan(cv, cam)
	}
	if !exporting {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		a.overCanvas = cv.Hovered()
	}
	if a.relFrom != "" && !exporting { // the line being drawn follows the pointer
		a.relTo = nil
		// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
		if x, y, over := cv.PointerPosition(); over {
			b := a.vp
			a.relTo = &[2]float32{b.X + x, b.Y + y}
		}
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if cv.Pressed() && a.editing == "" {
		a.canvas.Focus()
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if cv.Pressed() {
		a.selImage = "" // its click, inside, selects it again
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if cv.Pressed() && !exporting && a.relFrom == "" { // a relation line near the pointer is selected
		if x, y, over := cv.PointerPosition(); over {
			a.selRel = a.relationAt(x, y)
		}
	}
	// TODO(mygo 1.0): this handler changes a.justFloated, a.multi, a.selected, a.lensRoot, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	cv.OnClick(func() {
		if !a.justFloated { // not the end of the double click that made one
			a.commitEditIfAny()
		}
		a.justFloated = false
		a.multi = nil
		if lens != nil && !a.overNode() && !a.overLensRow() && a.editing == "" && a.relFrom == "" {
			// Under a lens the bare canvas is nothing chosen: the right
			// column says the lens again.
			a.selected, a.lensRoot = shown.Root.ID, false
		}
	})
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if cv.DoubleClicked() && !exporting && shown == a.doc && !a.overNode() && !a.overLensRow() {
		x, y := a.pointer[0], a.pointer[1]
		a.later(func() { // a floating topic where it was double-clicked
			a.addFloatingAt(x, y)
			a.justFloated = true
		})
	}
	if !exporting && shown == a.doc && !narrowLayout {
		// Not on a phone: there a finger held on the canvas is a topic
		// being taken up (carryTopic), which a long press's menu would end.
		cv.ContextMenu(a.canvasMenu)
	}
	cv.Draw(func(p *ui.Painter, rect ui.Rect) {
		color := func(id string) style.Color {
			if lens != nil {
				return hairline(t) // a lens has one hue, and it is the topics'
			}
			col := lk.branch(branch[id])
			if a.filtering() {
				col = col.Alpha(0.3)
			}
			return col
		}
		relations := style.Hex("#6366f1")
		if lens != nil {
			relations = faint(t)
		}
		view := rect
		if exporting {
			view = ui.Rect{} // all of it
		}
		lines := func() {
			a.drawBoundaries(p, r, shown, rect.X+cam.X, rect.Y+cam.Y, z, color)
			drawEdges(p, r, a.drawnStructure(), rect.X+cam.X, rect.Y+cam.Y, z, lk.line, view, color) // the lines in their branch's color
			a.drawSummaries(p, r, shown, rect.X+cam.X, rect.Y+cam.Y, z, color)
			a.drawRelations(p, r, rect.X+cam.X, rect.Y+cam.Y, z, relations)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if s := a.layerS; s != 0 { // a pinch: the lines drawn as they were, scaled with the topics
			drawn := lines
			o := a.layerO
			lines = func() { p.Transform(ui.Scaling(s, s).Then(ui.Translation(o[0], o[1])).Around(rect.X, rect.Y), drawn) }
		}
		if exporting {
			lines()
		} else {
			// Within the canvas: a line running off it would cross the
			// toolbar.
			p.Clip(rect, 0, lines)
		}
	})
	cv.Children(func() {
		floating := a.floatingTree()
		shown.WalkShown(func(n, _ *model.Node, depth int) {
			box, ok := r.Boxes[n.ID]
			if !ok {
				return
			}
			if !exporting && a.layerS == 0 && a.vp.W > 0 && n.ID != a.selected && n.ID != a.editing && !a.multi[n.ID] {
				// Off the screen: not built, which a large map needs.
				x, y := cam.X+box.X*z, cam.Y+box.Y*z
				if x+box.W*z < -nodeCull || x > a.vp.W+nodeCull || y+box.H*z < -nodeCull || y > a.vp.H+nodeCull {
					return
				}
			}
			if floating[n.ID] != nil {
				depth++ // floating topics look as main topics
			}
			col := lk.branch(branch[n.ID])
			if lens != nil {
				col = style.Palette.TextMuted // what a topic draws in its branch's color: its ring, its key to fold
			}
			// TODO(mygo 1.0): nodeView no longer takes a context: give the key to the element it makes with .Key
			a.nodeView(n, depth, box, col)
		})
		if exporting {
			return
		}
		if a.selRel != "" && shown == a.doc {
			a.relationHandle()
		}
		a.focusBar()
		if shown == a.doc {
			// By the depth its topic is drawn at, a floating topic's as a
			// main topic's: the bar's ⋯ is the menu under the pointer's
			// other key, and by the depth of the tree alone a floating
			// topic was its middle there, not cut, deleted nor moved.
			depth := max(len(shown.Path(a.selected))-1, 0)
			if floating[a.selected] != nil {
				depth++
			}
			if !a.lensQuiet { // nothing chosen: no topic's bar
				a.nodeBar(r, depth)
			}
		}
		if narrowLayout { // a phone's keys are canvasView's, over the canvas (phoneCanvasFoot)
			return
		}
		// Zoom and recenter, over the canvas's corner.
		lifted(ui.Row().Style(style.Position(style.Absolute), style.Right(14), style.Bottom(14), style.Gap(0), style.Padding(3, 5), style.Radius(radiusPill), style.Align(style.Center), style.Background(cardColor(t))), t).Bind(&a.canvasBar).Children(func() {
			iconButton(iconMinus, "缩小", "缩小 ⌘-", 28, true).OnClick(func() {
				a.zoomStep(false)
			})
			zoom := ui.Box().Key("zoom").Style(style.Height(28), style.MinWidth(48), style.Padding(0, 8), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
				Label("缩放比例").Tooltip("实际大小 ⌘0")
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			zoom.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
			zoom.OnClick(func() {
				a.setZoom(1)
			})
			zoom.Children(func() {
				ui.Textf("%d%%", int(cam.Zoom*100+0.5)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
			})
			iconButton(iconPlus, "放大", "放大 ⌘=", 28, true).OnClick(func() {
				a.zoomStep(true)
			})
			ui.Box().Style(style.Width(1), style.Height(14), style.Background(hairline(t)), style.Margin(0, 2))
			iconButton(iconTarget, "回到中心", "回到中心 ⌘⇧0", 28, true).OnClick(func() {
				a.recenter()
			})
			iconButton(iconLevels, "层级", "折叠 / 展开到第几层", 28, true).Menu(a.levelMenu)
			a.taskFilterKey()
			// While a picture is being written its key waits, in its place
			// and of its size (wait.go: one action, on its key).
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if waitShown("key:导出图片", a.imageBusy) {
				ui.Box().Key("导出中").Style(style.Width(28), style.Height(28)).Style(style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Label("正在导出图片").Tooltip("正在导出图片…").Children(func() {
					ui.Spinner().Style(style.Width(13), style.Height(13))
				})
			} else {
				iconButton(iconDownload, "导出", "导出图片、Markdown、XMind…", 28, true).Menu(a.exportMenu)
			}
		})
		a.lensBar()
	})
}

func exportingNow(a *app) bool { return a.exportCam != nil }

// nodeCull is how far off the canvas nodes are still built, so that they
// are there as soon as a pan brings them in.
const nodeCull = 200

// keepIn returns how far to move a span at pos, size long, to keep it in
// [margin, length-margin], preferring its start.
func keepIn(pos, size, length float32) float32 {
	const margin = 40
	switch {
	case pos < margin:
		return margin - pos
	case pos+size > length-margin:
		return max(length-margin-pos-size, margin-pos)
	}
	return 0
}

// canvasInput takes the wheel, the touchpad and the keys on the canvas.
func (a *app) canvasInput(ev ui.InputEvent) bool {
	cam := a.cam()
	// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
	switch ev.Kind {
	case ui.InputPointerMove:
		a.pointer = [2]float32{ev.X, ev.Y}
		return false
	case ui.InputPointerDown:
		a.pressAt = [2]float32{ev.X, ev.Y} // where the canvas's menu opens (canvasMenu)
		return false
	case ui.InputZoom: // two fingers pinching, on a phone (the Mac's trackpad: watchPinch)
		if narrowLayout {
			if !a.pinching {
				a.pinchFrom, a.pinching = *cam, true // the pinch begins: its topics drawn as they are, scaled (pinchLayer)
			}
			a.pinchStep = true // its time is the frame's (pinchLayer)
		}
		if ev.Scale > 0 {
			a.zoomBy(ev.Scale, ev.X, ev.Y, true)
		}
		return true
	case ui.InputScroll:
		mods := ev.Mods | a.mods
		if mods&(ui.Cmd|ui.Ctrl) != 0 {
			f := float32(math.Exp(float64(-ev.DY) * 0.01))
			if !ev.Precise {
				f = float32(math.Pow(1.1, float64(-ev.DY)/40))
			}
			a.zoomBy(f, a.pointer[0], a.pointer[1], ev.Precise)
			return true
		}
		dx, dy := ev.DX, ev.DY
		if mods&ui.Shift != 0 && dx == 0 {
			dx, dy = dy, 0
		}
		if !ev.Precise && !a.noMotion { // a mouse's notch: glided to (wheelGlide)
			if a.wheelLeft == [2]float32{} {
				a.wheelAt = a.now()
			}
			a.wheelLeft[0] -= dx
			a.wheelLeft[1] -= dy
			return true
		}
		cam.X -= dx
		cam.Y -= dy
		return true
	}
	return a.canvasKey(ev)
}

func (a *app) commitEditIfAny() {
	if a.editing != "" {
		a.commitEdit()
	}
}

// pinchRest is how long after a pinch's last step it is over, and the
// topics are laid out again at the size it left.
const pinchRest = 150 * time.Millisecond

// pinchLayer sets, while two fingers pinch a phone's map, the camera its
// topics are drawn by (the one the pinch began with) and the scale and
// shift that take that drawing to the camera now: the topics and their
// lines scaled as one picture, whose text MyGo rasterizes at a few steps
// of size, rather than every topic laid out again at each step of the
// zoom, its text at a size of its own each frame, which the user saw
// tremble (0.108.9). Laid out again pinchRest after.
func (a *app) pinchLayer(cam *camera) bool {
	c := ui.Current()
	a.layerS, a.drawnCam = 0, nil
	if a.pinchStep {
		a.pinchAt, a.pinchStep = c.Now(), false
	}
	if a.pinching && c.Now().Sub(a.pinchAt) >= pinchRest {
		a.pinching = false
	}
	if !narrowLayout || !a.pinching || a.pinchFrom.Zoom <= 0 {
		return false
	}
	from := a.pinchFrom
	s := cam.Zoom / from.Zoom
	a.layerS, a.layerO = s, [2]float32{cam.X - s*from.X, cam.Y - s*from.Y}
	a.drawnCam = &from
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(pinchRest)
	return true
}

// canvasKey handles the keys pressed while the canvas has the focus.
func (a *app) canvasKey(ev ui.InputEvent) bool {
	if a.editing != "" || a.doc == nil {
		return false
	}
	if ev.Kind == ui.InputCommand {
		switch ev.Text {
		case "undo":
			a.undo()
			return true
		case "redo":
			a.redo()
			return true
		case "delete":
			a.deleteSelection()
			return true
		case "copy":
			a.copyNodes(false)
			return true
		case "cut":
			a.copyNodes(true)
			return true
		case "paste":
			return a.paste()
		}
		return false
	}
	if ev.Kind != ui.InputKeyDown {
		return false
	}
	switch {
	case ev.Mods == 0 && ev.Key == ui.KeyTab:
		a.addChild()
	case ev.Mods == 0 && ev.Key == ui.KeyEnter:
		a.addSibling()
	case ev.Mods == ui.Shift && ev.Key == ui.KeyEnter:
		a.addSiblingAt(false)
	case ev.Mods == 0 && (ev.Key == ui.KeyDelete || ev.Key == ui.KeyBackspace):
		if a.selRel != "" { // the line selected, rather than the node
			id := a.selRel
			a.selRel = ""
			a.removeRelation(id)
			break
		}
		if n, _ := a.selectedNode(); n != nil && a.selImage == n.ID && n.Image != nil { // its picture
			a.selImage = ""
			a.removeImage(n)
			break
		}
		a.deleteSelection()
	case ev.Mods == 0 && ev.Key == ui.KeyEscape:
		switch {
		case a.relFrom != "":
			a.relFrom = ""
		case a.selRel != "":
			a.selRel = ""
		case a.lightbox != "":
			a.lightbox = ""
		case a.selImage != "":
			a.selImage = ""
		case len(a.multi) > 0:
			a.multi = nil
		case a.focusNode() != nil:
			a.focusOn("")
		default:
			return false
		}
	case ev.Mods == ui.Alt && ev.Key == ui.KeyEnter:
		if a.selected == a.shownRoot().ID {
			a.focusOn("") // again on the middle: out
		} else {
			a.focusOn(a.selected)
		}
	case ev.Mods == ui.Alt && ev.Key >= ui.Key0 && ev.Key <= ui.Key9:
		a.expandTo(int(ev.Key - ui.Key0))
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyC:
		a.copyNodes(false)
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyX:
		a.copyNodes(true)
	case ev.Mods == 0 && (ev.Key == ui.KeyF2 || ev.Key == ui.KeySpace):
		a.startEdit(a.selected)
	case ev.Mods == 0 && ev.Key == ui.KeyLeft:
		a.navSide(true)
	case ev.Mods == 0 && ev.Key == ui.KeyRight:
		a.navSide(false)
	case ev.Mods == 0 && ev.Key == ui.KeyUp:
		a.navSibling(-1)
	case ev.Mods == 0 && ev.Key == ui.KeyDown:
		a.navSibling(1)
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyUp:
		a.shiftSelected(-1)
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyDown:
		a.shiftSelected(1)
	case ev.Mods == ui.Cmd && ev.Key == ui.KeySlash:
		a.toggleCollapse(a.selected)
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyV:
		return a.paste()
	case ev.Mods == ui.Cmd && ev.Key == ui.KeyZ:
		a.undo()
	case ev.Mods == ui.Cmd|ui.Shift && ev.Key == ui.KeyL:
		if n, _ := a.selectedNode(); n != nil {
			a.startRelation(n)
		}
	case ev.Mods == ui.Cmd|ui.Shift && ev.Key == ui.KeyZ:
		a.redo()
	default:
		return false
	}
	return true
}

// taskFilterKey is the key of the canvas's bar, by its levels, that shows
// some tasks alone, bright, the rest of the map dimmed as a tag's filter
// does: those not done, or those of this week (and the late). On the
// accent while it narrows, so that a dimmed map is never a riddle. (The
// map's bar at the top has no room for one more key in a narrow window.)
func (a *app) taskFilterKey() {
	names := []string{"全部主题", "没做完的任务", "本周的任务"}
	tip := "只让一部分任务亮着，其余变淡"
	if a.taskFilter != taskFilterNone {
		tip = "现在只亮着" + names[a.taskFilter] + "：点这里换回全部"
	}
	b := iconButton(iconFilter, "筛选任务", tip, 28, true)
	if a.taskFilter != taskFilterNone {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(style.Palette.Accent.Alpha(0.18)))
	}
	b.Menu(func(m *ui.Menu) {
		for i, name := range names {
			if m.Item(name).Checked(a.taskFilter == i).Chosen() {
				a.taskFilter = i
			}
		}
	})
}

// wheelGlide carries the canvas to where a mouse's notches sent it, most
// of the way in motionQuick, as a page scrolls: moved at once, a notch
// jumped the map some forty points at a time. A trackpad's scroll is
// fine already and goes as it comes.
func (a *app) wheelGlide(cam *camera) {
	c := ui.Current()
	left := a.wheelLeft
	if left == [2]float32{} {
		return
	}
	now := a.now()
	dt := now.Sub(a.wheelAt).Seconds()
	a.wheelAt = now
	const tau = float64(motionQuick) / 3 / float64(time.Second) // 95% in motionQuick
	f := float32(1 - math.Exp(-dt/tau))
	if a.noMotion || math.Hypot(float64(left[0]), float64(left[1]))*float64(1-f) < 0.5 {
		f = 1
	}
	step := [2]float32{left[0] * f, left[1] * f}
	if f == 1 {
		step = left
	}
	cam.X += step[0]
	cam.Y += step[1]
	a.wheelLeft = [2]float32{left[0] - step[0], left[1] - step[1]}
	if a.wheelLeft != [2]float32{} {
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
}
