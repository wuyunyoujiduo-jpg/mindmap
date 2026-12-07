package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/diagram"
)

// flowAsKeys are the two ways a flow shows, in the bar at its corner: a
// drawing of boxes and arrows, or its steps.
func (a *app) flowAsKeys(f *diaFile) {
	steps := a.flowSteps(f)
	tab := func(text, tip string, on bool, as int) {
		// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.Box().Key("as:"+text).Style(style.Height(28), style.Padding(0, 10), style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
			Text.Alpha(0))).Label("流程显示成" + text).Tooltip(tip)

		hoverLook(b)
		ink := style.Palette.TextMuted
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case on:
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(style.Background(style.Palette.Accent.Alpha(0.12)))
			ink = style.Palette.Accent
		case b.Hovered():
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(style.Background(style.Palette.SurfaceHover))
		}
		// TODO(mygo 1.0): this handler changes a.dia.as, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			a.dia.as = as
		})
		b.Children(func() {
			txt := ui.Text(text).Style(style.FontSize(textCaption), style.TextColor(ink), style.NoWrap(true)).PassThrough(true)
			if on {
				// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
				txt.Style(style.FontWeight(700))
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
func (a *app) diaSteps(f *diaFile) {
	c := ui.Current()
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
		bg, ink := diaBlue.Alpha(0.14), style.Palette.Text
		switch n.Kind {
		case diagram.KindEnd:
			bg, ink = style.Palette.Text.Alpha(0.06), ink2(t)
		case diagram.KindOK:
			bg = style.Palette.Success.Alpha(0.18)
		case diagram.KindBad:
			bg = style.Palette.Danger.Alpha(0.13)
		}
		// TODO(mygo 1.0): .Border(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Opacity(dim(nodeLit(n.ID))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.Box().Key(k).Style(style.Height(24), style.Padding(0, 8), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer), style.Background(bg), style.BorderWidth(1.5), style.BorderColor(style.Palette.
			Text.Alpha(0)), style.Opacity(dim(nodeLit(n.ID)))).Label(n.Title)

		hoverLook(b)
		if a.dia.pick == n.ID || lit != nil && lit.cur[n.ID] {
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Style(style.BorderWidth(1.5), style.BorderColor(style.Palette.Accent))
		}
		// TODO(mygo 1.0): this handler changes a.dia.pick, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			a.dia.pick = n.ID
		})
		b.Children(func() {
			ui.Text(n.Title).Style(style.FontSize(textCaption+0.5), style.TextColor(ink), style.NoWrap(true), style.MaxWidth(150), style.Ellipsis("…")).PassThrough(true)
		})
	}
	var exits func(k string, xs []diagram.Exit, depth int)
	exits = func(k string, xs []diagram.Exit, depth int) {
		for i, x := range xs {
			hot := lit != nil && lit.hot[x.Edge]
			// TODO(mygo 1.0): .Opacity(dim(edgeLit(x.Edge))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Row().Key(fmt.Sprint(k, i)).Style(style.Wrap(true), style.Gap(6), style.GapY(4), style.Align(style.Center), style.Padding(0, 0, 0, float32(depth)*18), style.Opacity(dim(edgeLit(x.Edge)))).Transition(easeLook).Children(func() {
				ink := ink2(t)
				if hot {
					ink = style.Palette.Accent
				}
				ui.Text("↳ "+cmpOr(x.Label, "另一条路")).Style(style.FontSize(textSmall), style.TextColor(ink), style.NoWrap(true))
				for j, id := range x.Pass {
					if n := g.Node(id); n != nil {
						ui.Text("→").Style(style.FontSize(textCaption), style.TextColor(faint(t)))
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
					// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.09)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ref := ui.Row().Key("to").Style(style.Height(24), style.Padding(0, 8), style.Gap(4), style.Radius(radiusSmall), style.Align(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer), style.Background(style.Palette.
						Accent.Alpha(0.09))).Label(fmt.Sprintf("%s第 %d 步", word, x.To)).Tooltip("看这一步")
					hoverLook(ref)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					ref.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.16))))
					// TODO(mygo 1.0): this handler changes a.diaReveal, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					ref.OnClick(func() {
						a.dia.pick, a.diaReveal = to.ID, to.ID
					})
					ref.Children(func() {
						ui.Text(word+" "+circled(x.To)).Style(style.FontSize(textCaption+0.5), style.FontWeight(700), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
						ui.Text(to.Title).Style(style.FontSize(textCaption+0.5), style.TextColor(style.Palette.Accent), style.NoWrap(true), style.MaxWidth(120), style.Ellipsis("…")).PassThrough(true)
					})
				case x.Join != "":
					if n := g.Node(x.Join); n != nil {
						ui.Text("→ 同上面的「"+n.Title+"」").Style(style.FontSize(textCaption+0.5), style.TextColor(style.Palette.TextMuted), style.NoWrap(true))
					}
				case len(x.More) == 0 && len(x.Pass) > 0:
					ui.Text("到此结束").Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.NoWrap(true))
				}
			})
			exits(fmt.Sprint(k, i, "-"), x.More, depth+1)
		}
	}
	a.diaRoom("dia-steps-room", false).Children(func() {
		a.diaRoom("dia-steps", true).Children(func() {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Key("steps").Style(style.MaxWidth(820), style.Width(style.Fill), style.AlignSelf(style.Center)).Style(style.Padding(4, 20, 20+36*b2f(!a.diaBare))).Children(func() {
				lane := -1
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for i, s := range steps {
					n := g.Node(s.Node)
					if n == nil {
						continue
					}
					r := ui.Row().Key(n.ID).Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Stretch))
					if i == reveal { // told, walked or gone to, and maybe off the page
						// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
						r.ScrollIntoView()
					}
					r.Children(func() {
						// The rail: the step's number on the line of the order, and
						// under it what is asked to go on.
						// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
						rail := ui.Column().Key("rail").Style(style.Width(34), style.NoShrink(true), style.Align(style.Center), style.Gap(3)).Style(style.Padding(9, 0, 0))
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
							// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.07)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Opacity(dim(nodeLit(n.ID))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							num := ui.Box().Key("n").Style(style.Width(22), style.Height(22)).Style(style.Radius(11), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.Text.Alpha(0.07)), style.Opacity(dim(nodeLit(n.ID)))).Transition(easeLook)
							if lit != nil && lit.cur[n.ID] {
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								num.Style(style.Background(style.Palette.Accent))
							}
							num.Children(func() {
								ink := ink2(t)
								if lit != nil && lit.cur[n.ID] {
									ink = style.Palette.AccentText
								}
								ui.Text(strconv.Itoa(i+1)).Style(style.FontSize(11), style.FontWeight(700), style.TextColor(ink), style.FontFeatures("tnum"))
							})
							if next := strings.TrimSpace(s.Next); next != "" {
								// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
								ui.Text(next).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.Background(style.Palette.Background), style.Padding(1, 2), style.NoWrap(true), style.MaxWidth(60), style.Ellipsis("…")).Style(style.Margin(4, 0, 0))
							}
						})
						// Who does it, said where the flow changes hands.
						if lanes {
							// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
							who := ui.Box().Key("who").Style(style.Width(92), style.NoShrink(true)).Style(style.Padding(11, 0, 0))
							if n.Lane != lane && n.Lane < len(g.Lanes) {
								lane = n.Lane
								who.Children(func() {
									ui.Text(g.Lanes[n.Lane]).Style(style.FontSize(textCaption), style.FontWeight(700), style.LetterSpacing(0.4), style.TextColor(style.Palette.TextMuted), style.MaxLines(2))
								})
							}
						}
						// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
						ui.Column().Key("body").Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(8)).Style(style.Padding(0, 0, 14)).Children(func() {
							a.diaStepBox(*n, lit, dim(nodeLit(n.ID)), slices.ContainsFunc(n.Src, func(id string) bool { return changed[id] }))
							exits("x", s.Exits, 0)
						})
					})
				}
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if !a.diaBare {
			lifted(ui.Row().Key("dia-as").Style(style.Position(style.Absolute), style.Right(14), style.Bottom(8), style.Gap(0), style.Padding(3, 5), style.Radius(radiusPill), style.Align(style.Center), style.Background(cardColor(t))), t).Children(func() { a.flowAsKeys(f) })
		}
	})
}

