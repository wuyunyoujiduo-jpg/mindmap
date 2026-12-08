package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/versions"
)

// Past versions of the open map: snapshots taken as it opens, every few
// minutes while it is edited, and around changes another program (an AI
// agent) made; a window lists them, shows what changed since each, and
// restores one.

// snapshotEvery is how often editing keeps a version.
const snapshotEvery = 10 * time.Minute

func versionsDir() string {
	p := configPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "versions")
}

// keepVersion keeps the open map as a version.
func (a *app) keepVersion(reason string) {
	a.keepVersionOf(a.file, reason)
}

func (a *app) keepVersionOf(f *model.File, reason string) {
	if f == nil || a.path == "" {
		return
	}
	if ok, err := a.versions.Save(a.path, f, reason, "", a.now()); err == nil && ok {
		if a.lastSnap == nil {
			a.lastSnap = map[string]time.Time{}
		}
		a.lastSnap[a.path] = a.now()
	}
}

// keepVersionIfDue keeps a version when the last is old enough.
func (a *app) keepVersionIfDue() {
	if a.now().Sub(a.lastSnap[a.path]) >= snapshotEvery {
		a.keepVersion(versions.Auto)
	}
}

// conflictBar asks which version to keep when the file changed outside
// while the map had changes not yet saved, and the two could not be
// merged (mergeOutside): with nothing to merge against, or a file that
// does not read.
func (a *app) conflictBar() {
	if !a.conflict {
		return
	}

	ui.Row().Key("conflict").Style(s.Padding(8, 12), s.Gap(10), s.Align(s.Center), s.Background(s.Palette.Warning.Alpha(0.15))).Children(func() {
		ui.Text("你编辑这张导图的时候，它在别处也被改了：可能是另一台电脑同步过来的，也可能是 AI 等其他程序改的。这次没法自动合并，选择保留哪一份，另一份会存进历史版本。").
			Style(s.FontSize(12), s.Grow(1))
		button("载入外部版本").OnClick(func() {
			a.resolveConflict(false)
		})
		button("保留我的版本").OnClick(func() {
			a.resolveConflict(true)
		})
	})
}

// brokenBar offers to restore a map that would not open from its last
// version that does.
func (a *app) brokenBar() {
	if a.broken == "" {
		return
	}

	path := a.broken
	ui.Row().Key("broken").Style(s.Padding(8, 12), s.Gap(10), s.Align(s.Center), s.Background(s.Palette.Danger.Alpha(0.12))).Children(func() {
		ui.Text("「"+mapName(path)+"」无法打开（"+a.brokenErr+"）。可以从最近一个能打开的历史版本恢复，损坏的文件会另存一份。").
			Style(s.FontSize(12), s.Grow(1))
		button("从历史版本恢复").OnClick(func() {
			a.later(func() { a.restoreBroken(path) })
		})
		if !onPhone {
			button(revealWord()).OnClick(func() {
				defer touch()
				a.plat.ShowInFolder(path)
			})
		}
		button("忽略").OnClick(func() {
			a.broken = ""
		})
	})
}

// restoreBroken puts the last version of a map that opens in place of
// its file, which is kept beside it as name.broken-time.
func (a *app) restoreBroken(path string) {
	for _, v := range a.versions.List(path) {
		f, err := a.versions.Load(v)
		if err != nil {
			continue
		}
		if data, err := os.ReadFile(path); err == nil {
			_ = os.WriteFile(path+".broken-"+a.now().Format("20060102-150405"), data, 0o644)
		}
		if err := f.Save(path); err != nil {
			a.saveErr = err.Error()
			return
		}
		a.broken = ""
		a.refreshFiles()
		if a.open(path) == nil {
			a.tell("已从 " + v.Time.Format("01-02 15:04") + " 的版本恢复")
		}
		return
	}
	a.brokenErr = "没有能打开的历史版本"
}

