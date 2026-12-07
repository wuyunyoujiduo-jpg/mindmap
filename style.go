package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// scheme is a color scheme: a color for each main branch, in turn, and the
// central topic's.
type scheme struct {
	id, name string
	colors   []string
	root     string
}

// schemes are the color schemes a canvas can take; the first is the
// default.
var schemes = []scheme{
	{"", "明亮", []string{"#E8684A", "#3DAA7D", "#E8A13A", "#3B8FE0", "#8B6FE0", "#D95C8C"}, "#1C1B1A"},
	{"quiet", "素雅", []string{"#D9776B", "#D49A52", "#6BAE8C", "#4FA3A8", "#6B8FD6", "#9B7FCF"}, "#2B2D31"},
	{"dawn", "晨曦", []string{"#F76D6D", "#FFA45B", "#7ECC9B", "#6FD3CB", "#68BFF2", "#D88BEA"}, "#1F1F1F"},
	{"classic", "经典", []string{"#3B82F6", "#10B981", "#F59E0B", "#EC4899", "#8B5CF6", "#06B6D4"}, "#111827"},
	{"ocean", "海洋", []string{"#0EA5E9", "#2563EB", "#06B6D4", "#0284C7", "#38BDF8", "#1D4ED8"}, "#0C4A6E"},
	{"forest", "森林", []string{"#16A34A", "#65A30D", "#059669", "#84CC16", "#0D9488", "#4D7C0F"}, "#14532D"},
	{"sunset", "暖阳", []string{"#F97316", "#EF4444", "#F59E0B", "#EC4899", "#FB7185", "#D97706"}, "#7C2D12"},
	{"candy", "糖果", []string{"#F472B6", "#A78BFA", "#60A5FA", "#34D399", "#FBBF24", "#FB7185"}, "#4C1D95"},
	{"business", "商务", []string{"#334155", "#1E40AF", "#0F766E", "#475569", "#1D4ED8", "#155E75"}, "#0F172A"},
}

func schemeOf(id string) scheme {
	for _, s := range schemes {
		if s.id == id {
			return s
		}
	}
	return schemes[0]
}

// singleColors are the colors offered for branches of one color.
var singleColors = []string{"#F76D6D", "#FFA45B", "#E9B308", "#22B573", "#4F86F7", "#7C5CE0", "#8E8E93"}

// fonts are the families offered for a canvas, by their names in the UI.
var fonts = []struct{ family, name string }{
	{"", "默认"},
	{"PingFang SC", "苹方"},
	{"Hiragino Sans GB", "冬青黑体"},
	{"Songti SC", "宋体"},
	{"Kaiti SC", "楷体"},
	{"Yuanti SC", "圆体"},
	{"Helvetica Neue", "Helvetica"},
	{"Menlo", "Menlo（等宽）"},
}

// fontsHere are the font families this computer has (ui.FontFamilies),
// read once, away from the window's work. A canvas's font is drawn with
// only where it is here: asked for by name, a family macOS has to download
// first (楷体 is one, Kaiti SC) held the text in CoreText until it came,
// which on CI's Mac was never (TestCanvasStyle, 0.112); a map synced from
// a Mac to Windows names fonts Windows has not. Until the list is read, a
// canvas is drawn with the default.
var fontsHere struct {
	once  sync.Once
	ready atomic.Bool
	names map[string]bool
}

// fontHere tells whether this computer has a font family.
func fontHere(family string) bool {
	fontsHere.once.Do(func() {
		go func() {
			names := map[string]bool{}
			for _, f := range ui.FontFamilies() {
				names[strings.ToLower(f.Name)] = true
			}
			fontsHere.names = names
			fontsHere.ready.Store(true)
		}()
	})
	return fontsHere.ready.Load() && fontsHere.names[strings.ToLower(family)]
}

// drawnFont is the family a canvas's text is drawn in: the one chosen
// where this computer has it, else the default ("").
func drawnFont(family string) string {
	if family == "" || !fontHere(family) {
		return ""
	}
	return family
}

// lines are the widths offered for branches.
var lines = []struct {
	id, name string
	width    float32
}{
	{"thin", "细", 1},
	{"", "默认", 1.8},
	{"thick", "粗", 2.6},
	{"bolder", "特粗", 4},
}

// look is a canvas's style, resolved to what the canvas draws with.
type look struct {
	style  model.CanvasStyle
	scheme scheme
	line   float32
}

