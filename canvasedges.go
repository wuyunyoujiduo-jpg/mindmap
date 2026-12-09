package main

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// drawnStructure is how the canvas lays the map out: as its structure
// says, but for a mind map on a phone, which grows to the right from the
// central topic at the left (StructureLogic), down a screen narrow and
// tall, where both sides of it ran off the screen's edges (the draft's).
// Nothing of the map changes: the desktop draws it as it was.
func (a *app) drawnStructure() model.Structure {
	if narrowLayout && a.doc.Structure == model.StructureMindMap {
		return model.StructureLogic
	}
	return a.doc.Structure
}

// layoutOptions are the layout's spacing for a structure: the logic chart
// and the bracket chart grow to the right only.
func layoutOptions(s model.Structure) layout.Options {
	o := layout.DefaultOptions
	switch s {
	case model.StructureLogic:
		o.OneSided = true
	case model.StructureBracket:
		o.OneSided, o.GapX, o.GapY = true, 40, 10
	case model.StructureOrg:
		o.Mode, o.GapX, o.GapY = layout.ModeDown, 44, 12
	case model.StructureTimeline:
		o.Mode, o.GapX, o.GapY = layout.ModeTimeline, 36, 10
	case model.StructureFishbone:
		o.Mode, o.GapX, o.GapY = layout.ModeFishbone, 36, 10
	}
	return o
}

// drawEdges joins each node to its children, as the structure draws them,
// with the map's origin at (ox, oy) and zoom z: curves for the mind map, a
// trunk of straight lines for the logic chart, and a curly bracket around
// the children for the bracket chart.
// Edges wholly outside view are not drawn.
func drawEdges(p *ui.Painter, r layout.Result, s model.Structure, ox, oy, z, line float32, view ui.Rect, color func(to string) style.Color) {
	width := max(line*z, 1)
	switch s {
	case model.StructureOrg:
		drawOrgEdges(p, r, ox, oy, z, width, view, color)
		return
	case model.StructureTimeline, model.StructureFishbone:
		drawLineEdges(p, r, s == model.StructureFishbone, ox, oy, z, width, view, color)
		return
	}
	if s == model.StructureMindMap {
		for _, e := range r.Edges {
			from, to := r.Boxes[e.From], r.Boxes[e.To]
			x0, y0 := ox+(from.X+from.W)*z, oy+(from.Y+from.H/2)*z
			x1, y1 := ox+to.X*z, oy+(to.Y+to.H/2)*z
			if e.Left {
				x0, x1 = ox+from.X*z, ox+(to.X+to.W)*z
			}
			if outside(view, min(x0, x1), min(y0, y1), max(x0, x1), max(y0, y1)) {
				continue
			}
			mid := (x1 - x0) / 2
			if max(x1-x0, x0-x1, y1-y0, y0-y1) > strokeChunk {
				strokeCurve(p, view, curve{{x0, y0}, {x0 + mid, y0}, {x1 - mid, y1}, {x1, y1}}, width, color(e.To))
				continue
			}
			var path ui.Path
			path.MoveTo(x0, y0)
			path.CubeTo(x0+mid, y0, x1-mid, y1, x1, y1)
			p.StrokePath(&path, width, color(e.To))
		}
		return
	}

	// The other structures draw each node's children together.
	var order []string
	children := map[string][]string{}
	for _, e := range r.Edges {
		if children[e.From] == nil {
			order = append(order, e.From)
		}
		children[e.From] = append(children[e.From], e.To)
	}
	for _, id := range order {
		from, kids := r.Boxes[id], children[id]
		px, py := ox+(from.X+from.W)*z, oy+(from.Y+from.H/2)*z
		cx := ox + r.Boxes[kids[0]].X*z // the children's column
		top, bottom := float32(1e9), float32(-1e9)
		for _, k := range kids {
			b := r.Boxes[k]
			if s == model.StructureBracket {
				top, bottom = min(top, oy+b.Y*z), max(bottom, oy+(b.Y+b.H)*z)
			} else {
				top, bottom = min(top, oy+(b.Y+b.H/2)*z), max(bottom, oy+(b.Y+b.H/2)*z)
			}
		}
		if outside(view, min(px, cx-12*z), min(top, py), max(px, cx), max(bottom, py)) {
			continue
		}
		col := color(kids[0])
		if s == model.StructureLogic {
			// Out from the parent to the trunk, along it, and into each child.
			tx := px + (cx-px)/2
			var path ui.Path
			path.MoveTo(px, py)
			path.LineTo(tx, py)
			p.StrokePath(&path, width, col)
			if len(kids) > 1 {
				strokeLong(p, view, polyline{{tx, min(top, py)}, {tx, max(bottom, py)}}, width, col)
			}
			for _, k := range kids {
				b := r.Boxes[k]
				y := oy + (b.Y+b.H/2)*z
				var branch ui.Path
				branch.MoveTo(tx, y)
				branch.LineTo(cx, y)
				p.StrokePath(&branch, width, color(k))
			}
			continue
		}
		// A bracket: its point toward the parent, its arms around the
		// children.
		bx := cx - 10*z // the bracket's spine
		rad := min(8*z, (bottom-top)/4)
		mid := min(max(py, top+2*rad), bottom-2*rad)
		if bottom-top > strokeChunk { // too tall to draw at once
			l := polyline{{bx + rad, top}}
			l.quad(bx, top, bx, top+rad)
			l = append(l, [2]float32{bx, mid - rad})
			l.quad(bx, mid, bx-rad, mid)
			l.quad(bx, mid, bx, mid+rad)
			l = append(l, [2]float32{bx, bottom - rad})
			l.quad(bx, bottom, bx+rad, bottom)
			strokeLong(p, view, l, width, col)
		} else {
			var brace ui.Path
			brace.MoveTo(bx+rad, top)
			brace.QuadTo(bx, top, bx, top+rad)
			brace.LineTo(bx, mid-rad)
			brace.QuadTo(bx, mid, bx-rad, mid)
			brace.QuadTo(bx, mid, bx, mid+rad)
			brace.LineTo(bx, bottom-rad)
			brace.QuadTo(bx, bottom, bx+rad, bottom)
			p.StrokePath(&brace, width, col)
		}
		strokeLong(p, view, polyline{{px, py}, {bx - rad, mid}}, width, col)
	}
}

