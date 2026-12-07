package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/skills"
)

// toolMark is a tool's two letters on a small tile in the ink.
func toolMark(c *ui.Context, tl skills.Tool, size float32) {
	t := c.Theme()
	ui.Box(c.Key("mark:"+tl.ID)).Size(size, size).Radius(5).Center().Shrink(0).Background(t.Text).Children(func() {
		ui.Text(c, tl.Mark()).FontSize(size * 0.46).FontWeight(700).TextColor(cardColor(t)).NoWrap()
	})
}

// skillsGroup is a part of the list: a scope, the other computers'.
type skillsGroup struct {
	name, word string
	items      []*skills.Entry
}

// skillsTable is the list of the skills shown, by where they are.
func (a *app) skillsTable(c *ui.Context, shown []*skills.Entry) {
	t := c.Theme()
	r := a.skills.report
	var groups []skillsGroup
	add := func(name, word string, keep func(e *skills.Entry) bool) {
		var items []*skills.Entry
		for _, e := range shown {
			if keep(e) {
				items = append(items, e)
			}
		}
		if len(items) > 0 {
			groups = append(groups, skillsGroup{name, word, items})
		}
	}
	elsewhere := func(e *skills.Entry) bool { return len(e.Copies) == 0 && len(e.Others) > 0 }
	add("全局", "每个会话都会加载", func(e *skills.Entry) bool { return e.Scope == skills.Global && !elsewhere(e) })
	add("插件带的", "由插件管理，这里只能看", func(e *skills.Entry) bool { return e.Scope == skills.Plugin })
	add("工具自带的", "装工具时带的，由工具自己更新，这里只能看", func(e *skills.Entry) bool { return e.Scope == skills.Bundled })
	add("别的电脑上的", "随导图同步过来，这台还没链接", elsewhere)
	marksW := float32(len(r.Tools))*28 + 4
	// In a narrow room the count of uses goes, before the names do.
	w, _ := c.Size()
	room := w
	if a.sideShown() {
		room -= sideWidthOf
	}
	if r.Entry(a.skills.sel) != nil {
		room -= 380
	} else if w >= 1180 {
		room -= 340
	}
	wide := room-56 >= marksW+64+118+340
	ui.Column(c.Key("skills-list")).FillWidth().Children(func() {
		// The columns, named once.
		ui.Row(c.Key("head")).Height(30).Padding(0, 6).Gap(12).AlignItems(ui.Center).FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(hairline(t)).Children(func() {
			for _, col := range []struct {
				name string
				w    float32
			}{{"技能", 0}, {"在哪些工具", marksW}, {"30 天用过", 64}, {"状态", 118}} {
				if col.name == "30 天用过" && !wide {
					continue
				}
				txt := ui.Text(c, col.name).FontSize(textCaption).TextColor(t.TextMuted).NoWrap()
				if col.w == 0 {
					txt.Grow(1)
				} else {
					txt.Width(col.w).Shrink(0)
				}
				if col.name == "30 天用过" {
					txt.TextAlign(ui.End).Tooltip("按 Claude Code 的会话记录数")
				}
			}
		})
		for _, g := range groups {
			ui.Row(c.Key("group:"+g.name)).Height(38).Padding(10, 6, 0).Gap(8).AlignItems(ui.Center).FillWidth().Children(func() {
				ui.Text(c, g.name).FontSize(textCaption).FontWeight(700).LetterSpacing(0.3).TextColor(t.TextMuted).NoWrap()
				ui.Text(c, fmt.Sprintf("%d · %s", len(g.items), g.word)).FontSize(textCaption).TextColor(t.TextMuted).SingleLine().Shrink(1).MinWidth(0)
			})
			for _, e := range g.items {
				a.skillRow(c, e, marksW, wide)
			}
		}
	})
}

