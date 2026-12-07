package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Markers are small icons before a node's title, as XMind's: "group:value",
// at most one of each group on a node.

// markerColors are the colors of the groups that come in colors.
var markerColors = []struct{ id, hex, name string }{
	{"red", "#D9605B", "红"},
	{"orange", "#DE8A4A", "橙"},
	{"yellow", "#D4A836", "黄"},
	{"green", "#4FA374", "绿"},
	{"blue", "#5B80D6", "蓝"},
	{"purple", "#7B66C9", "紫"},
	{"gray", "#8E8E93", "灰"},
}

// markerGroup is a group of markers, of which a node takes one.
type markerGroup struct {
	id, name string
	values   []string
}

var markerGroups = func() []markerGroup {
	colors := make([]string, len(markerColors))
	for i, c := range markerColors {
		colors[i] = c.id
	}
	var symbols []string
	for _, s := range symbolGlyphs {
		symbols = append(symbols, s.id)
	}
	return []markerGroup{
		{"dot", "标签", colors},
		{"priority", "优先级", []string{"1", "2", "3", "4", "5", "6", "7"}},
		{"task", "任务进度", []string{"idea", "0", "1", "2", "3", "4", "5", "6"}},
		{"flag", "旗帜", colors},
		{"star", "星星", colors},
		{"person", "人像", colors},
		{"symbol", "符号", symbols},
	}
}()

// symbolGlyphs are the symbols' pictures, white on their color: SVG paths
// in a 24×24 box, or a text.
var symbolGlyphs = []struct {
	id, name, hex string
	svg           string
	text          string
}{
	{"heart", "喜欢", "#D9605B", `<path d="M12 20.5s-7.5-4.8-7.5-10.2A4.3 4.3 0 0 1 12 7.6a4.3 4.3 0 0 1 7.5 2.7c0 5.4-7.5 10.2-7.5 10.2z"/>`, ""},
	{"like", "赞同", "#DE8A4A", `<path d="M3.5 10.5h3.5v10H3.5z"/><path d="M8.5 10.5l3.6-6.3c1.3 0 2.3 1 2.3 2.3v2.9h4.6c1 0 1.7.9 1.5 1.8l-1.5 7.6c-.2.9-.9 1.5-1.8 1.5H8.5z"/>`, ""},
	{"dislike", "反对", "#5B80D6", `<g transform="rotate(180 12 12)"><path d="M3.5 10.5h3.5v10H3.5z"/><path d="M8.5 10.5l3.6-6.3c1.3 0 2.3 1 2.3 2.3v2.9h4.6c1 0 1.7.9 1.5 1.8l-1.5 7.6c-.2.9-.9 1.5-1.8 1.5H8.5z"/></g>`, ""},
	{"pin", "置顶", "#D9605B", `<path d="M9 3.5h6l-1 5.5 3.5 3.5h-11L10 9z"/><path d="M11.2 12h1.6v8.5h-1.6z"/>`, ""},
	{"idea", "想法", "#D4A836", `<path d="M12 3a6.2 6.2 0 0 0-3.6 11.3V16.5h7.2v-2.2A6.2 6.2 0 0 0 12 3z"/><path d="M9.2 18h5.6v2.5H9.2z"/>`, ""},
	{"bolt", "紧急", "#5B80D6", `<path d="M13.5 2.5L4.5 14h6.5l-1 7.5L19.5 10H13z"/>`, ""},
	{"wait", "等待", "#DE8A4A", `<path d="M6.5 3h11v2.2l-4.2 6.8 4.2 6.8V21h-11v-2.2l4.2-6.8-4.2-6.8z"/>`, ""},
	{"phone", "电话", "#4FA374", `<path d="M6 3.5h3.5l1.8 4.7-2.3 1.4a10.5 10.5 0 0 0 5.4 5.4l1.4-2.3 4.7 1.8V18a2.5 2.5 0 0 1-2.5 2.5A15 15 0 0 1 3.5 6 2.5 2.5 0 0 1 6 3.5z"/>`, ""},
	{"edit", "编辑", "#DE8A4A", `<path d="M15 4.5l4.5 4.5L9 19.5H4.5V15z"/>`, ""},
	{"music", "音乐", "#7B66C9", `<path d="M8.5 5.5l11-2.5v12.5h-1.8V6.2l-7.4 1.7v10.1H8.5z"/><circle cx="6.5" cy="18" r="2.8"/><circle cx="16" cy="15.5" r="2.8"/>`, ""},
	{"game", "游戏", "#D4A836", `<path d="M7 7.5h10a4.5 4.5 0 0 1 4.5 4.5v1.2a3.8 3.8 0 0 1-6.6 2.6l-.9-1H10l-.9 1a3.8 3.8 0 0 1-6.6-2.6V12A4.5 4.5 0 0 1 7 7.5z"/>`, ""},
	{"plane", "出行", "#5B80D6", `<path d="M21 15.5v-2l-7.5-4.7V4a1.5 1.5 0 0 0-3 0v4.8L3 13.5v2l7.5-2.3v4.6l-2 1.5v1.7l3.5-1 3.5 1v-1.7l-2-1.5v-4.6z"/>`, ""},
	{"hundred", "满分", "#D9605B", "", "100"},
	{"warn", "注意", "#D9605B", "", "!"},
	{"question", "疑问", "#5B80D6", "", "?"},
}

