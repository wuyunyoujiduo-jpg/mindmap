package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/diagram"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// diaPanel is the right column of the page: where what is chosen comes
// from in the map; told or walked, the step or the case; nothing chosen,
// the set itself.
func (a *app) diaPanel() {
	c := ui.Current()
	f := a.diaOf(a.dia.node)
	if f == nil {
		return
	}
	t := c.Theme()
	changed := a.diaChanges(f).changed
	head := func(over, title string) {
		if over != "" {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Text(over).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted)).Style(style.Margin(0, 0, -8))
		}
		ui.Text(title).Style(style.FontSize(textHeadline+2), style.FontWeight(700), style.LetterSpacing(-0.5), style.LineHeight(1.25))
	}
	say := func(text string) {
		if text != "" {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Text(text).Style(style.FontSize(textSmall+0.5), style.TextColor(ink2(t)), style.LineHeight(1.55)).Style(style.Margin(-6, 0, 0))
		}
	}
	sources := func(title string, ids []string) {
		if len(ids) == 0 {
			return
		}
		ui.Column().Key("sources").Style(style.Width(style.Fill)).Children(func() {
			trayHead("sources-head", title, fmt.Sprintf("%d 个主题", len(ids)), nil)
			for _, id := range ids {
				a.diaSourceRow(id, changed[id])
			}
		})
	}
	mend := func(ids []string) {
		to := f.Node
		if len(ids) > 0 && a.file.Node(ids[0]) != nil {
			to = ids[0]
		}
		ui.Row().Key("mend").Children(func() { // a key its own width, not the column's
			accentButton("去导图补上", "回到导图里这条规则的地方").OnClick(func() {
				a.later(func() { a.diaSource(to) })
			})
		})
	}
	num := func(prefix string) int {
		n, _ := strconv.Atoi(strings.TrimPrefix(a.dia.pick, prefix))
		return n
	}
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key(fmt.Sprint("dia-panel", a.dia.kind, a.dia.pick, a.dia.way, a.dia.step, a.dia.cas)).Style(style.Padding(4, 16, 20)).Style(style.Gap(14)).Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
			ui.Textf("每个方案都一样的行不考：旁边就是答案。有没想起来的，%d 天后「今天」会提醒你再考。", quizAgainMissed).
				Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
		case a.dia.kind == "compare" && f.Compare != nil && strings.HasPrefix(a.dia.pick, "cell:"):
			row, col, ok := compareCell(f.Compare, a.dia.pick)
			if !ok {
				a.diaSetPanel(f, head)
				break
			}
			cell := f.Compare.Rows[row].Cells[col]
			head(f.Compare.Options[col], f.Compare.Rows[row].Dim)
			if cell.Gap {
				ui.Box().Key("unsaid").Style(style.Width(style.Fill), style.Padding(8, 10), style.Radius(radiusSmall), style.BorderWidth(1), style.BorderColor(faint(t)), style.BorderStyle(style.Dashed)).Children(func() {
					ui.Text("导图里没有说到这一格。AI 不替你填：去导图里补上，再重画。").Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.LineHeight(1.5))
				})
				mend(nil)
			} else {
				say(cell.Text)
				if len(cell.Src) > 0 {
					sources("来自这些主题", cell.Src)
					ui.Text("点一个主题，回到导图里看它。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
				} else {
					ui.Text("AI 没说它出自哪个主题：对一对导图。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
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
				ui.Column().Key("facts").Style(style.Width(style.Fill)).Children(func() {
					trayHead("facts-head", "这个例子", "", nil)
					for i, fact := range cs.Facts {
						ui.Row().Key(i).Style(style.Width(style.Fill), style.Padding(9, 4), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							ui.Text(fact).Style(style.FontSize(textBody))
						})
					}
				})
			}
			ui.Column().Key("result").Style(style.Width(style.Fill), style.Gap(4)).Children(func() {
				ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Padding(0, 4)).Children(func() {
					if cs.Gap {
						ui.Box().Style(style.Width(8), style.Height(8)).Style(style.Radius(4), style.Background(style.Palette.Warning))
					}
					// TODO(mygo 1.0): .TextColor(t.Text.MixOklab(t.TextMuted, 0.45)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("结果").Style(style.FontSize(textSmall), style.FontWeight(700), style.TextColor(t.Text.MixOklab(t.TextMuted, 0.45)))
				})
				ui.Text(cs.Result).Style(style.FontSize(textSmall+0.5), style.TextColor(ink2(t)), style.LineHeight(1.55), style.Padding(0, 4))
			})
			if cs.Gap {
				var ids []string
				if cs.Row > 0 && f.Table != nil && cs.Row <= len(f.Table.Rows) {
					ids = f.Table.Rows[cs.Row-1].Src
				}
				mend(ids)
			}
			ui.Text("例子是 AI 照规则挑的。每张图上走的是同一个例子。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
		case a.dia.way == diaQuiz:
			head("考我", "判定表")
			say("结果盖住了。先自己想，再点开一行对一对。")
			ui.Textf("自己回想一遍，比再看一遍记得久。有没想起来的，%d 天后「今天」会提醒你再考。", quizAgainMissed).
				Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
		case strings.HasPrefix(a.dia.pick, "row:") && f.Table != nil && num("row:") >= 1 && num("row:") <= len(f.Table.Rows):
			no := num("row:")
			r := f.Table.Rows[no-1]
			if r.Gap {
				head("AI 看出来的", "这种情况没说清")
				say(r.Why)
			} else {
				head("表里的这一条", fmt.Sprintf("第 %d 条", no))
			}
			ui.Column().Key("cells").Style(style.Width(style.Fill)).Children(func() {
				line := func(k any, name, v string) {
					ui.Row().Key(k).Style(style.Width(style.Fill), style.Padding(8, 4), style.Gap(10), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
						ui.Text(name).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted), style.Width(84), style.NoShrink(true), style.SingleLine(true))
						ui.Text(cmpOr(v, "—")).Style(style.FontSize(textBody), style.Grow(1), style.Shrink(1), style.MinWidth(0))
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
			a.diaObjectPanel(f.Objects[num("obj:")-1], head, say)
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
				ui.Text("点一个主题，回到导图里看它。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
			} else {
				ui.Text("AI 没说它出自哪个主题：这一步可能是它补上的，对一对导图。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
			}
		default:
			a.diaSetPanel(f, head)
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
func (a *app) diaSetPanel(f *diaFile, head func(over, title string)) {
	c := ui.Current()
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
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Text(from+" · "+whenLabel(f.Drawn, a.now())).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted)).Style(style.Margin(-8, 0, 0))

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if f.Partial {
		ui.Row().Key("partial").Style(style.Width(style.Fill), style.Padding(8, 10), style.Gap(8), style.Radius(radiusPill), style.Background(blockFill(t))).Children(func() {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Box().Style(style.Width(8), style.Height(8)).Style(style.Radius(4), style.Background(style.Palette.Warning), style.NoShrink(true)).Style(style.Margin(5, 0, 0))
			ui.Text("这一支太长，AI 只读了前面一部分。选它下面小一些的分支来画，会更全、更准。").Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.LineHeight(1.5), style.Grow(1), style.Shrink(1), style.MinWidth(0))
		})
	}
	compare := a.dia.kind == "compare" && f.Compare != nil
	if compare {
		a.compareNext(f)
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(f.Gaps) > 0 {
		ui.Column().Key("gaps").Style(style.Width(style.Fill)).Children(func() {
			trayHead("gaps-head", "AI 看出来的", fmt.Sprintf("%d 处没说清", len(f.Gaps)), nil)
			for i, g := range f.Gaps {
				// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Key(i).Style(style.Width(style.Fill), style.Padding(9, 4), style.Gap(10), style.Cursor(style.CursorPointer), style.BorderColor(hairline(t)), style.Background(style.Palette.
					Text.Alpha(0)), style.BorderWidth(0, 0, 1, 0)).Label(g.Say).
					Transition(rowMotion)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.035))))
				// TODO(mygo 1.0): this handler changes a.dia.kind, a.dia.pick, a.dia.way, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				row.OnClick(func() {
					if g.Row > 0 && f.Table != nil {
						a.dia.kind, a.dia.pick, a.dia.way = "table", "row:"+strconv.Itoa(g.Row), diaRead
					} else {
						a.dia.pick = "gap:" + strconv.Itoa(i+1)
					}
				})
				row.Children(func() {
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					ui.Box().Style(style.Width(8), style.Height(8)).Style(style.Radius(4), style.Background(style.Palette.Warning), style.NoShrink(true)).Style(style.Margin(6, 0, 0)).PassThrough(true)
					ui.Text(g.Say).Style(style.FontSize(textSmall+0.5), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.LineHeight(1.5)).PassThrough(true)
				})
			}
		})
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(f.Cases) > 0 && !compare { // a case walks the flow, the states and the table
		ui.Column().Key("cases").Style(style.Width(style.Fill)).Children(func() {
			trayHead("cases-head", "拿例子走一遍", "", nil)
			for i, cs := range f.Cases {
				sub := ""
				if cs.Gap {
					sub = "走不通"
				}
				// TODO(mygo 1.0): this handler changes a.dia.cas, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				diaRow(fmt.Sprint("case:", i), cs.Title, sub, false).Label("例子 " + cs.Title).OnClick(func() {
					a.setDiaWay(diaCase)
					a.dia.cas = i
					a.revealCase(f)
				})
			}
		})
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if q := f.CompareQuiz; q != nil && compare {
		cells := len(compareQuizRows(f.Compare, q.Col))
		text := fmt.Sprintf("上次考「%s」：%d 格里想起 %d 格", f.Compare.Options[q.Col-1], cells, max(cells-len(q.Missed), 0))
		if a.dueKind(f) == "compare" {
			text += " · 该再考了"
		} else {
			text += " · " + dayLabel(q.Next, a.now()) + "再考"
		}
		ui.Text(text).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if q := f.Quiz; q != nil && f.Table != nil && !compare {
		rows := len(quizRows(f.Table))
		text := fmt.Sprintf("上次考：%d 条里想起 %d 条", rows, rows-len(q.Missed))
		if a.quizDue(f) {
			text += " · 该再考了"
		} else {
			text += " · " + dayLabel(q.Next, a.now()) + "再考"
		}
		ui.Text(text).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
	}
	ui.Column().Key("tell-ai").Style(style.Width(style.Fill), style.Gap(8)).Children(func() {
		trayHead("tell-head", "让 AI 改图", "", nil)
		box := captureBox("dia-told").Style(style.MinHeight(38), style.Padding(2, 8, 2, 10))
		var in ui.Element
		box.Children(func() {
			// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep a.dia.told in a *ui.Signal and pass it
			in = ui.TextInputBase(&a.dia.told).Placeholder("比如：把验收拆成两步").Key("told").Style(style.FontSize(textSmall+0.5), style.Grow(1), style.Basis(0), style.MinWidth(0)).Label("告诉 AI 怎么改这张图")

			if in.Submitted() && strings.TrimSpace(a.dia.told) != "" {
				told := a.dia.told
				if a.diaBusy == "" { // kept while another is being drawn, which is said
					a.dia.told = ""
				}
				a.later(func() { a.drawDia(f.Node, told) })
			}
		})
		captureFocus(box, in)
		ui.Text("写一句，记下后 AI 照着重画。图是照导图画的：规则变了就改导图，再重画。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.LineHeight(1.5))
	})
}

// diaRow is a row of a short list in the right column: a name, a word on
// it, and that it goes somewhere.
func diaRow(k, name, sub string, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.Row().Key(k).Style(style.MinHeight(42), style.Width(style.Fill), style.Padding(0, 4), style.Gap(10), style.Align(style.Center), style.Cursor(style.CursorPointer), style.BorderColor(hairline(t)), style.Background(style.Palette.
		Text.Alpha(0)), style.BorderWidth(0, 0, 1, 0)).Label(name).
		Transition(rowMotion)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	row.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.035))))
	row.Children(func() {
		txt := ui.Text(name).Style(style.FontSize(textBody), style.NoWrap(true)).PassThrough(true)
		if on {
			// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
			txt.Style(style.FontWeight(700))
		}
		ui.Spacer()
		if sub != "" {
			ui.Text(sub).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true)).PassThrough(true)
		}
		glyph(iconForward, 10, faint(t))
	})
	return row
}

