package main

import (
	"context"
	"fmt"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/skills"
)

// 技能 is the skills of the AI coding agents on this computer, the fourth
// place of the top row, after 收集 (internal/skills): which agents there
// are, which skills each has, every session's, a plugin's or a tool's
// own, and what is wrong with any. A skill taken in is kept once, in
// ~/.agents/skills, the agents' common place (skillsStore), which Codex
// reads itself and the others by links; a switch a tool links it or
// takes the link out, and the store goes with the maps to the other
// computers (a mount of the sync, at .skills), which offer to link what
// this one linked. The agents are found by the table of internal/skills,
// a newer one of which is fetched from mindmap-models' release once a
// day, and an agent the table does not know by its folder of skills.
// Built to the draft https://claude.ai/artifact/SUEZAk4SLoJ76BxsM9LXDE.

// skillsTableURL is where a newer table of the agents is: an agent come
// out since the app was built is known by it, with no new version. The
// workflow agent-tools publishes internal/skills/tools.json there when
// it changes on main, beside the update files (mygo.json's updates.url).
const skillsTableURL = "https://github.com/wuyunyoujiduo-jpg/mindmap-models/releases/download/desktop-latest/agent-tools.json"

// skillsState is the page's.
type skillsState struct {
	report    *skills.Report
	env       skills.Env
	hooks     map[string]bool // whether the app's hooks are in a tool it connects, by its ID
	busy      bool            // a scan goes on
	tidy      bool            // the next scan is the first as the app opens (skillsTidyOnOpen)
	again     bool            // and another was asked for meanwhile
	say       bool            // the scan was asked for by its key: said when it is in
	stamp     string          // the folders of skills as the last scan left them (skills.Stamp)
	scanned   time.Time
	counted   time.Time // when the uses were last counted
	tool      string    // the tool narrowed to; with one, side is ""
	side      string    // the part of the left column: "", needs, unused, global, plugin, bundled, others
	moreTools bool      // the tools with no skill shown in the left column
	find      string
	sel       string // the key of the skill chosen
	want      string // the name of one to choose once the scan is in (showSkill)
	diff      *skillDiff
	diffOn    bool
}

// skillDiff is a tool's copy of a skill beside MyMind's.
type skillDiff struct {
	key, tool string
	lines     []skills.Line
}

// skillsStore is MyMind's folder of skills: ~/.agents/skills, the AI
// agents' common place (the user's choice, 0.100.7), which Codex reads
// itself and the others by links; synced with the maps as .skills
// (syncConfig). Before, it was the maps folder's .skills (oldSkillsStore),
// moved there as the app opens (skillsMigrate).
func skillsStore(home string) string { return filepath.Join(home, ".agents", "skills") }

// skillsKeep is MyMind's own beside it, which no tool reads: what is put
// away and what is turned off.
func skillsKeep(home string) string { return filepath.Join(home, ".agents", ".mymind") }

// oldSkillsStores are where the store was before 0.100.7.
func (a *app) oldSkillsStores(home string) []string {
	out := []string{filepath.Join(home, ".mymind-skills")}
	if a.dir != "" {
		out = append(out, filepath.Join(a.dir, ".skills"))
	}
	return out
}

// skillsMigrate moves the store of before into ~/.agents/skills, as the
// app opens and before the sync, which syncs the new place at the same
// path of the repository. The links are mended by the scan after.
func (a *app) skillsMigrate() {
	home, _ := os.UserHomeDir()
	if home == "" {
		return
	}
	olds := []string{}
	for _, o := range a.oldSkillsStores(home) {
		if isDir(o) {
			olds = append(olds, o)
		}
	}
	if len(olds) == 0 {
		return
	}
	// No repositories: what the old store kept of a project's (_projects)
	// stays where it is, the links to it in the repositories still good.
	env := skills.Env{Home: home, Store: skillsStore(home), Keep: skillsKeep(home), Table: skillsTable()}
	n := 0
	for _, o := range olds {
		m, err := skills.Migrate(env, o)
		n += m
		if err != nil {
			a.tell("技能没有全部搬到 ~/.agents/skills：" + err.Error())
			return
		}
	}
	if n > 0 {
		a.tell(fmt.Sprintf("技能搬到了 ~/.agents/skills（各个 AI 工具通用的位置），共 %d 个，链接已经接好", n))
	}
}