// resolveConflict keeps the app's version (mine) or the file's, keeping the
// other as a version.
func (a *app) resolveConflict(mine bool) {
	a.conflict = false
	if mine {
		if f, err := model.Load(a.path); err == nil {
			a.keepVersionOf(f, versions.Conflict)
		}
		a.modTime = modTime(a.path) // saved over, knowingly
		a.save()
		return
	}
	a.keepVersion(versions.Conflict)
	a.dirty = false
	a.reload()
	a.keepVersion(versions.External)
}

// openHistory shows the versions of the open map.
func (a *app) openHistory() {
	if a.file == nil {
		return
	}
	a.commitEditIfAny()
	a.flush()
	// The map as it is now is the newest version, with what changed since
	// the one before (none is kept when nothing did).
	a.keepVersion(versions.Auto)
	a.historyList = a.versions.WithNotes(a.versions.List(a.path))
	a.historySel = 0
	a.historyFile, a.historyDiff = nil, nil
	a.historyOpen = true
}

// historyPick shows what a version changed from the one before it.
func (a *app) historyPick(i int) {
	a.historySel = i
	a.historyFile, a.historyDiff = nil, nil
	if i < 0 || i >= len(a.historyList) {
		return
	}
	f, err := a.versions.Load(a.historyList[i])
	if err != nil {
		a.saveErr = err.Error()
		return
	}
	a.historyFile = f
	if i+1 < len(a.historyList) {
		if prev, err := a.versions.Load(a.historyList[i+1]); err == nil {
			a.historyDiff = model.Diff(prev, f)
		}
	}
}

// historyTitle says what the changes shown are of.
func (a *app) historyTitle() string {
	if a.historySel == len(a.historyList)-1 {
		return "最早的版本"
	}
	return "和上一版比：" + model.Summary(a.historyDiff)
}

// restoreVersion brings back a version, as a step that undo takes back,
// keeping the map as it was as a version too.
func (a *app) restoreVersion(f *model.File) {
	a.keepVersion(versions.BeforeRestore)
	a.hist.Record(a.state())
	sheet := a.doc.ID
	f = f.Clone()
	f.Log = a.file.Clone().Log // what agents reported since is not taken back with the map
	a.restore(model.State{File: f, Sheet: sheet, Selected: a.selected})
	a.dirty, a.changed = true, a.now()
	a.historyOpen = false
	a.tell("已恢复到所选版本，可以撤销")
}

// whenLabel says when, as "今天 14:32" or "10月3日 09:15".
func whenLabel(t, now time.Time) string {
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	y3, m3, d3 := now.AddDate(0, 0, -1).Date() // yesterday, across a month's end too
	switch {
	case y1 == y2 && m1 == m2 && d1 == d2:
		return "今天 " + t.Format("15:04")
	case y1 == y3 && m1 == m3 && d1 == d3:
		return "昨天 " + t.Format("15:04")
	case y1 == y2:
		return fmt.Sprintf("%d月%d日 %s", m1, d1, t.Format("15:04"))
	}
	return t.Format("2006-01-02 15:04")
}

