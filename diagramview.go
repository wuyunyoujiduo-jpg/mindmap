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

// The page of a topic's 图解 (diagram.go), in the canvas's place: its own
// head (the way back, the kinds, 重画), the diagram, and under it the
// three ways to read it. What is chosen in it says, in the right column,
// the topics of the map it was drawn from.

// diaKinds names the kinds of a set as its tabs do.
var diaKinds = map[string]string{"flow": "流程", "state": "状态", "table": "判定表", "objects": "名词", "compare": "对比"}

// diaLit is what of a diagram is lit while it is told or walked: nil
// lights all.
type diaLit struct {
	nodes map[string]bool // those lit
	cur   map[string]bool // those the step told is on
	edges map[int]bool
	hot   map[int]bool // the edges just taken
	miss  string       // the node a case cannot go on from
	rows  map[int]bool // of the table, from 1
	// cells are those of the comparison, each by its pick ("cell:2:1").
	cells map[string]bool
}

// diaLight works out what is lit of the kind shown.
func (a *app) diaLight(f *diaFile) *diaLit {
	set := func(ids []string) map[string]bool {
		m := map[string]bool{}
		for _, id := range ids {
			m[id] = true
		}
		return m
	}
	ints := func(ids []int) map[int]bool {
		m := map[int]bool{}
		for _, id := range ids {
			m[id] = true
		}
		return m
	}
	switch {
	case a.dia.way == diaRead && a.dia.noun >= 1 && a.dia.noun <= len(f.Objects) && a.dia.kind != "objects":
		return a.nounLight(f, f.Objects[a.dia.noun-1], a.dia.kind)
	case a.dia.way == diaTell && a.dia.kind == "compare" && f.Compare != nil:
		if shown := a.compareShown(f); len(shown) > 0 { // the row told
			return &diaLit{rows: map[int]bool{shown[min(a.dia.step, len(shown)-1)] + 1: true}}
		}
	case a.dia.way == diaTell && a.dia.kind == "flow" && f.Flow != nil && len(f.Flow.Tell) > 0:
		step := min(a.dia.step, len(f.Flow.Tell)-1)
		l := &diaLit{nodes: map[string]bool{}, cur: set(f.Flow.Tell[step].Nodes), edges: map[int]bool{}, hot: map[int]bool{}}
		for _, st := range f.Flow.Tell[:step+1] {
			for _, id := range st.Nodes {
				l.nodes[id] = true
			}
		}
		for i, e := range f.Flow.Edges {
			if l.nodes[e.From] && l.nodes[e.To] {
				l.edges[i] = true
				l.hot[i] = l.cur[e.To]
			}
		}
		return l
	case a.dia.way == diaCase && a.dia.cas < len(f.Cases):
		cs := f.Cases[a.dia.cas]
		switch {
		case a.dia.kind == "flow" && f.Flow != nil:
			edges := ints(f.Flow.PathEdges(cs.Flow))
			l := &diaLit{nodes: set(cs.Flow), edges: edges, hot: edges}
			if cs.Gap && len(cs.Flow) > 0 {
				l.miss = cs.Flow[len(cs.Flow)-1]
			}
			return l
		case a.dia.kind == "state" && f.State != nil:
			path := cs.States
			if len(path) > 0 { // from the dot they begin at, where it leads to the first
				for _, n := range f.State.Nodes {
					if n.Kind == diagram.KindStart && len(f.State.PathEdges([]string{n.ID, path[0]})) > 0 {
						path = append([]string{n.ID}, path...)
					}
				}
			}
			edges := ints(f.State.PathEdges(path))
			return &diaLit{nodes: set(path), edges: edges, hot: edges}
		case a.dia.kind == "table":
			l := &diaLit{rows: map[int]bool{}}
			if cs.Row > 0 {
				l.rows[cs.Row] = true
			}
			return l
		}
	}
	return nil
}

