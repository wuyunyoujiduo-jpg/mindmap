package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/diagram"
)

// 对比, the fifth kind of a set (diagram.go): options side by side, a
// column an option and a row what they are compared by, which a tree does
// not say. As the other kinds it is drawn by the AI from a topic's branch
// and never edited: a cell says what the map says of an option and the
// topics it says so in, and one the map does not speak of is left open, a
// dashed 导图里没说, for the user to fill in the map.
//
// It says nothing of which option is the better: the AI is told not to
// (diaAsk), and a row that judges is dropped (diagram.Verdict). That is
// the user's, and the one thing on a set written by hand: 我的倾向, a mark
// on one option, kept beside the table by the option's name (Set.Lean) so
// that drawing the set again keeps it.
//
// Read: told a row a sentence, made of the cells' own words
// (compareSay); asked back with a column covered; and with the rows in
// which every option says the same put away. More than compareWide
// options do not fit side by side, and are a card each down the page.

// compareWide is how many options a table holds side by side.
const compareWide = 4

// compareDim is how wide the column of what is compared by is.
const compareDim = 150

// comparePick names a cell of the comparison as what is chosen: its row
// and its column, here from 0, there from 1.
func comparePick(row, col int) string {
	return "cell:" + strconv.Itoa(row+1) + ":" + strconv.Itoa(col+1)
}

// compareCell is the cell a pick names, its row and column from 0.
func compareCell(t *diagram.Compare, pick string) (row, col int, ok bool) {
	parts := strings.Split(pick, ":")
	if t == nil || len(parts) != 3 || parts[0] != "cell" {
		return 0, 0, false
	}
	row, _ = strconv.Atoi(parts[1])
	col, _ = strconv.Atoi(parts[2])
	if row < 1 || row > len(t.Rows) || col < 1 || col > len(t.Options) {
		return 0, 0, false
	}
	return row - 1, col - 1, true
}

// compareShown are the rows of the comparison that show, from 0: all, or
// those in which the options differ.
func (a *app) compareShown(f *diaFile) []int {
	var out []int
	for i, r := range f.Compare.Rows {
		if !a.dia.diff || !r.Same {
			out = append(out, i)
		}
	}
	return out
}

// compareQuizRows are the rows asked back with a column covered (both
// from 1): those in which the map speaks of the option, and the others do
// not say the same beside it.
func compareQuizRows(t *diagram.Compare, col int) []int {
	var rows []int
	if t != nil && col >= 1 && col <= len(t.Options) {
		for i, r := range t.Rows {
			if !r.Same && !r.Cells[col-1].Gap {
				rows = append(rows, i+1)
			}
		}
	}
	return rows
}

// compareCoverFrom is the first column from the one given (from 1), going
// round, that has something to ask back; 0 when none has.
func compareCoverFrom(t *diagram.Compare, from int) int {
	n := len(t.Options)
	for k := range n {
		if col := ((from-1+k)%n+n)%n + 1; len(compareQuizRows(t, col)) > 0 {
			return col
		}
	}
	return 0
}

// compareCover is the column to cover next: the one asked last while some
// of it was missed, else the one after it.
func compareCover(f *diaFile) int {
	from := 1
	if q := f.CompareQuiz; q != nil {
		if from = q.Col; len(q.Missed) == 0 {
			from++
		}
	}
	return compareCoverFrom(f.Compare, from)
}

// compareSay tells a row in a sentence, of the cells' own words: nothing
// is in it that the table does not say.
func compareSay(t *diagram.Compare, row int) string {
	r := t.Rows[row]
	if r.Same {
		return fmt.Sprintf("%s：%d 个方案都一样，%s。", r.Dim, len(t.Options), strings.TrimRight(r.Cells[0].Text, "。"))
	}
	parts := make([]string, len(r.Cells))
	for i, cell := range r.Cells {
		parts[i] = t.Options[i] + "，" + strings.TrimRight(cell.Text, "。")
		if cell.Gap {
			parts[i] = t.Options[i] + "，导图里没说"
		}
	}
	return r.Dim + "：" + strings.Join(parts, "；") + "。"
}

