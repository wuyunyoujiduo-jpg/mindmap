// Package model holds a mind map's data: a tree of nodes, each with a
// note, tags and an optional task. It knows nothing about the UI.
package model

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/jsonkeep"
	"maps"
	"slices"
	"strings"
	"time"
)

// FormatVersion is written into every saved file. Version 1 held one map
// (a root); version 2 holds several canvases (sheets).
const FormatVersion = 2

// Status is where a task stands.
type Status string

const (
	StatusIdea  Status = "idea"  // 想法
	StatusTodo  Status = "todo"  // 待做
	StatusDoing Status = "doing" // 进行中
	StatusDone  Status = "done"  // 完成
)

// Statuses lists the statuses in workflow order.
var Statuses = []Status{StatusIdea, StatusTodo, StatusDoing, StatusDone}

// Label is the status's name in the UI.
func (s Status) Label() string {
	switch s {
	case StatusIdea:
		return "想法"
	case StatusTodo:
		return "待做"
	case StatusDoing:
		return "进行中"
	case StatusDone:
		return "完成"
	}
	return string(s)
}

// Priority orders tasks; 0 is unset.
type Priority int

const (
	PriorityNone Priority = iota
	PriorityLow
	PriorityMedium
	PriorityHigh
)

// Priorities lists the priorities from none to high.
var Priorities = []Priority{PriorityNone, PriorityLow, PriorityMedium, PriorityHigh}

// Label is the priority's name in the UI.
func (p Priority) Label() string {
	switch p {
	case PriorityLow:
		return "低"
	case PriorityMedium:
		return "中"
	case PriorityHigh:
		return "高"
	}
	return "无"
}

// Task makes a node something to do.
type Task struct {
	Status   Status     `json:"status"`
	Priority Priority   `json:"priority,omitempty"`
	Start    *time.Time `json:"start,omitempty"`
	Due      *time.Time `json:"due,omitempty"`
	// Estimate (hours of work), After (the tasks to finish before this one)
	// and Iteration (File.Iterations) were the planning the app showed
	// before 0.56: kept as written, and shown nowhere.
	Estimate  float64  `json:"estimate,omitempty"`
	After     []string `json:"after,omitempty"`
	Iteration string   `json:"iteration,omitempty"`
	// DoneAt is when it was marked done; for a task that repeats, when it
	// was last done.
	DoneAt *time.Time `json:"doneAt,omitempty"`
	// Repeat, if set, has the task come again once done; Times is how
	// many times it was done.
	Repeat *Repeat `json:"repeat,omitempty"`
	Times  int     `json:"times,omitempty"`
	// Remind, if set, is the time of its day to be reminded of it at, as
	// 15:04.
	Remind string `json:"remind,omitempty"`
	// Time and EndTime, if set, are when in its day it is done, as 15:04:
	// from Time, to EndTime when that is set too. A task with neither is
	// of the whole day.
	Time    string `json:"time,omitempty"`
	EndTime string `json:"endTime,omitempty"`

	extra jsonkeep.Extra
}

// Span says when in its day the task is: 9:00–10:30, 9:00, or nothing.
func (t *Task) Span() string {
	if t == nil || t.Time == "" {
		return ""
	}
	s := strings.TrimPrefix(t.Time, "0")
	if t.EndTime != "" {
		s += "–" + strings.TrimPrefix(t.EndTime, "0")
	}
	return s
}

// SetStatus changes the status, noting when the task was done. A task
// that repeats, done, is to do again on its next day; when it was last
// done stays said (DoneAt) as its state changes, until it is done again.
// One done for its last time and to do after all was done once less: left
// counted, the next tick made it one more than its count.
func (t *Task) SetStatus(s Status, now time.Time) {
	if s == StatusDone && t.Repeat != nil && t.Status != StatusDone {
		next := t.Repeat.Next(t.Due, now)
		if t.Repeat.Ended(next, t.Times+1) { // its last time: done
			t.Times++
			t.DoneAt, t.Status = &now, StatusDone
			return
		}
		t.Due, t.Start, t.DoneAt = &next, nil, &now
		t.Times++
		if t.Status == StatusDone || t.Status == StatusDoing {
			t.Status = StatusTodo
		}
		return
	}
	switch {
	case s == StatusDone && t.Status != StatusDone:
		t.DoneAt = &now
	case s != StatusDone && t.Status == StatusDone:
		t.DoneAt = nil
		if t.Repeat != nil && t.Times > 0 {
			t.Times--
		}
	case s != StatusDone && t.Repeat == nil:
		t.DoneAt = nil
	}
	t.Status = s
}