// Pictures of the groups drawn from SVG, parsed once.
var (
	flagSVG   = parseGlyph(`<path d="M6 3h1.8v18H6z"/><path d="M8.5 4h10l-2.5 4.5 2.5 4.5h-10z"/>`)
	starSVG   = parseGlyph(`<path d="M12 2.8l2.8 5.9 6.4.8-4.7 4.4 1.2 6.3L12 17.1l-5.7 3.1 1.2-6.3-4.7-4.4 6.4-.8z"/>`)
	personSVG = parseGlyph(`<circle cx="12" cy="8" r="4.2"/><path d="M3.8 21c0-4.6 3.7-7.6 8.2-7.6s8.2 3 8.2 7.6z"/>`)
	checkSVG  = parseGlyph(`<path d="M9.6 17.3L4.4 12l1.7-1.7 3.5 3.5 8.3-8.3 1.7 1.7z"/>`)
	playSVG   = parseGlyph(`<path d="M9 6.5l9 5.5-9 5.5z"/>`)
	symbolSVG = func() map[string]*ui.SVG {
		m := map[string]*ui.SVG{}
		for _, s := range symbolGlyphs {
			if s.svg != "" {
				m[s.id] = parseGlyph(s.svg)
			}
		}
		return m
	}()
)

func parseGlyph(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">` + body + `</svg>`))
}

func splitMarker(m string) (group, value string) {
	group, value, _ = strings.Cut(m, ":")
	return group, value
}

func colorHex(id string) string {
	for _, c := range markerColors {
		if c.id == id {
			return c.hex
		}
	}
	return "#8E8E93"
}

// markerName is a marker's name, as assistive technology reads it.
func markerName(m string) string {
	group, value := splitMarker(m)
	colorName := func() string {
		for _, c := range markerColors {
			if c.id == value {
				return c.name
			}
		}
		return ""
	}
	switch group {
	case "dot":
		return colorName() + "色标签"
	case "priority":
		return "优先级 " + value
	case "task":
		if value == "idea" {
			return "想法"
		}
		if value == "0" {
			return "任务开始"
		}
		if value == "6" {
			return "任务完成"
		}
		return "任务进度 " + value + "/6"
	case "flag":
		return colorName() + "旗"
	case "star":
		return colorName() + "星"
	case "person":
		return colorName() + "色人像"
	case "symbol":
		for _, s := range symbolGlyphs {
			if s.id == value {
				return s.name
			}
		}
	}
	return m
}

// drawMarker paints a marker in the circle of r.
func drawMarker(p *ui.Painter, r ui.Rect, m string) {
	group, value := splitMarker(m)
	white := style.Hex("#FFFFFF")
	glyph := ui.Rect{X: r.X + r.W*0.2, Y: r.Y + r.H*0.2, W: r.W * 0.6, H: r.H * 0.6}
	disc := func(hex string) { p.Fill(r, style.Hex(hex), r.W/2) }
	text := func(s string, hex string) {
		disc(hex)
		span := ui.Span{Text: s, Style: style.Of(style.FontSize(r.H*0.62), style.FontWeight(800), style.TextColor(white))}
		if len(s) > 1 {
			span.Size = r.H * 0.42
		}
		w, h := p.MeasureText(0, span)
		p.RichText(r.X+(r.W-w)/2, r.Y+(r.H-h)/2, 0, span)
	}
	switch group {
	case "dot":
		disc(colorHex(value))
	case "priority":
		i, _ := strconv.Atoi(value)
		text(value, markerColors[min(max(i-1, 0), len(markerColors)-1)].hex)
	case "task":
		const green = "#4FA374"
		i, _ := strconv.Atoi(value)
		switch {
		case value == "idea": // an empty circle: not started, not yet planned
			p.Border(r, style.Hex(green), max(r.W*0.09, 1), r.W/2)
		case i == 0:
			p.Border(r, style.Hex(green), max(r.W*0.09, 1), r.W/2)
			p.Icon(playSVG, glyph, style.Hex(green))
		case i == 6:
			disc(green)
			p.Icon(checkSVG, glyph, white)
		default:
			// A pie of i sixths, from the top, clockwise.
			p.Border(r, style.Hex(green), max(r.W*0.09, 1), r.W/2)
			cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2
			var pie ui.Path
			pie.MoveTo(cx, cy)
			pie.LineTo(cx, cy-rad)
			end := float64(i) / 6 * 2 * math.Pi
			for a := 0.0; a <= end+1e-6; a += math.Pi / 24 {
				pie.LineTo(cx+rad*float32(math.Sin(a)), cy-rad*float32(math.Cos(a)))
			}
			pie.LineTo(cx+rad*float32(math.Sin(end)), cy-rad*float32(math.Cos(end)))
			pie.Close()
			p.FillPath(&pie, style.Hex(green))
		}
	case "flag", "star", "person":
		disc(colorHex(value))
		svg := map[string]*ui.SVG{"flag": flagSVG, "star": starSVG, "person": personSVG}[group]
		p.Icon(svg, glyph, white)
	case "symbol":
		for _, s := range symbolGlyphs {
			if s.id != value {
				continue
			}
			if s.text != "" {
				text(s.text, s.hex)
			} else {
				disc(s.hex)
				p.Icon(symbolSVG[s.id], glyph, white)
			}
		}
	}
}