// leanTo marks the option the user leans to, or takes the mark off the one
// that has it. It is the user's own, kept with the set and not in what was
// drawn.
func (a *app) leanTo(f *diaFile, option string) {
	if f.Lean == option {
		option = ""
	}
	f.Lean = option
	if err := a.writeDia(f); err != nil {
		a.saveErr = "保存图解失败：" + err.Error()
	}
}

// compareMove takes the cell chosen to the next by an arrow, among the
// rows that show.
func (a *app) compareMove(f *diaFile, key ui.Key) {
	shown := a.compareShown(f)
	if len(shown) == 0 {
		return
	}
	row, col, ok := compareCell(f.Compare, a.dia.pick)
	at := slices.Index(shown, row)
	if !ok || at < 0 { // none chosen: the first
		a.dia.pick, a.diaReveal = comparePick(shown[0], 0), "row:"+strconv.Itoa(shown[0]+1)
		return
	}
	switch key {
	case ui.KeyDown:
		at++
	case ui.KeyUp:
		at--
	case ui.KeyRight:
		col++
	default:
		col--
	}
	if at >= 0 && at < len(shown) && col >= 0 && col < len(f.Compare.Options) {
		a.dia.pick, a.diaReveal = comparePick(shown[at], col), "row:"+strconv.Itoa(shown[at]+1)
	}
}

// diaCompare is the comparison: the options as its head, a row what they
// are compared by, and last the user's own row, 我的倾向. Bare, as a
// figure, that row shows only while an option is marked.
func (a *app) diaCompare(f *diaFile) {
	c := ui.Current()
	t := c.Theme()
	tb := f.Compare
	lit := a.diaLight(f)
	changed := a.diaChanges(f).changed
	shown := a.compareShown(f)
	reveal := a.diaReveal
	a.diaReveal = ""
	if len(tb.Options) > compareWide {
		a.compareCards(f, lit, changed, shown)
		return
	}
	a.diaRoom("dia-compare", true).Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("compare").Style(s.MaxWidth(900), s.Width(s.Fill), s.AlignSelf(s.Center)).Style(s.Padding(4, 20, 20)).Children(func() {
			ui.Row().Key("options").Style(s.Width(s.Fill), s.BorderColor(faint(t)), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				ui.Box().Style(s.Width(compareDim), s.NoShrink(true))
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for i, o := range tb.Options {
					ui.Box().Key(i).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(11, 14)).Children(func() {
						ui.Text(o).Style(s.FontSize(textBody), s.FontWeight(700), s.MaxLines(2), s.LineHeight(1.35))
					})
				}
			})
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, i := range shown {
				r := tb.Rows[i]
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Key(fmt.Sprint("row:", i+1)).Style(s.Width(s.Fill), s.Align(s.Stretch), s.BorderColor(hairline(t)), s.BorderWidth(0, 0, 1, 0)).
					Transition(rowMotion)
				if reveal == "row:"+strconv.Itoa(i+1) {
					// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
					row.ScrollIntoView()
				}
				row.Children(func() {
					a.compareDimCell(r.Dim, lit != nil && lit.rows != nil && !lit.rows[i+1])
					for k := range r.Cells {
						a.compareCellView(f, lit, changed, i, k)
					}
				})
			}
			if a.diaBare && f.Lean == "" {
				return
			}
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Row().Key("mine").Style(s.Width(s.Fill), s.Align(s.Stretch), s.BorderColor(faint(t)), s.BorderWidth(1, 0, 0, 0)).Style(s.Margin(-1, 0, 0)).Children(func() {
				ui.Box().Style(s.Width(compareDim), s.NoShrink(true), s.Padding(11, 14)).Children(func() {
					ui.Text("我的倾向").Style(s.FontSize(textSmall+0.5), s.FontWeight(700), s.NoWrap(true))
				})
				for _, o := range tb.Options {
					a.leanKey(f, o, false)
				}
			})
		})
	})
}

// compareDimCell is the first cell of a row: what the options are
// compared by, in muted type.
func (a *app) compareDimCell(dim string, dimmed bool) {
	b := ui.Box().Key("dim").Style(s.Width(compareDim), s.NoShrink(true), s.Padding(11, 14))
	hoverLook(b)
	if dimmed {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		b.Style(ui.LiveOpacity(0.25))
	}
	b.Children(func() {
		ui.Text(dim).Style(s.FontSize(textSmall+0.5), s.TextColor(s.Palette.TextMuted), s.MaxLines(2), s.LineHeight(1.5))
	})
}

