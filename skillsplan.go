package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/skills"
)

// skillsPlan is what can be done without the user's judgment, worked out
// from the scan, by kind: each a list of changes and what says them.
type skillsPlan struct {
	ops    []func() (skills.Undo, error)
	parts  []string // what is done, by kind: "收进 23 个技能"
	auto   []func() (skills.Undo, error)
	autoIs []string // of those, what is done by itself as the app opens
	fresh  []skills.Tool
	secret int // not taken in: it looks to hold a key
}

// skillsPlanned is the plan of the scan shown.
func (a *app) skillsPlanned() skillsPlan {
	defer wrote(inLib | inSkills)
	r := a.skills.report
	env := a.skills.env
	var p skillsPlan
	add := func(n int, say string, auto bool, ops []func() (skills.Undo, error)) {
		if len(ops) == 0 {
			return
		}
		p.ops = append(p.ops, ops...)
		p.parts = append(p.parts, fmt.Sprintf(say, n))
		if auto {
			p.auto = append(p.auto, ops...)
			p.autoIs = append(p.autoIs, fmt.Sprintf(say, n))
		}
	}
	// What the user said is a tool's own and MyMind still keeps: back to
	// the tool, by itself as the app opens.
	var back []func() (skills.Undo, error)
	for _, e := range r.Entries {
		if e.Stored && !e.ReadOnly() && a.cfg.SkillsMarked[e.Key] {
			linked := false
			for _, cp := range e.Copies {
				linked = linked || cp.State == skills.Linked
			}
			if linked {
				back = append(back, func() (skills.Undo, error) { return skills.GiveBack(env, e) })
			}
		}
	}
	add(len(back), "工具自带的 %d 个放回工具", true, back)
	// Copies alike that took a link's place: a link again, by itself too
	// (nothing is lost, the content being the same).
	var same, gone []func() (skills.Undo, error)
	for _, e := range r.Entries {
		if e.ReadOnly() {
			continue
		}
		for tool, cp := range e.Copies {
			switch cp.State {
			case skills.Same:
				same = append(same, func() (skills.Undo, error) { return skills.Resolve(env, e, tool, false) })
			case skills.Dangling:
				gone = append(gone, func() (skills.Undo, error) { return skills.Forget(e, tool) })
			}
		}
	}
	add(len(same), "%d 份一样的复制换回链接", true, same)
	add(len(gone), "拿掉 %d 个断了的链接", false, gone)
	// Skills each tool keeps a copy of: taken in, one copy and links.
	var take []func() (skills.Undo, error)
	for _, e := range r.Entries {
		if e.Stored || e.ReadOnly() || skillOwner(r, e) == "" {
			continue
		}
		if e.Secret {
			p.secret++
			continue
		}
		owner := skillOwner(r, e)
		take = append(take, func() (skills.Undo, error) { return skills.Adopt(env, e, owner) })
	}
	add(len(take), "收进 %d 个技能"+onlyLinks, false, take)
	// What another computer linked and this one has not.
	var here []func() (skills.Undo, error)
	for _, e := range r.Entries {
		if skillElsewhere(e) {
			here = append(here, func() (skills.Undo, error) { return skills.InstallHere(env, e, r.Tools) })
		}
	}
	add(len(here), "链接上别的电脑上的 %d 个技能", false, here)
	// A tool new here: the global skills linked to it. Those taken in by
	// this same click are linked by the next one's scan, which offers it.
	p.fresh = a.skillsFresh()
	var link []func() (skills.Undo, error)
	for _, tl := range p.fresh {
		for _, e := range r.Entries {
			if e.Stored && e.Scope == skills.Global && e.Copies[tl.ID] == nil {
				link = append(link, func() (skills.Undo, error) { return skills.Link(env, e, tl) })
			}
		}
	}
	if len(link) > 0 {
		names := make([]string, len(p.fresh))
		for i, tl := range p.fresh {
			names[i] = tl.Name
		}
		add(len(link), "把 %d 个技能链接到新装的 "+strings.Join(names, "、"), false, link)
	}
	return p
}

// onlyLinks is what a taking in says it leaves in the tools' folders,
// taken out of what is said where a copy stayed a folder (skills.Left).
const onlyLinks = "，各工具里只留一份链接"

// skillsOptimize does all of the plan in one click, with one 撤销: the
// user asked for one key that mends everything (0.100.6), where a card
// a kind, and one to give back what was taken in, stood at the head.
func (a *app) skillsOptimize() {
	p := a.skillsPlanned()
	for _, tl := range p.fresh {
		a.skillSeen(tl.ID)
	}
	if len(p.ops) == 0 {
		a.tell("没有要优化的")
		return
	}
	a.skillsBatch("一键优化做了 %d 处："+strings.Join(p.parts, "，"), p.ops)
}

// skillsTidyOnOpen does by itself, as the app opens, what puts things back
// as they were meant to be and loses nothing (the user asked for it rather
// than a card that stayed, 0.100.6): a tool's own given back, copies
// alike linked again; the links whose folder moved are mended by every
// scan (skills.Repair). Said in a toast, with 撤销.
func (a *app) skillsTidyOnOpen() {
	p := a.skillsPlanned()
	if len(p.auto) == 0 {
		return
	}
	a.skillsBatch("打开时自动整理了 %d 处："+strings.Join(p.autoIs, "，"), p.auto)
}

