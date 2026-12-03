package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// The day's backup is on with no folder chosen, beside the settings, and
// each is read back whole once written.
func TestBackupOnByDefault(t *testing.T) {
	a, _ := newTestApp(t)
	a.cfg.BackupOff = false
	if a.backupDir() != defaultBackupDir() || defaultBackupDir() == "" {
		t.Fatalf("backups to %q", a.backupDir())
	}
	a.autoBackup()
	list := backupsIn(defaultBackupDir())
	if len(list) != 1 || a.backupErr != "" || a.cfg.BackupFiles == 0 {
		t.Fatalf("%d backups, %q, %d files", len(list), a.backupErr, a.cfg.BackupFiles)
	}
	if n, err := checkBackup(list[0].path); err != nil || n != a.cfg.BackupFiles {
		t.Fatalf("checked %d, %v", n, err)
	}
	// Turned off, none; a phone keeps none unless a folder was chosen.
	a.cfg.BackupOff = true
	if a.backupDir() != "" {
		t.Fatal("still on")
	}
}

// A backup put back makes the folder as it was: a map changed comes
// back, a map made since goes, a clip deleted since comes back; the
// folder as it was is backed up first, and 撤销 puts it back.
func TestRestoreBackup(t *testing.T) {
	a, _ := newTestApp(t)
	a.cfg.LibraryManual = true
	clip, _ := a.addClipText("备份前的随记", "手动")
	backups := t.TempDir()
	a.cfg.BackupDir = backups
	a.autoBackup()
	zips := backupsIn(backups)
	if len(zips) != 1 {
		t.Fatalf("%d backups", len(zips))
	}

	// Things change.
	a.mutate("", func() { a.doc.Root.Title = "后来改的" })
	a.flush()
	newer := filepath.Join(a.dir, model.FileName("后来新建"))
	if err := model.NewFile("后来新建").Save(newer); err != nil {
		t.Fatal(err)
	}
	if err := a.lib.Delete(clip.ID); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(a.dir, ".sync"), 0o755)
	os.WriteFile(filepath.Join(a.dir, ".sync", "memory"), []byte("x"), 0o644) // not the backup's

	a.now = func() time.Time { return testNow.Add(time.Hour) }
	a.restoreBackup(zips[0].path, false)
	if a.saveErr != "" {
		t.Fatal(a.saveErr)
	}
	if a.doc.Root.Title == "后来改的" {
		t.Fatal("the map shown not put back")
	}
	if _, err := os.Stat(newer); !os.IsNotExist(err) {
		t.Fatal("a map made since is still there")
	}
	if a.lib.Find(clip.ID) == nil {
		t.Fatal("the clip not back")
	}
	if _, err := os.Stat(filepath.Join(a.dir, ".sync", "memory")); err != nil {
		t.Fatal("the sync's memory taken away")
	}
	var before string
	for _, b := range backupsIn(backups) {
		if b.before {
			before = b.path
		}
	}
	if before == "" || !strings.Contains(a.notice, "已恢复到") || a.noticeUndo == nil {
		t.Fatalf("no backup of before (%q), notice %q", before, a.notice)
	}

	// 撤销: as it was before.
	a.noticeUndo()
	if a.doc.Root.Title != "后来改的" {
		t.Fatalf("not undone: %q", a.doc.Root.Title)
	}
	if _, err := os.Stat(newer); err != nil {
		t.Fatal("the map made since not back")
	}
	if a.lib.Find(clip.ID) != nil {
		t.Fatal("the clip deleted is back")
	}
}

// A backup that is not whole is not put back, and nothing is touched.
func TestBrokenBackupNotPutBack(t *testing.T) {
	a, _ := newTestApp(t)
	backups := t.TempDir()
	a.cfg.BackupDir = backups
	a.autoBackup()
	zip := backupsIn(backups)[0].path
	data, _ := os.ReadFile(zip)
	for i := len(data) / 3; i < len(data)/2; i++ {
		data[i] ^= 0xff
	}
	os.WriteFile(zip, data, 0o644)
	a.mutate("", func() { a.doc.Root.Title = "现在的" })
	a.flush()
	a.restoreBackup(zip, false)
	if !strings.Contains(a.saveErr, "恢复失败") || a.doc.Root.Title != "现在的" {
		t.Fatalf("%q, %q", a.saveErr, a.doc.Root.Title)
	}
	if len(backupsIn(backups)) != 1 {
		t.Fatal("a backup of before made for nothing")
	}
}
