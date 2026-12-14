package main

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Icons drawn as lines rather than taken from a font, whose glyphs sit
// off center and differ from machine to machine: centered in their box,
// in the stroke of the text around them.

type icon int

const (
	iconMinus icon = iota
	iconPlus
	iconTarget   // back to the center
	iconDownload // export
	iconPlay
	iconCheck
	iconPencil
	iconClose
	iconStar
	iconStarFilled
	iconMore
	iconSparkle
	iconShare
	iconFolder
	iconLibrary
	iconMap
	iconSearch
	iconSend    // a paper plane
	iconText    // a clip of text: lines on a page
	iconLink    // two links of a chain
	iconImage   // a picture: a frame, a hill and the sun
	iconFile    // a page with its corner folded
	iconCloud   // the sync with GitHub
	iconClip    // a paperclip: attach files
	iconTag     // a tag: a label with a hole
	iconLevels  // levels shown: an outline, each row further in
	iconSidebar // the list beside: a frame, its left part marked off
	iconPanel   // the panel beside: a frame, its right part marked off
	iconBack    // back: a chevron to the left
	iconForward // on: a chevron to the right
	iconFilter  // what shows is narrowed: three lines, each shorter
	iconDiagram // a topic's 图解: a step and the next, joined
	iconLens    // the canvas's lenses: a circle, half of it filled
	iconUp      // up: a chevron pointing up
	iconDown    // down: a chevron pointing down
	iconUndo    // undo: an arrow curving back to the left
	iconRedo    // redo: the same, to the right
	// The keys of a clip's words (cliprich.go), after the draft's.
	iconBold     // bold: a B of two bows
	iconItalic   // italic: a slanted stroke, its serifs
	iconStrike   // struck through: an S, a line across
	iconCode     // code within words: < >
	iconHeading  // a heading: an H
	iconBullets  // a list: three lines, each led by a dot
	iconTodo     // a list of things to do: a box, ticked
	iconQuote    // a quotation: two commas, raised
	iconExpand   // 展开写: two arrows out to the corners
	iconCollapse // 收起: two arrows in from them
	iconMic      // speech written down (voice.go): a microphone on its stand
	iconLock     // the vault (vault.go): a body and its shackle

	iconNone icon = -1 // no icon: a GitHub page names itself GH
)

// glyph is an icon drawn in a box of the given side, as a piece of text.
func glyph(ic icon, size float32, col style.Color) ui.Element {
	return ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).PassThrough(true).
		Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, size, ic, col) })
}

// hoverGlyph is glyph in rest's ink, and in lit's while the group round it
// is pointed at (Element.Group, GroupHover): one over the other, the
// view not made anew as the pointer comes.
func hoverGlyph(ic icon, size float32, rest, lit style.Color) ui.Element {
	return ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true)).PassThrough(true).Children(func() {
		glyph(ic, size, rest).Style(style.GroupHover(style.Opacity(0)))
		glyph(ic, size, lit).Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Opacity(0), style.GroupHover(style.Opacity(1)))
	})
}

