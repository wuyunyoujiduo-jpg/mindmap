package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/formats"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Templates to start maps from: built-in ones for planning, technical
// designs, iterations, retrospectives and AI-driven development, and the
// user's own, maps saved as templates in the app's folder.

// template is a map to start from.
type template struct {
	name, desc string
	outline    string   // the map as a Markdown outline, for built-in ones
	path       string   // the file, for the user's
	heads      []string // its first branches, drawn on its card; read as the list is (readTemplates)
}

var builtinTemplates = []template{
	{name: "AI 开发管理", desc: "跟上 AI 的节奏：架构、功能、实现细节、决策、待优化和下一步", outline: `# 项目名称
## 架构
- 模块 A
- 模块 B
- 数据与存储
## 功能清单
- [ ] 功能 1
- [ ] 功能 2
## 实现细节
- 关键文件与约定
- 踩过的坑
## 决策记录
- 为什么选这个方案
## 待优化
- [ ] 性能
- [ ] 体验
## 下一步
- [ ] 本周要做的`},
	{name: "项目规划", desc: "目标、范围、里程碑、风险和分工", outline: `# 项目名称
## 目标
- 要解决的问题
- 成功的标准
## 范围
- 必须有
- 可以有
- 不做
## 里程碑
- [ ] 原型
- [ ] 内测
- [ ] 上线
## 风险
- 技术风险
- 进度风险
## 分工
- 负责人`},
	{name: "技术方案", desc: "背景、目标、设计、备选方案、风险与上线计划", outline: `# 技术方案：名称
## 背景
## 目标与非目标
- 目标
- 非目标
## 方案设计
- 架构
- 数据模型
- 接口
## 备选方案
- 方案 B：为什么不选
## 风险与回滚
## 上线计划
- [ ] 灰度
- [ ] 全量`},
	{name: "迭代计划", desc: "本迭代的目标、任务和回顾", outline: `# 第 N 周迭代
## 目标
## 任务
- [ ] 任务 1
- [ ] 任务 2
- [ ] 任务 3
## 风险与阻塞
## 回顾
- 做得好的
- 要改进的`},
	{name: "复盘", desc: "回顾目标与结果，提炼经验和行动项", outline: `# 复盘：主题
## 目标回顾
## 结果
## 做得好的
## 待改进的
## 根因分析
## 行动项
- [ ] 行动 1
- [ ] 行动 2`},
}

func templatesDir() string {
	p := configPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "templates")
}

// templates are the built-in templates, then the user's: their folder
// read once while the window is open, not at every frame of it.
func (a *app) templates() []template {
	defer wrote(inWindows)
	if a.tplList == nil {
		a.tplList = a.readTemplates()
	}
	return a.tplList
}

func (a *app) readTemplates() []template {
	out := slices.Clone(builtinTemplates)
	for i, tp := range out {
		for _, l := range strings.Split(tp.outline, "\n") {
			if h, ok := strings.CutPrefix(l, "## "); ok {
				out[i].heads = append(out[i].heads, h)
			}
		}
	}
	if dir := templatesDir(); dir != "" {
		if files, err := model.ListFiles(dir); err == nil {
			for _, f := range files {
				tp := template{name: f.Name, desc: "我的模板", path: f.Path}
				if g, err := model.Load(f.Path); err == nil && len(g.Sheets) > 0 && g.Sheets[0].Root != nil {
					for _, n := range g.Sheets[0].Root.Children {
						tp.heads = append(tp.heads, n.Title)
					}
				}
				out = append(out, tp)
			}
		}
	}
	return out
}

// newFromTemplate makes a map from a template in the current folder and
// opens it.
func (a *app) newFromTemplate(tp template) {
	defer wrote(inMap)
	var f *model.File
	if tp.path != "" {
		g, err := model.Load(tp.path)
		if err != nil {
			a.saveErr = err.Error()
			return
		}
		f = g.Clone()
		notOfAProject(f)
		for _, d := range f.Sheets { // new IDs, as for a copy, the relations kept
			d.Renew()
		}
	} else {
		f = formats.ParseMarkdown(tp.outline, tp.name)
	}
	path := freeMapPath(a.currentFolder(), tp.name)
	if tp.path != "" {
		for _, d := range f.Sheets { // the floating topics' too, as saveAsTemplate copies them
			for _, n := range append([]*model.Node{d.Root}, d.Floating...) {
				copyAssets(n, model.AssetsDir(tp.path), model.AssetsDir(path))
			}
		}
	}
	if err := f.Save(path); err != nil {
		a.saveErr = err.Error()
		return
	}
	a.refreshFiles()
	if a.open(path) == nil {
		a.startEdit(a.doc.Root.ID)
	}
}

