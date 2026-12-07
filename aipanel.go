package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// aiPanel is what the AI's window holds (aiFloat in view.go, floating at
// the window's foot on the right, over whatever page shows): the
// conversation, a field to write in, and the settings.
func (a *app) aiPanel(c *ui.Context) {
	a.switchChat()
	t := c.Theme()
	ai := &a.ai
	panel := ui.Column(c.Key("ai")).Fill()
	if files := panel.DroppedFiles(); len(files) > 0 {
		a.later(func() { a.addAttach(files) })
	}
	panel.Children(func() {
		ui.Row(c.Key("ai-head")).Height(toolbarHeight).Padding(0, 10, 0, 16).Gap(6).AlignItems(ui.Center).Shrink(0).
			BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).DragWindow().Children(func() {
			ui.Box(c).Size(16, 16).Draw(func(p *ui.Painter, r ui.Rect) { drawIcon(p, r, 14, iconSparkle, t.Accent) })
			ui.Text(c, "问 AI").FontSize(textBody).FontWeight(700)
			about := "收集"
			if a.aiOnProjects() {
				about = "所有项目"
			} else if !a.libOpen && a.doc != nil {
				about = "「" + mapName(a.path) + "」"
				if n, _ := a.selectedNode(); n != nil && ai.scope == scopeSubtree && n != a.doc.Root {
					about = "「" + n.Title + "」"
				}
			}
			ui.Text(c, "· 关于"+about).FontSize(textSmall).TextColor(t.TextMuted).SingleLine().Grow(1).Shrink(1).MinWidth(0)
			if len(ai.msgs) > 0 && iconButton(c, iconPlus, "新对话", "新对话", 28, !ai.busy).Clicked() && !ai.busy {
				a.newChat()
			}
			iconButton(c, iconMore, "AI 菜单", "以前的对话、AI 设置", 28, !ai.busy).Menu(func(m *ui.Menu) {
				a.chatsMenu(m)
				m.Separator()
				if m.Item("AI 设置").Chosen() {
					ai.settings = !ai.settings
					a.loadKeyDrafts()
				}
			})
			if iconButton(c, iconClose, "关闭 AI 助手", "关闭 AI 助手", 28, true).Clicked() {
				a.aiOpen = false
			}
		})
		if ai.settings || providerKey(a.cfg) == "" {
			a.aiSettings(c)
			return
		}
		ui.Scroll(c.Key("chat")).Grow(1).TrackScroll(&ai.scroll).Padding(14, 16, 12).Gap(10).Children(func() {
			if len(ai.msgs) == 0 && a.aiOnProjects() {
				ui.Text(c, "问问所有项目的事：AI 看得到每张导图的任务和进展，要细看哪张会自己去读。").
					FontSize(12).TextColor(t.TextMuted).Wrap()
				ui.Column(c).Gap(2).Margin(4, -6, 0).Children(func() {
					sectionHeader(c, "试着问").Margin(0, 10, 4)
					for _, s := range []string{"这周哪些项目卡住了？", "接下来最该先做哪几件事？", "这周做完了什么？按项目说"} {
						if listRow(c.Key(s), iconSparkle, s).Clicked() {
							ai.draft = s
							a.aiSend()
						}
					}
				})
			} else if len(ai.msgs) == 0 && a.libOpen {
				ui.Text(c, "问问收集里的内容：AI 会先在本地检索相关资料，再根据它们回答，并说明依据的是哪几条。").
					FontSize(12).TextColor(t.TextMuted).Wrap()
				asks := []string{"我最近收藏了哪些资料？按主题归纳一下", "收集里有哪些值得深入看的内容？"}
				if clip := a.lib.Find(a.libSel); clip != nil {
					asks = append([]string{"总结选中的这条资料，并找找收集里相关的内容"}, asks...)
				}
				ui.Column(c).Gap(2).Margin(4, -6, 0).Children(func() {
					sectionHeader(c, "常用").Margin(0, 10, 4)
					for _, act := range a.collectActions() {
						if listRow(c.Key(act.label), act.icon, act.label).Clicked() {
							a.later(act.run)
						}
					}
					sectionHeader(c, "试着问").Margin(10, 10, 4)
					for _, s := range asks {
						if listRow(c.Key(s), iconSparkle, s).Clicked() {
							ai.draft = s
							a.aiSend()
						}
					}
				})
			} else if len(ai.msgs) == 0 {
				ui.Text(c, "问问导图里的内容，或让 AI 帮你整理、拆分任务、补充备注。AI 提出的修改要你确认后才会应用。").
					FontSize(12).TextColor(t.TextMuted).Wrap()
				actions := []aiAction{
					{iconPencil, "生成本周周报", func() { a.aiReport(7) }},
					{iconPencil, "生成今天的日报", func() { a.aiReport(1) }},
					{iconTarget, "风险扫描", a.aiRiskScan},
					{iconCheck, "把选中的主题拆解成任务", a.aiBreakDown},
					{iconMap, "从文本生成导图…", func() { a.fromTextOpen = true }},
					{iconFolder, "从代码仓库生成架构…", a.askRepo},
				}
				ui.Column(c).Gap(2).Margin(4, -6, 0).Children(func() {
					sectionHeader(c, "常用").Margin(0, 10, 4)
					for _, act := range actions {
						if listRow(c, act.icon, act.label).Clicked() {
							a.later(act.run)
						}
					}
					sectionHeader(c, "试着问").Margin(10, 10, 4)
					asks := []string{"总结这个画布的进展和风险", "给没有备注的功能补上实现要点"}
					if n, _ := a.selectedNode(); n != nil && ai.scope == scopeSubtree && strings.TrimSpace(n.Title) != "" {
						asks = topicAsks(n.Title)
					}
					for _, s := range asks {
						if listRow(c, iconSparkle, s).Clicked() {
							ai.draft = s
							a.aiSend()
						}
					}
				})
			}
			for i := range ai.msgs {
				a.chatBubble(c.Key(i), i)
			}
			if !ai.busy {
				stageOver("ai")
			}
			switch {
			case ai.busy && ai.streaming != "":
				// The answer as it is written, a caret after its last word:
				// the words coming are the sign that it goes on.
				markdownView(c.Key("streaming"), ai.streaming+" ▍", 13)
				if ui.Link(c, "停止", "").FontSize(12).Clicked() && ai.cancel != nil {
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
				stageLines(c, "ai", []string{read}, "思考中…")
				if ui.Link(c, "停止", "").FontSize(12).Clicked() && ai.cancel != nil {
					ai.cancel()
				}
			}
		})
		ui.Column(c).Padding(12, 16, 14).Gap(8).BorderWidth(1, 0, 0, 0).BorderColor(hairline(t)).Children(func() {
			if a.aiOnProjects() {
				ui.Text(c, "基于所有项目的任务和进展对话；要改哪张导图，打开它再说").FontSize(11).TextColor(t.TextMuted)
			} else if a.libOpen {
				ui.Text(c, "基于收集的资料对话；在导图里提问时也会检索它们").FontSize(11).TextColor(t.TextMuted)
			}
			attachRow(c, ai.attach, nil, func(i int) {
				a.later(func() { ai.attach = slices.Delete(ai.attach, i, i+1) })
			})
			in := ui.TextAreaBase(c.Key("draft"), &ai.draft).Lines(2, 6).Placeholder("问点什么，或让它帮你拆任务…").Label("AI 消息").
				Padding(10, 12).Radius(10).Border(1, hairline(t)).Background(t.Background).FontSize(13).
				OnPaste(func(text string) bool { return text == "" && a.pasteAttach() })
			if ai.focus {
				in.Focus()
				ai.focus = false
			}
			// Return sends, as in chats; Shift+Return, the field's own, is
			// a new line. The field takes keys before shortcuts: its key
			// handler, which comes first, takes Return. A Return that ends
			// an input method's composition never reaches it.
			send := false
			in.HandleInput(func(ev ui.InputEvent) bool {
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEnter && (ev.Mods == 0 || ev.Mods == ui.Cmd) {
					a.later(a.aiSend)
					return true
				}
				return false
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if iconButton(c, iconClip, "添加附件", "添加图片或文件（PDF、Word、文本、代码…）", 28, len(ai.attach) < aiAttachMax).Clicked() {
					a.plat.OpenFile("添加附件", aiAttachExts, func(path string) {
						if path != "" {
							a.addAttach([]string{path})
						}
					})
				}
				if !a.libOpen {
					a.scopeChip(c)
				}
				model, _, _ := strings.Cut(providerModelName(a.cfg), "（")
				ui.Text(c, "用 "+model).FontSize(11).TextColor(t.TextMuted).SingleLine().Ellipsis("…").Grow(1).Shrink(1).MinWidth(0).
					Tooltip("用设置里配置的模型：" + providerModelName(a.cfg) + "（在 AI 设置里更换）")
				if inkButton(c, "发送", !ai.busy && (strings.TrimSpace(ai.draft) != "" || len(ai.attach) > 0)).Clicked() {
					send = true
				}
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

func (a *app) chatBubble(c *ui.Context, i int) {
	t := c.Theme()
	m := a.ai.msgs[i]
	switch m.role {
	case "user":
		ui.Row(c).Children(func() {
			ui.Spacer(c)
			ui.Column(c).Gap(6).Padding(9, 12).Radius(radiusCard).Background(t.Text.Alpha(0.05)).MaxWidth(a.panelWidth * 0.8).Children(func() {
				attachRow(c, m.files, m.names, nil)
				ui.Text(c, m.text).FontSize(13).LineHeight(1.55).Wrap().Selectable()
			})
		})
	case "error":
		// What failed stays said here, with the way to ask again.
		ui.Row(c).Gap(8).AlignItems(ui.Center).FillWidth().Children(func() {
			ui.Text(c, m.text).FontSize(12).TextColor(t.Danger).Wrap().Grow(1).Shrink(1).MinWidth(0)
			if a.canRetryAI(i) && button(c, "重试").FontSize(11).Padding(1, 8).Tooltip("把上一个问题再问一遍").Clicked() {
				a.later(a.retryAI)
			}
		})
	case "tool":
		ui.Text(c, m.text).FontSize(12).TextColor(t.TextMuted).Wrap()
	default:
		ui.Column(c).Gap(8).Children(func() {
			if m.text != "" {
				markdownView(c, m.text, 13)
				text := m.text
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if button(c, "复制").FontSize(11).Padding(1, 8).Tooltip("复制这段回复（Markdown）").Clicked() {
						a.plat.CopyText(text)
						a.tell("已复制")
					}
					if a.canRetryAI(i) && button(c, "重试").FontSize(11).Padding(1, 8).Tooltip("把上一个问题再问一遍，换一个回答").Clicked() {
						a.later(a.retryAI)
					}
				})
			}
			if m.proposal != nil {
				a.proposalCard(c, i)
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

func (a *app) proposalCard(c *ui.Context, i int) {
	t := c.Theme()
	m := &a.ai.msgs[i]
	p := m.proposal
	ui.Column(c).Padding(10).Gap(6).Radius(10).Background(t.Background).Border(1, t.Border).Children(func() {
		ui.Text(c, "建议的修改").FontSize(11).Bold().TextColor(t.TextMuted)
		if p.Summary != "" {
			ui.Text(c, p.Summary).FontSize(13).Bold().Wrap()
		}
		if nm := p.NewMap; nm != nil {
			lines := strings.Split(strings.TrimSpace(nm.Outline), "\n")
			if len(lines) > 12 {
				lines = append(lines[:12], fmt.Sprintf("…还有 %d 行", len(lines)-12))
			}
			ui.Text(c, strings.Join(lines, "\n")).FontSize(12).Wrap()
			ui.Text(c, "应用后在「"+filepath.Base(a.currentFolder())+"」里新建并打开").FontSize(11).TextColor(t.TextMuted).Wrap()
		}
		added := map[string]string{}
		for j, op := range p.Operations {
			ui.Text(c.Key(j), a.describeEdit(op, added)).FontSize(12).Wrap()
		}
		if b := m.baseline; b != nil && m.state == proposalPending {
			ui.Text(c, "应用后，代码基线更新到 "+baselineLabel(b)).FontSize(11).TextColor(t.TextMuted).Wrap()
		}
		switch m.state {
		case proposalPending:
			ui.Row(c).Gap(8).Children(func() {
				if inkButton(c, "应用", true).Clicked() {
					a.answerProposal(i, true)
				}
				if button(c, "放弃").Clicked() {
					a.answerProposal(i, false)
				}
			})
		case proposalApplied:
			ui.Text(c, "✓ "+m.result).FontSize(12).TextColor(t.Success)
		case proposalDiscarded:
			ui.Text(c, "已放弃").FontSize(12).TextColor(t.TextMuted)
		case proposalFailed:
			ui.Text(c, "✕ "+m.result).FontSize(12).TextColor(t.Danger).Wrap()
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
func (a *app) aiSettings(c *ui.Context) {
	t := c.Theme()
	ai := &a.ai
	deepseek := a.cfg.AIProvider == providerDeepSeek
	ui.Scroll(c.Key("ai-settings")).Grow(1).Padding(8, 16, 16).Gap(12).Children(func() {
		provider := 0
		if deepseek {
			provider = 1
		}
		ui.Field(c, "服务商", func() {
			ui.Row(c).FillWidth().Children(func() {
				if i := segmented(c, "ai-provider", "服务商", []string{"Claude", "DeepSeek"}, provider); i != provider {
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
			ui.Text(c, "使用深度求索的 DeepSeek 模型。在 platform.deepseek.com 创建 API Key，按用量付费。").
				FontSize(12).TextColor(t.TextMuted).Wrap()
		} else {
			ui.Text(c, "使用 Anthropic 的 Claude 模型。在 console.anthropic.com 创建 API Key，按用量付费。").
				FontSize(12).TextColor(t.TextMuted).Wrap()
		}
		ui.Field(c, "API Key", func() {
			ui.TextInput(c.Key("key"+a.cfg.AIProvider), &ai.keyDraft).Password().Placeholder(placeholder)
		})
		if ai.keyDraft == "" && os.Getenv(envKey) != "" {
			ui.Text(c, "未填写时使用环境变量 "+envKey+"。").FontSize(12).TextColor(t.TextMuted)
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
		ui.Field(c, "模型", func() {
			if ui.Select(c.Key("model"+a.cfg.AIProvider), &current, names).Label("模型").Changed() {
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
		ui.Field(c, "接口地址（可选）", func() {
			ui.TextInput(c.Key("base"+a.cfg.AIProvider), &ai.baseDraft).Placeholder(base)
		})
		ui.Text(c, "使用代理或中转服务时填写，留空使用官方地址。").FontSize(12).TextColor(t.TextMuted)
		ui.Text(c, "API Key 保存在本机的应用配置文件中（仅当前用户可读）。").FontSize(12).TextColor(t.TextMuted).Wrap()
		if len(ai.msgs) > 0 && ai.provider != a.cfg.AIProvider {
			ui.Text(c, "换了服务商，下一条消息会开始新的对话。").FontSize(12).TextColor(t.Warning).Wrap()
		}
		ui.Row(c).Gap(8).Children(func() {
			if inkButton(c, "保存", true).Clicked() {
				key := strings.TrimSpace(ai.keyDraft)
				url := strings.TrimRight(strings.TrimSpace(ai.baseDraft), "/")
				if deepseek {
					a.cfg.DSKey, a.cfg.DSBaseURL = key, url
				} else {
					a.cfg.AIKey, a.cfg.AIBaseURL = key, url
				}
				a.cfg.save()
				ai.settings = false
			}
			if providerKey(a.cfg) != "" && button(c, "取消").Clicked() {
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
func (a *app) scopeChip(c *ui.Context) {
	t := c.Theme()
	ai := &a.ai
	chip := ui.Row(c.Key("ai-scope")).Gap(4).Padding(3, 8).Radius(999).AlignItems(ui.Center).Shrink(0).Border(1, t.Border).
		Cursor(ui.CursorPointer).Label("AI 范围").Tooltip("AI 能看到的内容：" + aiScopes[ai.scope].desc)
	if chip.Hovered() {
		chip.Background(t.SurfaceHover)
	} else {
		chip.Background(t.Surface)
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
		glyph(c, ic, 12, t.TextMuted)
		ui.Text(c, aiScopes[ai.scope].name).FontSize(11).TextColor(t.Text).NoWrap().PassThrough()
		chevron(c, t.TextMuted)
	})
}
