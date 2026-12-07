package main

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
)

// A backup is checked once written, and can be put back from the
// settings: a backup never read until the day it was needed was one not
// known to be whole, and putting one back by hand, unzipping it over the
// folder, left what was made since beside what came back.
//
// Putting one back makes the folder as it was then: its files written,
// what the folder has that it had not taken out; the AI agents' skills
// are not touched. The folder as it was before is backed up first, which
// 撤销 puts back as any backup.

// backupBefore is the name of the backup of the folder made as another is
// put back, by the time.
const backupBefore = " 恢复前 "

// defaultBackupDir is where the day's backup goes when no folder was
// chosen: beside the settings, on this computer, out of the maps folder
// and its sync.
func defaultBackupDir() string {
	p := configPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "备份")
}

// backupDir is the folder of the day's backups: the one chosen, else the
// default one, unless turned off; none on a phone unless one was chosen,
// its room being small.
func (a *app) backupDir() string {
	switch {
	case a.cfg.BackupDir != "":
		return a.cfg.BackupDir
	case a.cfg.BackupOff || onPhone:
		return ""
	}
	return defaultBackupDir()
}

// checkBackup reads every file of a backup to its end, which checks each
// against the sum the zip keeps of it, and tells how many there are.
func checkBackup(p string) (files int, err error) {
	zr, err := zip.OpenReader(p)
	if err != nil {
		return 0, err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return files, fmt.Errorf("「%s」读不出来：%w", f.Name, err)
		}
		_, err = io.Copy(io.Discard, r)
		r.Close()
		if err != nil {
			return files, fmt.Errorf("「%s」读不出来：%w", f.Name, err)
		}
		files++
	}
	return files, nil
}

// backupFolderOf is the folder of the maps in a backup: the one at its
// top that is not the skills'.
func backupFolderOf(zr *zip.Reader) (string, error) {
	tops := map[string]bool{}
	for _, f := range zr.File {
		top, _, _ := strings.Cut(f.Name, "/")
		if top != skillsInBackup && top != "" {
			tops[top] = true
		}
	}
	if len(tops) != 1 {
		return "", errors.New("这不是 MyMind 的备份")
	}
	for top := range tops {
		return top, nil
	}
	return "", nil
}

// putBack makes dir as the backup at from holds it, having backed it up
// first at before when that is not "". What the backup leaves out of the
// folder (the sync's memory, files in the middle of being written, the
// folders of skip) is left as it is.
func putBack(from, dir, before string, skip ...string) error {
	if _, err := checkBackup(from); err != nil {
		return fmt.Errorf("备份文件已损坏，没有动现在的文件夹：%w", err)
	}
	zr, err := zip.OpenReader(from)
	if err != nil {
		return err
	}
	defer zr.Close()
	top, err := backupFolderOf(&zr.Reader)
	if err != nil {
		return err
	}
	if before != "" {
		if err := os.MkdirAll(filepath.Dir(before), 0o755); err != nil {
			return err
		}
		if err := zipFolder(dir, before, nil, skip...); err != nil {
			return fmt.Errorf("恢复前没能先备份现在的文件夹，没有动它：%w", err)
		}
	}
	kept := map[string]bool{}
	for _, f := range zr.File {
		rel, ok := strings.CutPrefix(f.Name, top+"/")
		if !ok || f.FileInfo().IsDir() || rel == "" {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(rel)) || leftOut(rel) {
			continue // nothing out of the folder, nor what is the folder's own
		}
		to := filepath.Join(dir, filepath.FromSlash(rel))
		kept[filepath.Clean(to)] = true
		if err := unzipTo(f, to); err != nil {
			return fmt.Errorf("「%s」没能放回：%w", rel, err)
		}
	}
	// What was made since goes: it is in the backup made before.
	var gone []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if d.IsDir() {
			if leftOut(filepath.ToSlash(rel)) || slices.Contains(skip, p) {
				return filepath.SkipDir
			}
			gone = append(gone, p) // removed below if left empty
			return nil
		}
		if d.Type().IsRegular() && !strings.HasSuffix(p, ".tmp") && !kept[filepath.Clean(p)] && readable(p) {
			_ = os.Remove(p) // what cannot be read is in no backup, and stays
		}
		return nil
	})
	slices.Reverse(gone) // the deepest first
	for _, p := range gone {
		_ = os.Remove(p) // only if empty
	}
	return nil
}

