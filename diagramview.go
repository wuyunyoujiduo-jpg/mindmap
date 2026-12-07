package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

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
func (a *app) diagramView(c *ui.Context) {
	f := a.diaOf(a.dia.node)
	if f != nil && a.file.SheetOf(f.Node) != a.doc { // another canvas was turned to
		a.dia, f = diaState{}, nil
	}
	if f == nil { // none shows: what there is, and the topic chosen to draw
		a.dia = diaState{}
		ui.Column(c.Key("diagram-home")).Grow(1).Basis(0).MinHeight(0).Children(func() {
			a.diaHome(c)
			a.sheetTabs(c)
		})
		return
	}
	if !slices.Contains(f.Kinds(), a.dia.kind) { // drawn again without it
		a.dia.kind, a.dia.pick, a.dia.way = f.Kinds()[0], "", diaRead
	}
	stage := ui.Column(c.Key("diagram")).Grow(1).Basis(0).MinHeight(0).Focusable().FocusRing(false).Bind(&a.diaStage).Label("图解")
	stage.HandleInput(a.diaKey)
	if a.diaFocus || stage.Pressed() {
		a.diaFocus = false
		a.diaStage.Focus()
	}
	stage.Children(func() {
		a.diaHead(c, f)
		a.diaStaleBar(c, f)
		if !a.panelShown(c) && a.dia.pick != "" {
			a.diaSourceStrip(c, f)
		}
		if a.diaBusy != f.Node {
			a.nounChip(c, f, a.diaLight(f))
		}
		switch {
		case a.diaBusy == f.Node:
			ui.Column(c.Key("dia-busy")).Grow(1).Basis(0).Center().Children(func() {
				ui.Box(c).Width(300).Children(func() { a.diaStages(c, f.Node) })
			})
		case a.flowSteps(f):
			a.diaSteps(c, f)
		case a.dia.kind == "flow":
			a.diaGraph(c, f, f.Flow, true)
		case a.dia.kind == "state":
			a.diaGraph(c, f, f.State, false)
		case a.dia.kind == "table":
			a.diaTable(c, f)
		case a.dia.kind == "compare":
			a.diaCompare(c, f)
		default:
			a.diaObjects(c, f)
		}
		if a.diaBusy != f.Node {
			a.diaWays(c, f)
		}
		a.sheetTabs(c)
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
func (a *app) diaHead(c *ui.Context, f *diaFile) {
	t := c.Theme()
	title := f.Title
	if n := a.file.Node(f.Node); n != nil {
		title = n.Title
	}
	ui.Row(c.Key("dia-head")).Height(40).Padding(0, 12, 4, 12).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
		name := ui.Row(c.Key("dia-set")).Height(30).Padding(0, 8).Gap(5).Radius(radiusPill).AlignItems(ui.Center).Shrink(1).MinWidth(0).
			Cursor(ui.CursorPointer).Label("这张导图的图解").Tooltip("换一组图解，或看这张导图画过的全部").Background(t.Text.Alpha(0))
		hoverLook(name)
		if name.Hovered() {
			name.Background(t.Text.Alpha(0.06))
		}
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
			ui.Text(c, title).FontSize(textBody + 1).FontWeight(700).NoWrap().MaxWidth(200).Ellipsis("…").PassThrough()
			chevron(c, t.TextMuted)
		})
		ui.Box(c).Width(1).Height(14).Background(hairline(t)).Margin(0, 6).Shrink(0)
		for _, k := range f.Kinds() {
			on := a.dia.kind == k
			tab := ui.Box(c.Key("kind:"+k)).Height(28).Padding(0, 10).Radius(radiusSmall).Center().Shrink(0).Cursor(ui.CursorPointer).
				Label("图解的" + diaKinds[k]).Background(t.Text.Alpha(0))
			hoverLook(tab)
			ink := t.Text.MixOklab(t.TextMuted, 0.6)
			switch {
			case on:
				tab.Background(t.Accent.Alpha(0.1))
				ink = t.Accent
			case tab.Hovered():
				tab.Background(t.Text.Alpha(0.05))
			}
			if tab.Clicked() && !on {
				a.dia.kind, a.dia.pick = k, ""
				if a.dia.way == diaTell || a.dia.way == diaQuiz || k == "objects" || k == "compare" {
					a.dia.way = diaRead // told and asked on the kind it was begun on
				}
			}
			tab.Children(func() {
				txt := ui.Text(c, diaKinds[k]).FontSize(textSmall).TextColor(ink).NoWrap().PassThrough()
				if on {
					txt.FontWeight(700)
				}
			})
		}
		ui.Spacer(c)
		busy := a.diaBusy != ""
		again := busyKey(c, "重画", "照现在的导图再画一遍", busy, true, false)
		if busyClicked(again, busy, true) {
			a.later(func() { a.drawDia(f.Node, f.Told) })
		}
		iconButton(c, iconMore, "图解的更多操作", "更多", 30, true).Menu(func(m *ui.Menu) {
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
func (a *app) diaHome(c *ui.Context) {
	t := c.Theme()
	n, _ := a.selectedNode()
	sets := a.mapDias()
	ui.Scroll(c.Key("dia-home")).Grow(1).Basis(0).MinHeight(0).Children(func() {
		ui.Column(c.Key("home")).MaxWidth(580).FillWidth().Padding(26, 20, 40).Gap(20).AlignSelf(ui.Center).Children(func() {
			ui.Column(c.Key("what")).Gap(8).FillWidth().Children(func() {
				ui.Text(c, "图解").FontSize(22).FontWeight(700).LetterSpacing(-0.5)
				ui.Text(c, "导图说得清谁在谁下面，说不清先后、状态怎么变、什么情况下怎么办。选一个主题，AI 把它这一支画成流程、状态、判定表、名词和几个方案的对比，每一处都能回到导图里的出处。").
					FontSize(textBody).TextColor(ink2(t)).Wrap().LineHeight(1.6)
			})
			switch {
			case n != nil && a.diaBusy == n.ID:
				raise(ui.Column(c.Key("drawing")).FillWidth().Padding(12, 14).Radius(radiusCard), t).Children(func() { a.diaStages(c, n.ID) })
			case n != nil && a.diaOf(n.ID) == nil && diaWorth(n):
				raise(ui.Row(c.Key("draw")).FillWidth().Padding(14, 14, 14, 16).Gap(12).Radius(radiusCard).AlignItems(ui.Center), t).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, "「"+n.Title+"」这一支").FontSize(textBody + 1).FontWeight(700).SingleLine()
						ui.Text(c, fmt.Sprintf("导图上现在选中的主题，下面有 %d 个主题", countTopics(n)-1)).FontSize(textCaption).TextColor(t.TextMuted).SingleLine()
					})
					busy := a.diaBusy != ""
					draw := busyKey(c, "画成图解", "让 AI 读这一支，画成流程、状态、判定表、名词和对比", busy, true, true)
					if busyClicked(draw, busy, true) {
						a.later(func() { a.drawDia(n.ID, "") })
					}
				})
				if a.diaErr != "" && a.diaErrFor == n.ID && a.diaBusy == "" {
					ui.Text(c, a.diaErr).FontSize(textSmall).TextColor(t.Danger).Wrap().Margin(-10, 0, 0)
				}
			case n == nil || a.diaOf(n.ID) == nil:
				ui.Text(c, "要画新的：回到导图，选一个下面有内容的主题，再点「图解」。").FontSize(textSmall).TextColor(t.TextMuted).Wrap()
			}
			if len(sets) > 0 {
				ui.Column(c.Key("sets")).FillWidth().Children(func() {
					trayHead(c, "sets-head", "这张导图画过的", strconv.Itoa(len(sets)), nil)
					for _, f := range sets {
						sub := whenLabel(f.Drawn, a.now())
						if d := a.file.SheetOf(f.Node); d != nil && len(a.file.Sheets) > 1 {
							sub = d.Name() + " · " + sub
						}
						if a.quizDue(f) {
							sub = "该再考了 · " + sub
						}
						if diaRow(c, "home:"+f.Node, a.file.Node(f.Node).Title, sub, false).Label("打开图解 " + a.file.Node(f.Node).Title).Clicked() {
							id := f.Node
							a.later(func() { a.openDia(id, "") })
						}
					}
				})
			}
		})
	})
}

