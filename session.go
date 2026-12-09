package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Each map keeps how it was left: the canvas shown, the view, where each
// canvas was looked at from and the node selected on it, and, while the app
// runs, its undo history. Switching back to a map, or opening the app
// again, shows it as it was. This is kept apart from the maps, in the
// app's own folder, so their files change only when they do.

// A step of undo is a copy of the whole map, so the steps are bounded by
// what they hold as well as by their number: two hundred of a map of five
// thousand topics were 245 MB, and every map opened kept its own until the
// app closed. A map's steps are at most histSteps and, beyond the last
// histKeep, what fits in histBytes; and of the maps not open, only the
// histMaps left last keep theirs.
const (
	histSteps = 200
	histBytes = 48 << 20
	histKeep  = 30
	histMaps  = 3
)

func newHistory() *model.History {

	return model.NewHistory(histSteps).Budget(histBytes, histKeep)
}

// keepHistory keeps the open map's steps for when it is come back to, and
// forgets those of the maps left longest ago.
func (a *app) keepHistory() {
	defer wrote(inMaps)
	a.hists[a.path] = a.hist
	if a.histAt == nil {
		a.histAt = map[string]time.Time{}
	}
	a.histAt[a.path] = a.modTime
	used := a.histUsed[:0:0]
	for _, p := range a.histUsed {
		if p != a.path && a.hists[p] != nil { // some were dropped meanwhile (editMapAt)
			used = append(used, p)
		}
	}
	a.histUsed = append(used, a.path)
	// The open map is the last of them, and not counted.
	for len(a.histUsed) > histMaps+1 {
		delete(a.hists, a.histUsed[0])
		delete(a.histAt, a.histUsed[0])
		a.histUsed = a.histUsed[1:]
	}
}

// camState is a canvas's camera as remembered.
type camState struct {
	X        float32 `json:"x"`
	Y        float32 `json:"y"`
	Zoom     float32 `json:"zoom"`
	Selected string  `json:"selected,omitempty"`
}

// fileView is how a map was left.
type fileView struct {
	Sheet string              `json:"sheet"`
	Mode  int                 `json:"mode"`
	Cams  map[string]camState `json:"cams"`
	// Lens is how the map's canvas was colored (lens.go); "" by its branches.
	Lens string `json:"lens,omitempty"`
}

func viewsPath() string {
	p := configPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "views.json")
}

func loadViews() map[string]*fileView {
	views := map[string]*fileView{}
	if p := viewsPath(); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &views)
		}
	}
	return views
}

func (a *app) saveViews() {
	defer wrote(inMaps)
	p := viewsPath()
	if p == "" {
		return
	}
	// Maps that are gone are forgotten.
	for path := range a.views {
		if _, err := os.Stat(path); err != nil {
			delete(a.views, path)
		}
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return
	}
	b, _ := json.MarshalIndent(a.views, "", "  ")
	_ = writeFile(p, b) // whole or not at all: half a file read as no view of any map
}

// rememberView keeps how the open map is left, and its history.
func (a *app) rememberView() {
	defer wrote(inMaps | inMap | inLib)
	if a.file == nil || a.path == "" || a.doc == nil {
		return
	}
	a.cam().selected = a.selected
	v := &fileView{Sheet: a.doc.ID, Mode: a.mode, Cams: map[string]camState{}, Lens: a.lens}
	if v.Mode == viewDiagram { // a diagram is come back from, to the map
		v.Mode = viewMap
	}
	for id, c := range a.cams {
		if c.placed {
			v.Cams[id] = camState{X: c.X, Y: c.Y, Zoom: c.Zoom, Selected: c.selected}
		} else if c.selected != "" {
			v.Cams[id] = camState{Zoom: c.Zoom, Selected: c.selected} // placed anew
		}
	}
	a.views[a.path] = v
	a.keepHistory()
}

// restoreView shows the map just opened as it was left: its canvas, view,
// cameras and history. A map never opened starts on its first canvas.
func (a *app) restoreView(f *model.File) {
	defer wrote(inMaps | inMap | inLib | inPlace)
	a.cams = map[string]*camera{}
	// Its steps are of the file as it was left. Changed since by an agent
	// or the sync, they are of another content: undone, the map was put
	// back to before that change and saved so, with nothing said.
	a.hist = a.hists[a.path]
	if a.hist == nil || !a.histAt[a.path].Equal(a.modTime) {
		a.hist = newHistory()
	}
	sheet := f.Sheets[0].ID
	a.lens, a.lensRoot = lensBranch, false // a map never looked at through one is by its branches
	if v := a.views[a.path]; v != nil {
		if lensNamed(v.Lens) {
			a.lens = v.Lens
		}
		for id, c := range v.Cams {
			if d, _ := f.Sheet(id); d == nil {
				continue
			}
			z := c.Zoom
			if z <= 0 {
				z = 1
			}
			a.cams[id] = &camera{X: c.X, Y: c.Y, Zoom: z, placed: c.X != 0 || c.Y != 0, selected: c.Selected}
		}
		if d, _ := f.Sheet(v.Sheet); d != nil {
			sheet = v.Sheet
		}
		if v.Mode >= viewMap && v.Mode <= viewTable {
			a.mode = v.Mode
		}
		switch a.mode { // views the maps have no more
		case viewAgenda: // the tasks' page has the days
			a.mode = viewBoard
		case viewTable:
			a.mode = viewMap
		}
	}
	a.doc = nil
	a.showSheet(sheet)
}

// renameViews follows a map, or a folder of maps, to its new path.
func (a *app) renameViews(follow func(string) string) {
	defer wrote(inMaps)
	views, hists := map[string]*fileView{}, map[string]*model.History{}
	for p, v := range a.views {
		views[follow(p)] = v
	}
	for p, h := range a.hists {
		hists[follow(p)] = h
	}
	at := map[string]time.Time{}
	for p, t := range a.histAt {
		at[follow(p)] = t
	}
	for i, p := range a.histUsed {
		a.histUsed[i] = follow(p)
	}
	a.views, a.hists, a.histAt = views, hists, at
}
