package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/diagram"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// diaPanel is the right column of the page: where what is chosen comes
// from in the map; told or walked, the step or the case; nothing chosen,
// the set itself.
func (a *app) diaPanel(c *ui.Context) {
	f := a.diaOf(a.dia.node)
	if f == nil {
		return
	}
	t := c.Theme()
	changed := a.diaChanges(f).changed
	head := func(over, title string) {
		if over != "" {
			ui.Text(c, over).FontSize(textCaption).TextColor(t.TextMuted).Margin(0, 0, -8)
		}
		ui.Text(c, title).FontSize(textHeadline + 2).FontWeight(700).LetterSpacing(-0.5).Wrap().LineHeight(1.25)
	}
	say := func(text string) {
		if text != "" {
			ui.Text(c, text).FontSize(textSmall+0.5).TextColor(ink2(t)).Wrap().LineHeight(1.55).Margin(-6, 0, 0)
		}
	}
	sources := func(title string, ids []string) {
		if len(ids) == 0 {
			return
		}
		ui.Column(c.Key("sources")).FillWidth().Children(func() {
			trayHead(c, "sources-head", title, fmt.Sprintf("%d 个主题", len(ids)), nil)
			for _, id := range ids {
				a.diaSourceRow(c, id, changed[id])
			}
		})
	}
	mend := func(ids []string) {
		to := f.Node
		if len(ids) > 0 && a.file.Node(ids[0]) != nil {
			to = ids[0]
		}
		ui.Row(c.Key("mend")).Children(func() { // a key its own width, not the column's
			if accentButton(c, "去导图补上", "回到导图里这条规则的地方").Clicked() {
				a.later(func() { a.diaSource(to) })
			}
		})
	}
	num := func(prefix string) int {
		n, _ := strconv.Atoi(strings.TrimPrefix(a.dia.pick, prefix))
		return n
	}
	ui.Column(c.Key(fmt.Sprint("dia-panel", a.dia.kind, a.dia.pick, a.dia.way, a.dia.step, a.dia.cas))).Padding(4, 16, 20).Gap(14).Children(func() {
		switch {
		case a.diaBusy == f.Node:
			head("", cmpOr(f.Title, "图解"))
			say("正在重画…")
		case a.dia.kind == "compare" && f.Compare != nil && a.dia.way == diaTell && len(a.compareShown(f)) > 0:
			shown := a.compareShown(f)
			step := min(a.dia.step, len(shown)-1)
			r := f.Compare.Rows[shown[step]]
			var ids []string
			for _, cell := range r.Cells {
				for _, s := range cell.Src {
					if !slices.Contains(ids, s) {
						ids = append(ids, s)
					}
				}
			}
			head(fmt.Sprintf("讲一遍 · 第 %d 行", step+1), r.Dim)
			say(compareSay(f.Compare, shown[step]))
			sources("出自导图", ids)
		case a.dia.kind == "compare" && f.Compare != nil && a.dia.way == diaQuiz && a.dia.cover >= 1 && a.dia.cover <= len(f.Compare.Options):
			head("考我", f.Compare.Options[a.dia.cover-1])
			say("这一列盖住了。先自己说，再点开一格，看导图里是怎么写的。")
			ui.Text(c, fmt.Sprintf("每个方案都一样的行不考：旁边就是答案。有没想起来的，%d 天后「今天」会提醒你再考。", quizAgainMissed)).
				FontSize(textCaption).TextColor(t.TextMuted).Wrap().LineHeight(1.5)
		case a.dia.kind == "compare" && f.Compare != nil && strings.HasPrefix(a.dia.pick, "cell:"):
			row, col, ok := compareCell(f.Compare, a.dia.pick)
			if !ok {
				a.diaSetPanel(c, f, head)
				break
			}
			cell := f.Compare.Rows[row].Cells[col]
			head(f.Compare.Options[col], f.Compare.Rows[row].Dim)
			if cell.Gap {
				ui.Box(c.Key("unsaid")).FillWidth().Padding(8, 10).Radius(radiusSmall).Border(1, faint(t)).BorderStyle(ui.BorderDashed).Children(func() {
					ui.Text(c, "导图里没有说到这一格。AI 不替你填：去导图里补上，再重画。").FontSize(textSmall).TextColor(ink2(t)).Wrap().LineHeight(1.5)
				})
				mend(nil)
			} else {
				say(cell.Text)
				if len(cell.Src) > 0 {
					sources("来自这些主题", cell.Src)
					ui.Text(c, "点一个主题，回到导图里看它。").FontSize(textCaption).TextColor(t.TextMuted)
				} else {
					ui.Text(c, "AI 没说它出自哪个主题：对一对导图。").FontSize(textCaption).TextColor(t.TextMuted).Wrap().LineHeight(1.5)
				}
			}
		case a.dia.way == diaTell && f.Flow != nil && len(f.Flow.Tell) > 0:
			step := min(a.dia.step, len(f.Flow.Tell)-1)
			st := f.Flow.Tell[step]
			var ids []string
			name := ""
			for _, id := range st.Nodes {
				n := f.Flow.Node(id)
				if n == nil {
					continue
				}
				if name == "" {
					name = n.Title
				}
				for _, s := range n.Src {
					if !slices.Contains(ids, s) {
						ids = append(ids, s)
					}
				}
			}
			head(fmt.Sprintf("讲一遍 · 第 %d 步", step+1), name)
			say(st.Say)
			sources("出自导图", ids)
		case a.dia.way == diaCase && a.dia.cas < len(f.Cases) && a.dia.pick == "":
			cs := f.Cases[a.dia.cas]
			head("拿例子走一遍", cs.Title)
			if len(cs.Facts) > 0 {
				ui.Column(c.Key("facts")).FillWidth().Children(func() {
					trayHead(c, "facts-head", "这个例子", "", nil)
					for i, fact := range cs.Facts {
						ui.Row(c.Key(i)).FillWidth().Padding(9, 4).BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Children(func() {
							ui.Text(c, fact).FontSize(textBody).Wrap()
						})
					}
				})
			}
			ui.Column(c.Key("result")).FillWidth().Gap(4).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 4).Children(func() {
					if cs.Gap {
						ui.Box(c).Size(8, 8).Radius(4).Background(t.Warning)
					}
					ui.Text(c, "结果").FontSize(textSmall).FontWeight(700).TextColor(t.Text.MixOklab(t.TextMuted, 0.45))
				})
				ui.Text(c, cs.Result).FontSize(textSmall+0.5).TextColor(ink2(t)).Wrap().LineHeight(1.55).Padding(0, 4)
			})
			if cs.Gap {
				var ids []string
				if cs.Row > 0 && f.Table != nil && cs.Row <= len(f.Table.Rows) {
					ids = f.Table.Rows[cs.Row-1].Src
				}
				mend(ids)
			}
			ui.Text(c, "例子是 AI 照规则挑的。每张图上走的是同一个例子。").FontSize(textCaption).TextColor(t.TextMuted).Wrap().LineHeight(1.5)
		case a.dia.way == diaQuiz:
			head("考我", "判定表")
			say("结果盖住了。先自己想，再点开一行对一对。")
			ui.Text(c, fmt.Sprintf("自己回想一遍，比再看一遍记得久。有没想起来的，%d 天后「今天」会提醒你再考。", quizAgainMissed)).
				FontSize(textCaption).TextColor(t.TextMuted).Wrap().LineHeight(1.5)
		case strings.HasPrefix(a.dia.pick, "row:") && f.Table != nil && num("row:") >= 1 && num("row:") <= len(f.Table.Rows):
			no := num("row:")
			r := f.Table.Rows[no-1]
			if r.Gap {
				head("AI 看出来的", "这种情况没说清")
				say(r.Why)
			} else {
				head("表里的这一条", fmt.Sprintf("第 %d 条", no))
			}
			ui.Column(c.Key("cells")).FillWidth().Children(func() {
				line := func(k any, name, v string) {
					ui.Row(c.Key(k)).FillWidth().Padding(8, 4).Gap(10).BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Children(func() {
						ui.Text(c, name).FontSize(textSmall).TextColor(t.TextMuted).Width(84).Shrink(0).SingleLine()
						ui.Text(c, cmpOr(v, "—")).FontSize(textBody).Grow(1).Shrink(1).MinWidth(0).Wrap()
					})
				}
				for i, name := range f.Table.Conds {
					line(fmt.Sprint("w", i), name, r.When[i])
				}
				if !r.Gap {
					for i, name := range f.Table.Results {
						line(fmt.Sprint("t", i), name, r.Then[i])
					}
				}
			})
			if r.Gap {
				sources("碰到一起的规则", r.Src)
				mend(r.Src)
			} else {
				sources("出自导图", r.Src)
			}
		case strings.HasPrefix(a.dia.pick, "note:") && f.Table != nil && num("note:") >= 1 && num("note:") <= len(f.Table.Notes):
			n := f.Table.Notes[num("note:")-1]
			head("表外的一条规则", "另外")
			say(n.Text)
			sources("出自导图", n.Src)
		case strings.HasPrefix(a.dia.pick, "gap:") && num("gap:") >= 1 && num("gap:") <= len(f.Gaps):
			g := f.Gaps[num("gap:")-1]
			head("AI 看出来的", "这里没说清")
			say(g.Say)
			sources("和它有关的主题", g.Src)
			mend(g.Src)
		case strings.HasPrefix(a.dia.pick, "obj:") && num("obj:") >= 1 && num("obj:") <= len(f.Objects):
			a.diaObjectPanel(c, f.Objects[num("obj:")-1], head, say)
		case a.dia.pick != "" && a.diaGraphOf(f) != nil && a.diaGraphOf(f).Node(a.dia.pick) != nil:
			n := a.diaGraphOf(f).Node(a.dia.pick)
			over := "图上的这一步"
			if a.dia.kind == "state" {
				over = "图上的这个状态"
			}
			head(over, n.Title)
			say(n.Sub)
			if len(n.Src) > 0 {
				sources("出自导图", n.Src)
				ui.Text(c, "点一个主题，回到导图里看它。").FontSize(textCaption).TextColor(t.TextMuted)
			} else {
				ui.Text(c, "AI 没说它出自哪个主题：这一步可能是它补上的，对一对导图。").FontSize(textCaption).TextColor(t.TextMuted).Wrap().LineHeight(1.5)
			}
		default:
			a.diaSetPanel(c, f, head)
		}
	})
}

