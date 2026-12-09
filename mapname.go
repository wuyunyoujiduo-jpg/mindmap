package main

import (
	"os"
	"path/filepath"
	"regexp"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A map's name follows its central topic, that of its first canvas, once:
// a new map's name ("新导图 2") becomes the topic's as it is first given,
// and then stays, the topic renamed or not (the user's: a map named
// 202612 is that month's, whatever its center is called later). A title
// typed in a field is saved as it is typed, a pause in typing being a
// save: the name follows it to the end of that typing (nameLive), not
// the letters there were at the first pause.

// rootTitle is the map's central topic, as a file name may have it: its
// first line, without what file names cannot hold.
func rootTitle(f *model.File) string {
	if f == nil || len(f.Sheets) == 0 || f.Sheets[0].Root == nil {
		return ""
	}
	return nameFor(f.Sheets[0].Root.Title)
}

// nameFor is a title as a file's name, by the one rule of names
// (model.CleanName).
func nameFor(title string) string { return model.CleanName(title) }

var numbered = regexp.MustCompile(` \d+$`)

// newName tells whether a map's name is a new map's, numbered when
// another map had it.
func newName(name string) bool {
	return numbered.ReplaceAllString(name, "") == "新导图"
}

// followTitle renames the open map after its central topic, when its name
// is still a new map's, or was given after the title being typed now;
// save calls it. nameTitle is the topic its name was given after.
func (a *app) followTitle() {
	defer wrote(inMaps)
	live := a.nameLive
	a.nameLive = false
	if a.file == nil || a.path == "" || a.path == a.inboxPath() {
		return // the inbox is found by its name, whatever its central topic is called
	}
	title, name := rootTitle(a.file), mapName(a.path)
	followed := a.nameTitle
	// Still typed: the next save may follow the rest of it. A press of
	// the pointer, Tab or Escape ends the typing (stepEnds), as a title
	// written on the canvas is whole when kept (commitEdit).
	typing := a.lastEdit == "title:"+a.file.Sheets[0].Root.ID
	if title == "" {
		// Cleared while typed: the name still follows what is typed next,
		// as the topic it was given after (it stayed the part typed).
		a.nameLive = live && typing
		return
	}
	a.nameTitle = title
	if title == name {
		a.nameLive = live && typing
		return
	}
	base := numbered.ReplaceAllString(name, "")
	if !newName(name) && !(live && base == followed) {
		return // named already, by the topic or by the user
	}
	to := freeMapPath(filepath.Dir(a.path), title)
	if err := os.Rename(a.path, to); err != nil {
		return
	}
	model.MoveAssets(a.path, to)
	a.moved(a.path, to)
	a.nameLive = typing
}