// strokeChunk is the most, in points, a line is drawn in at once: MyGo
// leaves out a path over 4096 pixels across, which a bracket around a
// big branch, a few thousand points tall, is on a Retina screen.
const strokeChunk = 600

// polyline is a line through points, for strokeLong.
type polyline [][2]float32

// quad adds a quadratic curve from the last point.
func (l *polyline) quad(cx, cy, x, y float32) {
	defer wrote(inLib)
	x0, y0 := (*l)[len(*l)-1][0], (*l)[len(*l)-1][1]
	const n = 6
	for i := 1; i <= n; i++ {
		t := float32(i) / n
		u := 1 - t
		*l = append(*l, [2]float32{u*u*x0 + 2*u*t*cx + t*t*x, u*u*y0 + 2*u*t*cy + t*t*y})
	}
}

// cube adds a cubic curve from the last point, in steps of a few points.
func (l *polyline) cube(c1x, c1y, c2x, c2y, x, y float32) {
	defer wrote(inLib)
	x0, y0 := (*l)[len(*l)-1][0], (*l)[len(*l)-1][1]
	d := float32(math.Hypot(float64(x-x0), float64(y-y0)))
	n := min(max(int(d/4), 8), 2000)
	for i := 1; i <= n; i++ {
		t := float32(i) / float32(n)
		u := 1 - t
		a, b, c, e := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
		*l = append(*l, [2]float32{a*x0 + b*c1x + c*c2x + e*x, a*y0 + b*c1y + c*c2y + e*y})
	}
}

// curve is a cubic curve: its ends and, between them, its two controls.
type curve [4][2]float32

// halves cuts the curve in two at its middle.
func (c curve) halves() (curve, curve) {
	mid := func(a, b [2]float32) [2]float32 { return [2]float32{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2} }
	ab, bc, cd := mid(c[0], c[1]), mid(c[1], c[2]), mid(c[2], c[3])
	abc, bcd := mid(ab, bc), mid(bc, cd)
	m := mid(abc, bcd)
	return curve{c[0], ab, abc, m}, curve{m, bcd, cd, c[3]}
}