// drawIcon draws an icon in the square of side s centered in r.
func drawIcon(p *ui.Painter, r ui.Rect, s float32, ic icon, col style.Color) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	h := s / 2
	w := max(s/9, 1.3) // the stroke
	switch ic {
	case iconMinus:
		p.Line(cx-h*0.7, cy, cx+h*0.7, cy, w, col)
	case iconPlus:
		p.Line(cx-h*0.7, cy, cx+h*0.7, cy, w, col)
		p.Line(cx, cy-h*0.7, cx, cy+h*0.7, w, col)
	case iconTarget:
		p.StrokePath(new(ui.Path).Circle(cx, cy, h*0.62), w, col)
		p.FillPath(new(ui.Path).Circle(cx, cy, h*0.2), col)
		for _, d := range [][2]float32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			p.Line(cx+d[0]*h*0.62, cy+d[1]*h*0.62, cx+d[0]*h*0.95, cy+d[1]*h*0.95, w, col)
		}
	case iconDownload:
		p.Line(cx, cy-h*0.8, cx, cy+h*0.25, w, col)
		arrow := new(ui.Path).MoveTo(cx-h*0.42, cy-h*0.12).LineTo(cx, cy+h*0.3).LineTo(cx+h*0.42, cy-h*0.12)
		p.StrokePath(arrow, w, col)
		tray := new(ui.Path).MoveTo(cx-h*0.8, cy+h*0.35).LineTo(cx-h*0.8, cy+h*0.78).LineTo(cx+h*0.8, cy+h*0.78).LineTo(cx+h*0.8, cy+h*0.35)
		p.StrokePath(tray, w, col)
	case iconBack, iconForward:
		k := float32(1)
		if ic == iconForward {
			k = -1
		}
		p.StrokePath(new(ui.Path).MoveTo(cx+k*h*0.25, cy-h*0.55).LineTo(cx-k*h*0.3, cy).LineTo(cx+k*h*0.25, cy+h*0.55), w*1.1, col)
	case iconUp, iconDown:
		k := float32(1)
		if ic == iconDown {
			k = -1
		}
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.55, cy+k*h*0.25).LineTo(cx, cy-k*h*0.3).LineTo(cx+h*0.55, cy+k*h*0.25), w*1.1, col)
	case iconUndo, iconRedo:
		k := float32(1) // undo's: the arrow at the left
		if ic == iconRedo {
			k = -1
		}
		p.StrokePath(new(ui.Path).MoveTo(cx+k*h*0.75, cy+h*0.6).
			CubeTo(cx+k*h*0.75, cy-h*0.35, cx+k*h*0.05, cy-h*0.45, cx-k*h*0.7, cy-h*0.1), w*1.05, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-k*h*0.3, cy-h*0.5).LineTo(cx-k*h*0.72, cy-h*0.1).LineTo(cx-k*h*0.28, cy+h*0.25), w*1.05, col)
	case iconSidebar, iconPanel:
		p.StrokePath(roundedRect(cx-h*0.9, cy-h*0.7, h*1.8, h*1.4, h*0.28), w, col)
		x := cx - h*0.3
		if ic == iconPanel {
			x = cx + h*0.3
		}
		p.Line(x, cy-h*0.7, x, cy+h*0.7, w, col)
	case iconPlay:
		tri := new(ui.Path).MoveTo(cx-h*0.45, cy-h*0.7).LineTo(cx+h*0.7, cy).LineTo(cx-h*0.45, cy+h*0.7).Close()
		p.FillPath(tri, col)
	case iconCheck:
		check := new(ui.Path).MoveTo(cx-h*0.55, cy+h*0.02).LineTo(cx-h*0.15, cy+h*0.42).LineTo(cx+h*0.6, cy-h*0.4)
		p.StrokePath(check, w*1.15, col)
	case iconClose:
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.55, cy-h*0.55).LineTo(cx+h*0.55, cy+h*0.55), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.55, cy+h*0.55).LineTo(cx+h*0.55, cy-h*0.55), w, col)
	case iconStar, iconStarFilled:
		star := new(ui.Path)
		for i := range 10 {
			rr := h * 0.95
			if i%2 == 1 {
				rr = h * 0.42
			}
			a := float64(i)*math.Pi/5 - math.Pi/2
			x, y := cx+rr*float32(math.Cos(a)), cy+h*0.08+rr*float32(math.Sin(a))
			if i == 0 {
				star.MoveTo(x, y)
			} else {
				star.LineTo(x, y)
			}
		}
		star.Close()
		if ic == iconStarFilled {
			p.FillPath(star, col)
		} else {
			p.StrokePath(star, w*0.9, col)
		}
	case iconMore:
		for _, dx := range []float32{-0.6, 0, 0.6} {
			p.FillPath(new(ui.Path).Circle(cx+dx*h, cy, max(w*0.85, 1.4)), col)
		}
	case iconSparkle:
		// A four-pointed star with curved sides, and a small one.
		spark := func(x, y, r float32) *ui.Path {
			k := r * 0.18
			return new(ui.Path).MoveTo(x, y-r).QuadTo(x+k, y-k, x+r, y).QuadTo(x+k, y+k, x, y+r).
				QuadTo(x-k, y+k, x-r, y).QuadTo(x-k, y-k, x, y-r).Close()
		}
		p.FillPath(spark(cx-h*0.12, cy+h*0.1, h*0.82), col)
		p.FillPath(spark(cx+h*0.62, cy-h*0.6, h*0.32), col)
	case iconShare:
		// A card with an arrow going up out of it.
		p.Line(cx, cy-h*0.85, cx, cy+h*0.25, w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.38, cy-h*0.45).LineTo(cx, cy-h*0.85).LineTo(cx+h*0.38, cy-h*0.45), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.3, cy-h*0.1).LineTo(cx-h*0.75, cy-h*0.1).LineTo(cx-h*0.75, cy+h*0.85).
			LineTo(cx+h*0.75, cy+h*0.85).LineTo(cx+h*0.75, cy-h*0.1).LineTo(cx+h*0.3, cy-h*0.1), w, col)
	case iconFolder: // a folder, as the Finder's: a tab, round corners
		x0, x1, tab, top, bot, r := cx-h*0.9, cx+h*0.9, cy-h*0.7, cy-h*0.42, cy+h*0.68, h*0.2
		f := new(ui.Path).MoveTo(x0, bot-r).LineTo(x0, tab+r).QuadTo(x0, tab, x0+r, tab).
			LineTo(cx-h*0.28, tab).QuadTo(cx-h*0.16, tab, cx-h*0.08, top).
			LineTo(x1-r, top).QuadTo(x1, top, x1, top+r).LineTo(x1, bot-r).QuadTo(x1, bot, x1-r, bot).
			LineTo(x0+r, bot).QuadTo(x0, bot, x0, bot-r).Close()
		p.StrokePath(f, w, col)
		p.Line(x0+w/2, top+h*0.16, x1-w/2, top+h*0.16, w*0.8, col)
	case iconLibrary: // books on a shelf
		p.StrokePath(roundedRect(cx-h*0.8, cy-h*0.7, h*0.42, h*1.4, h*0.08), w, col)
		p.StrokePath(roundedRect(cx-h*0.25, cy-h*0.7, h*0.42, h*1.4, h*0.08), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx+h*0.35, cy-h*0.55).LineTo(cx+h*0.68, cy-h*0.68).LineTo(cx+h*0.95, cy+h*0.62).LineTo(cx+h*0.62, cy+h*0.75).Close(), w, col)
	case iconLens: // a circle, its right half filled: one thing seen two ways
		r := h * 0.72
		const k = 0.5523 // a quarter of a circle as a curve
		p.StrokePath(new(ui.Path).Circle(cx, cy, r), w, col)
		p.FillPath(new(ui.Path).MoveTo(cx, cy-r).CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy).
			CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r).Close(), col)
	case iconDiagram: // two boxes, the second lower and further on, a line from one to the other
		p.StrokePath(roundedRect(cx-h*0.85, cy-h*0.75, h*0.9, h*0.62, h*0.14), w, col)
		p.StrokePath(roundedRect(cx-h*0.05, cy+h*0.13, h*0.9, h*0.62, h*0.14), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.4, cy-h*0.13).LineTo(cx-h*0.4, cy+h*0.44).LineTo(cx-h*0.05, cy+h*0.44), w, col)
	case iconFilter: // three lines, each shorter, about one middle
		for i, dy := range []float32{-0.6, 0, 0.6} {
			half := h * (0.85 - 0.3*float32(i))
			p.Line(cx-half, cy+dy*h, cx+half, cy+dy*h, w, col)
		}
	case iconLevels: // an outline, each row further in
		for i, dy := range []float32{-0.6, 0, 0.6} {
			x := cx - h*0.8 + float32(i)*h*0.4
			p.FillPath(new(ui.Path).Circle(x, cy+dy*h, h*0.13), col)
			p.Line(x+h*0.3, cy+dy*h, cx+h*0.85, cy+dy*h, w, col)
		}
	case iconMap: // a map's page: a rounded square, a small map in it
		p.StrokePath(roundedRect(cx-h*0.85, cy-h*0.85, h*1.7, h*1.7, h*0.38), w, col)
		p.FillPath(new(ui.Path).Circle(cx-h*0.33, cy, h*0.17), col)
		for _, dy := range []float32{-0.36, 0.36} {
			y := cy + dy*h
			p.StrokePath(new(ui.Path).MoveTo(cx-h*0.2, cy).CubeTo(cx, cy, cx-h*0.02, y, cx+h*0.18, y).
				LineTo(cx+h*0.42, y), w*0.85, col)
		}
	case iconText:
		p.StrokePath(roundedRect(cx-h*0.7, cy-h*0.85, h*1.4, h*1.7, h*0.22), w, col)
		for i, f := range []float32{-0.35, 0, 0.35} {
			end := cx + h*0.35
			if i == 2 {
				end = cx + h*0.05
			}
			p.StrokePath(new(ui.Path).MoveTo(cx-h*0.35, cy+f*h).LineTo(end, cy+f*h), w*0.9, col)
		}
	case iconLink:
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.05, cy-h*0.25).LineTo(cx-h*0.45, cy+h*0.15).
			CubeTo(cx-h*0.75, cy+h*0.45, cx-h*0.45, cy+h*0.95, cx-h*0.12, cy+h*0.62).LineTo(cx+h*0.05, cy+h*0.45), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx+h*0.05, cy+h*0.25).LineTo(cx+h*0.45, cy-h*0.15).
			CubeTo(cx+h*0.75, cy-h*0.45, cx+h*0.45, cy-h*0.95, cx+h*0.12, cy-h*0.62).LineTo(cx-h*0.05, cy-h*0.45), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.22, cy+h*0.22).LineTo(cx+h*0.22, cy-h*0.22), w, col)
	case iconMic:
		p.StrokePath(roundedRect(cx-h*0.3, cy-h*0.9, h*0.6, h*1.1, h*0.3), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.65, cy-h*0.15).CubeTo(cx-h*0.65, cy+h*0.75, cx+h*0.65, cy+h*0.75, cx+h*0.65, cy-h*0.15), w, col)
		p.Line(cx, cy+h*0.52, cx, cy+h*0.9, w, col)
	case iconImage:
		p.StrokePath(roundedRect(cx-h*0.85, cy-h*0.7, h*1.7, h*1.4, h*0.22), w, col)
		p.FillPath(new(ui.Path).Circle(cx+h*0.35, cy-h*0.25, h*0.15), col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.85, cy+h*0.45).LineTo(cx-h*0.3, cy-h*0.05).LineTo(cx+h*0.15, cy+h*0.35).
			LineTo(cx+h*0.4, cy+h*0.15).LineTo(cx+h*0.85, cy+h*0.5), w, col)
	case iconFile:
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.65, cy-h*0.85).LineTo(cx+h*0.2, cy-h*0.85).LineTo(cx+h*0.65, cy-h*0.4).
			LineTo(cx+h*0.65, cy+h*0.85).LineTo(cx-h*0.65, cy+h*0.85).Close(), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx+h*0.2, cy-h*0.85).LineTo(cx+h*0.2, cy-h*0.4).LineTo(cx+h*0.65, cy-h*0.4), w*0.9, col)
	case iconTag:
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.75, cy-h*0.75).LineTo(cx+h*0.05, cy-h*0.75).LineTo(cx+h*0.8, cy).
			LineTo(cx+h*0.05, cy+h*0.75).LineTo(cx-h*0.75, cy+h*0.75).Close(), w, col)
		p.FillPath(new(ui.Path).Circle(cx-h*0.35, cy-h*0.35, h*0.14), col)
	case iconClip:
		// Drawn upright and turned 40° to the right.
		sin, cos := float32(math.Sin(40*math.Pi/180)), float32(math.Cos(40*math.Pi/180))
		pt := func(x, y float32) (float32, float32) { return cx + h*(x*cos-y*sin), cy + h*(x*sin+y*cos) }
		path := new(ui.Path)
		path.MoveTo(pt(0.32, -0.25))
		path.LineTo(pt(0.32, 0.5))
		x1, y1 := pt(0.32, 0.95)
		x2, y2 := pt(-0.32, 0.95)
		x3, y3 := pt(-0.32, 0.5)
		path.CubeTo(x1, y1, x2, y2, x3, y3)
		path.LineTo(pt(-0.32, -0.55))
		x1, y1 = pt(-0.32, -0.95)
		x2, y2 = pt(0.12, -0.95)
		x3, y3 = pt(0.12, -0.55)
		path.CubeTo(x1, y1, x2, y2, x3, y3)
		path.LineTo(pt(0.12, 0.4))
		p.StrokePath(path, w, col)
	case iconCloud:
		by := cy + h*0.5
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.45, by).
			CubeTo(cx-h*1.0, by, cx-h*1.0, cy-h*0.2, cx-h*0.5, cy-h*0.12).
			CubeTo(cx-h*0.42, cy-h*0.8, cx+h*0.38, cy-h*0.8, cx+h*0.42, cy-h*0.18).
			CubeTo(cx+h*1.0, cy-h*0.18, cx+h*1.0, by, cx+h*0.45, by).Close(), w, col)
	case iconSend:
		p.FillPath(new(ui.Path).MoveTo(cx-h*0.8, cy-h*0.7).LineTo(cx+h*0.85, cy).LineTo(cx-h*0.8, cy+h*0.7).
			LineTo(cx-h*0.5, cy+h*0.08).LineTo(cx+h*0.15, cy).LineTo(cx-h*0.5, cy-h*0.08).Close(), col)
	case iconSearch:
		p.StrokePath(new(ui.Path).Circle(cx-h*0.15, cy-h*0.15, h*0.55), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx+h*0.25, cy+h*0.25).LineTo(cx+h*0.8, cy+h*0.8), w*1.1, col)
	case iconBold, iconItalic, iconStrike, iconCode, iconHeading, iconBullets, iconTodo, iconQuote, iconExpand, iconCollapse:
		drawWordIcon(p, cx, cy, h, w, ic, col)
	case iconLock:
		// The draft's 16: a body of 10 by 7 at 3,7, its shackle 2.5 round.
		p.StrokePath(roundedRect(cx-h*0.62, cy-h*0.12, h*1.24, h*0.88, h*0.25), w, col)
		p.StrokePath(new(ui.Path).MoveTo(cx-h*0.31, cy-h*0.12).LineTo(cx-h*0.31, cy-h*0.38).
			CubeTo(cx-h*0.31, cy-h*0.8, cx+h*0.31, cy-h*0.8, cx+h*0.31, cy-h*0.38).LineTo(cx+h*0.31, cy-h*0.12), w, col)
	case iconPencil:
		body := new(ui.Path).MoveTo(cx-h*0.7, cy+h*0.7).LineTo(cx-h*0.6, cy+h*0.3).LineTo(cx+h*0.35, cy-h*0.65).
			LineTo(cx+h*0.7, cy-h*0.3).LineTo(cx-h*0.25, cy+h*0.65).Close()
		p.StrokePath(body, w*0.9, col)
		p.StrokePath(new(ui.Path).MoveTo(cx+h*0.15, cy-h*0.45).LineTo(cx+h*0.5, cy-h*0.1), w*0.9, col)
	}
}

