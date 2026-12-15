package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/layout"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// nodeView draws one node at its box.
func (a *app) nodeView(n *model.Node, depth int, box layout.Rect, accent style.Color) {
	c := ui.Current()
	t := themeNow(c)
	cam := a.cam()
	z := cam.Zoom
	p := a.parts(n)
	// Under a lens with nothing chosen (lensOver) the middle, which is
	// what is chosen then, shows no ring: nothing is.
	selected := a.isSelected(n.ID) && !(depth == 0 && a.lensQuiet)
	editing := n.ID == a.editing

	o := a.origin // the camera's place, or the corner of the layer the camera moves (canvasLive)
	el := ui.Row().Style(style.Position(style.Absolute), style.Left(o[0]+box.X*z), style.Top(o[1]+box.Y*z), style.Padding(0, nodePadX*z), style.Gap(nodeGap*z), style.Align(style.Center), style.Radius(8*z)).Style(style.Width(box.W*z), style.Height(box.H*z))

	if sc := a.layerS; sc != 0 { // a pinch: as drawn when it began, scaled to the camera now (pinchLayer)
		x, y := cam.X+box.X*z, cam.Y+box.Y*z
		el.Style(style.Pose(style.Transform{X: a.layerO[0] + (sc-1)*x, Y: a.layerO[1] + (sc-1)*y, Scale: sc, OriginX: style.Frac(0), OriginY: style.Frac(0)})) // 1.0: a pose has its own origin, the middle unless set
	} else if a.layered {
		id, shift := n.ID, a.boxShift(n.ID, box)
		el.Style(style.Pose(func() style.Transform {
			t, s := floatPose(id), shift()
			t.X, t.Y = t.X+s.X, t.Y+s.Y
			return t
		}))
	} else {
		id := n.ID
		el.Style(style.Pose(func() style.Transform { return livePose(id) }))
	}
	iw, ih := thumbSize(n.Image)
	if iw > 0 { // the title's row goes below the picture
		el.Style(style.Padding((nodePadY+ih+thumbGap)*z, nodePadX*z, nodePadY*z))
	}
	// As XMind draws them: a dark central topic, main topics filled with
	// their branch's color, and subtopics tinted with it; then the node's
	// own style.
	st := styleOf(n)
	var fill style.Color
	filled := false // with a fill whose text color differs from the canvas's
	// The central topic in the ink; the main topics on a pastel of their
	// branch's color, written in the ink; those below on a faint tint.
	switch depth {
	case 0:
		fill, filled = lookOf(a.doc.Style).root(t), true
		el.Style(style.Radius(12 * z))
	case 1:
		tint := float32(0.26)
		if t.Dark {
			tint = 0.34
		}
		fill = accent.Alpha(tint)
		el.Style(style.Radius(10 * z))
	default:
		tint := float32(0.09)
		if t.Dark {
			tint = 0.16
		}
		fill = accent.Alpha(tint)
		el.Style(style.Radius(8 * z))
	}
	// A summary's topic: a pill outlined in its branch's color, its text
	// in it too, lightly tinted, unlike the topics it sums up.
	summary := a.summaryTopics[n.ID] && st.Fill == "" && st.Shape == "" && st.Border == ""
	if summary {
		fill, filled = accent.Alpha(0.07), false
		el.Style(style.Radius(999)).Style(style.BorderWidth(1.5*z), style.BorderColor(accent))
	}
	if st.Fill != "" {
		fill, filled = style.Hex(st.Fill), true
	}
	switch st.Shape {
	case model.ShapeRect:
		el.Style(style.Radius(2 * z))
	case model.ShapeRounded:
		el.Style(style.Radius(8 * z))
	case model.ShapePill:
		el.Style(style.Radius(999))
	case model.ShapeUnderline, model.ShapeNone:
		el.Style(style.Radius(0))
		if st.Fill == "" {
			fill, filled = style.Color{}, false
		}
		if st.Shape == model.ShapeUnderline {
			el.Style(style.BorderWidth(0, 0, 2*z, 0)).Style(style.BorderColor(accent))
		}
	}
	el.Style(style.Background(fill))
	onFill := style.Palette.Text
	if filled {
		onFill = textOn(fill)
	}
	if summary {
		onFill = accent.MixOklab(t.Text, 0.4) // toward the text, to read on the canvas
	}
	if st.Color != "" {
		onFill = style.Hex(st.Color)
	}
	el.Style(style.TextColor(onFill))
	if st.Border != "" {
		el.Style(style.BorderWidth(max(st.BorderWidth, 1)*z), style.BorderColor(style.Hex(st.Border)))
	}
	// Through a lens (lens.go) a topic is a step of the lens's one hue,
	// whatever its branch's color or its own: its fill, its words in the
	// ink; the step that has none is white with a hairline, its words
	// muted. Its shape stays, and the middle stays in the ink.
	lt, lensed := lensTopic{}, false
	if a.lensShown != nil && depth > 0 {
		lt, lensed = a.lensShown.topics[n.ID]
	}
	if lensed {
		var plain bool
		fill, plain = lensFill(t, a.lensShown.lens, lt.step)
		filled, onFill = false, style.Palette.Text
		el.Style(style.Background(fill)).Style(style.BorderWidth(0, 0, 0, 0))
		if plain {
			onFill = style.Palette.TextMuted
			el.Style(style.BorderWidth(1), style.BorderColor(hairline(t)))
		}
		el.Style(style.TextColor(onFill))
		id := n.ID
		el.Tooltip(func() string { return a.lensFact(id) })
	}
	el.Style(style.Font(drawnFont(a.doc.Style.Font)))
	if selected {
		el.Style(style.BorderWidth(2*z), style.BorderColor(style.Palette.Accent))
	}
	if a.filtering() && !a.highlighted(n) {
		el.Style(ui.LiveOpacity(0.35))
	} else if a.filtering() {
		el.Style(style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3 * z, Color: style.Hex("#facc15").Alpha(0.6)}))
	}
	if n.Task != nil && n.Task.Status == model.StatusDone {
		el.Style(ui.LiveOpacity(0.7))
	}
	label := n.Title
	if n.Task != nil {
		label += "，" + n.Task.Status.Label()
	}
	el.Label(label)

	// Selecting, editing, dragging.
	drop := ui.NewSignal(noDrop) // where a node dragged over it would go (side), while one is
	if !editing {
		a.nodeEvents(el, n, depth, box, summary, drop)
		id := n.ID
		dashed := []style.Attr{style.BorderWidth(2 * z), style.BorderColor(style.Palette.Accent), style.BorderStyle(style.Dashed)}
		el.Style(style.When(func() bool { return drop.Get() == 0 || floatLive.Get().over == id }, dashed...))
		if a.carryOver == n.ID && a.carry != "" {
			el.Style(dashed...)
		}
		if a.carry == n.ID {
			el.Style(ui.LiveOpacity(0.35)) // taken up: its ghost follows the finger (phoneCanvasFoot)
		}
		if !narrowLayout { // a phone's long press takes the topic up; its menu is the bar's ⋯
			contextMenu(el, func(m *ui.Menu) { a.nodeMenu(m, n, depth) })
		}
	}

	// Marks read on the node's fill: on filled topics, in the fill's text
	// color.
	muted := style.Palette.TextMuted
	if filled {
		muted = onFill.Alpha(0.75)
	}
	linkCol := accentOn(filled, onFill, style.Palette.Accent)
	if lensed {
		linkCol = muted // a lens has one hue: the links' accent would be a second
	}
	el.Children(func() {
		defer wrote(inMap | inLib)
		for _, side := range []int{-1, 1} { // a bar on the edge the node dragged would go by
			bar := ui.Box().Key(fmt.Sprint("drop-bar", side)).Style(style.Position(style.Absolute), style.Background(style.Palette.Accent), style.Radius(2*z)).PassThrough(true).
				Hidden(func() bool { return drop.Get() != side })
			const thick, out = 4, 7
			switch across := a.siblingsAcross(n); {
			case across && side < 0:
				bar.Style(style.Left(-out*z)).Style(style.Top(0)).Style(style.Width(thick*z), style.Height(box.H*z))
			case across:
				bar.Style(style.Left((box.W+out-thick)*z)).Style(style.Top(0)).Style(style.Width(thick*z), style.Height(box.H*z))
			case side < 0:
				bar.Style(style.Left(0)).Style(style.Top(-out*z)).Style(style.Width(box.W*z), style.Height(thick*z))
			default:
				bar.Style(style.Left(0)).Style(style.Top((box.H+out-thick)*z)).Style(style.Width(box.W*z), style.Height(thick*z))
			}
		}
		if iw > 0 {
			a.thumbnail(n, iw*z, ih*z).Style(style.Position(style.Absolute), style.Left((box.W-iw)/2*z), style.Top(nodePadY*z))
			if a.pictureOnly(n) {
				return // the picture alone, no title under it
			}
		}
		if n.Task != nil {
			if !n.HasStatusMarker() { // its progress marker shows the status
				a.taskCheck(n, checkSize*z)
			}
		}
		for _, m := range n.Markers {
			// A click goes to the next marker of its group, as in XMind;
			// its menu takes it off.
			mk := markerView(m, markerSize(depth)*z).Style(style.Cursor(style.CursorPointer)).Tooltip(markerName(m) + "（点击切换）")
			mk.OnClick(func() {
				a.later(func() {
					a.mutate("", func() {
						if i := slices.Index(n.Markers, m); i >= 0 {
							n.Markers[i] = nextMarker(m)
							n.FollowProgress(a.now())
						}
					})
				})
			})
			contextMenu(mk, func(menu *ui.Menu) {
				menu.Item("移除「" + markerName(m) + "」").OnClick(func() {
					defer touch()
					a.later(func() { a.toggleMarker(n, m) })
				})
			})
		}
		size := fontSize(n, depth) * z
		tw, th := a.titleBox(n, depth)
		if editing {
			// A text area, wrapping as the title will, rather than a line
			// that scrolls what was typed first out of view. Enter ends
			// the edit; a title has no line breaks.
			// On a light ground of its own, whatever the node's fill: the
			// caret, drawn in the accent color, and the selection show.
			// As high as the title is laid out: should the field wrap a
			// line the title does not, it scrolls rather than spill out
			// of the node.
			// The ground reaches past the title by its padding (the margins
			// pull it back), so the text keeps the title's whole width.
			ta := textAreaBase(&a.editText).Placeholder("新主题")
			// A picture pasted, not text, goes on the node, as on the canvas.
			ta.OnPaste(func(text string) bool { return text == "" && a.pasteImage() })
			// The node makes room for an input method's text, as its
			// composing begins and ends (no view is made anew while it
			// composes: the room comes as it ends).
			ui.Effect(func() {
				if c := ta.Composing(); c != a.editComposing {
					a.editComposing = c
					touch()
				}
			})
			in := ta.Key("edit").Style(style.FontSize(size), style.FontWeight(style.Weight(fontWeight(n, depth))), style.Font(drawnFont(a.doc.Style.Font)), style.Width((tw+6)*z), style.Height((th+4)*z), style.Background(style.Palette.
				Background), style.TextColor(style.Palette.
				Text), style.Radius(4*z), style.Margin(-2*z, -3*z), style.Padding(2*z, 3*z)).AutoFocus()
			id := n.ID
			in.OnKey(func(ev ui.KeyEvent) bool {
				defer nudge()
				if ev.Key == ui.KeyTab && ev.Mods == 0 && a.editing == id {
					// A #word begun: Tab makes it the first tag offered.
					if part, tag, ok := a.titleTagTab("canvas:"+id, a.editText); ok {
						a.takeTitleTag(n, part, tag)
						return true
					}
					return false
				}
				if ev.Key != ui.KeyEnter || ev.Mods&^ui.Shift != 0 || a.editing != id {
					return false
				}
				a.commitEdit()
				return true
			})
			// A #word being written: under the title, whether it is to be a
			// tag, a click or Tab making it one; not chosen, it stays words of
			// the title. Every #word a tag was a rule the user could not see,
			// nor say no to (0.98.1).
			offering := a.tagOfferShown("canvas:"+n.ID, a.editText) // as the view was made: Escape below puts it away
			a.titleTagOffer(in, "canvas:"+n.ID, a.editText, func(part, tag string) { a.takeTitleTag(n, part, tag) })
			if strings.ContainsAny(a.editText, "\r\n\t") { // pasted lines join
				a.editText = strings.Join(strings.Fields(strings.ReplaceAll(a.editText, "\r", "\n")), " ")
			}
			ta.OnChange(func() {
				defer nudge()   // the words are in the topic's item (topicItem)
				a.reveal = true // the node grows as it is typed in: keep it in view
			})
			in.OnShortcut(0, ui.KeyEscape, func() {
				defer nudge()
				if offering {
					// The offer of a tag put away, the edit going on: its hint
					// says Esc 收起, and Esc ended the edit, the words lost.
					a.dismissTagOffer("canvas:"+id, a.editText)
				} else {
					a.cancelEdit()
				}
			})
			stale := madeAnew()
			onFocus(in, func(focused bool) {
				if stale() {
					return // the field left as the view was made anew
				}
				switch {
				case focused && !a.editFocus:
					// The caret at the end: a selection replaced by an input
					// method's text puts its candidates at the screen's corner.
					n := utf8.RuneCountInString(a.editText)
					ta.SetTextSelection(n, n)
					a.editFocus = true
				case focused:
				case a.editFocus && a.editing == id:
					a.commitEdit() // the focus went elsewhere
					touch()
				}
			})
			// Its tags show as it is edited, where they stand, each taken
			// off by a click: they went with the title, and could not be seen
			// nor changed while it was written.
			for _, tag := range n.Tags {
				chip := tagChip(tag, tag+" ✕", false, markSize*z).KeepFocus().
					Label("去掉标签 " + tag).Tooltip("点一下去掉这个标签")
				chip.OnClick(func() {
					tg := tag
					a.later(func() { a.toggleTag(n, tg) })
				})
			}
			return
		}
		// The web addresses written in it show as links: the node's mark
		// opens them. Runs of looks of their own are an element that
		// follows the pointer itself in 1.0 (its links), which a drag of
		// the topic would not begin on: a title without one is a text.
		var title ui.Element
		if links := titleLinks(n.Title); len(links) == 0 {
			title = ui.Text(n.Title)
		} else {
			var spans []ui.Span
			last := 0
			for _, r := range links {
				spans = append(spans, ui.Span{Text: n.Title[last:r[0]]},
					ui.Span{Text: n.Title[r[0]:r[1]], Style: style.Of(style.TextColor(linkCol), style.Underline(true))})
				last = r[1]
			}
			spans = append(spans, ui.Span{Text: n.Title[last:]})
			title = ui.Spans(spans)
		}
		title.Style(style.FontSize(size), style.FontWeight(style.Weight(fontWeight(n, depth))), style.Width(tw*z), style.NoShrink(true))
		if a.titleOneLine(n, depth) {
			title.Style(style.NoWrap(true)) // as measured, whatever the zoom does to the glyphs
		}
		if n.Task != nil && n.Task.Status == model.StatusDone || st.Strike {
			title.Style(style.Strikethrough(true))
		}
		if st.Italic {
			title.Style(style.Italic(true))
		}
		if st.Underline {
			title.Style(style.Underline(true))
		}
		switch st.Align {
		case "center":
			title.Style(style.TextAlign(style.Center))
		case "right":
			title.Style(style.TextAlign(style.End))
		}
		for _, tag := range p.tags {
			if filled {
				size := markSize * z
				ui.Box().Key("tag:"+tag).Style(style.Padding(size*0.15, size*0.55), style.Radius(999), style.Background(onFill.Alpha(0.22))).
					PassThrough(true).Children(func() {
					ui.Text(tag).Style(style.FontSize(size), style.TextColor(onFill), style.NoWrap(true))
				})
				continue
			}
			tagChip(tag, tag, false, markSize*z).PassThrough(true)
		}
		if p.more > 0 {
			ui.Text("+"+strconv.Itoa(p.more)).Style(style.FontSize(markSize*z), style.TextColor(muted), style.NoWrap(true))
		}
		if pg := a.progress[n.ID]; pg[1] > 0 {
			ui.Row().Key("progress").Style(style.Gap(3*z), style.Align(style.Center)).PassThrough(true).
				Tooltip(fmt.Sprintf("下级任务完成 %d / %d", pg[0], pg[1])).Children(func() {
				progressRing(pg, markSize*z, onFill, accent)
				ui.Text(progressText(pg)).Style(style.FontSize(markSize*z), style.TextColor(muted), style.NoWrap(true))
			})
		}
		if p.due != "" {
			col := muted
			if n.Task.Overdue(a.now()) && !filled {
				col = style.Palette.Danger
			}
			ui.Text(p.due).Style(style.FontSize(markSize*z), style.TextColor(col), style.NoWrap(true))
		}
		if p.note {
			a.noteMark(n, (markSize+3)*z, muted)
		}
		if a.noteEditing == n.ID && !exportingNow(a) {
			a.notePopover(el, n)
		}
		if f := a.diaOf(n.ID); f != nil && !exportingNow(a) {
			a.diaMark(f, z)
		}
		if m := filesMark(n); m != "" {
			var names []string
			for _, f := range n.Files {
				names = append(names, f.Name)
			}
			clip := ui.Row().Key("files").Style(style.Gap(z), style.Align(style.Center), style.Cursor(style.CursorPointer)).Label("打开附件").
				Tooltip("附件：" + strings.Join(names, "、") + "（点击打开第一个）")
			clip.OnClick(func() {
				f := n.Files[0]
				a.later(func() { a.openAttachment(f) })
			})
			clip.Children(func() {
				glyph(iconClip, markSize*z, muted)
				ui.Text(m).Style(style.FontSize(markSize*z), style.TextColor(muted), style.NoWrap(true))
			})
		}
		if links := nodeLinks(n); len(links) > 0 {
			// One link opens; several are listed. Their names are worked
			// out under the pointer only, as each looks up a clip or a map.
			mark := ui.Box().Key("links").Style(style.Cursor(style.CursorPointer)).Label("打开链接")
			mark.Tooltip(func() string {
				var tips []string
				for _, l := range links {
					_, label := a.linkLabel(l)
					tips = append(tips, label)
				}
				if len(links) == 1 {
					return "点击打开：" + tips[0]
				}
				return fmt.Sprintf("%d 个链接：%s", len(links), strings.Join(tips, "、"))
			})
			if len(links) == 1 {
				mark.OnClick(func() {
					link := links[0]
					a.later(func() { a.openLink(link) })
				})
			} else {
				withMenu(mark, "links:"+n.ID, func(m *ui.Menu) {
					for _, l := range links {
						_, label := a.linkLabel(l)
						if strings.HasPrefix(label, "（") { // gone
							m.Item("⚠︎ " + label).Disabled(true)
							continue
						}
						m.Item(label).OnClick(func() {
							defer touch()
							link := l
							a.later(func() { a.openLink(link) })
						})
					}
				})
			}
			mark.Children(func() {
				ui.Text(linksMark(links)).Style(style.FontSize((markSize+1)*z), style.TextColor(linkCol), style.NoWrap(true))
			})
		}
	})

	if lensed && a.lensShown.lens == lensSrc && lt.n > 0 {
		a.lensCount(n, [4]float32{box.X, box.Y, box.W, box.H}, a.boxes.Left[n.ID], lt.n)
	}
	// The button opening and closing the children, just right of the box.
	if len(n.Children) > 0 && (n.Collapsed || selected) {
		s := 18 * z
		foldX := o[0] + (box.X+box.W)*z + 3*z
		if a.boxes.Left[n.ID] {
			foldX = o[0] + box.X*z - 3*z - s
		}
		btn := ui.Box().Key("fold:"+n.ID).Style(style.Position(style.Absolute), style.Left(foldX), style.Top(o[1]+(box.Y+box.H/2)*z-s/2), style.Radius(999), style.Align(style.Center), style.Justify(style.Center), style.Background(style.Palette.
			Background), style.BorderWidth(1), style.BorderColor(accent), style.Cursor(style.CursorPointer)).Style(style.Width(s), style.Height(s))
		if a.layered {
			btn.Style(style.Pose(a.boxShift(n.ID, box)))
		}
		text := "−"
		if n.Collapsed {
			text = strconv.Itoa(len(n.Children))
			btn.Label("展开")
		} else {
			btn.Label("折叠")
		}
		btn.Children(func() {
			ui.Text(text).Style(style.FontSize(11*z), style.TextColor(accent), style.FontWeight(style.Bold))
		})
		btn.OnClick(func() {
			a.selected = n.ID
			a.later(func() { a.toggleCollapse(n.ID) })
		})
	}
}

