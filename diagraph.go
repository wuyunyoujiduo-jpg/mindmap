package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/diagram"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// diaBlue is the color of a diagram's steps and states: one calm blue on
// every map. In its topic's own color a step read, on a map whose color
// is near red or green, as an end refused or an end reached.
var diaBlue = ui.Hex("#3B8FE0")

// diaLayout places the graph shown.
func diaLayout(g *diagram.Graph, flow bool) diagram.Layout {
	k := diaLaidKey{g, flow}
	if l, ok := diaLaid[k]; ok {
		return l
	}
	l := g.LayoutState()
	if flow {
		l = g.LayoutFlow()
	}
	diaForget(len(diaLaid))
	diaLaid[k] = l
	return l
}

// diaStepsOf is a flow as steps, and how many of its ways go back or leap.
func diaStepsOf(g *diagram.Graph) ([]diagram.StepLine, int) {
	if s, ok := diaStepped[g]; ok {
		return s.steps, s.tangled
	}
	steps, tangled := g.Steps()
	diaForget(len(diaStepped))
	diaStepped[g] = diaStepsMemo{steps, tangled}
	return steps, tangled
}

// A set's drawing and steps, worked out once and not at every frame: a
// graph is never changed where it is, a set written anew is a graph of
// its own. Forgotten all when many were kept.
type diaLaidKey struct {
	g    *diagram.Graph
	flow bool
}

type diaStepsMemo struct {
	steps   []diagram.StepLine
	tangled int
}

var (
	diaLaid    = map[diaLaidKey]diagram.Layout{}
	diaStepped = map[*diagram.Graph]diaStepsMemo{}
)

func diaForget(n int) {
	if n >= 64 {
		clear(diaLaid)
		clear(diaStepped)
	}
}

