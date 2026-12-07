package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Tabs of the panel.
const (
	tabNode = iota
	tabStyle
	tabMarkers
	tabCanvas
	tabPresent
)

// panelMin is the narrowest the panel is dragged to.
const panelMin = 260

// panel is the right side: the selected node's details, or the shown
// canvas's style.
func (a *app) panel() {
	// The topic's page. The AI is not here: it floats over the window
	// (aiFloat), and takes no room from any page.
	col := ui.Column().Style(style.Height(style.Fill), style.Background(style.Palette.Background)).ObserveInput(a.stepEnds)
	if narrowLayout {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .MinHeight is an attribute now: put s.MinHeight(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Basis is an attribute now: put s.Basis(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
		col.Style(style.Grow(1)).Style(style.Basis(0)).Style(style.MinHeight(0)).Style(style.Width(style.Fill)) // the page's, over it (phone.go)
	} else {
		// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
		col.Style(style.Width(a.panelWidth))
	}
	col.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.mode == viewDiagram && a.doc != nil && a.diaOf(a.dia.node) != nil {
			// A diagram's column: where what is chosen in it comes from.
			ui.Row().Key("panel-head").Style(style.Height(20), style.NoShrink(true)).DragWindow()
			ui.ScrollView().Key("panel-diagram").Style(style.Grow(1)).Children(func() { a.diaPanel() })
			return
		}
		a.inspector()
	})
}

// inspector is the panel's tabs: the node, its style and markers, the
// canvas, the presentation.
func (a *app) inspector() {
	c := ui.Current()
	t := c.Theme()
	func() {
		// The inspector's tabs sit in the title bar's band, which drags the
		// window, with a hairline under them.
		head := ui.Row().Key("panel-head").Style(style.Height(toolbarHeight), style.Padding(0, 12), style.Align(style.Center), style.NoShrink(true)).DragWindow()
		if a.panelTab == tabNode || a.doc == nil {
			// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
			head.Style(style.Height(20)) // a strip to drag the window by, over the topic's page
		} else {
			// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
			head.Style(style.BorderWidth(0, 0, 1, 0)).Style(style.BorderColor(hairline(t)))
		}
		head.Children(func() {
			// One page, the topic's: its style and markers open from the bar
			// over the canvas, the canvas's and the talk's from its corner,
			// each with the way back.
			if a.panelTab == tabNode || a.doc == nil {
				return // the topic's page needs no heading: its title is one
			}
			back := ui.Row().Key("panel-back").Style(style.Height(28), style.Padding(0, 8, 0, 4), style.Gap(4), style.Radius(6), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label("返回主题")
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			back.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
			// TODO(mygo 1.0): this handler changes a.panelTab, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			back.OnClick(func() {
				a.panelTab = tabNode
			})
			back.Children(func() {
				glyph(iconBack, 14, style.Palette.TextMuted)
				ui.Text("主题").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
			})
			ui.Text([]string{"主题", "样式", "标记", "画布", "演说"}[a.panelTab]).Style(style.FontSize(textBody), style.FontWeight(700), style.Margin(0, 0, 0, 6))
		})
		ui.ScrollView().Key(fmt.Sprint("panel", a.panelTab)).Style(style.Grow(1)).Children(func() {
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch {
			case a.doc != nil && a.panelTab == tabNode && len(a.multi) > 0:
				a.multiPanel()
			case a.doc != nil && a.panelTab == tabNode && a.lensOver():
				a.lensPanel() // a lens on and nothing chosen: what the lens shows
			case a.doc == nil || a.panelTab == tabNode:
				a.nodePanel()
			case a.panelTab == tabStyle:
				a.nodeStylePanel()
			case a.panelTab == tabMarkers:
				a.markerPanel()
			case a.panelTab == tabPresent:
				a.presentPanel()
			default:
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Column().Style(style.Padding(16, 16, 0)).Style(style.Gap(12)).Children(func() {
					a.mapAnalysisSection()
					a.mapMaterialSection()
					a.mapDiasSection()
					a.tagList() // the map's tags, which filter its nodes
				})
				a.canvasPanel()
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Column().Style(style.Padding(0, 16, 16)).Style(style.Gap(12)).Children(func() {
					ui.Divider()
					a.projectSection()
				})
			}
		})
	}()
}

