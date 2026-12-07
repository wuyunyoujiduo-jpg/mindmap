package main

import (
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
func (a *app) structureRoom(c *ui.Context, room float32) {
	ui.Row(c.Key("structure-room")).Height(30).Padding(0, 10, 0, 9).Gap(7).AlignItems(ui.Center).Shrink(0).Opacity(0).PassThrough().Children(func() {
		ui.Box(c).Size(22, 14).Shrink(0).PassThrough()
		if !structureBare(room) {
			ui.Text(c, a.structureLabel(room < 900)).FontSize(textSmall).NoWrap().PassThrough()
		}
		chevron(c, c.Theme().TextMuted)
	})
}

// structurePicker is the toolbar's button that chooses the canvas's
// structure, from pictures of each, and its colors; in less room it says
// the structure alone, and in less yet only draws it.
func (a *app) structurePicker(c *ui.Context, room float32) {
	t := c.Theme()
	// A key as the others of the bar: the structure drawn small, its name,
	// and the chevron of what opens.
	btn := key(ui.Row(c.Key("structure")).Height(30).Padding(0, 10, 0, 9).Gap(7).Radius(radiusPill).AlignItems(ui.Center).Shrink(0).
		Cursor(ui.CursorPointer).Label("结构").Tooltip("换这个画布的结构（思维导图、逻辑图…）和配色"), t)
	if a.structureOpen {
		btn.Background(t.Text.Alpha(0.1))
	}
	if btn.Clicked() {
		a.structureOpen = !a.structureOpen
	}
	btn.Children(func() {
		s := a.doc.Structure
		ui.Box(c).Size(22, 14).Shrink(0).PassThrough().Draw(func(p *ui.Painter, r ui.Rect) { drawStructureIcon(p, r, s, t.TextMuted) })
		if !structureBare(room) {
			ui.Text(c, a.structureLabel(room < 900)).FontSize(textSmall).NoWrap().PassThrough()
		}
		chevron(c, t.TextMuted)
	})
	ui.Popover(c, btn, &a.structureOpen, func() {
		sectionHeader(c, "结构").Margin(4, 6, 2)
		ui.Grid(c).Columns(3).Gap(8).Padding(4).Children(func() {
			for _, st := range model.Structures {
				card := ui.Column(c.Key(string(st))).Gap(6).Padding(8).Radius(8).
					Border(1, t.Border).Cursor(ui.CursorPointer).Label(st.Label())
				if st == a.doc.Structure {
					card.Border(2, t.Accent)
				} else if card.Hovered() {
					card.Background(t.SurfaceHover)
				}
				if card.Clicked() {
					a.structureOpen = false
					a.setStructure(st)
				}
				card.Children(func() {
					ui.Box(c).Size(120, 72).Draw(func(p *ui.Painter, r ui.Rect) {
						drawStructureIcon(p, r, st, t.TextMuted)
					})
					ui.Text(c, st.Label()).FontSize(12).TextAlign(ui.Center)
				})
			}
		})
		// The colors of the branches, a scheme a chip: its first colors and
		// its name.
		sectionHeader(c, "配色").Margin(8, 6, 2)
		ui.Row(c).Gap(6).Wrap().GapY(6).Padding(4).MaxWidth(430).Children(func() {
			for _, sc := range schemes {
				chip := ui.Row(c.Key("scheme:"+sc.id)).Height(30).Padding(0, 10, 0, 8).Gap(6).Radius(8).AlignItems(ui.Center).
					Border(1, t.Border).Cursor(ui.CursorPointer).Label("配色 " + sc.name)
				if sc.id == schemeOf(a.doc.Style.Scheme).id {
					chip.Border(2, t.Accent)
				} else if chip.Hovered() {
					chip.Background(t.SurfaceHover)
				}
				if chip.Clicked() {
					id := sc.id
					a.later(func() { a.setScheme(id) })
				}
				chip.Children(func() {
					ui.Row(c).Gap(2).PassThrough().Children(func() {
						for i := range 4 {
							ui.Box(c).Size(9, 9).Radius(5).Background(ui.Hex(sc.colors[i]))
						}
					})
					ui.Text(c, sc.name).FontSize(textSmall).PassThrough()
				})
			}
		})
		ui.Row(c).Gap(4).Padding(6, 4, 2).Children(func() {
			if ghostButton(c, "画布", "分支线、字体、背景等更多画布设置").Clicked() {
				a.structureOpen = false
				a.panelOn(tabCanvas)
			}
			if ghostButton(c, "演说", "演说模式的幻灯片和讲稿").Clicked() {
				a.structureOpen = false
				a.panelOn(tabPresent)
			}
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
func drawStructureIcon(p *ui.Painter, r ui.Rect, s model.Structure, col ui.Color) {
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
	drawEdges(p, lr, s, ox, oy, z, 1.5, ui.Rect{}, func(string) ui.Color { return col })
	for id, b := range lr.Boxes {
		box := ui.Rect{X: ox + b.X*z, Y: oy + b.Y*z, W: b.W * z, H: b.H * z}
		if id == pic.root {
			p.Fill(box, col, 3)
		} else {
			p.Stroke(box, col, 3, 1)
		}
	}
}