// diaGraphOf is the graph of the kind shown, or nil.
func (a *app) diaGraphOf(f *diaFile) *diagram.Graph {
	switch a.dia.kind {
	case "flow":
		return f.Flow
	case "state":
		return f.State
	}
	return nil
}

// diaSetPanel says of the set itself: what it was drawn from and when,
// its kinds, what the AI found unsaid, and the line to have it drawn
// otherwise.
func (a *app) diaSetPanel(c *ui.Context, f *diaFile, head func(over, title string)) {
	t := c.Theme()
	title := f.Title
	n := a.file.Node(f.Node)
	if n != nil {
		title = n.Title
	}
	head("", title)
	under := len(f.Seen) - 1
	if _, rel := f.Seen["~relations"]; rel {
		under--
	}
	from := "照这个主题画的"
	if under > 0 {
		from = fmt.Sprintf("照这个主题和下面 %d 个主题画的", under)
	}
	ui.Text(c, from+" · "+whenLabel(f.Drawn, a.now())).FontSize(textCaption).TextColor(t.TextMuted).Wrap().Margin(-8, 0, 0)

	if f.Partial {
		ui.Row(c.Key("partial")).FillWidth().Padding(8, 10).Gap(8).Radius(radiusPill).Background(blockFill(t)).Children(func() {
			ui.Box(c).Size(8, 8).Radius(4).Background(t.Warning).Shrink(0).Margin(5, 0, 0)
			ui.Text(c, "这一支太长，AI 只读了前面一部分。选它下面小一些的分支来画，会更全、更准。").FontSize(textSmall).TextColor(ink2(t)).Wrap().LineHeight(1.5).Grow(1).Shrink(1).MinWidth(0)
		})
	}
	compare := a.dia.kind == "compare" && f.Compare != nil
	if compare {
		a.compareNext(c, f)
	}
	if len(f.Gaps) > 0 {
		ui.Column(c.Key("gaps")).FillWidth().Children(func() {
			trayHead(c, "gaps-head", "AI 看出来的", fmt.Sprintf("%d 处没说清", len(f.Gaps)), nil)
			for i, g := range f.Gaps {
				row := ui.Row(c.Key(i)).FillWidth().Padding(9, 4).Gap(10).Cursor(ui.CursorPointer).Label(g.Say).
					BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Background(t.Text.Alpha(0)).Transition(rowMotion)
				if row.Hovered() {
					row.Background(t.Text.Alpha(0.035))
				}
				if row.Clicked() {
					if g.Row > 0 && f.Table != nil {
						a.dia.kind, a.dia.pick, a.dia.way = "table", "row:"+strconv.Itoa(g.Row), diaRead
					} else {
						a.dia.pick = "gap:" + strconv.Itoa(i+1)
					}
				}
				row.Children(func() {
					ui.Box(c).Size(8, 8).Radius(4).Background(t.Warning).Shrink(0).Margin(6, 0, 0).PassThrough()
					ui.Text(c, g.Say).FontSize(textSmall + 0.5).Grow(1).Shrink(1).MinWidth(0).Wrap().LineHeight(1.5).PassThrough()
				})
			}
		})
	}
	if len(f.Cases) > 0 && !compare { // a case walks the flow, the states and the table
		ui.Column(c.Key("cases")).FillWidth().Children(func() {
			trayHead(c, "cases-head", "拿例子走一遍", "", nil)
			for i, cs := range f.Cases {
				sub := ""
				if cs.Gap {
					sub = "走不通"
				}
				if diaRow(c, fmt.Sprint("case:", i), cs.Title, sub, false).Label("例子 " + cs.Title).Clicked() {
					a.setDiaWay(diaCase)
					a.dia.cas = i
					a.revealCase(f)
				}
			}
		})
	}
	if q := f.CompareQuiz; q != nil && compare {
		cells := len(compareQuizRows(f.Compare, q.Col))
		text := fmt.Sprintf("上次考「%s」：%d 格里想起 %d 格", f.Compare.Options[q.Col-1], cells, max(cells-len(q.Missed), 0))
		if a.dueKind(f) == "compare" {
			text += " · 该再考了"
		} else {
			text += " · " + dayLabel(q.Next, a.now()) + "再考"
		}
		ui.Text(c, text).FontSize(textCaption).TextColor(t.TextMuted).Wrap()
	}
	if q := f.Quiz; q != nil && f.Table != nil && !compare {
		rows := len(quizRows(f.Table))
		text := fmt.Sprintf("上次考：%d 条里想起 %d 条", rows, rows-len(q.Missed))
		if a.quizDue(f) {
			text += " · 该再考了"
		} else {
			text += " · " + dayLabel(q.Next, a.now()) + "再考"
		}
		ui.Text(c, text).FontSize(textCaption).TextColor(t.TextMuted).Wrap()
	}
	ui.Column(c.Key("tell-ai")).FillWidth().Gap(8).Children(func() {
		trayHead(c, "tell-head", "让 AI 改图", "", nil)
		box := captureBox(c, "dia-told").MinHeight(38).Padding(2, 8, 2, 10)
		var in ui.Element
		box.Children(func() {
			in = ui.TextInputBase(c.Key("told"), &a.dia.told).FontSize(textSmall + 0.5).Placeholder("比如：把验收拆成两步").Label("告诉 AI 怎么改这张图").
				Grow(1).Basis(0).MinWidth(0)
			if in.Submitted() && strings.TrimSpace(a.dia.told) != "" {
				told := a.dia.told
				if a.diaBusy == "" { // kept while another is being drawn, which is said
					a.dia.told = ""
				}
				a.later(func() { a.drawDia(f.Node, told) })
			}
		})
		captureFocus(c, box, in)
		ui.Text(c, "写一句，记下后 AI 照着重画。图是照导图画的：规则变了就改导图，再重画。").FontSize(textCaption).TextColor(t.TextMuted).Wrap().LineHeight(1.5)
	})
}

