package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// visibleTasks returns the tasks that pass the search and tag filter.
func (a *app) visibleTasks() []model.TaskNode {
	var out []model.TaskNode
	for _, tn := range a.file.Tasks() {
		if a.highlighted(tn.Node) {
			out = append(out, tn)
		}
	}
	return out
}

// keyMarker is the red flag: the nodes it marks are the board's 重点问题,
// whatever their status, and whether tasks or not.
const keyMarker = "flag:red"

// keyIssues returns the nodes of every canvas marked as 重点问题 that pass
// the search and tag filter, in map order.
func (a *app) keyIssues() []model.TaskNode {
	var out []model.TaskNode
	for _, d := range a.file.Sheets {
		var walk func(n *model.Node, parents []string)
		walk = func(n *model.Node, parents []string) {
			if slices.Contains(n.Markers, keyMarker) && a.highlighted(n) {
				out = append(out, model.TaskNode{Node: n, Parents: slices.Clone(parents), Sheet: d})
			}
			parents = append(parents, n.Title)
			for _, c := range n.Children {
				walk(c, parents)
			}
			if t := n.SummaryTopic(); t != nil { // as Document.Tasks walks
				walk(t, parents)
			}
		}
		if d.Root != nil {
			walk(d.Root, nil)
		}
		for _, n := range d.Floating {
			walk(n, nil)
		}
	}
	return out
}

// setKeyIssue marks a node as 重点问题, or takes the mark off.
func (a *app) setKeyIssue(n *model.Node, on bool) {
	if slices.Contains(n.Markers, keyMarker) == on {
		return
	}
	a.toggleMarker(n, keyMarker)
}

// sortTasks puts the tasks due first first, then the most important.
func sortTasks(tasks []model.TaskNode) {
	sort.SliceStable(tasks, func(i, j int) bool {
		ti, tj := tasks[i].Node.Task, tasks[j].Node.Task
		switch {
		case ti.Due != nil && tj.Due == nil:
			return true
		case ti.Due == nil && tj.Due != nil:
			return false
		case ti.Due != nil && !ti.Due.Equal(*tj.Due):
			return ti.Due.Before(*tj.Due)
		}
		return ti.Priority > tj.Priority
	})
}

// boardView shows the tasks in a column per status; dragging a card to
// another column changes its status.
func (a *app) boardView() {
	tasks := a.visibleTasks()
	sortTasks(tasks)
	ui.Column().Style(style.Grow(1)).Children(func() {
		a.boardColumns(tasks)
	})
}

func (a *app) boardColumns(tasks []model.TaskNode) {
	c := ui.Current()
	t := c.Theme()
	// Columns on the page itself, not in gray boxes: a heading over a
	// hairline, then the cards; a column a task is dragged over tints.
	cols := func() {
		a.keyIssueColumn()
		for _, s := range model.Statuses {
			var col []model.TaskNode
			for _, tn := range tasks {
				if tn.Node.Task.Status == s {
					col = append(col, tn)
				}
			}
			// A hollow in the page, faintly of its state's color.
			column := boardColumn(ui.Column().Key(string(s))).Style(style.Radius(radiusCard), style.Padding(0, 6), style.Background(blockFill(t)))
			// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
			if _, over := ui.DragOver[nodeDrag](column); over {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				column.Style(style.Background(statusColor(s).Alpha(0.08)))
			}
			// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
			if d, ok := ui.Drop[nodeDrag](column); ok {
				if sheet := a.file.SheetOf(d.ID); sheet != nil {
					if n, _ := sheet.Find(d.ID); n != nil && (n.Task == nil || n.Task.Status != s) { // a 重点问题 not a task becomes one
						a.setStatus(n, s)
					}
				}
			}
			column.Children(func() {
				boardHead(func() { statusIcon(s, 14) }, s.Label(), len(col))
				if len(col) == 0 {
					ui.Text("拖动卡片到这里").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Margin(8, 4))
					ui.Spacer()
					return
				}
				// A virtual list: only the cards in view are built.
				st := a.boardList(s)
				if i := slices.IndexFunc(col, func(tn model.TaskNode) bool { return tn.Node.ID == a.boardReveal }); i >= 0 {
					st.ScrollIntoView(i)
					a.boardReveal = ""
				}
				// TODO(mygo 1.0): .Rows is not in 1.0: see docs/ui/migration.md
				// TODO(mygo 1.0): ItemKey is gone: a collection's key is its second argument (ui.List(items, key, row))
				ui.List(st, len(col)).Style(style.Grow(1)).ItemKey(func(i int) any { return col[i].Node.ID }).Rows(func(r ui.ListRow) {
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					ui.Box(r.Context).Style(style.Padding(0, 0, 8)).Children(func() {
						a.taskCard(r.Context, col[r.Index], false)
					})
				})
			})
		}
	}
	// On a phone the columns are a finger's swipe apart, each a card's
	// width (boardColumn): side by side in its width they were a few
	// characters wide, a word a line.
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if narrowLayout {
		ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Grow(1)).Key("board-scroll").Children(func() {
			ui.Row().Style(style.Height(style.Fill), style.Padding(12, 16), style.Gap(12), style.Align(style.Stretch)).Children(cols)
		})
		return
	}
	ui.Row().Style(style.Grow(1), style.Padding(14, 16), style.Gap(16), style.Align(style.Stretch)).Children(cols)
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
func (a *app) boardList(s model.Status) *ui.ListState {
	if a.boardLists == nil {
		a.boardLists = map[model.Status]*ui.ListState{}
	}
	if a.boardLists[s] == nil {
		a.boardLists[s] = &ui.ListState{}
	}
	return a.boardLists[s]
}