// drawWordIcon draws the keys of words, in the draft's box of 24 (its
// 4 to 20 as the other icons' 0.85 of h about the middle).
func drawWordIcon(p *ui.Painter, cx, cy, h, w float32, ic icon, col style.Color) {
	k := h * 0.85 / 8
	x := func(v float32) float32 { return cx + (v-12)*k }
	y := func(v float32) float32 { return cy + (v-12)*k }
	line := func(x1, y1, x2, y2 float32) { p.Line(x(x1), y(y1), x(x2), y(y2), w, col) }
	poly := func(pts ...float32) {
		path := new(ui.Path).MoveTo(x(pts[0]), y(pts[1]))
		for i := 2; i+1 < len(pts); i += 2 {
			path.LineTo(x(pts[i]), y(pts[i+1]))
		}
		p.StrokePath(path, w, col)
	}
	switch ic {
	case iconBold: // two bows on a stem, as the draft's arcs
		bow := func(top, bottom, right float32) {
			r := (bottom - top) / 2
			p.StrokePath(new(ui.Path).MoveTo(x(7), y(top)).LineTo(x(right), y(top)).
				CubeTo(x(right+r*4/3), y(top), x(right+r*4/3), y(bottom), x(right), y(bottom)).LineTo(x(7), y(bottom)).Close(), w*1.1, col)
		}
		bow(5, 12, 13)
		bow(12, 19, 14)
	case iconItalic:
		line(14, 5, 10, 19)
		line(10, 5, 17, 5)
		line(7, 19, 14, 19)
	case iconStrike:
		line(5, 12, 19, 12)
		p.StrokePath(new(ui.Path).MoveTo(x(16), y(7.5)).CubeTo(x(15), y(6), x(13.6), y(5), x(12), y(5)).
			CubeTo(x(9.5), y(5), x(8), y(6.4), x(8), y(8.2)), w, col)
		p.StrokePath(new(ui.Path).MoveTo(x(8), y(16.5)).CubeTo(x(9), y(18), x(10.4), y(19), x(12), y(19)).
			CubeTo(x(14.5), y(19), x(16), y(17.6), x(16), y(15.8)), w, col)
	case iconCode:
		poly(9, 8, 5, 12, 9, 16)
		poly(15, 8, 19, 12, 15, 16)
	case iconHeading:
		line(6, 5, 6, 19)
		line(18, 5, 18, 19)
		line(6, 12, 18, 12)
	case iconBullets:
		for _, v := range []float32{7, 12, 17} {
			line(9, v, 20, v)
			p.FillPath(new(ui.Path).Circle(x(5), y(v), w*0.8), col)
		}
	case iconTodo:
		p.StrokePath(roundedRect(x(4), y(4), 16*k, 16*k, 4*k), w, col)
		poly(8.5, 12.5, 11, 15, 15.5, 10)
	case iconQuote:
		for _, d := range []float32{0, 7} {
			p.StrokePath(new(ui.Path).MoveTo(x(7+d), y(7)).LineTo(x(11+d), y(7)).LineTo(x(11+d), y(11)).
				CubeTo(x(11+d), y(14), x(9.5+d), y(16), x(7+d), y(17)), w, col)
		}
	case iconExpand:
		poly(14, 4, 20, 4, 20, 10)
		poly(10, 20, 4, 20, 4, 14)
		line(20, 4, 13, 11)
		line(4, 20, 11, 13)
	case iconCollapse:
		poly(4, 14, 10, 14, 10, 20)
		poly(20, 10, 14, 10, 14, 4)
		line(10, 14, 4, 20)
		line(14, 10, 20, 4)
	}
}

