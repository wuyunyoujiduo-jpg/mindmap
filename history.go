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
	defer wrote(inMaps)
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
				defer wrote(inServices)
				defer touch()
				a.plat.ShowInFolder(path)
			})
		}
		button("忽略").OnClick(func() {
			defer wrote(inMap)
			a.broken = ""
		})
	})
}

// restoreBroken puts the last version of a map that opens in place of
// its file, which is kept beside it as name.broken-time.
func (a *app) restoreBroken(path string) {
	defer wrote(inMap)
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
	defer wrote(inMap)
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
	defer wrote(inMap | inWindows)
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
	defer wrote(inMap)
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

// restoreVersion brings back a version, as a step that undo takes back,
// keeping the map as it was as a version too.
func (a *app) restoreVersion(f *model.File) {
	defer wrote(inWindows)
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

// historyView is the window of versions (0.117.4, built to the draft the
// user asked for: 「这个历史页 也不好看呢」): its head with the map's name
// and how many are kept; the versions by day in a column at the left, each
// a row of its time and why it was kept; at the right the one chosen, what
// it changed in figures, then each change; its key at the foot.
func (a *app) historyView() {
	defer wrote(inWindows)
	c := ui.Current()
	modal("history", &a.historyOpen, func() {
		t := themeNow(c)
		w, h := winSize(c)
		if a.historyFile == nil && len(a.historyList) > 0 {
			a.historyPick(a.historySel)
		}
		a.historyHead(t)
		if len(a.historyList) == 0 {
			ui.Text("还没有历史版本。编辑、或者其他程序修改这个导图后，这里会自动保留版本。").Style(s.TextColor(s.Palette.TextMuted), s.Margin(16, 0, 0))
			return
		}
		// The versions beside what one was; on a phone over it.
		line, room, tall := ui.Row, min(960, w-80), min(600, h-160)
		if narrowLayout {
			line, room, tall = ui.Column, w-2*pagePad(), h-150
		}
		line().Style(s.Width(room)).Style(s.Height(tall)).Style(s.Align(s.Stretch)).Children(func() {
			list := scrollView().Key("versions").Style(s.NoShrink(true))
			if narrowLayout {
				list.Style(s.MaxHeight(min(220, tall/3))) // as tall as its versions: one stood over an empty third
				list.Style(s.BorderWidth(0, 0, 1, 0)).Style(s.BorderColor(hairline(t)))
			} else {
				list.Style(s.Width(268)).Style(s.BorderWidth(0, 1, 0, 0)).Style(s.BorderColor(hairline(t)))
			}
			list.Children(func() {
				a.historyRows(t)
			})
			a.historyChosen(t)
		})
	})
}

// historyHead is the window's head: 历史版本, the map's dot and name, how
// many versions are kept and for how long, the ✕; a hairline under.
func (a *app) historyHead(t *ui.Theme) {
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Width(s.Fill), s.Padding(0, 0, 14)).Children(func() {
			defer wrote(inWindows)
			ui.Text("历史版本").Style(s.FontSize(textWindow), s.FontWeight(700), s.NoShrink(true))
			ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() {
				mapDot(a.mapColor(a.path), 8)
				ui.Text(mapName(a.path)).Style(s.FontSize(textSmall), s.TextColor(ink2(t)), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
			})
			if n := len(a.historyList); n > 0 && !narrowLayout {
				mono(ui.Text(fmt.Sprintf("%d 个版本 · 最多留 90 天", n)).Style(s.FontSize(11), s.TextColor(faint(t)), s.NoWrap(true)))
			}
			modalClose(&a.historyOpen)
		})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(hairline(t)))
	})
}

// historyDay is a day's head in the list of versions: 今天 · 12-08.
func historyDay(t, now time.Time) string {
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	y3, m3, d3 := now.AddDate(0, 0, -1).Date()
	switch {
	case y1 == y2 && m1 == m2 && d1 == d2:
		return "今天 · " + t.Format("01-02")
	case y1 == y3 && m1 == m3 && d1 == d3:
		return "昨天 · " + t.Format("01-02")
	case y1 == y2:
		return t.Format("01-02") + " · " + weekdayName(t)
	}
	return t.Format("2006-01-02")
}

