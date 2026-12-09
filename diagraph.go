package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/diagram"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// diaBlue is the color of a diagram's steps and states: one calm blue on
// every map. In its topic's own color a step read, on a map whose color
// is near red or green, as an end refused or an end reached.
var diaBlue = style.Hex("#3B8FE0")

// diaLayout places the graph shown.
func diaLayout(g *diagram.Graph, flow bool) diagram.Layout {
	defer wrote(inDia | inLib)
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
	defer wrote(inDia | inLib)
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
func (a *app) diaGraph(f *diaFile, g *diagram.Graph, flow bool) {
	defer wrote(inDia)
	c := ui.Current()
	t := themeNow(c)
	l := diaLayout(g, flow)
	lit := a.diaLight(f)
	changed := a.diaChanges(f).changed
	const pad = 20
	fit := float32(1)
	if room := boxOf("dia-body").W - 2*pad; room > 0 {
		fit = max(min(room/l.Width, 1), 0.72) // no smaller than reads
	} // else not laid out yet: keepBox makes the view anew with the page's width
	z := fit
	if a.diaZoom > 0 {
		z = a.diaZoom
	}
	if a.diaBare { // a figure: as large as it is, scaled by what holds it
		z = 1
	}
	w, h := l.Width*z, l.Height*z
	left := max((boxOf("dia-body").W-w)/2, pad)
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
	a.diaHover = "" // set again as its node is made, under the pointer (diaNode)
	a.diaRoom("dia-graph-room", false).Children(func() {
		a.diaRoom("dia-graph:"+a.dia.kind, true).Children(func() {
			cv := ui.Box().Key("dia-canvas").Style(style.Width(w), style.Height(h)).Style(style.NoShrink(true)).Label("图")
			if !a.diaBare {
				cv.Style(style.Margin(6, pad, pad, left))
			}
			cv.OnClick(func() {
				defer wrote(inDia)
				a.dia.pick = ""
			})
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
						ink = style.Palette.Accent // taken by what is told or walked, or of the box chosen: followed among many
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
					fill := style.Palette.Background
					if a.diaHover == n.ID {
						fill = diaBlue.Alpha(0.09)
					}
					p.FillPath(dia, fill)
					line, lw := diaBlue.Alpha(0.6*o), max(1.5*z, 1)
					switch {
					case lit != nil && lit.miss == n.ID:
						line, lw = style.Palette.Warning, 2
					case a.dia.pick == n.ID || lit != nil && lit.cur[n.ID]:
						line, lw = style.Palette.Accent, 2
					}
					p.StrokePath(dia, lw, line)
				}
			})
			cv.Children(func() {
				for i, name := range g.Lanes {
					ui.Box().Key(fmt.Sprint("lane", i)).Style(style.Position(style.Absolute), style.Left(l.Lanes[i].X*z), style.Top(0), style.Align(style.Center), style.Justify(style.Center)).Style(style.Width(l.Lanes[i].W*z), style.Height(l.Head*z)).PassThrough(true).Children(func() {
						ui.Text(name).Style(style.FontSize(12*z), style.FontWeight(700), style.LetterSpacing(0.4), style.TextColor(style.Palette.TextMuted), style.NoWrap(true)).PassThrough(true)
					})
				}
				for _, rt := range l.Routes {
					if e := g.Edges[rt.Edge]; e.Label != "" {
						a.diaEdgeLabel(rt, e.Label, z, dim(edgeLit(rt.Edge)),
							lit != nil && lit.hot[rt.Edge] || lit == nil && a.dia.pick != "" && (e.From == a.dia.pick || e.To == a.dia.pick))
					}
				}
				for _, n := range g.Nodes {
					b := l.Boxes[n.ID]
					if !flow && n.Kind == diagram.KindStart { // the dot the states begin at
						ui.Box().Key(n.ID).Style(style.Position(style.Absolute), style.Left(b.X*z), style.Top(b.Y*z), style.Radius(b.W*z), style.Background(style.Palette.Text), style.Opacity(dim(nodeLit(n.ID)))).Style(style.Width(b.W*z), style.Height(b.H*z)).
							Style(easeLook).PassThrough(true)
						continue
					}
					a.diaNode(n, b, z, flow, lit, dim(nodeLit(n.ID)), slices.ContainsFunc(n.Src, func(id string) bool { return changed[id] }), order[n.ID])
				}
			})
		})
		if a.diaBare {
			return
		}
		// Larger and smaller, over the diagram's corner as over the canvas's;
		// and, of a flow, whether it is this drawing or its steps.
		lifted(ui.Row().Key("dia-zoom").Style(style.Position(style.Absolute), style.Right(14), style.Bottom(8), style.Gap(0), style.Padding(3, 5), style.Radius(radiusPill), style.Align(style.Center), style.Background(cardColor(t))), t).Children(func() {
			if flow {
				a.flowAsKeys(f)
				ui.Box().Style(style.Width(1), style.Height(14), style.Background(hairline(t)), style.Margin(0, 4))
			}
			iconButton(iconMinus, "缩小图解", "缩小", 28, z > 0.5).OnClick(func() {
				defer wrote(inDia)
				a.diaZoom = max(float32(int(z*10+0.5)-1)/10, 0.5)
			})
			fits := ui.Box().Key("dia-fit").Style(style.Height(28), style.MinWidth(48), style.Padding(0, 8), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).
				Label("图解的大小").Tooltip("适合页面的宽度")
			fits.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
			fits.OnClick(func() {
				defer wrote(inDia)
				a.diaZoom = 0
			})
			fits.Children(func() {
				ui.Textf("%d%%", int(z*100+0.5)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
			})
			iconButton(iconPlus, "放大图解", "放大", 28, z < 1.6).OnClick(func() {
				defer wrote(inDia)
				a.diaZoom = min(float32(int(z*10+0.5)+1)/10, 1.6)
			})
		})
	})
}