// nodeMenu is what can be done with a topic, under the pointer's other
// key. The things done every day stand at its head and alone; the rest is
// in a submenu of its kind (插入, 任务, AI, 展开/折叠, 图片), and what a key
// does as well and nobody looks for here (编辑标题, F2 and a double click)
// is not in it: the user found it too long, with some thirty rows.
func (a *app) nodeMenu(m *ui.Menu, n *model.Node, depth int) {
	if !a.isSelected(n.ID) {
		a.selected, a.multi = n.ID, nil
	}
	m.Item("添加子主题").Shortcut(0, ui.KeyTab).OnClick(func() {
		defer touch()
		a.later(func() { a.addChild() })
	})
	m.Item("添加同级主题").Shortcut(0, ui.KeyEnter).OnClick(func() {
		defer touch()
		a.later(func() { a.addSibling() })
	})
	a.annotationMenu(m, n, depth)
	m.Separator()
	m.Item("编辑备注…").OnClick(func() {
		defer touch()
		a.noteEditing = n.ID
	})
	a.tagMenu(m, n)
	m.Item("作为任务").Checked(n.Task != nil).OnClick(func() {
		defer touch()
		a.later(func() { a.toggleTask(n) })
	})
	if n.Task != nil {
		m.Submenu("任务状态", func(m *ui.Menu) {
			for _, s := range model.Statuses {
				m.Item(s.Label()).Checked(n.Task.Status == s).OnClick(func() {
					defer touch()
					a.later(func() { a.setStatus(n, s) })
				})
			}
			m.Separator()
			m.Item("在看板中显示").OnClick(func() {
				defer touch()
				a.later(func() { a.showOnBoard(n.ID) })
			})
		})
	}
	m.Separator()
	m.Item("复制").Shortcut(ui.Cmd, ui.KeyC).OnClick(func() {
		defer touch()
		a.later(func() { a.copyNodes(false) })
	})
	m.Item("剪切").Shortcut(ui.Cmd, ui.KeyX).Disabled(depth == 0).OnClick(func() {
		defer touch()
		a.later(func() { a.copyNodes(true) })
	})
	m.Item("粘贴为子主题").OnClick(func() {
		defer touch()
		a.later(func() { a.paste() })
	})
	m.Separator()
	m.Submenu("AI", func(m *ui.Menu) {
		m.Item("问 AI 关于这个主题…").OnClick(func() {
			defer touch()
			id := n.ID
			a.later(func() { a.askAboutTopic(id) })
		})
		m.Item("拆解成任务").OnClick(func() {
			defer touch()
			a.later(a.aiBreakDown)
		})
		if a.diaOf(n.ID) != nil {
			m.Item("看图解").OnClick(func() {
				defer touch()
				a.later(func() { a.openDia(n.ID, "") })
			})
		} else {
			m.Item("画成图解").Disabled(!diaWorth(n)).OnClick(func() {
				defer touch()
				a.later(func() { a.drawDia(n.ID, "") })
			})
		}
	})
	if depth > 0 {
		m.Item("移到其他导图…").OnClick(func() {
			defer touch()
			a.later(func() { a.openPalette(paletteMove) })
		})
	}
	if a.shownRoot() == n && a.focusNode() != nil {
		m.Item("退出聚焦").Shortcut(0, ui.KeyEscape).OnClick(func() {
			defer touch()
			a.later(func() { a.focusOn("") })
		})
	} else if depth > 0 {
		m.Item("聚焦此分支").Shortcut(ui.Alt, ui.KeyEnter).OnClick(func() {
			defer touch()
			id := n.ID
			a.later(func() { a.focusOn(id) })
		})
	}
	if len(n.Children) > 0 {
		m.Submenu("展开/折叠", func(m *ui.Menu) {
			label := "折叠"
			if n.Collapsed {
				label = "展开"
			}
			m.Item(label).OnClick(func() {
				defer touch()
				a.later(func() { a.toggleCollapse(n.ID) })
			})
			m.Item("展开全部下级").OnClick(func() {
				defer touch()
				a.later(func() { a.setCollapsedBelow(n, false) })
			})
			m.Item("折叠全部下级").OnClick(func() {
				defer touch()
				a.later(func() { a.setCollapsedBelow(n, true) })
			})
		})
	}
	if n.Image != nil {
		m.Submenu("图片", func(m *ui.Menu) {
			m.Item("查看大图").OnClick(func() {
				defer wrote(inMap)
				defer touch()
				a.lightbox = n.ID
			})
			img := n.Image
			m.Item("复制图片").OnClick(func() {
				defer touch()
				a.copyImage(img)
			})
			m.Item("删除图片").OnClick(func() {
				defer touch()
				a.later(func() { a.removeImage(n) })
			})
		})
	}
	m.Separator()
	label := "删除"
	if len(a.multi) > 0 {
		label = fmt.Sprintf("删除所选 %d 个主题", len(a.selection()))
	}
	m.Item(label).Shortcut(0, ui.KeyDelete).Disabled(depth == 0 && len(a.multi) == 0).OnClick(func() {
		defer touch()
		a.later(a.deleteSelection)
	})
}