// compareCellView is a cell of the comparison: what the map says of an
// option, to choose; a dashed 导图里没说 where it says nothing; a pale
// block while it is covered, asked back, which a click opens.
func (a *app) compareCellView(f *diaFile, lit *diaLit, changed map[string]bool, row, col int) ui.Element {
	c := ui.Current()
	t := c.Theme()
	tb := f.Compare
	r := tb.Rows[row]
	cell := r.Cells[col]
	pick := comparePick(row, col)
	quiz := a.dia.way == diaQuiz && a.dia.cover > 0
	asked := quiz && col == a.dia.cover-1 && !cell.Gap && !r.Same
	covered := asked && !a.dia.open[row+1]
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .InsetShadow(s.Palette.Accent.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.InsetShadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Box().Key(pick).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Padding(11, 14), s.Radius(radiusSmall), s.Background(s.Palette.
		Text.Alpha(0)), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1.5, Color: s.Palette.
		Accent.Alpha(0), Inset: true})).Label(r.Dim + "：" + tb.Options[col])

	hoverLook(el)
	if !a.diaBare && (!quiz || covered) {
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if el.Style(s.Cursor(s.CursorPointer)); el.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			el.Style(s.Background(blockFill(t)))
		}
	}
	if a.dia.pick == pick && !quiz {
		// TODO(mygo 1.0): .InsetShadow is an attribute now: put s.InsetShadow(…) in the element's Style, given a signal or a function of the state
		el.InsetShadow(0, 0, 0, 1.5, s.Palette.Accent)
	}
	if lit != nil && (lit.rows != nil && !lit.rows[row+1] || lit.cells != nil && !lit.cells[pick]) {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		el.Style(ui.LiveOpacity(0.25))
	}
	// TODO(mygo 1.0): this handler changes a.dia.open, a.dia.got, a.dia.open[row+1], a.dia.cur, a.dia.pick, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	el.OnClick(func() {
		switch {
		case covered:
			if a.dia.open == nil {
				a.dia.open, a.dia.got = map[int]bool{}, map[int]bool{}
			}
			a.dia.open[row+1], a.dia.cur = true, row+1
		case quiz:
		case a.dia.pick == pick:
			a.dia.pick = ""
		default:
			a.dia.pick = pick
		}
	})
	el.Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case covered:
			// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.09)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Key("cover").Style(s.Width(s.Fill), s.Height(20), s.Radius(radiusSmall), s.Background(s.Palette.Text.Alpha(0.09))).PassThrough(true)
		case cell.Gap:
			ui.Row().PassThrough(true).Children(func() { // as wide as its words
				ui.Box().Key("unsaid").Style(s.Padding(2, 8), s.Radius(radiusSmall), s.BorderWidth(1), s.BorderColor(faint(t)), s.BorderStyle(s.Dashed)).PassThrough(true).Children(func() {
					ui.Text("导图里没说").Style(s.FontSize(textSmall), s.TextColor(faint(t)), s.NoWrap(true)).PassThrough(true)
				})
			})
		default:
			txt := ui.Text(cell.Text).Style(s.FontSize(textSmall+0.5), s.LineHeight(1.5)).PassThrough(true)
			if r.Same {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				txt.Style(s.TextColor(s.Palette.TextMuted))
			}
			if slices.ContainsFunc(cell.Src, func(id string) bool { return changed[id] }) { // what it was drawn from has changed
				ui.Box().Key("stale").Style(s.Position(s.Absolute), s.Left(3), s.Top(17), s.Radius(4), s.Background(s.Palette.Warning)).Style(s.Width(7), s.Height(7)).PassThrough(true)
			}
		}
	})
	return el
}