// diagramView is the page of the set shown.
func (a *app) diagramView() {
	f := a.diaOf(a.dia.node)
	if f != nil && a.file.SheetOf(f.Node) != a.doc { // another canvas was turned to
		a.dia, f = diaState{}, nil
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if f == nil { // none shows: what there is, and the topic chosen to draw
		a.dia = diaState{}
		ui.Column().Key("diagram-home").Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Children(func() {
			a.diaHome()
			a.sheetTabs()
		})
		return
	}
	if !slices.Contains(f.Kinds(), a.dia.kind) { // drawn again without it
		a.dia.kind, a.dia.pick, a.dia.way = f.Kinds()[0], "", diaRead
	}
	// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
	stage := ui.Column().Key("diagram").Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Focusable().FocusRing(false).Bind(&a.diaStage).Label("图解")
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	stage.HandleInput(a.diaKey)
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if a.diaFocus || stage.Pressed() {
		a.diaFocus = false
		a.diaStage.Focus()
	}
	stage.Children(func() {
		a.diaHead(f)
		a.diaStaleBar(f)
		if !a.panelShown() && a.dia.pick != "" {
			a.diaSourceStrip(f)
		}
		if a.diaBusy != f.Node {
			a.nounChip(f, a.diaLight(f))
		}
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case a.diaBusy == f.Node:
			ui.Column().Key("dia-busy").Style(style.Grow(1), style.Basis(0), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				ui.Box().Style(style.Width(300)).Children(func() { a.diaStages(f.Node) })
			})
		case a.flowSteps(f):
			a.diaSteps(f)
		case a.dia.kind == "flow":
			a.diaGraph(f, f.Flow, true)
		case a.dia.kind == "state":
			a.diaGraph(f, f.State, false)
		case a.dia.kind == "table":
			a.diaTable(f)
		case a.dia.kind == "compare":
			a.diaCompare(f)
		default:
			a.diaObjects(f)
		}
		if a.diaBusy != f.Node {
			a.diaWays(f)
		}
		a.sheetTabs()
	})
}

// diaKey is the keys of the page: Escape leaves a way of reading, then
// what is chosen, then the page; the arrows step through the telling.
func (a *app) diaKey(ev ui.InputEvent) bool {
	if ev.Kind != ui.InputKeyDown || ev.Mods != 0 {
		return false
	}
	f := a.diaOf(a.dia.node)
	if f == nil {
		return false
	}
	switch ev.Key {
	case ui.KeyEscape:
		switch {
		case a.dia.way != diaRead:
			a.dia.way = diaRead
		case a.dia.pick != "":
			a.dia.pick = ""
		case a.dia.noun != 0:
			a.dia.noun = 0
		default:
			a.later(a.closeDia)
		}
	case ui.KeyRight, ui.KeyDown, ui.KeyLeft, ui.KeyUp:
		by := 1
		if ev.Key == ui.KeyLeft || ev.Key == ui.KeyUp {
			by = -1
		}
		switch a.dia.way {
		case diaTell:
			a.tellStep(f, by)
		case diaRead:
			a.diaMove(f, ev.Key)
		default:
			return false
		}
	case ui.KeySpace, ui.KeyEnter:
		if a.dia.way != diaTell {
			return false
		}
		a.tellStep(f, 1)
	default:
		return false
	}
	return true
}

// diaMove takes what is chosen to the next by an arrow: on a graph, the
// box nearest that way; in the table and the nouns, the row above or
// below.
func (a *app) diaMove(f *diaFile, key ui.Key) {
	step := func(prefix string, n int) {
		at, _ := strconv.Atoi(strings.TrimPrefix(a.dia.pick, prefix))
		if !strings.HasPrefix(a.dia.pick, prefix) {
			at = 0
		}
		switch key {
		case ui.KeyDown:
			at++
		case ui.KeyUp:
			at--
		default:
			return
		}
		if at >= 1 && at <= n {
			a.dia.pick = prefix + strconv.Itoa(at)
		}
	}
	g := a.diaGraphOf(f)
	switch {
	case a.dia.kind == "table" && f.Table != nil:
		step("row:", len(f.Table.Rows))
		return
	case a.dia.kind == "objects":
		step("obj:", len(f.Objects))
		return
	case a.dia.kind == "compare" && f.Compare != nil:
		a.compareMove(f, key)
		return
	case g == nil:
		return
	case a.flowSteps(f):
		steps, _ := diaStepsOf(g)
		at := slices.IndexFunc(steps, func(s diagram.StepLine) bool { return s.Node == a.dia.pick })
		switch {
		case key == ui.KeyDown && at+1 < len(steps):
			at++
		case key == ui.KeyUp && at > 0:
			at--
		case at >= 0:
			return
		default:
			at = 0
		}
		a.dia.pick, a.diaReveal = steps[at].Node, steps[at].Node
		return
	}
	l := diaLayout(g, a.dia.kind == "flow")
	cur, ok := l.Boxes[a.dia.pick]
	if !ok || g.Node(a.dia.pick) == nil { // none chosen: where it begins
		for _, n := range g.Nodes {
			if n.Kind != diagram.KindStart || a.dia.kind == "flow" {
				a.dia.pick, a.diaReveal = n.ID, n.ID
				return
			}
		}
		return
	}
	dx, dy := float32(0), float32(0)
	switch key {
	case ui.KeyRight:
		dx = 1
	case ui.KeyLeft:
		dx = -1
	case ui.KeyDown:
		dy = 1
	default:
		dy = -1
	}
	best, bestAt := "", float32(0)
	for _, n := range g.Nodes {
		b := l.Boxes[n.ID]
		if n.ID == a.dia.pick || n.Kind == diagram.KindStart && a.dia.kind == "state" {
			continue
		}
		ox, oy := b.X+b.W/2-(cur.X+cur.W/2), b.Y+b.H/2-(cur.Y+cur.H/2)
		along, across := ox*dx+oy*dy, abs32(ox*dy)+abs32(oy*dx)
		if along <= 1 {
			continue
		}
		if d := along + 2*across; best == "" || d < bestAt { // that way first, then near
			best, bestAt = n.ID, d
		}
	}
	if best != "" {
		a.dia.pick, a.diaReveal = best, best
	}
}

