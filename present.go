package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The kinds of slides.
const (
	slideTitle   = iota // the root, alone
	slideList           // a topic and its subtopics
	slideTopic          // a topic without subtopics and its note
	slideDiagram        // a kind of what was drawn of a topic (图解), put among the slides
)

// slide is one page of a presentation of a canvas.
type slide struct {
	kind   int
	node   *model.Node
	items  []*model.Node // a list slide's subtopics
	path   []string      // the titles above the node
	branch int           // the index of the main branch it is on
	dia    *diaFile      // a diagram slide's set, and which kind of it
	diaOf  string
}

// slidesFor are a canvas's slides, with, after the slide of each topic
// whose 图解 was put among them, a slide for each kind drawn of it: its
// flow, its states, its table.
func (a *app) slidesFor(d *model.Document) []slide {
	slides := slidesOf(d)
	if d != a.doc {
		return slides
	}
	var out []slide
	put := map[string]bool{}
	add := func(s slide, f *diaFile) {
		put[f.Node] = true
		for _, k := range f.Kinds() {
			if k != "objects" {
				out = append(out, slide{kind: slideDiagram, node: s.node, path: s.path, branch: s.branch, dia: f, diaOf: k})
			}
		}
	}
	for _, s := range slides {
		out = append(out, s)
		if f := a.diaOf(s.node.ID); f != nil && f.Present && !put[f.Node] && s.kind != slideTitle {
			add(s, f)
		}
	}
	for _, f := range a.mapDias() { // of a topic with no slide of its own: at the end
		if n, _ := d.Find(f.Node); n != nil && f.Present && !put[f.Node] {
			add(slide{node: n}, f)
		}
	}
	return out
}

// steps is how many times Next stays on the slide, revealing an item.
func (s slide) steps(p model.Present) int {
	if s.kind == slideList && p.Reveal {
		return len(s.items)
	}
	return 0
}

// slidesOf makes a canvas's slides: its root, the list of its main topics,
// then, depth first, a slide for each topic with subtopics and for each
// topic without them that has a note.
func slidesOf(d *model.Document) []slide {
	root := d.Root
	slides := []slide{{kind: slideTitle, node: root}}
	if len(root.Children) > 0 {
		slides = append(slides, slide{kind: slideList, node: root, items: root.Children})
	}
	var walk func(n *model.Node, path []string, branch int)
	walk = func(n *model.Node, path []string, branch int) {
		for i, c := range n.Children {
			b := branch
			if n == root {
				b = i
			}
			p := append(slices.Clone(path), n.Title)
			switch {
			case len(c.Children) > 0:
				slides = append(slides, slide{kind: slideList, node: c, items: c.Children, path: p, branch: b})
				walk(c, p, b)
			case strings.TrimSpace(c.Note) != "":
				slides = append(slides, slide{kind: slideTopic, node: c, path: p, branch: b})
			}
		}
	}
	walk(root, nil, 0)
	return slides
}

// slideColors are a slide's background, text, secondary text and accent.
type slideColors struct{ bg, text, muted, accent style.Color }

func colorsOf(p model.Present, l look, s slide) slideColors {
	accent := l.branch(s.branch)
	if s.kind == slideTitle || s.node != nil && s.kind == slideList && len(s.path) == 0 {
		accent = l.branch(0)
	}
	switch p.Theme {
	case "light":
		return slideColors{style.Hex("#FFFFFF"), style.Hex("#1F2329"), style.Hex("#6B7280"), accent}
	case "color":
		bg := accent.Mix(style.Hex("#000000"), 0.15)
		fg := textOn(bg)
		return slideColors{bg, fg, fg.Alpha(0.75), fg}
	}
	return slideColors{style.Hex("#111214"), style.Hex("#F5F5F7"), style.Hex("#9CA3AF"), accent}
}

