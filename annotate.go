package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Beyond the tree: floating topics placed anywhere, relation lines between
// any two nodes, summaries beside a node's children and boundaries around
// a branch.

// layoutFloating lays out the floating topics, each as a little map of its
// own at its place, and adds them to the canvas's layout.
func (a *app) layoutFloating(r layout.Result, measure layout.Measure, o layout.Options) layout.Result {
	root, ok := r.Boxes[a.doc.Root.ID]
	if !ok || len(a.doc.Floating) == 0 {
		return r
	}
	o.Mode, o.OneSided = layout.ModeTree, true
	sub := func(n *model.Node, depth int) (float32, float32) { return measure(n, depth+1) }
	for _, f := range a.doc.Floating {
		if f.Pos == nil {
			f.Pos = &model.Point{X: root.W + 200, Y: -120}
		}
		fr := layout.Compute(&model.Document{Root: f}, sub, o)
		fb := fr.Boxes[f.ID]
		fr.Shift(root.X+f.Pos.X-fb.X, root.Y+f.Pos.Y-fb.Y)
		for id, b := range fr.Boxes {
			r.Boxes[id] = b
			r.Left[id] = fr.Left[id]
			r.Width = max(r.Width, b.X+b.W+o.Margin)
			r.Height = max(r.Height, b.Y+b.H+o.Margin)
		}
		for id, br := range fr.Braces {
			r.Braces[id] = br
		}
		r.Edges = append(r.Edges, fr.Edges...)
	}
	return r
}

