package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/skills"
)

// skillsSheet is the column at the page's right: the skill chosen.
func (a *app) skillsSheet() {
	r := a.skills.report
	if r == nil {
		return
	}
	if e := r.Entry(a.skills.sel); e != nil {
		sheet("skill-sheet", 380, func() { a.skills.sel = "" }, func() { a.skillDetail(e) })
	}
}

// skillDetail is a skill chosen: what it is, the tools it is in, where it
// stands, its SKILL.md and files, and what can be done with it.
func (a *app) skillDetail(e *skills.Entry) {
	c := ui.Current()
	t := c.Theme()
	r := a.skills.report
	env := a.skills.env
	// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
	if !a.barOpen && !a.skills.diffOn && c.Shortcut(0, ui.KeyEscape) {
		if c.FocusTakesText() {
			a.escLeave = true
		} else {
			a.skills.sel = ""
		}
	}
	a.escRest()
	ui.ScrollView().Key("skill-detail:"+e.Key).Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		ui.Column().Style(s.Padding(20, 22, 32)).Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text(e.Name).Style(s.Font("monospace"), s.FontSize(17), s.FontWeight(700), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0)).Selectable()
				more := iconButton(iconMore, "操作 "+e.Name, "在编辑器中打开、引用到导图、停用、删除…", 28, true)
				more.Menu(func(m *ui.Menu) { a.skillMenu(m, e) })
				// TODO(mygo 1.0): this handler changes a.skills.sel, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				iconButton(iconClose, "关闭", "关闭（Esc）", 28, true).OnClick(func() {
					a.skills.sel = ""
				})
			})
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Text(cmpOr(e.About, "没有说明。")).Style(s.FontSize(textSmall+0.5), s.TextColor(ink2(t)), s.LineHeight(1.5)).Style(s.Margin(4, 0, 0))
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
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Text(meta).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted)).Style(s.Margin(0, 0, 8))
			a.skillWarnings(e)
			a.skillNotes(e)
			if !(len(e.Copies) == 0 && len(e.Others) > 0) {
				a.skillCopies(e)
			}
			a.skillUses(e)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if e.Stored {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Column().Key("other-computers").Style(s.Gap(8), s.Width(s.Fill)).Style(s.Margin(14, 0, 0)).Children(func() {
					ui.Text("别的电脑").Style(s.FontSize(textSmall), s.FontWeight(700))
					say := "在设置的「同步」里打开 GitHub 同步，技能就会跟着导图到别的电脑，那边一点就能链接上。"
					if a.cfg.SyncRepo != "" {
						say = "跟着导图同步到 GitHub。别的电脑上的链接由那台自己建，打开 AI 技能就能一点链接上。"
					}
					ui.Text(say).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
				})
			}
			if e.Dir != "" {
				a.skillFile(e)
			}
			// What is done to it, at its foot.
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Row().Key("acts").Style(s.Gap(6), s.GapY(6), s.Wrap(true), s.Width(s.Fill), s.BorderColor(hairline(t)), s.BorderWidth(1, 0, 0, 0)).Style(s.Margin(18, 0, 0)).Style(s.Padding(14, 0, 0)).Children(func() {
				if e.Dir != "" {
					textKey("在编辑器中打开", "在编辑器中打开 SKILL.md", "").OnClick(func() {
						a.plat.OpenPath(filepath.Join(e.Dir, "SKILL.md"))
					})
					textKey(revealWord(), revealWord()+"这个技能", "").OnClick(func() {
						a.plat.ShowInFolder(e.Dir)
					})
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if mark, ok := skillMarkOffer(e); ok && textKey(mark, mark+" "+e.Name, "").Clicked() {
					a.later(func() { a.skillMarkOwn(e, e.Scope != skills.Bundled) })
				}
				if e.Scope == skills.Plugin {
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if tl, ok := r.Tool(firstTool(e)); ok && textKey("复制成自己的", "复制成自己的", "复制到 MyMind，作为全局技能链接到 "+tl.Name).Clicked() {
						a.later(func() {
							a.skillDo("已复制成自己的 "+e.Name, func() (skills.Undo, error) { return skills.CopyOwn(env, e, tl) })
						})
					}
				}
				if e.ReadOnly() {
					return
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if skillGivable(e) && textKey("其实是工具自带的", "其实是工具自带的", "放回工具的文件夹，以后只显示、不处理").Clicked() {
					a.later(func() { a.skillGiveBack(e, true) })
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if e.Disabled && textKey("启用", "启用 "+e.Name, "放回 ~/.agents/skills").Clicked() {
					a.later(func() { a.skillEnable(e) })
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if e.Stored && !e.Disabled && textKey("停用", "停用 "+e.Name, "拿掉各处的链接，文件移到哪个工具都读不到的地方").Clicked() {
					a.later(func() { a.skillDisable(e) })
				}
				// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				del := ui.Box().Key("del").Style(s.Height(28), s.Padding(0, 12), s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
					Danger.Alpha(0))).Label("删除 " + e.Name)

				hoverLook(del)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				del.Style(s.Hover(s.Background(s.Palette.Danger.Alpha(0.09))))
				press(del, 0.96).OnClick(func() {
					a.later(func() { a.skillDelete(e) })
				})
				del.Children(func() {
					ui.Text("删除").Style(s.FontSize(textSmall), s.TextColor(s.Palette.Danger), s.NoWrap(true)).PassThrough(true)
				})
			})
		})
	})
	if d := a.skills.diff; d != nil && d.key == e.Key {
		a.skillDiffView(e, d)
	}
}

