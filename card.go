package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// A clip as a card to share: its words on a page of one of a few styles,
// with its date and where it came from, saved as a PNG at twice its size.

// cardStyle is a look of a card.
type cardStyle struct {
	name                string
	page, paper         mygostyle.Color // around the card, and the card
	text, muted, accent mygostyle.Color
	rule                mygostyle.Color // the lines of the letter paper
	kind                string          // "mint", "letter" or "night"
}

var cardStyles = []cardStyle{
	{name: "清新", kind: "mint", page: mygostyle.Hex("#d5eee4"), paper: mygostyle.Hex("#ffffff"), text: mygostyle.Hex("#3d3d3d"), muted: mygostyle.Hex("#a3a3a3"), accent: mygostyle.Hex("#3cc47c")},
	{name: "信笺", kind: "letter", page: mygostyle.Hex("#f4f2ee"), paper: mygostyle.Hex("#fffbf5"), text: mygostyle.Hex("#5a3e1b"), muted: mygostyle.Hex("#a99f8d"), accent: mygostyle.Hex("#b08d57"), rule: mygostyle.Hex("#dcd7ca")},
	{name: "夜读", kind: "night", page: mygostyle.Hex("#15181d"), paper: mygostyle.Hex("#1f242b"), text: mygostyle.Hex("#ecebe7"), muted: mygostyle.Hex("#8b919a"), accent: mygostyle.Hex("#e3b95f")},
}

// cardWidth is the card's width, in points; it saves at twice that.
const cardWidth = 600

// cardOpts is what a card shows.
type cardOpts struct {
	style    int
	heading  string // the line above the words, in the mint style
	text     string
	date     string
	source   string // where it came from, at the foot; "" for none
	fontSize float32
}

// cardText is what of a clip a card shows: its words, else its title and
// what the AI said of it.
func cardText(c *library.Clip) string {
	switch {
	case c.Kind == library.KindText && strings.TrimSpace(c.Text) != "":
		return strings.TrimSpace(library.Mask(c.Text))
	case c.Note != "":
		return strings.TrimSpace(library.Mask(c.Note))
	}
	var parts []string
	for _, s := range []string{c.Title, c.Desc} {
		if s = strings.TrimSpace(library.Mask(s)); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		parts = append(parts, c.Label())
	}
	return strings.Join(parts, "\n")
}

// cardSource is where a clip came from, as a card's foot says it.
func cardSource(c *library.Clip) string {
	if c.URL != "" {
		if u, err := url.Parse(c.URL); err == nil && u.Host != "" {
			label := strings.TrimPrefix(u.Host, "www.")
			if c.Title != "" {
				label = c.Title + " · " + label
			}
			return label
		}
	}
	if c.Name != "" {
		return c.Name
	}
	return ""
}

// cardSize is the text's size for its length: large for a line, smaller
// for a page.
func cardSize(text string) float32 {
	switch n := utf8.RuneCountInString(text); {
	case n < 60:
		return 25
	case n < 160:
		return 22
	case n < 400:
		return 19
	}
	return 17
}

// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// cardView draws a card. bound, when not nil, is given the card's box.
func cardView(o cardOpts, bound *ui.Handle) {
	st := cardStyles[min(o.style, len(cardStyles)-1)]
	size := o.fontSize
	if size == 0 {
		size = cardSize(o.text)
	}
	// TODO(mygo 1.0): .Background(st.page) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	page := ui.Column().Key("card").Style(mygostyle.Width(cardWidth), mygostyle.Padding(28), mygostyle.Background(st.page))
	if bound != nil {
		// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
		page.Bind(bound)
	}
	paras := strings.Split(strings.TrimSpace(o.text), "\n")
	words := func(col mygostyle.Color) {
		// TODO(mygo 1.0): .Gap(size * 0.6) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(mygostyle.Gap(size * 0.6)).Children(func() {
			for i, p := range paras {
				if strings.TrimSpace(p) == "" {
					continue
				}
				// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(strings.TrimSpace(p)).Key(i).Style(mygostyle.FontSize(size), mygostyle.LineHeight(1.85), mygostyle.TextColor(col))
			}
		})
	}
	foot := func() {
		if o.source != "" {
			// TODO(mygo 1.0): .TextColor(st.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.source).Style(mygostyle.FontSize(12), mygostyle.TextColor(st.muted), mygostyle.MaxLines(1), mygostyle.Ellipsis("…"), mygostyle.Grow(1), mygostyle.Shrink(1), mygostyle.MinWidth(0))
		} else {
			ui.Spacer()
		}
	}
	page.Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch st.kind {
		case "mint":
			// A sheet with a raised tab on its left, and a pencil topped by a
			// flower in the notch on its right.
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			body := ui.Column().Style(mygostyle.Padding(46, 40, 30)).Style(mygostyle.Gap(26)).Style(mygostyle.Margin(52, 0, 0))
			body.Draw(func(p *ui.Painter, r ui.Rect) {
				const rad, drop = 22, 46 // the corners; how far the right of the top is below its left
				x0, y0, x1, y1 := r.X, r.Y, r.X+r.W, r.Y+r.H
				tab := x0 + r.W*0.64 // where the top starts down
				low := x0 + r.W*0.82 // and is down
				sheet := new(ui.Path).MoveTo(x0+rad, y0).LineTo(tab, y0).
					CubeTo(tab+r.W*0.08, y0, low-r.W*0.08, y0+drop, low, y0+drop).
					LineTo(x1-rad, y0+drop).QuadTo(x1, y0+drop, x1, y0+drop+rad).
					LineTo(x1, y1-rad).QuadTo(x1, y1, x1-rad, y1).
					LineTo(x0+rad, y1).QuadTo(x0, y1, x0, y1-rad).
					LineTo(x0, y0+rad).QuadTo(x0, y0, x0+rad, y0).Close()
				p.FillPath(sheet, st.paper)
				drawPencilFlower(p, x1-58, y0+drop, st)
			})
			body.Children(func() {
				// TODO(mygo 1.0): .TextColor(st.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(cmpOr(o.heading, "写下一个想法")).Style(mygostyle.FontSize(15), mygostyle.TextColor(st.muted))
				words(st.text)
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Row().Style(mygostyle.Gap(12), mygostyle.Align(mygostyle.Center)).Style(mygostyle.Margin(18, 0, 0)).Children(func() {
					foot()
					if o.date != "" {
						// TODO(mygo 1.0): .TextColor(st.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.date).Style(mygostyle.FontSize(14), mygostyle.TextColor(st.muted), mygostyle.NoWrap(true))
					}
				})
			})
		case "letter":
			rules := func(top bool) {
				ui.Box().Style(mygostyle.Height(9), mygostyle.Width(mygostyle.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					thick, thin := r.Y+1.5, r.Y+7
					if !top {
						thick, thin = r.Y+7.5, r.Y+2
					}
					p.Line(r.X, thick, r.X+r.W, thick, 3, st.rule)
					p.Line(r.X, thin, r.X+r.W, thin, 1, st.rule)
				})
			}
			// TODO(mygo 1.0): .Background(st.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Style(mygostyle.Padding(40, 40, 36)).Style(mygostyle.Gap(22), mygostyle.Background(st.paper), mygostyle.Shadow(mygostyle.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: 0, Color: mygostyle.RGBA(0, 0, 0, 0.08)})).Children(func() {
				if o.date != "" {
					// TODO(mygo 1.0): .TextColor(st.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.date).Style(mygostyle.FontSize(14), mygostyle.TextColor(st.muted))
				}
				rules(true)
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Box().Style(mygostyle.Padding(10, 0, 24)).Children(func() { words(st.text) })
				rules(false)
				if o.source != "" {
					ui.Row().Children(func() { foot() })
				}
			})
		default: // night
			// TODO(mygo 1.0): .Background(st.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Style(mygostyle.Padding(36, 40, 32)).Style(mygostyle.Gap(18), mygostyle.Background(st.paper), mygostyle.Radius(16)).Children(func() {
				// TODO(mygo 1.0): .TextColor(st.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Text("“").Style(mygostyle.FontSize(56), mygostyle.TextColor(st.accent), mygostyle.FontWeight(mygostyle.Bold)).Style(mygostyle.Margin(0, 0, -26))
				words(st.text)
				// TODO(mygo 1.0): .Background(st.accent.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Box().Style(mygostyle.Height(1), mygostyle.Width(40), mygostyle.Background(st.accent.Alpha(0.6))).Style(mygostyle.Margin(8, 0, 0))
				ui.Row().Style(mygostyle.Gap(12), mygostyle.Align(mygostyle.Center)).Children(func() {
					foot()
					if o.date != "" {
						// TODO(mygo 1.0): .TextColor(st.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.date).Style(mygostyle.FontSize(13), mygostyle.TextColor(st.muted), mygostyle.NoWrap(true))
					}
				})
			})
		}
	})
}