// skillRow is a skill's row: its name and what it says, the tools it is
// in, how often it was used, how it stands.
func (a *app) skillRow(c *ui.Context, e *skills.Entry, marksW float32, wide bool) {
	t := c.Theme()
	r := a.skills.report
	on := a.skills.sel == e.Key
	row := listCardRow(c, "skill:"+e.Key).Cursor(ui.CursorPointer).Label(e.Name)
	if on {
		row.Background(t.Text.Alpha(0.06))
	}
	if row.Clicked() {
		if on {
			a.skills.sel = ""
		} else {
			a.skills.sel = e.Key
		}
	}
	row.ContextMenu(func(m *ui.Menu) { a.skillMenu(m, e) })
	row.Children(func() {
		ui.Column(c).Gap(2).Grow(1).Shrink(1).Basis(0).MinWidth(0).PassThrough().Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				name := ui.Text(c, e.Name).Font("monospace").FontSize(textSmall + 0.5).SingleLine().Shrink(1).MinWidth(0)
				if on {
					name.FontWeight(700)
				}
				if e.Script {
					pill(c, "含脚本", t.Text.Alpha(0.05), t.TextMuted)
				}
				if e.Secret {
					pill(c, "含密钥", t.Danger.Alpha(0.1), t.Danger)
				}
			})
			desc := cmpOr(e.About, "没有说明") // masked by the scan
			ui.Text(c, desc).FontSize(textCaption).TextColor(t.TextMuted).SingleLine()
		})
		ui.Row(c).Width(marksW).Gap(4).Shrink(0).PassThrough().Children(func() {
			for _, tl := range r.Tools {
				a.skillMark(c, e, tl)
			}
		})
		used := "—"
		ink := faint(t)
		if e.Used > 0 {
			used, ink = fmt.Sprint(e.Used), ink2(t)
		}
		if len(e.Copies) == 0 {
			used = ""
		}
		if wide {
			ui.Text(c, used).Width(64).Shrink(0).TextAlign(ui.End).FontSize(textSmall).FontFeatures("tnum").TextColor(ink).PassThrough()
		}
		ui.Row(c).Width(118).Shrink(0).PassThrough().Children(func() {
			s, col := skillState(t, e)
			statePill(c, s, col)
		})
	})
}

// statePill is a state: a pale pill, a dot of its color.
func statePill(c *ui.Context, text string, col ui.Color) {
	t := c.Theme()
	ui.Row(c.Key("state")).Height(22).Padding(0, 8).Gap(6).Radius(radiusSmall).AlignItems(ui.Center).Shrink(1).MinWidth(0).Background(t.Text.Alpha(0.05)).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(col).Shrink(0)
		ui.Text(c, text).FontSize(textCaption).TextColor(ink2(t)).SingleLine()
	})
}

// skillMark is a tool's mark on a skill's row: full where it has the
// skill, a dashed outline where it has not, a dot where it holds a copy
// of its own where a link was.
func (a *app) skillMark(c *ui.Context, e *skills.Entry, tl skills.Tool) {
	t := c.Theme()
	cp := e.Copies[tl.ID]
	tip := tl.Name + "：没有"
	switch {
	case cp == nil && slices.Contains(othersTools(e), tl.ID):
		tip = tl.Name + "：别的电脑上有"
	case cp == nil:
	case cp.State == skills.Linked:
		tip = tl.Name + "：链接到 MyMind 的那份"
	case cp.State == skills.Native:
		tip = tl.Name + "：直接读 ~/.agents/skills，不用链接"
	case cp.State == skills.Own:
		tip = tl.Name + "：它自己的一份"
	case cp.State == skills.Diverged:
		tip = tl.Name + "：有一份它自己的，和 MyMind 的不一样"
	case cp.State == skills.Same:
		tip = tl.Name + "：有一份它自己的，和 MyMind 的一样"
	case cp.State == skills.Elsewhere:
		tip = tl.Name + "：链接到 " + tildePath(cp.Target, a.skills.env.Home)
	case cp.State == skills.Dangling:
		tip = tl.Name + "：链接指向的文件夹没了"
	}
	has := cp != nil && cp.State != skills.Dangling
	ui.Box(c.Key("mk:"+tl.ID)).Size(24, 22).Shrink(0).Tooltip(tip).Draw(func(p *ui.Painter, r ui.Rect) {
		path := roundedRect(r.X+0.5, r.Y+0.5, r.W-1, r.H-1, 6)
		if has {
			p.FillPath(path, t.Text.Alpha(0.075))
		} else {
			p.StrokePath(path.Dash(3, 2), 1, hairline(t))
		}
		if cp != nil && (cp.State == skills.Diverged || cp.State == skills.Same) {
			p.FillPath(new(ui.Path).Circle(r.X+r.W-2, r.Y+2, 3.5), t.Accent)
		}
		if cp != nil && cp.State == skills.Dangling {
			p.FillPath(new(ui.Path).Circle(r.X+r.W-2, r.Y+2, 3.5), t.Danger)
		}
	}).Children(func() {
		ink := faint(t)
		if has {
			ink = t.Text
		}
		ui.Text(c, tl.Mark()).FontSize(9.5).FontWeight(700).TextColor(ink).NoWrap().PassThrough()
	}).Center()
}