// floatingTree tells, of every node of a floating topic, the topic.
func (a *app) floatingTree() map[string]*model.Node {
	out := map[string]*model.Node{}
	for _, f := range a.doc.Floating {
		var walk func(n *model.Node)
		walk = func(n *model.Node) {
			out[n.ID] = f
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(f)
	}
	return out
}

// addFloatingAt adds a floating topic where the canvas was double-clicked,
// (x, y) on the canvas, and edits its title.
func (a *app) addFloatingAt(x, y float32) {
	at, ok := a.canvasPoint(x, y)
	if !ok {
		return
	}
	var n *model.Node
	a.mutate("", func() { n = a.doc.AddFloating("", at) })
	a.selected, a.multi = n.ID, nil
	a.startEdit(n.ID)
}

// canvasPoint is where (x, y) of the canvas's box is on the map, from its
// center's corner, as a floating topic's place is told.
func (a *app) canvasPoint(x, y float32) (model.Point, bool) {
	root, ok := a.boxes.Boxes[a.doc.Root.ID]
	if !ok {
		return model.Point{}, false
	}
	cam := a.cam()
	return model.Point{X: (x-cam.X)/cam.Zoom - root.X, Y: (y-cam.Y)/cam.Zoom - root.Y}, true
}

// canvasMenu is the menu of the bare canvas, where the pointer's other key
// was pressed: a floating topic there, new or made of what is collected.
// The double click that makes one is said on it, being found no other way.
func (a *app) canvasMenu(m *ui.Menu) {
	x, y := a.pressAt[0], a.pressAt[1]
	if m.Item("新建自由主题").Trailing("双击空白处").Chosen() {
		a.later(func() { a.addFloatingAt(x, y) })
	}
	if m.Item("从收集放一条…").Disabled(a.lib == nil).Chosen() {
		a.later(func() {
			if at, ok := a.canvasPoint(x, y); ok {
				a.openPalette(paletteClip)
				a.floatAt = &at
			}
		})
	}
}

// addFloatingClip puts a clip on the canvas as a floating topic that links
// to it, at a place: what is collected stays in 收集.
func (a *app) addFloatingClip(id string, at model.Point) {
	cl := a.lib.Find(id)
	if cl == nil {
		return
	}
	var n *model.Node
	a.mutate("", func() {
		n = a.doc.AddFloating(firstSentence(cl.Label()), at)
		n.Links = []string{clipScheme + cl.ID}
	})
	a.selected, a.multi = n.ID, nil
	topic := n.ID
	a.tellUndo("已放到画布上，链接着收集里的这一条", a.undoTopic("撤销放到画布上",
		func(f *model.File) bool { d := f.SheetOf(topic); return d != nil && d.IsFloating(topic) },
		func(f *model.File) { _, _ = f.SheetOf(topic).Delete(topic) }))
}

// undoTopic is the 撤销 of a toast that takes back one change to a topic of
// the open map, by the topic's ID: can tells, of the map as it is by then,
// whether the topic is still as the change left it, and back undoes the
// change there. It is a step of its own, on whichever map shows by then
// (editMapAt), and nothing when there is nothing left to take back. An
// undo of the history, which these toasts had, took back whatever was
// done last: another edit made meanwhile, or one of another map.
func (a *app) undoTopic(note string, can func(f *model.File) bool, back func(f *model.File)) func() {
	at := a.pathHere()
	return func() {
		path := at.now(a)
		if f := a.mapFile(path); f == nil || !can(f) {
			return
		}
		_ = a.editMapAt(path, note, func(f *model.File) error {
			if can(f) {
				back(f)
			}
			return nil
		})
		if a.path == path && a.doc != nil {
			if n, _ := a.doc.Find(a.selected); n == nil { // what was chosen went with it
				a.selected, a.multi = a.shownRoot().ID, nil
			}
		}
	}
}

// stepBack is the 撤销 of a toast for the step just made, whatever it
// changed: the history's undo, but only while that step is still the last
// thing done to the map, and the map still the one shown.
func (a *app) stepBack() func() {
	at, edits := a.pathHere(), a.edits
	return func() {
		if a.path == at.now(a) && a.edits == edits {
			a.undo()
		}
	}
}

// summarized are the topics of the open map's summaries, by their IDs,
// before a change (settleSummaries).
func (a *app) summarized() []string {
	var ids []string
	if a.file != nil {
		a.file.Walk(func(n *model.Node) {
			if t := n.SummaryTopic(); t != nil {
				ids = append(ids, t.ID)
			}
		})
	}
	return ids
}

// settleSummaries sees, after a change, to the summaries left with no
// child to sum up: their topics are children now (the model's Delete, Move
// and Float do so; SettleSummaries for what was taken off otherwise), and
// the user is told, with the way back for the whole step. were are the
// summaries' topics before the change.
func (a *app) settleSummaries(were []string) {
	if a.file == nil {
		return
	}
	a.file.SettleSummaries()
	for _, id := range were {
		d := a.file.SheetOf(id)
		if d == nil {
			continue
		}
		if n, p := d.Find(id); p != nil && p.SummaryTopic() != n {
			a.tellUndo("「"+cmpOr(p.Title, "未命名")+"」没有别的子主题了，概要「"+cmpOr(n.Title, "未命名")+"」改成了它的子主题", a.stepBack())
			return
		}
	}
}

// healSummaries does so for a map as it is opened or read again, whose
// file may have such a summary already: written before the app saw to
// them, or left so by a merge. It is done there, and not in the first
// change made to the map: no step of the user's holds it, and no 撤销 of
// theirs takes it back with what they did. The map is marked changed only
// when one was mended. quiet says nothing of it, where what read the map
// again has its own word to say.
func (a *app) healSummaries(quiet bool) {
	if a.file == nil {
		return
	}
	made := a.file.SettleSummaries()
	if len(made) == 0 {
		return
	}
	a.dirty, a.changed = true, a.now()
	if quiet {
		return
	}
	if len(made) > 1 {
		a.tell(fmt.Sprintf("%d 个概要没有可概括的子主题，之前看不见，现在是所在主题的子主题", len(made)))
		return
	}
	a.tell("概要「" + cmpOr(made[0].Title, "未命名") + "」没有可概括的子主题，之前看不见，现在是所在主题的子主题")
}

// rootSummaryShown tells whether a structure draws the summary of the
// topic in the canvas's middle: those that grow one way do, a logic chart,
// a bracket chart and an org chart; a mind map, with branches on both
// sides, a timeline and a fishbone have nowhere for it.
func rootSummaryShown(s model.Structure) bool {
	return s == model.StructureLogic || s == model.StructureBracket || s == model.StructureOrg
}

// nodeAt is the topic at a point of the map, in the layout's axes, other
// than those of except: the smallest there, as one may lie over another.
func (a *app) nodeAt(x, y float32, except *model.Node) string {
	var at string
	var area float32
	for id, b := range a.boxes.Boxes {
		if x < b.X || x > b.X+b.W || y < b.Y || y > b.Y+b.H || except.Contains(id) {
			continue
		}
		if s := b.W * b.H; at == "" || s < area || s == area && id < at {
			at, area = id, s
		}
	}
	return at
}

// joinFloating puts a floating topic let go over a topic under it.
func (a *app) joinFloating(id, to string) {
	n, _ := a.doc.Find(id)
	t, _ := a.doc.Find(to)
	if n == nil || t == nil || !a.doc.IsFloating(id) {
		return
	}
	var at model.Point
	if n.Pos != nil {
		at = *n.Pos
	}
	a.moveNode(id, to)
	// 撤销 floats it again where it was, while it is still under that topic.
	a.tellUndo("已挂到「"+cmpOr(t.Title, "未命名")+"」下", a.undoTopic("撤销挂到主题下",
		func(f *model.File) bool {
			d := f.SheetOf(id)
			if d == nil {
				return false
			}
			_, p := d.Find(id)
			return p != nil && p.ID == to
		},
		func(f *model.File) { _ = f.SheetOf(id).Float(id, at) }))
}

// floatTopic takes a topic of the tree out of it, as a floating topic at
// a place, and returns the 撤销 of it: back under the topic it was under,
// at its place among the children, and that topic's summary, made a child
// when this was the last (settleSummaries), a summary again. It is nil
// when the topic cannot float: the middle, a floating topic, a summary's.
func (a *app) floatTopic(id string, at model.Point) func() {
	n, p := a.doc.Find(id)
	if n == nil || p == nil || a.doc.IsSummaryTopic(id) {
		return nil
	}
	parent, i, sum := p.ID, slices.Index(p.Children, n), ""
	if t := p.SummaryTopic(); t != nil {
		sum = t.ID
	}
	a.mutate("", func() { _ = a.doc.Float(id, at) })
	return a.undoTopic("撤销设为自由主题",
		func(f *model.File) bool {
			d := f.SheetOf(id)
			if d == nil || !d.IsFloating(id) {
				return false
			}
			np, _ := d.Find(parent)
			return np != nil
		},
		func(f *model.File) {
			d := f.SheetOf(id)
			if d.Move(id, parent, i) == nil && sum != "" {
				if np, _ := d.Find(parent); np != nil {
					np.Summarize(sum)
				}
			}
		})
}

// floatDropped takes a topic dragged out of the tree and let go on the
// bare canvas, at (x, y) of the window, as a floating topic there.
func (a *app) floatDropped(id string, x, y float32) {
	if a.doc == nil || a.shownDoc() != a.doc {
		return
	}
	x, y = x-a.vp.X, y-a.vp.Y
	n, p := a.doc.Find(id)
	b, ok := a.boxes.Boxes[id]
	at, ok2 := a.canvasPoint(x, y)
	if n == nil || p == nil || !ok || !ok2 || x < 0 || y < 0 || x > a.vp.W || y > a.vp.H {
		return
	}
	at.X, at.Y = at.X-b.W/2, at.Y-b.H/2 // the pointer at its middle
	back := a.floatTopic(id, at)
	if back == nil {
		return // a summary's topic stays by what it sums up
	}
	a.selected, a.multi = id, nil
	a.tellUndo("已设为自由主题，拖回主题上可以挂回去", back)
}

// floatNode takes a node out of the tree, as a floating topic beside where
// it was. With a branch alone on the canvas (focusOn), where no floating
// topic shows, it says where the topic went: it was gone without a word.
func (a *app) floatNode(n *model.Node) {
	focused := a.focusNode() != nil
	root := a.boxes.Boxes[a.doc.Root.ID]
	b, ok := a.boxes.Boxes[n.ID]
	at := model.Point{X: b.X - root.X + 40, Y: b.Y - root.Y + 60}
	if !ok || focused { // the layout shown is the branch's, not the map's
		at = model.Point{X: root.W + 200, Y: -120}
	}
	back := a.floatTopic(n.ID, at)
	if back == nil {
		return
	}
	if focused {
		a.selected, a.multi = a.shownRoot().ID, nil
		a.tellUndo("已设为自由主题：它在整张导图上，退出聚焦就能看到", back)
		return
	}
	a.tellUndo("已设为自由主题，拖回主题上可以挂回去", back)
}

// Relations: a node's menu starts one, and a click on another ends it.

func (a *app) startRelation(n *model.Node) {
	a.relFrom, a.relTo = n.ID, nil
	a.tell("点击另一个主题，连上关联线（Esc 取消）")
}

func (a *app) endRelation(to string) {
	from := a.relFrom
	a.relFrom, a.relTo = "", nil
	if from == "" || from == to {
		return
	}
	a.mutate("", func() {
		a.doc.Relations = append(a.doc.Relations, model.Relation{ID: model.NewID(), From: from, To: to})
	})
	a.tell("已添加关联线，可在右侧面板写标签")
}

func (a *app) removeRelation(id string) {
	a.mutate("", func() {
		a.doc.Relations = slices.DeleteFunc(slices.Clone(a.doc.Relations), func(r model.Relation) bool { return r.ID == id })
		if len(a.doc.Relations) == 0 {
			a.doc.Relations = nil
		}
	})
}

// relCurve is a relation line's curve on screen: a cubic Bézier curve
// from f to t, by c1 and c2.
type relCurve struct{ fx, fy, c1x, c1y, c2x, c2y, tx, ty float32 }

func (k relCurve) at(t float32) (float32, float32) {
	u := 1 - t
	return u*u*u*k.fx + 3*u*u*t*k.c1x + 3*u*t*t*k.c2x + t*t*t*k.tx,
		u*u*u*k.fy + 3*u*u*t*k.c1y + 3*u*t*t*k.c2y + t*t*t*k.ty
}

// relationCurveOf is the relation's curve with the map's origin at (ox,
// oy) and zoom z, false when a node it joins is not shown. Its middle is
// moved by the relation's bend, else bows away from the straight line by
// a quarter of its length.
func relationCurveOf(rel model.Relation, r layout.Result, ox, oy, z float32) (relCurve, bool) {
	fb, ok1 := r.Boxes[rel.From]
	tb, ok2 := r.Boxes[rel.To]
	if !ok1 || !ok2 {
		return relCurve{}, false
	}
	fx, fy := ox+(fb.X+fb.W/2)*z, oy+(fb.Y+fb.H/2)*z
	tx, ty := ox+(tb.X+tb.W/2)*z, oy+(tb.Y+tb.H/2)*z
	// From and to the boxes' edges, toward each other, or toward the
	// middle where it is moved: the bend is how far from the middle
	// between the nodes' centers, in map units.
	if rel.Bend != nil {
		mid := [2]float32{(fx+tx)/2 + rel.Bend.X*z, (fy+ty)/2 + rel.Bend.Y*z}
		fx, fy = edgePoint(ox+fb.X*z, oy+fb.Y*z, fb.W*z, fb.H*z, mid[0], mid[1])
		tx, ty = edgePoint(ox+tb.X*z, oy+tb.Y*z, tb.W*z, tb.H*z, mid[0], mid[1])
		return bentCurve(fx, fy, tx, ty, z, &mid), true
	}
	fx, fy = edgePoint(ox+fb.X*z, oy+fb.Y*z, fb.W*z, fb.H*z, tx, ty)
	tx, ty = edgePoint(ox+tb.X*z, oy+tb.Y*z, tb.W*z, tb.H*z, fx, fy)
	return bentCurve(fx, fy, tx, ty, z, nil), true
}

// bentCurve is the curve from f to t through mid, at its middle, or bowing
// by default.
func bentCurve(fx, fy, tx, ty, z float32, mid *[2]float32) relCurve {
	dx, dy := tx-fx, ty-fy
	var kx, ky float32
	if mid != nil {
		// The curve's middle is three quarters of the way to the control
		// points' offset.
		kx, ky = (mid[0]-(fx+tx)/2)/0.75, (mid[1]-(fy+ty)/2)/0.75
	} else if length := float32(math.Hypot(float64(dx), float64(dy))); length >= 1 {
		bow := min(length/4, 90*z)
		kx, ky = -dy/length*bow, dx/length*bow
	}
	return relCurve{fx, fy, fx + dx/3 + kx, fy + dy/3 + ky, fx + 2*dx/3 + kx, fy + 2*dy/3 + ky, tx, ty}
}

// drawRelations draws the relation lines between the nodes shown: dashed
// curves, an arrow at the end, and the label at the middle; the one
// selected thicker.
func (a *app) drawRelations(p *ui.Painter, r layout.Result, ox, oy, z float32, col style.Color) {
	for _, rel := range a.doc.Relations {
		if k, ok := relationCurveOf(rel, r, ox, oy, z); ok {
			drawRelationCurve(p, k, z, col, rel.Label, rel.ID == a.selRel)
		}
	}
	// The line being drawn, from its node to the pointer.
	if fb, ok := r.Boxes[a.relFrom]; ok && a.relTo != nil {
		tx, ty := a.relTo[0], a.relTo[1]
		fx, fy := edgePoint(ox+fb.X*z, oy+fb.Y*z, fb.W*z, fb.H*z, tx, ty)
		drawRelationCurve(p, bentCurve(fx, fy, tx, ty, z, nil), z, col, "", false)
	}
}

// drawRelationCurve draws a relation line: dashes evenly along the curve,
// an arrow at its end and its label in the middle.
func drawRelationCurve(p *ui.Painter, k relCurve, z float32, col style.Color, label string, selected bool) {
	if math.Hypot(float64(k.tx-k.fx), float64(k.ty-k.fy)) < 1 && k.c1x == k.fx && k.c1y == k.fy {
		return
	}
	width := max(1.6*z, 1.2)
	if selected {
		width *= 2
	}
	l := polyline{{k.fx, k.fy}}
	l.cube(k.c1x, k.c1y, k.c2x, k.c2y, k.tx, k.ty)
	for _, d := range dashes(l, 7*max(z, 0.6), 5*max(z, 0.6)) {
		strokeLong(p, ui.Rect{}, d, width, col)
	}
	// The arrow, along the curve's end.
	ex, ey := k.at(0.94)
	ang := math.Atan2(float64(k.ty-ey), float64(k.tx-ex))
	s := float64(8 * z)
	if selected {
		s *= 1.4
	}
	head := new(ui.Path).MoveTo(k.tx, k.ty).
		LineTo(k.tx-float32(s*math.Cos(ang-0.45)), k.ty-float32(s*math.Sin(ang-0.45))).
		LineTo(k.tx-float32(s*math.Cos(ang+0.45)), k.ty-float32(s*math.Sin(ang+0.45))).Close()
	p.FillPath(head, col)
	if label != "" {
		mx, my := k.at(0.5)
		size := 12 * z
		w := float32(len([]rune(label)))*size + 10*z
		p.Fill(ui.Rect{X: mx - w/2, Y: my - size*0.9, W: w, H: size * 1.8}, p.Theme().Background, 4*z)
		p.Text(mx-w/2+5*z, my-size*0.65, label, size, col)
	}
}

// dashes cuts a line into dashes of length on, gaps of off between them,
// along its length.
func dashes(l polyline, on, off float32) []polyline {
	var out []polyline
	var cur polyline
	pos, drawing := float32(0), true // how far into the dash or the gap
	for i := 1; i < len(l); i++ {
		a, b := l[i-1], l[i]
		seg := float32(math.Hypot(float64(b[0]-a[0]), float64(b[1]-a[1])))
		at := float32(0)
		for at < seg {
			left := on - pos
			if !drawing {
				left = off - pos
			}
			step := min(left, seg-at)
			t0, t1 := at/seg, (at+step)/seg
			p0 := [2]float32{a[0] + (b[0]-a[0])*t0, a[1] + (b[1]-a[1])*t0}
			p1 := [2]float32{a[0] + (b[0]-a[0])*t1, a[1] + (b[1]-a[1])*t1}
			if drawing {
				if len(cur) == 0 {
					cur = append(cur, p0)
				}
				cur = append(cur, p1)
			}
			at += step
			pos += step
			if step == left { // the dash or the gap ends
				if drawing && len(cur) > 1 {
					out = append(out, cur)
				}
				cur, pos, drawing = nil, 0, !drawing
			}
		}
	}
	if len(cur) > 1 {
		out = append(out, cur)
	}
	return out
}

// relationAt is the relation line passing near (x, y), on the canvas, or "".
func (a *app) relationAt(x, y float32) string {
	cam := a.cam()
	best, near := "", float32(6)
	for _, rel := range a.doc.Relations {
		k, ok := relationCurveOf(rel, a.boxes, cam.X, cam.Y, cam.Zoom)
		if !ok {
			continue
		}
		for i := 0; i <= 40; i++ {
			px, py := k.at(float32(i) / 40)
			if d := float32(math.Hypot(float64(px-x), float64(py-y))); d < near {
				best, near = rel.ID, d
			}
		}
	}
	return best
}

// relationHandle is the handle of the relation line selected: at its
// middle, dragged to bend it; its menu deletes it.
func (a *app) relationHandle() {
	i := slices.IndexFunc(a.doc.Relations, func(r model.Relation) bool { return r.ID == a.selRel })
	if i < 0 {
		a.selRel = ""
		return
	}
	rel := a.doc.Relations[i]
	cam := a.cam()
	z := cam.Zoom
	k, ok := relationCurveOf(rel, a.boxes, cam.X, cam.Y, z)
	if !ok {
		return
	}

	mx, my := k.at(0.5)
	const size = 14
	// TODO(mygo 1.0): .Left(mx - size/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(my - size/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	h := ui.Box().Key("rel-handle").Style(style.Position(style.Absolute), style.Left(mx-size/2), style.Top(my-size/2), style.Radius(999), style.Background(style.Palette.
		Background), style.BorderWidth(2.5), style.BorderColor(style.Hex("#6366f1")), style.Cursor(style.CursorGrab)).Style(style.Width(size), style.Height(size)).
		Label("拖动改变关联线形状").Tooltip("拖动改变形状 · Delete 删除")
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if dx, dy, ok := h.Dragged(); ok {
		id := rel.ID
		a.mutate("bend:"+id, func() {
			for j := range a.doc.Relations {
				if r := &a.doc.Relations[j]; r.ID == id {
					// The curve's middle as it is now, moved, from the
					// middle between the nodes' centers.
					fb, tb := a.boxes.Boxes[r.From], a.boxes.Boxes[r.To]
					sx := cam.X + (fb.X+fb.W/2+tb.X+tb.W/2)/2*z
					sy := cam.Y + (fb.Y+fb.H/2+tb.Y+tb.H/2)/2*z
					r.Bend = &model.Point{X: (mx - sx + dx) / z, Y: (my - sy + dy) / z}
				}
			}
		})
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		h.Style(style.Cursor(style.CursorGrabbing))
	}
	h.ContextMenu(func(m *ui.Menu) {
		if m.Item("删除关联线").Chosen() {
			a.later(func() { a.removeRelation(rel.ID) })
		}
		if m.Item("恢复默认弧度").Disabled(rel.Bend == nil).Chosen() {
			id := rel.ID
			a.later(func() {
				a.mutate("", func() {
					for j := range a.doc.Relations {
						if a.doc.Relations[j].ID == id {
							a.doc.Relations[j].Bend = nil
						}
					}
				})
			})
		}
	})
}