// iconButton is a button showing an icon, centered, with a tooltip; a
// button not enabled is dimmed, and its clicks are to be ignored.
func iconButton(ic icon, label, tip string, size float32, enabled bool) ui.Element {
	return iconButtonInk(ic, label, tip, size, enabled, keyInk)
}

// keyInk is an icon key's ink at rest: the text's, quieted, as everything
// at rest is (0.116.1, 克制的科技感 everywhere); under the pointer the
// accent's. Full black, the small keys stood out of the words they were
// beside.
var keyInk = style.Palette.Text.Alpha(0.66)

// iconButtonInk is iconButton with its icon at rest in ink: the muted one
// of a part's head beside its small name (treeHead), which the text's
// black stood out of.
func iconButtonInk(ic icon, label, tip string, size float32, enabled bool, ink style.Color) ui.Element {
	// Round, as the keys of words are pills; it lights up under the
	// pointer and gives when pressed.
	b := ui.Box().Key(label).Style(style.Width(size), style.Height(size)).Style(style.Radius(radiusPill), style.NoShrink(true), style.Background(style.Palette.
		Text.Alpha(0))).Label(label).Tooltip(tip)

	hoverLook(b)
	col := ink
	var pt *pointer
	if !enabled {
		// Off, as it looks: a screen reader and a finger's tap are told so
		// (撤销 with nothing to undo was a key that did nothing, the taps'
		// sweep, 0.117.3); its faded ink is the look, not a half opacity.
		col = style.Palette.Text.Alpha(0.3)
		b.Disabled(true).DimDisabled(false)
	} else { // a breath of the accent, the icon in it (0.114)
		b.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.09))), style.Pressed(style.Background(style.Palette.Accent.Alpha(0.16))))
		pt = pointedAt(b)
		b.Style(style.Cursor(style.CursorPointer))
		press(b, 0.92)
	}
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		ink := col
		if pt != nil && (pt.hot || pt.down) {
			ink = style.Palette.Accent
		}
		drawIcon(p, r, size*0.5, ic, ink)
	})
	return b
}