// slideView draws a slide in a box w×h DIPs, its text scaled to the box,
// with the first step items of a list slide shown (all for -1).
func (a *app) slideView(d *model.Document, s slide, index, count int, w, h float32, step int) ui.Element {
	p := d.Present
	col := colorsOf(p, lookOf(d.Style), s)
	k := h / 720 // a slide is designed 720 DIPs high
	font := drawnFont(style.Resolve(d.Style).Font())
	// TODO(mygo 1.0): .Background(col.bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Font(font) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Font(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .TextColor(col.text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Column().Style(style.Width(w), style.Height(h)).Style(style.Background(col.bg), style.Overflow(style.Clip), style.Font(font), style.TextColor(col.text))
	box.Children(func() {
		switch s.kind {
		case slideDiagram:
			// What it is of over it, and the diagram on a sheet of the app's
			// own ground, as large as the slide has room for.
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Style(style.Grow(1), style.Gap(10*k)).Style(style.Padding(44*k, 64*k, 8*k)).Children(func() {
				ui.Row().Style(style.Gap(14*k), style.Align(style.Baseline)).Children(func() {
					ui.Text(s.node.Title).Style(style.FontSize(36*k), style.FontWeight(style.Bold), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
					// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(diaKinds[s.diaOf]).Style(style.FontSize(22*k), style.TextColor(col.muted), style.NoWrap(true))
				})
				// TODO(mygo 1.0): .Background(col.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Box().Style(style.Width(64*k), style.Height(6*k)).Style(style.Radius(3*k), style.Background(col.accent)).Style(style.Margin(2*k, 0, 10*k))

				ui.Column().Style(style.Grow(1), style.Basis(0), style.MinHeight(0), style.Align(style.Center), style.Justify(style.Center), style.Radius(14*k), style.Background(style.Palette.Background)).Children(func() {
					a.diaFigure(s.dia, s.diaOf, flowAsSuits, w-128*k-48*k, h-(44+8+36+6+12+20+40+48)*k)
				})
			})
		case slideTitle:
			ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(24*k), style.Padding(60*k)).Children(func() {
				// TODO(mygo 1.0): .Background(col.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(80*k), style.Height(8*k)).Style(style.Radius(4*k), style.Background(col.accent))
				ui.Text(s.node.Title).Style(style.FontSize(76*k), style.FontWeight(style.Bold), style.TextAlign(style.Center), style.MaxWidth(w*0.85))
				if n := len(s.node.Children); n > 0 {
					// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("%d 个主题", n).Style(style.FontSize(26*k), style.TextColor(col.muted))
				}
			})
		case slideList, slideTopic:
			ui.Column().Style(style.Grow(1), style.Padding(64*k, 80*k), style.Gap(18*k)).Children(func() {
				if len(s.path) > 0 {
					// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(strings.Join(s.path, "  ›  ")).Style(style.FontSize(20*k), style.TextColor(col.muted), style.SingleLine(true))
				}
				ui.Text(s.node.Title).Style(style.FontSize(54*k), style.FontWeight(style.Bold))
				// TODO(mygo 1.0): .Background(col.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Box().Style(style.Width(64*k), style.Height(6*k)).Style(style.Radius(3*k), style.Background(col.accent)).Style(style.Margin(4*k, 0, 18*k))
				if s.kind == slideTopic {
					a.slideNote(s.node.Note, 28*k, col, w-160*k, h*0.42)
					return
				}
				shown := len(s.items)
				if step >= 0 {
					shown = step
				}
				if p.Layout == "cards" {
					a.slideCards(s, col, k, shown)
				} else {
					a.slideList(s, col, k, shown)
				}
			})
		}
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Row().Style(style.Padding(0, 40*k, 24*k)).Children(func() {
			ui.Spacer()
			// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%d / %d", index+1, count).Style(style.FontSize(16*k), style.TextColor(col.muted))
		})
	})
	return box
}

func (a *app) slideList(s slide, col slideColors, k float32, shown int) {
	ui.Column().Style(style.Gap(22 * k)).Children(func() {
		for i, it := range s.items {
			row := ui.Row().Key(it.ID).Style(style.Gap(18*k), style.Align(style.Center))
			if i >= shown {
				// TODO(mygo 1.0): .Invisible is an attribute now: put s.Invisible(…) in the element's Style, given a signal or a function of the state
				row.Invisible() // keeps its room, so the list does not move as it shows
			}
			row.Children(func() {
				// TODO(mygo 1.0): .Background(col.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(12*k), style.Height(12*k)).Style(style.Radius(999), style.Background(col.accent), style.NoShrink(true))
				for _, m := range it.Markers {
					markerView(m, 30*k)
				}
				ui.Text(it.Title).Style(style.FontSize(34 * k))
				if n := len(it.Children); n > 0 {
					// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("%d", n).Style(style.FontSize(18*k), style.TextColor(col.muted))
				}
			})
		}
	})
}