// drawPencilFlower draws the mint card's pencil, standing at x, y (its
// tip's base on the sheet's notch), with a flower on a stem above it.
func drawPencilFlower(p *ui.Painter, x, y float32, st cardStyle) {
	ink := mygostyle.Hex("#3a3a3a")
	// The pencil: a body and a point, upright.
	body := new(ui.Path).MoveTo(x-9, y).LineTo(x-9, y-26).LineTo(x+9, y-26).LineTo(x+9, y).Close()
	p.FillPath(body, mygostyle.Hex("#ffffff"))
	p.StrokePath(body, 2.2, ink)
	p.Line(x, y, x, y-26, 1.6, ink)
	point := new(ui.Path).MoveTo(x-9, y-26).LineTo(x, y-40).LineTo(x+9, y-26).Close()
	p.FillPath(point, mygostyle.Hex("#ffffff"))
	p.StrokePath(point, 2.2, ink)
	p.FillPath(new(ui.Path).MoveTo(x-3, y-35).LineTo(x, y-40).LineTo(x+3, y-35).Close(), ink)
	// The stem and the flower.
	stem := new(ui.Path).MoveTo(x, y-40).CubeTo(x+2, y-52, x+10, y-58, x+20, y-60)
	p.StrokePath(stem, 2, ink)
	cx, cy := x+30, y-70
	for i := range 6 {
		a := float64(i) * 3.14159 / 3
		px, py := cx+float32(9*math.Cos(a)), cy+float32(9*math.Sin(a))
		p.FillPath(new(ui.Path).Circle(px, py, 7.5), st.accent)
		p.StrokePath(new(ui.Path).Circle(px, py, 7.5), 2, ink)
	}
	p.FillPath(new(ui.Path).Circle(cx, cy, 8), st.accent)
	p.FillPath(new(ui.Path).Circle(cx, cy, 5), mygostyle.Hex("#ffffff"))
	p.StrokePath(new(ui.Path).Circle(cx, cy, 5), 2, ink)
}

// cardImage draws a card into a PNG, at twice its size.
func cardImage(o cardOpts) (data []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
	var bound ui.Handle
	var box ui.Rect
	tt := ui.NewTester(func() {
		ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).Children(func() { cardView(o, &bound) })
		box = bound.Bounds()
	}, cardWidth, 4000)
	tt.SetScale(exportScale)
	tt.Frame()
	tt.Frame()
	img := tt.Image()
	if box.H <= 0 {
		return nil, fmt.Errorf("卡片没有画出来")
	}
	rect := image.Rect(int(box.X*exportScale), int(box.Y*exportScale), int((box.X+box.W)*exportScale), int((box.Y+box.H)*exportScale)).Intersect(img.Bounds())
	var b bytes.Buffer
	if err := png.Encode(&b, img.SubImage(rect)); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// openCard opens the window to make a card of a clip.
func (a *app) openCard(clip *library.Clip) {
	a.cardFor = clip.ID
	a.cardOpts = cardOpts{style: a.cfg.CardStyle, heading: "", text: cardText(clip), date: clip.Created.Format("2006-01-02"), source: cardSource(clip)}
	a.cardShowDate, a.cardShowSource = true, a.cardOpts.source != ""
	a.cardSource = a.cardOpts.source
	a.cardOpen = true
}

// cardWindow is the window of a card: its style, its words, and saving it.
func (a *app) cardWindow() {
	c := ui.Current()
	if !a.cardOpen {
		return
	}
	clip := a.lib.Find(a.cardFor)
	if clip == nil {
		a.cardOpen = false
		return
	}
	o := a.cardOpts
	if !a.cardShowDate {
		o.date = ""
	}
	o.source = ""
	if a.cardShowSource {
		o.source = a.cardSource
	}
	modal("card-window", &a.cardOpen, func() {
		// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
		w, h := c.Size()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if narrowLayout { // a phone: the card drawn small to the page's width, what sets it under it
			ui.ScrollView().Key("card-page").Style(mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinHeight(0), mygostyle.Width(mygostyle.Fill)).Children(func() {
				ui.Column().Style(mygostyle.Gap(16), mygostyle.Padding(0, 0, 24, 0), mygostyle.Width(mygostyle.Fill)).Children(func() {
					ui.Text("分享卡片").Style(mygostyle.FontSize(17), mygostyle.FontWeight(mygostyle.Bold))
					a.cardPreview(o, w-2*pagePad())
					ui.Column().Style(mygostyle.Gap(14), mygostyle.Width(mygostyle.Fill)).Children(func() { a.cardControls(o, clip) })
				})
			})
			return
		}
		ui.Row().Style(mygostyle.Gap(20), mygostyle.Align(mygostyle.Start)).Children(func() {
			// TODO(mygo 1.0): .MaxHeight(h - 140) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Key("card-preview").Style(mygostyle.MaxHeight(h-140), mygostyle.Width(cardWidth+8)).Children(func() {
				cardView(o, nil)
			})
			// TODO(mygo 1.0): .Width(min(280, w-cardWidth-160)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(mygostyle.Gap(14), mygostyle.Width(min(280, w-cardWidth-160))).Children(func() { a.cardControls(o, clip) })
		})
	})
}

