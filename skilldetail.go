package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/skills"
)

// skillsSheet is the column at the page's right: the skill chosen.
func (a *app) skillsSheet(c *ui.Context) {
	r := a.skills.report
	if r == nil {
		return
	}
	if e := r.Entry(a.skills.sel); e != nil {
		sheet(c, "skill-sheet", 380, func() { a.skills.sel = "" }, func() { a.skillDetail(c, e) })
	}
}

// skillDetail is a skill chosen: what it is, the tools it is in, where it
// stands, its SKILL.md and files, and what can be done with it.
func (a *app) skillDetail(c *ui.Context, e *skills.Entry) {
	t := c.Theme()
	r := a.skills.report
	env := a.skills.env
	if !a.barOpen && !a.skills.diffOn && c.Shortcut(0, ui.KeyEscape) {
		if c.FocusTakesText() {
			a.escLeave = true
		} else {
			a.skills.sel = ""
		}
	}
	a.escRest(c)
	ui.Scroll(c.Key("skill-detail:" + e.Key)).Grow(1).Basis(0).MinHeight(0).FillWidth().Children(func() {
		ui.Column(c).Padding(20, 22, 32).Gap(6).FillWidth().Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).FillWidth().Children(func() {
				ui.Text(c, e.Name).Font("monospace").FontSize(17).FontWeight(700).Wrap().Grow(1).Shrink(1).Basis(0).MinWidth(0).Selectable()
				more := iconButton(c, iconMore, "操作 "+e.Name, "在编辑器中打开、引用到导图、停用、删除…", 28, true)
				more.Menu(func(m *ui.Menu) { a.skillMenu(m, e) })
				if iconButton(c, iconClose, "关闭", "关闭（Esc）", 28, true).Clicked() {
					a.skills.sel = ""
				}
			})
			ui.Text(c, cmpOr(e.About, "没有说明。")).FontSize(textSmall+0.5).TextColor(ink2(t)).LineHeight(1.5).Wrap().Margin(4, 0, 0)
			where := "全局"
			switch e.Scope {
			case skills.Plugin:
				where = "插件 " + e.Plugin
			case skills.Bundled:
				where = "工具自带"
				if tl, ok := r.Tool(e.By); ok {
					where = tl.Name + " 自带"
				}
			}
			meta := where
			if len(e.Copies) > 0 {
				meta += fmt.Sprintf(" · 30 天用过 %d 次", e.Used)
			}
			meta += fmt.Sprintf(" · 说明 %d 字", utf8.RuneCountInString(e.Description))
			ui.Text(c, meta).FontSize(textCaption).TextColor(t.TextMuted).Margin(0, 0, 8)
			a.skillWarnings(c, e)
			a.skillNotes(c, e)
			if !(len(e.Copies) == 0 && len(e.Others) > 0) {
				a.skillCopies(c, e)
			}
			a.skillUses(c, e)
			if e.Stored {
				ui.Column(c.Key("other-computers")).Gap(8).FillWidth().Margin(14, 0, 0).Children(func() {
					ui.Text(c, "别的电脑").FontSize(textSmall).FontWeight(700)
					say := "在设置的「同步」里打开 GitHub 同步，技能就会跟着导图到别的电脑，那边一点就能链接上。"
					if a.cfg.SyncRepo != "" {
						say = "跟着导图同步到 GitHub。别的电脑上的链接由那台自己建，打开 AI 技能就能一点链接上。"
					}
					ui.Text(c, say).FontSize(textCaption).TextColor(t.TextMuted).LineHeight(1.5).Wrap()
				})
			}
			if e.Dir != "" {
				a.skillFile(c, e)
			}
			// What is done to it, at its foot.
			ui.Row(c.Key("acts")).Gap(6).GapY(6).Wrap().FillWidth().Margin(18, 0, 0).Padding(14, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(hairline(t)).Children(func() {
				if e.Dir != "" {
					if textKey(c, "在编辑器中打开", "在编辑器中打开 SKILL.md", "").Clicked() {
						a.plat.OpenPath(filepath.Join(e.Dir, "SKILL.md"))
					}
					if textKey(c, revealWord(), revealWord()+"这个技能", "").Clicked() {
						a.plat.ShowInFolder(e.Dir)
					}
				}
				if mark, ok := skillMarkOffer(e); ok && textKey(c, mark, mark+" "+e.Name, "").Clicked() {
					a.later(func() { a.skillMarkOwn(e, e.Scope != skills.Bundled) })
				}
				if e.Scope == skills.Plugin {
					if tl, ok := r.Tool(firstTool(e)); ok && textKey(c, "复制成自己的", "复制成自己的", "复制到 MyMind，作为全局技能链接到 "+tl.Name).Clicked() {
						a.later(func() {
							a.skillDo("已复制成自己的 "+e.Name, func() (skills.Undo, error) { return skills.CopyOwn(env, e, tl) })
						})
					}
				}
				if e.ReadOnly() {
					return
				}
				if skillGivable(e) && textKey(c, "其实是工具自带的", "其实是工具自带的", "放回工具的文件夹，以后只显示、不处理").Clicked() {
					a.later(func() { a.skillGiveBack(e, true) })
				}
				if e.Disabled && textKey(c, "启用", "启用 "+e.Name, "放回 ~/.agents/skills").Clicked() {
					a.later(func() { a.skillEnable(e) })
				}
				if e.Stored && !e.Disabled && textKey(c, "停用", "停用 "+e.Name, "拿掉各处的链接，文件移到哪个工具都读不到的地方").Clicked() {
					a.later(func() { a.skillDisable(e) })
				}
				del := ui.Box(c.Key("del")).Height(28).Padding(0, 12).Radius(radiusPill).Center().Cursor(ui.CursorPointer).Label("删除 " + e.Name).
					Background(t.Danger.Alpha(0))
				hoverLook(del)
				if del.Hovered() {
					del.Background(t.Danger.Alpha(0.09))
				}
				if press(del, 0.96).Clicked() {
					a.later(func() { a.skillDelete(e) })
				}
				del.Children(func() { ui.Text(c, "删除").FontSize(textSmall).TextColor(t.Danger).NoWrap().PassThrough() })
			})
		})
	})
	if d := a.skills.diff; d != nil && d.key == e.Key {
		a.skillDiffView(c, e, d)
	}
}