// leanKey is an option's cell of 我的倾向: a click marks the option as the
// one leant to, a click again takes the mark off. On a card it is a key
// at the card's head.
func (a *app) leanKey(f *diaFile, option string, card bool) {
	c := ui.Current()
	t := c.Theme()
	on := f.Lean == option
	// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	el := ui.Row().Key("lean:"+option).Style(s.Gap(7), s.Align(s.Center), s.Radius(radiusSmall), s.Background(s.Palette.
		Text.Alpha(0))).Label("倾向 " + option)

	hoverLook(el)
	if card {
		// TODO(mygo 1.0): .Shrink is an attribute now: put s.Shrink(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		el.Style(s.Height(28)).Style(s.Padding(0, 10)).Style(s.NoShrink(true))
	} else {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		el.Style(s.Grow(1)).Style(s.Basis(0)).Style(s.MinWidth(0)).Style(s.Padding(11, 14))
	}
	if !a.diaBare {
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		el.Style(s.Cursor(s.CursorPointer)).Tooltip("标出你倾向这个方案；再点一下去掉")
		if on {
			el.Tooltip("不再倾向这个方案")
		}
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		el.Style(s.Hover(s.Background(blockFill(t))))
	}
	el.OnClick(func() {
		a.later(func() { a.leanTo(f, option) })
	})
	el.Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case on:
			ui.Box().Style(s.Width(8), s.Height(8)).Style(s.Radius(4), s.Background(s.Palette.Accent), s.NoShrink(true)).PassThrough(true)
			ui.Text("倾向这个").Style(s.FontSize(textSmall+0.5), s.FontWeight(700), s.TextColor(s.Palette.Accent), s.NoWrap(true)).PassThrough(true)
		case a.diaBare:
		case card:
			ui.Text("标为倾向").Style(s.FontSize(textSmall), s.TextColor(faint(t)), s.NoWrap(true)).PassThrough(true)
		case f.Lean == "":
			ui.Text("点一下标出").Style(s.FontSize(textSmall+0.5), s.TextColor(faint(t)), s.NoWrap(true)).PassThrough(true)
		}
	})
}

// compareCards is the comparison of more options than stand side by side:
// each a card down the page, what it is compared by as its lines.
func (a *app) compareCards(f *diaFile, lit *diaLit, changed map[string]bool, shown []int) {
	c := ui.Current()
	t := c.Theme()
	tb := f.Compare
	edge := float32(0.1) // wallCard's line, on a card that is not itself pressed
	if t.Dark {
		edge = 0.065
	}
	a.diaRoom("dia-compare", true).Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("compare-cards").Style(s.MaxWidth(700), s.Width(s.Fill), s.Gap(12), s.AlignSelf(s.Center)).Style(s.Padding(4, 20, 20)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for k, o := range tb.Options {
				// TODO(mygo 1.0): .InsetShadow(s.Palette.Text.Alpha(edge)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.InsetShadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Column().Key(fmt.Sprint("option:", k+1)).Style(s.Width(s.Fill), s.Radius(radiusCard), s.Background(cardColor(t)), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: s.Palette.
					Text.Alpha(edge), Inset: true})).Style(s.Padding(4, 4, 4)).
					Children(func() {
						ui.Row().Key("head").Style(s.Width(s.Fill), s.MinHeight(40), s.Padding(4, 4, 4, 14), s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Text(o).Style(s.FontSize(textBody), s.FontWeight(700), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
							ui.Spacer()
							if !a.diaBare || f.Lean == o {
								a.leanKey(f, o, true)
							}
						})
						for _, i := range shown {
							ui.Row().Key(fmt.Sprint("row:", i+1)).Style(s.Width(s.Fill), s.Align(s.Stretch), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Children(func() {
								a.compareDimCell(tb.Rows[i].Dim, lit != nil && lit.rows != nil && !lit.rows[i+1])
								a.compareCellView(f, lit, changed, i, k)
							})
						}
					})
			}
		})
	})
}