// strokeCurve draws a curve that may be longer than a path can be, as a
// mind map's branch to a child far above or below: halved until a part is
// within strokeChunk across, and of the parts only those in view drawn,
// each a curve of its own. Sampled whole into points, as it was, each of
// the five hundred branches of a topic with as many children was up to
// two thousand points a frame, nearly all of them out of view.
func strokeCurve(p *ui.Painter, view ui.Rect, c curve, width float32, col style.Color) {
	// A curve is within the box of its ends and controls.
	x0, y0, x1, y1 := c[0][0], c[0][1], c[0][0], c[0][1]
	for _, pt := range c[1:] {
		x0, y0, x1, y1 = min(x0, pt[0]), min(y0, pt[1]), max(x1, pt[0]), max(y1, pt[1])
	}
	if outside(view, x0, y0, x1, y1) {
		return
	}
	if x1-x0 > strokeChunk || y1-y0 > strokeChunk {
		l, r := c.halves()
		strokeCurve(p, view, l, width, col)
		strokeCurve(p, view, r, width, col)
		return
	}
	var path ui.Path
	path.MoveTo(c[0][0], c[0][1])
	path.CubeTo(c[1][0], c[1][1], c[2][0], c[2][1], c[3][0], c[3][1])
	p.StrokePath(&path, width, col)
	curveParts++
}

// curveParts counts the parts strokeCurve drew, for the tests.
var curveParts int

// strokeLong draws a line that may be longer than a path can be: in
// pieces of at most strokeChunk across, leaving out those outside view.
func strokeLong(p *ui.Painter, view ui.Rect, l polyline, width float32, col style.Color) {
	if len(l) < 2 {
		return
	}
	// Long segments are cut, so that each fits in a piece.
	pts := polyline{l[0]}
	for _, pt := range l[1:] {
		a := pts[len(pts)-1]
		dx, dy := pt[0]-a[0], pt[1]-a[1]
		n := int(max(dx, -dx, dy, -dy)/(strokeChunk/2)) + 1
		for i := 1; i <= n; i++ {
			t := float32(i) / float32(n)
			pts = append(pts, [2]float32{a[0] + dx*t, a[1] + dy*t})
		}
	}
	draw := func(piece polyline) {
		x0, y0, x1, y1 := piece[0][0], piece[0][1], piece[0][0], piece[0][1]
		for _, pt := range piece {
			x0, y0, x1, y1 = min(x0, pt[0]), min(y0, pt[1]), max(x1, pt[0]), max(y1, pt[1])
		}
		if outside(view, x0, y0, x1, y1) {
			return
		}
		var path ui.Path
		path.MoveTo(piece[0][0], piece[0][1])
		for _, pt := range piece[1:] {
			path.LineTo(pt[0], pt[1])
		}
		p.StrokePath(&path, width, col)
	}
	start := 0
	x0, y0, x1, y1 := pts[0][0], pts[0][1], pts[0][0], pts[0][1]
	for i := 1; i < len(pts); i++ {
		pt := pts[i]
		nx0, ny0, nx1, ny1 := min(x0, pt[0]), min(y0, pt[1]), max(x1, pt[0]), max(y1, pt[1])
		if nx1-nx0 > strokeChunk || ny1-ny0 > strokeChunk { // a new piece, from the last point
			draw(pts[start:i])
			start = i - 1
			a := pts[start]
			nx0, ny0 = min(a[0], pt[0]), min(a[1], pt[1])
			nx1, ny1 = max(a[0], pt[0]), max(a[1], pt[1])
		}
		x0, y0, x1, y1 = nx0, ny0, nx1, ny1
	}
	draw(pts[start:])
}

// outside tells whether a box, by its corners, is wholly outside view, with
// a margin for the lines' width; an empty view holds everything.
func outside(view ui.Rect, x0, y0, x1, y1 float32) bool {
	if view.W <= 0 || view.H <= 0 {
		return false
	}
	const m = 8
	return x1 < view.X-m || x0 > view.X+view.W+m || y1 < view.Y-m || y0 > view.Y+view.H+m
}

