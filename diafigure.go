package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// diaRoom is the room a kind is drawn in: one that fills the page and,
// where scroll is set, scrolls; or, drawn bare as a figure (diaFigure), a
// plain column as tall as what is in it.
func (a *app) diaRoom(key string, scroll bool) ui.Element {
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.diaBare {
		return ui.Column().Key(key).Style(style.Width(style.Fill))
	}
	if !scroll {
		return ui.Column().Key(key).Style(style.Grow(1), style.Basis(0), style.MinHeight(0))
	}
	if strings.HasPrefix(key, "dia-graph:") {
		// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
		return ui.ScrollView().Style(style.Overflow(style.ScrollBoth), style.Grow(1), style.Basis(0), style.MinHeight(0)).Key(key).Bind(&a.diaBody)
	}
	return ui.ScrollView().Key(key).Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Bind(&a.diaBody)
}

// figWidth is how wide a kind is as a figure, at its own size: a drawing
// as its layout is, the rest a column to read.
func (a *app) figWidth(f *diaFile, kind string, as int) float32 {
	steps := kind == "flow" && f.Flow != nil && (as == flowAsSteps || as == flowAsSuits && stepsSuit(f.Flow))
	switch {
	case kind == "flow" && f.Flow != nil && !steps:
		return f.Flow.LayoutFlow().Width
	case kind == "state" && f.State != nil:
		return f.State.LayoutState().Width
	}
	return 760
}

// diaFigure draws a kind of a set as a figure, with nothing to press: at
// its own size while that fits in maxW by maxH, else scaled down to (and
// on a large slide, a little up). What it measures is known a frame after
// it is first drawn, which it then is, unseen.
func (a *app) diaFigure(f *diaFile, kind string, as int, maxW, maxH float32) {
	c := ui.Current()
	was, bare := a.dia, a.diaBare
	a.dia, a.diaBare = diaState{node: f.Node, kind: kind, as: as}, true
	defer func() { a.dia, a.diaBare = was, bare }()
	natW := a.figWidth(f, kind, as)
	key := fmt.Sprint(f.Node, kind, as, f.Updated.UnixNano(), f.Lean)
	if a.figNat == nil || len(a.figNat) > 64 {
		a.figNat = map[string]float32{}
	}
	natH := a.figNat[key]
	if natH == 0 && a.figLast == key { // drawn in the frame before: as tall as it came out
		if b := a.figHandle.Bounds(); b.H > 0 {
			natH = b.H
			a.figNat[key] = natH
		}
	}
	a.figLast = key
	s := float32(1)
	if natH > 0 {
		s = min(maxW/natW, maxH/natH, 1.6)
	}
	box := ui.Box().Key("figure:"+key).Style(style.Width(natW*s), style.Height(max(natH, 1)*s)).Style(style.NoShrink(true))
	box.Children(func() {
		// TODO(mygo 1.0): .Width(natW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
		// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
		in := ui.Column().Key("own").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(natW)).Bind(&a.figHandle).TransformOrigin(0, 0).Style(style.Scale(s, s))
		if natH == 0 {
			// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
			in.Style(ui.LiveOpacity(0))
			// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
			c.Invalidate()
		}
		in.Children(func() {
			switch {
			case a.flowSteps(f):
				a.diaSteps(f)
			case kind == "flow" && f.Flow != nil:
				a.diaGraph(f, f.Flow, true)
			case kind == "state" && f.State != nil:
				a.diaGraph(f, f.State, false)
			case kind == "table" && f.Table != nil:
				a.diaTable(f)
			case kind == "compare" && f.Compare != nil:
				a.diaCompare(f)
			case kind == "objects":
				a.diaObjects(f)
			}
		})
		// Over it, so that nothing of it is pressed: a press on a slide's
		// figure goes on to the next slide, as one beside it does.
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if still := ui.Box().Key("still").Style(style.Position(style.Absolute), style.Left(0), style.Top(0)).Style(style.Width(natW*s), style.Height(max(natH, 1)*s)).Label("图"); still.Clicked() && a.presenting {
			a.later(a.nextSlide)
		}
	})
}

// presentDia puts a set's diagrams among its canvas's slides, or takes
// them out.
func (a *app) presentDia(f *diaFile, on bool) {
	f.Present = on
	if err := a.writeDia(f); err != nil {
		a.saveErr = "保存图解失败：" + err.Error()
		return
	}
	if on {
		a.tellAct("放进演说了：在这个主题的那一页后面，每种图一页", "开始演说", func() { a.startPresenting(f.Node) })
	} else {
		a.tell("从演说里拿掉了")
	}
}

// askExportDia asks where to save the picture of a kind of a set, as it
// shows.
func (a *app) askExportDia(f *diaFile, kind string, as int) {
	name := cmpOr(f.Title, "图解") + " - " + diaKinds[kind]
	a.plat.SaveFile(name+".png", "png", func(path string) {
		if path == "" {
			return
		}
		if !strings.EqualFold(filepath.Ext(path), ".png") {
			path += ".png"
		}
		data, err := a.diaImage(f, kind, as)
		if err == nil {
			err = os.WriteFile(path, data, 0o644)
		}
		if err != nil {
			a.saveErr = "导出失败: " + err.Error()
			return
		}
		a.plat.ShowInFolder(path)
	})
}

// diaImage draws a kind of a set into a PNG: at its own size, on white,
// with what it is of over it, at twice its size for sharp text.
func (a *app) diaImage(f *diaFile, kind string, as int) (data []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	const margin, head = 28, 44
	w := a.figWidth(f, kind, as)
	last, handle := a.figLast, a.figHandle // the window's own figure is not this one's
	defer func() { a.figLast, a.figHandle = last, handle }()
	a.figLast = ""
	tt := ui.NewTester(func() {
		c := ui.Current()
		t := quietTheme(c.Theme())
		c.SetTheme(t)
		// TODO(mygo 1.0): .Background(t.Background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(t.Background), style.Padding(margin), style.Gap(14)).Children(func() {
			ui.Row().Style(style.Height(head-14), style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(cmpOr(f.Title, "图解")).Style(style.FontSize(textTitle+2), style.FontWeight(700), style.NoWrap(true))
				// TODO(mygo 1.0): .TextColor(t.TextMuted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(diaKinds[kind]).Style(style.FontSize(textBody), style.TextColor(t.TextMuted), style.NoWrap(true))
			})
			a.diaFigure(f, kind, as, w, 100000)
		})
	}, int(w)+2*margin, 600)
	tt.Frame() // drawn unseen, to be measured
	tt.Frame() // measured
	key := fmt.Sprint(f.Node, kind, as, f.Updated.UnixNano(), f.Lean)
	h := a.figNat[key]
	if h <= 0 {
		return nil, fmt.Errorf("没有可导出的图")
	}
	tt.SetSize(int(w)+2*margin, int(h+0.5)+2*margin+head)
	tt.SetScale(exportScale)
	tt.Frame()
	tt.Frame()
	var buf bytes.Buffer
	if err := png.Encode(&buf, tt.Image()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
