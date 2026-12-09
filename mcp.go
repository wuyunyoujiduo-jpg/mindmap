package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/embed"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/mcp"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/versions"
)

// The folders of the maps' code chosen on this computer are the settings'
// (config.Projects, projectOf): the server, which is this program, reads
// them as they are kept, and keeps one an agent gives it (set_baseline's
// project_dir) where the app keeps one chosen in it. With no settings yet,
// the app never run here, it is kept while the server runs, and no file
// of settings is made of that alone.
func init() {
	heldProjects, holdProject := mcp.ProjectsHere, mcp.KeepProjectHere
	mcp.ProjectsHere = func() map[string]string {
		here := heldProjects()
		for path, dir := range loadConfig().Projects {
			here[path] = dir
		}
		return here
	}
	mcp.KeepProjectHere = func(path, dir string) {
		holdProject(path, dir)
		if _, err := os.Stat(configPath()); err != nil {
			return
		}
		c := loadConfig()
		if c.Projects[path] == dir {
			return
		}
		if c.Projects == nil {
			c.Projects = map[string]string{}
		}
		c.Projects[path] = dir
		c.save()
	}
}

// serveMCP runs the MCP server on the maps folder of the settings, or the
// one --dir names.
func serveMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	dir := fs.String("dir", "", "the maps folder (default: the app's)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *dir == "" {
		*dir = loadConfig().Dir
	}
	if *dir == "" {
		*dir = defaultDir()
	}
	abs, err := filepath.Abs(*dir)
	if err != nil {
		return err
	}
	if _, err := os.Stat(abs); err != nil {
		return fmt.Errorf("导图文件夹不存在：%s", abs)
	}
	s := mcpServer(abs)
	s.LoadEmbedder = mcpEmbedder(loadConfig(), loadLocalModel)
	return s.Serve(os.Stdin, os.Stdout)
}

// mcpEmbedder sets up what finds clips by meaning, when the server first
// searches the library and not as it starts: every session of an agent
// starts a server, the local model is tens of megabytes to read, and few
// sessions search.
func mcpEmbedder(cfg config, local func() *embed.Model) func() library.Embedder {
	return func() library.Embedder {
		if cfg.NoEmbed {
			return library.Embedder{}
		}
		return library.Embedder{URL: cfg.EmbedURL, Key: cfg.EmbedKey, Model: cfg.EmbedModel, Local: local()}
	}
}

// mcpServer is the server of the maps in dir, for an agent working in the
// folder the program runs in.
func mcpServer(dir string) *mcp.Server {
	s := &mcp.Server{Dir: dir, Versions: versions.Store{Dir: versionsDir()}, Version: version, Now: time.Now}
	s.Cwd, _ = os.Getwd()
	if v := versionsDir(); v != "" {
		s.StateDir = filepath.Join(filepath.Dir(v), "agents")
	}
	return s
}

// serveHook answers a hook of Claude Code, and of Codex and Grok Build,
// whose hooks are as its are (internal/mcp/hook.go): "start"
// prints the brief of the project the session is in, "stop" has the agent
// record the session before it stops when the code changed. What Claude
// Code says of the session is JSON on stdin. A hook never fails: an agent
// is not to be held up by its record.
func serveHook(args []string) {
	if len(args) == 0 {
		return
	}
	// Whatever goes wrong here ends quietly: a program that stops with an
	// error is read by the agent as a hook that forbids it to go on.
	defer func() { _ = recover() }()
	var in struct {
		Cwd     string `json:"cwd"`
		Active  bool   `json:"stop_hook_active"`
		Active2 bool   `json:"stopHookActive"` // as Grok Build spells it
	}
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice == 0 {
		if data, err := io.ReadAll(io.LimitReader(os.Stdin, 1<<20)); err == nil {
			_ = json.Unmarshal(data, &in)
		}
	}
	dir := loadConfig().Dir
	if dir == "" {
		dir = defaultDir()
	}
	if _, err := os.Stat(dir); err != nil {
		return
	}
	s := mcpServer(dir)
	if in.Cwd == "" {
		in.Cwd = s.Cwd
	}
	s.Cwd = in.Cwd
	switch args[0] {
	case "start":
		fmt.Print(s.HookStart(in.Cwd))
	case "stop":
		fmt.Print(s.HookStop(in.Cwd, in.Active || in.Active2))
	}
}