// edgePoint is where the line from a box's center to (x, y) leaves it.
func edgePoint(bx, by, bw, bh, x, y float32) (float32, float32) {
	cx, cy := bx+bw/2, by+bh/2
	dx, dy := x-cx, y-cy
	if dx == 0 && dy == 0 {
		return cx, cy
	}
	sx, sy := float32(math.Inf(1)), float32(math.Inf(1))
	if dx != 0 {
		sx = (bw / 2) / float32(math.Abs(float64(dx)))
	}
	if dy != 0 {
		sy = (bh / 2) / float32(math.Abs(float64(dy)))
	}
	s := min(sx, sy)
	return cx + dx*s, cy + dy*s
}

// subtreeBox is the box around a node and every node shown below it.
func subtreeBox(r layout.Result, n *model.Node) (layout.Rect, bool) {
	b, ok := r.Boxes[n.ID]
	if !ok {
		return b, false
	}
	minX, minY, maxX, maxY := b.X, b.Y, b.X+b.W, b.Y+b.H
	var walk func(m *model.Node)
	walk = func(m *model.Node) {
		if m.Collapsed {
			return
		}
		for _, c := range m.Children {
			if cb, ok := r.Boxes[c.ID]; ok {
				minX, minY = min(minX, cb.X), min(minY, cb.Y)
				maxX, maxY = max(maxX, cb.X+cb.W), max(maxY, cb.Y+cb.H)
				walk(c)
			}
		}
	}
	walk(n)
	return layout.Rect{X: minX, Y: minY, W: maxX - minX, H: maxY - minY}, true
}