func lookOf(s model.CanvasStyle) look {
	l := look{style: s, scheme: schemeOf(s.Scheme), line: 1.8}

	for _, w := range lines {
		if w.id == s.Line {
			l.line = w.width
		}
	}
	return l
}

// branch is the color of the main branch at index i and everything on it.
func (l look) branch(i int) mygostyle.Color {
	if l.style.SingleColor {
		if l.style.Color != "" {
			return mygostyle.Hex(l.style.Color)
		}
		return mygostyle.Hex(l.scheme.colors[0])
	}
	return mygostyle.Hex(l.scheme.colors[i%len(l.scheme.colors)])
}

// root is the central topic's fill.
func (l look) root(t *ui.Theme) mygostyle.Color {
	if t.Dark {
		return mygostyle.Hex("#F2F2F2")
	}
	return mygostyle.Hex(l.scheme.root)
}

// textOn is a text color that reads on the fill.
func textOn(fill mygostyle.Color) mygostyle.Color {
	c := fill.SRGB()
	if (0.299*float32(c.R)+0.587*float32(c.G)+0.114*float32(c.B))/255 > 0.62 {
		return mygostyle.Hex("#1F2329")
	}
	return mygostyle.Hex("#FFFFFF")
}

// setStyle changes the shown canvas's style, as one step of the history
// for each control.
func (a *app) setStyle(key string, fn func(s *model.CanvasStyle)) {
	d := a.doc
	a.mutate("style:"+key+":"+d.ID, func() { fn(&d.Style) })
}

// setScheme gives the canvas shown a color scheme, its branches each a
// color of it: a scheme chosen for a canvas of one color would have
// changed the middle and nothing else. The one rule of both places a
// scheme is chosen in, the canvas's column and the bar's popover, which
// had each its own.
func (a *app) setScheme(id string) {
	a.setStyle("scheme", func(s *model.CanvasStyle) { s.Scheme, s.SingleColor = id, false })
}

// canvasPanel is the panel's 画布 tab: the shown canvas's structure,