// diaGraph draws a flow or the states: the lanes and the arrows painted,
// each node a box to choose. It fits the page's width, and is made
// larger or smaller by the bar at its corner.
func (a *app) diaGraph(c *ui.Context, f *diaFile, g *diagram.Graph, flow bool) {
	t := c.Theme()
	l := diaLayout(g, flow)
	lit := a.diaLight(f)
	changed := a.diaChanges(f).changed
	const pad = 20
	fit := float32(1)
	if room := a.diaBody.Bounds(c).W - 2*pad; room > 0 {
		fit = max(min(room/l.Width, 1), 0.72) // no smaller than reads
	} else {
		c.Invalidate() // once more, with the page's width
	}
	z := fit
	if a.diaZoom > 0 {
		z = a.diaZoom
	}
	if a.diaBare { // a figure: as large as it is, scaled by what holds it
		z = 1
	}
	w, h := l.Width*z, l.Height*z
	left := max((a.diaBody.Bounds(c).W-w)/2, pad)
	dim := func(on bool) float32 {
		if on {
			return 1
		}
		return 0.2
	}
	nodeLit := func(id string) bool { return lit == nil || lit.nodes == nil || lit.nodes[id] }
	edgeLit := func(i int) bool { return lit == nil || lit.edges == nil || lit.edges[i] }
	// The steps of the case walked, numbered as it takes them.
	order := map[string]int{}
	if a.dia.way == diaCase && flow && a.dia.cas < len(f.Cases) {
		for _, id := range f.Cases[a.dia.cas].Flow {
			if _, seen := order[id]; !seen {
				order[id] = len(order) + 1
			}
		}
	}
	hover := a.diaHover
	a.diaHover = ""
	a.diaRoom(c, "dia-graph-room", false).Children(func() {
		a.diaRoom(c, "dia-graph:"+a.dia.kind, true).Children(func() {
			cv := ui.Box(c.Key("dia-canvas")).Size(w, h).Shrink(0).Label("图")
			if !a.diaBare {
				cv.Margin(6, pad, pad, left)
			}
			if cv.Clicked() {
				a.dia.pick = ""
			}
			cv.Draw(func(p *ui.Painter, r ui.Rect) {
				x := func(v float32) float32 { return r.X + v*z }
				y := func(v float32) float32 { return r.Y + v*z }
				for i, lane := range l.Lanes {
					if i > 0 {
						p.Line(x(lane.X), y(6), x(lane.X), y(l.Height-6), 1, hairline(t))
					}
				}
				if l.Head > 0 {
					p.Line(x(0), y(l.Head), x(l.Width), y(l.Head), 1, hairline(t))
				}
				for _, rt := range l.Routes {
					ink := faint(t)
					e := g.Edges[rt.Edge]
					if lit != nil && lit.hot[rt.Edge] || lit == nil && a.dia.pick != "" && (e.From == a.dia.pick || e.To == a.dia.pick) {
						ink = t.Accent // taken by what is told or walked, or of the box chosen: followed among many
					}
					ink = ink.Alpha(dim(edgeLit(rt.Edge)))
					pts := make([][2]float32, len(rt.Points))
					for i, q := range rt.Points {
						pts[i] = [2]float32{x(q.X), y(q.Y)}
					}
					p.StrokePolyline(pts, max(1.4*z, 1), ink)
					// Its arrow, along its last run.
					n := len(pts)
					ex, ey := pts[n-1][0], pts[n-1][1]
					dx, dy := ex-pts[n-2][0], ey-pts[n-2][1]
					if d := abs32(dx) + abs32(dy); d > 0 {
						dx, dy = dx/d, dy/d
						s := 7 * z
						p.FillPath(new(ui.Path).MoveTo(ex, ey).LineTo(ex-dx*s-dy*s/2, ey-dy*s+dx*s/2).LineTo(ex-dx*s+dy*s/2, ey-dy*s-dx*s/2).Close(), ink)
					}
				}
				// A question is a diamond, which no box is.
				for _, n := range g.Nodes {
					if n.Kind != diagram.KindDecision {
						continue
					}
					b := l.Boxes[n.ID]
					dia := new(ui.Path).MoveTo(x(b.X), y(b.Y+b.H/2)).LineTo(x(b.X+b.W/2), y(b.Y)).LineTo(x(b.X+b.W), y(b.Y+b.H/2)).LineTo(x(b.X+b.W/2), y(b.Y+b.H)).Close()
					o := dim(nodeLit(n.ID))
					fill := t.Background
					if hover == n.ID {
						fill = diaBlue.Alpha(0.09)
					}
					p.FillPath(dia, fill)
					line, lw := diaBlue.Alpha(0.6*o), max(1.5*z, 1)
					switch {
					case lit != nil && lit.miss == n.ID:
						line, lw = t.Warning, 2
					case a.dia.pick == n.ID || lit != nil && lit.cur[n.ID]:
						line, lw = t.Accent, 2
					}
					p.StrokePath(dia, lw, line)
				}
			})
			cv.Children(func() {
				for i, name := range g.Lanes {
					ui.Box(c.Key(fmt.Sprint("lane", i))).Absolute().Left(l.Lanes[i].X*z).Top(0).Size(l.Lanes[i].W*z, l.Head*z).Center().PassThrough().Children(func() {
						ui.Text(c, name).FontSize(12 * z).FontWeight(700).LetterSpacing(0.4).TextColor(t.TextMuted).NoWrap().PassThrough()
					})
				}
				for _, rt := range l.Routes {
					if e := g.Edges[rt.Edge]; e.Label != "" {
						a.diaEdgeLabel(c, rt, e.Label, z, dim(edgeLit(rt.Edge)),
							lit != nil && lit.hot[rt.Edge] || lit == nil && a.dia.pick != "" && (e.From == a.dia.pick || e.To == a.dia.pick))
					}
				}
				for _, n := range g.Nodes {
					b := l.Boxes[n.ID]
					if !flow && n.Kind == diagram.KindStart { // the dot the states begin at
						ui.Box(c.Key(n.ID)).Absolute().Left(b.X*z).Top(b.Y*z).Size(b.W*z, b.H*z).Radius(b.W * z).Background(t.Text).
							Opacity(dim(nodeLit(n.ID))).Transition(easeLook).PassThrough()
						continue
					}
					a.diaNode(c, n, b, z, flow, lit, dim(nodeLit(n.ID)), slices.ContainsFunc(n.Src, func(id string) bool { return changed[id] }), order[n.ID])
				}
			})
		})
		if a.diaBare {
			return
		}
		// Larger and smaller, over the diagram's corner as over the canvas's;
		// and, of a flow, whether it is this drawing or its steps.
		lifted(ui.Row(c.Key("dia-zoom")).Absolute().Right(14).Bottom(8).Gap(0).Padding(3, 5).Radius(radiusPill).AlignItems(ui.Center).
			Background(cardColor(t)), t).Children(func() {
			if flow {
				a.flowAsKeys(c, f)
				ui.Box(c).Width(1).Height(14).Background(hairline(t)).Margin(0, 4)
			}
			if iconButton(c, iconMinus, "缩小图解", "缩小", 28, z > 0.5).Clicked() {
				a.diaZoom = max(float32(int(z*10+0.5)-1)/10, 0.5)
			}
			fits := ui.Box(c.Key("dia-fit")).Height(28).MinWidth(48).Padding(0, 8).Radius(6).Center().Cursor(ui.CursorPointer).
				Label("图解的大小").Tooltip("适合页面的宽度")
			if fits.Hovered() {
				fits.Background(t.SurfaceHover)
			}
			if fits.Clicked() {
				a.diaZoom = 0
			}
			fits.Children(func() {
				ui.Text(c, fmt.Sprintf("%d%%", int(z*100+0.5))).FontSize(11).TextColor(t.TextMuted).PassThrough()
			})
			if iconButton(c, iconPlus, "放大图解", "放大", 28, z < 1.6).Clicked() {
				a.diaZoom = min(float32(int(z*10+0.5)+1)/10, 1.6)
			}
		})
	})
}

