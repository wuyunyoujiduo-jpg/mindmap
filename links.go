package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Links of nodes: to web pages, to the project's code, opened in the
// editor at their line, to other nodes, of this map or another, which
// the node linked to lists back, to clips, and to the AI agents' skills
// (skilllinks.go).

// Kinds of links.
const (
	linkWeb = iota
	linkFile
	linkNode
	linkClip
	linkSkill
	linkTag
)

// tagScheme starts the link a branch grown of a tag's clips keeps on its
// first topic, to that tag of 收集: "tag:name" (grow.go).
const tagScheme = "tag:"

// nodeScheme starts links to nodes: "mindmap:folder/map#id".
const nodeScheme = "mindmap:"

// editors open the project's files, by the setting's value.
var editors = []struct{ id, name string }{
	{"vscode", "VS Code"}, {"cursor", "Cursor"}, {"default", "默认程序"}, {"finder", revealWord()},
}

// parseLink tells what a link is: for a file, its path made absolute and
// its line; for a node, its map's path and its id.
func (a *app) parseLink(link string) (kind int, target string, line int) {
	link = strings.TrimSpace(link)
	switch {
	case strings.HasPrefix(link, clipScheme):
		return linkClip, strings.TrimPrefix(link, clipScheme), 0
	case strings.HasPrefix(link, skillScheme):
		return linkSkill, strings.TrimPrefix(link, skillScheme), 0
	case strings.HasPrefix(link, tagScheme):
		return linkTag, strings.TrimPrefix(link, tagScheme), 0
	case strings.HasPrefix(link, nodeScheme):
		rel, id, _ := strings.Cut(strings.TrimPrefix(link, nodeScheme), "#")
		path := a.path
		if rel != "" {
			path = filepath.Join(a.dir, filepath.FromSlash(rel)+model.Ext)
		}
		return linkNode, a.resolveNode(path, id) + "#" + id, 0
	case strings.HasPrefix(link, "http://"), strings.HasPrefix(link, "https://"), strings.HasPrefix(link, "mailto:"):
		return linkWeb, link, 0
	case strings.HasPrefix(link, "file://"):
		if u, err := url.Parse(link); err == nil {
			link = u.Path
		}
	}
	// A path, perhaps with ":line" (or ":line:column") after it.
	path := link
	if i := strings.LastIndex(path, ":"); i > 0 {
		rest := path[i+1:]
		if j := strings.LastIndex(path[:i], ":"); j > 0 { // :line:column
			if n, err := strconv.Atoi(path[j+1 : i]); err == nil {
				if _, err := strconv.Atoi(rest); err == nil {
					path, line = path[:j], n
				}
			}
		}
		if line == 0 {
			if n, err := strconv.Atoi(rest); err == nil {
				path, line = path[:i], n
			}
		}
	}
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, path[2:])
		}
	}
	if !filepath.IsAbs(path) {
		base := a.projectDir()
		path = filepath.Join(base, path)
	}
	return linkFile, path, line
}

// projectDir is the folder relative links of the open map are in: its
// project folder, or the map's own.
func (a *app) projectDir() string {
	if dir := a.projectOf(a.path, a.file); dir != "" {
		return dir
	}
	return filepath.Dir(a.path)
}

// nodeLinkTo is the link to a node of a map.
func (a *app) nodeLinkTo(path, id string) string {
	if path == a.path {
		return nodeScheme + "#" + id
	}
	rel, err := filepath.Rel(a.dir, path)
	if err != nil {
		rel = path
	}
	return nodeScheme + filepath.ToSlash(strings.TrimSuffix(rel, model.Ext)) + "#" + id
}

// openLink opens what a link points to.
func (a *app) openLink(link string) {
	kind, target, line := a.parseLink(link)
	switch kind {
	case linkWeb:
		a.plat.OpenURL(target)
	case linkClip:
		a.showClip(target)
	case linkSkill:
		a.showSkill(target)
	case linkTag: // 收集, narrowed to the tag
		a.openList(kindAll, "")
		a.libTag = target
	case linkNode:
		path, id, _ := strings.Cut(target, "#")
		if path != a.path {
			if err := a.open(path); err != nil {
				return
			}
		}
		if id == "" { // the whole map
			return
		}
		if d := a.file.SheetOf(id); d != nil {
			a.goToNode(a.path, d.ID, id)
		} else {
			a.saveErr = "链接的主题已不存在"
		}
	case linkFile:
		if _, err := os.Stat(target); err != nil {
			a.saveErr = "文件不存在：" + target
			return
		}
		// vscode://file/C:/… on Windows: the path after file/ always.
		abs := filepath.ToSlash(target)
		if !strings.HasPrefix(abs, "/") {
			abs = "/" + abs
		}
		at := ""
		if line > 0 {
			at = ":" + strconv.Itoa(line)
		}
		switch a.cfg.Editor {
		case "cursor":
			a.plat.OpenURL("cursor://file" + abs + at)
		case "default":
			a.plat.OpenPath(target)
		case "finder":
			a.plat.ShowInFolder(target)
		default:
			a.plat.OpenURL("vscode://file" + abs + at)
		}
	}
}

