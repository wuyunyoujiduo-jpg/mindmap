package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// aiPanel is what the AI's window holds (aiFloat in view.go, floating at
// the window's foot on the right, over whatever page shows): the
// conversation, a field to write in, and the settings.
func (a *app) aiPanel() {
	c := ui.Current()
	a.switchChat()
	t := c.Theme()
	ai := &a.ai
	panel := ui.Column().Key("ai").Style(style.Width(style.Fill), style.Height(style.Fill))
	// TODO(mygo 1.0): DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })
	if files := panel.DroppedFiles(); len(files) > 0 {
		a.later(func() { a.addAttach(files) })
	}
	panel.Children(func() {
		ui.Row().Key("ai-head").Style(style.Height(toolbarHeight), style.Padding(0, 10, 0, 16), style.Gap(6), style.Align(style.Center), style.NoShrink(true), style.BorderColor(hairline(t)), style.BorderWidth(0, 0, 1, 0)).DragWindow().Children(func() {
			ui.Box().Style(style.Width(16), style.Height(16)).Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 14, iconSparkle, style.Palette.Accent) })
			ui.Text("问 AI").Style(style.FontSize(textBody), style.FontWeight(700))
			about := "收集"
			if a.aiOnProjects() {
				about = "所有项目"
			} else if !a.libOpen && a.doc != nil {
				about = "「" + mapName(a.path) + "」"
				if n, _ := a.selectedNode(); n != nil && ai.scope == scopeSubtree && n != a.doc.Root {
					about = "「" + n.Title + "」"
				}
			}
			ui.Text("· 关于"+about).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0))
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if len(ai.msgs) > 0 && iconButton(iconPlus, "新对话", "新对话", 28, !ai.busy).Clicked() && !ai.busy {
				a.newChat()
			}
			iconButton(iconMore, "AI 菜单", "以前的对话、AI 设置", 28, !ai.busy).Menu(func(m *ui.Menu) {
				a.chatsMenu(m)
				m.Separator()
				if m.Item("AI 设置").Chosen() {
					ai.settings = !ai.settings
					a.loadKeyDrafts()
				}
			})
			// TODO(mygo 1.0): this handler changes a.aiOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			iconButton(iconClose, "关闭 AI 助手", "关闭 AI 助手", 28, true).OnClick(func() {
				a.aiOpen = false
			})
		})
		if ai.settings || providerKey(a.cfg) == "" {
			a.aiSettings()
			return
		}
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.ScrollView().Key("chat").Style(style.Grow(1), style.Gap(10)).TrackScroll(&ai.scroll).Style(style.Padding(14, 16, 12)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(ai.msgs) == 0 && a.aiOnProjects() {
				ui.Text("问问所有项目的事：AI 看得到每张导图的任务和进展，要细看哪张会自己去读。").
					Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					sectionHeader("试着问").Style(style.Margin(0, 10, 4))
					for _, s := range []string{"这周哪些项目卡住了？", "接下来最该先做哪几件事？", "这周做完了什么？按项目说"} {
						// TODO(mygo 1.0): this handler changes ai.draft, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						// TODO(mygo 1.0): listRow no longer takes a context: give the key to the element it makes with .Key
						listRow(iconSparkle, s).OnClick(func() {
							ai.draft = s
							a.aiSend()
						})
					}
				})
			} else if len(ai.msgs) == 0 && a.libOpen {
				ui.Text("问问收集里的内容：AI 会先在本地检索相关资料，再根据它们回答，并说明依据的是哪几条。").
					Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				asks := []string{"我最近收藏了哪些资料？按主题归纳一下", "收集里有哪些值得深入看的内容？"}
				if clip := a.lib.Find(a.libSel); clip != nil {
					asks = append([]string{"总结选中的这条资料，并找找收集里相关的内容"}, asks...)
				}
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					sectionHeader("常用").Style(style.Margin(0, 10, 4))
					for _, act := range a.collectActions() {
						// TODO(mygo 1.0): listRow no longer takes a context: give the key to the element it makes with .Key
						listRow(act.icon, act.label).OnClick(func() {
							a.later(act.run)
						})
					}
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					sectionHeader("试着问").Style(style.Margin(10, 10, 4))
					for _, s := range asks {
						// TODO(mygo 1.0): listRow no longer takes a context: give the key to the element it makes with .Key
						listRow(iconSparkle, s).OnClick(func() {
							ai.draft = s
							a.aiSend()
						})
					}
				})
			} else if len(ai.msgs) == 0 {
				ui.Text("问问导图里的内容，或让 AI 帮你整理、拆分任务、补充备注。AI 提出的修改要你确认后才会应用。").
					Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				actions := []aiAction{
					{iconPencil, "生成本周周报", func() { a.aiReport(7) }},
					{iconPencil, "生成今天的日报", func() { a.aiReport(1) }},
					{iconTarget, "风险扫描", a.aiRiskScan},
					{iconCheck, "把选中的主题拆解成任务", a.aiBreakDown},
					{iconMap, "从文本生成导图…", func() { a.fromTextOpen = true }},
					{iconFolder, "从代码仓库生成架构…", a.askRepo},
				}
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					sectionHeader("常用").Style(style.Margin(0, 10, 4))
					for _, act := range actions {
						listRow(act.icon, act.label).OnClick(func() {
							a.later(act.run)
						})
					}
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					sectionHeader("试着问").Style(style.Margin(10, 10, 4))
					asks := []string{"总结这个画布的进展和风险", "给没有备注的功能补上实现要点"}
					if n, _ := a.selectedNode(); n != nil && ai.scope == scopeSubtree && strings.TrimSpace(n.Title) != "" {
						asks = topicAsks(n.Title)
					}
					for _, s := range asks {
						listRow(iconSparkle, s).OnClick(func() {
							ai.draft = s
							a.aiSend()
						})
					}
				})
			}
			for i := range ai.msgs {
				// TODO(mygo 1.0): chatBubble no longer takes a context: give the key to the element it makes with .Key
				a.chatBubble(i)
			}
			if !ai.busy {
				stageOver("ai")
			}
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch {
			case ai.busy && ai.streaming != "":
				// The answer as it is written, a caret after its last word:
				// the words coming are the sign that it goes on.
				// TODO(mygo 1.0): markdownView no longer takes a context: give the key to the element it makes with .Key
				markdownView(ai.streaming+" ▍", 13)
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if ui.Link("停止", "").Style(style.FontSize(12)).Clicked() && ai.cancel != nil {
					ai.cancel()
				}
			case ai.busy:
				// Before its first word: what it has read, and that it thinks.
				read := "读了收集里相关的资料"
				if a.aiOnProjects() {
					read = "看了所有项目的任务和进展"
				} else if !a.libOpen && a.path != "" {
					read = "读了「" + mapName(a.path) + "」里" + aiScopes[ai.scope].name + "的内容"
				}
				stageLines("ai", []string{read}, "思考中…")
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if ui.Link("停止", "").Style(style.FontSize(12)).Clicked() && ai.cancel != nil {
					ai.cancel()
				}
			}
		})
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Style(style.Padding(12, 16, 14)).Style(style.Gap(8), style.BorderColor(hairline(t)), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if a.aiOnProjects() {
				ui.Text("基于所有项目的任务和进展对话；要改哪张导图，打开它再说").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			} else if a.libOpen {
				ui.Text("基于收集的资料对话；在导图里提问时也会检索它们").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			}
			attachRow(ai.attach, nil, func(i int) {
				a.later(func() { ai.attach = slices.Delete(ai.attach, i, i+1) })
			})
			// TODO(mygo 1.0): ui.TextAreaBase takes a signal in 1.0, not a pointer: keep ai.draft in a *ui.Signal and pass it
			in := ui.TextAreaBase(&ai.draft).Lines(2, 6).Placeholder("问点什么，或让它帮你拆任务…").
				OnPaste(func(text string) bool { return text == "" && a.pasteAttach() }).Key("draft").Label("AI 消息").
				Style(style.Padding(10, 12), style.Radius(10), style.BorderWidth(1), style.BorderColor(hairline(t)), style.Background(style.Palette.Background), style.FontSize(13))

			if ai.focus {
				// TODO(mygo 1.0): .Focus() gives the focus once and returns nothing in 1.0 (called every frame, it kept it): in a view, .AutoFocus(); from a handler, el.Focus()
				in.Focus()
				ai.focus = false
			}
			// Return sends, as in chats; Shift+Return, the field's own, is
			// a new line. The field takes keys before shortcuts: its key
			// handler, which comes first, takes Return. A Return that ends
			// an input method's composition never reaches it.
			send := false
			// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
			in.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter && (ev.Mods == 0 || ev.Mods == ui.Cmd) {
					a.later(a.aiSend)
					return true
				}
				return false
			})
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				iconButton(iconClip, "添加附件", "添加图片或文件（PDF、Word、文本、代码…）", 28, len(ai.attach) < aiAttachMax).OnClick(func() {
					a.plat.OpenFile("添加附件", aiAttachExts, func(path string) {
						if path != "" {
							a.addAttach([]string{path})
						}
					})
				})
				if !a.libOpen {
					a.scopeChip()
				}
				model, _, _ := strings.Cut(providerModelName(a.cfg), "（")
				ui.Text("用 "+model).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Ellipsis("…"), style.Grow(1), style.Shrink(1), style.MinWidth(0)).
					Tooltip("用设置里配置的模型：" + providerModelName(a.cfg) + "（在 AI 设置里更换）")
				// TODO(mygo 1.0): this handler changes send, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				inkButton("发送", !ai.busy && (strings.TrimSpace(ai.draft) != "" || len(ai.attach) > 0)).OnClick(func() {
					send = true
				})
			})
			if send {
				a.aiSend()
			}
		})
	})
}