// nounChip says, over a diagram, the noun it is lit for, with the way out
// of it.
func (a *app) nounChip(c *ui.Context, f *diaFile, lit *diaLit) {
	if a.dia.way != diaRead || a.dia.noun < 1 || a.dia.noun > len(f.Objects) || a.dia.kind == "objects" {
		return
	}
	t := c.Theme()
	text := "只亮提到「" + f.Objects[a.dia.noun-1].Name + "」的"
	if lit != nil && len(lit.nodes) == 0 && len(lit.rows) == 0 && len(lit.cells) == 0 {
		text = "这张图上没有提到「" + f.Objects[a.dia.noun-1].Name + "」"
	}
	chip := ui.Row(c.Key("noun-chip")).Margin(0, 16, 6).Height(28).Padding(0, 8, 0, 10).Gap(6).Radius(radiusPill).AlignItems(ui.Center).
		AlignSelf(ui.Start).Shrink(0).Background(t.Accent.Alpha(0.12)).Cursor(ui.CursorPointer).Label("不只亮这个名词了").Tooltip("亮回全部")
	if chip.Clicked() {
		a.dia.noun = 0
	}
	chip.Children(func() {
		ui.Text(c, text).FontSize(textCaption).FontWeight(700).TextColor(t.Accent).NoWrap().PassThrough()
		glyph(c, iconClose, 10, t.Accent)
	})
}

