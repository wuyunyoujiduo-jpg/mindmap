package main

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// structureLabel is what the structure's key says: the structure, and
// with room its colors.
func (a *app) structureLabel(short bool) string {
	if short {
		return a.doc.Structure.Label()
	}
	return a.doc.Structure.Label() + " · " + schemeOf(a.doc.Style.Scheme).name + "配色"
}

// structureBare tells whether the structure's key is its drawing alone:
// in a bar with no room for its name beside the views' tabs.
func structureBare(room float32) bool { return room < 700 }

// structureRoom keeps the structure's key its room in the views that have
// none: unseen, and as wide. Without it the bar's other keys, and at a
// narrower window the views' tabs, moved as the view was changed.
func (a *app) structureRoom(room float32) {
	ui.Row().Key("structure-room").Style(style.Height(30), style.Padding(0, 10, 0, 9), style.Gap(7), style.Align(style.Center), style.NoShrink(true), style.Opacity(0)).PassThrough(true).Children(func() {
		ui.Box().Style(style.Width(22), style.Height(14)).Style(style.NoShrink(true)).PassThrough(true)
		if !structureBare(room) {
			ui.Text(a.structureLabel(room < 900)).Style(style.FontSize(textSmall), style.NoWrap(true)).PassThrough(true)
		}
		chevron(style.Palette.TextMuted)
	})
}

// structurePicker is the toolbar's button that chooses the canvas's
// structure, from pictures of each, and its colors; in less room it says
// the structure alone, and in less yet only draws it.
func (a *app) structurePicker(room float32) {
	defer wrote(inMap)
	c := ui.Current()
	t := themeNow(c)
	// A key as the others of the bar: the structure drawn small, its name,
	// and the chevron of what opens.
	btn := key(ui.Row().Key("structure").Style(style.Height(30), style.Padding(0, 10, 0, 9), style.Gap(7), style.Radius(radiusPill), style.Align(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer)).Label("结构").Tooltip("换这个画布的结构（思维导图、逻辑图…）和配色"), t)
	if a.structureOpen {
		btn.Style(style.Background(style.Palette.Text.Alpha(0.1)))
	}
	btn.OnClick(func() {
		defer wrote(inMap)
		a.structureOpen = !a.structureOpen
	})
	btn.Children(func() {
		s := a.doc.Structure
		ui.Box().Style(style.Width(22), style.Height(14)).Style(style.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) { drawStructureIcon(p, r, s, style.Palette.TextMuted) })
		if !structureBare(room) {
			ui.Text(a.structureLabel(room < 900)).Style(style.FontSize(textSmall), style.NoWrap(true)).PassThrough(true)
		}
		chevron(style.Palette.TextMuted)
	})
	ui.Popover(btn, bind(&a.structureOpen), func(panel ui.Element) {
		observed(panel)
		sectionHeader("结构").Style(style.Margin(4, 6, 2))
		ui.Box().Style(style.Columns(style.Repeat(3, style.Fr(1))), style.Gap(8), style.Padding(4)).Children(func() {
			for _, st := range model.Structures {
				card := ui.Column().Key(string(st)).Style(style.Gap(6), style.Padding(8), style.Radius(8), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.Cursor(style.CursorPointer)).Label(st.Label())
				if st == a.doc.Structure {
					card.Style(style.BorderWidth(2), style.BorderColor(style.Palette.Accent))
				} else {
					card.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
				}
				card.OnClick(func() {
					defer wrote(inMap)
					defer touch()
					a.structureOpen = false
					a.setStructure(st)
				})
				card.Children(func() {
					ui.Box().Style(style.Width(120), style.Height(72)).Draw(func(p *ui.Painter, r ui.Rect) {
						drawStructureIcon(p, r, st, style.Palette.TextMuted)
					})
					ui.Text(st.Label()).Style(style.FontSize(12), style.TextAlign(style.Center))
				})
			}
		})
		// The colors of the branches, a scheme a chip: its first colors and
		// its name.
		sectionHeader("配色").Style(style.Margin(8, 6, 2))
		ui.Row().Style(style.Gap(6), style.Wrap(true), style.GapY(6), style.Padding(4), style.MaxWidth(430)).Children(func() {
			for _, sc := range schemes {
				chip := ui.Row().Key("scheme:"+sc.id).Style(style.Height(30), style.Padding(0, 10, 0, 8), style.Gap(6), style.Radius(8), style.Align(style.Center), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.Cursor(style.CursorPointer)).Label("配色 " + sc.name)
				if sc.id == schemeOf(a.doc.Style.Scheme).id {
					chip.Style(style.BorderWidth(2), style.BorderColor(style.Palette.Accent))
				} else {
					chip.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
				}
				chip.OnClick(func() {
					id := sc.id
					a.later(func() { a.setScheme(id) })
				})
				chip.Children(func() {
					ui.Row().Style(style.Gap(2)).PassThrough(true).Children(func() {
						for i := range 4 {
							ui.Box().Style(style.Width(9), style.Height(9)).Style(style.Radius(5), style.Background(style.Hex(sc.colors[i])))
						}
					})
					ui.Text(sc.name).Style(style.FontSize(textSmall)).PassThrough(true)
				})
			}
		})
		ui.Row().Style(style.Gap(4)).Style(style.Padding(6, 4, 2)).Children(func() {
			ghostButton("画布", "分支线、字体、背景等更多画布设置").OnClick(func() {
				defer wrote(inMap)
				defer touch()
				a.structureOpen = false
				a.panelOn(tabCanvas)
			})
			ghostButton("演说", "演说模式的幻灯片和讲稿").OnClick(func() {
				defer wrote(inMap)
				defer touch()
				a.structureOpen = false
				a.panelOn(tabPresent)
			})
		})
	})
}

// structurePics are the structures' little pictures, as laid out.
var structurePics = map[model.Structure]structurePic{}

type structurePic struct {
	root string
	laid layout.Result
}

// drawStructureIcon draws a small picture of a structure: a root and four
// branches, joined as the structure joins them.
func drawStructureIcon(p *ui.Painter, r ui.Rect, s model.Structure, col style.Color) {
	pic, ok := structurePics[s]
	if !ok { // laid out once of each structure, not at every paint of it
		d := model.New("")
		for range 4 {
			d.AddChild(d.Root.ID, "")
		}
		measure := func(_ *model.Node, depth int) (float32, float32) {
			if depth == 0 {
				return 30, 12
			}
			return 22, 8
		}
		o := layoutOptions(s)
		o.Margin, o.GapX, o.GapY = 0, 14, 5
		pic = structurePic{d.Root.ID, layout.Compute(d, measure, o)}
		structurePics[s] = pic
	}
	lr := pic.laid
	z := min(r.W/lr.Width, r.H/lr.Height)
	ox := r.X + (r.W-lr.Width*z)/2
	oy := r.Y + (r.H-lr.Height*z)/2
	drawEdges(p, lr, s, ox, oy, z, 1.5, ui.Rect{}, func(string) style.Color { return col })
	for id, b := range lr.Boxes {
		box := ui.Rect{X: ox + b.X*z, Y: oy + b.Y*z, W: b.W * z, H: b.H * z}
		if id == pic.root {
			p.Fill(box, col, 3)
		} else {
			p.Border(box, col, 1, 3)
		}
	}
}