// linkLabel is how a link shows: a page's address, a file's path from the
// project folder, a node's title.
func (a *app) linkLabel(link string) (icon, label string) {
	kind, target, line := a.parseLink(link)
	switch kind {
	case linkWeb:
		u, err := url.Parse(target)
		if err == nil && u.Host != "" {
			label = u.Host + strings.TrimSuffix(u.Path, "/")
			if strings.Contains(u.Host, "github.com") {
				return "", githubLabel(u.Path)
			}
			return "🌐", label
		}
		return "🌐", target
	case linkNode:
		path, id, _ := strings.Cut(target, "#")
		f := a.file
		if path != a.path {
			f = a.indexed(path)
		}
		if f != nil && (id == "" || len(f.Sheets) > 0 && f.Sheets[0].Root.ID == id) {
			return "🗺", mapName(path) // the whole map
		}
		if f != nil {
			if d := f.SheetOf(id); d != nil {
				n, _ := d.Find(id)
				if path != a.path {
					return "🔗", mapName(path) + " › " + n.Title
				}
				return "🔗", n.Title
			}
		}
		return "🔗", "（主题已不存在）"
	case linkClip:
		if c := a.lib.Find(target); c != nil {
			return "📚", c.Label()
		}
		return "📚", "（资料已不存在）"
	case linkSkill:
		if a.skills.report != nil && a.skillNamed(target) == nil {
			return "🧩", "（技能已不存在）"
		}
		return "🧩", target
	case linkTag:
		return "🏷", "收集 #" + target
	}
	rel, err := filepath.Rel(a.projectDir(), target)
	if err != nil || strings.HasPrefix(rel, "..") {
		rel = target
	} else {
		rel = filepath.ToSlash(rel) // as written, src/login.go, on Windows too: a map is read on both
	}
	if line > 0 {
		rel += ":" + strconv.Itoa(line)
	}
	return "📄", rel
}

// githubLabel names a GitHub page by what it is: "PR #12", "issue #3",
// "commit 1a2b3c4", or its path.
func githubLabel(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 4 {
		repo := parts[1]
		switch parts[2] {
		case "pull":
			return repo + " PR #" + parts[3]
		case "issues":
			return repo + " issue #" + parts[3]
		case "commit":
			return repo + " commit " + parts[3][:min(7, len(parts[3]))]
		}
	}
	return "github.com" + path
}

// addLink adds a link to a node.
func (a *app) addLink(n *model.Node, link string) {
	link = strings.TrimSpace(link)
	if link == "" || slices.Contains(n.Links, link) {
		return
	}
	a.mutate("", func() { n.Links = append(slices.Clone(n.Links), link) })
}

func (a *app) removeLink(n *model.Node, link string) {
	a.mutate("", func() {
		n.Links = slices.DeleteFunc(slices.Clone(n.Links), func(l string) bool { return l == link })
		if len(n.Links) == 0 {
			n.Links = nil
		}
	})
}

// backlink is a node that links to another.
type backlink struct {
	path, sheet, id, title string
	// clip, for a thought or a clip that links (in its words), is its ID:
	// the rest but the title is empty then.
	clip string
}

// backlinks are the nodes of every map linking to a node of the open map.
func (a *app) backlinks(id string) []backlink {
	return a.refIndex().to["node:"+a.path+"#"+id]
}