// drawOrgEdges joins each node to the row of its children: down from its
// bottom, along a bar over them, and down into each.
func drawOrgEdges(p *ui.Painter, r layout.Result, ox, oy, z, width float32, view ui.Rect, color func(string) style.Color) {
	kids := map[string][]string{}
	var order []string
	for _, e := range r.Edges {
		if kids[e.From] == nil {
			order = append(order, e.From)
		}
		kids[e.From] = append(kids[e.From], e.To)
	}
	for _, id := range order {
		from := r.Boxes[id]
		px, py := ox+(from.X+from.W/2)*z, oy+(from.Y+from.H)*z
		top := float32(1e9)
		left, right := px, px
		for _, k := range kids[id] {
			b := r.Boxes[k]
			top = min(top, oy+b.Y*z)
			left, right = min(left, ox+(b.X+b.W/2)*z), max(right, ox+(b.X+b.W/2)*z)
		}
		bar := py + (top-py)/2
		col := color(kids[id][0])
		p.StrokePath(new(ui.Path).MoveTo(px, py).LineTo(px, bar), width, col)
		strokeLong(p, view, polyline{{left, bar}, {right, bar}}, width, col)
		for _, k := range kids[id] {
			b := r.Boxes[k]
			x := ox + (b.X+b.W/2)*z
			p.StrokePath(new(ui.Path).MoveTo(x, bar).LineTo(x, oy+b.Y*z), width, color(k))
		}
	}
}

// drawLineEdges draws a timeline's or a fishbone's line from the root, the
// main branches' links to it, and within each branch's column the lines
// from a node down (or up) its side to each child.
func drawLineEdges(p *ui.Painter, r layout.Result, fishbone bool, ox, oy, z, width float32, view ui.Rect, color func(string) style.Color) {
	to := map[string]bool{}
	for _, e := range r.Edges {
		to[e.To] = true
	}
	root := ""
	for _, e := range r.Edges {
		if !to[e.From] {
			root = e.From
			break
		}
	}
	rb := r.Boxes[root]
	spineY := oy + (rb.Y+rb.H/2)*z
	start, end := ox+(rb.X+rb.W)*z, ox+(rb.X+rb.W)*z
	if fishbone {
		start, end = ox+rb.X*z, ox+rb.X*z
	}
	for _, e := range r.Edges {
		if e.From != root {
			continue
		}
		b := r.Boxes[e.To]
		up := r.Up[e.To]
		edgeY := oy + (b.Y+b.H)*z // the box's side toward the line
		if !up {
			edgeY = oy + b.Y*z
		}
		col := color(e.To)
		if fishbone {
			// A bone, leaning back from the spine to the branch's near end.
			x := ox + (b.X+b.W)*z
			at := x + 40*z
			end = min(end, ox+b.X*z-12*z)
			p.StrokePath(new(ui.Path).MoveTo(at, spineY).LineTo(x-8*z, edgeY), width*1.4, col)
			continue
		}
		x := ox + (b.X+14)*z
		end = max(end, ox+(b.X+b.W)*z+12*z)
		p.StrokePath(new(ui.Path).MoveTo(x, spineY).LineTo(x, edgeY), width, col)
		p.FillPath(new(ui.Path).Circle(x, spineY, 3.5*z), col)
	}
	if fishbone && end < start { // the spine ends in a tail
		strokeLong(p, view, polyline{{start, spineY}, {end, spineY}}, width*2, color(root))
		p.StrokePath(new(ui.Path).MoveTo(end, spineY).LineTo(end-10*z, spineY-8*z), width*2, color(root))
		p.StrokePath(new(ui.Path).MoveTo(end, spineY).LineTo(end-10*z, spineY+8*z), width*2, color(root))
	} else if !fishbone && end > start {
		strokeLong(p, view, polyline{{start, spineY}, {end, spineY}}, width*2, color(root))
		p.StrokePath(new(ui.Path).MoveTo(end, spineY).LineTo(end-8*z, spineY-6*z), width*2, color(root))
		p.StrokePath(new(ui.Path).MoveTo(end, spineY).LineTo(end-8*z, spineY+6*z), width*2, color(root))
	}
	// Within a column: down (or up) the parent's left side, into each child.
	for _, e := range r.Edges {
		if e.From == root {
			continue
		}
		pb, cb := r.Boxes[e.From], r.Boxes[e.To]
		x := ox + (pb.X+12)*z
		y0 := oy + (pb.Y+pb.H)*z
		if cb.Y < pb.Y { // the column goes up
			y0 = oy + pb.Y*z
		}
		y1 := oy + (cb.Y+cb.H/2)*z
		strokeLong(p, view, polyline{{x, y0}, {x, y1}, {ox + cb.X*z, y1}}, width, color(e.To))
	}
}