// color scheme, font and branches.
func (a *app) canvasPanel() {
	c := ui.Current()
	t := c.Theme()
	st := a.doc.Style
	l := lookOf(st)
	section := func(title string) {
		ui.Text(title).Style(mygostyle.FontSize(12), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(mygostyle.Palette.TextMuted))
	}
	ui.Column().Key("canvas-style").Style(mygostyle.Padding(16), mygostyle.Gap(12)).Children(func() {
		section("结构")
		ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(3, mygostyle.Fr(1))), mygostyle.Gap(6)).Children(func() {
			for _, s := range model.Structures {
				card := ui.Column().Key(string(s)).Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.Gap(4), mygostyle.Padding(6), mygostyle.Radius(8), mygostyle.Background(mygostyle.Palette.
					Background), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.
					Border), mygostyle.Cursor(mygostyle.CursorPointer)).Label(s.Label())
				if s == a.doc.Structure {
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					card.Style(mygostyle.BorderWidth(2), mygostyle.BorderColor(mygostyle.Palette.Accent))
				}
				card.OnClick(func() {
					a.setStructure(s)
				})
				card.Children(func() {
					ui.Box().Style(mygostyle.Height(40)).Draw(func(p *ui.Painter, r ui.Rect) {
						drawStructureIcon(p, r, s, mygostyle.Palette.TextMuted)
					})
					ui.Text(s.Label()).Style(mygostyle.FontSize(11), mygostyle.TextAlign(mygostyle.Center))
				})
			}
		})

		ui.Divider()
		section("配色方案")
		chosen := schemeOf(st.Scheme).id // a map of none has the first, as the bar's popover marks
		ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(2, mygostyle.Fr(1))), mygostyle.Gap(8)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, sc := range schemes {
				card := ui.Column().Key("scheme:"+sc.id).Style(mygostyle.Gap(6), mygostyle.Padding(8), mygostyle.Radius(8), mygostyle.Background(mygostyle.Palette.
					Background), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.
					Border), mygostyle.Cursor(mygostyle.CursorPointer)).Label(sc.name)
				if sc.id == chosen {
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					card.Style(mygostyle.BorderWidth(2), mygostyle.BorderColor(mygostyle.Palette.Accent))
				}
				card.OnClick(func() {
					a.setScheme(sc.id)
				})
				card.Children(func() {
					ui.Box().Style(mygostyle.Height(46)).Draw(func(p *ui.Painter, r ui.Rect) {
						drawSchemePreview(p, r, sc, t)
					})
					ui.Row().Style(mygostyle.Gap(6), mygostyle.Align(mygostyle.Center)).Children(func() {
						ui.Box().Style(mygostyle.Width(36), mygostyle.Height(8)).Style(mygostyle.Radius(4), mygostyle.Overflow(mygostyle.Clip)).Draw(func(p *ui.Painter, r ui.Rect) {
							w := r.W / float32(len(sc.colors))
							for i, col := range sc.colors {
								p.Fill(ui.Rect{X: r.X + w*float32(i), Y: r.Y, W: w + 0.5, H: r.H}, mygostyle.Hex(col), 0)
							}
						})
						ui.Text(sc.name).Style(mygostyle.FontSize(12))
					})
				})
			}
		})

		ui.Divider()
		// What this computer has, and the one chosen whether or not: a map
		// from another computer keeps its font, drawn here in the default.
		font := "默认"
		var offered []struct{ family, name string }
		for _, f := range fonts {
			here := f.family == "" || fontHere(f.family)
			if f.family == st.Font {
				if !here {
					f.name += "（本机没有）"
				}
				font = f.name
			} else if !here {
				continue
			}
			offered = append(offered, f)
		}
		names := make([]string, len(offered))
		for i, f := range offered {
			names[i] = f.name
		}
		ui.Field("全局字体", func() {
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep font in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.Select(&font, names).Label("全局字体").Changed() {
				for _, f := range offered {
					if f.name == font {
						family := f.family
						a.setStyle("font", func(s *model.CanvasStyle) { s.Font = family })
					}
				}
			}
		})

		line := "默认"
		lineNames := make([]string, len(lines))
		for i, w := range lines {
			lineNames[i] = w.name
			if w.id == st.Line {
				line = w.name
			}
		}
		ui.Field("分支线粗细", func() {
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep line in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.Select(&line, lineNames).Label("分支线粗细").Changed() {
				for _, w := range lines {
					if w.name == line {
						id := w.id
						a.setStyle("line", func(s *model.CanvasStyle) { s.Line = id })
					}
				}
			}
		})

		rainbow := !st.SingleColor
		toggle := func() {
			single := !st.SingleColor
			a.setStyle("rainbow", func(s *model.CanvasStyle) { s.SingleColor = single })
		}
		row := ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Cursor(mygostyle.CursorPointer))
		row.OnClick(func( // the label toggles too
		) {
			toggle()
		})
		row.Children(func() {
			ui.Text("彩虹分支").Style(mygostyle.Grow(1))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep rainbow in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.Switch(&rainbow).Label("彩虹分支开关").Changed() {
				toggle()
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if st.SingleColor {
			ui.Row().Style(mygostyle.Align(mygostyle.Center), mygostyle.Gap(6)).Children(func() {
				ui.Text("颜色").Style(mygostyle.Grow(1))
				for _, hex := range singleColors {
					// TODO(mygo 1.0): .Background(mygostyle.Hex(hex)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					dot := ui.Box().Key(hex).Style(mygostyle.Width(20), mygostyle.Height(20)).Style(mygostyle.Radius(999), mygostyle.Background(mygostyle.Hex(hex)), mygostyle.Cursor(mygostyle.CursorPointer)).Label(hex)
					if l.branch(0) == mygostyle.Hex(hex) {
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						dot.Style(mygostyle.BorderWidth(2), mygostyle.BorderColor(mygostyle.Palette.Text))
					}
					dot.OnClick(func() {
						col := hex
						a.setStyle("color", func(s *model.CanvasStyle) { s.Color = col })
					})
				}
			})
		}
	})
}

// drawSchemePreview draws a small map in a color scheme: a dark central
// topic and three main topics filled with the scheme's first colors.
func drawSchemePreview(p *ui.Painter, r ui.Rect, sc scheme, t *ui.Theme) {
	l := lookOf(model.CanvasStyle{Scheme: sc.id})
	cx, cy := r.X+r.W*0.3, r.Y+r.H/2
	root := ui.Rect{X: cx - 18, Y: cy - 6, W: 36, H: 12}
	for i := range 3 {
		y := r.Y + 4 + float32(i)*(r.H-8)/2 - 4
		box := ui.Rect{X: r.X + r.W*0.62, Y: y, W: 30, H: 8}
		var path ui.Path
		path.MoveTo(root.X+root.W, cy)
		path.CubeTo(box.X-8, cy, root.X+root.W+8, y+4, box.X, y+4)
		p.StrokePath(&path, 1, l.branch(i))
		p.Fill(box, l.branch(i), 2)
	}
	p.Fill(root, l.root(t), 3)
}