// aiModelName is a Claude model's name: of those offered, of those
// offered before, else its ID.
func aiModelName(id string) string {
	for _, m := range slices.Concat(aiModels, aiModelsBefore) {
		if m.id == id {
			return m.name
		}
	}
	return id
}

func (a *app) chatBubble(i int) {
	m := a.ai.msgs[i]
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch m.role {
	case "user":
		ui.Row().Children(func() {
			ui.Spacer()
			// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(a.panelWidth * 0.8) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Gap(6), style.Padding(9, 12), style.Radius(radiusCard), style.Background(style.Palette.Text.Alpha(0.05)), style.MaxWidth(a.panelWidth*0.8)).Children(func() {
				attachRow(m.files, m.names, nil)
				ui.Text(m.text).Style(style.FontSize(13), style.LineHeight(1.55)).Selectable()
			})
		})
	case "error":
		// What failed stays said here, with the way to ask again.
		ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
			ui.Text(m.text).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.Grow(1), style.Shrink(1), style.MinWidth(0))
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if a.canRetryAI(i) && button("重试").Style(style.FontSize(11), style.Padding(1, 8)).Tooltip("把上一个问题再问一遍").Clicked() {
				a.later(a.retryAI)
			}
		})
	case "tool":
		ui.Text(m.text).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
	default:
		ui.Column().Style(style.Gap(8)).Children(func() {
			if m.text != "" {
				markdownView(m.text, 13)
				text := m.text
				ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
					button("复制").Style(style.FontSize(11), style.Padding(1, 8)).Tooltip("复制这段回复（Markdown）").OnClick(func() {
						a.plat.CopyText(text)
						a.tell("已复制")
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if a.canRetryAI(i) && button("重试").Style(style.FontSize(11), style.Padding(1, 8)).Tooltip("把上一个问题再问一遍，换一个回答").Clicked() {
						a.later(a.retryAI)
					}
				})
			}
			if m.proposal != nil {
				a.proposalCard(i)
			}
		})
	}
}