// linksSection is the links part of the node panel.
func (a *app) linksSection(n *model.Node) {
	ui.Field("链接", func() {
		ui.Column().Style(s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, l := range n.Links {
				icon, label := a.linkLabel(l)
				gone := strings.HasPrefix(label, "（")
				row := ui.Row().Key(fmt.Sprint("link", i)).Style(s.Gap(6), s.Align(s.Center), s.Padding(3, 6), s.Radius(6), s.Background(s.Palette.
					Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
					Border))
				if gone {
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					row.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.5))).Tooltip("链接的资料、主题或技能已不存在，可以删掉这个链接")
				}
				row.Children(func() {
					open := ui.Row().Style(s.Gap(6), s.Grow(1), s.Basis(0), s.MinWidth(0), s.Cursor(s.CursorPointer)).Tooltip(l).Label("打开 " + label)
					open.OnClick(func() {
						link := l
						a.later(func() { a.openLink(link) })
					})
					open.Children(func() {
						if icon != "" {
							ui.Text(icon).Style(s.FontSize(12), s.NoShrink(true))
						} else {
							ui.Text("GH").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
						}
						col := s.Palette.Accent
						if gone {
							col = s.Palette.Danger
						}
						ui.Text(label).Style(s.FontSize(12), s.TextColor(col), s.MaxLines(1))
					})
					iconButton(iconClose, "删除链接", "删除链接", 22, true).OnClick(func() {
						link := l
						a.later(func() { a.removeLink(n, link) })
					})
				})
			}
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep a.linkDraft in a *ui.Signal and pass it
			in := ui.TextInput(&a.linkDraft).Placeholder("粘贴网址或文件路径").Key("new-link").Tooltip("网址、文件或文件夹的路径（可带 :行号），回车添加").Style(s.FontSize(12)).Label("添加链接")
			// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
			if in.Submitted() && strings.TrimSpace(a.linkDraft) != "" {
				a.addLink(n, a.linkDraft)
				a.linkDraft = ""
			}
			ui.Row().Style(s.Margin(0, 0, 0, -8), s.Gap(2), s.Wrap(true)).Children(func() {
				ghostButton("选择文件…", "链接到一个文件").OnClick(func() {
					id := n.ID
					a.plat.OpenFile("选择要链接的文件", nil, func(path string) {
						if node, _ := a.doc.Find(id); node != nil && path != "" {
							if rel, err := filepath.Rel(a.projectDir(), path); err == nil && !strings.HasPrefix(rel, "..") && a.projectOf(a.path, a.file) != "" {
								path = filepath.ToSlash(rel)
							}
							a.addLink(node, path)
						}
					})
				})
				// TODO(mygo 1.0): this handler changes a.linkFrom, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ghostButton("链接到主题…", "链接到这张导图里的主题").OnClick(func() {
					a.linkFrom = n.ID
					a.openPalette(paletteLink)
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if len(a.lib.Clips) > 0 && ghostButton("链接到资料…", "链接到收集里的一条").Clicked() {
					a.linkFrom = n.ID
					a.openPalette(paletteClip)
				}
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if a.skillsToLink() && ghostButton("链接到技能…", "引用一个 AI 技能：做这件事时用它").Clicked() {
					a.linkFrom = n.ID
					a.openPalette(paletteSkill)
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if back := a.backlinks(n.ID); len(back) > 0 {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				ui.Textf("被 %d 处链接", len(back)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted)).Style(s.Margin(4, 0, 0))
				for i, b := range back {
					row := ui.Row().Key(fmt.Sprint("back", i)).Style(s.Gap(6), s.Cursor(s.CursorPointer), s.MinHeight(fingerRow()), s.Align(s.Center)).Label("前往 " + b.title)
					row.OnClick(func() {
						b := b
						a.later(func() { a.goToBacklink(b) })
					})
					row.Children(func() {
						ui.Text("↩").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						title := b.title
						if b.clip != "" {
							title = "收集 › " + title
						} else if b.path != a.path {
							title = mapName(b.path) + " › " + title
						}
						ui.Text(title).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.MaxLines(1))
					})
				}
			}
		})
	})
}

// projectSection sets the folder of the project's code and the editor
// that opens its files.
func (a *app) projectSection() {
	// Which map these are of: its dot and its name.
	col := a.mapColor(a.path)
	ui.Row().Key("which-map").Style(s.Gap(8), s.Align(s.Center), s.Padding(0, 6)).Children(func() {
		mapDot(col, 9)
		ui.Text(mapName(a.path)).Style(s.FontSize(textBody), s.FontWeight(700), s.SingleLine(true))
		ui.Text("这里的设置只属于这张导图").Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
	})
	rowsField("代码", "", func() {
		here := a.projectOf(a.path, a.file) // this computer's (config.go)
		dir := here
		if dir == "" {
			dir = "未设置（相对路径从导图所在文件夹算起）"
		}
		setRow("项目代码目录", dir, func() {
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if here != "" && button("清除").Clicked() {
				a.later(func() { a.setProject("") })
			}
			button("选择…").OnClick(func() {
				a.plat.PickFolder(func(dir string) {
					if dir != "" && a.file != nil {
						a.setProject(dir)
					}
				})
			})
		})
	})
	a.codeSyncField()
}

// editorField chooses the program a code link opens in: the app's, of
// every map (it stood on 当前导图's page, whose settings are one map's).
func (a *app) editorField() {
	rowsField("代码", "", func() {
		cur := a.cfg.Editor
		if cur == "" {
			cur = "vscode"
		}
		setRow("打开代码文件", "点代码链接时用哪个程序", func() {
			// A choice among a few, as a task's state is chosen.
			names := make([]string, len(editors))
			at := 0
			for i, e := range editors {
				names[i] = e.name
				if e.id == "finder" {
					names[i] = folderAppWord() // short enough for its part
				}
				if e.id == cur {
					at = i
				}
			}
			ui.Row().Style(s.Width(400)).Children(func() {
				if i := segmented("editor", "打开代码文件用", names, at); i != at {
					a.cfg.Editor = editors[i].id
					a.cfg.save()
				}
			})
		})
	})
}

// goToBacklink goes to what links: the node, or the thought or clip.
func (a *app) goToBacklink(b backlink) {
	if b.clip != "" {
		a.showClip(b.clip)
		return
	}
	a.goToNode(b.path, b.sheet, b.id)
}
