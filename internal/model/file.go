package model

import (
	"fmt"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/jsonkeep"
	"regexp"
	"slices"
	"strings"
	"time"
)

// File is what one mind map file holds: one or more canvases, each a map
// of its own, shown as tabs.
type File struct {
	Version int         `json:"version"`
	Sheets  []*Document `json:"sheets"`
	// Color is the map's own color ("#RRGGBB"), which its tasks and what
	// comes from it are marked with; "" is one chosen by its name.
	Color string `json:"color,omitempty"`
	// Project is the folder of the project's code, which relative links
	// of nodes are in.
	Project string `json:"project,omitempty"`
	// Repo names the project's repository by where its origin is, as
	// "github.com/owner/repo": by it the map is the project's on another
	// computer too, where the code is in another folder.
	Repo string `json:"repo,omitempty"`
	// GitHub was the repository ("owner/repo") whose issues the app made
	// tasks of, before 0.56: kept as written.
	GitHub string `json:"github,omitempty"`
	// Baseline is the commit of the project's code the map was last
	// brought up to date with: updating it, an AI reads what changed
	// since, not all the code again.
	Baseline *Baseline `json:"baseline,omitempty"`
	// Iterations were the periods tasks were planned in, as sprints, shown
	// before 0.56: kept as written.
	Iterations []Iteration `json:"iterations,omitempty"`
	// Measures were the numbers nodes were measured by, as hours or cost
	// (Node.Values), which the app showed before 0.55: kept as written.
	Measures []string `json:"measures,omitempty"`
	// Log is what AI agents reported on the project as they worked on
	// it: what a session did, a decision, a thing written down, a change
	// to the map. The newest last.
	Log []LogEntry `json:"log,omitempty"`
	// Dated is the time of the topics that say none of their own
	// (Node.Changed): the file's as it was when it was first read by an
	// app that keeps them (Load). Without it they took the file's time,
	// which is now at every save.
	Dated time.Time `json:"dated,omitzero"`

	extra jsonkeep.Extra
}

// Kinds of a log's entry.
const (
	LogSession  = "session"  // what a session of work did, as its agent summed it up
	LogDecision = "decision" // a decision, kept whole as a clip of the library
	LogTask     = "task"     // a task written down
	LogIdea     = "idea"     // a thought written down, a clip
	LogEdit     = "edit"     // a change to the map, as its agent described it
)

// maxLog is how many entries a map keeps, the oldest dropped.
const maxLog = 500

// LogEntry is a thing an AI agent reported on a map's project.
type LogEntry struct {
	ID   string    `json:"id"`
	At   time.Time `json:"at"`
	Kind string    `json:"kind"`
	Text string    `json:"text"`
	// Agent is the program that reported it, as it named itself.
	Agent string `json:"agent,omitempty"`
	// Clip is the clip made (a decision, an idea), Nodes the nodes made or
	// the one it is about.
	Clip  string   `json:"clip,omitempty"`
	Nodes []string `json:"nodes,omitempty"`
	// Commit and Branch are where the code was.
	Commit string `json:"commit,omitempty"`
	Branch string `json:"branch,omitempty"`
}

// AddLog adds an entry to the map's log, giving it an ID.
func (f *File) AddLog(e LogEntry) LogEntry {
	if e.ID == "" {
		e.ID = NewID()
	}
	f.Log = append(f.Log, e)
	if n := len(f.Log) - maxLog; n > 0 {
		f.Log = slices.Clone(f.Log[n:])
	}
	return e
}

// LogOrNil is the map's log, nil of no map.
func (f *File) LogOrNil() []LogEntry {
	if f == nil {
		return nil
	}
	return f.Log
}

// DropLog takes the entry with the ID out of the log.
func (f *File) DropLog(id string) {
	f.Log = slices.DeleteFunc(f.Log, func(e LogEntry) bool { return e.ID == id })
	if len(f.Log) == 0 {
		f.Log = nil
	}
}