// showOnBoard shows the task with the ID on the board, selected and in
// view.
func (a *app) showOnBoard(id string) {
	n, _ := a.doc.Find(id)
	if n == nil || n.Task == nil {
		return
	}
	a.selectNode(id)
	a.showView(viewBoard)
	a.boardReveal = id
}

// boardHead is a column's heading over a hairline: its mark, its name,
// how many.
func boardHead(mark func(), name string, n int) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Row().Style(style.Padding(12, 6, 10)).Style(style.Gap(8), style.Align(style.Center)).Children(func() {
		mark()
		ui.Text(name).Style(style.FontSize(textBody), style.FontWeight(700))
		ui.Text(fmt.Sprint(n)).Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.FontFeatures("tnum"))
	})
}

// keyIssueColumn is the board's column of 重点问题: the nodes marked with
// the red flag, which stay in their status's column too. A card dropped
// on it is marked.
func (a *app) keyIssueColumn() {
	col := a.keyIssues()
	red := style.Hex("#D9605B")
	// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.04)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	column := boardColumn(ui.Column().Key("key-issues")).Style(style.Radius(radiusCard), style.Background(style.Palette.Text.Alpha(0.04)), style.Padding(0, 6))
	// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if _, over := ui.DragOver[nodeDrag](column); over {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Alpha is not in 1.0: see docs/ui/migration.md
		column.Style(style.Background(red.Alpha(0.08)))
	}
	// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if d, ok := ui.Drop[nodeDrag](column); ok {
		if sheet := a.file.SheetOf(d.ID); sheet != nil {
			if n, _ := sheet.Find(d.ID); n != nil {
				a.setKeyIssue(n, true)
			}
		}
	}
	column.Children(func() {
		boardHead(func() {
			ui.Box().Style(style.Width(14), style.Height(14)).Draw(func(p *ui.Painter, r ui.Rect) { drawMarker(p, r, keyMarker) })
		}, "重点问题", len(col))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(col) == 0 {
			ui.Text("主题打上红旗，或把卡片拖到这里").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Margin(8, 4))
			ui.Spacer()
			return
		}
		// TODO(mygo 1.0): .Rows is not in 1.0: see docs/ui/migration.md
		// TODO(mygo 1.0): ItemKey is gone: a collection's key is its second argument (ui.List(items, key, row))
		ui.List(a.boardList("key"), len(col)).Style(style.Grow(1)).ItemKey(func(i int) any { return col[i].Node.ID }).Rows(func(r ui.ListRow) {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Box(r.Context).Style(style.Padding(0, 0, 8)).Children(func() {
				a.taskCard(r.Context, col[r.Index], col[r.Index].Node.Task != nil)
			})
		})
	})
}