// diaSourceRow is a topic something was drawn from: where it is, what it
// says, its note; a click goes to it in the map.
func (a *app) diaSourceRow(id string, changed bool) {
	c := ui.Current()
	t := c.Theme()
	n := a.file.Node(id)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if n == nil {
		ui.Row().Key("src:"+id).Style(style.Width(style.Fill), style.Padding(10, 4), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("这个主题已经不在导图里了").Style(style.FontSize(textSmall), style.TextColor(style.Palette.Warning))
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
	// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.Column().Key("src:"+id).Style(style.Width(style.Fill), style.Padding(10, 4), style.Gap(3), style.Cursor(style.CursorPointer), style.BorderColor(hairline(t)), style.Background(style.Palette.
		Text.Alpha(0)), style.BorderWidth(0, 0, 1, 0)).Label("主题 " + n.Title).
		Tooltip("回到导图里看这个主题").Transition(rowMotion)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	row.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.035))))
	row.OnClick(func() {
		a.later(func() { a.diaSource(id) })
	})
	row.Children(func() {
		if len(trail) > 0 {
			ui.Text(strings.Join(trail, " › ")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).PassThrough(true)
		}
		ui.Text(n.Title).Style(style.FontSize(textBody)).PassThrough(true)
		if changed {
			ui.Text("画完之后改过，图上还是旧的").Style(style.FontSize(textCaption), style.TextColor(style.Palette.Warning)).PassThrough(true)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if note := strings.Join(strings.Fields(linkToken.ReplaceAllString(n.Note, "")), " "); note != "" {
			if r := []rune(note); len(r) > 90 {
				note = string(r[:90]) + "…"
			}
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Box().Style(style.Width(style.Fill), style.Padding(6, 9), style.Radius(radiusSmall), style.Background(blockFill(t))).Style(style.Margin(4, 0, 0)).PassThrough(true).Children(func() {
				ui.Text("备注："+library.Mask(note)).Style(style.FontSize(textCaption+0.5), style.TextColor(ink2(t)), style.LineHeight(1.5)).PassThrough(true)
			})
		}
	})
}