// diaStaleBar says that the map changed since the set was drawn, and
// what did not get drawn when it was tried.
func (a *app) diaStaleBar(c *ui.Context, f *diaFile) {
	t := c.Theme()
	line := func(k, text, act string, do func()) {
		ui.Row(c.Key(k)).Margin(0, 16, 8).Padding(8, 12).Gap(10).Radius(radiusPill).AlignItems(ui.Center).Shrink(0).
			Background(blockFill(t)).Children(func() {
			ui.Box(c).Size(8, 8).Radius(4).Background(t.Warning).Shrink(0)
			ui.Text(c, text).FontSize(textSmall).TextColor(ink2(t)).Grow(1).Shrink(1).MinWidth(0).SingleLine()
			if textKey(c, act, k+act, "").Clicked() {
				a.later(do)
			}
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
func (a *app) diaStages(c *ui.Context, node string) {
	n := a.file.Node(node)
	if n == nil {
		return
	}
	read := fmt.Sprintf("读「%s」和下面 %d 个主题", n.Title, countTopics(n)-1)
	if a.now().Sub(a.diaSince).Seconds() < 2 {
		stageLines(c, "diagram", nil, read)
		return
	}
	stageLines(c, "diagram", []string{read}, "AI 正在找出先后、条件和状态，排成图…")
}

// diaTable is the table of what is decided when: a row a case, to choose;
// asked back, its results are covered until a row is opened.
func (a *app) diaTable(c *ui.Context, f *diaFile) {
	t := c.Theme()
	tb := f.Table
	lit := a.diaLight(f)
	changed := a.diaChanges(f).changed
	quiz := a.dia.way == diaQuiz
	cell := func(k any, text string, head bool) ui.Element {
		b := ui.Box(c.Key(k)).Grow(1).Basis(0).MinWidth(0).Padding(0, 8)
		b.Children(func() {
			txt := ui.Text(c, text).FontSize(textSmall + 0.5).Wrap().MaxLines(2).LineHeight(1.35).PassThrough()
			switch {
			case head:
				txt.FontSize(textCaption).TextColor(t.TextMuted)
			case text == "不限" || text == "—" || text == "":
				txt.TextColor(faint(t))
			}
		})
		return b
	}
	a.diaRoom(c, "dia-table", true).Children(func() {
		ui.Column(c.Key("table")).MaxWidth(860).FillWidth().Padding(4, 20, 20).AlignSelf(ui.Center).Children(func() {
			ui.Row(c.Key("groups")).Padding(4, 0, 0, 22).FillWidth().Children(func() {
				ui.Box(c).Grow(float32(len(tb.Conds))).Basis(0).Padding(0, 8).Children(func() {
					ui.Text(c, "什么情况").FontSize(textCaption).FontWeight(700).LetterSpacing(0.4).TextColor(t.TextMuted)
				})
				ui.Box(c).Grow(float32(len(tb.Results))*1.3).Basis(0).Padding(0, 8, 0, 14).Children(func() {
					ui.Text(c, "怎么办").FontSize(textCaption).FontWeight(700).LetterSpacing(0.4).TextColor(t.TextMuted)
				})
			})
			ui.Row(c.Key("heads")).Padding(6, 0, 8, 22).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Children(func() {
				for i, s := range tb.Conds {
					cell(fmt.Sprint("c", i), s, true)
				}
				for i, s := range tb.Results {
					cell(fmt.Sprint("r", i), s, true).Grow(1.3).Padding(0, 8, 0, b2f(i == 0)*6+8)
				}
			})
			for i, r := range tb.Rows {
				no := i + 1
				pick := "row:" + strconv.Itoa(no)
				hit := lit != nil && lit.rows[no]
				row := ui.Row(c.Key(pick)).MinHeight(44).Padding(5, 0).FillWidth().AlignItems(ui.Center).Cursor(ui.CursorPointer).
					BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Background(t.Text.Alpha(0)).Transition(rowMotion).
					Label(fmt.Sprintf("第 %d 条", no))
				switch {
				case a.dia.pick == pick || hit:
					row.Background(t.Accent.Alpha(0.1))
				case r.Gap:
					row.Background(t.Warning.Alpha(0.07))
				case row.Hovered():
					row.Background(t.Text.Alpha(0.035))
				}
				if lit != nil && lit.rows != nil && !hit {
					row.Opacity(0.25)
				}
				covered := quiz && !r.Gap && !a.dia.open[no]
				if row.Clicked() {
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
				}
				row.Children(func() {
					ui.Text(c, strconv.Itoa(no)).FontSize(textCaption).TextColor(faint(t)).FontFeatures("tnum").Width(22).Shrink(0).TextAlign(ui.Center).PassThrough()
					for k, s := range r.When {
						b := cell(fmt.Sprint("w", k), s, false)
						if k == 0 && slices.ContainsFunc(r.Src, func(id string) bool { return changed[id] }) {
							b.Children(func() {
								ui.Box(c).Absolute().Left(-2).Top(5).Size(7, 7).Radius(4).Background(t.Warning)
							})
						}
					}
					for k, s := range r.Then {
						b := ui.Row(c.Key(fmt.Sprint("t", k))).Grow(1.3).Basis(0).MinWidth(0).MinHeight(44).AlignSelf(ui.Stretch).
							Padding(0, 8, 0, b2f(k == 0)*6+8).Gap(7).AlignItems(ui.Center).PassThrough()
						if k == 0 {
							b.BorderWidth(0, 0, 0, 1).BorderColor(hairline(t))
						}
						b.Children(func() {
							switch {
							case covered:
								ui.Box(c).Size(64, 16).Radius(5).Background(t.Text.Alpha(0.09))
							case r.Gap && k == 0:
								ui.Box(c).Size(8, 8).Radius(4).Background(t.Warning).Shrink(0)
								ui.Text(c, "导图里没写").FontSize(textSmall + 0.5).TextColor(t.Warning).SingleLine()
							case r.Gap:
								ui.Text(c, "？").FontSize(textSmall + 0.5).TextColor(faint(t))
							default:
								txt := ui.Text(c, cmpOr(s, "—")).FontSize(textSmall + 0.5).Wrap().MaxLines(2).LineHeight(1.35).Shrink(1).MinWidth(0)
								if s == "" || s == "—" {
									txt.TextColor(faint(t))
								}
							}
						})
					}
				})
			}
			if len(tb.Notes) > 0 {
				ui.Text(c, "另外").FontSize(textSmall).FontWeight(700).Margin(20, 8, 2)
				for i, n := range tb.Notes {
					pick := "note:" + strconv.Itoa(i+1)
					row := ui.Row(c.Key(pick)).FillWidth().Padding(8).Radius(radiusRow).Cursor(ui.CursorPointer).Label(n.Text).
						Background(t.Text.Alpha(0))
					hoverLook(row)
					switch {
					case a.dia.pick == pick:
						row.Background(t.Accent.Alpha(0.1))
					case row.Hovered():
						row.Background(t.Text.Alpha(0.04))
					}
					if lit != nil && lit.rows != nil {
						row.Opacity(0.25)
					}
					if row.Clicked() && !quiz {
						a.dia.pick = pick
					}
					row.Children(func() {
						ui.Text(c, n.Text).FontSize(textSmall).TextColor(ink2(t)).Wrap().LineHeight(1.5).PassThrough()
					})
				}
			}
		})
	})
}

// diaObjects lists the nouns of the matter, by their kind: each with a
// line on what it is, and in how many places the map speaks of it.
func (a *app) diaObjects(c *ui.Context, f *diaFile) {
	t := c.Theme()
	var kinds []string
	for _, o := range f.Objects {
		if k := cmpOr(o.Kind, "其他"); !slices.Contains(kinds, k) {
			kinds = append(kinds, k)
		}
	}
	a.diaRoom(c, "dia-objects", true).Children(func() {
		ui.Column(c.Key("objects")).MaxWidth(700).FillWidth().Padding(0, 20, 20).AlignSelf(ui.Center).Children(func() {
			for _, k := range kinds {
				n := 0
				for _, o := range f.Objects {
					if cmpOr(o.Kind, "其他") == k {
						n++
					}
				}
				trayHead(c, "kind:"+k, k, strconv.Itoa(n), nil).Margin(10, 0, 0)
				for i, o := range f.Objects {
					if cmpOr(o.Kind, "其他") != k {
						continue
					}
					pick := "obj:" + strconv.Itoa(i+1)
					row := listCardRow(c, pick).Cursor(ui.CursorPointer).Label("名词 " + o.Name)
					if a.dia.pick == pick {
						row.Background(t.Accent.Alpha(0.1))
					}
					if row.Clicked() {
						if a.dia.pick == pick {
							a.dia.pick = ""
						} else {
							a.dia.pick = pick
						}
					}
					row.Children(func() {
						ui.Text(c, o.Name).FontSize(textBody + 0.5).FontWeight(700).NoWrap().Shrink(0).MinWidth(96).PassThrough()
						ui.Text(c, o.What).FontSize(textSmall).TextColor(ink2(t)).Grow(1).Shrink(1).MinWidth(0).Wrap().MaxLines(2).LineHeight(1.45).PassThrough()
						if m := len(a.mentions(o)); m > 0 {
							ui.Text(c, fmt.Sprintf("%d 处", m)).FontSize(textCaption).TextColor(t.TextMuted).FontFeatures("tnum").NoWrap().PassThrough()
						}
						glyph(c, iconForward, 10, faint(t))
					})
				}
			}
		})
	})
}

// diaWays is the row under a diagram: the three ways to read it, and,
// taken one, what steps through it.
func (a *app) diaWays(c *ui.Context, f *diaFile) {
	if a.dia.kind == "compare" && f.Compare != nil { // its own: a row told, a column covered
		a.compareWays(c, f)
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
		if iconButton(c, iconClose, "不这样看了", "不这样看了 Esc", 30, true).Clicked() {
			a.dia.way = diaRead
		}
	}
	chip := func(k, text string, on bool) ui.Element {
		b := ui.Box(c.Key(k)).Height(30).Padding(0, 12).Radius(radiusPill).Center().Shrink(0).Cursor(ui.CursorPointer).Label(text)
		hoverLook(b)
		ink := ink2(t)
		switch {
		case on:
			b.Background(t.Accent.Alpha(0.12))
			ink = t.Accent
		case b.Hovered():
			b.Background(t.Text.Alpha(0.09))
		default:
			b.Background(t.Text.Alpha(0.05))
		}
		b.Children(func() {
			txt := ui.Text(c, text).FontSize(textSmall).TextColor(ink).NoWrap().PassThrough()
			if on {
				txt.FontWeight(700)
			}
		})
		return press(b, 0.97)
	}
	row := ui.Row(c.Key(fmt.Sprint("dia-ways", a.dia.way))).MinHeight(48).Margin(0, 16, 6).Padding(4, 12).Gap(8).Radius(radiusCard).AlignItems(ui.Center).Justify(ui.Center).Shrink(0)
	if a.dia.way != diaRead {
		row.Background(blockFill(t))
	}
	row.Children(func() {
		switch a.dia.way {
		case diaTell:
			if !canTell {
				a.dia.way = diaRead
				return
			}
			step := min(a.dia.step, len(f.Flow.Tell)-1)
			if iconButton(c, iconBack, "上一步", "上一步 ←", 30, step > 0).Clicked() && step > 0 {
				a.tellStep(f, -1)
			}
			ui.Text(c, fmt.Sprintf("%d / %d", step+1, len(f.Flow.Tell))).FontSize(textCaption).TextColor(t.TextMuted).FontFeatures("tnum").NoWrap()
			ui.Text(c, f.Flow.Tell[step].Say).FontSize(textSmall + 0.5).Shrink(1).MinWidth(0).Wrap().MaxLines(2).LineHeight(1.4)
			next := "下一步"
			if step == len(f.Flow.Tell)-1 {
				next = "讲完了"
			}
			if accentButton(c, next, "→").Clicked() {
				a.tellStep(f, 1)
			}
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
				ui.Text(c, "想对了吗？").FontSize(textSmall + 0.5)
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
				ui.Text(c, say).FontSize(textSmall + 0.5)
			default:
				ui.Text(c, "先自己想这一行的结果，再点开它。").FontSize(textSmall + 0.5)
				ui.Text(c, fmt.Sprintf("%d / %d", len(a.dia.got), len(rows))).FontSize(textCaption).TextColor(t.TextMuted).FontFeatures("tnum").NoWrap()
			}
			off()
		default:
			way := func(text, tip string, ic icon, w int, mark bool) {
				b := key(ui.Row(c.Key("way:"+text)).Height(30).Padding(0, 12).Gap(6).Radius(radiusPill).AlignItems(ui.Center).
					Cursor(ui.CursorPointer).Label(text).Tooltip(tip).Shrink(0), t)
				if b.Clicked() {
					a.setDiaWay(w)
				}
				b.Children(func() {
					if ic >= 0 {
						glyph(c, ic, 11, ink2(t))
					}
					ui.Text(c, text).FontSize(textSmall).TextColor(ink2(t)).NoWrap().PassThrough()
					if mark {
						ui.Box(c).Size(7, 7).Radius(4).Background(t.Warning).PassThrough()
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
func (a *app) diaLine(c *ui.Context) {
	due := a.diasDue()
	if len(due) == 0 {
		return
	}
	t := c.Theme()
	// What is to be asked: a table, a comparison, or of both.
	what := diaKinds[a.dueKind(due[0])]
	if slices.ContainsFunc(due, func(f *diaFile) bool { return diaKinds[a.dueKind(f)] != what }) {
		what = "图解"
	}
	row := ui.Row(c.Key("dia-line")).MinHeight(36).Padding(6, 10).Gap(8).Radius(radiusRow).AlignItems(ui.Center).FillWidth().
		Cursor(ui.CursorPointer).Label("该再考的" + what).Background(t.Accent.Alpha(0.07)).Transition(rowMotion)
	if row.Hovered() {
		row.Background(t.Accent.Alpha(0.11))
	}
	if row.Clicked() {
		a.later(func() { a.askBack(due[0]) })
	}
	text := fmt.Sprintf("「%s」的%s该再考了", cmpOr(due[0].Title, "图解"), what)
	if len(due) > 1 {
		text = fmt.Sprintf("有 %d 张%s该再考了，先考「%s」", len(due), what, cmpOr(due[0].Title, "图解"))
	}
	row.Children(func() {
		glyph(c, iconSparkle, 14, t.Accent).PassThrough()
		ui.Text(c, text).FontSize(textBody).Grow(1).Shrink(1).MinWidth(0).SingleLine().PassThrough()
		ui.Text(c, "考我 ›").FontSize(textSmall).TextColor(t.Accent).NoWrap().PassThrough()
	})
}
