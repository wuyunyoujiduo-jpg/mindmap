package main

import (
	"strconv"
	"strings"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// showSheet shows a canvas of the file, keeping the selection of the one
// shown before.
func (a *app) showSheet(id string) {
	defer wrote(inMap | inLib)
	d, _ := a.file.Sheet(id)
	if d == nil {
		return
	}
	if a.doc != nil {
		a.cam().selected = a.selected
	}
	if a.editing != "" && a.doc != nil && a.doc.ID != id {
		a.commitEdit()
	}
	if a.doc == nil || a.doc.ID != id {
		// What was chosen of the canvas left, and a relation begun on it,
		// are not of this one: the panel said one topic chosen of several,
		// and a relation ended here joined a topic that is not here. With
		// no canvas before (the one shown deleted, a step of the history
		// put back) they may be of one that is no more.
		a.multi, a.relFrom, a.relTo, a.selRel = nil, "", nil, ""
	}
	a.doc = d
	a.selected = a.cam().selected
	if n, _ := d.Find(a.selected); n == nil {
		a.selected = d.Root.ID
	}
}

// addSheet makes a new canvas at the end of the row, where its + is (the
// user's, 0.108.15: made after the canvas shown, it came in among the
// others and pushed them along, away from the key pressed); a copy is
// still made by its canvas.
func (a *app) addSheet() {
	var d *model.Document
	a.mutate("", func() { d = a.file.AddSheet(-1) })
	a.showSheet(d.ID)
	a.startEdit(d.Root.ID)
}

func (a *app) duplicateSheet(id string) {
	_, i := a.file.Sheet(id)
	if i < 0 {
		return
	}
	var d *model.Document
	a.mutate("", func() { d = a.file.DuplicateSheet(i) })
	a.showSheet(d.ID)
}

func (a *app) deleteSheet(id string) {
	defer wrote(inMap)
	_, i := a.file.Sheet(id)
	if i < 0 || len(a.file.Sheets) <= 1 {
		return
	}
	a.mutate("", func() { _ = a.file.DeleteSheet(i) })
	delete(a.cams, id)
	if a.doc.ID == id {
		a.doc = nil
		a.showSheet(a.file.Sheets[max(i-1, 0)].ID)
	}
}

// setStructure lays the canvas shown out another way, placing it anew.
func (a *app) setStructure(st model.Structure) {
	defer wrote(inMap | inLib)
	if a.doc == nil || a.doc.Structure == st {
		return
	}
	d := a.doc
	a.mutate("", func() { d.Structure = st })
	c := a.cam()
	c.placed = false
}

func (a *app) moveSheet(id string, delta int) {
	d, i := a.file.Sheet(id)
	if i < 0 || i+delta < 0 || i+delta >= len(a.file.Sheets) {
		return
	}
	a.mutate("", func() { a.file.MoveSheet(i, i+delta) })
	// Said, with the way back, as the same move dragged (dropSheet).
	a.tellUndo("已把「"+d.Name()+"」移到第 "+strconv.Itoa(i+delta+1)+" 个", a.stepBack())
}

func (a *app) renameSheet(id, title string) {
	d, _ := a.file.Sheet(id)
	title = strings.TrimSpace(title)
	if d == nil || title == "" || title == d.Title {
		return
	}
	a.mutate("", func() { d.Title = title })
}
