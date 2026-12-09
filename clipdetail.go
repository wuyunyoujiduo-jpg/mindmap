package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// clipDetail shows and edits the clip chosen, as a page to read: its
// title and line large and edited in place, its properties in rows, what
// the AI made of it in a card of its own, and the user's note in another.
func (a *app) clipDetail(clip *library.Clip) {
	defer wrote(inLib | inMemo)
	c := ui.Current()
	t := themeNow(c)
	// The bar: what it is and when, and what to do with it.
	ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
		tile(kindTile(clip.Kind), clipColor(clip.Kind), 22)
		kind := clipKindLabel(clip)
		if isMemo(clip) {
			kind = "随记" // as its card says
		}
		ui.Text(kind).Style(style.FontSize(textCaption), style.FontWeight(600), style.TextColor(ink2(t)), style.NoWrap(true), style.Margin(0, 0, 0, 4))
		ui.Text(cmpOr(clip.Source, "手动")+" · "+clip.Created.Format("2006-01-02 15:04")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.
			TextMuted), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Margin(0, 0, 0, 4))
		star := iconStar
		if clip.Starred {
			star = iconStarFilled
		}
		iconButton(star, "星标", map[bool]string{true: "取消星标", false: "加星标"}[clip.Starred], 28, true).OnClick(func() {
			clip.Starred = !clip.Starred
			a.saveClip(clip)
		})
		if !narrowLayout && wideKind(clip) {
			iconButton(iconExpand, "展开写", "展开写：在宽栏里写", 28, true).OnClick(func() {
				defer wrote(inLib)
				defer touch()
				a.collect.wide = clip.ID
			})
		}
		iconButton(iconShare, "分享卡片", "生成分享卡片", 28, true).OnClick(func() {
			a.openCard(clip)
		})
		withMenu(iconButton(iconMore, "资料菜单", "更多", 28, true), "clip-menu:"+clip.ID, func(m *ui.Menu) { a.clipMenu(m, clip) })
		if !a.barOpen && a.videoBig == "" && !a.richOffering() { // the video larger closes first, the offers at the caret go first
			ui.Shortcut(0, ui.KeyEscape, func() {
				defer wrote(inLib | inPlace)
				defer touch()
				if c.FocusTakesText() { // out of the field first; the next closes
					a.escLeave = true
					return
				}
				a.libSel = ""
			})
		}
		a.escRest()
		if !narrowLayout { // a phone's is ‹ 收集
			iconButton(iconClose, "关闭详情", "关闭", 28, true).OnClick(func() {
				defer wrote(inLib)
				defer touch()
				a.libSel = ""
			})
		}
	})
	status, failed := a.libStatus[clip.ID], strings.Contains(a.libStatus[clip.ID], "失败")
	// What is being read or written shows in its own part below (AI 整理),
	// in the shape of what will come: nothing above the title, which would
	// push the page down and back.
	working := status != "" && !failed

	// The title and the line saying what it is, large, edited in place.
	ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
		// A part with a secret in it is in dots, and not written in, till
		// the secrets are asked for (fieldText).
		a.lineField(t, clip, "title", clip.Title, func(title *string) ui.Element {
			defer wrote(inLib | inMemo)
			if narrowLayout { // a long title wraps on a phone, cut at its side on one line
				lines := 1
				if *title == "" { // what stands for it, which grows no field: as many lines as it takes, about
					w, _ := winSize(c)
					lines = min(4, 1+len([]rune(clip.Label()))*int(textHeadline)/int(max(w-2*pagePad()-20, 100)))
				}
				return inlineArea(title, textHeadline, lines, 4, wordsLabel(clip), "资料标题").Style(style.FontWeight(700), style.LineHeight(1.3))
			}
			return inlineInput(title, textHeadline, true, wordsLabel(clip), "资料标题")
		}, func(title string) {
			title = strings.ReplaceAll(title, "\n", " ") // a title is one line, wrapped or not
			clip.Title = title
			a.clipTyped(clip, "title") // kept when the typing pauses (collecttyped.go)
			a.fieldTyped(clip, "title", title, clip.Title)
		})
		a.lineField(t, clip, "desc", clip.Desc, func(desc *string) ui.Element {
			return inlineArea(desc, textBody, 1, 4, "加一句说明，说清这是什么（AI 整理时自动生成）", "资料说明").Style(style.TextColor(style.Palette.TextMuted))
		}, func(desc string) {
			clip.Desc = desc
			a.clipTyped(clip, "desc")
			a.fieldTyped(clip, "desc", desc, clip.Desc)
		})
	})

	if clip.Kind == library.KindImage {
		// Whole, once read; a small one of it meanwhile, of the same shape
		// (its card's is cut to the card's).
		b, _ := a.filePicture(a.lib.FilePath(clip), false)
		if b == nil {
			b, _ = a.filePicture(a.lib.FilePath(clip), true)
		}
		if b != nil {
			w, h := b.Size()
			k := min(1, 420/float32(max(w, 1)), 320/float32(max(h, 1)))
			img := ui.Image(b).Fit(ui.Contain).Style(style.Width(float32(w)*k), style.Height(float32(h)*k)).Style(style.Radius(10), style.Cursor(style.CursorPointer)).Tooltip("用默认应用打开")
			img.OnClick(func() {
				defer wrote(inServices | inLib | inMemo)
				a.plat.OpenPath(a.lib.FilePath(clip))
			})
		}
	}

	if isVideo(clip) {
		a.videoDetail(clip)
	}

	// What the AI made of it: above the content when it summed it up (a
	// page, a document, which the summary reads faster), else below, a
	// line or two that the content needs not wait for.
	aiPart := func() {
		// What the AI made of it.
		section(iconSparkle, "AI 整理", func() {
			label := "整理"
			if clip.Organized != nil {
				label = "重新整理"
			}
			if a.libWorking == clip.ID { // one sign of a wait: the shapes below
			} else {
				ghostButton(label, "让 AI 起标题、写说明、分类、打标签；内容长的再写摘要和分析").OnClick(func() {
					defer touch()
					a.organizeClip(clip.ID)
				})
			}
		}, func() {
			defer wrote(inLib | inMemo)
			had := clip.Summary != "" || clip.Analysis != "" || len(clip.Synonyms) > 0
			if waitShown("organize:"+clip.ID, working) {
				// What it is doing, then, where nothing is known yet, the
				// shape of what it writes: two lines, three points, a line of
				// words. What was there before stays, fainter, till the new comes.
				ui.Row().Key("org-status").Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Spinner().Style(style.Width(12), style.Height(12))
					ui.Text(cmpOr(status, "AI 整理中…")).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
				})
				if !had {
					skeletonShapes("organize", func(shade style.Color) {
						ui.Box().Style(style.Height(12), style.Width(style.Percent(96)), style.Radius(6), style.Background(shade))
						ui.Box().Style(style.Height(12), style.Width(style.Percent(72)), style.Radius(6), style.Background(shade))
						for i, w := range []float32{58, 66, 44} {
							ui.Row().Key(i).Style(style.Gap(9), style.Align(style.Center), style.Width(style.Fill)).Style(style.Margin(2, 0, 0)).Children(func() {
								ui.Box().Style(style.Width(5), style.Height(5)).Style(style.Radius(3), style.NoShrink(true), style.Background(shade))
								ui.Box().Style(style.Height(12), style.Width(style.Percent(w)), style.Radius(6), style.Background(shade))
							})
						}
						ui.Box().Style(style.Height(10), style.Width(style.Percent(36)), style.Radius(5), style.Background(shade)).Style(style.Margin(6, 0, 0))
						ui.Box().Style(style.Height(12), style.Width(style.Percent(62)), style.Radius(6), style.Background(shade))
					})
					return
				}
			}
			// What kept it from organizing, said here where it was asked for.
			if a.libNeedKey == clip.ID && providerKey(a.cfg) == "" {
				ui.Row().Key("need-key").Style(style.Padding(8, 10), style.Gap(8), style.Radius(8), style.Align(style.Center), style.Background(style.Palette.
					Warning.Alpha(0.12))).Children(func() {
					ui.Text("AI 整理要先填写 API Key。").Style(style.FontSize(textSmall), style.Grow(1))
					inkButton("填写 API Key", true).OnClick(func() {
						a.openKeySettings()
					})
				})
			} else if failed {
				ui.Row().Key("org-failed").Style(style.Padding(8, 10), style.Gap(8), style.Radius(8), style.Align(style.Center), style.Background(style.Palette.
					Danger.Alpha(0.08))).Children(func() {
					ui.Text(status).Style(style.FontSize(textSmall), style.TextColor(style.Palette.Danger), style.Grow(1)).Selectable()
				})
			}
			if clip.Organized == nil {
				if a.libNeedKey != clip.ID && !failed {
					ui.Text("还没整理。点「整理」，AI 会起标题、分类、打标签，内容长的再写摘要。").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
				}
				return
			}
			// A short note has no summary: one written before this was so is
			// kept, and not shown.
			if summaryShown(clip) {
				ui.Text(clip.Masked(library.PartSummary)).Style(style.FontSize(textBody), style.LineHeight(1.55)).Selectable()
			}
			// What is long and seldom read is folded: the points of a long
			// text, and the words it is found by. Laid out, they made the
			// details a page of the AI's words over a line of the user's.
			if analysisShown(clip) {
				if a.foldKey("analysis:"+clip.ID, "分析要点", "") {
					analysis, _ := a.fieldText(clip, "analysis", clip.Analysis) // a secret in it in dots, till shown
					analysis, _ = library.Marks(analysis)                       // the marks are the file's
					markdownView(analysis, textBody)
				}
			}
			if a.libSynFor != clip.ID || !a.libSynEditing {
				a.libSynFor, a.libSynText = clip.ID, strings.Join(clip.Synonyms, "、")
			}
			if n := len(clip.Synonyms) + len(clip.Keywords); n > 0 && a.foldKey("words:"+clip.ID, "检索词", fmt.Sprint(n)) {
				ui.Column().Style(style.Gap(2)).Children(func() {
					defer wrote(inLib)
					sectionHeader("同义词 · 可修改")
					in := inlineInput(&a.libSynText, textSmall, false, "AI 整理时自动生成", "资料同义词").Style(style.Margin(0, -6))
					in.OnChange(func() {
						defer wrote(inLib)
						defer touch()
						a.libSynEditing = true
					})
					keep := func() {
						defer wrote(inLib) // as it is submitted or left
						if !a.libSynEditing {
							return
						}
						clip.Synonyms = cleanTags(strings.FieldsFunc(typedText(&a.libSynText), func(r rune) bool { return r == '、' || r == ',' || r == '，' || r == ';' || r == '；' }))
						a.libSynEditing = false
						a.saveClip(clip)
						touch()
					}
					in.OnKey(func(ev ui.KeyEvent) bool {
						if ev.Key == ui.KeyEnter && ev.Mods == 0 {
							keep()
							return true
						}
						return false
					}).OnPressOutside(keep)
					if len(clip.Keywords) > 0 {
						ui.Text("关键词："+strings.Join(clip.Keywords, "、")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted)).Style(style.Margin(4, 0, 0))
					}
				})
			}
		})
	}
	// Where it goes by what the clip is made of, not by whether it was
	// summed up yet: it does not move under the pointer as the answer comes.
	aiFirst := clipContentLen(clip, nil) >= summaryLen && !briefClip(clip)
	if aiFirst {
		aiPart()
	}

	// The content. What looks like a key or a password in it is in dots
	// until asked for, and with a second password set is sealed: the
	// password is asked then (secretKeys, fieldText).
	keys := false // the keys of its secrets were drawn
	// set takes the text as written; it is kept when the typing pauses, and
	// at once when a part of it is said to be a secret, or no more. The
	// words are edited as they show where they can be (cliprich.go).
	content := func(key, hint, label string, size float32, maxLines int, tags bool, set func(text string)) ui.Element {
		defer wrote(inLib | inMemo)
		in, drew := a.clipWords(clip, wordsField{field: "text", key: key, label: label, hint: hint, stored: clip.Text,
			size: size, minLines: 3, maxLines: maxLines, tags: tags, set: set})
		keys = keys || drew
		if !drew && clip.Holds(library.PartText) {
			keys = true
			a.secretKeys(clip)
		}
		return in
	}
	switch {
	case clip.Kind == library.KindText:
		section(iconText, "内容", nil, func() {
			content("clip-text", "", "资料内容", textBody+1, 30, true, func(text string) { memoText(clip, text) })
		})
	case clip.Kind == library.KindLink:
		section(iconLink, "网页正文", nil, func() {
			in := content("clip-page", "没读到网页正文时（需要登录的页面、公众号文章等），可以把正文复制粘贴到这里", "网页正文", textBody, 16, false, func(text string) {
				clip.Text = text
			})
			in.OnPressOutside(func() {
				if clip.Text != "" && clip.Organized == nil && providerKey(a.cfg) != "" && !a.cfg.LibraryManual {
					a.enqueueClip(clip.ID, true)
					touch()
				}
			})
		})
	case clip.Text != "":
		label := "文件内容"
		if clip.Kind == library.KindImage {
			label = "图中内容（AI 识别）"
			if clip.Scanned {
				label = "图中内容"
			}
		}
		section(kindTile(clip.Kind), label, nil, func() {
			defer wrote(inLib | inMemo)
			text, _ := a.fieldText(clip, "text", clip.Text)
			// Its beginning, cut once for the text as it is: a file's text
			// was made one line, whole, at every frame.
			shown, _ := a.same("file-text", text, func() any {
				text, _ := library.Marks(text)
				return library.Excerpt(text, "", 3000)
			}).(string)
			ui.Text(shown).Style(style.FontSize(textSmall), style.LineHeight(1.5), style.TextColor(style.Palette.TextMuted)).Selectable()
			if clip.Holds(library.PartText) {
				keys = true
				a.secretKeys(clip)
			}
		})
	}

	// The user's note.
	section(iconPencil, "我的备注", nil, func() {
		_, drew := a.clipWords(clip, wordsField{field: "note", key: "clip-note", label: "资料备注", hint: "为什么收藏它、想怎么用…",
			stored: clip.Note, size: textBody, minLines: 1, maxLines: 10, set: func(note string) { clip.Note = note }})
		keys = keys || drew
		if !keys { // the secret is here, or in the title
			a.secretKeys(clip)
		}
	})

	// Where it is used, or where it may go.
	a.clipPlacesSection(clip)
	a.clipMentions(clip)

	// Properties.
	section(iconTag, "信息", nil, func() {
		propRow("分类", func() {
			defer wrote(inLib)
			// The field holds what is typed, a space at its end too, and
			// the clip the same without the spaces at its ends, which the
			// field shows once it is left: the field showing the clip's at
			// every letter, the space of "ML ops" was gone before the o
			// came.
			st := &a.collect
			if st.catFor != clip.ID || strings.TrimSpace(st.catText) != clip.Category {
				st.catFor, st.catText = clip.ID, clip.Category
			}
			if focusField != &st.catText { // left, it shows the clip's
				st.catText = clip.Category
			}
			in := inlineInput(&st.catText, textBody, false, "未分类", "资料分类")
			in.OnChange(func() {
				defer wrote(inLib)
				defer touch()
				clip.Category = strings.TrimSpace(typedText(&st.catText))
				a.clipTyped(clip, "cat")
			})
			a.typedLeft(clip, "cat", fieldFocused(&st.catText))
		})
		propRow("标签", func() {
			defer wrote(inLib)
			for _, tag := range clip.Tags {
				tag := tag
				off := func() {
					clip.Tags = slices.DeleteFunc(slices.Clone(clip.Tags), func(s string) bool { return s == tag })
					a.saveClip(clip)
				}
				chip := clipTagChip(tag, func() { a.later(off) })
				chip.OnClick(func() {
					defer wrote(inLib)
					defer touch()
					a.libTag = tag
				})
				contextMenu(chip, func(m *ui.Menu) {
					m.Item("移除标签").OnClick(func() {
						defer touch()
						off()
					})
				})
			}
			textInputBase(&a.libTagText).Placeholder("+ 添加").OnSubmit(func() {
				defer wrote(inLib)
				defer touch()
				for _, tag := range cleanTags(strings.Fields(strings.ReplaceAll(typedText(&a.libTagText), "#", " "))) {
					if !slices.Contains(clip.Tags, tag) {
						clip.Tags = append(clip.Tags, tag)
					}
				}
				a.libTagText = ""
				a.saveClip(clip)
			}).Key("clip-tag").Label("添加标签").
				Style(style.FontSize(textSmall), style.Width(80), style.Padding(3, 6), style.Radius(6),
					style.Hover(style.Background(style.Palette.Text.Alpha(0.05))), style.Focused(style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0.6))))
		})
		if clip.URL != "" {
			propRow("链接", func() {
				ui.Link(clip.URL, "").Style(style.FontSize(textSmall), style.MaxLines(1), style.Ellipsis("…"), style.Shrink(1), style.MinWidth(0)).OnClick(func() {
					defer wrote(inServices)
					a.plat.OpenURL(clip.URL)
				})
			})
		}
		if clip.Kind == library.KindFile {
			propRow("文件", func() {
				ui.Link(clip.Name, "").Style(style.FontSize(textSmall), style.MaxLines(1), style.Ellipsis("…"), style.Shrink(1), style.MinWidth(0)).OnClick(func() {
					defer wrote(inServices | inLib | inMemo)
					a.plat.OpenPath(a.lib.FilePath(clip))
				})
			})
		}
	})

	if !aiFirst {
		aiPart()
	}
	a.relatedSection(clip)
	// What was typed is kept as the field it was typed in is left.
	if a.waitsTyped(clip.ID) && !c.FocusTakesText() {
		a.later(a.keepTyped)
	}
}