// nodePanel shows and edits the selected node: its title, note, tags and
// task.
func (a *app) nodePanel() {
	c := ui.Current()
	func() {
		n, _ := a.selectedNode()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if n == nil {
			ui.Column().Style(style.Padding(20)).Children(func() {
				ui.Text("选择一个主题查看详情").Style(style.TextColor(style.Palette.TextMuted))
			})
			return
		}
		ui.Column().Key(n.ID).Style(style.Padding(16), style.Gap(14)).Children(func() {
			a.breadcrumbs(n)

			title := n.Title
			in := inlineInput(&title, textHeadline, true, "无标题", "标题").Style(style.Margin(0, -6))
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				a.mutate("title:"+n.ID, func() { n.Title = title })
			}
			a.fieldTitleTags(in, "panel:"+n.ID, n, title, true)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if fact := a.lensFact(n.ID); fact != "" { // what the lens on the canvas tells of it
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Text(fact).Key("lens-fact").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted)).Style(style.Margin(-8, 0, 0))
			}
			if in.Focused() {
				a.titleTagOffer(in, "panel:"+n.ID, title, func(part, tag string) { a.takeFieldTag(n, part, tag) })
			}

			// Only what the topic has shows: its task's rows, its tags, its
			// note, what it links to. The rest is a row of quiet buttons
			// that add it, so that a plain topic has a plain page.
			shown := func(kind string, has bool) bool { return has || a.panelShow[n.ID+":"+kind] }
			show := func(kind string) {
				if a.panelShow == nil || len(a.panelShow) > 64 {
					a.panelShow = map[string]bool{}
				}
				a.panelShow[n.ID+":"+kind] = true
			}
			tags := shown("tags", len(n.Tags) > 0)
			links := shown("links", len(n.Links) > 0 || len(a.backlinks(n.ID)) > 0)
			image := shown("image", n.Image != nil)
			files := shown("files", len(n.Files) > 0)

			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if n.Task != nil || tags {
				ui.Column().Key("props").Style(style.Gap(8), style.Width(style.Fill)).Children(func() {
					if n.Task != nil {
						a.taskEditor(n)
					}
					if tags {
						propRow("标签", func() {
							if a.panelShow[n.ID+":tags"] {
								a.tagPicker(n) // all the map's tags, and a new one
								return
							}
							// Its own tags, a click taking one off, and a way to the rest.
							for _, tag := range n.Tags {
								// TODO(mygo 1.0): tagChip no longer takes a context: give the key to the element it makes with .Key
								tagChip(tag, tag, true, 12).Label("标签 " + tag).OnClick(func() {
									a.toggleTag(n, tag)
								})
							}
							addButton("＋", "加标签").Label("＋ 标签").OnClick(func() {
								show("tags")
							})
						})
					}
				})
			}

			// The note shows as it is written: Markdown typed formats as it
			// goes.
			section(iconPencil, "备注", func() { a.notePictureButton("panel", n) }, func() {
				a.noteEditor("panel", n, textBody, "实现要点、决策、注意事项…（# 标题、- 列表、**粗体** 输入即显示）").
					Style(style.Width(style.Fill), style.MinHeight(72), style.MaxHeight(420))
			})

			clips, nodes := a.relatedOfCached(n)
			if a.relatedWait > 0 { // looked for again once the writing rests
				// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
				c.After(a.relatedWait)
			}
			rels := slices.ContainsFunc(a.doc.Relations, func(r model.Relation) bool { return r.From == n.ID || r.To == n.ID })
			if links || image || files || len(clips)+len(nodes) > 0 || n.Summary != nil || n.Boundary != nil || rels {
				section(iconLink, "链接、附件与资料", nil, func() {
					if links {
						a.linksSection(n)
					}
					if image {
						a.imageSection(n)
					}
					if files {
						a.filesSection(n)
					}
					a.nodeRelatedSection(n)
					a.annotationsSection(n)
				})
			}

			// What can be added, each a quiet button, gone once it is there.
			ui.Row().Key("panel-add").Style(style.Wrap(true), style.GapY(2), style.Margin(0, -8), style.Align(style.Center)).Children(func() {
				add := func(text, tip, kind string) {
					addButton(text, tip).OnClick(func() {
						show(kind)
					})
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if n.Task == nil && addButton("＋ 任务", "设为任务：安排状态、日期和优先级，出现在看板和任务里").Label("作为任务").Clicked() {
					a.later(func() { a.toggleTask(n) })
				}
				if !tags {
					add("＋ 标签", "给这个主题打标签", "tags")
				}
				if !links {
					add("＋ 链接", "链接到网址、文件、其他主题、资料或 AI 技能", "links")
				}
				imageTip, filesTip := "给主题配一张图片（也可以选中后 ⌘V 粘贴）", "把文件附在主题上（也可以拖到主题上）"
				if onPhone { // no keyboard nor pointer to drop with
					imageTip, filesTip = "给主题配一张图片", "把文件附在主题上"
				}
				if !image {
					add("＋ 图片", imageTip, "image")
				}
				if !files {
					add("＋ 附件", filesTip, "files")
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if diaWorth(n) && a.diaOf(n.ID) == nil && a.diaBusy != n.ID &&
					addButton("＋ 图解", "让 AI 把这一支画成流程、状态、判定表和名词，帮你看懂、记住").Clicked() {
					a.later(func() { a.drawDia(n.ID, "") })
				}
				if n.Task != nil && n.Task.Start == nil && !a.panelShow[n.ID+":plan"] {
					add("＋ 开始日期", "这个任务从哪天开始：时间线上显示成一段", "plan")
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if n.Task != nil && addButton("不再作为任务", "去掉它的状态、日期和优先级，留下主题").Clicked() {
					a.later(func() { a.toggleTask(n) })
				}
			})

			a.nodeFigures(n)
			a.diaSection(n)
		})
	}()
}