// DayIn is the calendar day a time was written on, as that day in loc. A
// task's day is kept as the midnight it began with where it was written,
// which elsewhere is an hour of the day before or after: compared as an
// instant, a task due today read as late on a computer to the west. It is
// a day of the calendar, the same day wherever it is read.
func DayIn(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// Overdue reports whether the task is unfinished past its day, by the
// calendar's days where now is: its due day, else the day it starts, as
// 今天 counts what is late (one count everywhere: a task with a start
// alone was late on 今天 and not on its map, 0.114.1).
func (t *Task) Overdue(now time.Time) bool {
	if t == nil || t.Status == StatusDone {
		return false
	}
	d := t.Due
	if d == nil {
		d = t.Start
	}
	if d == nil {
		return false
	}
	return DayIn(*d, now.Location()).Before(dayOf(now))
}

// Counted tells whether the task counts among the tasks, done or to do:
// an idea with no day is a thought kept, not yet a thing to do (as 今天
// counts them, countsAsTask), whatever view counts.
func (t *Task) Counted() bool {
	return t != nil && (t.Status == StatusDone || t.Status != StatusIdea || t.Due != nil || t.Start != nil)
}

// Node is one topic of the map.
type Node struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Note      string     `json:"note,omitempty"`
	Tags      []string   `json:"tags,omitempty"`
	Markers   []string   `json:"markers,omitempty"` // as "flag:red", one of each group
	Task      *Task      `json:"task,omitempty"`
	Collapsed bool       `json:"collapsed,omitempty"`
	Style     *NodeStyle `json:"style,omitempty"`
	Image     *Image     `json:"image,omitempty"`
	// Links are what the node refers to: web addresses, files of the
	// project's code ("path" or "path:line", relative to the map's
	// project folder or absolute), or other nodes ("mindmap:map#id").
	Links []string `json:"links,omitempty"`
	// Files are attached files, copied into the map's assets folder.
	Files []Attachment `json:"files,omitempty"`
	// Summary draws a brace beside the node's children, with a label;
	// Boundary a frame around the node and all below it.
	Summary  *Mark `json:"summary,omitempty"`
	Boundary *Mark `json:"boundary,omitempty"`
	// Values were the node's own measures (File.Measures), by name: kept
	// as written, and shown nowhere.
	Values map[string]float64 `json:"values,omitempty"`
	// Pos is where a floating topic is (Document.Floating).
	Pos *Point `json:"pos,omitempty"`
	// Changed is when what the topic says last changed: its title, note,
	// task, tags or links (Prints). A topic that says none, of before the
	// app kept it, takes its file's (File.Dated, File.ChangedAt).
	Changed  time.Time `json:"changed,omitzero"`
	Children []*Node   `json:"children,omitempty"`

	extra jsonkeep.Extra // what the file held that this version knows not (keep.go)
}

// Image is a picture shown in a node. Its file is in the map's assets
// folder (AssetsDir), so the map's JSON stays small and diffs well.
type Image struct {
	File string `json:"file"` // the file's name in the assets folder
	W    int    `json:"w"`    // its size in pixels
	H    int    `json:"h"`
}

// NodeStyle overrides how one node looks. What it leaves zero follows the
// canvas's style.
type NodeStyle struct {
	Shape       Shape   `json:"shape,omitempty"`
	Fill        string  `json:"fill,omitempty"`   // #rrggbb
	Border      string  `json:"border,omitempty"` // #rrggbb
	BorderWidth float32 `json:"borderWidth,omitempty"`
	Width       float32 `json:"width,omitempty"` // of the title, which wraps at it; 0 fits the text
	FontSize    float32 `json:"fontSize,omitempty"`
	Color       string  `json:"color,omitempty"` // of the text, #rrggbb
	Bold        bool    `json:"bold,omitempty"`
	Italic      bool    `json:"italic,omitempty"`
	Strike      bool    `json:"strike,omitempty"`
	Underline   bool    `json:"underline,omitempty"`
	Align       string  `json:"align,omitempty"` // "left", "center" or "right"; "" is left
}

// Shape is the outline of a node.
type Shape string

const (
	ShapeAuto      Shape = ""          // the canvas's: rounded
	ShapeRect      Shape = "rect"      // square corners
	ShapeRounded   Shape = "rounded"   // rounded corners
	ShapePill      Shape = "pill"      // round ends
	ShapeUnderline Shape = "underline" // no box, a line under the text
	ShapeNone      Shape = "none"      // the text alone
)

// Shapes lists the shapes in the order the app offers them.
var Shapes = []Shape{ShapeAuto, ShapeRect, ShapeRounded, ShapePill, ShapeUnderline, ShapeNone}

// Label is the shape's name in the UI.
func (s Shape) Label() string {
	switch s {
	case ShapeRect:
		return "矩形"
	case ShapeRounded:
		return "圆角"
	case ShapePill:
		return "胶囊"
	case ShapeUnderline:
		return "下划线"
	case ShapeNone:
		return "无边框"
	}
	return "自动"
}