// tellStep goes a step on or back in the telling; past its end, it is
// over.
func (a *app) tellStep(f *diaFile, by int) {
	if a.dia.kind == "compare" && f.Compare != nil { // a row a step
		switch n := a.dia.step + by; {
		case n >= len(a.compareShown(f)):
			a.dia.way = diaRead
		case n >= 0:
			a.dia.step = n
			a.diaReveal = "row:" + strconv.Itoa(a.compareShown(f)[n]+1)
		}
		return
	}
	if f.Flow == nil {
		return
	}
	switch n := a.dia.step + by; {
	case n >= len(f.Flow.Tell):
		a.dia.way = diaRead
	case n >= 0:
		a.dia.step = n
		a.diaReveal = f.Flow.Tell[n].Nodes[0]
	}
}

// diaHead is the row under the map's bar, whose tabs say 图解: which
// topic's it is, with the map's other sets under its name; its kinds, as
// quiet words, the one shown on the accent's tint (the map's views over it
// are a track with a pill, and two tracks one over the other read as one
// thing said twice); and what draws it again or forgets it.
func (a *app) diaHead(f *diaFile) {
	c := ui.Current()
	t := c.Theme()
	title := f.Title
	if n := a.file.Node(f.Node); n != nil {
		title = n.Title
	}
	ui.Row().Key("dia-head").Style(style.Height(40), style.Padding(0, 12, 4, 12), style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		name := ui.Row().Key("dia-set").Style(style.Height(30), style.Padding(0, 8), style.Gap(5), style.Radius(radiusPill), style.Align(style.Center), style.Shrink(1), style.MinWidth(0), style.Cursor(style.CursorPointer), style.Background(style.Palette.
			Text.Alpha(0))).Label("这张导图的图解").Tooltip("换一组图解，或看这张导图画过的全部")
		hoverLook(name)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		name.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.06))))
		name.Menu(func(m *ui.Menu) {
			for _, o := range a.mapDias() {
				n := a.file.Node(o.Node)
				label := n.Title
				if d := a.file.SheetOf(o.Node); d != nil && len(a.file.Sheets) > 1 {
					label += "  ·  " + d.Name()
				}
				if m.Item(label).Checked(o.Node == f.Node).Chosen() && o.Node != f.Node {
					id := o.Node
					a.later(func() { a.openDia(id, "") })
				}
			}
			m.Separator()
			if m.Item("全部图解，和画新的").Chosen() {
				a.later(func() { a.dia = diaState{} })
			}
		})
		name.Children(func() {
			ui.Text(title).Style(style.FontSize(textBody+1), style.FontWeight(700), style.NoWrap(true), style.MaxWidth(200), style.Ellipsis("…")).PassThrough(true)
			chevron(style.Palette.TextMuted)
		})
		ui.Box().Style(style.Width(1), style.Height(14), style.Background(hairline(t)), style.Margin(0, 6), style.NoShrink(true))
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, k := range f.Kinds() {
			on := a.dia.kind == k
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tab := ui.Box().Key("kind:"+k).Style(style.Height(28), style.Padding(0, 10), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer), style.Background(style.Palette.
				Text.Alpha(0))).Label("图解的" + diaKinds[k])
			hoverLook(tab)
			ink := t.Text.MixOklab(t.TextMuted, 0.6)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case on:
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				tab.Style(style.Background(style.Palette.Accent.Alpha(0.1)))
				ink = style.Palette.Accent
			case tab.Hovered():
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				tab.Style(style.Background(style.Palette.Text.Alpha(0.05)))
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if tab.Clicked() && !on {
				a.dia.kind, a.dia.pick = k, ""
				if a.dia.way == diaTell || a.dia.way == diaQuiz || k == "objects" || k == "compare" {
					a.dia.way = diaRead // told and asked on the kind it was begun on
				}
			}
			tab.Children(func() {
				// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				txt := ui.Text(diaKinds[k]).Style(style.FontSize(textSmall), style.TextColor(ink), style.NoWrap(true)).PassThrough(true)
				if on {
					// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
					txt.Style(style.FontWeight(700))
				}
			})
		}
		ui.Spacer()
		busy := a.diaBusy != ""
		again := busyKey("重画", "照现在的导图再画一遍", busy, true, false)
		if busyClicked(again, busy, true) {
			a.later(func() { a.drawDia(f.Node, f.Told) })
		}
		iconButton(iconMore, "图解的更多操作", "更多", 30, true).Menu(func(m *ui.Menu) {
			if m.Item("回到导图").Chosen() {
				a.later(a.closeDia)
			}
			if m.Item("导出成图片…").Chosen() {
				kind, as := a.dia.kind, a.dia.as
				a.later(func() { a.askExportDia(f, kind, as) })
			}
			if m.Item("复制成 Markdown").Chosen() {
				a.plat.CopyText(f.Markdown())
				a.tell("已复制：流程和状态是 Mermaid，贴到能画它的地方就是图")
			}
			m.Separator()
			if m.Item("放进演说").Checked(f.Present).Chosen() {
				a.later(func() { a.presentDia(f, !f.Present) })
			}
			m.Separator()
			if m.Item("删掉这组图解").Chosen() {
				a.later(func() { a.deleteDia(f.Node) })
			}
		})
	})
}