// diaObjectPanel says of a noun: what it is, its other names, and every
// place the map speaks of it, by canvas.
func (a *app) diaObjectPanel(o diagram.Object, head func(over, title string), say func(string)) {
	c := ui.Current()
	t := c.Theme()
	head(cmpOr(o.Kind, "名词"), o.Name)
	say(o.What)
	if len(o.Aliases) > 0 {
		ui.Text("也叫："+strings.Join(o.Aliases, "、")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
			ui.Column().Key("on-diagrams").Style(style.Width(style.Fill)).Children(func() {
				trayHead("on-diagrams-head", "在图上", "", nil)
				for _, p := range places {
					unit := "处"
					switch p.kind {
					case "table":
						unit = "行"
					case "compare":
						unit = "格"
					}
					// TODO(mygo 1.0): this handler changes a.dia.kind, a.dia.pick, a.dia.noun, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					diaRow("on:"+p.kind, "在"+diaKinds[p.kind]+"里看", fmt.Sprintf("%d %s", p.n, unit), false).OnClick(func() {
						a.dia.kind, a.dia.pick, a.dia.noun = p.kind, "", idx
					})
				}
			})
		}
	}
	ms := a.mentions(o)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(ms) == 0 {
		ui.Text("导图里没有找到写着这个词的主题。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
		return
	}
	ui.Column().Key("mentions").Style(style.Width(style.Fill)).Children(func() {
		trayHead("mentions-head", "导图里提到它的地方", fmt.Sprintf("%d 处", len(ms)), nil)
		var sheet *model.Document
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, m := range ms {
			if i == 40 {
				ui.Textf("还有 %d 处", len(ms)-i).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.Padding(8, 4))
				break
			}
			if m.sheet != sheet && len(a.file.Sheets) > 1 { // by canvas, where the map has several
				sheet = m.sheet
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Text("画布 · "+sheet.Name()).Style(style.FontSize(textCaption), style.FontWeight(700), style.TextColor(style.Palette.TextMuted)).Style(style.Padding(10, 4, 2))
			}
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			row := ui.Column().Key(m.node.ID).Style(style.Width(style.Fill), style.Padding(9, 4), style.Gap(2), style.Cursor(style.CursorPointer), style.BorderColor(hairline(t)), style.Background(style.Palette.
				Text.Alpha(0)), style.BorderWidth(0, 0, 1, 0)).Label("提到 " + m.node.Title).
				Transition(rowMotion)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			row.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.035))))
			row.OnClick(func() {
				id := m.node.ID
				a.later(func() { a.diaSource(id) })
			})
			row.Children(func() {
				if m.path != "" {
					ui.Text(m.path).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).PassThrough(true)
				}
				ui.Text(m.node.Title).Style(style.FontSize(textBody)).PassThrough(true)
			})
		}
	})
}