// historyView is the window of versions: the list on the left, what changed
// since the one chosen on the right.
func (a *app) historyView() {
	c := ui.Current()
	modal("history", &a.historyOpen, func() {
		w, h := winSize(c)
		if a.historyFile == nil && len(a.historyList) > 0 {
			a.historyPick(a.historySel)
		}
		modalHead("历史版本 · "+mapName(a.path), &a.historyOpen, nil)
		if len(a.historyList) == 0 {
			ui.Text("还没有历史版本。编辑、或者其他程序修改这个导图后，这里会自动保留版本。").Style(s.TextColor(s.Palette.TextMuted))
			return
		}
		// The versions beside what one was; on a phone over it.
		line, room, tall := ui.Row, min(900, w-80), min(560, h-160)
		if narrowLayout {
			line, room, tall = ui.Column, w-2*pagePad(), h-150
		}
		line().Style(s.Gap(16)).Style(s.Width(room)).Style(s.Height(tall)).Style(s.Align(s.Stretch)).Children(func() {
			list := scrollView().Key("versions").Style(s.NoShrink(true))
			if narrowLayout {
				list.Style(s.MaxHeight(min(200, tall/3))) // as tall as its versions: one stood over an empty third
			} else {
				list.Style(s.Width(240))
			}
			list.Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					for i, v := range a.historyList {
						row := ui.Column().Key(fmt.Sprint("v", i)).Style(s.Padding(6, 10), s.Radius(6), s.Cursor(s.CursorPointer)).
							Label(whenLabel(v.Time, a.now()))
						if i == a.historySel {
							row.Style(s.Background(chosen(themeNow(ui.Current()))))
						} else {
							row.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
						}
						row.OnClick(func() {
							a.historyPick(i)
						})
						row.Children(func() {
							ui.Text(whenLabel(v.Time, a.now())).Style(s.FontSize(13))
							label := versions.Label(v.Reason)
							col := s.Palette.TextMuted
							if v.Reason == versions.AI || v.Reason == versions.External {
								col = s.Palette.Accent
							}
							ui.Text(label).Style(s.FontSize(11), s.TextColor(col))
							if v.Note != "" {
								ui.Text(v.Note).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
							}
						})
					}
				})
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(10)).Children(func() {
				if a.historyFile == nil {
					return
				}
				ui.Text(a.historyTitle()).Style(s.FontSize(13), s.FontWeight(s.Bold))
				scrollView().Key("changes").Style(s.Grow(1)).Children(func() {
					if len(a.historyDiff) == 0 { // the earliest, or one the same as the one before: said, not a blank
						said := "和上一版一样，没有改动。"
						if a.historySel == len(a.historyList)-1 {
							said = "这是留下的第一个版本，没有更早的可以比较。恢复它，导图就回到那时的样子。"
						}
						ui.Text(said).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
						return
					}
					ui.Column().Style(s.Gap(4)).Children(func() {
						for _, ch := range a.historyDiff {
							a.changeRow(ch)
						}
					})
				})
				ui.Row().Style(s.Gap(8)).Children(func() {
					f := a.historyFile
					button("恢复到这个版本").OnClick(func() {
						a.later(func() { a.restoreVersion(f) })
					})
					ui.Text("恢复后可以撤销；恢复前的内容也会存为一个版本。").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Grow(1))
				})
			})
		})
	})
}

// changeColors color the kinds of changes.
var changeColors = map[model.ChangeKind]string{
	model.Added: "#16a34a", model.SheetAdded: "#16a34a", model.Removed: "#dc2626", model.SheetGone: "#dc2626",
	model.StatusSet: "#2563eb", model.TaskSet: "#2563eb",
}

func (a *app) changeRow(ch model.Change) {
	col := s.Palette.TextMuted
	if hex, ok := changeColors[ch.Kind]; ok {
		col = s.Hex(hex)
	}
	row := ui.Row().Style(s.Padding(4, 8), s.Gap(8), s.Radius(6), s.Align(s.Start))
	if ch.ID != "" && a.file.SheetOf(ch.ID) != nil { // still in the map: a click shows it
		row.Style(s.Cursor(s.CursorPointer)).Tooltip("在导图中查看")
		row.Style(s.Hover(s.Background(s.Palette.SurfaceHover)))
		row.OnClick(func() {
			id := ch.ID
			sheet := a.file.SheetOf(id).ID
			a.historyOpen = false
			a.later(func() { a.goToNode(a.path, sheet, id) })
		})
	}
	row.Children(func() {
		// The change's kind, outlined as every pill (0.116.2: it was filled).
		ui.Box().Style(s.Padding(0, 5), s.Radius(4), s.BorderWidth(1), s.BorderColor(col.Alpha(0.45)), s.NoShrink(true)).Children(func() {
			ui.Text(string(ch.Kind)).Style(s.FontSize(11), s.TextColor(col), s.NoWrap(true))
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			title := ch.Title
			if title == "" {
				title = "（无标题）"
			}
			ui.Text(title).Style(s.FontSize(13))
			info := ch.Where
			if ch.Detail != "" {
				if info != "" {
					info += " · "
				}
				info += ch.Detail
			}
			if info != "" {
				ui.Text(info).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}