// Document is one canvas of a file: a tree of nodes under its root.
type Document struct {
	ID        string      `json:"id"`
	Title     string      `json:"title"`
	Structure Structure   `json:"structure,omitempty"`
	Style     CanvasStyle `json:"style,omitzero"`
	Present   Present     `json:"present,omitzero"`
	Root      *Node       `json:"root"`
	// Floating are topics outside the tree, placed where the user put
	// them (Node.Pos), each with its own children.
	Floating []*Node `json:"floating,omitempty"`
	// Relations are lines between any two nodes, with a label.
	Relations []Relation `json:"relations,omitempty"`

	extra jsonkeep.Extra
}

// Relation is a line from one node to another, across the tree.
type Relation struct {
	ID    string `json:"id"`
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
	// Bend moves the curve's middle this far from the middle between the
	// nodes, in map units; nil bows it by default.
	Bend *Point `json:"bend,omitempty"`
}

// Attachment is a file attached to a node: its copy in the assets folder,
// and its name as it was.
type Attachment struct {
	File string `json:"file"`
	Name string `json:"name"`
}

// Point is a place on a canvas, from the top left of the root's box.
type Point struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

// Mark is a summary or a boundary of a node's branch, with its label.
type Mark struct {
	Label string `json:"label,omitempty"`
	// Topic is a summary's own topic, as XMind's: a node beyond the brace,
	// edited, styled and given children as any other. Summaries saved
	// before it had their Label only, which Parse makes their topic.
	Topic *Node `json:"topic,omitempty"`
}

// IsFloating reports whether the node is one of the floating topics.
func (d *Document) IsFloating(id string) bool {
	return slices.ContainsFunc(d.Floating, func(n *Node) bool { return n.ID == id })
}

// Present is how a canvas shows as slides.
type Present struct {
	Theme  string `json:"theme,omitempty"`  // "" (dark), "light" or "color"
	Aspect string `json:"aspect,omitempty"` // "" (fills the screen), "16:9" or "4:3"
	Layout string `json:"layout,omitempty"` // of list slides: "" (list) or "cards"
	// Reveal shows a list slide's items one at a time.
	Reveal bool `json:"reveal,omitempty"`
}

// CanvasStyle is how a canvas looks: its color scheme, font and lines.
// The zero value is the default look.
type CanvasStyle struct {
	Scheme string `json:"scheme,omitempty"` // a color scheme's ID; "" is the default
	Font   string `json:"font,omitempty"`   // a font family; "" is the system's
	Line   string `json:"line,omitempty"`   // the branches' width: "thin", "" (normal), "thick" or "bolder"
	// SingleColor draws every branch in Color instead of a color of the
	// scheme for each (rainbow branches).
	SingleColor bool   `json:"singleColor,omitempty"`
	Color       string `json:"color,omitempty"` // #rrggbb
}

// Structure is how a canvas lays out its map.
type Structure string

const (
	// StructureMindMap puts the root in the middle and its branches on
	// both sides, joined by curves. It is the default, "".
	StructureMindMap Structure = ""
	// StructureLogic grows the map to the right, each node's children
	// joined to it by a trunk of straight lines.
	StructureLogic Structure = "logic"
	// StructureBracket grows the map to the right, each node's children
	// held by a curly bracket.
	StructureBracket Structure = "bracket"
	// StructureOrg grows the map down, as an org chart.
	StructureOrg Structure = "org"
	// StructureTimeline puts the main branches along a line, above and
	// below it by turns.
	StructureTimeline Structure = "timeline"
	// StructureFishbone runs the main branches as bones from a spine
	// back from the root, the head, as a cause-and-effect diagram.
	StructureFishbone Structure = "fishbone"
)

// Structures lists the structures in the order the app offers them.
var Structures = []Structure{StructureMindMap, StructureLogic, StructureBracket, StructureOrg, StructureTimeline, StructureFishbone}

// Label is the structure's name in the UI.
func (s Structure) Label() string {
	switch s {
	case StructureLogic:
		return "逻辑图"
	case StructureBracket:
		return "括号图"
	case StructureOrg:
		return "组织结构图"
	case StructureTimeline:
		return "时间轴"
	case StructureFishbone:
		return "鱼骨图"
	}
	return "思维导图"
}

// NewID returns a new random node ID.
func NewID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// NewNode returns a node with a new ID.
func NewNode(title string) *Node {
	return &Node{ID: NewID(), Title: title}
}

// New returns a canvas whose root has the given title.
func New(title string) *Document {
	return &Document{ID: NewID(), Root: NewNode(title)}
}