// leftOut tells whether a path of the folder is one no backup holds nor
// takes away: the sync's memory.
func leftOut(rel string) bool {
	first, _, _ := strings.Cut(path.Clean(rel), "/")
	return first == ".sync"
}

// unzipTo writes a file of a zip at to, whole or not at all.
func unzipTo(f *zip.File, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	tmp, err := os.CreateTemp(filepath.Dir(to), "."+filepath.Base(to)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, r)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	_ = os.Chtimes(tmp.Name(), f.Modified, f.Modified)
	return atomicfile.Replace(tmp.Name(), to)
}

// backupFile is a backup in the folder of backups.
type backupFile struct {
	path   string
	day    time.Time
	before bool // made as another was put back
	size   int64
}

// backupsIn lists the backups of a folder, the newest first.
func backupsIn(dir string) []backupFile {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []backupFile
	for _, e := range entries {
		name := e.Name()
		rest, ok := strings.CutPrefix(name, backupPrefix)
		if !ok || !strings.HasSuffix(name, ".zip") {
			continue
		}
		b := backupFile{path: filepath.Join(dir, name)}
		day, before, ok := backupNamed(rest)
		if !ok {
			continue
		}
		b.day, b.before = day, before
		if info, err := e.Info(); err == nil {
			b.size = info.Size()
		}
		out = append(out, b)
	}
	slices.SortFunc(out, func(x, y backupFile) int { return y.day.Compare(x.day) })
	return out
}

// restoreBackup puts a backup back, in the background: the folder backed
// up first, the map shown and 收集 read again, said with 撤销, which puts
// the folder of before back.
func (a *app) restoreBackup(from string, undo bool) {
	if a.backupBusy || a.syncBusy {
		a.tell("正在备份或同步，等它做完再恢复")
		return
	}
	a.flush()
	dir, skip := a.dir, a.backupDir()
	before := ""
	if !undo {
		into := skip
		if into == "" {
			into = defaultBackupDir()
		}
		now := a.now()
		// To the second: a second restore in the same minute wrote over
		// the first's, the folder as it was before either (0.114.1).
		before = filepath.Join(into, backupPrefix+now.Format("2006-01-02")+backupBefore+now.Format("150405")+".zip")
	}
	a.backupBusy, a.restoring = true, true
	a.async(func() (any, error) {
		return nil, putBack(from, dir, before, skip)
	}, func(_ any, err error) {
		a.backupBusy, a.restoring = false, false
		a.afterPutBack()
		if err != nil {
			a.saveErr = "恢复失败：" + err.Error()
			return
		}
		if undo {
			a.tell("已回到恢复之前的样子")
			return
		}
		a.tellUndo("已恢复到 "+backupDay(from)+" 的备份", func() { a.restoreBackup(before, true) })
	})
}

// backupDay is the day a backup says it is of, as 12月1日.
func backupDay(p string) string {
	// By its name alone: asked in a frame, it read the folder (0.114.1).
	if rest, ok := strings.CutPrefix(filepath.Base(p), backupPrefix); ok {
		if day, _, ok := backupNamed(rest); ok {
			return day.Format("1月2日")
		}
	}
	return filepath.Base(p)
}