// diaRow is a row of a short list in the right column: a name, a word on
// it, and that it goes somewhere.
func diaRow(c *ui.Context, k, name, sub string, on bool) ui.Element {
	t := c.Theme()
	row := ui.Row(c.Key(k)).MinHeight(42).FillWidth().Padding(0, 4).Gap(10).AlignItems(ui.Center).Cursor(ui.CursorPointer).Label(name).
		BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Background(t.Text.Alpha(0)).Transition(rowMotion)
	if row.Hovered() {
		row.Background(t.Text.Alpha(0.035))
	}
	row.Children(func() {
		txt := ui.Text(c, name).FontSize(textBody).NoWrap().PassThrough()
		if on {
			txt.FontWeight(700)
		}
		ui.Spacer(c)
		if sub != "" {
			ui.Text(c, sub).FontSize(textCaption).TextColor(t.TextMuted).NoWrap().PassThrough()
		}
		glyph(c, iconForward, 10, faint(t))
	})
	return row
}

// diaSourceRow is a topic something was drawn from: where it is, what it
// says, its note; a click goes to it in the map.
func (a *app) diaSourceRow(c *ui.Context, id string, changed bool) {
	t := c.Theme()
	n := a.file.Node(id)
	if n == nil {
		ui.Row(c.Key("src:"+id)).FillWidth().Padding(10, 4).BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Children(func() {
			ui.Text(c, "这个主题已经不在导图里了").FontSize(textSmall).TextColor(t.Warning)
		})
		return
	}
	d := a.file.SheetOf(id)
	var trail []string
	if path := d.Path(id); len(path) > 1 {
		for _, p := range path[max(len(path)-3, 0) : len(path)-1] {
			trail = append(trail, p.Title)
		}
	}
	row := ui.Column(c.Key("src:"+id)).FillWidth().Padding(10, 4).Gap(3).Cursor(ui.CursorPointer).Label("主题 "+n.Title).
		Tooltip("回到导图里看这个主题").BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Background(t.Text.Alpha(0)).Transition(rowMotion)
	if row.Hovered() {
		row.Background(t.Text.Alpha(0.035))
	}
	if row.Clicked() {
		a.later(func() { a.diaSource(id) })
	}
	row.Children(func() {
		if len(trail) > 0 {
			ui.Text(c, strings.Join(trail, " › ")).FontSize(textCaption).TextColor(t.TextMuted).SingleLine().PassThrough()
		}
		ui.Text(c, n.Title).FontSize(textBody).Wrap().PassThrough()
		if changed {
			ui.Text(c, "画完之后改过，图上还是旧的").FontSize(textCaption).TextColor(t.Warning).PassThrough()
		}
		if note := strings.Join(strings.Fields(linkToken.ReplaceAllString(n.Note, "")), " "); note != "" {
			if r := []rune(note); len(r) > 90 {
				note = string(r[:90]) + "…"
			}
			ui.Box(c).FillWidth().Padding(6, 9).Margin(4, 0, 0).Radius(radiusSmall).Background(blockFill(t)).PassThrough().Children(func() {
				ui.Text(c, "备注："+library.Mask(note)).FontSize(textCaption + 0.5).TextColor(ink2(t)).Wrap().LineHeight(1.5).PassThrough()
			})
		}
	})
}