// saveAsTemplate keeps the open map as a template.
func (a *app) saveAsTemplate() {
	defer wrote(inMap | inWindows)
	dir := templatesDir()
	if dir == "" || a.file == nil {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		a.saveErr = err.Error()
		return
	}
	path := freeMapPath(dir, mapName(a.path))
	tpl := a.file.Clone()
	notOfAProject(tpl)
	if err := tpl.Save(path); err != nil {
		a.saveErr = err.Error()
		return
	}
	for _, d := range a.file.Sheets {
		copyAssets(d.Root, model.AssetsDir(a.path), model.AssetsDir(path))
		for _, n := range d.Floating {
			copyAssets(n, model.AssetsDir(a.path), model.AssetsDir(path))
		}
	}
	a.tplList = nil
	a.tell("已存为模板「" + mapName(path) + "」")
}

// notOfAProject takes from a map what makes it a project's own: the
// code's folder and repository, the commit it was brought up to date
// with, and what the agents wrote of their sessions. A template is of no
// project: with these, a map made from one claimed the repository of the
// map it was saved from, and showed its agents' record.
func notOfAProject(f *model.File) {
	f.Project, f.Repo, f.GitHub, f.Baseline, f.Log = "", "", "", nil, nil
}

// It is put aside, by the templates in a folder of their own, until the
// next is deleted: said with 撤销, as what puts a thing away.
func (a *app) deleteTemplate(tp template) {
	defer wrote(inWindows)
	if tp.path == "" {
		return
	}
	aside := filepath.Join(filepath.Dir(tp.path), ".deleted")
	_ = os.RemoveAll(aside)
	if err := os.MkdirAll(aside, 0o755); err != nil {
		a.tell("没能删除模板：" + err.Error())
		return
	}
	to := filepath.Join(aside, filepath.Base(tp.path))
	if err := os.Rename(tp.path, to); err != nil {
		a.tell("没能删除模板：" + err.Error())
		return
	}
	assets := model.AssetsDir(tp.path)
	_ = os.Rename(assets, model.AssetsDir(to)) // none, as often
	a.tplList = nil
	a.tellUndo("已删除模板「"+tp.name+"」", func() {
		defer wrote(inWindows)
		if err := os.Rename(to, tp.path); err != nil {
			a.tell("没能恢复模板：" + err.Error())
			return
		}
		_ = os.Rename(model.AssetsDir(to), assets)
		a.tplList = nil
	})
}