// compareWays is the row under the comparison: told a row a sentence,
// asked back with a column covered, and at its right the key that puts
// away the rows in which every option says the same.
func (a *app) compareWays(f *diaFile) {
	c := ui.Current()
	t := c.Theme()
	tb := f.Compare
	shown := a.compareShown(f)
	off := func() {
		// TODO(mygo 1.0): this handler changes a.dia.way, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		iconButton(iconClose, "不这样看了", "不这样看了 Esc", 30, true).OnClick(func() {
			a.dia.way = diaRead
		})
	}
	chip := func(k, text string) ui.Element {
		// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.Box().Key(k).Style(s.Height(30), s.Padding(0, 12), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), s.Background(s.Palette.
			Text.Alpha(0.05))).Label(text)

		hoverLook(b)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.09))))
		b.Children(func() {
			ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(ink2(t)), s.NoWrap(true)).PassThrough(true)
		})
		return press(b, 0.97)
	}
	if a.dia.way == diaCase || a.dia.way == diaTell && len(shown) == 0 ||
		a.dia.way == diaQuiz && len(compareQuizRows(tb, a.dia.cover)) == 0 {
		a.dia.way = diaRead
	}
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	row := ui.Row().Key(fmt.Sprint("dia-ways", a.dia.way)).Style(s.MinHeight(48), s.Padding(4, 12), s.Gap(8), s.Radius(radiusCard), s.Align(s.Center), s.NoShrink(true)).Style(s.Margin(0, 16, 6))
	if a.dia.way != diaRead {
		// TODO(mygo 1.0): .Justify is an attribute now: put s.Justify(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Style(s.Background(blockFill(t))).Style(s.Justify(s.Center))
	}
	row.Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch a.dia.way {
		case diaTell:
			step := min(a.dia.step, len(shown)-1)
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if iconButton(iconBack, "上一行", "上一行 ←", 30, step > 0).Clicked() && step > 0 {
				a.tellStep(f, -1)
			}
			ui.Textf("%d / %d", step+1, len(shown)).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
			ui.Text(compareSay(tb, shown[step])).Style(s.FontSize(textSmall+0.5), s.Shrink(1), s.MinWidth(0), s.MaxLines(3), s.LineHeight(1.4))
			next := "下一行"
			if step == len(shown)-1 {
				next = "讲完了"
			}
			accentButton(next, "→").OnClick(func() {
				a.tellStep(f, 1)
			})
			off()
		case diaQuiz:
			rows := compareQuizRows(tb, a.dia.cover)
			right := 0
			for _, r := range rows {
				if a.dia.got[r] {
					right++
				}
			}
			_, answered := a.dia.got[a.dia.cur]
			switch {
			case a.dia.cur > 0 && !answered:
				ui.Text("说对了吗？").Style(s.FontSize(textSmall + 0.5))
				if chip("quiz-right", "想对了").Clicked() {
					a.answerQuiz(true)
				}
				if chip("quiz-missed", "没想起来").Clicked() {
					a.answerQuiz(false)
				}
			case len(a.dia.got) >= len(rows):
				say := fmt.Sprintf("%d 格里想起 %d 格。", len(rows), right)
				if right < len(rows) {
					say += fmt.Sprintf("没想起来的，%d 天后「今天」会提醒你再考。", quizAgainMissed)
				} else {
					say += fmt.Sprintf("%d 天后再考一次。", quizAgainRight)
				}
				ui.Text(say).Style(s.FontSize(textSmall + 0.5))
			default:
				ui.Text("「"+tb.Options[a.dia.cover-1]+"」这一列盖住了。先自己说，再点格子看导图里是怎么写的。").Style(s.FontSize(textSmall+0.5), s.Shrink(1), s.MinWidth(0), s.MaxLines(2), s.LineHeight(1.4))
				ui.Textf("%d / %d", len(a.dia.got), len(rows)).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.NoWrap(true))
				if other := compareCoverFrom(tb, a.dia.cover+1); other != a.dia.cover && len(a.dia.got) == 0 {
					if chip("quiz-other", "换一列").Clicked() {
						a.dia.cover, a.dia.open, a.dia.got, a.dia.cur = other, map[int]bool{}, map[int]bool{}, 0
					}
				}
			}
			off()
		default:
			way := func(text, tip string, ic icon, w int, mark bool) {
				b := key(ui.Row().Key("way:"+text).Style(s.Height(30), s.Padding(0, 12), s.Gap(6), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).Label(text).Tooltip(tip), t)
				b.OnClick(func() {
					a.setDiaWay(w)
				})
				b.Children(func() {
					if ic >= 0 {
						glyph(ic, 11, ink2(t))
					}
					ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(ink2(t)), s.NoWrap(true)).PassThrough(true)
					if mark {
						ui.Box().Style(s.Width(7), s.Height(7)).Style(s.Radius(4), s.Background(s.Palette.Warning)).PassThrough(true)
					}
				})
			}
			way("讲一遍", "一行一行讲这张表，每行一句话", iconPlay, diaTell, false)
			if compareCover(f) > 0 {
				way("考我", "盖住一个方案的那一列，先自己说，再点开对一对", -1, diaQuiz, a.dueKind(f) == "compare")
			}
			ui.Spacer()
			if same := tb.Sames(); same > 0 {
				b := ui.Box().Key("diff").Style(s.Height(30), s.Padding(0, 12), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer)).
					Label("只看有差别的").Tooltip(fmt.Sprintf("收起每个方案都一样的 %d 行", same))
				hoverLook(b)
				ink := ink2(t)
				if a.dia.diff {
					b.Tooltip("每一行都看")
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					b.Style(s.Background(s.Palette.Accent.Alpha(0.12)))
					ink = s.Palette.Accent
				} else {
					key(b, t)
				}
				// TODO(mygo 1.0): this handler changes a.dia.diff, a.dia.pick, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					a.dia.diff = !a.dia.diff
					if row, _, ok := compareCell(tb, a.dia.pick); ok && a.dia.diff && tb.Rows[row].Same {
						a.dia.pick = "" // put away with its row
					}
				})
				b.Children(func() {
					txt := ui.Text("只看有差别的").Style(s.FontSize(textSmall), s.TextColor(ink), s.NoWrap(true)).PassThrough(true)
					if a.dia.diff {
						// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
						txt.Style(s.FontWeight(700))
					}
				})
			}
		}
	})
}