// diaObjectPanel says of a noun: what it is, its other names, and every
// place the map speaks of it, by canvas.
func (a *app) diaObjectPanel(c *ui.Context, o diagram.Object, head func(over, title string), say func(string)) {
	t := c.Theme()
	head(cmpOr(o.Kind, "名词"), o.Name)
	say(o.What)
	if len(o.Aliases) > 0 {
		ui.Text(c, "也叫："+strings.Join(o.Aliases, "、")).FontSize(textCaption).TextColor(t.TextMuted).Wrap()
	}
	if f := a.diaOf(a.dia.node); f != nil {
		idx := slices.IndexFunc(f.Objects, func(p diagram.Object) bool { return p.Name == o.Name }) + 1
		type place struct {
			kind string
			n    int
		}
		var places []place
		for _, k := range f.Kinds() {
			if l := a.nounLight(f, o, k); k != "objects" && len(l.nodes)+len(l.rows)+len(l.cells) > 0 {
				places = append(places, place{k, len(l.nodes) + len(l.rows) + len(l.cells)})
			}
		}
		if len(places) > 0 && idx > 0 {
			ui.Column(c.Key("on-diagrams")).FillWidth().Children(func() {
				trayHead(c, "on-diagrams-head", "在图上", "", nil)
				for _, p := range places {
					unit := "处"
					switch p.kind {
					case "table":
						unit = "行"
					case "compare":
						unit = "格"
					}
					if diaRow(c, "on:"+p.kind, "在"+diaKinds[p.kind]+"里看", fmt.Sprintf("%d %s", p.n, unit), false).Clicked() {
						a.dia.kind, a.dia.pick, a.dia.noun = p.kind, "", idx
					}
				}
			})
		}
	}
	ms := a.mentions(o)
	if len(ms) == 0 {
		ui.Text(c, "导图里没有找到写着这个词的主题。").FontSize(textCaption).TextColor(t.TextMuted).Wrap()
		return
	}
	ui.Column(c.Key("mentions")).FillWidth().Children(func() {
		trayHead(c, "mentions-head", "导图里提到它的地方", fmt.Sprintf("%d 处", len(ms)), nil)
		var sheet *model.Document
		for i, m := range ms {
			if i == 40 {
				ui.Text(c, fmt.Sprintf("还有 %d 处", len(ms)-i)).FontSize(textCaption).TextColor(t.TextMuted).Padding(8, 4)
				break
			}
			if m.sheet != sheet && len(a.file.Sheets) > 1 { // by canvas, where the map has several
				sheet = m.sheet
				ui.Text(c, "画布 · "+sheet.Name()).FontSize(textCaption).FontWeight(700).TextColor(t.TextMuted).Padding(10, 4, 2)
			}
			row := ui.Column(c.Key(m.node.ID)).FillWidth().Padding(9, 4).Gap(2).Cursor(ui.CursorPointer).Label("提到 "+m.node.Title).
				BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Background(t.Text.Alpha(0)).Transition(rowMotion)
			if row.Hovered() {
				row.Background(t.Text.Alpha(0.035))
			}
			if row.Clicked() {
				id := m.node.ID
				a.later(func() { a.diaSource(id) })
			}
			row.Children(func() {
				if m.path != "" {
					ui.Text(c, m.path).FontSize(textCaption).TextColor(t.TextMuted).SingleLine().PassThrough()
				}
				ui.Text(c, m.node.Title).FontSize(textBody).Wrap().PassThrough()
			})
		}
	})
}