func (a *app) slideCards(s slide, col slideColors, k float32, shown int) {
	cols := 3
	if len(s.items) <= 4 {
		cols = 2
	}
	ui.Box().Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.Gap(20*k)).Children(func() {
		for i, it := range s.items {
			// TODO(mygo 1.0): .Background(col.text.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			card := ui.Column().Key(it.ID).Style(style.Padding(24*k), style.Gap(10*k), style.Radius(16*k), style.Background(col.text.Alpha(0.08)))
			if i >= shown {
				// TODO(mygo 1.0): .Invisible is an attribute now: put s.Invisible(…) in the element's Style, given a signal or a function of the state
				card.Invisible()
			}
			card.Children(func() {
				// TODO(mygo 1.0): .Background(col.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Width(36*k), style.Height(5*k)).Style(style.Radius(3*k), style.Background(col.accent))
				ui.Text(it.Title).Style(style.FontSize(30*k), style.FontWeight(style.Bold))
				switch {
				case it.Note != "":
					// Its words, not its Markdown: the marks showed as written.
					// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(markdownPlain(notePictureMark.ReplaceAllString(it.Note, ""))).Style(style.FontSize(18*k), style.TextColor(col.muted), style.MaxLines(3), style.Ellipsis("…"))
				case len(it.Children) > 0:
					// TODO(mygo 1.0): .TextColor(col.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("%d 个子主题", len(it.Children)).Style(style.FontSize(18*k), style.TextColor(col.muted))
				}
			})
		}
	})
}

// slideNote shows a topic's note on its slide as the topic's own column
// shows it: its Markdown formatted, headings, lists, bold and links, in
// the slide's colors, and its pictures as pictures, no larger than maxW
// by maxH. It was shown as it is written, marks and all.
func (a *app) slideNote(note string, size float32, col slideColors, maxW, maxH float32) {
	md := mdColors{text: col.text, muted: col.muted, accent: col.accent, code: col.text.Alpha(0.1), line: col.text.Alpha(0.3)}
	ui.Column().Key("note").Style(style.Gap(size*0.5), style.Width(style.Fill)).Children(func() {
		text := func(key any, s string) {
			if s = strings.TrimSpace(s); s != "" {
				// TODO(mygo 1.0): markdownIn no longer takes a context: give the key to the element it makes with .Key
				markdownIn(s, size, md)
			}
		}
		last := 0
		for i, m := range notePictureFile.FindAllStringSubmatchIndex(note, -1) {
			text(fmt.Sprint("text", i), note[last:m[0]])
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if b, _ := a.filePicture(a.imagePath(&model.Image{File: note[m[2]:m[3]]}), false); b != nil {
				pw, ph := b.Size()
				k := min(1, maxW/float32(pw), maxH/float32(ph))
				ui.Image(b).Fit(ui.Contain).Key(fmt.Sprint("picture", i)).Style(style.Width(float32(pw)*k), style.Height(float32(ph)*k)).Style(style.Radius(8)).Label("备注里的图片")
			}
			last = m[1]
		}
		text("rest", note[last:])
	})
}

// startPresenting shows the canvas's slides full screen, from the slide of
// the node with the ID, or from the first.
func (a *app) startPresenting(from string) {
	if a.doc == nil {
		return
	}
	a.commitEditIfAny()
	a.slides = a.slidesFor(a.doc)
	a.slideIndex, a.slideStep = 0, 0
	for i, s := range a.slides {
		if from != "" && s.node.ID == from && s.kind != slideTitle {
			a.slideIndex = i
			break
		}
	}
	a.presenting = true
	a.plat.SetFullScreen(true)
}

func (a *app) stopPresenting() {
	a.presenting = false
	a.plat.SetFullScreen(false)
	a.canvas.Focus()
}

func (a *app) nextSlide() {
	if a.slideIndex >= len(a.slides) {
		return
	}
	if a.slideStep < a.slides[a.slideIndex].steps(a.doc.Present) {
		a.slideStep++
		return
	}
	if a.slideIndex+1 < len(a.slides) {
		a.slideIndex++
		a.slideStep = 0
	}
}

func (a *app) prevSlide() {
	if a.slideStep > 0 {
		a.slideStep--
		return
	}
	if a.slideIndex > 0 {
		a.slideIndex--
		a.slideStep = a.slides[a.slideIndex].steps(a.doc.Present)
	}
}

// presentView fills the window with the slide shown: the arrows, Space and
// a click go through the slides, and Escape ends.
func (a *app) presentView() {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, h := c.Size()
	stage := ui.Box().Key("stage").Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Hex("#000000")), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Focusable().FocusRing(false).AutoFocus().
		Label("演说")
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	stage.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind != ui.InputKeyDown || ev.Mods != 0 {
			return false
		}
		switch ev.Key {
		case ui.KeyRight, ui.KeyDown, ui.KeySpace, ui.KeyEnter, ui.KeyPageDown:
			a.nextSlide()
		case ui.KeyLeft, ui.KeyUp, ui.KeyPageUp:
			a.prevSlide()
		case ui.KeyHome:
			a.slideIndex, a.slideStep = 0, 0
		case ui.KeyEnd: // the last page whole: its list's items all shown
			if n := len(a.slides); n > 0 {
				a.slideIndex, a.slideStep = n-1, a.slides[n-1].steps(a.doc.Present)
			}
		case ui.KeyEscape:
			a.stopPresenting()
		default:
			return false
		}
		return true
	})
	stage.OnClick(func() {
		a.nextSlide()
	})
	sw, sh := w, h
	switch a.doc.Present.Aspect {
	case "16:9":
		sw, sh = fit(w, h, 16.0/9)
	case "4:3":
		sw, sh = fit(w, h, 4.0/3)
	}
	stage.Children(func() {
		if len(a.slides) == 0 {
			return
		}
		i := min(a.slideIndex, len(a.slides)-1)
		step := a.slideStep
		if !a.doc.Present.Reveal {
			step = -1
		}
		// TODO(mygo 1.0): slideView no longer takes a context: give the key to the element it makes with .Key
		a.slideView(a.doc, a.slides[i], i, len(a.slides), sw, sh, step).PassThrough(true)
	})
}