// diaHome is 图解's first page, when no set shows: what it is for, the
// topic chosen on the map to draw, and what was drawn of the map already,
// on every canvas. It is where the tab 图解 leads: the way in was a key
// among the topic's, which was not seen.
func (a *app) diaHome() {
	c := ui.Current()
	t := c.Theme()
	n, _ := a.selectedNode()
	sets := a.mapDias()
	ui.ScrollView().Key("dia-home").Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("home").Style(style.MaxWidth(580), style.Width(style.Fill), style.Gap(20), style.AlignSelf(style.Center)).Style(style.Padding(26, 20, 40)).Children(func() {
			ui.Column().Key("what").Style(style.Gap(8), style.Width(style.Fill)).Children(func() {
				ui.Text("图解").Style(style.FontSize(22), style.FontWeight(700), style.LetterSpacing(-0.5))
				ui.Text("导图说得清谁在谁下面，说不清先后、状态怎么变、什么情况下怎么办。选一个主题，AI 把它这一支画成流程、状态、判定表、名词和几个方案的对比，每一处都能回到导图里的出处。").
					Style(style.FontSize(textBody), style.TextColor(ink2(t)), style.LineHeight(1.6))
			})
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch {
			case n != nil && a.diaBusy == n.ID:
				raise(ui.Column().Key("drawing").Style(style.Width(style.Fill), style.Padding(12, 14), style.Radius(radiusCard)), t).Children(func() { a.diaStages(n.ID) })
			case n != nil && a.diaOf(n.ID) == nil && diaWorth(n):
				raise(ui.Row().Key("draw").Style(style.Width(style.Fill), style.Padding(14, 14, 14, 16), style.Gap(12), style.Radius(radiusCard), style.Align(style.Center)), t).Children(func() {
					ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(2)).Children(func() {
						ui.Text("「"+n.Title+"」这一支").Style(style.FontSize(textBody+1), style.FontWeight(700), style.SingleLine(true))
						ui.Textf("导图上现在选中的主题，下面有 %d 个主题", countTopics(n)-1).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
					})
					busy := a.diaBusy != ""
					draw := busyKey("画成图解", "让 AI 读这一支，画成流程、状态、判定表、名词和对比", busy, true, true)
					if busyClicked(draw, busy, true) {
						a.later(func() { a.drawDia(n.ID, "") })
					}
				})
				if a.diaErr != "" && a.diaErrFor == n.ID && a.diaBusy == "" {
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					ui.Text(a.diaErr).Style(style.FontSize(textSmall), style.TextColor(style.Palette.Danger)).Style(style.Margin(-10, 0, 0))
				}
			case n == nil || a.diaOf(n.ID) == nil:
				ui.Text("要画新的：回到导图，选一个下面有内容的主题，再点「图解」。").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(sets) > 0 {
				ui.Column().Key("sets").Style(style.Width(style.Fill)).Children(func() {
					trayHead("sets-head", "这张导图画过的", strconv.Itoa(len(sets)), nil)
					for _, f := range sets {
						sub := whenLabel(f.Drawn, a.now())
						if d := a.file.SheetOf(f.Node); d != nil && len(a.file.Sheets) > 1 {
							sub = d.Name() + " · " + sub
						}
						if a.quizDue(f) {
							sub = "该再考了 · " + sub
						}
						diaRow("home:"+f.Node, a.file.Node(f.Node).Title, sub, false).Label("打开图解 " + a.file.Node(f.Node).Title).OnClick(func() {
							id := f.Node
							a.later(func() { a.openDia(id, "") })
						})
					}
				})
			}
		})
	})
}

