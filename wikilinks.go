package main

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/skills"
)

// Links both ways, wherever something is written. [[ begun in a thought
// or in a node's note offers what there is to link to: thoughts and clips,
// maps, the topics of every map; one chosen is a link there, and what it
// links to says so in turn (refIndex). A thought keeps a link as a token
// in its words, <clip:id>, <mindmap:map#id> or <skill:name> (refToken); a
// node's note as a link of its Markdown, [name](mindmap:map#id)
// (noteLink). Before this a thought could name only another thought or
// clip, and a note nothing.

// refToken is a link in a thought's words: to a clip, a topic, a map or
// a skill.
var refToken = regexp.MustCompile(`<((?:clip|mindmap|skill):[^>\n]+)>`)

// noteLink is a link of this kind in a node's note, as its Markdown has it.
var noteLink = regexp.MustCompile(`\]\(<?((?:clip|mindmap|skill):[^)>\n]+)>?\)`)

// A linkOffer is something [[ offers to link to.
type linkOffer struct {
	link  string // "clip:id", "mindmap:map#id" or "skill:name", whole: never relative to a map
	name  string // as it is written and shown
	where string // a word on it: its kind, or the map it is of
}

// linkOffers are what [[part offers: the thoughts and clips named so, the
// maps, and, once something is written, the skills and the topics of
// every map; n of each at most.
func (a *app) linkOffers(part string, n int) []linkOffer {
	defer wrote(inLib)
	// Worked out once for what is typed and what there is to offer: they
	// are asked for at every frame while a [[ stands open, and were every
	// clip's name made and every map gone through each time, a map not
	// read yet read for it.
	of := offersFor{part: part, n: n, lib: a.lib, version: a.lib.Version, maps: a.mapsState(), skills: a.skills.report, inbox: a.inboxPath()}
	if o := &a.collect.offers; o.offersFor != of || !o.made {
		*o = offersMade{of, true, a.findLinkOffers(part, n)}
	}
	return a.collect.offers.list
}

// offersFor is what the offers of a [[ depend on: what is typed, the
// clips, the maps (the open one as edited) and the skills.
type offersFor struct {
	part    string
	n       int
	lib     *library.Library
	version int
	maps    string
	skills  *skills.Report
	inbox   string
}

type offersMade struct {
	offersFor
	made bool
	list []linkOffer
}

func (a *app) findLinkOffers(part string, n int) []linkOffer {
	var out []linkOffer
	low := strings.ToLower(strings.TrimSpace(part))
	for _, cl := range a.clipsNamed(part, n) {
		kind := "资料"
		if isMemo(cl) {
			kind = "随记"
		}
		out = append(out, linkOffer{clipScheme + cl.ID, refName(cl), kind})
	}
	maps := 0
	for _, f := range a.recentFiles() {
		if maps < n && f.Path != a.inboxPath() && strings.Contains(strings.ToLower(mapName(f.Path)), low) {
			if l := a.mapLink(f.Path); l != "" {
				out = append(out, linkOffer{l, mapName(f.Path), "导图"})
				maps++
			}
		}
	}
	if low == "" {
		return out
	}
	for _, e := range a.skillsNamed(low, n) {
		out = append(out, linkOffer{skillScheme + e.Name, e.Name, "技能"})
	}
	topics := 0
	for _, fi := range a.recentFiles() {
		if topics >= n {
			break // enough of them: no other map is read for more
		}
		f := a.mapFile(fi.Path)
		if f == nil {
			continue
		}
		for _, d := range f.Sheets {
			d.Walk(func(nd, _ *model.Node, _ int) bool {
				if topics >= n {
					return false
				}
				if nd != d.Root && strings.Contains(strings.ToLower(nd.Title), low) {
					out = append(out, linkOffer{a.wholeNodeLink(fi.Path, nd.ID), nd.Title, mapName(fi.Path)})
					topics++
				}
				return true
			})
		}
	}
	return out
}

// wholeNodeLink is the link to a node that says its map whatever map is
// open: what a thought keeps, which is of no map.
func (a *app) wholeNodeLink(path, id string) string {
	rel, err := filepath.Rel(a.dir, path)
	if err != nil {
		rel = path
	}
	return nodeScheme + filepath.ToSlash(strings.TrimSuffix(rel, model.Ext)) + "#" + id
}

// linkBegun is what follows a [[ not yet closed at the end of text, and
// where the [[ is, in bytes; ok when there is one.
func linkBegun(text string) (part string, at int, ok bool) {
	at = strings.LastIndex(text, "[[")
	if at < 0 || strings.ContainsAny(text[at:], "]\n") {
		return "", 0, false
	}
	return text[at+2:], at, true
}

// nodeOfLink is the map and the node a link to a node names, as written
// (not resolved after a move), and whether it is one.
func (a *app) nodeOfLink(link string) (path, id string, ok bool) {
	rest, ok := strings.CutPrefix(link, nodeScheme)
	if !ok {
		return "", "", false
	}
	rel, id, _ := strings.Cut(rest, "#")
	if rel == "" {
		return a.path, id, true
	}
	return filepath.Join(a.dir, filepath.FromSlash(rel)+model.Ext), id, true
}

// tokenLinks are the links a thought's words hold, in order, each once.
func tokenLinks(text string) []string {
	var out []string
	for _, m := range refToken.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(out, m[1]) {
			out = append(out, m[1])
		}
	}
	return out
}