// Walk calls fn for every node depth first, parents before children, with
// the node's parent (nil for the root) and depth. It stops early when fn
// returns false.
func (d *Document) Walk(fn func(n, parent *Node, depth int) bool) {
	var walk func(n, parent *Node, depth int) bool
	walk = func(n, parent *Node, depth int) bool {
		if !fn(n, parent, depth) {
			return false
		}
		for _, c := range n.Children {
			if !walk(c, n, depth+1) {
				return false
			}
		}
		if t := n.SummaryTopic(); t != nil && !walk(t, n, depth+1) {
			return false
		}
		return true
	}
	if d.Root != nil && !walk(d.Root, nil, 0) {
		return
	}
	for _, f := range d.Floating {
		if !walk(f, nil, 0) {
			return
		}
	}
}

// Find returns the node with the ID and its parent, or nil.
func (d *Document) Find(id string) (node, parent *Node) {
	d.Walk(func(n, p *Node, _ int) bool {
		if n.ID == id {
			node, parent = n, p
			return false
		}
		return true
	})
	return node, parent
}

// Path returns the nodes from the root down to the node with the ID, or
// nil when there is none.
func (d *Document) Path(id string) []*Node {
	var path []*Node
	var walk func(n *Node) bool
	walk = func(n *Node) bool {
		path = append(path, n)
		if n.ID == id {
			return true
		}
		for _, c := range n.Children {
			if walk(c) {
				return true
			}
		}
		if t := n.SummaryTopic(); t != nil && walk(t) {
			return true
		}
		path = path[:len(path)-1]
		return false
	}
	found := d.Root != nil && walk(d.Root)
	for _, f := range d.Floating {
		if found {
			break
		}
		path = path[:0]
		found = walk(f)
	}
	if !found {
		return nil
	}
	return path
}

// Contains reports whether the node with the ID is n or below it.
func (n *Node) Contains(id string) bool {
	if n.ID == id {
		return true
	}
	for _, c := range n.Children {
		if c.Contains(id) {
			return true
		}
	}
	if t := n.SummaryTopic(); t != nil {
		return t.Contains(id)
	}
	return false
}

// HasTag reports whether the node carries the tag.
func (n *Node) HasTag(tag string) bool {
	return slices.Contains(n.Tags, tag)
}

// AllTags returns every tag in use, sorted.
func (d *Document) AllTags() []string {
	seen := map[string]bool{}
	var tags []string
	d.Walk(func(n, _ *Node, _ int) bool {
		for _, t := range n.Tags {
			if !seen[t] {
				seen[t] = true
				tags = append(tags, t)
			}
		}
		return true
	})
	slices.Sort(tags)
	return tags
}

// Matches reports whether the node's title, note or tags contain the
// query, ignoring case.
func (n *Node) Matches(query string) bool {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(n.Title), q) || strings.Contains(strings.ToLower(n.Note), q) {
		return true
	}
	for _, t := range n.Tags {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	return false
}

// Clone returns a deep copy of the canvas.
func (d *Document) Clone() *Document {
	c := &Document{ID: d.ID, Title: d.Title, Structure: d.Structure, Style: d.Style, Present: d.Present, Root: d.Root.clone(),
		Relations: slices.Clone(d.Relations)}
	for _, f := range d.Floating {
		c.Floating = append(c.Floating, f.clone())
	}
	return c
}

// renew gives the node and everything below it new IDs.
func (n *Node) renew() {
	n.ID = NewID()
	for _, c := range n.Children {
		c.renew()
	}
	if t := n.SummaryTopic(); t != nil {
		t.renew()
	}
}

func (n *Node) clone() *Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Tags = slices.Clone(n.Tags)
	c.Markers = slices.Clone(n.Markers)
	c.Links = slices.Clone(n.Links)
	c.Files = slices.Clone(n.Files)
	c.Values = maps.Clone(n.Values)
	if n.Summary != nil {
		m := *n.Summary
		m.Topic = n.Summary.Topic.clone()
		c.Summary = &m
	}
	if n.Boundary != nil {
		m := *n.Boundary
		c.Boundary = &m
	}
	if n.Pos != nil {
		p := *n.Pos
		c.Pos = &p
	}
	if n.Style != nil {
		st := *n.Style
		c.Style = &st
	}
	if n.Image != nil {
		img := *n.Image
		c.Image = &img
	}
	if n.Task != nil {
		t := *n.Task
		if n.Task.Start != nil {
			s := *n.Task.Start
			t.Start = &s
		}
		if n.Task.Due != nil {
			due := *n.Task.Due
			t.Due = &due
		}
		if n.Task.DoneAt != nil {
			at := *n.Task.DoneAt
			t.DoneAt = &at
		}
		t.After = slices.Clone(n.Task.After)
		t.Repeat = n.Task.Repeat.Clone()
		c.Task = &t
	}
	c.Children = make([]*Node, len(n.Children))
	for i, ch := range n.Children {
		c.Children[i] = ch.clone()
	}
	if len(c.Children) == 0 {
		c.Children = nil
	}
	return &c
}