// clipTagChip is a tag of a clip in its details: the tag, which narrows
// 收集 to it, and a ✕ of its own that takes it off the clip. It was taken
// off by the pointer's other key alone, which a phone has not, and which
// nothing on the tag said. It reports the ✕ pressed.
func clipTagChip(tag string, off func()) (chip ui.Element) {
	c := ui.Current()
	t := themeNow(c)
	size := float32(textSmall)
	ink := t.Text.MixOklab(t.TextMuted, 0.7)
	chip = ui.Row().Style(style.Padding(size*0.15, size*0.25, size*0.15, size*0.5), style.Gap(size*0.35), style.Radius(4), style.Align(style.Center), style.Cursor(style.CursorPointer), style.BorderWidth(1), style.BorderColor(tagColor(tag).Alpha(0.35))).Label("标签 " + tag).Tooltip("只看这个标签")
	chip.Children(func() {
		ui.Box().Style(style.Width(size*0.45), style.Height(size*0.45)).Style(style.Radius(999), style.Background(tagColor(tag)), style.NoShrink(true)).PassThrough(true)
		ui.Text("#"+tag).Style(style.FontSize(size), style.TextColor(ink), style.NoWrap(true)).PassThrough(true)
		x := ui.Box().Key("off").Style(style.Width(16), style.Height(16)).Style(style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
			Text.Alpha(0))).Label("去掉标签 " + tag).Tooltip("去掉这个标签")

		hoverLook(x)
		x.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.1))))
		press(x, 0.9)
		x.Children(func() { glyph(iconClose, 7, ink) })
		x.OnClick(func() {
			defer touch()
			off()
		})
	})
	return chip
}
