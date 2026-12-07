package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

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
func (a *app) panel(c *ui.Context) {
	t := c.Theme()
	// The topic's page. The AI is not here: it floats over the window
	// (aiFloat), and takes no room from any page.
	col := ui.Column(c).FillHeight().Background(t.Background).ObserveInput(a.stepEnds)
	if narrowLayout {
		col.Grow(1).Basis(0).MinHeight(0).FillWidth() // the page's, over it (phone.go)
	} else {
		col.Width(a.panelWidth)
	}
	col.Children(func() {
		if a.mode == viewDiagram && a.doc != nil && a.diaOf(a.dia.node) != nil {
			// A diagram's column: where what is chosen in it comes from.
			ui.Row(c.Key("panel-head")).Height(20).Shrink(0).DragWindow()
			ui.Scroll(c.Key("panel-diagram")).Grow(1).Children(func() { a.diaPanel(c) })
			return
		}
		a.inspector(c)
	})
}

// inspector is the panel's tabs: the node, its style and markers, the
// canvas, the presentation.
func (a *app) inspector(c *ui.Context) {
	t := c.Theme()
	func() {
		// The inspector's tabs sit in the title bar's band, which drags the
		// window, with a hairline under them.
		head := ui.Row(c.Key("panel-head")).Height(toolbarHeight).Padding(0, 12).AlignItems(ui.Center).Shrink(0).DragWindow()
		if a.panelTab == tabNode || a.doc == nil {
			head.Height(20) // a strip to drag the window by, over the topic's page
		} else {
			head.BorderWidth(0, 0, 1, 0).BorderColor(hairline(t))
		}
		head.Children(func() {
			// One page, the topic's: its style and markers open from the bar
			// over the canvas, the canvas's and the talk's from its corner,
			// each with the way back.
			if a.panelTab == tabNode || a.doc == nil {
				return // the topic's page needs no heading: its title is one
			}
			back := ui.Row(c.Key("panel-back")).Height(28).Padding(0, 8, 0, 4).Gap(4).Radius(6).AlignItems(ui.Center).
				Cursor(ui.CursorPointer).Label("返回主题")
			if back.Hovered() {
				back.Background(t.SurfaceHover)
			}
			if back.Clicked() {
				a.panelTab = tabNode
			}
			back.Children(func() {
				glyph(c, iconBack, 14, t.TextMuted)
				ui.Text(c, "主题").FontSize(textSmall).TextColor(t.TextMuted).PassThrough()
			})
			ui.Text(c, []string{"主题", "样式", "标记", "画布", "演说"}[a.panelTab]).FontSize(textBody).FontWeight(700).Margin(0, 0, 0, 6)
		})
		ui.Scroll(c.Key(fmt.Sprint("panel", a.panelTab))).Grow(1).Children(func() {
			switch {
			case a.doc != nil && a.panelTab == tabNode && len(a.multi) > 0:
				a.multiPanel(c)
			case a.doc != nil && a.panelTab == tabNode && a.lensOver():
				a.lensPanel(c) // a lens on and nothing chosen: what the lens shows
			case a.doc == nil || a.panelTab == tabNode:
				a.nodePanel(c)
			case a.panelTab == tabStyle:
				a.nodeStylePanel(c)
			case a.panelTab == tabMarkers:
				a.markerPanel(c)
			case a.panelTab == tabPresent:
				a.presentPanel(c)
			default:
				ui.Column(c).Padding(16, 16, 0).Gap(12).Children(func() {
					a.mapAnalysisSection(c)
					a.mapMaterialSection(c)
					a.mapDiasSection(c)
					a.tagList(c) // the map's tags, which filter its nodes
				})
				a.canvasPanel(c)
				ui.Column(c).Padding(0, 16, 16).Gap(12).Children(func() {
					ui.Divider(c)
					a.projectSection(c)
				})
			}
		})
	}()
}

