package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/diagram"
)

// flowAsKeys are the two ways a flow shows, in the bar at its corner: a
// drawing of boxes and arrows, or its steps.
func (a *app) flowAsKeys(c *ui.Context, f *diaFile) {
	t := c.Theme()
	steps := a.flowSteps(f)
	tab := func(text, tip string, on bool, as int) {
		b := ui.Box(c.Key("as:"+text)).Height(28).Padding(0, 10).Radius(6).Center().Cursor(ui.CursorPointer).Label("流程显示成" + text).Tooltip(tip).
			Background(t.Text.Alpha(0))
		hoverLook(b)
		ink := t.TextMuted
		switch {
		case on:
			b.Background(t.Accent.Alpha(0.12))
			ink = t.Accent
		case b.Hovered():
			b.Background(t.SurfaceHover)
		}
		if b.Clicked() {
			a.dia.as = as
		}
		b.Children(func() {
			txt := ui.Text(c, text).FontSize(textCaption).TextColor(ink).NoWrap().PassThrough()
			if on {
				txt.FontWeight(700)
			}
		})
	}
	tab("图", "画成方框和连线：先后和分支一眼看全", !steps, flowAsGraph)
	tab("步骤", "一步一行，岔路和回头写在那一步旁边：连线多的时候不乱", steps, flowAsSteps)
}

// circled is a step's number as it is named in a line: ① to ⑳, then (21).
func circled(n int) string {
	if n >= 1 && n <= 20 {
		return string(rune('①' + n - 1))
	}
	return "(" + strconv.Itoa(n) + ")"
}

