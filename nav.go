package main

import (
	"fmt"
	"slices"
)

// Back and forward (⌘[ and ⌘]): the places gone through, as a browser
// keeps them. A link followed, 前往 of a related topic, a clip opened from
// a topic, a place of the top row: each moved the window somewhere, and
// there was no way back but to go there again (the user's, 0.113).
//
// Where the window is is a spot. What makes a new one is a change of the
// place, the map, the canvas, the clip shown, the task shown or the list,
// seen once a frame (navTick); a topic chosen on the canvas is not, or
// every click would be a step. A jump to a topic of the same map is one
// (goToNode says so: navJump). What a spot keeps of where it was is
// taken as it is left, so that going back returns to the topic that was
// chosen then.

// navMost is how many spots back are kept.
const navMost = 60

// spot is where the window is.
type spot struct {
	place               int
	path, sheet, node   string
	mode                int
	clip                string
	kind                int
	cat, tag, query     string
	list                int
	task, onMap, folder string
}

// key is what makes a spot another: all but the topic chosen.
func (s spot) key() string {
	return fmt.Sprint(s.place, "|", s.path, "|", s.sheet, "|", s.mode, "|", s.clip, "|", s.kind, "|", s.cat, "|", s.tag,
		"|", s.list, "|", s.task, "|", s.onMap, "|", s.folder)
}

type navState struct {
	back, fwd []spot
	cur       spot
	curKey    string
}

// spotNow is where the window is now.
func (a *app) spotNow() spot {
	s := spot{place: a.place()}
	switch s.place {
	case placeMaps:
		if a.libOpen { // 项目's cards
			s.folder = a.projFolder
			break
		}
		s.path, s.node, s.mode = a.path, a.selected, a.mode
		if a.doc != nil {
			s.sheet = a.doc.ID
		}
	case placeToday:
		s.list, s.task, s.onMap = a.tasks.view, a.tasks.sel, a.tasks.onMap
	case placeCollect:
		s.clip, s.kind, s.cat, s.tag, s.query = a.libSel, a.libKind, a.libCat, a.libTag, a.libQuery
	}
	return s
}

// navTick notes a move of the window, once a frame: the spot left goes
// back.
func (a *app) navTick() {
	defer wrote(inMap)
	s := a.spotNow()
	k := s.key()
	switch {
	case a.nav.curKey == "":
	case k != a.nav.curKey:
		a.navPush(a.nav.cur)
		a.nav.fwd = nil
	}
	a.nav.cur, a.nav.curKey = s, k
}

// navJump notes a jump the frame would not see as one: to another topic
// of the map shown.
func (a *app) navJump() {
	defer wrote(inMap)
	if a.nav.curKey == "" {
		return
	}
	a.nav.cur = a.spotNow()
	a.navPush(a.nav.cur)
	a.nav.fwd = nil
}

func (a *app) navPush(s spot) {
	defer wrote(inMap)
	if n := len(a.nav.back); n > 0 && a.nav.back[n-1] == s {
		return
	}
	a.nav.back = append(a.nav.back, s)
	if len(a.nav.back) > navMost {
		a.nav.back = slices.Delete(a.nav.back, 0, len(a.nav.back)-navMost)
	}
}

// canBack and canForward tell whether there is a spot that way.
func (a *app) canBack() bool    { return len(a.nav.back) > 0 }
func (a *app) canForward() bool { return len(a.nav.fwd) > 0 }

// goBack goes to the spot before; a spot that is no more (a map deleted,
// a clip gone) is passed over.
func (a *app) goBack() {
	defer wrote(inMap)
	a.navGo(&a.nav.back, &a.nav.fwd, "已经是最早的位置")
}

// goForward goes to the spot that was gone back from.
func (a *app) goForward() {
	defer wrote(inMap)
	a.navGo(&a.nav.fwd, &a.nav.back, "已经是最新的位置")
}

func (a *app) navGo(from, to *[]spot, none string) {
	defer wrote(inMap | inLib)
	here := a.spotNow()
	for len(*from) > 0 {
		s := (*from)[len(*from)-1]
		*from = (*from)[:len(*from)-1]
		if a.goSpot(s) {
			*to = append(*to, here)
			a.nav.cur, a.nav.curKey = a.spotNow(), a.spotNow().key()
			return
		}
	}
	a.tell(none)
}

// goSpot puts the window where the spot was, and tells whether it could.
func (a *app) goSpot(s spot) bool {
	defer wrote(inMap | inLib | inTasks | inPlace | inMemo)
	switch s.place {
	case placeMaps:
		if s.path == "" {
			a.showProjects()
			a.projFolder = s.folder
			return true
		}
		if s.path != a.path {
			if modTime(s.path).IsZero() || a.open(s.path) != nil {
				return false
			}
		}
		a.commitEditIfAny()
		a.libOpen, a.tasks.open, a.projOpen, a.skillsOpen = false, false, false, false
		a.lightbox, a.presenting = "", false
		if s.mode == viewDiagram && a.mode != viewDiagram {
			s.mode = viewMap // a diagram's state is of the topic it was drawn for, gone with the map left
		}
		a.mode = s.mode
		if d, _ := a.file.Sheet(s.sheet); d != nil {
			a.showSheet(s.sheet)
		}
		a.multi = nil
		if n, _ := a.doc.Find(s.node); s.node != "" && n != nil {
			if a.focusNode() != nil && !a.focusNode().Contains(s.node) {
				a.focusOn("")
			}
			a.selectNode(s.node)
		}
	case placeToday:
		a.goToday()
		a.tasks.view, a.tasks.onMap = s.list, s.onMap
		a.tasks.sel = s.task
		if s.task != "" {
			a.tasks.reveal = s.task
		}
	case placeCollect:
		if s.clip != "" && a.lib.Find(s.clip) == nil {
			s.clip = ""
		}
		a.showLibrary()
		a.libSel, a.libKind, a.libCat, a.libTag, a.libQuery = s.clip, s.kind, s.cat, s.tag, s.query
	case placeSkills:
		if onPhone {
			return false
		}
		a.showSkills()
	}
	return true
}