// drawBoundaries draws the frames around branches, behind the nodes.
func (a *app) drawBoundaries(p *ui.Painter, r layout.Result, shown *model.Document, ox, oy, z float32, colorOf func(string) style.Color) {
	shown.Walk(func(n, _ *model.Node, _ int) bool {
		if n.Boundary == nil {
			return true
		}
		b, ok := subtreeBox(r, n)
		if !ok {
			return true
		}
		pad := 10 * z
		rect := ui.Rect{X: ox + b.X*z - pad, Y: oy + b.Y*z - pad, W: b.W*z + 2*pad, H: b.H*z + 2*pad}
		col := colorOf(n.ID)
		p.Fill(rect, col.Alpha(0.06), 12*z)
		p.StrokeDashed(rect, col.Alpha(0.7), 12*z, max(1.2*z, 1))
		if n.Boundary.Label != "" {
			size := 12 * z
			w := float32(len([]rune(n.Boundary.Label)))*size + 12*z
			label := ui.Rect{X: rect.X + 12*z, Y: rect.Y - size*0.9, W: w, H: size * 1.7}
			p.Fill(label, col, 4*z)
			p.Text(label.X+6*z, label.Y+size*0.25, n.Boundary.Label, size, textOn(col))
		}
		return true
	})
}

// drawSummaries draws the summaries' braces, by the children they sum up,
// and from their tips a line to their topics.
func (a *app) drawSummaries(p *ui.Painter, r layout.Result, shown *model.Document, ox, oy, z float32, colorOf func(string) style.Color) {
	for id, br := range r.Braces {
		tb, ok := r.Boxes[br.Topic]
		if !ok {
			continue
		}
		col := colorOf(id)
		width := max(1.5*z, 1)
		at, from, to := br.At*z, br.From*z, br.To*z
		rad := min(8*z, (to-from)/4)
		mid := (from + to) / 2
		if br.Horizontal { // under the children, opening down
			y, x0, x1, xm := oy+at, ox+from, ox+to, ox+mid
			brace := new(ui.Path).MoveTo(x0, y-rad).QuadTo(x0, y, x0+rad, y).LineTo(xm-rad, y).
				QuadTo(xm, y, xm, y+rad).QuadTo(xm, y, xm+rad, y).LineTo(x1-rad, y).QuadTo(x1, y, x1, y-rad)
			p.StrokePath(brace, width, col)
			p.Line(xm, y+rad, ox+(tb.X+tb.W/2)*z, oy+tb.Y*z, width, col)
			continue
		}
		x, top, bottom, ym, dir := ox+at, oy+from, oy+to, oy+mid, br.Dir
		brace := new(ui.Path).MoveTo(x-dir*rad, top).QuadTo(x, top, x, top+rad).LineTo(x, ym-rad).
			QuadTo(x, ym, x+dir*rad, ym).QuadTo(x, ym, x, ym+rad).LineTo(x, bottom-rad).
			QuadTo(x, bottom, x-dir*rad, bottom)
		p.StrokePath(brace, width, col)
		end := ox + tb.X*z
		if dir < 0 {
			end = ox + (tb.X+tb.W)*z
		}
		p.Line(x+dir*rad, ym, end, oy+(tb.Y+tb.H/2)*z, width, col)
	}
}