// Baseline is a commit of the project's code, as of when it was set.
type Baseline struct {
	Commit  string    `json:"commit"`
	Branch  string    `json:"branch,omitempty"`
	Subject string    `json:"subject,omitempty"`
	At      time.Time `json:"at"`
}

// Iteration is a period of work, as a sprint or a milestone.
type Iteration struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Start *time.Time `json:"start,omitempty"`
	End   *time.Time `json:"end,omitempty"`
}

// Node returns the node with the ID, of any canvas, or nil.
func (f *File) Node(id string) *Node {
	if d := f.SheetOf(id); d != nil {
		n, _ := d.Find(id)
		return n
	}
	return nil
}

// NewFile returns a file with one canvas whose root has the given title.
func NewFile(title string) *File {
	d := New(title)
	d.Title = "画布 1"
	return &File{Version: FormatVersion, Sheets: []*Document{d}}
}

// Sheet returns the canvas with the ID and its index, or nil and -1.
func (f *File) Sheet(id string) (*Document, int) {
	for i, d := range f.Sheets {
		if d.ID == id {
			return d, i
		}
	}
	return nil, -1
}

// SheetOf returns the canvas holding the node with the ID, or nil.
func (f *File) SheetOf(nodeID string) *Document {
	for _, d := range f.Sheets {
		if n, _ := d.Find(nodeID); n != nil {
			return d
		}
	}
	return nil
}

// NextSheetTitle returns "画布 N" for the first N no canvas is titled.
func (f *File) NextSheetTitle() string {
	for i := len(f.Sheets) + 1; ; i++ {
		t := fmt.Sprintf("画布 %d", i)
		if !slices.ContainsFunc(f.Sheets, func(d *Document) bool { return d.Title == t }) {
			return t
		}
	}
}

// AddSheet inserts a new canvas after index (at the end for -1) and
// returns it.
func (f *File) AddSheet(after int) *Document {
	d := New("中心主题")
	d.Title = f.NextSheetTitle()
	if after < 0 || after >= len(f.Sheets) {
		f.Sheets = append(f.Sheets, d)
	} else {
		f.Sheets = slices.Insert(f.Sheets, after+1, d)
	}
	return d
}

// DuplicateSheet inserts a copy of the canvas at index after it, with new
// IDs, and returns it.
func (f *File) DuplicateSheet(index int) *Document {
	d := f.Sheets[index].Clone()
	d.Renew()
	d.Title = f.Sheets[index].Name() + " 副本" // as its tab reads, not 画布 N 副本
	f.Sheets = slices.Insert(f.Sheets, index+1, d)
	return d
}

// Renew gives the canvas, every topic of it and its relations new IDs,
// the relations joining the topics anew: a copy's, as a canvas
// duplicated or a map made from a template (whose relations were lost,
// 0.114.1). With the IDs copied, a floating topic was found on the first
// canvas, and a relation joined nothing here.
func (d *Document) Renew() {
	d.ID = NewID()
	ids := map[string]string{}
	d.Walk(func(n, _ *Node, _ int) bool {
		id := NewID()
		ids[n.ID], n.ID = id, id
		return true
	})
	for i := range d.Relations {
		r := &d.Relations[i]
		r.ID = NewID()
		if to, ok := ids[r.From]; ok {
			r.From = to
		}
		if to, ok := ids[r.To]; ok {
			r.To = to
		}
	}
}

// DeleteSheet removes the canvas at index. The last canvas stays.
func (f *File) DeleteSheet(index int) error {
	if len(f.Sheets) <= 1 {
		return ErrLastSheet
	}
	f.Sheets = slices.Delete(f.Sheets, index, index+1)
	return nil
}

// MoveSheet moves the canvas at index from to index to.
func (f *File) MoveSheet(from, to int) {
	to = min(max(to, 0), len(f.Sheets)-1)
	if from == to {
		return
	}
	d := f.Sheets[from]
	f.Sheets = slices.Delete(f.Sheets, from, from+1)
	f.Sheets = slices.Insert(f.Sheets, to, d)
}