// backupNamed reads a backup's day, and whether it was made before a
// restore, from its name after the prefix.
func backupNamed(rest string) (day time.Time, before, ok bool) {
	rest = strings.TrimSuffix(rest, ".zip")
	date, at, before := strings.Cut(rest, backupBefore)
	day, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return day, false, false
	}
	if before {
		layout := "150405"
		if len(at) == 4 { // named to the minute, before 0.114.1
			layout = "1504"
		}
		if t, err := time.ParseInLocation(layout, at, time.Local); err == nil {
			day = day.Add(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second)
		}
	}
	return day, before, true
}

// afterPutBack reads again what a backup put back: the maps, 收集, and
// the map shown, or the first if it is gone.
func (a *app) afterPutBack() {
	a.refreshFiles()
	a.openLibrary()
	if a.path == "" {
		return
	}
	if _, err := os.Stat(a.path); err == nil {
		a.reload()
		return
	}
	a.path, a.file, a.doc = "", nil, nil
	if len(a.files) > 0 {
		_ = a.open(a.files[0].Path)
	}
}

// restoreRows lists the backups of the folder of backups, each put back
// by its key, asked first.
func (a *app) restoreRows() {
	c := ui.Current()
	dir := a.backupDir()
	if dir == "" {
		dir = defaultBackupDir()
	}
	list := a.backupList(dir)
	rowsField("恢复", "把导图文件夹（含收集）换回某一天备份时的样子；恢复前会先备份一份现在的，恢复后可以撤销。AI 工具的技能不会动。", func() {
		if len(list) == 0 {
			setRow("还没有备份", "每天第一次打开时会自动备份一份", nil)
			return
		}
		for i, b := range list {
			if i > 0 {
				setLine()
			}
			name := b.day.Format("2006-01-02")
			if b.before {
				name = b.day.Format("2006-01-02 15:04") + " · 恢复前"
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			k := c.Key(b.path)
			setRow(k, name, sizeWord(b.size), func() {
				// TODO(mygo 1.0): this handler changes a.restoreAsk, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				button(k, "恢复…").Tooltip("把导图文件夹换回这份备份的样子").OnClick(func() {
					a.restoreAsk = b.path
				})
			})
		}
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if !onPhone {
		ui.Row().Children(func() {
			textKey("从其他备份文件恢复…", "从其他备份文件恢复", "选一个 MyMind 备份的 zip 文件").OnClick(func() {
				a.plat.OpenFile("选择备份文件", []string{"zip"}, func(p string) {
					if p != "" {
						a.restoreAsk = p
					}
				})
			})
		})
	}
}

// backupList is the backups of a folder, read again every few seconds,
// not at every frame.
func (a *app) backupList(dir string) []backupFile {
	l := &a.backups
	if l.dir != dir || a.now().Sub(l.at) > 3*time.Second {
		l.dir, l.at, l.list = dir, a.now(), backupsIn(dir)
		if len(l.list) > 20 {
			l.list = l.list[:20]
		}
	}
	return l.list
}

// restoreConfirm asks before a backup is put back.
func (a *app) restoreConfirm() {
	open := a.restoreAsk != ""
	if !open {
		return
	}
	day := backupDay(a.restoreAsk)
	says := "导图文件夹（含收集）会换回这份备份的样子，之后新建和改过的内容会先存进一份「恢复前」的备份，恢复后也可以撤销。"
	// TODO(mygo 1.0): ui.AlertDialog takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
	// TODO(mygo 1.0): ui.AlertDialog returns nothing in 1.0: each button is a ui.AlertButton{Label, Destructive, OnClick} that runs what it does; Escape closes the alert, running none
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if ui.AlertDialog(&open, "恢复到 "+day+" 的备份？", says, "取消", "恢复") == 1 {
		a.restoreBackup(a.restoreAsk, false)
	}
	if !open {
		a.restoreAsk = ""
	}
}

// sizeWord says a size in bytes as 3.2 MB.
func sizeWord(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

// readable tells whether a file can be opened: one that cannot was not
// put in the backup made before a restore, and is not taken away by it.
func readable(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	f.Close()
	return true
}