// historyRows is the versions, newest first, under the head of each day.
func (a *app) historyRows(t *ui.Theme) {
	now := a.now()
	pad := float32(10) // the column's hairline at the right; none on a phone
	if narrowLayout {
		pad = 0
	}
	ui.Column().Style(s.Gap(1), s.Padding(4, pad, 12, 0)).Children(func() {
		day := ""
		for i, v := range a.historyList {
			if d := historyDay(v.Time, now); d != day {
				day = d
				mono(ui.Text(d).Style(s.FontSize(11), s.LetterSpacing(0.6), s.TextColor(s.Palette.TextMuted))).Style(s.Margin(12, 10, 4))
			}
			on := i == a.historySel
			row := ui.Row().Key(fmt.Sprint("v", i)).Style(s.Height(treeRowTall), s.Padding(0, 10), s.Gap(10), s.Radius(radiusRow), s.Align(s.Center), s.Cursor(s.CursorPointer)).
				Label(whenLabel(v.Time, now))
			if on {
				row.Style(s.Background(chosen(t)))
			} else {
				row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.04))))
			}
			row.OnClick(func() {
				a.historyPick(i)
			})
			row.Children(func() {
				if on {
					ui.Box().Key("bar").Style(s.Position(s.Absolute), s.Left(0), s.Top(treeRowTall/2-7), s.Radius(2), s.Background(s.Palette.Accent), s.Width(3), s.Height(14)).PassThrough(true)
				}
				tm := mono(ui.Text(v.Time.Format("15:04")).Style(s.FontSize(textSmall), s.NoShrink(true))).PassThrough(true)
				if on {
					tm.Style(s.FontWeight(600), s.TextColor(s.Palette.Accent))
				} else {
					tm.Style(s.TextColor(ink2(t)))
				}
				col := s.Palette.TextMuted
				if v.Reason == versions.AI || v.Reason == versions.External {
					col = s.Palette.Accent
				}
				ui.Text(versions.Label(v.Reason)).Style(s.FontSize(textCaption), s.TextColor(col), s.SingleLine(true), s.Grow(1), s.Shrink(1), s.MinWidth(0)).PassThrough(true)
			})
		}
	})
}

// historyCounts is what a version changed, in three figures: what is new,
// what went, what changed else.
func historyCounts(diff []model.Change) (added, removed, changed int) {
	for _, ch := range diff {
		switch ch.Kind {
		case model.Added, model.SheetAdded:
			added++
		case model.Removed, model.SheetGone:
			removed++
		default:
			changed++
		}
	}
	return
}