// canRetryAI tells whether the i-th message can be asked for again: the
// last of the conversation, with a question before it and nothing going on.
func (a *app) canRetryAI(i int) bool {
	ai := &a.ai
	if ai.busy || i != len(ai.msgs)-1 || ai.msgs[i].proposal != nil {
		return false
	}
	for j := i - 1; j >= 0; j-- {
		if ai.msgs[j].role == "user" {
			return true
		}
	}
	return false
}

// retryAI asks the last question again: what came after it goes, from
// what the model is sent too (left there, the model read the question,
// its answer and the question again), and it is sent as it was, with
// what was attached to it.
func (a *app) retryAI() {
	ai := &a.ai
	if ai.busy {
		return
	}
	for j := len(ai.msgs) - 1; j >= 0; j-- {
		m := ai.msgs[j]
		if m.role != "user" {
			continue
		}
		answered := slices.ContainsFunc(ai.msgs[j+1:], func(m chatMsg) bool { return m.role == "assistant" })
		ai.msgs = ai.msgs[:j]
		switch {
		case m.sent != nil:
			ai.claude, ai.ds = ai.claude[:min(m.sent.claude, len(ai.claude))], ai.ds[:min(m.sent.ds, len(ai.ds))]
			ai.answers = slices.Clone(m.sent.answers)
		case answered:
			// A conversation kept and opened: its turns were made anew, a
			// question one message and its answer another.
			if n := len(ai.claude); n >= 2 {
				ai.claude = ai.claude[:n-2]
			}
			if n := len(ai.ds); n >= 2 {
				ai.ds = ai.ds[:n-2]
			}
			ai.answers = nil
		}
		ai.draft, ai.attach = m.text, m.files
		a.aiSend()
		return
	}
}