// machineName is this computer's, as the other computers see it.
func machineName() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "computer"
	}
	return strings.TrimSuffix(h, ".local")
}

// skillsTable is the table of agents: the built one, with the newer one
// fetched, if any.
func skillsTable() []skills.Tool {
	base := skills.Builtin()
	if p := skillsTableCache(); p != "" {
		if data, err := os.ReadFile(p); err == nil {
			if newer := skills.Table(data); newer != nil {
				return skills.Merge(base, newer)
			}
		}
	}
	return base
}

func skillsTableCache() string {
	if p := configPath(); p != "" {
		return filepath.Join(filepath.Dir(p), "agent-tools.json")
	}
	return ""
}

// skillsFetchTable fetches the newer table, once a day.
func (a *app) skillsFetchTable() {
	p := skillsTableCache()
	if p == "" {
		return
	}
	if fi, err := os.Stat(p); err == nil && a.now().Sub(fi.ModTime()) < 24*time.Hour {
		return
	}
	get := a.pluginGet
	a.async(func() (any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		data, err := get(ctx, skillsTableURL)
		if err != nil || skills.Table(data) == nil {
			return nil, err
		}
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		return nil, atomicfile.Write(p, data, 0o644)
	}, func(any, error) {})
}

// skillsScan is what a scan gives back.
type skillsScan struct {
	env    skills.Env
	report *skills.Report
	hooks  map[string]bool
	stamp  string
}

// skillsRescan scans the skills again, away from the window's work.
func (a *app) skillsRescan() {
	if a.skills.busy {
		a.skills.again = true
		return
	}
	home, _ := os.UserHomeDir()
	// The skills of a project, in its repository, are not looked at: the
	// user leaves them to the repository (0.100.7).
	env := skills.Env{Home: home, Store: skillsStore(home), Keep: skillsKeep(home), Machine: machineName(), Since: a.now().AddDate(0, 0, -30),
		Marked: maps.Clone(a.cfg.SkillsMarked)}
	// The uses are counted once an hour: a scan comes whenever the app is
	// come back to, and the records it reads are large.
	if r := a.skills.report; r != nil && a.now().Sub(a.skills.counted) < time.Hour {
		env.Used = r.Used
	} else {
		a.skills.counted = a.now()
	}
	a.skills.busy = true
	a.async(func() (any, error) {
		env.Table = skillsTable()
		r := skills.Scan(env)
		if skills.Repair(env, r) > 0 {
			r = skills.Scan(env)
		}
		_ = skills.Remember(env, r)
		hooks := map[string]bool{}
		for _, t := range r.Tools {
			if in, takes := hooksIn(t.ID); takes {
				hooks[t.ID] = in
			}
		}
		// The folders as this scan leaves them, its own mending done.
		return skillsScan{env, r, hooks, skills.Stamp(env)}, nil
	}, func(v any, err error) {
		a.skills.busy = false
		if s, ok := v.(skillsScan); ok {
			a.skills.env, a.skills.report, a.skills.hooks, a.skills.scanned = s.env, s.report, s.hooks, a.now()
			a.skills.stamp = s.stamp
			a.skillsNoticeTools()
			if want := a.skills.want; want != "" { // a link opened before the scan was in (showSkill)
				a.skills.want = ""
				if e := a.skillNamed(want); e != nil {
					a.skills.sel = e.Key
				}
			}
			if a.skills.tidy { // the first scan of a run: what loses nothing is done by itself
				a.skills.tidy = false
				a.skillsTidyOnOpen()
			}
		}
		if a.skills.again {
			a.skills.again = false
			a.skillsRescan()
			return
		}
		if a.skills.say { // asked for by its key: said now that it is in, not as it began
			a.skills.say = false
			a.tell("扫过了各个工具的技能目录")
		}
	})
}