// diaSteps shows a flow as steps: its main way a step a line, numbered in
// the order taken, with who does it where the flow has lanes; and by each
// step the other ways out of it, said in words: what they pass, and which
// step they come back or leap on to, a number to go to and not a line to
// follow. A flow whose arrows go back and across reads so where a drawing
// of it does not; the drawing is a key away.
func (a *app) diaSteps(c *ui.Context, f *diaFile) {
	t := c.Theme()
	g := f.Flow
	steps, _ := diaStepsOf(g)
	lit := a.diaLight(f)
	changed := a.diaChanges(f).changed
	nodeLit := func(id string) bool { return lit == nil || lit.nodes == nil || lit.nodes[id] }
	edgeLit := func(i int) bool { return lit == nil || lit.edges == nil || lit.edges[i] }
	dim := func(on bool) float32 {
		if on {
			return 1
		}
		return 0.25
	}
	lanes := len(g.Lanes) > 1
	// The row of a node: its own, or the one of the way out it is passed on.
	row := map[string]int{}
	for i, s := range steps {
		row[s.Node] = i
		var pass func(xs []diagram.Exit)
		pass = func(xs []diagram.Exit) {
			for _, x := range xs {
				for _, id := range x.Pass {
					row[id] = i
				}
				pass(x.More)
			}
		}
		pass(s.Exits)
	}
	reveal := -1
	if r, ok := row[a.diaReveal]; ok && a.diaReveal != "" {
		reveal = r
	}
	a.diaReveal = ""
	// A node passed on a way out: a small chip of its kind's color.
	chip := func(k any, n *diagram.Node) {
		bg, ink := diaBlue.Alpha(0.14), t.Text
		switch n.Kind {
		case diagram.KindEnd:
			bg, ink = t.Text.Alpha(0.06), ink2(t)
		case diagram.KindOK:
			bg = t.Success.Alpha(0.18)
		case diagram.KindBad:
			bg = t.Danger.Alpha(0.13)
		}
		b := ui.Box(c.Key(k)).Height(24).Padding(0, 8).Radius(radiusSmall).Center().Shrink(0).Cursor(ui.CursorPointer).Label(n.Title).
			Background(bg).Border(1.5, t.Text.Alpha(0)).Opacity(dim(nodeLit(n.ID)))
		hoverLook(b)
		if a.dia.pick == n.ID || lit != nil && lit.cur[n.ID] {
			b.Border(1.5, t.Accent)
		}
		if b.Clicked() {
			a.dia.pick = n.ID
		}
		b.Children(func() {
			ui.Text(c, n.Title).FontSize(textCaption + 0.5).TextColor(ink).NoWrap().MaxWidth(150).Ellipsis("…").PassThrough()
		})
	}
	var exits func(k string, xs []diagram.Exit, depth int)
	exits = func(k string, xs []diagram.Exit, depth int) {
		for i, x := range xs {
			hot := lit != nil && lit.hot[x.Edge]
			ui.Row(c.Key(fmt.Sprint(k, i))).Wrap().Gap(6).GapY(4).AlignItems(ui.Center).Padding(0, 0, 0, float32(depth)*18).
				Opacity(dim(edgeLit(x.Edge))).Transition(easeLook).Children(func() {
				ink := ink2(t)
				if hot {
					ink = t.Accent
				}
				ui.Text(c, "↳ "+cmpOr(x.Label, "另一条路")).FontSize(textSmall).TextColor(ink).NoWrap()
				for j, id := range x.Pass {
					if n := g.Node(id); n != nil {
						ui.Text(c, "→").FontSize(textCaption).TextColor(faint(t))
						chip(fmt.Sprint("pass", j), n)
					}
				}
				switch {
				case x.To > 0:
					to := g.Node(steps[x.To-1].Node)
					word := "跳到"
					if x.Back {
						word = "回到"
					}
					ref := ui.Row(c.Key("to")).Height(24).Padding(0, 8).Gap(4).Radius(radiusSmall).AlignItems(ui.Center).Shrink(0).Cursor(ui.CursorPointer).
						Label(fmt.Sprintf("%s第 %d 步", word, x.To)).Tooltip("看这一步").Background(t.Accent.Alpha(0.09))
					hoverLook(ref)
					if ref.Hovered() {
						ref.Background(t.Accent.Alpha(0.16))
					}
					if ref.Clicked() {
						a.dia.pick, a.diaReveal = to.ID, to.ID
					}
					ref.Children(func() {
						ui.Text(c, word+" "+circled(x.To)).FontSize(textCaption + 0.5).FontWeight(700).TextColor(t.Accent).NoWrap().PassThrough()
						ui.Text(c, to.Title).FontSize(textCaption + 0.5).TextColor(t.Accent).NoWrap().MaxWidth(120).Ellipsis("…").PassThrough()
					})
				case x.Join != "":
					if n := g.Node(x.Join); n != nil {
						ui.Text(c, "→ 同上面的「"+n.Title+"」").FontSize(textCaption + 0.5).TextColor(t.TextMuted).NoWrap()
					}
				case len(x.More) == 0 && len(x.Pass) > 0:
					ui.Text(c, "到此结束").FontSize(textCaption).TextColor(faint(t)).NoWrap()
				}
			})
			exits(fmt.Sprint(k, i, "-"), x.More, depth+1)
		}
	}
	a.diaRoom(c, "dia-steps-room", false).Children(func() {
		a.diaRoom(c, "dia-steps", true).Children(func() {
			ui.Column(c.Key("steps")).MaxWidth(820).FillWidth().Padding(4, 20, 20+36*b2f(!a.diaBare)).AlignSelf(ui.Center).Children(func() {
				lane := -1
				for i, s := range steps {
					n := g.Node(s.Node)
					if n == nil {
						continue
					}
					r := ui.Row(c.Key(n.ID)).FillWidth().Gap(12).AlignItems(ui.Stretch)
					if i == reveal { // told, walked or gone to, and maybe off the page
						r.ScrollIntoView()
					}
					r.Children(func() {
						// The rail: the step's number on the line of the order, and
						// under it what is asked to go on.
						rail := ui.Column(c.Key("rail")).Width(34).Shrink(0).AlignItems(ui.Center).Padding(9, 0, 0).Gap(3)
						first, last := i == 0, i == len(steps)-1 || steps[i].Next == ""
						rail.Draw(func(p *ui.Painter, b ui.Rect) {
							x := b.X + b.W/2
							if !first && steps[i-1].Next != "" {
								p.Line(x, b.Y, x, b.Y+9, 1.4, faint(t).Alpha(0.6))
							}
							if !last {
								p.Line(x, b.Y+31, x, b.Y+b.H, 1.4, faint(t).Alpha(0.6))
							}
						})
						rail.Children(func() {
							num := ui.Box(c.Key("n")).Size(22, 22).Radius(11).Center().Background(t.Text.Alpha(0.07)).Opacity(dim(nodeLit(n.ID))).Transition(easeLook)
							if lit != nil && lit.cur[n.ID] {
								num.Background(t.Accent)
							}
							num.Children(func() {
								ink := ink2(t)
								if lit != nil && lit.cur[n.ID] {
									ink = t.AccentText
								}
								ui.Text(c, strconv.Itoa(i+1)).FontSize(11).FontWeight(700).TextColor(ink).FontFeatures("tnum")
							})
							if next := strings.TrimSpace(s.Next); next != "" {
								ui.Text(c, next).FontSize(11).TextColor(t.TextMuted).Background(t.Background).Padding(1, 2).NoWrap().MaxWidth(60).Ellipsis("…").Margin(4, 0, 0)
							}
						})
						// Who does it, said where the flow changes hands.
						if lanes {
							who := ui.Box(c.Key("who")).Width(92).Shrink(0).Padding(11, 0, 0)
							if n.Lane != lane && n.Lane < len(g.Lanes) {
								lane = n.Lane
								who.Children(func() {
									ui.Text(c, g.Lanes[n.Lane]).FontSize(textCaption).FontWeight(700).LetterSpacing(0.4).TextColor(t.TextMuted).Wrap().MaxLines(2)
								})
							}
						}
						ui.Column(c.Key("body")).Grow(1).Basis(0).MinWidth(0).Padding(0, 0, 14).Gap(8).Children(func() {
							a.diaStepBox(c, *n, lit, dim(nodeLit(n.ID)), slices.ContainsFunc(n.Src, func(id string) bool { return changed[id] }))
							exits("x", s.Exits, 0)
						})
					})
				}
			})
		})
		if !a.diaBare {
			lifted(ui.Row(c.Key("dia-as")).Absolute().Right(14).Bottom(8).Gap(0).Padding(3, 5).Radius(radiusPill).AlignItems(ui.Center).
				Background(cardColor(t)), t).Children(func() { a.flowAsKeys(c, f) })
		}
	})
}