// diaStaleBar says that the map changed since the set was drawn, and
// what did not get drawn when it was tried.
func (a *app) diaStaleBar(f *diaFile) {
	c := ui.Current()
	t := c.Theme()
	line := func(k, text, act string, do func()) {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Row().Key(k).Style(style.Margin(0, 16, 8)).Style(style.Padding(8, 12), style.Gap(10), style.Radius(radiusPill), style.Align(style.Center), style.NoShrink(true), style.Background(blockFill(t))).Children(func() {
			ui.Box().Style(style.Width(8), style.Height(8)).Style(style.Radius(4), style.Background(style.Palette.Warning), style.NoShrink(true))
			ui.Text(text).Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true))
			textKey(act, k+act, "").OnClick(func() {
				a.later(do)
			})
		})
	}
	if a.diaErr != "" && a.diaErrFor == f.Node && a.diaBusy == "" {
		line("dia-err", a.diaErr, "再试一次", func() { a.drawDia(f.Node, f.Told) })
	}
	if ch := a.diaChanges(f); ch.n > 0 && a.diaBusy != f.Node {
		text := fmt.Sprintf("画完之后导图改过 %d 处", ch.n)
		if ch.first != "" {
			text += "：「" + ch.first + "」"
			if ch.n > 1 {
				text += "等"
			}
		}
		line("dia-stale", text+"。图可能旧了。", "重画", func() { a.drawDia(f.Node, f.Told) })
	}
}

// diaStages says what the drawing is doing, which cannot be counted.
func (a *app) diaStages(node string) {
	n := a.file.Node(node)
	if n == nil {
		return
	}
	read := fmt.Sprintf("读「%s」和下面 %d 个主题", n.Title, countTopics(n)-1)
	if a.now().Sub(a.diaSince).Seconds() < 2 {
		stageLines("diagram", nil, read)
		return
	}
	stageLines("diagram", []string{read}, "AI 正在找出先后、条件和状态，排成图…")
}