// accentOn is the color of a link's mark on a node: the node's text on a
// fill, else the accent.
func accentOn(filled bool, onFill, accent style.Color) style.Color {
	if filled {
		return onFill
	}
	return accent
}

// progressOf counts the tasks under every node below root: done and all.
func progressOf(roots ...*model.Node) map[string][2]int {
	out := map[string][2]int{}
	var walk func(n *model.Node) [2]int
	walk = func(n *model.Node) [2]int {
		defer wrote(inMap | inLib)
		var sum [2]int
		for _, c := range n.Children {
			below := walk(c)
			sum[0] += below[0]
			sum[1] += below[1]
			if c.Task.Counted() { // as 今天 counts, an idea with no day not among them
				sum[1]++
				if c.Task.Status == model.StatusDone {
					sum[0]++
				}
			}
		}
		if sum[1] > 0 {
			out[n.ID] = sum
		}
		return sum
	}
	for _, root := range roots {
		walk(root)
	}
	return out
}

func progressText(pg [2]int) string { return fmt.Sprintf("%d/%d", pg[0], pg[1]) }

// progressRing draws how much of a node's tasks are done, as a pie.
func progressRing(pg [2]int, size float32, on, accent style.Color) {
	frac := float32(pg[0]) / float32(pg[1])
	ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2
		p.FillPath(new(ui.Path).Circle(cx, cy, rad), on.Alpha(0.18))
		if frac <= 0 {
			return
		}
		col := style.Hex("#22c55e")
		if frac >= 1 {
			p.FillPath(new(ui.Path).Circle(cx, cy, rad), col)
			return
		}
		path := new(ui.Path).MoveTo(cx, cy)
		const steps = 24
		for i := 0; i <= steps; i++ {
			ang := -math.Pi/2 + 2*math.Pi*float64(frac)*float64(i)/steps
			path.LineTo(cx+rad*float32(math.Cos(ang)), cy+rad*float32(math.Sin(ang)))
		}
		p.FillPath(path.Close(), col)
	})
}