// cardPreview is the card drawn to a width narrower than its own, as a
// phone has it: scaled whole, so that it reads as it will be saved, its
// height that of the frame before (as diaFigure's).
func (a *app) cardPreview(o cardOpts, room float32) {
	c := ui.Current()
	s := min(1, room/cardWidth)
	natH := float32(0)
	if b := a.cardHandle.Bounds(); b.H > 0 {
		natH = b.H
	}
	ui.Box().Key("card-small").Style(mygostyle.Width(cardWidth*s), mygostyle.Height(max(natH, 1)*s)).Style(mygostyle.NoShrink(true)).Children(func() {
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
		in := ui.Column().Key("own").Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Top(0), mygostyle.Width(cardWidth)).TransformOrigin(0, 0).Style(mygostyle.Scale(s, s))
		if natH == 0 {
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			in.Style(ui.LiveOpacity(0))
			// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
			c.Invalidate()
		}
		in.Children(func() { cardView(o, &a.cardHandle) })
	})
}

// cardControls are what sets a card: its style, its words, and saving it.
func (a *app) cardControls(o cardOpts, clip *library.Clip) {
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !narrowLayout {
		ui.Text("分享卡片").Style(mygostyle.FontSize(17), mygostyle.FontWeight(mygostyle.Bold))
	}
	ui.Field("样式", func() {
		names := make([]string, len(cardStyles))
		for i, s := range cardStyles {
			names[i] = s.name
		}
		ui.Row().Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
			if i := segmented("card-style", "卡片样式", names, a.cardOpts.style); i != a.cardOpts.style {
				a.cardOpts.style = i
				a.cfg.CardStyle = a.cardOpts.style
				a.cfg.save()
			}
		})
	})
	ui.Field("内容", func() {
		// TODO(mygo 1.0): area no longer takes a context: give the key to the element it makes with .Key
		area(&a.cardOpts.text).Lines(4, 12).Label("卡片内容")
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if cardStyles[a.cardOpts.style].kind == "mint" {
		ui.Field("题记", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep a.cardOpts.heading in a *ui.Signal and pass it
			ui.TextInput(&a.cardOpts.heading).Placeholder("写下一个想法").Key("card-heading").Label("卡片题记")
		})
	}
	ui.Row().Style(mygostyle.Gap(8), mygostyle.Align(mygostyle.Center)).Children(func() {
		// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep a.cardShowDate in a *ui.Signal and pass it
		ui.Checkbox(&a.cardShowDate, "日期")
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.cardSource != "" {
			// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep a.cardShowSource in a *ui.Signal and pass it
			ui.Checkbox(&a.cardShowSource, "来源")
		}
	})
	ui.Row().Style(mygostyle.Gap(8)).Children(func() {
		inkButton("保存图片…", true).OnClick(func() {
			a.saveCard(o, clip)
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if !narrowLayout && iconButton(iconClose, "关闭", "关闭", 28, true).Clicked() { // a phone's page has ‹ 返回
			a.cardOpen = false
		}
	})
	ui.Text("保存为 2 倍清晰度的 PNG，可以直接发朋友圈或小红书。").Style(mygostyle.FontSize(11), mygostyle.TextColor(mygostyle.Palette.TextMuted))
}

// saveCard asks where to save a card and saves it.
func (a *app) saveCard(o cardOpts, clip *library.Clip) {
	name := clip.Label()
	if r := []rune(name); len(r) > 20 {
		name = string(r[:20])
	}
	a.plat.SaveFile(name+".png", "png", func(path string) {
		if path == "" {
			return
		}
		if !strings.EqualFold(filepath.Ext(path), ".png") {
			path += ".png"
		}
		data, err := cardImage(o)
		if err == nil {
			err = os.WriteFile(path, data, 0o644)
		}
		if err != nil {
			a.libFail("保存图片失败：" + err.Error())
			return
		}
		a.tell("已保存卡片")
		a.plat.ShowInFolder(path)
	})
}