// diaTable is the table of what is decided when: a row a case, to choose;
// asked back, its results are covered until a row is opened.
func (a *app) diaTable(f *diaFile) {
	c := ui.Current()
	t := c.Theme()
	tb := f.Table
	lit := a.diaLight(f)
	changed := a.diaChanges(f).changed
	quiz := a.dia.way == diaQuiz
	cell := func(k any, text string, head bool) ui.Element {
		b := ui.Box().Key(k).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Padding(0, 8))
		b.Children(func() {
			txt := ui.Text(text).Style(style.FontSize(textSmall+0.5), style.MaxLines(2), style.LineHeight(1.35)).PassThrough(true)
			switch {
			case head:
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .FontSize is an attribute now: put s.FontSize(…) in the element's Style, given a signal or a function of the state
				txt.Style(style.FontSize(textCaption)).Style(style.TextColor(style.Palette.TextMuted))
			case text == "不限" || text == "—" || text == "":
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				txt.Style(style.TextColor(faint(t)))
			}
		})
		return b
	}
	a.diaRoom("dia-table", true).Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("table").Style(style.MaxWidth(860), style.Width(style.Fill), style.AlignSelf(style.Center)).Style(style.Padding(4, 20, 20)).Children(func() {
			ui.Row().Key("groups").Style(style.Padding(4, 0, 0, 22), style.Width(style.Fill)).Children(func() {
				// TODO(mygo 1.0): .Grow(float32(len(tb.Conds))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Grow(float32(len(tb.Conds))), style.Basis(0), style.Padding(0, 8)).Children(func() {
					ui.Text("什么情况").Style(style.FontSize(textCaption), style.FontWeight(700), style.LetterSpacing(0.4), style.TextColor(style.Palette.TextMuted))
				})
				// TODO(mygo 1.0): .Grow(float32(len(tb.Results)) * 1.3) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Grow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Grow(float32(len(tb.Results))*1.3), style.Basis(0), style.Padding(0, 8, 0, 14)).Children(func() {
					ui.Text("怎么办").Style(style.FontSize(textCaption), style.FontWeight(700), style.LetterSpacing(0.4), style.TextColor(style.Palette.TextMuted))
				})
			})
			ui.Row().Key("heads").Style(style.Padding(6, 0, 8, 22), style.Width(style.Fill), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				for i, s := range tb.Conds {
					cell(fmt.Sprint("c", i), s, true)
				}
				for i, s := range tb.Results {
					cell(fmt.Sprint("r", i), s, true).Style(style.Grow(1.3)).Style(style.Padding(0, 8, 0, b2f(i == 0)*6+8))
				}
			})
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, r := range tb.Rows {
				no := i + 1
				pick := "row:" + strconv.Itoa(no)
				hit := lit != nil && lit.rows[no]
				// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Key(pick).Style(style.MinHeight(44), style.Padding(5, 0), style.Width(style.Fill), style.Align(style.Center), style.Cursor(style.CursorPointer), style.BorderColor(hairline(t)), style.Background(style.Palette.
					Text.Alpha(0)), style.BorderWidth(0, 0, 1, 0)).Transition(rowMotion).
					Label(fmt.Sprintf("第 %d 条", no))
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				switch {
				case a.dia.pick == pick || hit:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Style(style.Background(style.Palette.Accent.Alpha(0.1)))
				case r.Gap:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Style(style.Background(style.Palette.Warning.Alpha(0.07)))
				case row.Hovered():
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					row.Style(style.Background(style.Palette.Text.Alpha(0.035)))
				}
				if lit != nil && lit.rows != nil && !hit {
					// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
					row.Style(ui.LiveOpacity(0.25))
				}
				covered := quiz && !r.Gap && !a.dia.open[no]
				// TODO(mygo 1.0): this handler changes a.dia.open, a.dia.got, a.dia.open[no], a.dia.cur, a.dia.pick, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				row.OnClick(func() {
					switch {
					case quiz && r.Gap:
					case quiz:
						if a.dia.open == nil {
							a.dia.open, a.dia.got = map[int]bool{}, map[int]bool{}
						}
						a.dia.open[no], a.dia.cur = true, no
					case a.dia.pick == pick:
						a.dia.pick = ""
					default:
						a.dia.pick = pick
					}
				})
				row.Children(func() {
					ui.Text(strconv.Itoa(no)).Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.FontFeatures("tnum"), style.Width(22), style.NoShrink(true), style.TextAlign(style.Center)).PassThrough(true)
					for k, s := range r.When {
						b := cell(fmt.Sprint("w", k), s, false)
						if k == 0 && slices.ContainsFunc(r.Src, func(id string) bool { return changed[id] }) {
							b.Children(func() {
								ui.Box().Style(style.Position(style.Absolute), style.Left(-2), style.Top(5), style.Radius(4), style.Background(style.Palette.Warning)).Style(style.Width(7), style.Height(7))
							})
						}
					}
					for k, s := range r.Then {
						// TODO(mygo 1.0): .Padding(b2f(k == 0)*6 + 8) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := ui.Row().Key(fmt.Sprint("t", k)).Style(style.Grow(1.3), style.Basis(0), style.MinWidth(0), style.MinHeight(44), style.AlignSelf(style.Stretch), style.Padding(0, 8, 0, b2f(k == 0)*6+8), style.Gap(7), style.Align(style.Center)).PassThrough(true)
						if k == 0 {
							// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
							b.Style(style.BorderWidth(0, 0, 0, 1)).Style(style.BorderColor(hairline(t)))
						}
						b.Children(func() {
							switch {
							case covered:
								// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.09)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Box().Style(style.Width(64), style.Height(16)).Style(style.Radius(5), style.Background(style.Palette.Text.Alpha(0.09)))
							case r.Gap && k == 0:
								ui.Box().Style(style.Width(8), style.Height(8)).Style(style.Radius(4), style.Background(style.Palette.Warning), style.NoShrink(true))
								ui.Text("导图里没写").Style(style.FontSize(textSmall+0.5), style.TextColor(style.Palette.Warning), style.SingleLine(true))
							case r.Gap:
								ui.Text("？").Style(style.FontSize(textSmall+0.5), style.TextColor(faint(t)))
							default:
								txt := ui.Text(cmpOr(s, "—")).Style(style.FontSize(textSmall+0.5), style.MaxLines(2), style.LineHeight(1.35), style.Shrink(1), style.MinWidth(0))
								if s == "" || s == "—" {
									// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
									txt.Style(style.TextColor(faint(t)))
								}
							}
						})
					}
				})
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(tb.Notes) > 0 {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Text("另外").Style(style.FontSize(textSmall), style.FontWeight(700)).Style(style.Margin(20, 8, 2))
				for i, n := range tb.Notes {
					pick := "note:" + strconv.Itoa(i+1)
					// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Key(pick).Style(style.Width(style.Fill), style.Padding(8), style.Radius(radiusRow), style.Cursor(style.CursorPointer), style.Background(style.Palette.
						Text.Alpha(0))).Label(n.Text)

					hoverLook(row)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					switch {
					case a.dia.pick == pick:
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						row.Style(style.Background(style.Palette.Accent.Alpha(0.1)))
					case row.Hovered():
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						row.Style(style.Background(style.Palette.Text.Alpha(0.04)))
					}
					if lit != nil && lit.rows != nil {
						// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
						row.Style(ui.LiveOpacity(0.25))
					}
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if row.Clicked() && !quiz {
						a.dia.pick = pick
					}
					row.Children(func() {
						ui.Text(n.Text).Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.LineHeight(1.5)).PassThrough(true)
					})
				}
			}
		})
	})
}