// diaSection is, on a topic's page, what was drawn of it: its kinds, each
// opened by a click; that the map changed since; that its table is to be
// asked back.
func (a *app) diaSection(c *ui.Context, n *model.Node) {
	f := a.diaOf(n.ID)
	busy := a.diaBusy == n.ID
	if f == nil && !busy && (a.diaErr == "" || a.diaErrFor != n.ID) {
		return
	}
	t := c.Theme()
	sub := ""
	if f != nil {
		sub = whenLabel(f.Drawn, a.now()) + " 画的"
	}
	ui.Column(c.Key("dia-section")).FillWidth().Children(func() {
		trayHead(c, "dia-section-head", "图解", sub, nil)
		switch {
		case busy:
			a.diaStages(c, n.ID)
			return
		case f == nil:
			ui.Row(c.Key("dia-failed")).Gap(8).AlignItems(ui.Center).FillWidth().Padding(0, 4).Children(func() {
				ui.Text(c, a.diaErr).FontSize(textSmall).TextColor(t.Danger).Grow(1).Shrink(1).MinWidth(0).Wrap()
				if textKey(c, "再试一次", "再画一次图解", "").Clicked() {
					a.later(func() { a.drawDia(n.ID, "") })
				}
			})
			return
		}
		for _, k := range f.Kinds() {
			if diaRow(c, "open:"+k, diaKinds[k], "", false).Label("图解 " + diaKinds[k]).Clicked() {
				a.later(func() { a.openDia(n.ID, k) })
			}
		}
		note := func(k, text, act string, do func()) {
			ui.Row(c.Key(k)).FillWidth().Margin(8, 0, 0).Padding(6, 6, 6, 10).Gap(8).Radius(radiusPill).AlignItems(ui.Center).Background(blockFill(t)).Children(func() {
				ui.Box(c).Size(8, 8).Radius(4).Background(t.Warning).Shrink(0)
				ui.Text(c, text).FontSize(textSmall).TextColor(ink2(t)).Grow(1).Shrink(1).MinWidth(0).SingleLine()
				if textKey(c, act, k+act, "").Clicked() {
					a.later(do)
				}
			})
		}
		if a.diaChanges(f).n > 0 {
			note("dia-stale-note", "导图改过，图可能旧了", "重画", func() { a.drawDia(n.ID, f.Told) })
		}
		if due := a.dueKind(f); due != "" {
			note("dia-due-note", diaKinds[due]+"该再考了", "考我", func() { a.askBack(f) })
		}
	})
}

// mapDiasSection lists, on the canvas's page, what was drawn of the map's
// topics, on every canvas: a set is found again from here.
func (a *app) mapDiasSection(c *ui.Context) {
	sets := a.mapDias()
	if len(sets) == 0 {
		return
	}
	ui.Column(c.Key("map-dias")).FillWidth().Children(func() {
		trayHead(c, "map-dias-head", "图解", strconv.Itoa(len(sets)), nil)
		for _, f := range sets {
			n := a.file.Node(f.Node)
			sub := ""
			if d := a.file.SheetOf(f.Node); d != nil && len(a.file.Sheets) > 1 {
				sub = d.Name()
			}
			if diaRow(c, "set:"+f.Node, n.Title, sub, false).Label("图解 " + n.Title).Clicked() {
				id := f.Node
				a.later(func() { a.openDia(id, "") })
			}
		}
	})
}