// skillsActive looks at the skills again when the app is come back to: a
// tool may have been installed, a skill written, meanwhile. With 技能
// shown it scans. With another page shown it asks only whether a folder
// of skills changed (skills.Stamp, which reads no file) and scans if one
// did: a scan sums every file of every skill and walks the plugins'
// folders, which every return to the app paid for, the page open or not.
// The page scans as it is opened (showSkills).
func (a *app) skillsActive() {
	a.holidaysFetch() // a day may have gone by: next year's notice may be out
	if a.skills.busy || a.now().Sub(a.skills.scanned) <= 10*time.Second {
		return
	}
	if a.skills.report == nil || a.place() == placeSkills {
		a.skillsRescan()
		return
	}
	env, was := a.skills.env, a.skills.stamp
	a.async(func() (any, error) { return skills.Stamp(env), nil }, func(v any, _ error) {
		if now, _ := v.(string); now != was && a.skills.stamp == was {
			a.skillsRescan()
		}
	})
}

// skillsNoticeTools learns the tools found; those not seen before are
// new, and said so on the page. The first scan learns them all.
func (a *app) skillsNoticeTools() {
	r := a.skills.report
	if r == nil {
		return
	}
	if !a.cfg.SkillsScanned {
		a.cfg.SkillsScanned = true
		for _, t := range r.Tools {
			a.cfg.SkillsSeen = append(a.cfg.SkillsSeen, t.ID)
		}
		a.cfg.save()
	}
}

// skillsFresh is the tools found that were not before.
func (a *app) skillsFresh() []skills.Tool {
	var out []skills.Tool
	if r := a.skills.report; r != nil && a.cfg.SkillsScanned {
		for _, t := range r.Tools {
			if !slices.Contains(a.cfg.SkillsSeen, t.ID) {
				out = append(out, t)
			}
		}
	}
	return out
}

func (a *app) skillSeen(id string) {
	if !slices.Contains(a.cfg.SkillsSeen, id) {
		a.cfg.SkillsSeen = append(a.cfg.SkillsSeen, id)
		a.cfg.save()
	}
}

// skillState is what a skill's row says of it, and in what color: a
// fault in the danger's, what waits for the user in the accent's.
func skillState(t *ui.Theme, e *skills.Entry) (string, style.Color) {
	differs, alike, gone := false, false, false
	for _, c := range e.Copies {
		switch {
		case c.State == skills.Diverged:
			differs = true
		case c.State == skills.Same:
			alike = true
		case c.State == skills.Dangling:
			gone = true
		}
	}
	switch {
	// Another's to keep: shown, never for the user to mend.
	case e.Scope == skills.Plugin:
		return "插件的，只读", faint(t)
	case e.Scope == skills.Bundled:
		return "工具自带，只读", faint(t)
	case len(e.Copies) == 0 && len(e.Others) > 0:
		return "在别的电脑上", t.Accent
	case len(e.Issues) > 0:
		return "有问题", t.Danger
	case gone:
		return "链接指向的没了", t.Danger
	case differs: // a tool's own copy beside MyMind's, not alike: which, the user says
		return "有一份不一样的", t.Accent
	case alike:
		return "有一份重复的", t.Accent
	case e.Disabled:
		return "停用了", faint(t)
	case !e.Stored:
		return "未收进", faint(t)
	case len(e.Copies) == 0:
		return "没有工具在用", faint(t)
	}
	return "已链接", t.Success
}

// skillNeeds tells whether a skill is for the user to look at.
func skillNeeds(e *skills.Entry) bool {
	if e.Secret && !e.ReadOnly() {
		return true
	}
	switch s, _ := skillState(&ui.Theme{}, e); s {
	case "在别的电脑上", "有问题", "被全局的盖住", "链接被提交了", "链接指向的没了", "有一份不一样的", "有一份重复的":
		return true
	}
	return false
}