// diaStepBox is a step of a flow shown as steps: as its box in the
// drawing, but as wide as its words and no wider than a line.
func (a *app) diaStepBox(c *ui.Context, n diagram.Node, lit *diaLit, opacity float32, stale bool) {
	t := c.Theme()
	el := ui.Column(c.Key("box")).MinHeight(40).MinWidth(120).MaxWidth(360).Padding(8, 14).Gap(1).Radius(radiusPill).AlignSelf(ui.Start).
		Justify(ui.Center).Cursor(ui.CursorPointer).Label(n.Title).Opacity(opacity)
	hoverLook(el)
	tint := float32(0.14)
	if t.Dark {
		tint = 0.24
	}
	if el.Hovered() {
		tint += 0.09
	}
	ink, sub := t.Text, ink2(t)
	bold := false
	edge := t.Text.Alpha(0)
	switch n.Kind {
	case diagram.KindDecision: // a question: outlined, as its diamond is
		el.Background(diaBlue.Alpha(tint - 0.14))
		edge = diaBlue.Alpha(0.6)
	case diagram.KindStart:
		el.Background(t.Text)
		ink, sub, bold = t.Background, t.Background.Alpha(0.7), true
	case diagram.KindEnd:
		el.Background(t.Text.Alpha(0.045 + (tint-0.14)/2))
		ink = ink2(t)
	case diagram.KindOK:
		el.Background(t.Success.Alpha(tint + 0.04))
	case diagram.KindBad:
		el.Background(t.Danger.Alpha(tint - 0.01))
	default:
		el.Background(diaBlue.Alpha(tint))
	}
	switch {
	case lit != nil && lit.miss == n.ID:
		edge = t.Warning
	case a.dia.pick == n.ID || lit != nil && lit.cur[n.ID]:
		edge = t.Accent
	}
	el.Border(1.5, edge)
	if el.Clicked() {
		switch {
		case a.dia.way == diaTell:
			if f := a.diaOf(a.dia.node); f != nil && f.Flow != nil {
				for i, st := range f.Flow.Tell {
					if slices.Contains(st.Nodes, n.ID) {
						a.dia.step = i
						break
					}
				}
			}
		case a.dia.pick == n.ID:
			a.dia.pick = ""
		default:
			a.dia.pick = n.ID
		}
	}
	el.Children(func() {
		title := ui.Text(c, n.Title).FontSize(textBody).TextColor(ink).Wrap().PassThrough()
		if bold {
			title.FontWeight(700)
		}
		if n.Sub != "" {
			ui.Text(c, n.Sub).FontSize(textCaption).TextColor(sub).Wrap().PassThrough()
		}
		if stale { // what it was drawn from has changed
			ui.Box(c.Key("stale")).Absolute().Right(-3).Top(-3).Size(10, 10).Radius(5).Background(t.Warning).Border(2, t.Background).PassThrough()
		}
	})
}