func firstTool(e *skills.Entry) string {
	for id := range e.Copies {
		return id
	}
	return ""
}

// warnBlock is what is wrong, on the danger's tint, and what mends it.
func warnBlock(c *ui.Context, key string, lines []string, act func()) {
	t := c.Theme()
	ui.Column(c.Key("warn:"+key)).Gap(8).FillWidth().Margin(0, 0, 8).Children(func() {
		ui.Column(c).Padding(10, 12).Gap(6).Radius(radiusCard).FillWidth().Background(t.Danger.Alpha(0.08)).Children(func() {
			for i, l := range lines {
				ui.Row(c.Key(i)).Gap(8).AlignItems(ui.Start).FillWidth().Children(func() {
					ui.Box(c).Size(6, 6).Radius(3).Background(t.Danger).Margin(7, 0, 0).Shrink(0)
					ui.Text(c, l).FontSize(textSmall).LineHeight(1.5).Wrap().Grow(1).Shrink(1).Basis(0).MinWidth(0)
				})
			}
		})
		if act != nil {
			ui.Row(c).Gap(6).Children(act)
		}
	})
}

// skillWarnings is what is wrong with a skill.
func (a *app) skillWarnings(c *ui.Context, e *skills.Entry) {
	env := a.skills.env
	r := a.skills.report
	if e.ReadOnly() {
		return // another's to mend: its notes say whose
	}
	if len(e.Issues) > 0 {
		warnBlock(c, "issues", e.Issues, nil)
	}
	for _, tl := range r.Tools {
		cp := e.Copies[tl.ID]
		if cp == nil {
			continue
		}
		if cp.State == skills.Dangling {
			warnBlock(c, "gone:"+tl.ID, []string{tl.Name + " 里的链接指向 " + tildePath(cp.Target, env.Home) + "，那里没有了。"}, func() {
				if accentButton(c, "拿掉这个链接", "拿掉 "+tl.Name+" 里的链接").Clicked() {
					a.later(func() {
						a.skillDo("已拿掉 "+tl.Name+" 里的链接", func() (skills.Undo, error) { return skills.Forget(e, tl.ID) })
					})
				}
			})
		}
	}
	if e.Secret {
		say := "这个技能的文件里有一串像密钥的字。"
		if e.Stored {
			say += "它在 MyMind 里，会跟着导图同步到 GitHub：挪到环境变量里更稳妥。"
		} else {
			say += "收进 MyMind 之前先挪到环境变量里，不然会跟着导图同步到 GitHub。"
		}
		warnBlock(c, "secret", []string{say}, nil)
	}
}