func firstTool(e *skills.Entry) string {
	for id := range e.Copies {
		return id
	}
	return ""
}

// warnBlock is what is wrong, on the danger's tint, and what mends it.
func warnBlock(key string, lines []string, act func()) {
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("warn:"+key).Style(s.Gap(8), s.Width(s.Fill)).Style(s.Margin(0, 0, 8)).Children(func() {
		// TODO(mygo 1.0): .Background(s.Palette.Danger.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Padding(10, 12), s.Gap(6), s.Radius(radiusCard), s.Width(s.Fill), s.Background(s.Palette.Danger.Alpha(0.08))).Children(func() {
			for i, l := range lines {
				ui.Row().Key(i).Style(s.Gap(8), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
					// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
					ui.Box().Style(s.Width(6), s.Height(6)).Style(s.Radius(3), s.Background(s.Palette.Danger), s.NoShrink(true)).Style(s.Margin(7, 0, 0))
					ui.Text(l).Style(s.FontSize(textSmall), s.LineHeight(1.5), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0))
				})
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if act != nil {
			ui.Row().Style(s.Gap(6)).Children(act)
		}
	})
}

// skillWarnings is what is wrong with a skill.
func (a *app) skillWarnings(e *skills.Entry) {
	env := a.skills.env
	r := a.skills.report
	if e.ReadOnly() {
		return // another's to mend: its notes say whose
	}
	if len(e.Issues) > 0 {
		warnBlock("issues", e.Issues, nil)
	}
	for _, tl := range r.Tools {
		cp := e.Copies[tl.ID]
		if cp == nil {
			continue
		}
		if cp.State == skills.Dangling {
			warnBlock("gone:"+tl.ID, []string{tl.Name + " 里的链接指向 " + tildePath(cp.Target, env.Home) + "，那里没有了。"}, func() {
				accentButton("拿掉这个链接", "拿掉 "+tl.Name+" 里的链接").OnClick(func() {
					a.later(func() {
						a.skillDo("已拿掉 "+tl.Name+" 里的链接", func() (skills.Undo, error) { return skills.Forget(e, tl.ID) })
					})
				})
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
		warnBlock("secret", []string{say}, nil)
	}
}

// skillNotes says what a plugin's, another computer's or a tool's own
// skill is, and the next thing to do with it.
func (a *app) skillNotes(e *skills.Entry) {
	c := ui.Current()
	t := c.Theme()
	env := a.skills.env
	r := a.skills.report
	note := func(key, text string, act func()) {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		ui.Column().Key("note:"+key).Style(s.Gap(10), s.Width(s.Fill)).Style(s.Margin(0, 0, 8)).Children(func() {
			raise(ui.Box().Key("block").Style(s.Padding(10, 12), s.Radius(radiusCard), s.Width(s.Fill)), t).Children(func() {
				ui.Text(text).Style(s.FontSize(textSmall), s.TextColor(ink2(t)), s.LineHeight(1.5))
			})
			if act != nil {
				ui.Row().Style(s.Gap(6)).Children(act)
			}
		})
	}
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
			accentButton("在这台链接上", "在这台电脑的工具里链接上").OnClick(func() {
				a.later(func() {
					a.skillDo("已在这台链接上 "+e.Name, func() (skills.Undo, error) { return skills.InstallHere(env, e, r.Tools) })
				})
			})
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
				ui.Text("先把密钥挪走再收进来").Style(s.FontSize(textCaption), s.TextColor(s.Palette.Danger))
				return
			}
			accentButton("收进 MyMind", "收进 MyMind").OnClick(func() {
				a.later(func() {
					a.skillDo("已收进 MyMind："+e.Name, func() (skills.Undo, error) { return skills.Adopt(env, e, owner) })
				})
			})
		})
	}
}