// skillsSuggest shows what can be done at the page's head: one key for
// all that needs no judgment, and the way to what does.
func (a *app) skillsSuggest() {
	c := ui.Current()
	t := themeNow(c)
	r := a.skills.report
	p := a.skillsPlanned()
	look := 0
	for _, e := range r.Entries {
		if !skillNeeds(e) || skillElsewhere(e) {
			continue
		}
		judged := false
		for _, cp := range e.Copies {
			judged = judged || cp.State == skills.Diverged
		}
		if judged || len(e.Issues) > 0 || e.Secret {
			look++
		}
	}
	fresh := len(p.fresh) > 0 && len(p.ops) == 0 // new tools, and nothing of MyMind's yet to link to them
	if len(p.ops) == 0 && look == 0 && !fresh {
		return
	}
	// A white card on its hairline, each thing to do a dot of how much it
	// weighs, the one to do at once the one key in the accent (0.118.3).
	edge := t.Text.Alpha(0.1)
	if t.Dark {
		edge = t.Text.Alpha(0.065)
	}
	ui.Column().Key("skills-suggest").Style(s.Padding(2, 16), s.Radius(radiusCard), s.Width(s.Fill), s.Background(cardColor(t)), s.Shadow(inLine(edge))).Style(s.Margin(10, 0, 0)).Children(func() {
		row := func(id, title string, lines []string, act, tip string, main bool, do func()) {
			dot := s.Palette.Accent
			if id == "look" {
				dot = t.Danger
			}
			ui.Row().Key("sugg:"+id).Style(s.MinHeight(56), s.Padding(11, 0), s.Gap(12), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot), s.NoShrink(true))
				ui.Column().Style(s.Gap(3), s.Grow(1), s.Shrink(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					ui.Text(title).Style(s.FontSize(textBody), s.FontWeight(600))
					for _, l := range lines {
						ui.Text(l).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45))
					}
				})
				var b ui.Element
				if main {
					b = accentButton(act, tip)
				} else {
					shown := act
					if id == "look" {
						shown += " ›" // it goes to them
					}
					b = textKey(shown, act, tip)
				}
				b.OnClick(func() {
					defer touch()
					a.later(do)
				})
			})
		}
		first := true
		if len(p.ops) > 0 {
			lines := make([]string, 0, len(p.parts)+1)
			for _, part := range p.parts {
				lines = append(lines, part)
			}
			if p.secret > 0 {
				lines = append(lines, fmt.Sprintf("像含密钥的 %d 个先不收", p.secret))
			}
			row("optimize", "可以一键优化", lines, "一键优化", "上面这些一次做完，一个撤销就能全部撤回", true, a.skillsOptimize)
			first = false
		}
		if fresh {
			names := make([]string, len(p.fresh))
			for i, tl := range p.fresh {
				names[i] = tl.Name
			}
			if !first {
				ui.Box().Style(s.Height(1), s.Margin(0, 0, 0, 18), s.Background(hairline(t)))
			}
			row("fresh", "发现新装的 "+strings.Join(names, "、"), []string{"按它们的技能目录认出来的。"}, "知道了", "", false, func() {
				for _, tl := range p.fresh {
					a.skillSeen(tl.ID)
				}
			})
			first = false
		}
		if look > 0 {
			if !first {
				ui.Box().Style(s.Height(1), s.Margin(0, 0, 0, 18), s.Background(hairline(t)))
			}
			row("look", fmt.Sprintf("还有 %d 个要你看一眼", look), []string{"格式不对、和全局同名、内容和 MyMind 的不一样、像含密钥：这些得你来定。"},
				"去看看", "", false, func() { defer wrote(inSkills); a.skills.side, a.skills.tool, a.skills.sel = "needs", "", "" })
		}
	})
}

// skillOwner is the tool whose copy of its own a skill would be taken in
// from: the first of the table's that has one (Claude Code's first).
func skillOwner(r *skills.Report, e *skills.Entry) string {
	for _, tl := range r.Tools {
		if cp := e.Copies[tl.ID]; cp != nil && cp.State == skills.Own {
			return tl.ID
		}
	}
	return ""
}

// skillsBatch does many changes as one, says how many (done holds a %d)
// and how many failed, and takes them all back by one 撤销.
func (a *app) skillsBatch(done string, ops []func() (skills.Undo, error)) {
	var undos []skills.Undo
	failed, left := 0, 0
	var first error
	for _, op := range ops {
		u, err := op()
		if l := (*skills.Left)(nil); errors.As(err, &l) { // done, but for copies that stay folders
			left += len(l.Paths)
			err = nil
		}
		if err != nil {
			failed++
			if first == nil {
				first = err
			}
			continue
		}
		undos = append(undos, u)
	}
	a.skillsRescan()
	msg := fmt.Sprintf(done, len(undos))
	if left > 0 {
		// Not only links: said so, and how they become links yet.
		msg = strings.Replace(msg, onlyLinks, "", 1) + fmt.Sprintf("；%d 份一样的复制正被占用，还没换成链接，过一会儿再点一键优化", left)
	}
	if failed > 0 {
		msg += fmt.Sprintf("；%d 个没做成：%v", failed, first)
	}
	if len(undos) == 0 {
		a.tell(msg)
		return
	}
	a.tellUndo(msg, func() {
		for i := len(undos) - 1; i >= 0; i-- {
			_ = undos[i]()
		}
		a.skillsRescan()
	})
}

// agentToolOf is the name, in agentTools, of the tool of id, which the
// app connects; "" for one it does not.
func agentToolOf(id string) string {
	return map[string]string{"claude": "Claude Code", "codex": "Codex", "grok": "Grok Build"}[id]
}

// hooksIn tells whether the app's hooks are in the tool's settings, and
// whether it is a tool the app connects; it reads them, in a scan.
func hooksIn(id string) (bool, bool) {
	name := agentToolOf(id)
	if name == "" {
		return false, false
	}
	for _, tl := range agentTools(executable()) {
		if tl.name == name {
			data, err := os.ReadFile(tl.hooks)
			return err == nil && strings.Contains(string(data), " hook start") && strings.Contains(string(data), "MyMind"), true
		}
	}
	return false, false
}