// skillNotes says what a plugin's, another computer's or a tool's own
// skill is, and the next thing to do with it.
func (a *app) skillNotes(c *ui.Context, e *skills.Entry) {
	t := c.Theme()
	env := a.skills.env
	r := a.skills.report
	note := func(key, text string, act func()) {
		ui.Column(c.Key("note:"+key)).Gap(10).FillWidth().Margin(0, 0, 8).Children(func() {
			raise(ui.Box(c.Key("block")).Padding(10, 12).Radius(radiusCard).FillWidth(), t).Children(func() {
				ui.Text(c, text).FontSize(textSmall).TextColor(ink2(t)).LineHeight(1.5).Wrap()
			})
			if act != nil {
				ui.Row(c).Gap(6).Children(act)
			}
		})
	}
	switch {
	case e.Scope == skills.Plugin:
		note("plugin", "由插件 "+e.Plugin+" 装上和更新。要停用就停用整个插件；要改它，先复制成一份自己的。", nil)
	case e.Scope == skills.Bundled:
		tool := "工具"
		if tl, ok := r.Tool(e.By); ok {
			tool = tl.Name
		}
		why := "在 " + tool + " 放自带技能的地方"
		if e.Marked {
			why = "你标的"
		} else if !strings.HasPrefix(e.Key, "b/") {
			why = "它指向 " + tool + " 的安装目录"
		}
		note("bundled", "装 "+tool+" 时带的（"+why+"），由 "+tool+" 自己更新。改了会在它更新时被盖掉，换成链接也可能被它换回来，所以这里只显示、不处理，有什么问题也不提示。不想用它，在 "+tool+" 里关掉。", nil)
	case len(e.Copies) == 0 && len(e.Others) > 0:
		var where []string
		for m, ts := range e.Others {
			var names []string
			for _, id := range ts {
				if tl, ok := r.Tool(id); ok {
					names = append(names, tl.Name)
				} else {
					names = append(names, id)
				}
			}
			where = append(where, m+" 上链接在 "+strings.Join(names, "、"))
		}
		slices.Sort(where)
		note("others", "在别的电脑上收进了 MyMind，随导图同步过来了："+strings.Join(where, "；")+"。", func() {
			if accentButton(c, "在这台链接上", "在这台电脑的工具里链接上").Clicked() {
				a.later(func() {
					a.skillDo("已在这台链接上 "+e.Name, func() (skills.Undo, error) { return skills.InstallHere(env, e, r.Tools) })
				})
			}
		})
	case e.Disabled:
		note("off", "停用了：文件在 ~/.agents/.mymind/disabled，哪个工具都读不到。点「启用」，或打开下面一个工具的开关，就能再用。", nil)
	case !e.Stored:
		var in []string
		owner := ""
		for _, tl := range r.Tools {
			if cp := e.Copies[tl.ID]; cp != nil && cp.State == skills.Own {
				in = append(in, tl.Name)
				if owner == "" {
					owner = tl.ID
				}
			}
		}
		if owner == "" {
			return
		}
		note("own", "只在 "+strings.Join(in, "、")+" 里有，是它自己的一份。收进 MyMind：文件搬到 MyMind 的技能目录里，原处换成链接，用起来和现在一样；之后可以一键链接到别的工具，也会跟着导图同步到别的电脑。", func() {
			if e.Secret {
				ui.Text(c, "先把密钥挪走再收进来").FontSize(textCaption).TextColor(t.Danger)
				return
			}
			if accentButton(c, "收进 MyMind", "收进 MyMind").Clicked() {
				a.later(func() {
					a.skillDo("已收进 MyMind："+e.Name, func() (skills.Undo, error) { return skills.Adopt(env, e, owner) })
				})
			}
		})
	}
}

