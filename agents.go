package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/gitbase"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// AI 动态 is what the AI agents reported on the projects, a list of
// 今天's left column: the user runs many agents and cannot follow each,
// and this is where they are caught up with. It reads the maps' logs
// (model.File.Log, written by internal/mcp) by day and by project: what
// a session did, a decision, a task or a thought written down, a change
// to a map. A click opens the thing; its menu takes it back. With a
// project chosen in the left column it is that project's record alone,
// the whole of it: how the project came to be as it is. What was
// reported since the list was last looked at is counted on its row and
// said on 今天, and marked with a dot here.

// agentItem is an entry of a map's log.
type agentItem struct {
	path string
	e    model.LogEntry
}

// agentRanges are how far back the list looks.
var agentRanges = []struct {
	name string
	days int
}{{"今天", 1}, {"7 天", 7}, {"30 天", 30}}

// agentItems are the entries of every map's log, the newest first:
// gathered again as the tasks are (taskItems), when a map was read anew,
// the folder scanned or the open map changed, and when what took an entry
// back asks for it (agentsRead set to no time), not every second.
func (a *app) agentItems() []agentItem {
	a.taskItems() // looks at every map's file, once a tick
	of := tasksOf{a.memo.maps, a.memo.scans, a.edits, a.path}
	if of == a.tasks.agentsOf && !a.tasks.agentsRead.IsZero() {
		return a.tasks.agents
	}
	a.tasks.agentsRead, a.tasks.agentsOf = a.now(), of
	var items []agentItem
	for _, fi := range a.files {
		f := a.file
		if fi.Path != a.path {
			f = a.indexed(fi.Path)
		}
		if f == nil {
			continue
		}
		for _, e := range f.Log {
			items = append(items, agentItem{fi.Path, e})
		}
	}
	slices.SortStableFunc(items, func(x, y agentItem) int { return y.e.At.Compare(x.e.At) })
	a.tasks.agents = items
	return items
}

// agentsUnseen counts what was reported since the list was last looked
// at, and the projects it was reported on.
func (a *app) agentsUnseen() (entries, projects int) {
	seen := map[string]bool{}
	for _, it := range a.agentItems() {
		if !it.e.At.After(a.cfg.AgentsSeen) {
			break
		}
		entries++
		if !seen[it.path] {
			seen[it.path] = true
			projects++
		}
	}
	return entries, projects
}

// showAgents shows the list, of all projects or of one, and takes what
// is there as seen: what was new stays marked while the list shows.
func (a *app) showAgents(onMap string) {
	if a.tasks.view != tasksAgents {
		a.tasks.agentsSeenWas = a.cfg.AgentsSeen
	}
	a.tasks.view, a.tasks.onMap = tasksAgents, onMap
	a.cfg.AgentsSeen = a.now()
	a.cfg.save()
}

// agentKind is the word for an entry's kind.
func agentKind(kind string) string {
	switch kind {
	case model.LogSession:
		return "会话"
	case model.LogDecision:
		return "决策"
	case model.LogTask:
		return "待办"
	case model.LogIdea:
		return "想法"
	}
	return "修改"
}

// agentDay heads a day of the list.
func agentDay(day, today time.Time) string {
	s := fmt.Sprintf("%d月%d日 %s", day.Month(), day.Day(), weekdays[day.Weekday()])
	switch daysBetween(day, today) {
	case 0:
		return "今天 · " + s
	case 1:
		return "昨天 · " + s
	}
	return s
}

// agentsStep is how many entries the page shows at first, and more at a
// time.
const agentsStep = 150

// agentsOf is what the page's entries are of: a project, or a range.
type agentsOf struct {
	path string
	rng  int
}