// nodePanel shows and edits the selected node: its title, note, tags and
// task.
func (a *app) nodePanel(c *ui.Context) {
	t := c.Theme()
	func() {
		n, _ := a.selectedNode()
		if n == nil {
			ui.Column(c).Padding(20).Children(func() {
				ui.Text(c, "选择一个主题查看详情").TextColor(t.TextMuted)
			})
			return
		}
		ui.Column(c.Key(n.ID)).Padding(16).Gap(14).Children(func() {
			a.breadcrumbs(c, n)

			title := n.Title
			in := inlineInput(c, &title, textHeadline, true, "无标题", "标题").Margin(0, -6)
			if in.Changed() {
				a.mutate("title:"+n.ID, func() { n.Title = title })
			}
			a.fieldTitleTags(in, "panel:"+n.ID, n, title, true)
			if fact := a.lensFact(n.ID); fact != "" { // what the lens on the canvas tells of it
				ui.Text(c.Key("lens-fact"), fact).FontSize(textCaption).TextColor(t.TextMuted).Margin(-8, 0, 0)
			}
			if in.Focused() {
				a.titleTagOffer(c, in, "panel:"+n.ID, title, func(part, tag string) { a.takeFieldTag(n, part, tag) })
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

			if n.Task != nil || tags {
				ui.Column(c.Key("props")).Gap(8).FillWidth().Children(func() {
					if n.Task != nil {
						a.taskEditor(c, n)
					}
					if tags {
						propRow(c, "标签", func() {
							if a.panelShow[n.ID+":tags"] {
								a.tagPicker(c, n) // all the map's tags, and a new one
								return
							}
							// Its own tags, a click taking one off, and a way to the rest.
							for _, tag := range n.Tags {
								if tagChip(c.Key("own:"+tag), tag, tag, true, 12).Label("标签 " + tag).Clicked() {
									a.toggleTag(n, tag)
								}
							}
							if addButton(c, "＋", "加标签").Label("＋ 标签").Clicked() {
								show("tags")
							}
						})
					}
				})
			}

			// The note shows as it is written: Markdown typed formats as it
			// goes.
			section(c, iconPencil, "备注", func() { a.notePictureButton(c, "panel", n) }, func() {
				a.noteEditor(c, "panel", n, textBody, "实现要点、决策、注意事项…（# 标题、- 列表、**粗体** 输入即显示）").
					FillWidth().MinHeight(72).MaxHeight(420)
			})

			clips, nodes := a.relatedOfCached(n)
			if a.relatedWait > 0 { // looked for again once the writing rests
				c.After(a.relatedWait)
			}
			rels := slices.ContainsFunc(a.doc.Relations, func(r model.Relation) bool { return r.From == n.ID || r.To == n.ID })
			if links || image || files || len(clips)+len(nodes) > 0 || n.Summary != nil || n.Boundary != nil || rels {
				section(c, iconLink, "链接、附件与资料", nil, func() {
					if links {
						a.linksSection(c, n)
					}
					if image {
						a.imageSection(c, n)
					}
					if files {
						a.filesSection(c, n)
					}
					a.nodeRelatedSection(c, n)
					a.annotationsSection(c, n)
				})
			}

			// What can be added, each a quiet button, gone once it is there.
			ui.Row(c.Key("panel-add")).Wrap().GapY(2).Margin(0, -8).AlignItems(ui.Center).Children(func() {
				add := func(text, tip, kind string) {
					if addButton(c, text, tip).Clicked() {
						show(kind)
					}
				}
				if n.Task == nil && addButton(c, "＋ 任务", "设为任务：安排状态、日期和优先级，出现在看板和任务里").Label("作为任务").Clicked() {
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
				if diaWorth(n) && a.diaOf(n.ID) == nil && a.diaBusy != n.ID &&
					addButton(c, "＋ 图解", "让 AI 把这一支画成流程、状态、判定表和名词，帮你看懂、记住").Clicked() {
					a.later(func() { a.drawDia(n.ID, "") })
				}
				if n.Task != nil && n.Task.Start == nil && !a.panelShow[n.ID+":plan"] {
					add("＋ 开始日期", "这个任务从哪天开始：时间线上显示成一段", "plan")
				}
				if n.Task != nil && addButton(c, "不再作为任务", "去掉它的状态、日期和优先级，留下主题").Clicked() {
					a.later(func() { a.toggleTask(n) })
				}
			})

			a.nodeFigures(c, n)
			a.diaSection(c, n)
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
func (a *app) breadcrumbs(c *ui.Context, n *model.Node) {
	path := a.doc.Path(n.ID)
	if len(path) < 2 {
		return
	}
	t := c.Theme()
	ui.Row(c).Wrap().Gap(4).Children(func() {
		for i, p := range path[:len(path)-1] {
			if i > 0 {
				ui.Text(c, "›").FontSize(12).TextColor(t.TextMuted)
			}
			if ui.Link(c, p.Title, "").FontSize(12).Clicked() {
				a.selectNode(p.ID)
			}
		}
	})
}

// taskEditor is the node's rows of a task: its state, its dates and its
// priority; a node not a task has a button to make it one.
func (a *app) taskEditor(c *ui.Context, n *model.Node) {
	t := c.Theme()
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
	propRow(c, "状态", func() {
		if st := segmented(c, "task-status", "状态", names, status); st != status {
			a.setStatus(n, model.Statuses[st])
		}
	})
	propRow(c, "优先级", func() {
		labels := make([]string, len(model.Priorities))
		prio := 0
		for i, p := range model.Priorities {
			labels[i] = p.Label()
			if p == task.Priority {
				prio = i
			}
		}
		if p := segmented(c, "task-prio", "优先级", labels, prio); p != prio {
			a.mutate("", func() { task.Priority = model.Priorities[p] })
		}
	})
	a.dateProp(c, "截止", "截止日期", task.Due, a.now(), func(d *time.Time) { a.mutate("", func() { task.Due = d }) })
	if task.Start != nil || a.panelShow[n.ID+":plan"] {
		a.dateProp(c, "开始", "开始日期", task.Start, a.now(), func(d *time.Time) { a.mutate("", func() { task.Start = d }) })
	}
	if task.Overdue(a.now()) {
		propRow(c, "", func() { ui.Text(c, "已逾期").FontSize(textSmall).TextColor(t.Danger) })
	}
}

func today(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, now.Location())
}

// nodeFigures tells what is below a node in figures, as a page's head, and
// in words for what reads the page aloud: counted once (it was walked
// twice a frame, once for each).
func (a *app) nodeFigures(c *ui.Context, n *model.Node) {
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
	figures(c, fs...).Label(words)
}