// diaStepBox is a step of a flow shown as steps: as its box in the
// drawing, but as wide as its words and no wider than a line.
func (a *app) diaStepBox(n diagram.Node, lit *diaLit, opacity float32, stale bool) {
	c := ui.Current()
	t := c.Theme()
	el := ui.Column().Key("box").Style(style.MinHeight(40), style.MinWidth(120), style.MaxWidth(360), style.Padding(8, 14), style.Gap(1), style.Radius(radiusPill), style.AlignSelf(style.Start), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Opacity(opacity)).Label(n.Title)
	hoverLook(el)
	tint := float32(0.14)
	if t.Dark {
		tint = 0.24
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if el.Hovered() {
		tint += 0.09
	}
	ink, sub := style.Palette.Text, ink2(t)
	bold := false
	edge := style.Palette.Text.Alpha(0)
	switch n.Kind {
	case diagram.KindDecision: // a question: outlined, as its diamond is
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Background(diaBlue.Alpha(tint - 0.14)))
		edge = diaBlue.Alpha(0.6)
	case diagram.KindStart:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Background(style.Palette.Text))
		ink, sub, bold = style.Palette.Background, style.Palette.Background.Alpha(0.7), true
	case diagram.KindEnd:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Background(style.Palette.Text.Alpha(0.045 + (tint-0.14)/2)))
		ink = ink2(t)
	case diagram.KindOK:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Background(style.Palette.Success.Alpha(tint + 0.04)))
	case diagram.KindBad:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Background(style.Palette.Danger.Alpha(tint - 0.01)))
	default:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		el.Style(style.Background(diaBlue.Alpha(tint)))
	}
	switch {
	case lit != nil && lit.miss == n.ID:
		edge = style.Palette.Warning
	case a.dia.pick == n.ID || lit != nil && lit.cur[n.ID]:
		edge = style.Palette.Accent
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	el.Style(style.BorderWidth(1.5), style.BorderColor(edge))
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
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
		title := ui.Text(n.Title).Style(style.FontSize(textBody), style.TextColor(ink)).PassThrough(true)
		if bold {
			// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
			title.Style(style.FontWeight(700))
		}
		if n.Sub != "" {
			ui.Text(n.Sub).Style(style.FontSize(textCaption), style.TextColor(sub)).PassThrough(true)
		}
		if stale { // what it was drawn from has changed
			ui.Box().Key("stale").Style(style.Position(style.Absolute), style.Right(-3), style.Top(-3), style.Radius(5), style.Background(style.Palette.Warning), style.BorderWidth(2), style.BorderColor(style.Palette.Background)).Style(style.Width(10), style.Height(10)).PassThrough(true)
		}
	})
}