// agentsView is the list's page.
func (a *app) agentsView() {
	now := a.now()
	day := today(now)
	one := a.tasks.onMap
	var items []agentItem
	for _, it := range a.agentItems() {
		if one != "" && it.path != one {
			continue
		}
		if one == "" && !it.e.At.After(day.AddDate(0, 0, 1-agentRanges[a.tasks.agentRange].days)) {
			break
		}
		items = append(items, it)
	}
	count := map[string]int{}
	projects := map[string]bool{}
	for _, it := range items {
		count[it.e.Kind]++
		projects[it.path] = true
	}
	ui.Row().Key("agents-top").Style(style.Gap(12), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
		if one == "" {
			var names []string
			for _, r := range agentRanges {
				names = append(names, r.name)
			}
			if r := tabGroup("agents-range", names, a.tasks.agentRange); r != a.tasks.agentRange {
				a.tasks.agentRange = r
			}
			figures(figure{len(projects), "个项目"}, figure{count[model.LogSession], "次会话"}, figure{count[model.LogDecision], "条决策"}, figure{count[model.LogTask], "条待办"})
		} else {
			figures(figure{count[model.LogSession], "次会话"}, figure{count[model.LogDecision], "条决策"}, figure{count[model.LogTask], "条待办"})
		}
		ui.Spacer()
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if len(items) > 0 && textLink("复制成记录", "把这些复制成一段 Markdown").Clicked() {
			a.plat.CopyText(agentsReport(items, day))
			a.tell("已复制，可以粘贴到别处")
		}
	})
	if len(items) == 0 {
		title, sub := "这段时间 AI 没有记下什么", "接上 Claude Code 等 AI 编程工具后，它们做了什么、定了什么、留下什么待办，会按天汇总在这里。"
		if one != "" {
			title = "这个项目还没有 AI 的记录"
		}
		emptyState("agents", "sparkles", title, sub, func() {
			// TODO(mygo 1.0): this handler changes a.mcpOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			textKey("连接 AI 编程工具…", "连接 AI 编程工具", "怎样让 AI 把做了什么记到这里").OnClick(func() {
				a.mcpOpen = true
			})
		})
		return
	}
	// The first agentsStep, and more at a key: a project's whole record,
	// or a month of every project's, was a row each at every frame.
	if of := (agentsOf{one, a.tasks.agentRange}); a.tasks.agentsFor != of {
		a.tasks.agentsFor, a.tasks.agentsShown = of, 0
	}
	all := items
	items = items[:min(len(items), max(a.tasks.agentsShown, agentsStep))]
	defer func() {
		if rest := len(all) - len(items); rest > 0 {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Key("agents-more").Style(style.Padding(12, 0, 4)).Style(style.Align(style.Center), style.Width(style.Fill)).Children(func() {
				// TODO(mygo 1.0): this handler changes a.tasks.agentsShown, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				textKey(fmt.Sprintf("再显示 %d 条", min(rest, agentsStep)), "再显示", "还有 "+fmt.Sprint(rest)+" 条").OnClick(func() {
					a.tasks.agentsShown = len(items) + agentsStep
				})
			})
		}
	}()
	// By day, and in a day by project: a project's name once over what
	// was reported on it.
	for i := 0; i < len(items); {
		d := today(items[i].e.At)
		j := i
		for j < len(items) && today(items[j].e.At).Equal(d) {
			j++
		}
		dayItems := items[i:j]
		i = j
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("day:" + d.Format("2006-01-02")).Style(style.Margin(14, 0, 0)).Style(style.Width(style.Fill)).Children(func() {
			trayHead("head", agentDay(d, day), fmt.Sprint(len(dayItems)), nil)
			var order []string
			by := map[string][]agentItem{}
			for _, it := range dayItems {
				if _, ok := by[it.path]; !ok {
					order = append(order, it.path)
				}
				by[it.path] = append(by[it.path], it)
			}
			for _, path := range order {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Column().Key("of:" + path).Style(style.Width(style.Fill)).Style(style.Margin(0, 0, 8)).Children(func() {
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if one == "" {
						ui.Row().Key("project").Style(style.Height(30), style.Padding(0, 6), style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
							mapDot(a.mapColor(path), 8)
							ui.Text(mapName(path)).Style(style.FontSize(textBody), style.FontWeight(700), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
							ui.Spacer()
							textLink("只看它 ›", "只看 "+mapName(path)+" 的记录").OnClick(func() {
								a.later(func() { a.showAgents(path) })
							})
						})
					}
					listCard("rows").Children(func() {
						for _, it := range by[path] {
							a.agentRow(it, now)
						}
					})
				})
			}
		})
	}
}