// nounChip says, over a diagram, the noun it is lit for, with the way out
// of it.
func (a *app) nounChip(f *diaFile, lit *diaLit) {
	if a.dia.way != diaRead || a.dia.noun < 1 || a.dia.noun > len(f.Objects) || a.dia.kind == "objects" {
		return
	}

	text := "只亮提到「" + f.Objects[a.dia.noun-1].Name + "」的"
	if lit != nil && len(lit.nodes) == 0 && len(lit.rows) == 0 && len(lit.cells) == 0 {
		text = "这张图上没有提到「" + f.Objects[a.dia.noun-1].Name + "」"
	}
	chip := ui.Row().Key("noun-chip").Style(style.Margin(0, 16, 6)).Style(style.Height(28), style.Padding(0, 8, 0, 10), style.Gap(6), style.Radius(radiusPill), style.Align(style.Center), style.AlignSelf(style.Start), style.NoShrink(true), style.Background(style.Palette.
		Accent.Alpha(0.12)), style.Cursor(style.CursorPointer)).Label("不只亮这个名词了").Tooltip("亮回全部")
	chip.OnClick(func() {
		defer wrote(inDia)
		a.dia.noun = 0
	})
	chip.Children(func() {
		ui.Text(text).Style(style.FontSize(textCaption), style.FontWeight(700), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
		glyph(iconClose, 10, style.Palette.Accent)
	})
}

// diaNode is a box of a graph: a step, an end, a state; of a question,
// what is written in its diamond. ord, from 1, is its place in the case
// walked.
func (a *app) diaNode(n diagram.Node, b diagram.Rect, z float32, flow bool, lit *diaLit, opacity float32, stale bool, ord int) {
	defer wrote(inDia)
	c := ui.Current()
	t := themeNow(c)
	el := ui.Column().Key(n.ID).Style(style.Position(style.Absolute), style.Left(b.X*z), style.Top(b.Y*z), style.Align(style.Center), style.Justify(style.Center), style.Gap(1*z), style.Radius(radiusPill*z), style.Cursor(style.CursorPointer), style.Opacity(opacity)).Style(style.Width(b.W*z), style.Height(b.H*z)).
		Label(n.Title)
	hoverLook(el)
	if a.diaReveal == n.ID { // told or walked to, and maybe off the page
		a.diaReveal = ""
		el.ScrollIntoView(ui.ScrollIntoViewOptions{})
	}
	hovered := hovered(el)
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
	ink, sub := style.Palette.Text, ink2(t)
	bold := false
	switch n.Kind {
	case diagram.KindDecision: // its diamond is painted (diaGraph)
	case diagram.KindStart:
		el.Style(style.Background(style.Palette.Text))
		ink, sub, bold = style.Palette.Background, style.Palette.Background.Alpha(0.7), true
	case diagram.KindEnd:
		el.Style(style.Background(style.Palette.Text.Alpha(0.045 + (tint-0.14)/2)))
		ink = ink2(t)
	case diagram.KindOK:
		el.Style(style.Background(style.Palette.Success.Alpha(tint + 0.04)))
	case diagram.KindBad:
		el.Style(style.Background(style.Palette.Danger.Alpha(tint - 0.01)))
	default:
		el.Style(style.Background(diaBlue.Alpha(tint)))
	}
	if n.Kind != diagram.KindDecision {
		switch {
		case lit != nil && lit.miss == n.ID:
			el.Style(style.BorderWidth(2), style.BorderColor(style.Palette.Warning))
		case a.dia.pick == n.ID || lit != nil && lit.cur[n.ID]:
			el.Style(style.BorderWidth(2), style.BorderColor(style.Palette.Accent))
		default:
			el.Style(style.BorderWidth(2), style.BorderColor(style.Palette.Text.Alpha(0)))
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
	el.OnClick(func() {
		defer wrote(inDia)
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
	})
	el.Children(func() {
		wide := (b.W - 14) * z
		if n.Kind == diagram.KindDecision {
			wide = (b.W - 44) * z // within the diamond
		}
		size := 14 * z
		if !flow && long {
			size = 13 * z
		}
		title := ui.Text(n.Title).Style(style.FontSize(size), style.TextColor(ink), style.MaxWidth(wide)).PassThrough(true)
		if long {
			title.Style(style.Wrap(true)).Style(style.MaxLines(2)).Style(style.LineHeight(1.2)).Style(style.TextAlign(style.Center))
		} else {
			title.Style(style.NoWrap(true)).Style(style.Ellipsis("…"))
		}
		if bold {
			title.Style(style.FontWeight(700))
		}
		if n.Sub != "" && n.Kind != diagram.KindDecision {
			ui.Text(n.Sub).Style(style.FontSize(11.5*z), style.TextColor(sub), style.NoWrap(true), style.MaxWidth(wide), style.Ellipsis("…")).PassThrough(true)
		}
		if stale { // what it was drawn from has changed
			ui.Box().Key("stale").Style(style.Position(style.Absolute), style.Right(-3), style.Top(-3), style.Radius(5), style.Background(style.Palette.Warning), style.BorderWidth(2), style.BorderColor(style.Palette.Background)).Style(style.Width(10), style.Height(10)).PassThrough(true)
		}
		if ord > 0 { // which step of the case it is
			ui.Box().Key("ord").Style(style.Position(style.Absolute), style.Left(-7), style.Top(-7), style.Radius(9), style.Background(style.Palette.Accent), style.BorderWidth(2), style.BorderColor(style.Palette.Background), style.Align(style.Center), style.Justify(style.Center)).Style(style.Width(18), style.Height(18)).PassThrough(true).Children(func() {
				ui.Text(strconv.Itoa(ord)).Style(style.FontSize(10), style.FontWeight(700), style.TextColor(style.Palette.AccentText), style.FontFeatures("tnum")).PassThrough(true)
			})
		}
	})
}

// diaEdgeLabel writes an arrow's label by it, on the leaf's white so that
// a line under it does not cross its words.
func (a *app) diaEdgeLabel(rt diagram.Route, text string, z, opacity float32, hot bool) {
	c := ui.Current()
	t := themeNow(c)
	const wide = 160
	x, y := rt.LabelAt.X*z, rt.LabelAt.Y*z-13*z
	box := ui.Row().Key(fmt.Sprint("label", rt.Edge)).Style(style.Position(style.Absolute), style.Top(y), style.Width(wide), style.Opacity(opacity)).PassThrough(true).Style(easeLook)
	switch rt.Anchor {
	case diagram.AnchorStart:
		box.Style(style.Left(x)).Style(style.Justify(style.Start))
	case diagram.AnchorEnd:
		box.Style(style.Left(x - wide)).Style(style.Justify(style.End))
	default:
		box.Style(style.Left(x - wide/2)).Style(style.Justify(style.Center))
	}
	ink := ink2(t)
	if hot {
		ink = style.Palette.Accent
	}
	box.Children(func() {
		ui.Text(text).Style(style.FontSize(12*z), style.TextColor(ink), style.NoWrap(true), style.Background(style.Palette.Background), style.Padding(0, 3), style.Radius(3)).PassThrough(true)
	})
}

// diaMark is, at the corner of a topic on the canvas, that it has a set:
// a click opens it. It is over the corner, taking no room of the topic's
// box, so that drawing a set or forgetting one moves nothing.
func (a *app) diaMark(f *diaFile, z float32) {
	col, tip := style.Palette.Accent, "有图解：点开看"
	if due := a.dueKind(f); due != "" {
		col, tip = style.Palette.Warning, "有图解，"+diaKinds[due]+"该再考了：点开看"
	}
	s := 15 * z
	mark := ui.Box().Key("dia-mark").Style(style.Position(style.Absolute), style.Right(-s*0.4), style.Top(-s*0.4), style.Radius(s/2), style.Background(col), style.BorderWidth(1.5), style.BorderColor(style.Palette.Background), style.Cursor(style.CursorPointer)).Style(style.Width(s), style.Height(s)).
		Label("图解").Tooltip(tip)
	mark.OnClick(func() {
		id := f.Node
		a.later(func() { a.openDia(id, "") })
	})
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		// Two boxes joined: a step and the next.
		u := r.W / 15
		ink := style.Palette.AccentText
		p.Fill(ui.Rect{X: r.X + 3.5*u, Y: r.Y + 4*u, W: 4 * u, H: 2.6 * u}, ink, 0.8*u)
		p.Fill(ui.Rect{X: r.X + 7.5*u, Y: r.Y + 8.4*u, W: 4 * u, H: 2.6 * u}, ink, 0.8*u)
		p.StrokePolyline([][2]float32{{r.X + 5.5*u, r.Y + 6.6*u}, {r.X + 5.5*u, r.Y + 9.7*u}, {r.X + 7.5*u, r.Y + 9.7*u}}, max(u, 0.8), ink)
	})
}

// nounLight is what of a kind speaks of a noun: the boxes and the rows
// that name it, or were drawn from a topic that does.
func (a *app) nounLight(f *diaFile, o diagram.Object, kind string) *diaLit {
	defer wrote(inLib)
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
		defer wrote(inLib)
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
	defer wrote(inDia)
	if a.dia.cas < len(f.Cases) && a.dia.kind == "flow" && len(f.Cases[a.dia.cas].Flow) > 0 {
		a.diaReveal = f.Cases[a.dia.cas].Flow[0]
	}
}

// diaSourceStrip says where what is chosen comes from in a window too
// narrow for the right column: the first topic, and how many more.
func (a *app) diaSourceStrip(f *diaFile) {
	defer wrote(inDia | inLib)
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

	text := "出自「" + first.Title + "」"
	if len(src) > 1 {
		text += fmt.Sprintf("等 %d 个主题", len(src))
	}
	row := ui.Row().Key("dia-source-strip").Style(style.Margin(0, 16, 8)).Style(style.Padding(8, 12), style.Gap(8), style.Radius(radiusPill), style.Align(style.Center), style.NoShrink(true), style.Background(style.Palette.
		Accent.Alpha(0.08)), style.Cursor(style.CursorPointer)).Label("回到导图里的出处")
	row.OnClick(func() {
		id := first.ID
		a.later(func() { a.diaSource(id) })
	})
	row.Children(func() {
		ui.Text(text).Style(style.FontSize(textSmall), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true)).PassThrough(true)
		ui.Text("在导图里看 ›").Style(style.FontSize(textSmall), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
	})
}