// markerView is a marker the size of size, drawn in a box.
func markerView(m string, size float32) ui.Element {
	return ui.Box().Key("marker:"+m).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Label(markerName(m)).
		Draw(func(p *ui.Painter, r ui.Rect) { drawMarker(p, r, m) })
}

// toggleMarker puts a marker on the node, in place of another of its group,
// or takes it off.
func (a *app) toggleMarker(n *model.Node, m string) {
	a.mutate("", func() {
		group, _ := splitMarker(m)
		had := slices.Contains(n.Markers, m)
		n.Markers = slices.DeleteFunc(n.Markers, func(x string) bool {
			g, _ := splitMarker(x)
			return g == group
		})
		if !had {
			n.Markers = append(n.Markers, m)
			n.KeepStatusMarker(m) // the bulb or the progress, not both
			slices.SortStableFunc(n.Markers, func(x, y string) int {
				return groupIndex(x) - groupIndex(y)
			})
		}
		if len(n.Markers) == 0 {
			n.Markers = nil
		}
		n.FollowProgress(a.now()) // a progress marker makes it a task
	})
}

func groupIndex(m string) int {
	g, _ := splitMarker(m)
	for i, mg := range markerGroups {
		if mg.id == g {
			return i
		}
	}
	return len(markerGroups)
}

// nextMarker is the marker after m in its group, for a click on a node's
// marker; the last goes back to the first.
func nextMarker(m string) string {
	g, v := splitMarker(m)
	for _, mg := range markerGroups {
		if mg.id == g {
			i := slices.Index(mg.values, v)
			return g + ":" + mg.values[(i+1)%len(mg.values)]
		}
	}
	return m
}

// markerPanel is the panel's 标记 tab: the markers of each group, which a
// click puts on the selected node or takes off, and the legend of those the
// canvas uses.
func (a *app) markerPanel() {
	n, _ := a.selectedNode()
	ui.Column().Key("markers").Style(style.Padding(16), style.Gap(12)).Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if n == nil {
			ui.Text("选择一个主题添加标记").Style(style.TextColor(style.Palette.TextMuted))
		}
		a.markerLegend()
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, g := range markerGroups {
			ui.Text(g.name).Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
			ui.Row().Key(g.id).Style(style.Wrap(true), style.Gap(6)).Children(func() {
				for _, v := range g.values {
					m := g.id + ":" + v
					on := n != nil && slices.Contains(n.Markers, m)
					b := ui.Box().Key(m).Style(style.Padding(3), style.Radius(999), style.Cursor(style.CursorPointer)).
						Label(markerName(m)).Tooltip(markerName(m))
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if on {
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						b.Style(style.BorderWidth(2), style.BorderColor(style.Palette.Accent))
					} else {
						b.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
					}
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && n != nil {
						a.toggleMarker(n, m)
					}
					b.Children(func() { markerView(m, 26).PassThrough(true) })
				}
			})
		}
	})
}

// markerLegend lists the markers the canvas uses, with how many nodes
// carry each.
func (a *app) markerLegend() {
	if a.doc == nil {
		return
	}

	counts := map[string]int{}
	var used []string
	a.doc.Walk(func(n, _ *model.Node, _ int) bool {
		for _, m := range n.Markers {
			if counts[m] == 0 {
				used = append(used, m)
			}
			counts[m]++
		}
		return true
	})
	if len(used) == 0 {
		return
	}
	slices.SortStableFunc(used, func(x, y string) int { return groupIndex(x) - groupIndex(y) })
	ui.Column().Key("legend").Style(style.Gap(6), style.Padding(10), style.Radius(8), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Text("图例").Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
		for _, m := range used {
			ui.Row().Key(m).Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				markerView(m, 16)
				ui.Text(markerName(m)).Style(style.FontSize(12), style.Grow(1))
				ui.Text(fmt.Sprint(counts[m])).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}