// agentRow is an entry: its kind, what it says, and when.
func (a *app) agentRow(it agentItem, now time.Time) {
	c := ui.Current()
	t := c.Theme()
	e := it.e
	row := listCardRow("log:"+e.ID).Style(style.MinHeight(42), style.Align(style.Start), style.Cursor(style.CursorPointer)).Label(agentKind(e.Kind) + " " + e.Text)
	row.OnClick(func() {
		a.later(func() { a.openAgentItem(it) })
	})
	row.ContextMenu(func(m *ui.Menu) { a.agentMenu(m, it) })
	row.Children(func() {
		// Its kind, a small tablet of one width: a decision's in the accent,
		// being what is looked for here.
		bg, ink := blockFill(t), style.Palette.TextMuted
		if e.Kind == model.LogDecision {
			bg, ink = style.Palette.Accent.Alpha(0.1), t.Accent.MixOklab(t.Text, 0.25)
		}
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Box().Key("kind").Style(style.Width(40), style.Height(22)).Style(style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Background(bg), style.NoShrink(true)).Style(style.Margin(2, 0, 0)).PassThrough(true).Children(func() {
			ui.Text(agentKind(e.Kind)).Style(style.FontSize(textCaption), style.TextColor(ink), style.NoWrap(true))
		})
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Style(style.Gap(3), style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0)).Style(style.Padding(3, 0, 0)).PassThrough(true).Children(func() {
			text := ui.Text(library.Mask(e.Text)).Style(style.FontSize(textBody), style.LineHeight(1.45))
			if e.Kind == model.LogSession {
				// TODO(mygo 1.0): .MaxLines is an attribute now: put s.MaxLines(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(…) in the element's Style, given a signal or a function of the state
				text.Style(style.Wrap(true)).Style(style.MaxLines(4))
			} else {
				// TODO(mygo 1.0): .SingleLine is an attribute now: put s.SingleLine(…) in the element's Style, given a signal or a function of the state
				text.Style(style.SingleLine(true))
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if under := a.agentUnder(it); under != "" {
				ui.Text(under).Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.SingleLine(true))
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if e.At.After(a.tasks.agentsSeenWas) && !a.tasks.agentsSeenWas.IsZero() {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Box().Key("new").Style(style.Width(6), style.Height(6)).Style(style.Radius(3), style.Background(style.Palette.Accent), style.NoShrink(true)).Style(style.Margin(9, 0, 0)).Label("新的")
		}
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Text(e.At.Local().Format("15:04")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.FontFeatures("tnum"), style.NoWrap(true), style.NoShrink(true)).Style(style.Margin(5, 0, 0)).PassThrough(true)
		// One key for all that can be done, as the pointer's other key.
		// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		more := ui.Box().Key("more").Style(style.Width(26), style.Height(26)).Style(style.Radius(radiusPill), style.NoShrink(true), style.Cursor(style.CursorPointer), style.Background(style.Palette.
			Text.Alpha(0))).Label("操作 " + e.Text).Tooltip("打开、删去…")

		hoverLook(more)
		dots := style.Palette.TextMuted.Alpha(0.7)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if more.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			more.Style(style.Background(style.Palette.Text.Alpha(0.06)))
			dots = style.Palette.Text
		}
		more.Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 15, iconMore, dots) })
		more.Menu(func(m *ui.Menu) { a.agentMenu(m, it) })
	})
}