// fit is the largest size of the ratio inside w×h.
func fit(w, h, ratio float32) (float32, float32) {
	if w/h > ratio {
		return h * ratio, h
	}
	return w, w / ratio
}

// presentPanel is the panel's 演说 tab: a preview of the slides and how
// they look.
func (a *app) presentPanel() {
	d := a.doc
	p := d.Present
	// The slides the talk has, a topic's 图解 among them (slidesFor): by
	// slidesOf alone the count here was not the talk's.
	slides := a.slidesFor(d)
	set := func(key string, fn func(p *model.Present)) {
		a.mutate("present:"+key+":"+d.ID, func() { fn(&d.Present) })
	}
	ui.Column().Key("present").Style(style.Padding(16), style.Gap(12)).Children(func() {
		ui.Text("演说模式预览").Style(style.FontSize(12), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
		// The slide of the selected node, else the first.
		i := 0
		for j, s := range slides {
			if s.node.ID == a.selected && s.kind != slideTitle {
				i = j
				break
			}
		}
		pw := a.panelWidth - 32
		ph := pw * 9 / 16 // a screen's, where the talk fits the screen
		if p.Aspect == "4:3" {
			ph = pw * 3 / 4
		}
		ui.Box().Style(style.Radius(10), style.Overflow(style.Clip)).Children(func() {
			// TODO(mygo 1.0): slideView no longer takes a context: give the key to the element it makes with .Key
			a.slideView(d, slides[i], i, len(slides), pw, ph, -1)
		})
		ui.Textf("共 %d 页", len(slides)).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))

		theme := map[string]int{"": 0, "light": 1, "color": 2}[p.Theme]
		ui.Field("风格", func() {
			ui.Row().Style(style.Width(style.Fill)).Children(func() {
				if i := segmented("present-theme", "风格", []string{"深色", "浅色", "彩色"}, theme); i != theme {
					theme = i
					v := []string{"", "light", "color"}[theme]
					set("theme", func(p *model.Present) { p.Theme = v })
				}
			})
		})
		aspect := map[string]string{"": "自动", "16:9": "16:9", "4:3": "4:3"}[p.Aspect]
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			ui.Text("长宽比").Style(style.Grow(1))
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep aspect in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.Select(&aspect, []string{"自动", "16:9", "4:3"}).Label("长宽比").Style(style.Width(110)).Changed() {
				v := map[string]string{"自动": "", "16:9": "16:9", "4:3": "4:3"}[aspect]
				set("aspect", func(p *model.Present) { p.Aspect = v })
			}
		})
		layout := map[string]int{"": 0, "cards": 1}[p.Layout]
		ui.Field("列表幻灯片", func() {
			ui.Row().Style(style.Width(style.Fill)).Children(func() {
				if i := segmented("present-layout", "列表幻灯片", []string{"列表", "卡片"}, layout); i != layout {
					layout = i
					v := []string{"", "cards"}[layout]
					set("layout", func(p *model.Present) { p.Layout = v })
				}
			})
		})
		reveal := p.Reveal
		ui.Row().Style(style.Align(style.Center)).Children(func() {
			ui.Text("逐条出现").Style(style.Grow(1))
			// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep reveal in a *ui.Signal and pass it
			// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.Switch(&reveal).Label("逐条出现").Changed() {
				v := reveal
				set("reveal", func(p *model.Present) { p.Reveal = v })
			}
		})
		ui.Divider()
		inkButton("▶ 从头开始演说", true).Style(style.Width(style.Fill)).OnClick(func() {
			a.later(func() { a.startPresenting("") })
		})
		button("从选中的主题开始").Style(style.Width(style.Fill)).OnClick(func() {
			sel := a.selected
			a.later(func() { a.startPresenting(sel) })
		})
		ui.Text("演说时：← → 或空格翻页，Esc 退出").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
	})
}