// historyChosen is the version chosen: when and why, its note, what it
// changed from the one before, and the key to bring it back.
func (a *app) historyChosen(t *ui.Theme) {
	col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Gap(14), s.Padding(18, 0, 0, 24))
	if narrowLayout {
		col.Style(s.Padding(14, 0, 0))
	}
	col.Children(func() {
		f := a.historyFile
		if f == nil {
			return
		}
		v := a.historyList[a.historySel]
		first := a.historySel == len(a.historyList)-1
		ui.Column().Style(s.Gap(6), s.NoShrink(true)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Text(whenLabel(v.Time, a.now())).Style(s.FontSize(15), s.FontWeight(600), s.NoShrink(true))
				reason := s.Palette.TextMuted
				if v.Reason == versions.AI || v.Reason == versions.External {
					reason = s.Palette.Accent
				}
				ui.Text(versions.Label(v.Reason)).Style(s.FontSize(textSmall), s.TextColor(reason), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
				if !first {
					ui.Text("和上一版比").Style(s.FontSize(textCaption), s.TextColor(faint(t)), s.NoShrink(true))
				}
			})
			if v.Note != "" {
				ui.Text(v.Note).Style(s.FontSize(textSmall), s.TextColor(ink2(t)), s.LineHeight(1.5), s.MaxLines(3))
			}
		})
		if !first {
			added, removed, changed := historyCounts(a.historyDiff)
			figureStrip([]figureCell{{figure{added, "新增"}, toneDone}, {figure{removed, "删除"}, toneLate}, {figure{changed, "改动"}, toneInk}}, nil)
		}
		scrollView().Key("changes").Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
			if len(a.historyDiff) == 0 { // the earliest, or one the same as the one before: said, not a blank
				said := "和上一版一样，没有改动。"
				if first {
					said = "这是留下的第一个版本，没有更早的可以比较。恢复它，导图就回到那时的样子。"
				}
				ui.Text(said).Style(s.FontSize(textSmall), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.5))
				return
			}
			ui.Column().Style(s.Gap(2)).Children(func() {
				partName("改动").Style(s.Margin(0, 0, 6))
				for i, ch := range a.historyDiff {
					a.changeRow(fmt.Sprint("ch", i), ch, t)
				}
			})
		})
		ui.Row().Style(s.Gap(12), s.Align(s.Center), s.Padding(14, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(hairline(t)), s.NoShrink(true)).Children(func() {
			ui.Text("恢复后可以撤销；恢复前的内容也会存为一个版本。").Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.Shrink(1), s.MinWidth(0))
			accentButton("恢复到这个版本", "导图回到这个版本的样子").OnClick(func() {
				a.later(func() { a.restoreVersion(f) })
			})
		})
	})
}

// changeColor is the color of a kind of change: what is new green, what
// went red, a task's state the accent, the rest muted.
func changeColor(k model.ChangeKind) s.Color {
	switch k {
	case model.Added, model.SheetAdded:
		return s.Palette.Success
	case model.Removed, model.SheetGone:
		return s.Palette.Danger
	case model.StatusSet, model.TaskSet:
		return s.Palette.Accent
	}
	return s.Palette.TextMuted
}

// changeRow is a change: its kind in an outlined tag of its color, the
// topic's title, where it is; a click on one still in the map goes there.
func (a *app) changeRow(key string, ch model.Change, t *ui.Theme) {
	col := changeColor(ch.Kind)
	row := ui.Row().Key(key).Style(s.Padding(7, 8), s.Gap(10), s.Radius(radiusRow), s.Align(s.Start), s.Width(s.Fill))
	live := ch.ID != "" && a.file.SheetOf(ch.ID) != nil
	hov := false
	if live { // still in the map: a click shows it
		row.Style(s.Cursor(s.CursorPointer)).Tooltip("在导图中查看")
		row.Style(s.Hover(s.Background(s.Palette.Text.Alpha(0.04))))
		hov = hovered(row)
		row.OnClick(func() {
			defer wrote(inWindows)
			id := ch.ID
			sheet := a.file.SheetOf(id).ID
			a.historyOpen = false
			a.later(func() { a.goToNode(a.path, sheet, id) })
		})
	}
	row.Children(func() {
		// The change's kind, outlined as every pill (0.116.2: it was filled).
		ui.Box().Style(s.MinWidth(40), s.Padding(1, 5), s.Radius(4), s.BorderWidth(1), s.BorderColor(col.Alpha(0.45)), s.NoShrink(true), s.Align(s.Center), s.Margin(1, 0, 0)).PassThrough(true).Children(func() {
			mono(ui.Text(string(ch.Kind)).Style(s.FontSize(11), s.TextColor(col), s.NoWrap(true)))
		})
		ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(3)).PassThrough(true).Children(func() {
			title := ch.Title
			if title == "" {
				title = "（无标题）"
			}
			ui.Text(title).Style(s.FontSize(14))
			info := ch.Where
			if ch.Detail != "" {
				if info != "" {
					info += " · "
				}
				info += ch.Detail
			}
			if info != "" {
				ui.Text(info).Style(s.FontSize(textCaption), s.TextColor(faint(t)))
			}
		})
		if hov && !narrowLayout {
			ui.Text("在导图中查看 ›").Style(s.FontSize(textCaption), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.Margin(1, 0, 0)).PassThrough(true)
		}
	})
}