// agentUnder is the small line under an entry: of a session, who did it
// and where the code was; of a task, that it is done or gone.
func (a *app) agentUnder(it agentItem) string {
	e := it.e
	switch e.Kind {
	case model.LogSession:
		var parts []string
		if e.Agent != "" {
			parts = append(parts, agentName(e.Agent))
		}
		if e.Branch != "" {
			parts = append(parts, e.Branch)
		}
		if e.Commit != "" {
			parts = append(parts, gitbase.Short(e.Commit))
		}
		if n := len(e.Nodes); n > 0 {
			parts = append(parts, fmt.Sprintf("留下 %d 条待办", n))
		}
		return strings.Join(parts, " · ")
	case model.LogTask:
		if len(e.Nodes) == 0 {
			return ""
		}
		f := a.mapFile(it.path)
		if f == nil {
			return ""
		}
		switch n := f.Node(e.Nodes[0]); {
		case n == nil:
			return "已不在导图里"
		case n.Task != nil && n.Task.Status == model.StatusDone:
			return "已完成"
		case n.Task != nil && n.Task.Status == model.StatusDoing:
			return "进行中"
		}
	}
	return ""
}

// agentName is how an agent is named, of what it called itself.
func agentName(agent string) string {
	switch strings.ToLower(agent) {
	case "claude-code":
		return "Claude Code"
	case "claude-ai", "claude-desktop":
		return "Claude"
	case "cursor", "cursor-vscode":
		return "Cursor"
	}
	return agent
}

// openAgentItem goes to what an entry is of: the clip, the node, the map.
func (a *app) openAgentItem(it agentItem) {
	e := it.e
	if e.Clip != "" && a.lib.Find(e.Clip) != nil {
		a.showClip(e.Clip)
		return
	}
	if f := a.mapFile(it.path); f != nil && len(e.Nodes) > 0 {
		if d := f.SheetOf(e.Nodes[0]); d != nil {
			a.goToNode(it.path, d.ID, e.Nodes[0])
			return
		}
	}
	_ = a.open(it.path)
}

// agentMenu is the menu of an entry.
func (a *app) agentMenu(m *ui.Menu, it agentItem) {
	e := it.e
	if m.Item("打开").Chosen() {
		a.later(func() { a.openAgentItem(it) })
	}
	if m.Item("打开导图").Chosen() {
		a.later(func() { _ = a.open(it.path) })
	}
	if e.Kind == model.LogEdit && m.Item("看历史版本…").Chosen() {
		a.later(func() {
			if a.open(it.path) == nil {
				a.openHistory()
			}
		})
	}
	m.Separator()
	word := "从记录里删去"
	switch e.Kind {
	case model.LogTask:
		word = "删去这条待办"
	case model.LogDecision:
		word = "删除这条决策"
	case model.LogIdea:
		word = "删除这条想法"
	}
	if m.Item(word).Chosen() {
		a.later(func() { a.takeBack(it) })
	}
}