// taskCheck is a task's check box: empty in the color of its status, half
// filled while in progress, dashed while an idea, checked when done. A
// click marks it done, or not done again.
func (a *app) taskCheck(n *model.Node, size float32) ui.Element {
	task := n.Task
	done := task.Status == model.StatusDone
	tip := a.taskSummary(task) + "\n标为完成"
	label := "完成任务 " + n.Title
	if done {
		tip, label = a.taskSummary(task)+"\n标为未完成", "取消完成 "+n.Title
	}
	// On a phone it takes a finger's tap round it, its look the same:
	// a box of 15 was a tap missed (the taps' sweep, 0.108.11).
	pad := float32(0)
	if narrowLayout {
		pad = max((32-size)/2, 0)
	}
	b := ui.Box().Key("task-check").Style(style.Width(size+2*pad), style.Height(size+2*pad)).Style(style.Margin(-pad), style.NoShrink(true), style.Cursor(style.CursorPointer)).Label(label)
	if a.mode != viewMap || a.libOpen {
		// On the canvas, the tip's dark box would sit on the topic's, the
		// central one's as dark: the panel says the state there.
		b.Tooltip(tip)
	}
	pt := pointedAt(b)
	b.OnClick(func() {
		id := n.ID
		a.later(func() {
			if node := a.file.Node(id); node != nil && node.Task != nil {
				if node.Task.Status == model.StatusDone {
					a.setStatus(node, model.StatusTodo)
				} else {
					a.setStatus(node, model.StatusDone)
				}
			}
		})
	})
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		r = ui.Rect{X: r.X + pad, Y: r.Y + pad, W: r.W - 2*pad, H: r.H - 2*pad}
		// The status's progress marker, as the markers draw it.
		p.Fill(r, style.Palette.Background, r.W/2)
		drawMarker(p, r, statusMarker(task.Status))
		if pt.hot && task.Status != model.StatusDone { // a hint of the check a click makes
			drawIcon(p, r, size*0.7, iconCheck, style.Hex("#4FA374").Alpha(0.6))
		}
	})
	return b
}