// skillMenu is what can be done with a skill, under the pointer's other
// key and the ⋯ of its details.
func (a *app) skillMenu(m *ui.Menu, e *skills.Entry) {
	if m.Item("看详情").Chosen() {
		a.skills.sel = e.Key
	}
	if e.Dir != "" {
		if m.Item("在编辑器中打开").Chosen() {
			dir := e.Dir
			a.later(func() { a.plat.OpenPath(filepath.Join(dir, "SKILL.md")) })
		}
		if m.Item(revealWord()).Chosen() {
			dir := e.Dir
			a.later(func() { a.plat.ShowInFolder(dir) })
		}
	}
	if m.Item("引用到导图…").Chosen() {
		a.later(func() { a.skillPlace(e) })
	}
	if mark, ok := skillMarkOffer(e); ok {
		m.Separator()
		if m.Item(mark).Chosen() {
			a.later(func() { a.skillMarkOwn(e, e.Scope != skills.Bundled) })
		}
	}
	if e.ReadOnly() {
		return
	}
	m.Separator()
	if skillGivable(e) {
		if m.Item("其实是工具自带的").Chosen() {
			a.later(func() { a.skillGiveBack(e, true) })
		}
		if m.Item("不收了，放回原处").Chosen() {
			a.later(func() { a.skillGiveBack(e, false) })
		}
	}
	if e.Disabled && m.Item("启用").Chosen() {
		a.later(func() { a.skillEnable(e) })
	}
	if e.Stored && !e.Disabled && m.Item("停用").Chosen() {
		a.later(func() { a.skillDisable(e) })
	}
	if m.Item("删除").Chosen() {
		a.later(func() { a.skillDelete(e) })
	}
}

// skillDo does what changes the folders, scans again, and says it with
// the way back.
func (a *app) skillDo(done string, op func() (skills.Undo, error)) bool {
	undo, err := op()
	if err != nil {
		a.tell("没做成：" + err.Error())
		a.skillsRescan()
		return false
	}
	a.skillsRescan()
	a.tellUndo(done, func() {
		if err := undo(); err != nil {
			a.tell("没能撤回：" + err.Error())
		}
		a.skillsRescan()
	})
	return true
}

// skillGivable tells whether a skill MyMind keeps can be given back to
// the tools' folders: this computer links it somewhere.
func skillGivable(e *skills.Entry) bool {
	if !e.Stored || e.ReadOnly() {
		return false
	}
	for _, c := range e.Copies {
		if c.State == skills.Linked {
			return true
		}
	}
	return false
}