// skillCopies is the tools a skill is in: a switch each, for one MyMind
// has, which links it there or takes the link out.
func (a *app) skillCopies(c *ui.Context, e *skills.Entry) {
	t := c.Theme()
	env := a.skills.env
	r := a.skills.report
	ui.Column(c.Key("copies")).Gap(8).FillWidth().Margin(10, 0, 0).Children(func() {
		ui.Text(c, "在哪些工具里").FontSize(textSmall).FontWeight(700)
		raise(ui.Column(c.Key("rows")).Padding(2, 12).Radius(radiusCard).FillWidth(), t).Children(func() {
			for i, tl := range r.Tools {
				if i > 0 {
					setLine(c)
				}
				tl := tl
				cp := e.Copies[tl.ID]
				ui.Row(c.Key("copy:"+tl.ID)).MinHeight(50).Padding(6, 0).Gap(10).AlignItems(ui.Center).FillWidth().Children(func() {
					toolMark(c, tl, 20)
					ui.Column(c).Gap(2).Grow(1).Shrink(1).Basis(0).MinWidth(0).Children(func() {
						ui.Text(c, tl.Name).FontSize(textBody)
						say, col, mono := "没有", t.TextMuted, false
						switch {
						case cp == nil:
						case cp.State == skills.Diverged:
							say, col = "有一份它自己的，和 MyMind 的不一样", t.Accent
						case cp.State == skills.Same:
							say, col = "有一份它自己的，和 MyMind 的一样", t.Accent
						case cp.State == skills.Dangling:
							say, col = "链接指向的文件夹没了", t.Danger
						case cp.State == skills.Linked:
							say, mono = tildePath(cp.Path, env.Home)+" → MyMind", true
						case cp.State == skills.Native:
							say = "直接读 " + tildePath(filepath.Dir(cp.Path), env.Home) + "，不用链接"
						default:
							say, mono = tildePath(cp.Path, env.Home), true
						}
						txt := ui.Text(c, say).FontSize(11.5).TextColor(col).LineHeight(1.4).Wrap()
						if mono {
							txt.Font("monospace")
						}
					})
					if cp != nil && (cp.State == skills.Diverged || cp.State == skills.Same) {
						if textKey(c, "看差异", "看 "+tl.Name+" 的差异", "").Clicked() {
							a.later(func() { a.skillShowDiff(e, tl.ID) })
						}
					}
					if !e.Stored || e.ReadOnly() || (cp != nil && cp.State != skills.Linked) {
						return
					}
					on := cp != nil
					was := on
					ui.Switch(c.Key("sw:"+tl.ID), &on).Shrink(0).Label("链接到 " + tl.Name)
					if on != was {
						a.later(func() {
							if was {
								a.skillDo("已拿掉 "+tl.Name+" 里的链接，MyMind 里的还在", func() (skills.Undo, error) { return skills.Unlink(env, e, tl.ID) })
							} else {
								a.skillDo("已链接到 "+tl.Name+"，新开的会话生效", func() (skills.Undo, error) { return skills.Link(env, e, tl) })
							}
						})
					}
				})
			}
		})
	})
}

// skillFile is a skill's SKILL.md, its secrets in dots, and its files.
func (a *app) skillFile(c *ui.Context, e *skills.Entry) {
	t := c.Theme()
	ui.Column(c.Key("file")).Gap(8).FillWidth().Margin(14, 0, 0).Children(func() {
		raw := e.Raw // read in the scan: nothing reads a file in a frame
		ui.Row(c).Gap(8).AlignItems(ui.Center).FillWidth().Children(func() {
			ui.Text(c, "SKILL.md").FontSize(textSmall).FontWeight(700).Grow(1)
			if textKey(c, "复制", "复制 SKILL.md", "复制到剪贴板").Clicked() {
				a.plat.CopyText(raw)
				a.tell("已复制")
			}
		})
		ui.Box(c.Key("md")).Padding(10, 12).Radius(radiusCard).Background(blockFill(t)).FillWidth().Children(func() {
			// Its secrets were put in dots by the scan too (Entry.Shown): the
			// patterns took some 20 ms of every frame on a long file.
			ui.Text(c, e.Shown).Font("monospace").FontSize(11.5).LineHeight(1.55).TextColor(ink2(t)).Wrap().Selectable()
		})
		if len(e.Files) > 1 {
			ui.Text(c, "文件").FontSize(textSmall).FontWeight(700).Margin(6, 0, 0)
			ui.Column(c.Key("files")).Gap(3).FillWidth().Children(func() {
				for _, f := range e.Files {
					ui.Row(c.Key(f)).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, f).Font("monospace").FontSize(12).TextColor(ink2(t)).SingleLine().Shrink(1).MinWidth(0)
						if skills.IsScript(f) {
							pill(c, "会被执行", t.Text.Alpha(0.05), t.TextMuted)
						}
					})
				}
			})
		}
	})
}