// skillsNeedCount is the count of the left column's row.
func (a *app) skillsNeedCount() int {
	n := 0
	if r := a.skills.report; r != nil {
		for _, e := range r.Entries {
			if skillNeeds(e) {
				n++
			}
		}
	}
	return n
}

// skillsShown is the skills the page shows, by what the left column
// narrows to (a part and a tool, together) and the words looked for.
func (a *app) skillsShown() []*skills.Entry {
	r := a.skills.report
	if r == nil {
		return nil
	}
	find := strings.ToLower(strings.TrimSpace(a.skills.find))
	var out []*skills.Entry
	for _, e := range r.Entries {
		if a.skills.tool != "" && e.Copies[a.skills.tool] == nil && !slices.Contains(othersTools(e), a.skills.tool) {
			continue
		}
		if !skillInPart(e, a.skills.side) {
			continue
		}
		if find != "" && !strings.Contains(strings.ToLower(e.Name+" "+e.Description), find) {
			continue
		}
		out = append(out, e)
	}
	return out
}

// skillInPart tells whether a skill is of a part of the left column.
func skillInPart(e *skills.Entry, part string) bool {
	switch {
	case part == "":
		return true
	case part == "needs":
		return skillNeeds(e)
	case part == "unused":
		return e.Used == 0 && len(e.Copies) > 0 && !e.ReadOnly()
	case part == "global":
		return e.Scope == skills.Global && !skillElsewhere(e)
	case part == "plugin":
		return e.Scope == skills.Plugin
	case part == "bundled":
		return e.Scope == skills.Bundled
	case part == "others":
		return skillElsewhere(e)
	}
	return true
}

// skillElsewhere is a skill only another computer has linked.
func skillElsewhere(e *skills.Entry) bool { return len(e.Copies) == 0 && len(e.Others) > 0 }

func othersTools(e *skills.Entry) []string {
	var out []string
	for _, ts := range e.Others {
		out = append(out, ts...)
	}
	return out
}

// showSkills shows 技能, the AI agents' skills, looked at again when it
// was not lately.
func (a *app) showSkills() {
	if onPhone { // the agents are the computers' (phone.go)
		a.tell("技能在电脑上的 MyMind 里管理")
		return
	}
	a.showLibrary()
	a.skillsOpen = true
	if a.skills.report == nil || a.now().Sub(a.skills.scanned) > 10*time.Second {
		a.skillsRescan()
	}
}

// skillsToolCount is how many skills a tool has here.
func (a *app) skillsToolCount(id string) int {
	n := 0
	for _, e := range a.skills.report.Entries {
		if c := e.Copies[id]; c != nil && c.State != skills.Dangling {
			n++
		}
	}
	return n
}

