package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// nodeBarWidth is the width of the bar by the node selected: its five
// keys, and a sixth for a topic that has, or may have, a 图解.
func (a *app) nodeBarWidth(n *model.Node) float32 {
	w := float32(5*30 + 2*4 + 9)
	if a.diaOf(n.ID) != nil || diaWorth(n) {
		w += 30
	}
	return w
}

// nodeBar is the small bar of the node selected, over the canvas's top:
// a child, its style and markers, a task, and the rest of its
// menu. It is not there while the node is edited, or with many
// selected.
func (a *app) nodeBar(r layout.Result, depth int) {
	c := ui.Current()
	n, _ := a.selectedNode()
	if n == nil || a.editing != "" || len(a.multi) > 0 {
		return
	}
	wide := a.nodeBarWidth(n)
	if _, ok := r.Boxes[n.ID]; !ok || a.vp.W < wide+2*190 {
		return // not shown, or no room beside the corners' buttons
	}
	t := c.Theme()
	// At the top of the canvas, in the middle: by the node it would hide
	// the nodes around it, which are clicked as often.
	x, y := (a.vp.W-wide)/2, float32(12)
	// TODO(mygo 1.0): .Left(x) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := lifted(ui.Row().Key("node-bar").Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Height(38), s.Padding(0, 5), s.Gap(0), s.Align(s.Center), s.Radius(radiusPill), s.Background(cardColor(t))), t).Label("主题操作")
	bar.Children(func() {
		// One button to add: a topic under this one, the usual; a sibling is
		// Return's, and in the menu at the bar's end.
		iconButton(iconPlus, "加子主题", "加子主题（Tab）；加同级主题按回车", 30, true).OnClick(func() {
			a.later(a.addChild)
		})
		ui.Box().Style(s.Width(1), s.Height(16)).Style(s.Margin(0, 3), s.Background(hairline(t)))
		col := a.branchColor(n.ID)
		style := ui.Box().Key("样式").Style(s.Width(30), s.Height(30)).Style(s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Label("样式").Tooltip("颜色、形状和文字")
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		style.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
		style.OnClick(func() {
			a.later(func() { a.panelOn(tabStyle) })
		})
		style.Children(func() {
			// TODO(mygo 1.0): .Background(col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(14), s.Height(14)).Style(s.Radius(7), s.Background(col)).PassThrough(true)
		})
		iconButton(iconTag, "标记", "旗标、优先级、进度等标记", 30, true).OnClick(func() {
			a.later(func() { a.panelOn(tabMarkers) })
		})
		task := "设为任务"
		if n.Task != nil {
			task = "取消任务"
		}
		tb := iconButton(iconCheck, task, task, 30, true)
		if n.Task != nil {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			tb.Style(s.Background(s.Palette.Accent.Alpha(0.12)))
		}
		tb.OnClick(func() {
			a.later(func() { a.toggleTask(n) })
		})
		// Its 图解: drawn when there is none yet, opened when there is.
		if f := a.diaOf(n.ID); f != nil {
			db := iconButton(iconDiagram, "看图解", "看这一支的图解：流程、状态、判定表、名词", 30, true)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			db.Style(s.Background(s.Palette.Accent.Alpha(0.12)))
			db.OnClick(func() {
				a.later(func() { a.openDia(n.ID, "") })
			})
		} else if diaWorth(n) {
			busy := a.diaBusy == n.ID
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if iconButton(iconDiagram, "画成图解", "让 AI 把这一支画成流程、状态、判定表和名词，帮你看懂、记住", 30, !busy).Clicked() && !busy {
				a.later(func() { a.drawDia(n.ID, "") })
			}
		}
		iconButton(iconMore, "更多操作", "概要、关联线、复制…", 30, true).Menu(func(m *ui.Menu) {
			a.nodeMenu(m, n, depth)
		})
	})
}