// statusMarker is the progress marker a status shows as: the empty circle
// for an idea, the start's for one to do, a sixth for one under way, the
// check for one done.
func statusMarker(s model.Status) string {
	switch s {
	case model.StatusIdea:
		return "task:idea"
	case model.StatusDoing:
		return "task:1"
	case model.StatusDone:
		return "task:6"
	}
	return "task:0"
}

// statusIcon shows a status as its marker.
func statusIcon(s model.Status, size float32) ui.Element {
	return ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) { drawMarker(p, r, statusMarker(s)) })
}

// roundedRect is the path of a rectangle with rounded corners.
func roundedRect(x, y, w, h, r float32) *ui.Path {
	r = min(r, w/2, h/2)
	return new(ui.Path).MoveTo(x+r, y).LineTo(x+w-r, y).QuadTo(x+w, y, x+w, y+r).
		LineTo(x+w, y+h-r).QuadTo(x+w, y+h, x+w-r, y+h).LineTo(x+r, y+h).QuadTo(x, y+h, x, y+h-r).
		LineTo(x, y+r).QuadTo(x, y, x+r, y).Close()
}

// noteMark is the mark of a node with a note: hovering shows the note,
// and a click opens it to edit, in a popover by the node.
func (a *app) noteMark(n *model.Node, size float32, col style.Color) {
	c := ui.Current()
	t := themeNow(c)
	mark := ui.Box().Key("note-mark").Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Radius(4), style.Cursor(style.CursorPointer)).Label("编辑备注")
	hover := hovered(mark)
	mark.Style(style.Hover(style.Background(col.Alpha(0.15))))
	// A few lines, lightly: it says there is a note, no more.
	mark.Draw(func(p *ui.Painter, r ui.Rect) {
		ink, w := col.Alpha(0.7), max(size/11, 1)
		for i, k := range []float32{0.62, 0.62, 0.36} {
			y := r.Y + r.H*(0.3+0.2*float32(i))
			p.Line(r.X+r.W*0.19, y, r.X+r.W*(0.19+k), y, w, ink)
		}
	})
	mark.OnClick(func() {
		a.noteEditing = n.ID
		nudge()
	})
	if hover && a.noteEditing != n.ID {
		ui.PopoverBase(mark, ui.NewSignal(true), func(panel ui.Element) {
			lifted(panel.Key("note-peek").Style(style.Padding(14, 16)).Style(style.Radius(14)).Style(style.Background(cardColor(t))), t).
				Style(style.Width(320)).PassThrough(true).Children(func() {
				ui.Text("备注").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
				note := notePictureMark.ReplaceAllString(n.Note, "［图片］")
				if r := []rune(note); len(r) > 600 {
					note = string(r[:600]) + "…"
				}
				markdownView(note, 13)
			})
		})

	}
}