// skillShowDiff reads a tool's copy beside MyMind's, to choose one.
func (a *app) skillShowDiff(e *skills.Entry, tool string) {
	cp := e.Copies[tool]
	if cp == nil || !e.Stored {
		return
	}
	ours, _ := os.ReadFile(filepath.Join(e.StorePath, "SKILL.md"))
	theirs, _ := os.ReadFile(filepath.Join(cp.Path, "SKILL.md"))
	lines := skills.Changed(skills.Diff(library.Mask(string(ours)), library.Mask(string(theirs))), 2)
	a.skills.diff = &skillDiff{e.Key, tool, lines}
	a.skills.diffOn = true
}

// skillDiffView is a tool's copy beside MyMind's, and the choice of one.
func (a *app) skillDiffView(c *ui.Context, e *skills.Entry, d *skillDiff) {
	r := a.skills.report
	env := a.skills.env
	tl, _ := r.Tool(d.tool)
	if !a.skills.diffOn {
		a.later(func() { a.skills.diff = nil })
		return
	}
	modal(c, "skill-diff", &a.skills.diffOn, func() {
		t := c.Theme()
		w, _ := c.Size()
		ui.Column(c).Gap(10).Width(min(640, w-80)).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, tl.Name+" 里的 "+e.Name+" 和 MyMind 的不一样").FontSize(textTitle).FontWeight(700).Grow(1).Wrap()
				if iconButton(c, iconClose, "关闭", "关闭（Esc）", 28, true).Clicked() {
					a.skills.diffOn = false
				}
			})
			ui.Text(c, "可能是 "+tl.Name+" 重写了这个技能，或者收进来之前它就有自己的一份。红的行只在 MyMind 的那份里，蓝的只在 "+tl.Name+" 的这份里。").
				FontSize(textCaption).TextColor(t.TextMuted).LineHeight(1.5).Wrap()
			ui.Scroll(c.Key("lines")).MaxHeight(360).FillWidth().Children(func() {
				ui.Column(c).Padding(8, 0).Radius(radiusRow).Background(blockFill(t)).FillWidth().Children(func() {
					if len(d.lines) == 0 {
						ui.Text(c, "SKILL.md 一样，别的文件有不同。").FontSize(12).TextColor(t.TextMuted).Padding(0, 12)
					}
					for i, l := range d.lines {
						bg, fg, mark := t.Text.Alpha(0), ink2(t), "  "
						switch l.Kind {
						case '-':
							bg, fg, mark = t.Danger.Alpha(0.1), t.Danger, "- "
						case '+':
							bg, fg, mark = t.Accent.Alpha(0.1), t.Accent, "+ "
						case '~':
							fg, mark = faint(t), "⋯"
						}
						ui.Box(c.Key(i)).Padding(0, 12).Background(bg).FillWidth().Children(func() {
							ui.Text(c, mark+l.Text).Font("monospace").FontSize(12).LineHeight(1.6).TextColor(fg).Wrap()
						})
					}
				})
			})
			ui.Row(c).Gap(8).GapY(8).Wrap().AlignItems(ui.Center).Children(func() {
				if accentButton(c, "用这份，换回链接", "用 "+tl.Name+" 的这份").Clicked() {
					a.skills.diffOn = false
					a.later(func() {
						a.skillDo("已用这份，换回了链接，其他工具也更新了", func() (skills.Undo, error) { return skills.Resolve(env, e, d.tool, true) })
					})
				}
				if textKey(c, "丢掉这份，换回链接", "丢掉 "+tl.Name+" 的这份", "放进 MyMind 的回收里").Clicked() {
					a.skills.diffOn = false
					a.later(func() {
						a.skillDo("已换回链接，那份复制放进了回收", func() (skills.Undo, error) { return skills.Resolve(env, e, d.tool, false) })
					})
				}
				if textKey(c, "先不管", "先不管", "").Clicked() {
					a.skills.diffOn = false
				}
			})
			ui.Text(c, "用这份：它搬进 MyMind 替换原来那份，其他工具通过链接一起更新。").FontSize(textCaption).TextColor(t.TextMuted).Wrap()
		})
	})
}
