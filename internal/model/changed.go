package model

import (
	"hash/maphash"
	"time"
)

// When a topic last changed (Node.Changed) is kept by what it says, not
// by who changed it: a print of its title, note, task, tags and links is
// taken before a change and compared after it, once a step of the
// history, so that no edit has to say which topics it touched, and none
// can forget to.

var printSeed = maphash.MakeSeed()

// print is the topic's title, note, task, tags and links as one number.
// Where it stands, how it looks and whether it is folded are not of it.
func (n *Node) print() uint64 { return n.printOf(true) }

// printOf is print, the note's words in it, or whether it has one.
func (n *Node) printOf(noteWords bool) uint64 {
	var h maphash.Hash
	h.SetSeed(printSeed)
	word := func(s string) {
		h.WriteString(s)
		h.WriteByte(0)
	}
	day := func(t *time.Time) {
		if t == nil {
			h.WriteByte(1)
			return
		}
		var b [8]byte
		u := uint64(t.Unix())
		for i := range b {
			b[i] = byte(u >> (8 * i))
		}
		h.Write(b[:])
	}
	word(n.Title)
	if noteWords {
		word(n.Note)
	} else if n.Note != "" {
		word("\x00note")
	}
	for _, t := range n.Tags {
		word(t)
	}
	h.WriteByte(2)
	for _, l := range n.Links {
		word(l)
	}
	if t := n.Task; t != nil {
		word(string(t.Status))
		h.WriteByte(byte(t.Priority))
		day(t.Start)
		day(t.Due)
		word(t.Remind)
		word(t.Time)
		word(t.EndTime)
		if r := t.Repeat; r != nil {
			word(r.Label())
		}
	}
	return h.Sum64()
}

// Prints are the prints of a file's topics, by their IDs.
type Prints map[string]uint64

// PrintsOf takes the prints of every topic of the file.
func PrintsOf(f *File) Prints {
	p := Prints{}
	if f != nil {
		f.Walk(func(n *Node) { p[n.ID] = n.print() })
	}
	return p
}

// Stamp says of every topic of the file that says otherwise than its
// print that it changed now, and of every topic the prints have not that
// says no time of its own (a topic made; one pasted or moved in keeps
// its own). The prints are then the file's. It returns the topics said so.
func (p Prints) Stamp(f *File, now time.Time) []*Node {
	now = now.Truncate(time.Second)
	var out []*Node
	f.Walk(func(n *Node) {
		was, ok := p[n.ID]
		is := n.print()
		if ok && was == is || !ok && !n.Changed.IsZero() {
			p[n.ID] = is
			return
		}
		p[n.ID] = is
		n.Changed = now
		out = append(out, n)
	})
	return out
}

// StampChanges says of the topics of after that say otherwise than in
// before, and of those made, that they changed now: for what changes a
// file whole, as an agent does.
func StampChanges(before, after *File, now time.Time) {
	PrintsOf(before).Stamp(after, now)
}

// ChangedAt is when the topic last changed: its own time, or, saying
// none, the file's.
func (f *File) ChangedAt(n *Node) time.Time {
	if !n.Changed.IsZero() {
		return n.Changed
	}
	return f.Dated
}

// Look is all that shows of the topic on its own, as one number: what
// it says (print), its markers, style, picture, files, whether it is
// folded and how many topics are under it. A view of it made anew only
// as its look changes (the canvas's topics, MyGo 1.0's For) follows it
// without each edit saying what it touched.
func (n *Node) Look() uint64 { return n.look(true) }

// LookNoteAside is Look but for the note's words, of which only whether
// there are any: a topic's look while its note is written in by it, in an
// editor that shows its words itself.
func (n *Node) LookNoteAside() uint64 { return n.look(false) }

func (n *Node) look(noteWords bool) uint64 {
	var h maphash.Hash
	h.SetSeed(printSeed)
	p := n.printOf(noteWords)
	var b [8]byte
	for i := range b {
		b[i] = byte(p >> (8 * i))
	}
	h.Write(b[:])
	for _, m := range n.Markers {
		h.WriteString(m)
		h.WriteByte(0)
	}
	h.WriteByte(1)
	if s := n.Style; s != nil {
		maphash.WriteComparable(&h, *s)
	}
	h.WriteByte(2)
	if im := n.Image; im != nil {
		maphash.WriteComparable(&h, *im)
	}
	h.WriteByte(3)
	for _, f := range n.Files {
		maphash.WriteComparable(&h, f)
	}
	h.WriteByte(4)
	for _, m := range []*Mark{n.Summary, n.Boundary} {
		if m == nil {
			h.WriteByte(5)
			continue
		}
		h.WriteString(m.Label)
		h.WriteByte(0)
	}
	maphash.WriteComparable(&h, struct {
		folded   bool
		children int
		pos      Point
		floating bool
	}{n.Collapsed, len(n.Children), ptrPoint(n.Pos), n.Pos != nil})
	return h.Sum64()
}

func ptrPoint(p *Point) Point {
	if p == nil {
		return Point{}
	}
	return *p
}

// Look is what shows of the file beyond its topics, as one number: its
// color and project, and of each canvas its name, structure, style, its
// central topic's title, how many floating topics and lines it has. The
// parts showing the map but not its topics (its head, its canvases'
// tabs) follow it by it.
func (f *File) Look() uint64 {
	var h maphash.Hash
	h.SetSeed(printSeed)
	maphash.WriteComparable(&h, [3]string{f.Color, f.Project, f.Repo})
	for _, d := range f.Sheets {
		maphash.WriteComparable(&h, struct {
			id, title string
			structure Structure
			style     CanvasStyle
			present   Present
			floating  int
			relations int
		}{d.ID, d.Title, d.Structure, d.Style, d.Present, len(d.Floating), len(d.Relations)})
		if d.Root != nil {
			h.WriteString(d.Root.Title)
		}
		h.WriteByte(0)
	}
	return h.Sum64()
}
