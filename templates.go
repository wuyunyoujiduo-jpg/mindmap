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
	outline    string // the map as a Markdown outline, for built-in ones
	path       string // the file, for the user's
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
	if a.tplList == nil {
		a.tplList = a.readTemplates()
	}
	return a.tplList
}

func (a *app) readTemplates() []template {
	out := slices.Clone(builtinTemplates)
	if dir := templatesDir(); dir != "" {
		if files, err := model.ListFiles(dir); err == nil {
			for _, f := range files {
				out = append(out, template{name: f.Name, desc: "我的模板", path: f.Path})
			}
		}
	}
	return out
}

// newFromTemplate makes a map from a template in the current folder and
// opens it.
func (a *app) newFromTemplate(tp template) {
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
	c := ui.Current()
	t := c.Theme()
	if !a.templatesOpen {
		a.tplList = nil // read again as it opens: a template added outside the app
	}
	modal("templates", &a.templatesOpen, func() {
		ui.Column().Style(s.Gap(14), s.Width(modalRoom("templates", 720))).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text("从模板新建").Style(s.FontSize(17), s.FontWeight(s.Bold), s.Grow(1))
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if a.file != nil && button("把当前导图存为模板").Clicked() {
					a.saveAsTemplate()
				}
				modalClose(&a.templatesOpen)
			})
			ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Gap(10)).Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for _, tp := range a.templates() {
					card := ui.Column().Key(tp.name+tp.path).Style(s.Padding(14, 16), s.Gap(6), s.Radius(radiusCard), s.Cursor(s.CursorPointer)).Label("模板 " + tp.name)
					wallCard(card, t) // white, a hairline round it (0.114)
					// TODO(mygo 1.0): this handler changes a.templatesOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					card.OnClick(func() {
						tp := tp
						a.templatesOpen = false
						a.later(func() { a.newFromTemplate(tp) })
					})
					if tp.path != "" {
						card.ContextMenu(func(m *ui.Menu) {
							if m.Item("删除模板").Chosen() {
								a.deleteTemplate(tp)
							}
						})
					}
					card.Children(func() {
						ui.Text(tp.name).Style(s.FontSize(14), s.FontWeight(s.Bold))
						ui.Text(tp.desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						if tp.outline != "" {
							var heads []string
							for _, l := range strings.Split(tp.outline, "\n") {
								if strings.HasPrefix(l, "## ") {
									heads = append(heads, strings.TrimPrefix(l, "## "))
								}
							}
							ui.Text(strings.Join(heads, " · ")).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
						}
					})
				}
			})
		})
	})
}