// skillsSide is 技能's left column, the one way to narrow its page: what
// to look at, where the skills are loaded, and the tools, those with
// skills first and the others folded (sixteen tools as cards on the page
// were too many to take in, the user found). One row of it is chosen at a
// time, a part or a tool: 全局 and Claude Code chosen together read to
// the user as one kind of condition said twice (0.100.8); a tool's skills
// are told by where they are loaded in the list's own groups.
func (a *app) skillsSide() {
	c := ui.Current()
	a.sidePane("skills-side", func() {
		r := a.skills.report
		if r == nil {
			skeleton("skills-side", 0.8, 0.6, 0.7)
			return
		}
		part := func(id, name, icon string, count int, danger bool) {
			on := a.skills.side == id && a.skills.tool == ""
			n := ""
			if count > 0 {
				n = fmt.Sprint(count)
			}
			row := sideRowTrail("part:"+id, name, n, on, sideIcon(icon), func(bool) {
				if n != "" {
					sideCount(n, on, danger && !on)
				}
			})
			// TODO(mygo 1.0): this handler changes a.skills.side, a.skills.tool, a.skills.sel, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			row.OnClick(func() {
				a.skills.side, a.skills.tool, a.skills.sel = id, "", ""
			})
		}
		count := func(id string) int {
			n := 0
			for _, e := range r.Entries {
				if skillInPart(e, id) {
					n++
				}
			}
			return n
		}
		part("", "全部", "puzzle", count(""), false)
		part("needs", "要处理", "alarm-clock", count("needs"), true)
		part("unused", "30 天没用过", "history", count("unused"), false)
		sideHead("范围")
		part("global", "全局", "layers", count("global"), false)
		if n := count("plugin"); n > 0 {
			part("plugin", "插件带的", "plug", n, false)
		}
		if n := count("bundled"); n > 0 {
			part("bundled", "工具自带的", "archive", n, false)
		}
		if n := count("others"); n > 0 {
			part("others", "别的电脑上的", "sync", n, false)
		}
		sideHead("工具")
		tools := slices.Clone(r.Tools)
		counts := map[string]int{}
		for _, tl := range tools {
			counts[tl.ID] = a.skillsToolCount(tl.ID)
		}
		slices.SortStableFunc(tools, func(x, y skills.Tool) int { return counts[y.ID] - counts[x.ID] })
		var empty []skills.Tool
		toolRow := func(tl skills.Tool) {
			on := a.skills.tool == tl.ID
			tip := fmt.Sprintf("每次会话先读约 %d 字的技能说明", r.Load(tl.ID))
			if in, takes := a.skills.hooks[tl.ID]; takes {
				tip += map[bool]string{true: " · 已连接 MyMind", false: " · 还没连接 MyMind"}[in]
			}
			row := sideRow("tool:"+tl.ID, tl.Name, fmt.Sprint(counts[tl.ID]), on, func(bool) {
				ui.Box().Style(style.Width(sideIconSize), style.Height(22)).Style(style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).PassThrough(true).Children(func() { toolMark(tl, 18) })
			}).Tooltip(tip)
			row.OnClick(func() {
				a.skills.sel = ""
				if on {
					a.skills.tool = ""
				} else {
					a.skills.tool, a.skills.side = tl.ID, ""
				}
			})
		}
		for _, tl := range tools {
			if counts[tl.ID] == 0 && a.skills.tool != tl.ID {
				empty = append(empty, tl)
				continue
			}
			toolRow(tl)
		}
		if len(empty) > 0 {
			name := fmt.Sprintf("另外 %d 个没有技能", len(empty))
			if a.skills.moreTools {
				name = "收起没有技能的"
			}
			names := make([]string, len(empty))
			for i, tl := range empty {
				names[i] = tl.Name
			}
			more := sideRow("tools-more", name, "", false, func(bool) {
				ui.Box().Style(style.Width(sideIconSize), style.Height(22)).Style(style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true)).PassThrough(true).Children(func() { chevron(faint(c.Theme())) })
			}).Tooltip(strings.Join(names, "、"))
			// TODO(mygo 1.0): this handler changes a.skills.moreTools, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			more.OnClick(func() {
				a.skills.moreTools = !a.skills.moreTools
			})
			if a.skills.moreTools {
				for _, tl := range empty {
					toolRow(tl)
				}
			}
		}
	}, nil)
}