// hookCommands are the hooks of Claude Code and the command of each.
func hookCommands(exe string) map[string]string {
	return map[string]string{"SessionStart": fmt.Sprintf("%q hook start", exe), "Stop": fmt.Sprintf("%q hook stop", exe)}
}

// agentTool is an AI coding agent of the terminal that the app connects:
// the command that adds the MCP server to it, and the file its hooks go
// into. The three keep their hooks as Claude Code does (an event, groups,
// commands), Codex in a file of hooks and Grok Build in a folder of them.
type agentTool struct {
	name, note string
	cmd        string // run in a terminal, adds the MCP server
	hooks      string // the file the hooks go into
	hooksAt    string // that file, as the user is told
	after      string // what is left to do once they are in
}

func agentTools(exe string) []agentTool {
	home, _ := os.UserHomeDir()
	return []agentTool{
		{"Claude Code", "Anthropic 的编程工具", fmt.Sprintf("claude mcp add mymind --scope user -- %q mcp", exe),
			filepath.Join(home, ".claude", "settings.json"), "~/.claude/settings.json", "新开的会话生效"},
		{"Codex", "OpenAI（ChatGPT）的编程工具", fmt.Sprintf("codex mcp add mymind -- %q mcp", exe),
			filepath.Join(home, ".codex", "hooks.json"), "~/.codex/hooks.json", "在 Codex 里输入 /hooks 确认信任后生效"},
		{"Grok Build", "xAI（Grok）的编程工具", fmt.Sprintf("grok mcp add mymind -- %q mcp", exe),
			filepath.Join(home, ".grok", "hooks", "mymind.json"), "~/.grok/hooks/mymind.json", "新开的会话生效"},
	}
}

// installHooks adds the hooks to an agent's settings at path, leaving
// what else is there, and replaces those of the app put there before (the
// app may have moved). It reports whether the file changed.
func installHooks(path, exe string) (bool, error) {
	settings := map[string]any{}
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &settings); err != nil {
			return false, fmt.Errorf("读不懂 %s：%v", path, err)
		}
	case !os.IsNotExist(err):
		return false, err
	}
	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	changed := false
	for event, cmd := range hookCommands(exe) {
		groups, _ := hooks[event].([]any)
		var kept []any
		have := false
		for _, g := range groups {
			ours, same := false, false
			if gm, ok := g.(map[string]any); ok {
				hs, _ := gm["hooks"].([]any)
				for _, h := range hs {
					if hm, ok := h.(map[string]any); ok {
						c, _ := hm["command"].(string)
						if strings.HasSuffix(c, " hook "+strings.ToLower(strings.TrimPrefix(event, "Session"))) && strings.Contains(c, "MyMind") {
							ours, same = true, c == cmd
						}
					}
				}
			}
			if ours && (!same || have) {
				changed = true
				continue
			}
			have = have || ours
			kept = append(kept, g)
		}
		if !have {
			kept = append(kept, map[string]any{"hooks": []any{map[string]any{"type": "command", "command": cmd}}})
			changed = true
		}
		hooks[event] = kept
	}
	if !changed {
		return false, nil
	}
	settings["hooks"] = hooks
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	if len(data) > 0 { // what was there, should it be wanted back
		_ = os.WriteFile(path+".mymind-backup", data, 0o600)
	}
	return true, atomicfile.Write(path, append(out, '\n'), 0o644)
}