// notePopover edits a node's note by the node, each change a step of the
// history, as in the panel.
func (a *app) notePopover(anchor ui.Element, n *model.Node) {
	c := ui.Current()
	t := themeNow(c)
	open := ui.NewSignal(true)
	ui.Effect(func() {
		if !open.Get() {
			a.noteEditing = ""
			nudge()
		}
	})
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		lifted(panel.Key("note-edit").Style(style.Padding(14)).Style(style.Radius(14)).Style(style.Background(cardColor(t))), t).
			Style(style.Width(380), style.Gap(8)).Children(func() {
			// The head and 完成 leave the focus in the editor as they are
			// pressed: its going would make the topic, and this popover,
			// anew between the press and the release, and the click be
			// lost (0.120.1, the user's: 完成 did nothing).
			ui.Row().Style(style.Align(style.Center)).KeepFocus().Children(func() {
				ui.Text("备注 · "+n.Title).Style(style.FontSize(12), style.FontWeight(style.Bold), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0))
				ui.Text("# 标题  - 列表  **粗体**").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.Margin(0, 6, 0, 0))
				a.notePictureButton("popover", n)
			})
			in := a.noteEditor("popover", n, 14, "实现要点、决策、注意事项…").AutoFocus().Style(style.MinHeight(90), style.MaxHeight(360))
			in.OnShortcut(0, ui.KeyEscape, func() { open.Set(false) })
			in.OnShortcut(ui.Cmd, ui.KeyEnter, func() { open.Set(false) })
			ui.Row().Children(func() {
				ui.Spacer()
				inkButton("完成", true).KeepFocus().OnClick(func() {
					open.Set(false)
				})
			})
		})
	})
}