// skillGiveBack puts a skill MyMind keeps back into the tools' folders,
// each a folder of its own again (skills.GiveBack); bundled, it is
// marked as its tool's own too, and left alone from then on.
func (a *app) skillGiveBack(e *skills.Entry, bundled bool) {
	key := e.Key
	was, had := a.cfg.SkillsMarked[key]
	undo, err := skills.GiveBack(a.skills.env, e)
	if err != nil {
		a.tell("没放回去：" + err.Error())
		a.skillsRescan()
		return
	}
	say := "已把 " + e.Name + " 放回各工具的文件夹，MyMind 里这份移到了回收"
	if bundled {
		if a.cfg.SkillsMarked == nil {
			a.cfg.SkillsMarked = map[string]bool{}
		}
		a.cfg.SkillsMarked[key] = true
		a.cfg.save()
		say = e.Name + " 放回了工具的文件夹，标为工具自带：以后只显示、不处理"
	}
	a.skillsRescan()
	a.tellUndo(say, func() {
		if err := undo(); err != nil {
			a.tell("没能撤回：" + err.Error())
		}
		if bundled {
			if had {
				a.cfg.SkillsMarked[key] = was
			} else {
				delete(a.cfg.SkillsMarked, key)
			}
			a.cfg.save()
		}
		a.skillsRescan()
	})
}

// skillMarkOffer is the words of the item that says a skill came with its
// tool, or that it did not, and whether it is offered: not for a skill
// MyMind keeps nor a plugin's, nor one in the tool's own
// folder of them, which the table says.
func skillMarkOffer(e *skills.Entry) (string, bool) {
	switch {
	case e.Stored || e.Scope == skills.Plugin || len(e.Copies) == 0:
		return "", false
	case e.Scope == skills.Bundled && strings.HasPrefix(e.Key, "b/"):
		return "", false
	case e.Scope == skills.Bundled:
		return "不是工具自带的", true
	}
	return "标为工具自带", true
}

// skillMarkOwn keeps what the user said of a skill: that it came with its
// tool, and is to be left alone, or that it did not.
func (a *app) skillMarkOwn(e *skills.Entry, bundled bool) {
	key := e.Key
	was, had := a.cfg.SkillsMarked[key]
	if a.cfg.SkillsMarked == nil {
		a.cfg.SkillsMarked = map[string]bool{}
	}
	a.cfg.SkillsMarked[key] = bundled
	a.cfg.save()
	a.skillsRescan()
	say := e.Name + " 标为工具自带：只显示，不再提示要处理，也不会被收进"
	if !bundled {
		say = e.Name + " 不再当作工具自带，和你自己的技能一样处理"
	}
	a.tellUndo(say, func() {
		if had {
			a.cfg.SkillsMarked[key] = was
		} else {
			delete(a.cfg.SkillsMarked, key)
		}
		a.cfg.save()
		a.skillsRescan()
	})
}

func (a *app) skillDisable(e *skills.Entry) {
	a.skillDo("已停用 "+e.Name+"：拿掉了各处的链接，文件移到了 ~/.agents/.mymind/disabled，哪个工具都读不到", func() (skills.Undo, error) { return skills.Disable(a.skills.env, e) })
}

// skillEnable puts a skill turned off back where the tools read it: those
// that read ~/.agents/skills have it at once, the others by their switch.
func (a *app) skillEnable(e *skills.Entry) {
	a.skillDo("已启用 "+e.Name+"：直接读 ~/.agents/skills 的工具马上能用，其他工具在详情里打开开关", func() (skills.Undo, error) { return skills.Enable(a.skills.env, e) })
}

func (a *app) skillDelete(e *skills.Entry) {
	what := "已删除 " + e.Name + "，文件在 MyMind 的回收里"
	if e.Stored {
		what = "已删除 " + e.Name + "，各处的链接也拿掉了，文件在 MyMind 的回收里"
	}
	if a.skillDo(what, func() (skills.Undo, error) { return skills.Delete(a.skills.env, e) }) && a.skills.sel == e.Key {
		a.skills.sel = ""
	}
}