// diaNode is a box of a graph: a step, an end, a state; of a question,
// what is written in its diamond. ord, from 1, is its place in the case
// walked.
func (a *app) diaNode(c *ui.Context, n diagram.Node, b diagram.Rect, z float32, flow bool, lit *diaLit, opacity float32, stale bool, ord int) {
	t := c.Theme()
	el := ui.Column(c.Key(n.ID)).Absolute().Left(b.X*z).Top(b.Y*z).Size(b.W*z, b.H*z).Center().Gap(1 * z).Radius(radiusPill * z).
		Cursor(ui.CursorPointer).Label(n.Title).Opacity(opacity)
	hoverLook(el)
	if a.diaReveal == n.ID { // told or walked to, and maybe off the page
		a.diaReveal = ""
		el.ScrollIntoView()
	}
	hovered := el.Hovered()
	if hovered {
		a.diaHover = n.ID
	}
	tint := float32(0.14)
	if t.Dark {
		tint = 0.24
	}
	if hovered {
		tint += 0.09
	}
	ink, sub := t.Text, ink2(t)
	bold := false
	switch n.Kind {
	case diagram.KindDecision: // its diamond is painted (diaGraph)
	case diagram.KindStart:
		el.Background(t.Text)
		ink, sub, bold = t.Background, t.Background.Alpha(0.7), true
	case diagram.KindEnd:
		el.Background(t.Text.Alpha(0.045 + (tint-0.14)/2))
		ink = ink2(t)
	case diagram.KindOK:
		el.Background(t.Success.Alpha(tint + 0.04))
	case diagram.KindBad:
		el.Background(t.Danger.Alpha(tint - 0.01))
	default:
		el.Background(diaBlue.Alpha(tint))
	}
	if n.Kind != diagram.KindDecision {
		switch {
		case lit != nil && lit.miss == n.ID:
			el.Border(2, t.Warning)
		case a.dia.pick == n.ID || lit != nil && lit.cur[n.ID]:
			el.Border(2, t.Accent)
		default:
			el.Border(2, t.Text.Alpha(0))
		}
	}
	// What a line of it holds; a longer title takes two.
	line := diagram.TitleRunes
	switch {
	case n.Kind == diagram.KindDecision:
		line = diagram.DiamondRunes
	case !flow:
		line = 6
	}
	long := len([]rune(n.Title)) > line
	if len([]rune(n.Title)) > 2*line || len([]rune(n.Sub)) > 12 {
		el.Tooltip(strings.TrimSpace(n.Title + "\n" + n.Sub))
	}
	if el.Clicked() {
		switch {
		case a.dia.way == diaTell && flow: // to the step that tells it
			if f := a.diaOf(a.dia.node); f != nil && f.Flow != nil {
				for i, st := range f.Flow.Tell {
					if slices.Contains(st.Nodes, n.ID) {
						a.dia.step = i
						break
					}
				}
			}
		case a.dia.pick == n.ID:
			a.dia.pick = ""
		default:
			a.dia.pick = n.ID
		}
	}
	el.Children(func() {
		wide := (b.W - 14) * z
		if n.Kind == diagram.KindDecision {
			wide = (b.W - 44) * z // within the diamond
		}
		size := 14 * z
		if !flow && long {
			size = 13 * z
		}
		title := ui.Text(c, n.Title).FontSize(size).TextColor(ink).MaxWidth(wide).PassThrough()
		if long {
			title.Wrap().MaxLines(2).LineHeight(1.2).TextAlign(ui.Center)
		} else {
			title.NoWrap().Ellipsis("…")
		}
		if bold {
			title.FontWeight(700)
		}
		if n.Sub != "" && n.Kind != diagram.KindDecision {
			ui.Text(c, n.Sub).FontSize(11.5 * z).TextColor(sub).NoWrap().MaxWidth(wide).Ellipsis("…").PassThrough()
		}
		if stale { // what it was drawn from has changed
			ui.Box(c.Key("stale")).Absolute().Right(-3).Top(-3).Size(10, 10).Radius(5).Background(t.Warning).Border(2, t.Background).PassThrough()
		}
		if ord > 0 { // which step of the case it is
			ui.Box(c.Key("ord")).Absolute().Left(-7).Top(-7).Size(18, 18).Radius(9).Background(t.Accent).Border(2, t.Background).Center().PassThrough().Children(func() {
				ui.Text(c, strconv.Itoa(ord)).FontSize(10).FontWeight(700).TextColor(t.AccentText).FontFeatures("tnum").PassThrough()
			})
		}
	})
}