// drawRailMap draws a map's icon in the square of side s centered in r,
// in col, its topic filled in col too, lightly: a topic, and two branches
// ending in topics, in lines of one weight with round ends on a 24 grid.
// It is what is left of the rail's set, the places' icons being Kubai's
// since (kubai.go).
func drawRailMap(p *ui.Painter, r ui.Rect, s float32, col style.Color) {
	k := s / 24
	ox, oy := r.X+(r.W-s)/2, r.Y+(r.H-s)/2
	x := func(v float32) float32 { return ox + v*k }
	y := func(v float32) float32 { return oy + v*k }
	w := 1.9 * k
	line := func(path *ui.Path) { p.StrokePath(path, w, col) }
	p.FillPath(new(ui.Path).Circle(x(6.6), y(12), 3.6*k), col.Alpha(0.22))
	line(new(ui.Path).Circle(x(6.6), y(12), 3.6*k))
	line(new(ui.Path).MoveTo(x(10.2), y(12)).CubeTo(x(13.5), y(12), x(12.5), y(6), x(16.2), y(6)))
	line(new(ui.Path).MoveTo(x(10.2), y(12)).CubeTo(x(13.5), y(12), x(12.5), y(18), x(16.2), y(18)))
	line(new(ui.Path).Circle(x(18.6), y(6), 2.4*k))
	line(new(ui.Path).Circle(x(18.6), y(18), 2.4*k))
}