// setNodeStyle changes the selected node's own style, as one step of the
// history for each control.
func (a *app) setNodeStyle(n *model.Node, key string, fn func(s *model.NodeStyle)) {
	a.mutate("node-style:"+key+":"+n.ID, func() {
		st := styleOf(n)
		fn(&st)
		if st == (model.NodeStyle{}) {
			n.Style = nil
		} else {
			n.Style = &st
		}
	})
}

func hexOf(c mygostyle.Color) string {
	c = c.SRGB()
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// nodeStylePanel is the panel's 样式 tab: the selected node's shape, fill,
// border, width and text.
func (a *app) nodeStylePanel() {
	n, _ := a.selectedNode()
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if n == nil {
		ui.Column().Style(mygostyle.Padding(20)).Children(func() {
			ui.Text("选择一个主题设置样式").Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
		})
		return
	}
	st := styleOf(n)
	section := func(title string) {
		ui.Text(title).Style(mygostyle.FontSize(12), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(mygostyle.Palette.TextMuted))
	}
	ui.Column().Key("node-style:"+n.ID).Style(mygostyle.Padding(16), mygostyle.Gap(12)).Children(func() {
		section("形状")
		ui.Box().Style(mygostyle.Columns(mygostyle.Repeat(3, mygostyle.Fr(1))), mygostyle.Gap(6)).Children(func() {
			for _, sh := range model.Shapes {
				b := ui.Box().Key(string(sh)).Style(mygostyle.Height(44), mygostyle.Radius(8), mygostyle.Background(mygostyle.Palette.Background), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.
					Border), mygostyle.Cursor(mygostyle.CursorPointer)).Label(sh.Label())
				if sh == st.Shape {
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					b.Style(mygostyle.BorderWidth(2), mygostyle.BorderColor(mygostyle.Palette.Accent))
				}
				b.OnClick(func() {
					shape := sh
					a.setNodeStyle(n, "shape", func(s *model.NodeStyle) { s.Shape = shape })
				})
				b.Draw(func(p *ui.Painter, r ui.Rect) {
					drawShapeIcon(p, r, sh, mygostyle.Palette.TextMuted)
				})
			}
		})

		colorField := func(label, key string, value string, set func(s *model.NodeStyle, hex string)) {
			ui.Row().Key(key).Style(mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
				ui.Text(label).Style(mygostyle.Grow(1))
				col := mygostyle.Hex("#888888")
				if value != "" {
					col = mygostyle.Hex(value)
				}
				// TODO(mygo 1.0): ui.ColorWell takes a signal in 1.0, not a pointer: keep col in a *ui.Signal and pass it
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if ui.ColorWell(&col).Label(label).Changed() {
					hex := hexOf(col)
					a.setNodeStyle(n, key, func(s *model.NodeStyle) { set(s, hex) })
				}
				auto := button("自动").Disabled(value == "")
				auto.OnClick(func() {
					a.setNodeStyle(n, key, func(s *model.NodeStyle) { set(s, "") })
				})
			})
		}
		colorField("填充", "fill", st.Fill, func(s *model.NodeStyle, hex string) { s.Fill = hex })
		colorField("边框", "border", st.Border, func(s *model.NodeStyle, hex string) { s.Border = hex })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if st.Border != "" {
			bw := float64(max(st.BorderWidth, 1))
			ui.Row().Style(mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
				ui.Text("边框粗细").Style(mygostyle.Grow(1))
				// TODO(mygo 1.0): ui.Stepper takes a signal in 1.0, not a pointer: keep bw in a *ui.Signal and pass it
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if ui.Stepper(&bw, 1, 6, 1).Label("边框粗细").Changed() {
					a.setNodeStyle(n, "border-width", func(s *model.NodeStyle) { s.BorderWidth = float32(bw) })
				}
				ui.Textf("%.0f px", bw).Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Palette.TextMuted))
			})
		}

		ui.Divider()
		width := float64(st.Width)
		ui.Row().Style(mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text("宽度").Style(mygostyle.Grow(1))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if st.Width == 0 {
				ui.Text("适应文字").Style(mygostyle.FontSize(12), mygostyle.TextColor(mygostyle.Palette.TextMuted))
				button("固定宽度").OnClick(func() {
					w, _ := a.titleBox(n, len(a.doc.Path(n.ID))-1)
					a.setNodeStyle(n, "width", func(s *model.NodeStyle) { s.Width = w })
				})
				return
			}
			// TODO(mygo 1.0): ui.NumberInput takes a signal in 1.0, not a pointer: keep width in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.NumberInput(&width, 40, 600, 10).Key(n.ID).Label("宽度").Style(mygostyle.Width(120)).Changed() {
				a.setNodeStyle(n, "width", func(s *model.NodeStyle) { s.Width = float32(width) })
			}
			button("适应").OnClick(func() {
				a.setNodeStyle(n, "width", func(s *model.NodeStyle) { s.Width = 0 })
			})
		})

		ui.Divider()
		section("文本")
		sizes := []string{"自动", "12", "14", "16", "18", "20", "24", "28", "32", "40"}
		size := "自动"
		if st.FontSize > 0 {
			size = fmt.Sprint(st.FontSize)
		}
		ui.Row().Style(mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text("字号").Style(mygostyle.Grow(1))
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep size in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.Select(&size, sizes).Label("字号").Style(mygostyle.Width(100)).Changed() {
				v, _ := strconv.ParseFloat(size, 32)
				a.setNodeStyle(n, "font-size", func(s *model.NodeStyle) { s.FontSize = float32(v) })
			}
		})
		ui.Row().Style(mygostyle.Gap(4)).Children(func() {
			toggle := func(label, key string, on bool, set func(s *model.NodeStyle, on bool)) {
				v := on
				// TODO(mygo 1.0): ui.Toggle takes a signal in 1.0, not a pointer: keep v in a *ui.Signal and pass it
				tg := ui.Toggle(&v, label).Key(key).Style(mygostyle.Grow(1))
				if key == "bold" {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					tg.Style(mygostyle.FontWeight(mygostyle.Bold))
				}
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if tg.Changed() {
					a.setNodeStyle(n, key, func(s *model.NodeStyle) { set(s, v) })
				}
			}
			toggle("B", "bold", st.Bold, func(s *model.NodeStyle, on bool) { s.Bold = on })
			toggle("I", "italic", st.Italic, func(s *model.NodeStyle, on bool) { s.Italic = on })
			toggle("S", "strike", st.Strike, func(s *model.NodeStyle, on bool) { s.Strike = on })
			toggle("U", "underline", st.Underline, func(s *model.NodeStyle, on bool) { s.Underline = on })
		})
		align := map[string]int{"": 0, "left": 0, "center": 1, "right": 2}[st.Align]
		ui.Row().Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
			if i := segmented("topic-align", "对齐", []string{"左对齐", "居中", "右对齐"}, align); i != align {
				align = i
				v := []string{"", "center", "right"}[align]
				a.setNodeStyle(n, "align", func(s *model.NodeStyle) { s.Align = v })
			}
		})
		colorField("文字颜色", "color", st.Color, func(s *model.NodeStyle, hex string) { s.Color = hex })

		ui.Divider()
		button("清除样式").Disabled(n.Style == nil).OnClick(func() {
			a.mutate("", func() { n.Style = nil })
		})
	})
}

// drawShapeIcon draws a small box in a shape, with its name.
func drawShapeIcon(p *ui.Painter, r ui.Rect, sh model.Shape, col mygostyle.Color) {
	box := ui.Rect{X: r.X + r.W/2 - 18, Y: r.Y + 7, W: 36, H: 16}
	switch sh {
	case model.ShapeAuto, model.ShapeRounded:
		p.Border(box, col, 1.5, 5)
	case model.ShapeRect:
		p.Border(box, col, 1.5, 0)
	case model.ShapePill:
		p.Border(box, col, 1.5, 8)
	case model.ShapeUnderline:
		p.Line(box.X, box.Y+box.H, box.X+box.W, box.Y+box.H, 1.5, col)
	case model.ShapeNone:
		p.StrokeDashed(box, col, 3, 1)
	}
	label := ui.Span{Text: sh.Label(), Style: mygostyle.Of(mygostyle.FontSize(10), mygostyle.TextColor(col))}
	w, _ := p.MeasureText(0, label)
	p.RichText(r.X+(r.W-w)/2, box.Y+box.H+3, 0, label)
}