// compareNext says, in the right column with nothing chosen, what of the
// comparison to look at next: how many cells the map does not speak of,
// each a line that goes to it, and in how many rows the options say the
// same.
func (a *app) compareNext(f *diaFile) {
	c := ui.Current()
	t := c.Theme()
	tb := f.Compare
	gaps, sames := tb.Gaps(), tb.Sames()
	ui.Column().Key("compare-next").Style(s.Width(s.Fill)).Children(func() {
		trayHead("next-head", "接下来看什么", "", nil)
		fig := func(n int, what string) {
			ui.Row().Style(s.Gap(5), s.Align(s.Baseline)).Children(func() {
				ui.Text(strconv.Itoa(n)).Style(s.FontSize(textHeadline), s.FontWeight(700), s.FontFeatures("tnum"))
				ui.Text(what).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted))
			})
		}
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Row().Key("figures").Style(s.Gap(18)).Style(s.Padding(0, 4, 4)).Children(func() {
			fig(gaps, "格没说")
			fig(sames, "行都一样")
		})
		if gaps == 0 {
			return
		}
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Text("导图里没说到的").Style(s.FontSize(textCaption), s.FontWeight(700), s.TextColor(s.Palette.TextMuted)).Style(s.Padding(8, 4, 2))
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, r := range tb.Rows {
			for k, cell := range r.Cells {
				if !cell.Gap {
					continue
				}
				name := tb.Options[k] + "的" + r.Dim
				// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Key(comparePick(i, k)).Style(s.Width(s.Fill), s.Padding(9, 4), s.Gap(10), s.Align(s.Center), s.Cursor(s.CursorPointer), s.BorderColor(hairline(t)), s.Background(s.Palette.
					Text.Alpha(0)), s.BorderWidth(0, 0, 1, 0)).Label("没说 " + name).
					Transition(rowMotion)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.035))))
				// TODO(mygo 1.0): this handler changes a.dia.pick, a.dia.way, a.diaReveal, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				row.OnClick(func() {
					a.dia.pick, a.dia.way, a.diaReveal = comparePick(i, k), diaRead, "row:"+strconv.Itoa(i+1)
				})
				row.Children(func() {
					ui.Text(name).Style(s.FontSize(textSmall+0.5), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.LineHeight(1.5)).PassThrough(true)
					glyph(iconForward, 10, faint(t))
				})
			}
		}
	})
}
