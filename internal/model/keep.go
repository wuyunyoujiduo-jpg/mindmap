package model

import (
	"encoding/json"
	"strings"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/jsonkeep"
)

// What a map's file holds that this version knows not, a field a newer
// version wrote, is kept on the topic, the task, the canvas or the file
// it was in and written back as it was (jsonkeep): an older app on the
// other computer saved the map without it, and it was gone on both.
//
// Only the file has methods of its own: the file is read as before, and
// then its bytes walked once beside what was read, a topic by its
// place. A method on each topic had each level read again, nine times
// slower on a map of 5000 topics.

type fileJSON File

var (
	fileKeys = jsonkeep.Keys[fileJSON]()
	docKeys  = jsonkeep.Keys[Document]()
	nodeKeys = jsonkeep.Keys[Node]()
	taskKeys = jsonkeep.Keys[Task]()
	markKeys = jsonkeep.Keys[Mark]()
)

func (f *File) UnmarshalJSON(b []byte) error {
	if err := json.Unmarshal(b, (*fileJSON)(f)); err != nil {
		return err
	}
	f.readExtra(b)
	return nil
}

// parse reads a file's bytes as UnmarshalJSON does, without the pass
// over all of them that a method of its own costs (Parse).
func (f *File) parse(b []byte) error {
	if err := json.Unmarshal(b, (*fileJSON)(f)); err != nil {
		return err
	}
	f.readExtra(b)
	return nil
}

func (f *File) readExtra(b []byte) {
	f.extra = nil
	jsonkeep.Fields(b, 0, func(key []byte, start int) int {
		switch {
		case is(key, "sheets"):
			return jsonkeep.Items(b, start, func(n, at int) int {
				if n < len(f.Sheets) && f.Sheets[n] != nil {
					return f.Sheets[n].readExtra(b, at)
				}
				return 0
			})
		case !jsonkeep.Known(fileKeys, key):
			end := jsonkeep.Skip(b, start)
			f.extra = f.extra.With(string(key), b[start:end])
			return end
		}
		return 0
	})
}

func is(key []byte, name string) bool {
	return string(key) == name || strings.EqualFold(string(key), name)
}

// unknownAt keeps in *extra the value at b[start] if key is none of keys,
// and gives back where it ends; 0 for a key known, to be skipped.
func unknownAt(extra *jsonkeep.Extra, keys map[string]bool, key []byte, b []byte, start int) int {
	if jsonkeep.Known(keys, key) {
		return 0
	}
	end := jsonkeep.Skip(b, start)
	*extra = extra.With(string(key), b[start:end])
	return end
}

// nodesAt reads the extra of the topics of the array at b[at], and gives
// back where it ends.
func nodesAt(nodes []*Node, b []byte, at int) int {
	return jsonkeep.Items(b, at, func(n, at int) int {
		if n < len(nodes) && nodes[n] != nil {
			return nodes[n].readExtra(b, at)
		}
		return 0
	})
}

func (d *Document) readExtra(b []byte, at int) int {
	d.extra = nil
	return jsonkeep.Fields(b, at, func(key []byte, start int) int {
		switch {
		case is(key, "root"):
			if d.Root != nil {
				return d.Root.readExtra(b, start)
			}
		case is(key, "floating"):
			return nodesAt(d.Floating, b, start)
		default:
			return unknownAt(&d.extra, docKeys, key, b, start)
		}
		return 0
	})
}

func (n *Node) readExtra(b []byte, at int) int {
	n.extra = nil
	return jsonkeep.Fields(b, at, func(key []byte, start int) int {
		switch {
		case is(key, "children"):
			return nodesAt(n.Children, b, start)
		case is(key, "task"):
			if t := n.Task; t != nil {
				t.extra = nil
				return jsonkeep.Fields(b, start, func(key []byte, s int) int {
					return unknownAt(&t.extra, taskKeys, key, b, s)
				})
			}
		case is(key, "summary"):
			if n.Summary != nil && n.Summary.Topic != nil {
				return jsonkeep.Fields(b, start, func(key []byte, s int) int {
					if is(key, "topic") {
						return n.Summary.Topic.readExtra(b, s)
					}
					return 0
				})
			}
		default:
			return unknownAt(&n.extra, nodeKeys, key, b, start)
		}
		return 0
	})
}