func (a *app) proposalCard(i int) {
	m := &a.ai.msgs[i]
	p := m.proposal
	ui.Column().Style(style.Padding(10), style.Gap(6), style.Radius(10), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Text("建议的修改").Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if p.Summary != "" {
			ui.Text(p.Summary).Style(style.FontSize(13), style.FontWeight(style.Bold))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if nm := p.NewMap; nm != nil {
			lines := strings.Split(strings.TrimSpace(nm.Outline), "\n")
			if len(lines) > 12 {
				lines = append(lines[:12], fmt.Sprintf("…还有 %d 行", len(lines)-12))
			}
			ui.Text(strings.Join(lines, "\n")).Style(style.FontSize(12))
			ui.Text("应用后在「"+filepath.Base(a.currentFolder())+"」里新建并打开").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		}
		added := map[string]string{}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for j, op := range p.Operations {
			ui.Text(a.describeEdit(op, added)).Key(j).Style(style.FontSize(12))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if b := m.baseline; b != nil && m.state == proposalPending {
			ui.Text("应用后，代码基线更新到 "+baselineLabel(b)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		}
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch m.state {
		case proposalPending:
			ui.Row().Style(style.Gap(8)).Children(func() {
				inkButton("应用", true).OnClick(func() {
					a.answerProposal(i, true)
				})
				button("放弃").OnClick(func() {
					a.answerProposal(i, false)
				})
			})
		case proposalApplied:
			ui.Text("✓ "+m.result).Style(style.FontSize(12), style.TextColor(style.Palette.Success))
		case proposalDiscarded:
			ui.Text("已放弃").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		case proposalFailed:
			ui.Text("✕ "+m.result).Style(style.FontSize(12), style.TextColor(style.Palette.Danger))
		}
	})
}

// loadKeyDrafts fills the settings' fields from the provider chosen.
func (a *app) loadKeyDrafts() {
	if a.cfg.AIProvider == providerDeepSeek {
		a.ai.keyDraft, a.ai.baseDraft = a.cfg.DSKey, a.cfg.DSBaseURL
	} else {
		a.ai.keyDraft, a.ai.baseDraft = a.cfg.AIKey, a.cfg.AIBaseURL
	}
}

// aiSettings is the form of the provider, its API key, its model and the
// API's address.
func (a *app) aiSettings() {
	ai := &a.ai
	deepseek := a.cfg.AIProvider == providerDeepSeek
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.ScrollView().Key("ai-settings").Style(style.Grow(1), style.Gap(12)).Style(style.Padding(8, 16, 16)).Children(func() {
		provider := 0
		if deepseek {
			provider = 1
		}
		ui.Field("服务商", func() {
			ui.Row().Style(style.Width(style.Fill)).Children(func() {
				if i := segmented("ai-provider", "服务商", []string{"Claude", "DeepSeek"}, provider); i != provider {
					provider = i
					a.cfg.AIProvider = []string{providerClaude, providerDeepSeek}[provider]
					a.cfg.save()
					a.loadKeyDrafts()
				}
			})
		})
		models := aiModels
		envKey, placeholder, base := "ANTHROPIC_API_KEY", "sk-ant-…", "https://api.anthropic.com"
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if deepseek {
			models = deepseekModels
			envKey, placeholder, base = "DEEPSEEK_API_KEY", "sk-…", deepseekBaseURL
			ui.Text("使用深度求索的 DeepSeek 模型。在 platform.deepseek.com 创建 API Key，按用量付费。").
				Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		} else {
			ui.Text("使用 Anthropic 的 Claude 模型。在 console.anthropic.com 创建 API Key，按用量付费。").
				Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		}
		ui.Field("API Key", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep ai.keyDraft in a *ui.Signal and pass it
			ui.TextInput(&ai.keyDraft).Password(true).Placeholder(placeholder).Key("key" + a.cfg.AIProvider)
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ai.keyDraft == "" && os.Getenv(envKey) != "" {
			ui.Text("未填写时使用环境变量 "+envKey+"。").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		}
		names := make([]string, len(models))
		for i, m := range models {
			names[i] = m.name
		}
		current := providerModelName(a.cfg)
		if !slices.Contains(names, current) {
			// Kept in the settings and offered no more: the one chosen
			// still, and sent, until another is.
			names = append(names, current)
		}
		ui.Field("模型", func() {
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep current in a *ui.Signal and pass it
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.Select(&current, names).Key("model" + a.cfg.AIProvider).Label("模型").Changed() {
				for _, m := range models {
					if m.name == current {
						if deepseek {
							a.cfg.DSModel = m.id
						} else {
							a.cfg.AIModel = m.id
						}
						a.cfg.save()
					}
				}
			}
		})
		ui.Field("接口地址（可选）", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep ai.baseDraft in a *ui.Signal and pass it
			ui.TextInput(&ai.baseDraft).Placeholder(base).Key("base" + a.cfg.AIProvider)
		})
		ui.Text("使用代理或中转服务时填写，留空使用官方地址。").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		ui.Text("API Key 保存在本机的应用配置文件中（仅当前用户可读）。").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(ai.msgs) > 0 && ai.provider != a.cfg.AIProvider {
			ui.Text("换了服务商，下一条消息会开始新的对话。").Style(style.FontSize(12), style.TextColor(style.Palette.Warning))
		}
		ui.Row().Style(style.Gap(8)).Children(func() {
			// TODO(mygo 1.0): this handler changes a.cfg.DSKey, a.cfg.DSBaseURL, a.cfg.AIKey, a.cfg.AIBaseURL, ai.settings, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			inkButton("保存", true).OnClick(func() {
				key := strings.TrimSpace(ai.keyDraft)
				url := strings.TrimRight(strings.TrimSpace(ai.baseDraft), "/")
				if deepseek {
					a.cfg.DSKey, a.cfg.DSBaseURL = key, url
				} else {
					a.cfg.AIKey, a.cfg.AIBaseURL = key, url
				}
				a.cfg.save()
				ai.settings = false
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if providerKey(a.cfg) != "" && button("取消").Clicked() {
				ai.settings = false
			}
		})
	})
}

// aiScopes name what the AI sees of the map, and tell of it.
var aiScopes = []struct{ name, desc string }{
	{"本画布", "当前画布的全部主题"},
	{"选中主题", "选中的主题和它下面的分支"},
	{"全部画布", "这个文件的所有画布"},
	{"不带导图", "不发送导图，问别的或新建导图"},
}

// scopeChip is the small button by the message that chooses what the AI
// sees of the map, from a menu.
func (a *app) scopeChip() {
	ai := &a.ai
	chip := ui.Row().Key("ai-scope").Style(style.Gap(4), style.Padding(3, 8), style.Radius(999), style.Align(style.Center), style.NoShrink(true), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Cursor(style.CursorPointer)).Label("AI 范围").Tooltip("AI 能看到的内容：" + aiScopes[ai.scope].desc)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if chip.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		chip.Style(style.Background(style.Palette.SurfaceHover))
	} else {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		chip.Style(style.Background(style.Palette.Surface))
	}
	chip.Menu(func(m *ui.Menu) {
		for i, s := range aiScopes {
			if m.Item(s.name + "  ·  " + s.desc).Checked(ai.scope == i).Chosen() {
				ai.scope = i
			}
		}
	})
	chip.Children(func() {
		ic := iconMap
		if ai.scope == scopeNone {
			ic = iconText
		}
		glyph(ic, 12, style.Palette.TextMuted)
		ui.Text(aiScopes[ai.scope].name).Style(style.FontSize(11), style.TextColor(style.Palette.Text), style.NoWrap(true)).PassThrough(true)
		chevron(style.Palette.TextMuted)
	})
}