// diaEdgeLabel writes an arrow's label by it, on the leaf's white so that
// a line under it does not cross its words.
func (a *app) diaEdgeLabel(c *ui.Context, rt diagram.Route, text string, z, opacity float32, hot bool) {
	t := c.Theme()
	const wide = 160
	x, y := rt.LabelAt.X*z, rt.LabelAt.Y*z-13*z
	box := ui.Row(c.Key(fmt.Sprint("label", rt.Edge))).Absolute().Top(y).Width(wide).PassThrough().Opacity(opacity).Transition(easeLook)
	switch rt.Anchor {
	case diagram.AnchorStart:
		box.Left(x).Justify(ui.Start)
	case diagram.AnchorEnd:
		box.Left(x - wide).Justify(ui.End)
	default:
		box.Left(x - wide/2).Justify(ui.Center)
	}
	ink := ink2(t)
	if hot {
		ink = t.Accent
	}
	box.Children(func() {
		ui.Text(c, text).FontSize(12*z).TextColor(ink).NoWrap().Background(t.Background).Padding(0, 3).Radius(3).PassThrough()
	})
}

// diaMark is, at the corner of a topic on the canvas, that it has a set:
// a click opens it. It is over the corner, taking no room of the topic's
// box, so that drawing a set or forgetting one moves nothing.
func (a *app) diaMark(c *ui.Context, f *diaFile, z float32) {
	t := c.Theme()
	col, tip := t.Accent, "有图解：点开看"
	if due := a.dueKind(f); due != "" {
		col, tip = t.Warning, "有图解，"+diaKinds[due]+"该再考了：点开看"
	}
	s := 15 * z
	mark := ui.Box(c.Key("dia-mark")).Absolute().Right(-s*0.4).Top(-s*0.4).Size(s, s).Radius(s/2).Background(col).Border(1.5, t.Background).
		Cursor(ui.CursorPointer).Label("图解").Tooltip(tip)
	if mark.Clicked() {
		id := f.Node
		a.later(func() { a.openDia(id, "") })
	}
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		// Two boxes joined: a step and the next.
		u := r.W / 15
		ink := t.AccentText
		p.Fill(ui.Rect{X: r.X + 3.5*u, Y: r.Y + 4*u, W: 4 * u, H: 2.6 * u}, ink, 0.8*u)
		p.Fill(ui.Rect{X: r.X + 7.5*u, Y: r.Y + 8.4*u, W: 4 * u, H: 2.6 * u}, ink, 0.8*u)
		p.StrokePolyline([][2]float32{{r.X + 5.5*u, r.Y + 6.6*u}, {r.X + 5.5*u, r.Y + 9.7*u}, {r.X + 7.5*u, r.Y + 9.7*u}}, max(u, 0.8), ink)
	})
}