// diaObjects lists the nouns of the matter, by their kind: each with a
// line on what it is, and in how many places the map speaks of it.
func (a *app) diaObjects(f *diaFile) {
	c := ui.Current()
	t := c.Theme()
	var kinds []string
	for _, o := range f.Objects {
		if k := cmpOr(o.Kind, "其他"); !slices.Contains(kinds, k) {
			kinds = append(kinds, k)
		}
	}
	a.diaRoom("dia-objects", true).Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("objects").Style(style.MaxWidth(700), style.Width(style.Fill), style.AlignSelf(style.Center)).Style(style.Padding(0, 20, 20)).Children(func() {
			for _, k := range kinds {
				n := 0
				for _, o := range f.Objects {
					if cmpOr(o.Kind, "其他") == k {
						n++
					}
				}
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				trayHead("kind:"+k, k, strconv.Itoa(n), nil).Style(style.Margin(10, 0, 0))
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for i, o := range f.Objects {
					if cmpOr(o.Kind, "其他") != k {
						continue
					}
					pick := "obj:" + strconv.Itoa(i+1)
					row := listCardRow(pick).Style(style.Cursor(style.CursorPointer)).Label("名词 " + o.Name)
					if a.dia.pick == pick {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						row.Style(style.Background(style.Palette.Accent.Alpha(0.1)))
					}
					// TODO(mygo 1.0): this handler changes a.dia.pick, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					row.OnClick(func() {
						if a.dia.pick == pick {
							a.dia.pick = ""
						} else {
							a.dia.pick = pick
						}
					})
					row.Children(func() {
						ui.Text(o.Name).Style(style.FontSize(textBody+0.5), style.FontWeight(700), style.NoWrap(true), style.NoShrink(true), style.MinWidth(96)).PassThrough(true)
						ui.Text(o.What).Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.MaxLines(2), style.LineHeight(1.45)).PassThrough(true)
						if m := len(a.mentions(o)); m > 0 {
							ui.Textf("%d 处", m).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoWrap(true)).PassThrough(true)
						}
						glyph(iconForward, 10, faint(t))
					})
				}
			}
		})
	})
}