// skillCopies is the tools a skill is in: a switch each, for one MyMind
// has, which links it there or takes the link out.
func (a *app) skillCopies(e *skills.Entry) {
	c := ui.Current()
	t := c.Theme()
	env := a.skills.env
	r := a.skills.report
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("copies").Style(s.Gap(8), s.Width(s.Fill)).Style(s.Margin(10, 0, 0)).Children(func() {
		ui.Text("在哪些工具里").Style(s.FontSize(textSmall), s.FontWeight(700))
		raise(ui.Column().Key("rows").Style(s.Padding(2, 12), s.Radius(radiusCard), s.Width(s.Fill)), t).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, tl := range r.Tools {
				if i > 0 {
					setLine()
				}
				tl := tl
				cp := e.Copies[tl.ID]
				ui.Row().Key("copy:"+tl.ID).Style(s.MinHeight(50), s.Padding(6, 0), s.Gap(10), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
					toolMark(tl, 20)
					ui.Column().Style(s.Gap(2), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0)).Children(func() {
						ui.Text(tl.Name).Style(s.FontSize(textBody))
						say, col, mono := "没有", s.Palette.TextMuted, false
						switch {
						case cp == nil:
						case cp.State == skills.Diverged:
							say, col = "有一份它自己的，和 MyMind 的不一样", s.Palette.Accent
						case cp.State == skills.Same:
							say, col = "有一份它自己的，和 MyMind 的一样", s.Palette.Accent
						case cp.State == skills.Dangling:
							say, col = "链接指向的文件夹没了", s.Palette.Danger
						case cp.State == skills.Linked:
							say, mono = tildePath(cp.Path, env.Home)+" → MyMind", true
						case cp.State == skills.Native:
							say = "直接读 " + tildePath(filepath.Dir(cp.Path), env.Home) + "，不用链接"
						default:
							say, mono = tildePath(cp.Path, env.Home), true
						}
						txt := ui.Text(say).Style(s.FontSize(11.5), s.TextColor(col), s.LineHeight(1.4))
						if mono {
							// TODO(mygo 1.0): .Font is an attribute now: put s.Font(…) in the element's Style, given a signal or a function of the state
							txt.Style(s.Font("monospace"))
						}
					})
					if cp != nil && (cp.State == skills.Diverged || cp.State == skills.Same) {
						textKey("看差异", "看 "+tl.Name+" 的差异", "").OnClick(func() {
							a.later(func() { a.skillShowDiff(e, tl.ID) })
						})
					}
					if !e.Stored || e.ReadOnly() || (cp != nil && cp.State != skills.Linked) {
						return
					}
					on := cp != nil
					was := on
					// TODO(mygo 1.0): ui.Switch takes a signal in 1.0, not a pointer: keep on in a *ui.Signal and pass it
					// TODO(mygo 1.0): ui.Switch takes a label in 1.0, as Checkbox does: ui.Switch(on, "Label")
					ui.Switch(&on).Key("sw:" + tl.ID).Style(s.NoShrink(true)).Label("链接到 " + tl.Name)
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
func (a *app) skillFile(e *skills.Entry) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Column().Key("file").Style(s.Gap(8), s.Width(s.Fill)).Style(s.Margin(14, 0, 0)).Children(func() {
		raw := e.Raw // read in the scan: nothing reads a file in a frame
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.Text("SKILL.md").Style(s.FontSize(textSmall), s.FontWeight(700), s.Grow(1))
			textKey("复制", "复制 SKILL.md", "复制到剪贴板").OnClick(func() {
				a.plat.CopyText(raw)
				a.tell("已复制")
			})
		})
		ui.Box().Key("md").Style(s.Padding(10, 12), s.Radius(radiusCard), s.Background(blockFill(t)), s.Width(s.Fill)).Children(func() {
			// Its secrets were put in dots by the scan too (Entry.Shown): the
			// patterns took some 20 ms of every frame on a long file.
			ui.Text(e.Shown).Style(s.Font("monospace"), s.FontSize(11.5), s.LineHeight(1.55), s.TextColor(ink2(t))).Selectable()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(e.Files) > 1 {
			// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
			ui.Text("文件").Style(s.FontSize(textSmall), s.FontWeight(700)).Style(s.Margin(6, 0, 0))
			ui.Column().Key("files").Style(s.Gap(3), s.Width(s.Fill)).Children(func() {
				for _, f := range e.Files {
					ui.Row().Key(f).Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(f).Style(s.Font("monospace"), s.FontSize(12), s.TextColor(ink2(t)), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
						if skills.IsScript(f) {
							pill("会被执行", s.Palette.Text.Alpha(0.05), s.Palette.TextMuted)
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
func (a *app) skillDiffView(e *skills.Entry, d *skillDiff) {
	c := ui.Current()
	r := a.skills.report
	env := a.skills.env
	tl, _ := r.Tool(d.tool)
	if !a.skills.diffOn {
		a.later(func() { a.skills.diff = nil })
		return
	}
	modal("skill-diff", &a.skills.diffOn, func() {
		t := c.Theme()
		// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
		w, _ := c.Size()
		// TODO(mygo 1.0): .Width(min(640, w-80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Gap(10), s.Width(min(640, w-80))).Children(func() {
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Text(tl.Name+" 里的 "+e.Name+" 和 MyMind 的不一样").Style(s.FontSize(textTitle), s.FontWeight(700), s.Grow(1))
				// TODO(mygo 1.0): this handler changes a.skills.diffOn, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				iconButton(iconClose, "关闭", "关闭（Esc）", 28, true).OnClick(func() {
					a.skills.diffOn = false
				})
			})
			ui.Text("可能是 "+tl.Name+" 重写了这个技能，或者收进来之前它就有自己的一份。红的行只在 MyMind 的那份里，蓝的只在 "+tl.Name+" 的这份里。").
				Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
			ui.ScrollView().Key("lines").Style(s.MaxHeight(360), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Padding(8, 0), s.Radius(radiusRow), s.Background(blockFill(t)), s.Width(s.Fill)).Children(func() {
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if len(d.lines) == 0 {
						ui.Text("SKILL.md 一样，别的文件有不同。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Padding(0, 12))
					}
					// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					for i, l := range d.lines {
						bg, fg, mark := s.Palette.Text.Alpha(0), ink2(t), "  "
						switch l.Kind {
						case '-':
							bg, fg, mark = s.Palette.Danger.Alpha(0.1), s.Palette.Danger, "- "
						case '+':
							bg, fg, mark = s.Palette.Accent.Alpha(0.1), s.Palette.Accent, "+ "
						case '~':
							fg, mark = faint(t), "⋯"
						}
						// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Key(i).Style(s.Padding(0, 12), s.Background(bg), s.Width(s.Fill)).Children(func() {
							ui.Text(mark+l.Text).Style(s.Font("monospace"), s.FontSize(12), s.LineHeight(1.6), s.TextColor(fg))
						})
					}
				})
			})
			ui.Row().Style(s.Gap(8), s.GapY(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
				accentButton("用这份，换回链接", "用 "+tl.Name+" 的这份").OnClick(func() {
					a.skills.diffOn = false
					a.later(func() {
						a.skillDo("已用这份，换回了链接，其他工具也更新了", func() (skills.Undo, error) { return skills.Resolve(env, e, d.tool, true) })
					})
				})
				textKey("丢掉这份，换回链接", "丢掉 "+tl.Name+" 的这份", "放进 MyMind 的回收里").OnClick(func() {
					a.skills.diffOn = false
					a.later(func() {
						a.skillDo("已换回链接，那份复制放进了回收", func() (skills.Undo, error) { return skills.Resolve(env, e, d.tool, false) })
					})
				})
				textKey("先不管", "先不管", "").OnClick(func() {
					a.skills.diffOn = false
				})
			})
			ui.Text("用这份：它搬进 MyMind 替换原来那份，其他工具通过链接一起更新。").Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted))
		})
	})
}