func (f File) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(fileJSON(f))
	if err != nil || !f.hasExtra() {
		return b, err
	}
	w := &keepWriter{b: b}
	end := jsonkeep.Fields(b, 0, func(key []byte, start int) int {
		if string(key) == "sheets" {
			return jsonkeep.Items(b, start, func(n, at int) int {
				if n < len(f.Sheets) {
					return w.doc(f.Sheets[n], at)
				}
				return 0
			})
		}
		return 0
	})
	w.put(end-1, f.extra, fileKeys)
	return append(w.out, b[w.last:]...), nil
}

// keepWriter puts back what each object kept, as the bytes written of
// the file are walked, a topic by its place.
type keepWriter struct {
	b, out []byte
	last   int // what of b is in out
}

// put writes extra before the closing brace at b[end].
func (w *keepWriter) put(end int, extra jsonkeep.Extra, keys map[string]bool) {
	if len(extra) == 0 || end < 1 || w.b[end] != '}' {
		return
	}
	w.out = append(w.out, w.b[w.last:end]...)
	w.out = jsonkeep.Append(w.out, extra, keys, w.b[end-1] == '{')
	w.last = end
}

func (w *keepWriter) doc(d *Document, at int) int {
	if d == nil {
		return 0
	}
	end := jsonkeep.Fields(w.b, at, func(key []byte, start int) int {
		switch string(key) {
		case "root":
			return w.node(d.Root, start)
		case "floating":
			return w.nodes(d.Floating, start)
		}
		return 0
	})
	w.put(end-1, d.extra, docKeys)
	return end
}

func (w *keepWriter) nodes(nodes []*Node, at int) int {
	return jsonkeep.Items(w.b, at, func(n, at int) int {
		if n < len(nodes) {
			return w.node(nodes[n], at)
		}
		return 0
	})
}

func (w *keepWriter) node(n *Node, at int) int {
	if n == nil {
		return 0
	}
	end := jsonkeep.Fields(w.b, at, func(key []byte, start int) int {
		switch string(key) {
		case "children":
			return w.nodes(n.Children, start)
		case "task":
			if n.Task != nil {
				end := jsonkeep.Fields(w.b, start, func([]byte, int) int { return 0 })
				w.put(end-1, n.Task.extra, taskKeys)
				return end
			}
		case "summary":
			if n.Summary != nil && n.Summary.Topic != nil {
				return jsonkeep.Fields(w.b, start, func(key []byte, s int) int {
					if string(key) == "topic" {
						return w.node(n.Summary.Topic, s)
					}
					return 0
				})
			}
		}
		return 0
	})
	w.put(end-1, n.extra, nodeKeys)
	return end
}

// hasExtra tells whether anything of the file kept what this version
// knows not.
func (f *File) hasExtra() bool {
	if len(f.extra) > 0 {
		return true
	}
	var has func(n *Node) bool
	has = func(n *Node) bool {
		if n == nil {
			return false
		}
		if len(n.extra) > 0 || n.Task != nil && len(n.Task.extra) > 0 ||
			n.Summary != nil && has(n.Summary.Topic) {
			return true
		}
		for _, c := range n.Children {
			if has(c) {
				return true
			}
		}
		return false
	}
	for _, d := range f.Sheets {
		if d == nil {
			continue
		}
		if len(d.extra) > 0 || has(d.Root) {
			return true
		}
		for _, n := range d.Floating {
			if has(n) {
				return true
			}
		}
	}
	return false
}