// noDrop is a topic no topic is dragged over (nodeView's drop): else -1,
// before it, 0 under it, 1 after it.
const noDrop = -2

// nodeEvents has a topic take the pointer: a press selects it (with ⇧ or
// ⌘, a click adds it to the selection or takes it out), a double press
// edits it; a press on it ends a relation line being drawn. The middle
// dragged pans the canvas, a floating topic dragged goes where it is let
// go, under the topic it is let go over, and another topic is dragged
// onto a topic, or onto the bare canvas to float there. What is dropped
// on it goes under it, or by it (drop: where, as it is dragged over).
func (a *app) nodeEvents(el ui.Element, n *model.Node, depth int, box layout.Rect, summary bool, drop *ui.Signal[int]) {
	id := n.ID
	if a.relFrom != "" { // drawing a relation line: this node ends it
		el.Style(style.Cursor(style.CursorCrosshair))
	}
	var from ui.Point // where a press began, in the window
	dragging := false
	onPointer(el, func(ev ui.PointerEvent) {
		defer wrote(inMap | inLib)
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			from, dragging = ev.Window, false
			adding := ev.Mods&(ui.Shift|ui.Cmd) != 0 // adds to the selection, or takes out
			switch {
			case a.relFrom != "":
				a.endRelation(id)
				a.commitEditIfAny()
				a.selected, a.multi = id, nil // its line in its right column
			case a.selRel != "":
				a.selRel = "" // a node pressed: the line is no longer selected
				if !adding {
					a.commitEditIfAny()
					a.selected, a.multi = id, nil
				}
			case !adding && (id != a.selected || len(a.multi) > 0):
				a.commitEditIfAny()
				a.selected, a.multi = id, nil
			}
			if clicksOf("node:"+id, ev.Clicks, ev.Window) == 2 {
				a.startEdit(id)
			}
			nudge() // what is chosen is in its topics' items (topicItem)
		case ui.PointerMove:
			dx, dy := ev.Window.X-from.X, ev.Window.Y-from.Y
			switch {
			case depth == 0: // the central node carries the whole map
				dragging = true
				canvasPan.Set(ui.Point{X: dx, Y: dy})
				a.repaintCanvas()
			case n.Pos != nil && a.doc.IsFloating(id):
				if !dragging && dx == 0 && dy == 0 {
					return // a press alone shows nothing
				}
				dragging = true
				z := a.cam().Zoom
				// The topic under the pointer, told from the box as laid out.
				lb := a.laidAt(el)
				over := a.nodeAt(box.X+(from.X-lb.X+dx)/z, box.Y+(from.Y-lb.Y+dy)/z, n)
				floatLive.Set(floatShift{id: id, over: over, dx: dx, dy: dy})
				a.repaintCanvas()
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !dragging {
				return
			}
			dragging = false
			switch {
			case depth == 0:
				d := canvasPan.Peek()
				cam := a.cam()
				cam.X += d.X
				cam.Y += d.Y
				canvasPan.Set(ui.Point{})
			default:
				f := floatLive.Peek()
				z := a.cam().Zoom
				a.mutate("float:"+id, func() { defer wrote(inMap); n.Pos.X += f.dx / z; n.Pos.Y += f.dy / z })
				floatLive.Set(floatShift{})
				if f.over != "" && ev.Kind == ui.PointerRelease {
					a.joinFloating(id, f.over)
				}
			}
			redrawNow() // with what was moved, in the same frame as the pose let go
		}
	})
	el.OnClick(func() {
		defer nudge() // what is chosen is in the topics' items
		if ui.Current().Modifiers()&(ui.Shift|ui.Cmd) != 0 {
			a.commitEditIfAny()
			a.toggleSelect(id)
		}
		if depth == 0 {
			a.lensRoot = true // chosen by hand: under a lens its page shows, not the lens's
		}
	})
	switch {
	case depth == 0:
		el.Style(style.Cursor(style.CursorGrab), style.Pressed(style.Cursor(style.CursorGrabbing)))
	case n.Pos != nil && a.doc.IsFloating(id):
		el.Style(style.Cursor(style.CursorGrab))
	default:
		// Other nodes are dropped on a node to move under it, and on
		// the bare canvas to stand there, out of the tree. On a phone
		// a finger held still takes one up (MyGo's long press), and one
		// that moves at once pans the canvas, as on its blank.
		//
		// The drop missed is the drag's alone: it makes the element a
		// source of a drag (MyGo's dragSource), which a finger's long
		// press lifts since beta.13, letting go of it as a cancel, and
		// the topic a finger carried went nowhere (TestPhoneMapFingers).
		if narrowLayout {
			a.carryTopic(el, n, box, a.cam())
		} else {
			el.Drag(nodeDrag{id}).Style(style.Cursor(style.CursorPointer))
			if !summary {
				el.OnDragMissed(func(at ui.Point) {
					a.floatDropped(id, at.X, at.Y)
					nudge()
				})
			}
		}
	}
	if a.relFrom != "" {
		el.Style(style.Cursor(style.CursorCrosshair))
	}
	// A node dropped on it moves under it, or, near the edge its siblings
	// are on, before or after it; a document or a map from the sidebar is
	// linked to it.
	el.OnDragMove(func(d canvasDrop, at ui.Point) {
		side := 0
		if nd, ok := d.(nodeDrag); ok {
			if nd.ID == id {
				side = noDrop
			} else {
				side = a.dropSide(el, n, box, nd.ID, at)
			}
		}
		drop.Set(side)
	})
	el.OnDragOver(func(d canvasDrop, over bool) {
		if !over {
			drop.Set(noDrop)
		}
	})
	el.OnDrop(func(d canvasDrop, at ui.Point) {
		drop.Set(noDrop)
		defer touch()
		switch d := d.(type) {
		case nodeDrag:
			if d.ID == id {
				return
			}
			if side := a.dropSide(el, n, box, d.ID, at); side != 0 {
				a.placeNode(d.ID, id, side > 0)
				return
			}
			a.moveNode(d.ID, id)
		case fileDrag:
			a.dropMaterial(id, d)
		case clipDrag:
			a.dropClipOnNode(id, d.id)
		}
	})
	el.OnFileDrop(func(files []string) {
		a.dropFiles(n, files)
		touch()
	})
}

// repaintCanvas paints the canvas again, its lines where what is dragged
// is now.
func (a *app) repaintCanvas() {
	if a.canvas.Valid() {
		a.canvas.Repaint()
	}
}