// diaWays is the row under a diagram: the three ways to read it, and,
// taken one, what steps through it.
func (a *app) diaWays(f *diaFile) {
	c := ui.Current()
	if a.dia.kind == "compare" && f.Compare != nil { // its own: a row told, a column covered
		a.compareWays(f)
		return
	}
	t := c.Theme()
	canTell := f.Flow != nil && len(f.Flow.Tell) > 0
	canCase := len(f.Cases) > 0
	canQuiz := len(quizRows(f.Table)) > 0
	if !canTell && !canCase && !canQuiz {
		return
	}
	off := func() {
		// TODO(mygo 1.0): this handler changes a.dia.way, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		iconButton(iconClose, "不这样看了", "不这样看了 Esc", 30, true).OnClick(func() {
			a.dia.way = diaRead
		})
	}
	chip := func(k, text string, on bool) ui.Element {
		b := ui.Box().Key(k).Style(style.Height(30), style.Padding(0, 12), style.Radius(radiusPill), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true), style.Cursor(style.CursorPointer)).Label(text)
		hoverLook(b)
		ink := ink2(t)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case on:
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(style.Background(style.Palette.Accent.Alpha(0.12)))
			ink = style.Palette.Accent
		case b.Hovered():
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(style.Background(style.Palette.Text.Alpha(0.09)))
		default:
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			b.Style(style.Background(style.Palette.Text.Alpha(0.05)))
		}
		b.Children(func() {
			txt := ui.Text(text).Style(style.FontSize(textSmall), style.TextColor(ink), style.NoWrap(true)).PassThrough(true)
			if on {
				// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
				txt.Style(style.FontWeight(700))
			}
		})
		return press(b, 0.97)
	}
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	row := ui.Row().Key(fmt.Sprint("dia-ways", a.dia.way)).Style(style.MinHeight(48), style.Padding(4, 12), style.Gap(8), style.Radius(radiusCard), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).Style(style.Margin(0, 16, 6))
	if a.dia.way != diaRead {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Style(style.Background(blockFill(t)))
	}
	row.Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch a.dia.way {
		case diaTell:
			if !canTell {
				a.dia.way = diaRead
				return
			}
			step := min(a.dia.step, len(f.Flow.Tell)-1)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if iconButton(iconBack, "上一步", "上一步 ←", 30, step > 0).Clicked() && step > 0 {
				a.tellStep(f, -1)
			}
			ui.Textf("%d / %d", step+1, len(f.Flow.Tell)).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoWrap(true))
			ui.Text(f.Flow.Tell[step].Say).Style(style.FontSize(textSmall+0.5), style.Shrink(1), style.MinWidth(0), style.MaxLines(2), style.LineHeight(1.4))
			next := "下一步"
			if step == len(f.Flow.Tell)-1 {
				next = "讲完了"
			}
			accentButton(next, "→").OnClick(func() {
				a.tellStep(f, 1)
			})
			off()
		case diaCase:
			if !canCase {
				a.dia.way = diaRead
				return
			}
			for i, cs := range f.Cases {
				if chip(fmt.Sprint("case", i), cs.Title, i == a.dia.cas).Clicked() {
					a.dia.cas, a.dia.pick = i, ""
					a.revealCase(f)
				}
			}
			off()
		case diaQuiz:
			rows := quizRows(f.Table)
			right := 0
			for _, r := range rows {
				if a.dia.got[r] {
					right++
				}
			}
			_, answered := a.dia.got[a.dia.cur]
			switch {
			case a.dia.cur > 0 && !answered:
				ui.Text("想对了吗？").Style(style.FontSize(textSmall + 0.5))
				if chip("quiz-right", "想对了", false).Clicked() {
					a.answerQuiz(true)
				}
				if chip("quiz-missed", "没想起来", false).Clicked() {
					a.answerQuiz(false)
				}
			case len(a.dia.got) >= len(rows):
				say := fmt.Sprintf("%d 条里想起 %d 条。", len(rows), right)
				if right < len(rows) {
					say += fmt.Sprintf("没想起来的，%d 天后「今天」会提醒你再考。", quizAgainMissed)
				} else {
					say += fmt.Sprintf("%d 天后再考一次。", quizAgainRight)
				}
				ui.Text(say).Style(style.FontSize(textSmall + 0.5))
			default:
				ui.Text("先自己想这一行的结果，再点开它。").Style(style.FontSize(textSmall + 0.5))
				ui.Textf("%d / %d", len(a.dia.got), len(rows)).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoWrap(true))
			}
			off()
		default:
			way := func(text, tip string, ic icon, w int, mark bool) {
				b := key(ui.Row().Key("way:"+text).Style(style.Height(30), style.Padding(0, 12), style.Gap(6), style.Radius(radiusPill), style.Align(style.Center), style.Cursor(style.CursorPointer), style.NoShrink(true)).Label(text).Tooltip(tip), t)
				b.OnClick(func() {
					a.setDiaWay(w)
				})
				b.Children(func() {
					if ic >= 0 {
						glyph(ic, 11, ink2(t))
					}
					ui.Text(text).Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.NoWrap(true)).PassThrough(true)
					if mark {
						ui.Box().Style(style.Width(7), style.Height(7)).Style(style.Radius(4), style.Background(style.Palette.Warning)).PassThrough(true)
					}
				})
			}
			if canTell {
				way("讲一遍", "一步一步讲这个流程，每步一句话", iconPlay, diaTell, false)
			}
			if canCase {
				way("拿例子走一遍", "挑一个具体的例子，看它在每张图上怎么走", -1, diaCase, false)
			}
			if canQuiz {
				way("考我", "盖住判定表的结果，先自己想，再点开对一对", -1, diaQuiz, a.quizDue(f))
			}
		}
	})
}

// diaLine says, on 今天, that tables are to be asked back: a click opens
// the first, its results covered.
func (a *app) diaLine() {
	due := a.diasDue()
	if len(due) == 0 {
		return
	}

	// What is to be asked: a table, a comparison, or of both.
	what := diaKinds[a.dueKind(due[0])]
	if slices.ContainsFunc(due, func(f *diaFile) bool { return diaKinds[a.dueKind(f)] != what }) {
		what = "图解"
	}
	// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.07)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.Row().Key("dia-line").Style(style.MinHeight(36), style.Padding(6, 10), style.Gap(8), style.Radius(radiusRow), style.Align(style.Center), style.Width(style.Fill), style.Cursor(style.CursorPointer), style.Background(style.Palette.
		Accent.Alpha(0.07))).Label("该再考的" + what).Transition(rowMotion)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	row.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.11))))
	row.OnClick(func() {
		a.later(func() { a.askBack(due[0]) })
	})
	text := fmt.Sprintf("「%s」的%s该再考了", cmpOr(due[0].Title, "图解"), what)
	if len(due) > 1 {
		text = fmt.Sprintf("有 %d 张%s该再考了，先考「%s」", len(due), what, cmpOr(due[0].Title, "图解"))
	}
	row.Children(func() {
		glyph(iconSparkle, 14, style.Palette.Accent).PassThrough(true)
		ui.Text(text).Style(style.FontSize(textBody), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true)).PassThrough(true)
		ui.Text("考我 ›").Style(style.FontSize(textSmall), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
	})
}