// addSummary gives a node a summary of its children and edits its topic.
func (a *app) addSummary(n *model.Node) {
	var t *model.Node
	a.mutate("", func() { t = n.AddSummary("概要") })
	a.selected, a.multi = t.ID, nil
	a.startEdit(t.ID)
}

// annotationsSection is the panel's part for a node's summary, boundary,
// relations, and whether it floats.
func (a *app) annotationsSection(n *model.Node) {
	rels := slices.DeleteFunc(slices.Clone(a.doc.Relations), func(r model.Relation) bool { return r.From != n.ID && r.To != n.ID })
	if n.Summary == nil && n.Boundary == nil && len(rels) == 0 {
		return
	}
	ui.Field("概要、外框与关联线", func() {
		ui.Column().Style(style.Gap(8)).Children(func() {
			mark := func(key, name string, m **model.Mark) {
				if *m == nil {
					return
				}
				ui.Row().Key(key).Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Text(name).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Width(40))
					label := (*m).Label
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep label in a *ui.Signal and pass it
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if ui.TextInput(&label).Placeholder("标签").Style(style.FontSize(12), style.Grow(1)).Label(name + "标签").Changed() {
						a.mutate(key+":"+n.ID, func() { (*m).Label = label })
					}
					iconButton(iconClose, "删除"+name, "删除"+name, 22, true).OnClick(func() {
						a.later(func() { a.mutate("", func() { *m = nil }) })
					})
				})
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if st := n.SummaryTopic(); st != nil { // edited as the node it is
				ui.Row().Key("summary").Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Text("概要").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Width(40))
					// TODO(mygo 1.0): this handler changes a.selected, a.multi, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					ui.Text(st.Title).Style(style.FontSize(12), style.Grow(1), style.MaxLines(1), style.Cursor(style.CursorPointer)).OnClick(func() {
						a.selected, a.multi = st.ID, nil
					})
					iconButton(iconClose, "删除概要", "删除概要", 22, true).OnClick(func() {
						a.later(func() { a.mutate("", func() { n.Summary = nil }) })
					})
				})
			}
			mark("boundary", "外框", &n.Boundary)
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i := range rels {
				rel := rels[i]
				other, arrow := rel.To, "→"
				if rel.To == n.ID {
					other, arrow = rel.From, "←"
				}
				o, _ := a.doc.Find(other)
				if o == nil {
					continue
				}
				ui.Row().Key("rel:"+rel.ID).Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					ui.Textf("%s %s", arrow, o.Title).Style(style.FontSize(12), style.Width(110), style.MaxLines(1))
					label := rel.Label
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep label in a *ui.Signal and pass it
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if ui.TextInput(&label).Placeholder("关联线标签").Style(style.FontSize(12), style.Grow(1)).Label("关联线标签").Changed() {
						a.mutate("rel:"+rel.ID, func() {
							for j := range a.doc.Relations {
								if a.doc.Relations[j].ID == rel.ID {
									a.doc.Relations[j].Label = label
								}
							}
						})
					}
					iconButton(iconClose, "删除关联线", "删除关联线", 22, true).OnClick(func() {
						id := rel.ID
						a.later(func() { a.removeRelation(id) })
					})
				})
			}
		})
	})
}