// Clone returns a deep copy of the file.
func (f *File) Clone() *File {
	c := &File{Version: f.Version, Project: f.Project, GitHub: f.GitHub, Sheets: make([]*Document, len(f.Sheets)),
		Measures: slices.Clone(f.Measures), Color: f.Color, Repo: f.Repo, Dated: f.Dated}
	for _, e := range f.Log {
		e.Nodes = slices.Clone(e.Nodes)
		c.Log = append(c.Log, e)
	}
	if f.Baseline != nil {
		b := *f.Baseline
		c.Baseline = &b
	}
	for _, it := range f.Iterations {
		if it.Start != nil {
			s := *it.Start
			it.Start = &s
		}
		if it.End != nil {
			e := *it.End
			it.End = &e
		}
		c.Iterations = append(c.Iterations, it)
	}
	for i, d := range f.Sheets {
		c.Sheets[i] = d.Clone()
	}
	return c
}

// Tasks returns the tasks of every canvas, in order.
func (f *File) Tasks() []TaskNode {
	var out []TaskNode
	for _, d := range f.Sheets {
		for _, t := range d.Tasks() {
			t.Sheet = d
			out = append(out, t)
		}
	}
	return out
}

// AllTags returns every tag used in any canvas, sorted.
func (f *File) AllTags() []string {
	var tags []string
	for _, d := range f.Sheets {
		for _, t := range d.AllTags() {
			if !slices.Contains(tags, t) {
				tags = append(tags, t)
			}
		}
	}
	slices.Sort(tags)
	return tags
}

// Walk calls fn for every node of every canvas.
func (f *File) Walk(fn func(n *Node)) {
	for _, d := range f.Sheets {
		d.Walk(func(n, _ *Node, _ int) bool { fn(n); return true })
	}
}

// A canvas's name is its central topic's while the canvas has the name
// the app gave it ("画布 2", "画布1" as other apps write it): the tabs
// read 临促员, not 画布 1 (the user's). A name given by hand stays.
var givenSheetTitle = regexp.MustCompile(`^画布\s*\d+$`)

// Name is the canvas's name as shown: its title, or, while that is the
// app's own, its central topic's first line.
func (d *Document) Name() string {
	title := strings.TrimSpace(d.Title)
	if title != "" && !givenSheetTitle.MatchString(title) {
		return d.Title
	}
	if d.Root != nil {
		if line, _, _ := strings.Cut(strings.TrimSpace(d.Root.Title), "\n"); strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line)
		}
	}
	return d.Title
}

// SheetRoots are the canvases' central topics as they are, by canvas, to
// tell after a change which of them it renamed (FollowRoots).
func (f *File) SheetRoots() map[string]string {
	out := make(map[string]string, len(f.Sheets))
	for _, d := range f.Sheets {
		if d.Root != nil {
			out[d.ID] = d.Root.Title
		}
	}
	return out
}

// FollowRoots renames, after a change, each canvas named as its central
// topic was (before, of SheetRoots) to what the topic is called now: a
// canvas named after its topic stays so.
func (f *File) FollowRoots(before map[string]string) {
	first := func(s string) string {
		line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
		return strings.TrimSpace(line)
	}
	for _, d := range f.Sheets {
		was, ok := before[d.ID]
		if !ok || d.Root == nil || d.Root.Title == was || first(was) == "" {
			continue
		}
		if strings.TrimSpace(d.Title) != first(was) {
			continue
		}
		if now := first(d.Root.Title); now != "" {
			d.Title = now
		} else {
			// The topic cleared, to be typed anew: the canvas is named as
			// the app names one, which follows its topic (Name), and not
			// what it was called before, which stayed.
			d.Title = f.NextSheetTitle()
		}
	}
}