// takeBack undoes what an entry reported: a task written down is taken
// off the map, a decision or a thought out of the library and off the
// node linked to it; a session or a change only leaves the record (the
// map's versions take a change back). All of it can be put back at once.
func (a *app) takeBack(it agentItem) {
	e := it.e
	type removed struct {
		node   *model.Node
		parent string
		index  int
	}
	var nodes []removed
	var unlinked []string
	link := "clip:" + e.Clip
	err := a.editMapAt(it.path, "撤销 AI 记下的："+e.Text, func(f *model.File) error {
		f.DropLog(e.ID)
		switch e.Kind {
		case model.LogTask:
			for _, id := range e.Nodes {
				d := f.SheetOf(id)
				if d == nil {
					continue
				}
				n, p := d.Find(id)
				if p == nil {
					continue
				}
				i := slices.Index(p.Children, n)
				p.Children = slices.Delete(p.Children, i, i+1)
				nodes = append(nodes, removed{n, p.ID, i})
			}
		case model.LogDecision, model.LogIdea:
			f.Walk(func(n *model.Node) {
				if i := slices.Index(n.Links, link); i >= 0 {
					n.Links = slices.Delete(n.Links, i, i+1)
					if len(n.Links) == 0 {
						n.Links = nil
					}
					unlinked = append(unlinked, n.ID)
				}
			})
		}
		return nil
	})
	if err != nil {
		a.tell("没有删去：" + err.Error())
		return
	}
	// Its clip goes as any clip deleted does, and comes back into the
	// library as it is then (deleteClipUndoably): put back into the one it
	// was taken from, it was lost when that one had been read again since.
	var taken *library.Taken
	if e.Clip != "" && a.lib.Find(e.Clip) != nil {
		a.closeVideos(e.Clip)
		if taken, err = a.lib.Trash(e.Clip, a.now()); err == nil {
			a.noteLibraryWrite()
			a.clipGone(e.Clip)
			if a.libSel == e.Clip {
				a.libSel = ""
			}
			a.emptyTrashLater()
		}
	}
	a.tasks.agentsRead = time.Time{}
	said := "已从记录里删去"
	switch e.Kind {
	case model.LogTask:
		said = "已删去这条待办"
	case model.LogDecision, model.LogIdea:
		said = "已删除"
	}
	a.tellUndo(said, func() {
		if taken != nil && a.lib.PutBack(taken) == nil {
			a.noteLibraryWrite()
		}
		_ = a.editMapAt(it.path, "放回 AI 记下的："+e.Text, func(f *model.File) error {
			f.Log = append(f.Log, e)
			slices.SortStableFunc(f.Log, func(x, y model.LogEntry) int { return x.At.Compare(y.At) })
			for _, r := range slices.Backward(nodes) {
				if p := f.Node(r.parent); p != nil {
					p.Children = slices.Insert(p.Children, min(r.index, len(p.Children)), r.node)
				}
			}
			for _, id := range unlinked {
				if n := f.Node(id); n != nil && !slices.Contains(n.Links, link) {
					n.Links = append(n.Links, link)
				}
			}
			return nil
		})
		a.tasks.agentsRead = time.Time{}
	})
}

// agentsReport is the entries as Markdown, to paste elsewhere.
func agentsReport(items []agentItem, today time.Time) string {
	var b strings.Builder
	day, path := time.Time{}, ""
	for _, it := range items {
		if d := today.AddDate(0, 0, -daysBetween(it.e.At, today)); !d.Equal(day) {
			day, path = d, ""
			fmt.Fprintf(&b, "\n## %d月%d日 %s\n", d.Month(), d.Day(), weekdays[d.Weekday()])
		}
		if it.path != path {
			path = it.path
			fmt.Fprintf(&b, "\n### %s\n\n", mapName(path))
		}
		fmt.Fprintf(&b, "- %s **%s** %s\n", it.e.At.Local().Format("15:04"), agentKind(it.e.Kind), strings.ReplaceAll(library.Mask(it.e.Text), "\n", " "))
	}
	return strings.TrimSpace(b.String()) + "\n"
}

// agentsLine says, on 今天, that the agents reported something since the
// list was last looked at, with the way to it.
func (a *app) agentsLine() {
	n, projects := a.agentsUnseen()
	if n == 0 {
		return
	}

	// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.07)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
	row := ui.Row().Key("agents-line").Style(style.MinHeight(36), style.Padding(6, 10), style.Gap(8), style.Radius(radiusRow), style.Align(style.Center), style.Width(style.Fill), style.Cursor(style.CursorPointer), style.Background(style.Palette.
		Accent.Alpha(0.07))).Label("AI 动态").Transition(rowMotion)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	row.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.11))))
	row.OnClick(func() {
		a.later(func() { a.showAgents("") })
	})
	row.Children(func() {
		glyph(iconSparkle, 14, style.Palette.Accent).PassThrough(true)
		ui.Textf("AI 新记了 %d 条，在 %d 个项目里", n, projects).Style(style.FontSize(textBody), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.SingleLine(true)).PassThrough(true)
		ui.Text("去看 ›").Style(style.FontSize(textSmall), style.TextColor(style.Palette.Accent), style.NoWrap(true)).PassThrough(true)
	})
}