// executable is the path of the app's program, which agents run.
func executable() string {
	p, err := os.Executable()
	if err != nil {
		return "/Applications/MyMind.app/Contents/MacOS/MyMind"
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// mcpView explains how to connect an AI coding agent to the maps, with
// what to paste where; after its draft (0.117.11): the four things an
// agent does in figures, the tools that run in a terminal as rows, the
// others' two ways as quiet tabs over one block to copy.
func (a *app) mcpView() {
	defer wrote(inWindows)
	c := ui.Current()
	t := themeNow(c)
	modal("mcp", &a.mcpOpen, func() {
		exe := executable()
		json := fmt.Sprintf("{\n  \"mcpServers\": {\n    \"mymind\": {\n      \"command\": %q,\n      \"args\": [\"mcp\"]\n    }\n  }\n}", exe)
		rule := "这个项目在 MyMind 里有一张导图（通过 mymind MCP 工具访问，不用传导图名）。\n" +
			"- 开始工作前先调 project_brief，了解在做什么、定过什么；\n" +
			"- 开始或完成任务时用 update_node 改状态；新想到的待办和发现的问题用 capture 记下，不要自己调整导图结构；\n" +
			"- 在几个方案里做了取舍，用 log_decision 记下决定、原因和没选的方案；\n" +
			"- 结束前用 log_session 用一两句话记下这次做了什么，留下的事放进 todos。"
		ui.Column().Style(style.Width(modalRoom("mcp", 720))).Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(10), style.Width(style.Fill), style.Padding(0, 0, 14)).Children(func() {
					defer wrote(inWindows)
					ui.Text("连接 AI 编程工具").Style(style.FontSize(textWindow), style.FontWeight(700), style.NoShrink(true))
					mono(ui.Text("MCP").Style(style.FontSize(11), style.LetterSpacing(0.4), style.TextColor(faint(t)), style.Grow(1)))
					modalClose(&a.mcpOpen)
				})
				ui.Box().Style(style.Height(1), style.Width(style.Fill), style.Background(hairline(t)))
			})
			ui.Text("让 Claude Code、Codex、Cursor 等把做了什么记到 MyMind：一个项目一张导图，按代码仓库自动对上，没有就新建。AI 记下的待办放在「待整理」下，结构由你来定；每次修改都进历史版本，可以对比和恢复。").
				Style(style.FontSize(textSmall), style.TextColor(ink2(t)), style.LineHeight(1.6), style.Margin(16, 0, 0))
			mcpSteps(t)
			// The agents that run in a terminal: a command that connects each,
			// and the hooks, which make the record not depend on its memory.
			ui.Row().Style(style.Gap(10), style.Align(style.Center), style.Margin(22, 0, 8), style.Width(style.Fill)).Children(func() {
				partName("终端里的工具")
				ui.Text("每台电脑一次：复制命令到终端运行，再点「装上」，会话开始自动读简报、收工自动记下").
					Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0))
			})
			ui.Column().Style(style.Width(style.Fill), style.Radius(10), style.BorderWidth(1), style.BorderColor(hairline(t))).Children(func() {
				for i, tool := range agentTools(exe) {
					row := ui.Row().Key("agent:"+tool.name).Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill), style.Padding(10, 12, 10, 16))
					if i > 0 {
						row.Style(style.BorderWidth(1, 0, 0, 0), style.BorderColor(hairline(t)))
					}
					row.Children(func() {
						ui.Column().Style(style.Gap(2), style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0)).Children(func() {
							ui.Text(tool.name).Style(style.FontSize(14), style.FontWeight(600))
							ui.Text(tool.note).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
						})
						ghostButton("复制命令", "复制 "+tool.name+" 的命令："+tool.cmd).OnClick(func() {
							defer wrote(inServices)
							a.plat.CopyText(tool.cmd)
							a.tell("已复制，粘贴到终端运行")
						})
						softButton("装上", "加到 "+tool.hooksAt+" 里").Label("给 " + tool.name + " 装上").OnClick(func() {
							a.later(func() {
								switch changed, err := installHooks(tool.hooks, exe); {
								case err != nil:
									a.tell("没有装上：" + err.Error())
								case changed:
									a.tell("已装到 " + tool.name + "，" + tool.after)
								default:
									a.tell("已经装过了")
								}
							})
						})
					})
				}
			})
			// The others: their config, or the words for a project's rules,
			// one at a time under quiet tabs.
			ways := []struct{ name, says, body, copied string }{
				{"MCP 配置文件", "Cursor、Claude Desktop 等：加到它的 MCP 配置文件", json, "复制配置"},
				{"项目规则", "不能装上的工具：加到项目的规则里（CLAUDE.md、AGENTS.md、Cursor 规则）", rule, "复制说明"},
			}
			way := ways[min(max(a.mcpTab, 0), len(ways)-1)]
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.Margin(22, 0, 0), style.Width(style.Fill)).Children(func() {
				partName("其他工具").Style(style.Margin(0, 8, 0, 0))
				for i, w := range ways {
					on := i == a.mcpTab
					b := ui.Box().Key("mcp-way:"+w.name).Style(style.Height(28), style.Padding(0, 10), style.Radius(7), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Label(w.name)
					if on {
						b.Style(style.Background(chosen(t)))
					} else {
						b.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.05))))
					}
					b.Children(func() {
						tx := ui.Text(w.name).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
						if on {
							tx.Style(style.TextColor(t.Accent), style.FontWeight(600))
						}
					})
					b.OnClick(func() { defer wrote(inWindows); a.mcpTab = i })
				}
			})
			ui.Text(way.says).Style(style.FontSize(textCaption), style.TextColor(faint(t)), style.Margin(6, 0, 8))
			ui.Row().Key("mcp-body").Style(style.Gap(10), style.Align(style.Start), style.Width(style.Fill), style.MinHeight(176), // as tall on either tab: they jumped
				style.Padding(12, 10, 12, 14), style.Radius(10), style.Background(blockFill(t))).Children(func() {
				mono(ui.Text(way.body).Style(style.FontSize(12), style.LineHeight(1.55), style.TextColor(ink2(t)), style.Grow(1), style.Shrink(1), style.Basis(0), style.MinWidth(0))).Selectable()
				softButton("复制", way.copied).Label(way.copied).OnClick(func() {
					defer wrote(inServices)
					a.plat.CopyText(way.body)
					a.tell("已复制")
				})
			})
			ui.Row().Style(style.Align(style.Center), style.Width(style.Fill), style.Margin(20, 0, 0), style.Padding(12, 0, 0), style.BorderWidth(1, 0, 0, 0), style.BorderColor(hairline(t))).Children(func() {
				mono(ui.Text("导图文件夹 "+a.dir).Style(style.FontSize(11), style.TextColor(faint(t)), style.Shrink(1), style.MinWidth(0)))
			})
		})
	})
}