// nounLight is what of a kind speaks of a noun: the boxes and the rows
// that name it, or were drawn from a topic that does.
func (a *app) nounLight(f *diaFile, o diagram.Object, kind string) *diaLit {
	var names []string
	for _, s := range append([]string{o.Name}, o.Aliases...) {
		if len([]rune(s)) >= minNoun {
			names = append(names, strings.ToLower(s))
		}
	}
	from := map[string]bool{}
	for _, m := range a.mentions(o) {
		from[m.node.ID] = true
	}
	speaks := func(src []string, texts ...string) bool {
		text := strings.ToLower(strings.Join(texts, "\n"))
		return slices.ContainsFunc(names, func(s string) bool { return strings.Contains(text, s) }) ||
			slices.ContainsFunc(src, func(id string) bool { return from[id] })
	}
	l := &diaLit{nodes: map[string]bool{}, edges: map[int]bool{}, hot: map[int]bool{}, rows: map[int]bool{}}
	graph := func(g *diagram.Graph) {
		for _, n := range g.Nodes {
			if n.Kind != diagram.KindStart || kind == "flow" {
				l.nodes[n.ID] = speaks(n.Src, n.Title, n.Sub)
			}
			if !l.nodes[n.ID] {
				delete(l.nodes, n.ID)
			}
		}
		for i, e := range g.Edges {
			if l.nodes[e.From] && l.nodes[e.To] {
				l.edges[i] = true
			}
		}
	}
	switch {
	case kind == "flow" && f.Flow != nil:
		graph(f.Flow)
	case kind == "state" && f.State != nil:
		graph(f.State)
	case kind == "table" && f.Table != nil:
		for i, r := range f.Table.Rows {
			if speaks(r.Src, append(slices.Clone(r.When), r.Then...)...) {
				l.rows[i+1] = true
			}
		}
	case kind == "compare" && f.Compare != nil:
		// By cell: what is compared by and the option are of all its row and
		// all its column, and light them.
		l.rows, l.cells = nil, map[string]bool{}
		for i, r := range f.Compare.Rows {
			for k, cell := range r.Cells {
				if !cell.Gap && speaks(cell.Src, cell.Text, r.Dim, f.Compare.Options[k]) {
					l.cells[comparePick(i, k)] = true
				}
			}
		}
	}
	return l
}

// revealCase brings into view where the case walked begins.
func (a *app) revealCase(f *diaFile) {
	if a.dia.cas < len(f.Cases) && a.dia.kind == "flow" && len(f.Cases[a.dia.cas].Flow) > 0 {
		a.diaReveal = f.Cases[a.dia.cas].Flow[0]
	}
}

// diaSourceStrip says where what is chosen comes from in a window too
// narrow for the right column: the first topic, and how many more.
func (a *app) diaSourceStrip(c *ui.Context, f *diaFile) {
	var src []string
	switch g := a.diaGraphOf(f); {
	case g != nil && g.Node(a.dia.pick) != nil:
		src = g.Node(a.dia.pick).Src
	case strings.HasPrefix(a.dia.pick, "row:") && f.Table != nil:
		if n, _ := strconv.Atoi(strings.TrimPrefix(a.dia.pick, "row:")); n >= 1 && n <= len(f.Table.Rows) {
			src = f.Table.Rows[n-1].Src
		}
	case strings.HasPrefix(a.dia.pick, "cell:") && f.Compare != nil:
		if row, col, ok := compareCell(f.Compare, a.dia.pick); ok {
			src = f.Compare.Rows[row].Cells[col].Src
		}
	}
	var first *model.Node
	for _, id := range src {
		if first = a.file.Node(id); first != nil {
			break
		}
	}
	if first == nil {
		return
	}
	t := c.Theme()
	text := "出自「" + first.Title + "」"
	if len(src) > 1 {
		text += fmt.Sprintf("等 %d 个主题", len(src))
	}
	row := ui.Row(c.Key("dia-source-strip")).Margin(0, 16, 8).Padding(8, 12).Gap(8).Radius(radiusPill).AlignItems(ui.Center).Shrink(0).
		Background(t.Accent.Alpha(0.08)).Cursor(ui.CursorPointer).Label("回到导图里的出处")
	if row.Clicked() {
		id := first.ID
		a.later(func() { a.diaSource(id) })
	}
	row.Children(func() {
		ui.Text(c, text).FontSize(textSmall).Grow(1).Shrink(1).MinWidth(0).SingleLine().PassThrough()
		ui.Text(c, "在导图里看 ›").FontSize(textSmall).TextColor(t.Accent).NoWrap().PassThrough()
	})
}