func cleanTags(tags []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(tag), "#"))
		if tag != "" && !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	return out
}

// breadcrumbs shows the titles above the node, each selecting its node.
func (a *app) breadcrumbs(n *model.Node) {
	path := a.doc.Path(n.ID)
	if len(path) < 2 {
		return
	}

	ui.Row().Style(style.Wrap(true), style.Gap(4)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, p := range path[:len(path)-1] {
			if i > 0 {
				ui.Text("›").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			}
			ui.Link(p.Title, "").Style(style.FontSize(12)).OnClick(func() {
				a.selectNode(p.ID)
			})
		}
	})
}

// taskEditor is the node's rows of a task: its state, its dates and its
// priority; a node not a task has a button to make it one.
func (a *app) taskEditor(n *model.Node) {
	if n.Task == nil {
		return
	}
	task := n.Task
	status := 0
	for i, s := range model.Statuses {
		if s == task.Status {
			status = i
		}
	}
	names := make([]string, len(model.Statuses))
	for i, st := range model.Statuses {
		names[i] = st.Label()
	}
	propRow("状态", func() {
		if st := segmented("task-status", "状态", names, status); st != status {
			a.setStatus(n, model.Statuses[st])
		}
	})
	propRow("优先级", func() {
		labels := make([]string, len(model.Priorities))
		prio := 0
		for i, p := range model.Priorities {
			labels[i] = p.Label()
			if p == task.Priority {
				prio = i
			}
		}
		if p := segmented("task-prio", "优先级", labels, prio); p != prio {
			a.mutate("", func() { task.Priority = model.Priorities[p] })
		}
	})
	a.dateProp("截止", "截止日期", task.Due, a.now(), func(d *time.Time) { a.mutate("", func() { task.Due = d }) })
	if task.Start != nil || a.panelShow[n.ID+":plan"] {
		a.dateProp("开始", "开始日期", task.Start, a.now(), func(d *time.Time) { a.mutate("", func() { task.Start = d }) })
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if task.Overdue(a.now()) {
		propRow("", func() { ui.Text("已逾期").Style(style.FontSize(textSmall), style.TextColor(style.Palette.Danger)) })
	}
}

func today(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, now.Location())
}

// nodeFigures tells what is below a node in figures, as a page's head, and
// in words for what reads the page aloud: counted once (it was walked
// twice a frame, once for each).
func (a *app) nodeFigures(n *model.Node) {
	var nodes, tasks, done int
	var walk func(*model.Node)
	walk = func(n *model.Node) {
		for _, ch := range n.Children {
			nodes++
			if ch.Task.Counted() {
				tasks++
				if ch.Task.Status == model.StatusDone {
					done++
				}
			}
			walk(ch)
		}
	}
	walk(n)
	fs := []figure{{nodes, "个下级主题"}}
	words := fmt.Sprintf("下级主题 %d 个", nodes)
	if tasks > 0 {
		fs = append(fs, figure{tasks - done, "件要做"}, figure{done, "件做完"})
		words += fmt.Sprintf(" · 任务 %d/%d 完成", done, tasks)
	}
	figures(fs...).Label(words)
}