// annotationMenu is the part of a node's menu that adds these.
func (a *app) annotationMenu(m *ui.Menu, n *model.Node, depth int) {
	m.Submenu("插入", func(m *ui.Menu) {
		if depth > 0 && m.Item("上方的同级主题").Shortcut(ui.Shift, ui.KeyEnter).Chosen() {
			a.later(func() { a.addSiblingAt(false) })
		}
		if n.Image == nil && m.Item("粘贴的图片").Shortcut(ui.Cmd, ui.KeyV).Chosen() {
			a.later(func() { a.pasteImage() })
		}
		m.Separator()
		if m.Item("关联线到…").Shortcut(ui.Cmd|ui.Shift, ui.KeyL).Chosen() {
			a.later(func() { a.startRelation(n) })
		}
		// Not of the topic in the middle where the structure draws none
		// there: it was made, edited, and nowhere to be seen.
		unseen := n == a.shownRoot() && !rootSummaryShown(a.doc.Structure)
		if m.Item("概要").Disabled(len(n.Children) == 0 || n.Summary != nil || unseen).Chosen() {
			a.later(func() { a.addSummary(n) })
		}
		if m.Item("外框").Disabled(n.Boundary != nil).Chosen() {
			a.later(func() { a.mutate("", func() { n.Boundary = &model.Mark{} }) })
		}
		m.Separator()
		if depth > 0 && !a.doc.IsFloating(n.ID) && !a.doc.IsSummaryTopic(n.ID) && m.Item("设为自由主题").Chosen() {
			a.later(func() { a.floatNode(n) })
		}
		if a.doc.IsFloating(n.ID) && m.Item("挂到主题下…").Chosen() {
			a.later(func() { a.openPalette(paletteMove) })
		}
	})
}

// overNode reports whether the pointer is over a node of the canvas.
func (a *app) overNode() bool {
	cam := a.cam()
	x, y := (a.pointer[0]-cam.X)/cam.Zoom, (a.pointer[1]-cam.Y)/cam.Zoom
	for _, b := range a.boxes.Boxes {
		if x >= b.X && x <= b.X+b.W && y >= b.Y && y <= b.Y+b.H {
			return true
		}
	}
	return false
}