// mcpSteps is what an agent connected does, in four: in figures, as the
// draft has them; on a phone four lines.
func mcpSteps(t *ui.Theme) {
	steps := []string{"动手前读简报", "改任务状态", "记下待办和决策", "收工记一笔"}
	if narrowLayout { // four lines: cells one under another stood far taller than their words
		ui.Column().Key("mcp-steps").Style(style.Gap(6), style.Margin(14, 0, 0)).Children(func() {
			for i, st := range steps {
				ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
					mono(ui.Text(fmt.Sprintf("%02d", i+1)).Style(style.FontSize(11), style.FontWeight(600), style.TextColor(t.Accent)))
					ui.Text(st).Style(style.FontSize(textSmall))
				})
			}
		})
		return
	}
	ui.Row().Key("mcp-steps").Style(style.Width(style.Fill), style.Margin(14, 0, 0), style.Radius(10), style.BorderWidth(1), style.BorderColor(hairline(t))).Children(func() {
		for i, st := range steps {
			cell := ui.Column().Style(style.Gap(3), style.Padding(10, 12), style.Grow(1), style.Basis(0), style.MinWidth(0))
			if i > 0 {
				cell.Style(style.BorderWidth(0, 0, 0, 1), style.BorderColor(hairline(t)))
			}
			cell.Children(func() {
				mono(ui.Text(fmt.Sprintf("%02d", i+1)).Style(style.FontSize(11), style.FontWeight(600), style.TextColor(t.Accent)))
				ui.Text(st).Style(style.FontSize(12.5))
			})
		}
	})
}
