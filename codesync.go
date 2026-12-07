package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/gitbase"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/mcp"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A map of a project's code keeps the commit it matches, its code
// baseline. Only the AI moves it: asked to bring the map up to date, it
// reads what changed in the code since and proposes the edits, and
// applying them records the commit it read, in the same step, which undo
// takes back. Nobody marks a map up to date by hand, which would hide the
// changes it has not caught up with.

// maxPatch is how much of the diff the AI is given.
const maxPatch = 80 << 10

// headBaseline is the commit checked out in dir, as a baseline, or nil.
func headBaseline(dir string, now time.Time) *model.Baseline {
	h, err := gitbase.HeadOf(dir)
	if err != nil {
		return nil
	}
	return &model.Baseline{Commit: h.Commit, Branch: h.Branch, Subject: h.Subject, At: now}
}

// baselineLabel says which commit a baseline is, as "master · 3e252a4（…）".
func baselineLabel(b *model.Baseline) string {
	s := "commit " + gitbase.Short(b.Commit)
	if b.Branch != "" {
		s = b.Branch + " · " + s
	}
	if b.Subject != "" {
		s += "（" + b.Subject + "）"
	}
	return s
}

// codeStatus is how far the code has gone since the map's baseline, as
// last looked at.
type codeStatus struct {
	key     string // the map and its baseline
	at      time.Time
	commits int
	files   int
	err     string
	busy    bool // being looked at
}

// codeStatusOf is how far the code has gone since the map's baseline, as
// last looked at, and whether it was looked at yet. It is looked at
// again when what is known is old, away from the window's work: git was
// run four times in the frame that asked, every twenty seconds while
// the panel showed, and a slow repository held the window still.
func (a *app) codeStatusOf(dir string) (st codeStatus, known bool) {
	key := a.path + "\x00" + dir + "\x00"
	b := a.file.Baseline
	if b != nil {
		key += b.Commit
	}
	if a.codeStat.key != key { // another map, folder or baseline: nothing is known of it
		a.codeStat = codeStatus{key: key}
	}
	if b == nil {
		return a.codeStat, true
	}
	if !a.codeStat.busy && (a.codeStat.at.IsZero() || a.now().Sub(a.codeStat.at) >= 20*time.Second) {
		a.codeStat.busy = true
		commit := b.Commit
		a.async(func() (any, error) {
			commits, changes, err := gitbase.Since(dir, commit)
			st := codeStatus{key: key, commits: len(commits), files: len(changes)}
			if err != nil {
				st.err = err.Error()
			}
			return st, nil
		}, func(v any, _ error) {
			if a.codeStat.key != key {
				return // of a map or a baseline left meanwhile
			}
			a.codeStat, _ = v.(codeStatus)
			a.codeStat.key, a.codeStat.at = key, a.now()
		})
	}
	return a.codeStat, !a.codeStat.at.IsZero()
}

// codeSyncField shows the map's code baseline, how far the code has gone
// since, and the button that has the AI bring the map up to date.
func (a *app) codeSyncField() {
	dir := a.projectDir()
	repo := gitbase.IsRepo(dir)
	bl := a.file.Baseline
	label, sub, note := "按代码更新导图", "", ""
	ready, warn := repo, false
	switch {
	case !repo:
		sub = "先选择项目代码目录（一个 git 仓库）"
	case bl == nil:
		sub = "还没有基线：让 AI 对照代码检查一遍导图，应用后记下导图对应的 commit，之后只需看新的改动"
		label = "用 AI 检查导图"
	default:
		sub = "导图对应 " + baselineLabel(bl) + " · 由 AI 更新于 " + bl.At.Local().Format("2006-01-02 15:04")
		switch st, known := a.codeStatusOf(dir); {
		case !known: // being looked at: said only if it takes long (wait.go)
			if waitShown("code-status", true) {
				note = "正在看代码之后有没有改动…"
			}
		case st.err != "":
			note = st.err
		case st.files == 0:
			note = "✓ 代码之后没有改动，导图是最新的"
			ready = false
		default:
			note, warn = fmt.Sprintf("之后有 %d 个提交、%d 个文件改动还没同步到导图", st.commits, st.files), true
		}
	}
	// A row as the others: what it is, how it stands, and the key at its end.
	rowsField("代码基线", "AI 读基线之后的代码改动，提出对导图的修改；你应用后才更新基线。", func() {
		setRow("导图和代码对齐", sub, func() {
			// TODO(mygo 1.0): button no longer takes a context: give the key to the element it makes with .Key
			button(label).Disabled(!ready).OnClick(func() {
				a.later(a.syncWithCode)
			})
		})
		if note != "" {
			setLine()
			col := style.Palette.TextMuted
			if warn {
				col = style.Palette.Warning
			}
			ui.Text(note).Key("note").Style(style.FontSize(textSmall), style.TextColor(col), style.Margin(10, 0))
		}
	})
}

// syncWithCode has the AI bring the map up to date with the code: from
// what changed since the baseline, or, without one, by checking the map
// against the code's layout. The proposals it makes carry the commit read.
func (a *app) syncWithCode() {
	if a.file == nil {
		return
	}
	dir := a.projectDir()
	head := headBaseline(dir, a.now())
	if head == nil {
		a.tell("读不出项目代码的当前 commit")
		return
	}
	var prompt, extra string
	if bl := a.file.Baseline; bl == nil {
		prompt = "对照下面代码仓库的目录结构和说明，检查这张导图（整个文件）和代码是否一致：补上缺的模块、改正过时的描述、删掉已经不存在的部分，给模块主题补上对应代码的 links（相对仓库根目录的路径）。没变化的部分不要动。用 propose_edits 一次提出所有修改；如果导图已经和代码一致，也调用 propose_edits，operations 为空数组，summary 写「导图已与代码一致」。"
		extra = scanRepo(dir, 3)
	} else {
		patch, err := gitbase.Patch(dir, bl.Commit, maxPatch)
		if err != nil {
			a.tell("读不出代码改动：" + err.Error())
			return
		}
		prompt = "根据下面「代码基线」之后的代码改动更新这张导图（整个文件），让它和当前代码一致：只改受影响的主题——改备注、补 links、为新模块加主题、删掉已删除模块的主题、按需要更新任务状态；没变化的部分不要动，不要重写整张图。用 propose_edits 一次提出所有修改；如果导图不需要改，也调用 propose_edits，operations 为空数组，summary 写「导图已与代码一致」。"
		extra = mcp.BaselineText(a.path, a.file) + "\n## 代码改动（git diff " + gitbase.Short(bl.Commit) + "）\n\n```diff\n" + patch + "\n```\n"
	}
	a.ai.nextSync = head // applied, the map matches this code
	a.aiAction(prompt, scopeFile, extra)
}