// diaSection is, on a topic's page, what was drawn of it: its kinds, each
// opened by a click; that the map changed since; that its table is to be
// asked back.
func (a *app) diaSection(n *model.Node) {
	c := ui.Current()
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
	ui.Column().Key("dia-section").Style(style.Width(style.Fill)).Children(func() {
		trayHead("dia-section-head", "图解", sub, nil)
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case busy:
			a.diaStages(n.ID)
			return
		case f == nil:
			ui.Row().Key("dia-failed").Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill), style.Padding(0, 4)).Children(func() {
				ui.Text(a.diaErr).Style(style.FontSize(textSmall), style.TextColor(style.Palette.Danger), style.Grow(1), style.Shrink(1), style.MinWidth(0))
				textKey("再试一次", "再画一次图解", "").OnClick(func() {
					a.later(func() { a.drawDia(n.ID, "") })
				})
			})
			return
		}
		for _, k := range f.Kinds() {
			diaRow("open:"+k, diaKinds[k], "", false).Label("图解 " + diaKinds[k]).OnClick(func() {
				a.later(func() { a.openDia(n.ID, k) })
			})
		}
		note := func(k, text, act string, do func()) {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Row().Key(k).Style(style.Width(style.Fill), style.Padding(6, 6, 6, 10), style.Gap(8), style.Radius(radiusPill), style.Align(style.Center), style.Background(blockFill(t))).Style(style.Margin(8, 0, 0)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8)).Style(style.Radius(4), style.Background(style.Palette.Warning), style.NoShrink(true))
				ui.Text(text).Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true))
				textKey(act, k+act, "").OnClick(func() {
					a.later(do)
				})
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
func (a *app) mapDiasSection() {
	sets := a.mapDias()
	if len(sets) == 0 {
		return
	}
	ui.Column().Key("map-dias").Style(style.Width(style.Fill)).Children(func() {
		trayHead("map-dias-head", "图解", strconv.Itoa(len(sets)), nil)
		for _, f := range sets {
			n := a.file.Node(f.Node)
			sub := ""
			if d := a.file.SheetOf(f.Node); d != nil && len(a.file.Sheets) > 1 {
				sub = d.Name()
			}
			diaRow("set:"+f.Node, n.Title, sub, false).Label("图解 " + n.Title).OnClick(func() {
				id := f.Node
				a.later(func() { a.openDia(id, "") })
			})
		}
	})
}