// templatesView is the window of templates to start a map from.
func (a *app) templatesView() {
	defer wrote(inWindows)
	c := ui.Current()
	t := themeNow(c)
	if !a.templatesOpen {
		a.tplList = nil // read again as it opens: a template added outside the app
	}
	// Built to the draft of 0.117.6: the head as every window's, with how
	// many there are; each template a card that shows its map, small, its
	// center and first branches; a blank map last.
	modal("templates", &a.templatesOpen, func() {
		tps := a.templates()
		cols := 3
		if narrowLayout || modalRoom("templates", 820) < 600 {
			cols = 1
		}
		ui.Column().Style(s.Width(modalRoom("templates", 820))).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Width(s.Fill), s.Padding(0, 0, 14)).Children(func() {
				defer wrote(inWindows)
				ui.Text("从模板新建").Style(s.FontSize(textWindow), s.FontWeight(700), s.NoShrink(true))
				mono(ui.Textf("%d 个模板", len(tps)).Style(s.FontSize(11), s.LetterSpacing(0.8), s.TextColor(faint(t)), s.Grow(1)))
				if a.file != nil {
					button("把当前导图存为模板").OnClick(func() {
						defer touch()
						a.saveAsTemplate()
					})
				}
				modalClose(&a.templatesOpen)
			})
			ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(hairline(t)), s.Margin(0, 0, 18))
			ui.Box().Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Gap(12)).Children(func() {
				for _, tp := range tps {
					a.templateCard(tp, t)
				}
				blank := ui.Column().Key("blank").Style(s.MinHeight(120), s.Gap(6), s.Radius(radiusCard), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.BorderWidth(1), s.BorderColor(hairline(t))).Label("空白导图")
				hoverLook(blank)
				blank.Style(s.Hover(s.BorderColor(s.Palette.Text.Alpha(0.24))))
				blank.OnClick(func() {
					defer wrote(inWindows)
					a.templatesOpen = false
					a.later(a.newMap)
				})
				blank.Children(func() {
					glyph(iconPlus, 16, faint(t))
					ui.Text("空白导图").Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

// templateCard is a template: its map drawn small on a pale strip (its
// center, a stem, its first branches), then its name with how many
// branches, and what it is for. A click makes a map of it; the user's own
// have a menu to delete it, under the ⋯ and the other key.
func (a *app) templateCard(tp template, t *ui.Theme) {
	card := ui.Column().Key(tp.name+tp.path).Style(s.Radius(radiusCard), s.Cursor(s.CursorPointer), s.Overflow(s.Clip)).Label("模板 " + tp.name)
	wallCard(card, t) // white, a hairline round it (0.114)
	card.OnClick(func() {
		defer wrote(inWindows)
		tp := tp
		a.templatesOpen = false
		a.later(func() { a.newFromTemplate(tp) })
	})
	menu := func(m *ui.Menu) {
		m.Item("删除模板").OnClick(func() {
			defer touch()
			a.deleteTemplate(tp)
		})
	}
	if tp.path != "" {
		contextMenu(card, menu)
	}
	line := s.Palette.Text.Alpha(0.2)
	card.Children(func() {
		ui.Row().Key("map").Style(s.Height(116), s.Padding(0, 16), s.Align(s.Center), s.Background(blockFill(t)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(hairline(t)), s.Overflow(s.Clip)).PassThrough(true).Children(func() {
			ui.Box().Style(s.Padding(3, 7), s.Radius(5), s.Background(chosen(t)), s.NoShrink(true)).PassThrough(true).Children(func() {
				ui.Text(tp.name).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(s.Palette.Accent), s.NoWrap(true))
			})
			heads := tp.heads[:min(len(tp.heads), 5)]
			if len(heads) == 0 {
				return
			}
			ui.Box().Style(s.Width(14), s.Height(1), s.Background(line), s.NoShrink(true)).PassThrough(true)
			ui.Column().Style(s.Gap(3), s.Padding(2, 0), s.BorderWidth(0, 0, 0, 1), s.BorderColor(line), s.MinWidth(0)).PassThrough(true).Children(func() {
				for _, h := range heads {
					ui.Row().Style(s.Align(s.Center)).PassThrough(true).Children(func() {
						ui.Box().Style(s.Width(10), s.Height(1), s.Background(line), s.NoShrink(true))
						ui.Box().Style(s.Padding(1, 6), s.Radius(4), s.Background(cardColor(t)), s.BorderWidth(1), s.BorderColor(hairline(t)), s.MinWidth(0)).Children(func() {
							ui.Text(h).Style(s.FontSize(10.5), s.TextColor(ink2(t)), s.SingleLine(true))
						})
					})
				}
			})
		})
		ui.Column().Style(s.Padding(12, 14, 14), s.Gap(4)).PassThrough(true).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(tp.name).Style(s.FontSize(14), s.FontWeight(600), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true)).PassThrough(true)
				if len(tp.heads) > 0 {
					mono(ui.Textf("%d 个分支", len(tp.heads)).Style(s.FontSize(11), s.TextColor(faint(t)), s.NoWrap(true))).PassThrough(true)
				}
				if tp.path != "" {
					withMenu(iconButton(iconMore, "模板菜单", "更多", 22, true), "template-menu:"+tp.path, menu)
				}
			})
			ui.Text(tp.desc).Style(s.FontSize(textCaption+0.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.45), s.MaxLines(2)).PassThrough(true)
		})
	})
}
