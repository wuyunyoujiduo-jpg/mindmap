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
	defer wrote(inAI)
	c := ui.Current()
	a.switchChat()
	t := themeNow(c)
	ai := &a.ai
	panel := ui.Column().Key("ai").Style(style.Width(style.Fill), style.Height(style.Fill))
	panel.OnFileDrop(func(files []string) {
		a.addAttach(files)
		touch()
	})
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
			if len(ai.msgs) > 0 {
				iconButton(iconPlus, "新对话", "新对话", 28, !ai.busy).OnClick(func() {
					defer touch()
					if !ai.busy {
						a.newChat()
					}
				})
			}
			withMenu(iconButton(iconMore, "AI 菜单", "以前的对话、AI 设置", 28, !ai.busy), "ai-menu", func(m *ui.Menu) {
				a.chatsMenu(m)
				m.Separator()
				m.Item("AI 设置").OnClick(func() {
					defer wrote(inLib | inAI)
					defer touch()
					ai.settings = !ai.settings
					a.loadKeyDrafts()
				})
			})
			iconButton(iconClose, "关闭 AI 助手", "关闭 AI 助手", 28, true).OnClick(func() {
				defer wrote(inAI)
				a.aiOpen = false
			})
		})
		if ai.settings || providerKey(a.cfg) == "" {
			a.aiSettings()
			return
		}
		ui.ScrollView().Key("chat").Style(style.Grow(1), style.Gap(10)).TrackScroll(ai.scrollState()).Style(style.Padding(14, 16, 12)).Children(func() {
			defer wrote(inLib | inMemo)
			if len(ai.msgs) == 0 && a.aiOnProjects() {
				ui.Text("问问所有项目的事：AI 看得到每张导图的任务和进展，要细看哪张会自己去读。").
					Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
				ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
					sectionHeader("试着问").Style(style.Margin(0, 10, 4))
					for _, s := range []string{"这周哪些项目卡住了？", "接下来最该先做哪几件事？", "这周做完了什么？按项目说"} {
						listRow(iconSparkle, s).OnClick(func() {
							defer wrote(inLib | inAI)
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
				ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
					sectionHeader("常用").Style(style.Margin(0, 10, 4))
					for _, act := range a.collectActions() {
						listRow(act.icon, act.label).OnClick(func() {
							a.later(act.run)
						})
					}
					sectionHeader("试着问").Style(style.Margin(10, 10, 4))
					for _, s := range asks {
						listRow(iconSparkle, s).OnClick(func() {
							defer wrote(inLib | inAI)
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
					{iconMap, "从文本生成导图…", func() { defer wrote(inWindows); a.fromTextOpen = true }},
					{iconFolder, "从代码仓库生成架构…", a.askRepo},
				}
				ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
					sectionHeader("常用").Style(style.Margin(0, 10, 4))
					for _, act := range actions {
						listRow(act.icon, act.label).OnClick(func() {
							a.later(act.run)
						})
					}
					sectionHeader("试着问").Style(style.Margin(10, 10, 4))
					asks := []string{"总结这个画布的进展和风险", "给没有备注的功能补上实现要点"}
					if n, _ := a.selectedNode(); n != nil && ai.scope == scopeSubtree && strings.TrimSpace(n.Title) != "" {
						asks = topicAsks(n.Title)
					}
					for _, s := range asks {
						listRow(iconSparkle, s).OnClick(func() {
							defer wrote(inLib | inAI)
							ai.draft = s
							a.aiSend()
						})
					}
				})
			}
			for i := range ai.msgs {
				a.chatBubble(i)
			}
			if !ai.busy {
				stageOver("ai")
			}
			switch {
			case ai.busy && ai.streaming != "":
				// The answer as it is written, a caret after its last word:
				// the words coming are the sign that it goes on.
				markdownView(ai.streaming+" ▍", 13)
				ui.Link("停止", "").Style(style.FontSize(12)).OnClick(func() {
					defer touch()
					if ai.cancel != nil {
						ai.cancel()
					}
				})
			case ai.busy:
				// Before its first word: what it has read, and that it thinks.
				read := "读了收集里相关的资料"
				if a.aiOnProjects() {
					read = "看了所有项目的任务和进展"
				} else if !a.libOpen && a.path != "" {
					read = "读了「" + mapName(a.path) + "」里" + aiScopes[ai.scope].name + "的内容"
				}
				stageLines("ai", []string{read}, "思考中…")
				ui.Link("停止", "").Style(style.FontSize(12)).OnClick(func() {
					defer touch()
					if ai.cancel != nil {
						ai.cancel()
					}
				})
			}
		})
		ui.Column().Style(style.Padding(12, 16, 14)).Style(style.Gap(8), style.BorderColor(hairline(t)), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			defer wrote(inLib | inAI)
			if a.aiOnProjects() {
				ui.Text("基于所有项目的任务和进展对话；要改哪张导图，打开它再说").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			} else if a.libOpen {
				ui.Text("基于收集的资料对话；在导图里提问时也会检索它们").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
			}
			attachRow(ai.attach, nil, func(i int) {
				a.later(func() { defer wrote(inLib | inAI); ai.attach = slices.Delete(ai.attach, i, i+1) })
			})
			in := textAreaBase(&ai.draft).Lines(2, 6).Placeholder("问点什么，或让它帮你拆任务…").
				OnPaste(func(text string) bool { return text == "" && a.pasteAttach() }).Key("draft").Label("AI 消息").
				Style(style.Padding(10, 12), style.Radius(10), style.BorderWidth(1), style.BorderColor(hairline(t)), style.Background(style.Palette.Background), style.FontSize(13))

			if ai.focus {
				in.AutoFocus()
				ai.focus = false
			}
			// Return sends, as in chats; Shift+Return, the field's own, is
			// a new line. The field takes keys before shortcuts: its key
			// handler, which comes first, takes Return. A Return that ends
			// an input method's composition never reaches it.
			in.OnKey(func(ev ui.KeyEvent) bool {
				if ev.Key == ui.KeyEnter && (ev.Mods == 0 || ev.Mods == ui.Cmd) {
					a.later(a.aiSend)
					return true
				}
				return false
			})
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				iconButton(iconClip, "添加附件", "添加图片或文件（PDF、Word、文本、代码…）", 28, len(ai.attach) < aiAttachMax).OnClick(func() {
					defer wrote(inServices)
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
				// A phone's keyboard may hold the last word still, which
				// the views do not show till it is given (fieldsBefore):
				// the key takes a tap there with no words seen, keeps the
				// focus and takes them (commitTyping), as 记下 does.
				inkButton("发送", !ai.busy && (strings.TrimSpace(ai.draft) != "" || len(ai.attach) > 0 || onPhone)).KeepFocus().OnClick(func() {
					defer wrote(inLib | inAI)
					commitTyping(&ai.draft)
					a.later(a.aiSend)
				})
			})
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
	switch m.role {
	case "user":
		ui.Row().Children(func() {
			ui.Spacer()
			ui.Column().Style(style.Gap(6), style.Padding(9, 12), style.Radius(radiusCard), style.Background(style.Palette.Text.Alpha(0.05)), style.MaxWidth(a.panelWidth*0.8)).Children(func() {
				attachRow(m.files, m.names, nil)
				ui.Text(m.text).Style(style.FontSize(13), style.LineHeight(1.55)).Selectable()
			})
		})
	case "error":
		// What failed stays said here, with the way to ask again.
		ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
			ui.Text(m.text).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.Grow(1), style.Shrink(1), style.MinWidth(0))
			if a.canRetryAI(i) {
				textKey("重试", "重试", "把上一个问题再问一遍").OnClick(func() {
					defer touch()
					a.later(a.retryAI)
				})
			}
		})
	case "tool": // what the AI looked at: a faint mark, as a log's line (0.116.2: no emoji)
		ui.Row().Style(style.Gap(6), style.Align(style.Start)).Children(func() {
			mono(ui.Text("›")).Style(style.FontSize(12), style.TextColor(faint(themeNow(ui.Current()))))
			ui.Text(m.text).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.Shrink(1), style.MinWidth(0))
		})
	default:
		ui.Column().Style(style.Gap(8)).Children(func() {
			if m.text != "" {
				markdownView(m.text, 13)
				text := m.text
				// Quiet words under the answer, not keys with a face: what
				// is done to it, now and then (0.118.3).
				ui.Row().Style(style.Gap(0), style.Align(style.Center), style.Margin(-4, 0, 0, -12)).Children(func() {
					textKey("复制", "复制", "复制这段回复（Markdown）").OnClick(func() {
						defer wrote(inServices)
						a.plat.CopyText(text)
						a.tell("已复制")
					})
					if a.canRetryAI(i) {
						textKey("重试", "重试", "把上一个问题再问一遍，换一个回答").OnClick(func() {
							defer touch()
							a.later(a.retryAI)
						})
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
	defer wrote(inAI)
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
	defer wrote(inLib | inAI)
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
	defer wrote(inAI)
	m := &a.ai.msgs[i]
	p := m.proposal
	ui.Column().Style(style.Padding(10), style.Gap(6), style.Radius(10), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Text("建议的修改").Style(style.FontSize(11), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
		if p.Summary != "" {
			ui.Text(p.Summary).Style(style.FontSize(13), style.FontWeight(style.Bold))
		}
		if nm := p.NewMap; nm != nil {
			lines := strings.Split(strings.TrimSpace(nm.Outline), "\n")
			if len(lines) > 12 {
				lines = append(lines[:12], fmt.Sprintf("…还有 %d 行", len(lines)-12))
			}
			ui.Text(strings.Join(lines, "\n")).Style(style.FontSize(12))
			ui.Text("应用后在「"+filepath.Base(a.currentFolder())+"」里新建并打开").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		}
		added := map[string]string{}
		for j, op := range p.Operations {
			ui.Text(a.describeEdit(op, added)).Key(j).Style(style.FontSize(12))
		}
		if b := m.baseline; b != nil && m.state == proposalPending {
			ui.Text("应用后，代码基线更新到 "+baselineLabel(b)).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		}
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
	defer wrote(inAI)
	if a.cfg.AIProvider == providerDeepSeek {
		a.ai.keyDraft, a.ai.baseDraft = a.cfg.DSKey, a.cfg.DSBaseURL
	} else {
		a.ai.keyDraft, a.ai.baseDraft = a.cfg.AIKey, a.cfg.AIBaseURL
	}
}

// aiSettings is the form of the provider, its API key, its model and the
// API's address.
func (a *app) aiSettings() {
	defer wrote(inAI)
	ai := &a.ai
	deepseek := a.cfg.AIProvider == providerDeepSeek
	scrollView().Key("ai-settings").Style(style.Grow(1), style.Gap(12)).Style(style.Padding(8, 16, 16)).Children(func() {
		provider := 0
		if deepseek {
			provider = 1
		}
		ui.Field("服务商", func() {
			ui.Row().Style(style.Width(style.Fill)).Children(func() {
				defer wrote(inCfg)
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
			defer wrote(inLib | inAI)
			asTyped(textInput(&ai.keyDraft)).Password(true).Placeholder(placeholder).Key("key" + a.cfg.AIProvider)
		})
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
			chosen := ui.NewSignal(current)
			ui.Select(chosen, names).Key("model" + a.cfg.AIProvider).Label("模型").OnChange(func() {
				defer wrote(inCfg | inLib)
				defer touch()
				current := chosen.Peek()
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
			})
		})
		ui.Field("接口地址（可选）", func() {
			defer wrote(inLib | inAI)
			asTyped(textInput(&ai.baseDraft)).Keyboard(ui.KeyboardURL).Placeholder(base).Key("base" + a.cfg.AIProvider)
		})
		ui.Text("使用代理或中转服务时填写，留空使用官方地址。").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		ui.Text("API Key 保存在本机的应用配置文件中（仅当前用户可读）。").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
		if len(ai.msgs) > 0 && ai.provider != a.cfg.AIProvider {
			ui.Text("换了服务商，下一条消息会开始新的对话。").Style(style.FontSize(12), style.TextColor(style.Palette.Warning))
		}
		ui.Row().Style(style.Gap(8)).Children(func() {
			inkButton("保存", true).OnClick(func() {
				defer wrote(inCfg | inLib | inAI)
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
			if providerKey(a.cfg) != "" {
				button("取消").OnClick(func() {
					defer wrote(inLib | inAI)
					defer touch()
					ai.settings = false
				})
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
	defer wrote(inAI)
	ai := &a.ai
	chip := ui.Row().Key("ai-scope").Style(style.Gap(4), style.Padding(3, 8), style.Radius(999), style.Align(style.Center), style.NoShrink(true), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Cursor(style.CursorPointer)).Label("AI 范围").Tooltip("AI 能看到的内容：" + aiScopes[ai.scope].desc)
	chip.Style(style.Background(style.Palette.Surface), style.Hover(style.Background(style.Palette.SurfaceHover)))
	withMenu(chip, "ai-scope", func(m *ui.Menu) {
		for i, s := range aiScopes {
			m.Item(s.name + "  ·  " + s.desc).Checked(ai.scope == i).OnClick(func() {
				defer wrote(inLib | inAI)
				defer touch()
				ai.scope = i
			})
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