// skillsPage is 技能: its head, the page and, at the right, what is
// chosen.
func (a *app) skillsPage() {
	ui.Row().Key("skills-page").Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Align(style.Stretch)).Label("技能").Children(func() {
		ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
			ui.ScrollView().Key("skills-scroll").Style(style.Grow(1), style.Basis(0), style.MinHeight(0)).Children(func() {
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				pageColumn("skills-column", false).Style(style.MaxWidth(1036), style.Gap(6)).Style(style.Padding(0, pagePad(), 40)).Children(func() {
					sub := ""
					var fs []figure
					if r := a.skills.report; r != nil {
						sub = fmt.Sprintf("%d 个编程工具", len(r.Tools))
						n := 0
						for _, e := range r.Entries {
							if len(e.Copies) > 0 || e.Stored {
								n++
							}
						}
						fs = []figure{{n, "个技能"}, {a.skillsNeedCount(), "个要处理"}}
						if tl, ok := r.Tool(a.skills.tool); ok {
							fs = append(fs, figure{r.Load(tl.ID), "字 · " + tl.Name + " 每次会话先读"})
						}
					}
					pageHead("skills-head", "AI 技能", sub, fs, func() {
						if busyClicked(busyKey("重新扫描", "再看一遍各个工具的技能目录", a.skills.busy, true, false), a.skills.busy, true) {
							a.later(func() {
								a.skills.say = true // said when the scan is in (skillsRescan)
								a.skillsRescan()
							})
						}
					})
					a.skillsView()
				})
			})
		})
		a.skillsSheet()
	})
}

// skillsView is the page under its head.
func (a *app) skillsView() {
	r := a.skills.report
	if r == nil {
		if !a.skills.busy {
			a.later(a.skillsRescan)
		}
		skeleton("skills", 0.7, 0.5, 0.9, 0.6, 0.8, 0.4)
		return
	}
	// Where the one copy is, a line.
	ui.Row().Key("skills-store").Style(style.Gap(4), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
		ui.Text("技能只存一份，在 "+tildePath(a.skills.env.Store, a.skills.env.Home)+"：Codex 直接读，其他工具用链接。").
			Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		textLink(revealWord(), revealWord()+"技能的目录").OnClick(func() {
			if isDir(a.skills.env.Store) {
				a.plat.ShowInFolder(a.skills.env.Store)
			} else {
				a.tell("还没有收进来的技能")
			}
		})
	})
	a.skillsSuggest()
	// What narrows the page, with its ✕, and the words looked for.
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Row().Key("skills-filters").Style(style.Gap(6), style.GapY(6), style.Wrap(true), style.Align(style.Center), style.Width(style.Fill)).Style(style.Margin(10, 0, 2)).Children(func() {
		if a.skills.side != "" {
			name := map[string]string{"needs": "要处理", "unused": "30 天没用过", "global": "全局", "plugin": "插件带的", "bundled": "工具自带的", "others": "别的电脑上的"}[a.skills.side]
			if filterChip(name) {
				a.skills.side = ""
			}
		}
		if tl, ok := r.Tool(a.skills.tool); ok && filterChip(tl.Name) {
			a.skills.tool = ""
		}
		ui.Spacer()
		searchBox("skills-find", &a.skills.find, "找技能", "找技能", "按名字和说明找", 180)
	})
	shown := a.skillsShown()
	if len(shown) == 0 {
		switch {
		case strings.TrimSpace(a.skills.find) != "":
			emptyState("skills-found", "search", "没有找到", "没有名字或说明里含「"+strings.TrimSpace(a.skills.find)+"」的技能。", func() {
				// TODO(mygo 1.0): this handler changes a.skills.find, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				textKey("清除搜索", "清除搜索", "").OnClick(func() {
					a.skills.find = ""
				})
			})
		case len(r.Tools) == 0:
			emptyState("skills-none", "puzzle", "没有找到 AI 编程工具", "装上 Claude Code、Codex、Grok Build 这类工具后，它们的技能会出现在这里。", nil)
		case a.skills.side == "" && a.skills.tool == "":
			emptyState("skills-none", "puzzle", "还没有技能", "技能是一个带 SKILL.md 的文件夹，放在工具的 skills 目录里，比如 ~/.claude/skills。", nil)
		case a.skills.side == "needs":
			emptyState("skills-none", "circle-check", "都好好的", "没有要处理的技能。", nil)
		default:
			emptyState("skills-none", "puzzle", "这里没有技能", "换一个工具或范围看看。", nil)
		}
		return
	}
	a.skillsTable(shown)
}

// tildePath is p with the home as ~.
func tildePath(p, home string) string {
	if home != "" && (p == home || strings.HasPrefix(p, home+string(filepath.Separator))) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
