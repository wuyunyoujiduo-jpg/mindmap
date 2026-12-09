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
	if a.diaBare {
		return ui.Column().Key(key).Style(style.Width(style.Fill))
	}
	if !scroll {
		return ui.Column().Key(key).Style(style.Grow(1), style.Basis(0), style.MinHeight(0))
	}
	if strings.HasPrefix(key, "dia-graph:") {
		return keepBox("dia-body", scrollView().Style(style.Overflow(style.ScrollBoth), style.Grow(1), style.Basis(0), style.MinHeight(0)).Key(key).Ref(&a.diaBody))
	}
	return keepBox("dia-body", scrollView().Key(key).Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Ref(&a.diaBody))
}

// figWidth is how wide a kind is as a figure, at its own size: a drawing
// as its layout is, the rest a column to read.
func (a *app) figWidth(f *diaFile, kind string, as int) float32 {
	defer wrote(inDia | inLib)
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
	defer wrote(inDia)
	was, bare := a.dia, a.diaBare
	a.dia, a.diaBare = diaState{node: f.Node, kind: kind, as: as}, true
	defer func() { defer wrote(inDia); a.dia, a.diaBare = was, bare }()
	natW := a.figWidth(f, kind, as)
	key := fmt.Sprint(f.Node, kind, as, f.Updated.UnixNano(), f.Lean)
	if a.figNat == nil || len(a.figNat) > 64 {
		a.figNat = map[string]float32{}
	}
	natH := a.figNat[key]
	if natH == 0 && a.figLast == key { // drawn in the frame before: as tall as it came out
		if b := boxOf("fig:" + key); b.H > 0 {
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
		in := ui.Column().Key("own").Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(natW)).Ref(&a.figHandle).Style(style.Origin(0, 0), style.Scale(s))
		keepBox("fig:"+key, in)
		if natH == 0 { // unseen till laid out: keepBox makes the view anew then
			in.Style(style.Opacity(float32(0)))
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
		if still := ui.Box().Key("still").Style(style.Position(style.Absolute), style.Left(0), style.Top(0)).Style(style.Width(natW*s), style.Height(max(natH, 1)*s)).Label("图"); a.presenting {
			still.OnClick(func() { a.later(a.nextSlide) })
		}
	})
}

// presentDia puts a set's diagrams among its canvas's slides, or takes
// them out.
func (a *app) presentDia(f *diaFile, on bool) {
	defer wrote(inMap | inDia | inLib)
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
	defer wrote(inServices)
	name := cmpOr(f.Title, "图解") + " - " + diaKinds[kind]
	a.plat.SaveFile(name+".png", "png", func(path string) {
		defer wrote(inServices | inMap)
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
	defer wrote(inDia)
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	const margin, head = 28, 44
	w := a.figWidth(f, kind, as)
	last, handle := a.figLast, a.figHandle // the window's own figure is not this one's
	defer func() { defer wrote(inDia); a.figLast, a.figHandle = last, handle }()
	a.figLast = ""
	// Made anew by again, not by the app's redraw: the window is no
	// window of the app's (bridge.go), and its figure is drawn as its
	// size measured asks (keepBox), once it is.
	again := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		c := ui.Current()
		t := quietTheme(themeNow(c))
		c.SetTheme(t)
		ui.Dynamic(func() {
			again.Get()
			ui.Untrack(func() struct{} {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(t.Background), style.Padding(margin), style.Gap(14)).Children(func() {
					ui.Row().Style(style.Height(head-14), style.Gap(8), style.Align(style.Center)).Children(func() {
						ui.Text(cmpOr(f.Title, "图解")).Style(style.FontSize(textTitle+2), style.FontWeight(700), style.NoWrap(true))
						ui.Text(diaKinds[kind]).Style(style.FontSize(textBody), style.TextColor(t.TextMuted), style.NoWrap(true))
					})
					a.diaFigure(f, kind, as, w, 100000)
				})
				return struct{}{}
			})
		})
	}, w+2*margin, 600)
	tt.Frame() // drawn unseen, to be measured
	tt.Frame() // measured
	again.Set(1)
	tt.Frame() // made as measured
	key := fmt.Sprint(f.Node, kind, as, f.Updated.UnixNano(), f.Lean)
	h := a.figNat[key]
	if h <= 0 {
		return nil, fmt.Errorf("没有可导出的图")
	}
	tt.Resize(w+2*margin, float32(int(h+0.5))+2*margin+head)
	tt.SetScale(exportScale)
	tt.Frame()
	tt.Frame()
	var buf bytes.Buffer
	if err := png.Encode(&buf, tt.Image()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