// taskCard shows a task: its title, where it is in the map, its tags and
// dates. A click selects it; a double click shows it in the map.
func (a *app) taskCard(tn model.TaskNode, showStatus bool) {
	c := ui.Current()
	t := c.Theme()
	n := tn.Node
	task := n.Task
	if task == nil { // a 重点问题 that is not a task
		task = &model.Task{}
	}
	card := paper(ui.Column().Style(style.Padding(11, 13), style.Gap(6), style.Radius(radiusRow+2)), t).
		Drag(nodeDrag{n.ID}).Style(style.Cursor(style.CursorPointer)).Label(n.Title)
	if n.ID == a.selected {
		chosenCard(card, t)
	}
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	if card.Pressed() {
		a.selectTask(tn)
	}
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if card.DoubleClicked() {
		a.showView(viewMap)
		a.selectTask(tn)
		a.selectNode(n.ID)
		a.canvas.Focus()
	}
	// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
	if card.Dragging() {
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		card.Style(ui.LiveOpacity(0.4))
	}
	card.ContextMenu(func(m *ui.Menu) {
		a.selectTask(tn)
		if m.Item("在导图中显示").Chosen() {
			a.showView(viewMap)
			a.selectNode(n.ID)
		}
		m.Submenu("任务状态", func(m *ui.Menu) {
			for _, s := range model.Statuses {
				if m.Item(s.Label()).Checked(n.Task != nil && task.Status == s).Chosen() {
					a.setStatus(n, s)
				}
			}
		})
		key := slices.Contains(n.Markers, keyMarker)
		label := "标为重点问题"
		if key {
			label = "移出重点问题"
		}
		if m.Item(label).Chosen() {
			a.setKeyIssue(n, !key)
		}
	})
	card.Children(func() {
		ui.Row().Style(style.Gap(6), style.Align(style.Start)).Children(func() {
			if showStatus {
				statusIcon(task.Status, 13).Style(style.Margin(3, 0, 0, 0))
			}
			title := ui.Text(n.Title).Style(style.FontSize(textBody), style.FontWeight(700), style.LineHeight(1.4), style.Grow(1))
			if task.Status == model.StatusDone {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Strikethrough is an attribute now: put s.Strikethrough(…) in the element's Style, given a signal or a function of the state
				title.Style(style.Strikethrough(true)).Style(style.TextColor(style.Palette.TextMuted))
			}
			if task.Priority != model.PriorityNone { // on a wash of its color
				pc := priorityColor(task.Priority)
				// TODO(mygo 1.0): .Background(pc.Alpha(0.13)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Padding(1, 7), style.Radius(radiusPill), style.Background(pc.Alpha(0.13)), style.NoShrink(true)).Children(func() {
					// TODO(mygo 1.0): .TextColor(pc.MixOklab(t.Text, 0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(task.Priority.Label()).Style(style.FontSize(11), style.FontWeight(700), style.TextColor(pc.MixOklab(t.Text, 0.25)), style.NoWrap(true))
				})
			}
		})
		where := tn.Parents
		if len(where) > 0 {
			where = where[1:] // the root says little
		}
		if len(a.file.Sheets) > 1 && tn.Sheet != nil {
			where = append([]string{tn.Sheet.Name()}, where...)
		}
		if len(where) > 0 {
			ui.Text(strings.Join(where, " › ")).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		}
		if len(n.Tags) > 0 || task.Start != nil || task.Due != nil {
			ui.Row().Style(style.Wrap(true), style.Gap(6), style.Align(style.Center)).Children(func() {
				for _, tag := range n.Tags {
					// TODO(mygo 1.0): tagChip no longer takes a context: give the key to the element it makes with .Key
					tagChip(tag, tag, false, 11).PassThrough(true)
				}
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if d := dateRange(task); d != "" {
					col := style.Palette.TextMuted
					if task.Overdue(a.now()) {
						col = style.Palette.Danger
					}
					ui.Text(d).Style(style.FontSize(11), style.TextColor(col), style.NoWrap(true))
				}
			})
		}
	})
}

// priorityColor is a priority's color, one palette on every page.
func priorityColor(p model.Priority) style.Color {
	c := ui.Current()
	return taskPriorityColor(c.Theme(), p)
}

func dateRange(task *model.Task) string {
	switch {
	case task.Start != nil && task.Due != nil:
		return task.Start.Format("1/2") + " – " + task.Due.Format("1/2")
	case task.Due != nil:
		return "截止 " + task.Due.Format("1/2")
	case task.Start != nil:
		return "开始 " + task.Start.Format("1/2")
	}
	return ""
}

// boardColumn sizes a column of the board: a share of the page's width,
// or on a phone a card's width, the columns swiped through.
func boardColumn(col ui.Element) ui.Element {
	if narrowLayout {
		return col.Style(style.Width(264)).Style(style.NoShrink(true))
	}
	return col.Style(style.Grow(1)).Style(style.Basis(0))
}
