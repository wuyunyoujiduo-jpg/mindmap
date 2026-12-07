package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A note is Markdown, edited as it shows: "# " makes a heading, "- " a
// list, **bold** bold, as typed (MyGo's rich text editor, with its
// Markdown shortcuts), and the note kept is the Markdown the editor
// writes.

// noteDoc is the document a place (the panel, the popover) edits a note
// in: of the node, and of the note as it was read or last written, so
// that a note changed elsewhere (undo, the AI) is read again.
type noteDoc struct {
	id, src string
	doc     *richtext.Document
	waiting bool // some of its pictures were still being read when it was made
	// pressed, lastPress and lastCaret make a double click of two presses.
	pressed   bool
	lastPress time.Time
	lastCaret int
	caretPick // what a [[ before the caret offers (richOffers)
}

// tableLine is a Markdown table's divider: the editor has no tables (it
// would keep their rows as text apart by tabs), so a note with one is
// edited as text.
var tableLine = regexp.MustCompile(`(?m)^\s*\|?\s*:?-{3,}:?\s*(\|\s*:?-{3,}:?\s*)+\|?\s*$`)

// richNote tells whether the note edits as rich text.
func richNote(note string) bool { return !tableLine.MatchString(note) }

// noteEditor edits n's note at place, as rich text, or as Markdown text
// where the note has what the editor does not show.
func (a *app) noteEditor(place string, n *model.Node, size float32, placeholder string) ui.Element {
	c := ui.Current()
	if !richNote(n.Note) {
		note := n.Note
		// TODO(mygo 1.0): area no longer takes a context: give the key to the element it makes with .Key
		in := area(&note).Lines(4, 16).Label("备注内容").Placeholder(placeholder)
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if in.Changed() {
			a.mutate("note:"+n.ID, func() { n.Note = note })
		}
		return in
	}
	if a.noteDocs == nil {
		a.noteDocs = map[string]*noteDoc{}
	}
	d := a.noteDocs[place]
	// Made again too once its pictures, read aside, are there.
	if d == nil || d.id != n.ID || d.src != n.Note || d.waiting && len(a.pictureBusy) == 0 {
		text, waiting := a.notePictures(richtext.ParseMarkdown(keepLines(n.Note)))
		d = &noteDoc{id: n.ID, src: n.Note, doc: richtext.NewDocument(text), waiting: waiting}
		d.doc.SetSelection(text.Len(), text.Len()) // typing goes on at the end
		a.noteDocs[place] = d
	}
	// What a [[ begun before the caret offers, in a list under it, as in
	// a clip's words (cliprich.go); one chosen takes the [['s place as a
	// link, said shortly when of this map, so that it moves with it.
	a.richOffers(d.doc, &d.caretPick, false, "")
	take := func(i int) {
		a.later(func() {
			a.takeRich(d.doc, &d.caretPick, i, nil, func(link string) string {
				if p, id, isNode := a.nodeOfLink(link); isNode && p == a.path {
					return nodeScheme + "#" + id
				}
				return link
			}, func() { a.saveNoteDoc(d, n) })
		})
	}
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	ed := richtext.Editor(c.Key(place+"-rich"), d.doc, richtext.EditorOptions{
		Label: "备注内容", Placeholder: placeholder, Font: ui.Font{Size: size},
		// A link of the note goes where the app's links go: to a topic, a
		// map, a clip, as to a page of the web.
		OnLink: func(url string) { a.later(func() { a.openLink(url) }) },
		OnKey:  func(k ui.Key, m ui.Modifiers) bool { return d.key(k, m, take) },
	}).Style(s.Overflow(s.Clip)).Style(s.Height(noteHeight(d.doc.Text(), size)))
	// In the app's look, as area: a pale shade, white with the accent's
	// line and halo while written in.
	th := c.Theme()
	ed.Style(s.Radius(radiusRow + 2)).Transition(easeLook)
	fieldFace(ed, th)
	if ed.Focused() {
		focusHalo(ed.Style(s.Background(cardColor(th))), th)
	}
	// A picture file dropped on the note goes into it.
	for _, f := range ed.DroppedFiles() {
		if isImageFile(f) {
			if data, err := os.ReadFile(f); err == nil {
				a.insertNotePicture(place, n, data, strings.ToLower(filepath.Ext(f)))
			}
		}
	}
	if ed.Changed() {
		a.saveNoteDoc(d, n)
	}
	d.focused = ed.Focused()
	if r, ok := d.doc.CaretRect(); ok && d.focused && d.offerOf != "" {
		a.offerList(place, &d.caretPick, func(list ui.Element) ui.Element {
			return list.AttachTo(ed, s.AnchorTopLeft, s.AnchorTopLeft).Style(s.Left(r.X)).Style(s.Top(r.Y + r.H + 6))
		}, take)
	}
	// A double click on a picture (the caret by it) shows it large.
	// The editor takes the pointer itself (no click comes): a second press
	// soon after the first, by the same place, is the double click.
	if pressed := ed.Pressed(); pressed != d.pressed {
		d.pressed = pressed
		if pressed {
			_, caret := d.doc.Selection()
			now := a.now()
			// Near the first: a double click selects a word, the caret moving.
			if now.Sub(d.lastPress) < 400*time.Millisecond && max(caret-d.lastCaret, d.lastCaret-caret) <= 2 {
				if img := pictureAtCaret(d.doc); img != nil {
					a.notePic, a.lightbox = img, "note:"+n.ID
				}
			}
			d.lastPress, d.lastCaret = now, caret
		}
	}
	return ed
}

// pictureAtCaret is the note's picture selected, or by the caret.
func pictureAtCaret(doc *richtext.Document) *model.Image {
	text := doc.Text()
	anchor, caret := doc.Selection()
	lo, hi := min(anchor, caret), max(anchor, caret)
	for _, i := range []int{lo, lo - 1, hi - 1, hi} {
		if i < 0 || i >= text.Len() {
			continue
		}
		att := text.AttributesAt(i).Attachment
		if att == nil || !strings.HasPrefix(att.URL, assetScheme) {
			continue
		}
		img := &model.Image{File: strings.TrimPrefix(att.URL, assetScheme)}
		b, ok := att.Image.(*ui.Bitmap)
		if !ok || b == nil {
			continue
		}
		img.W, img.H = b.Size()
		return img
	}
	return nil
}

// saveNoteDoc keeps the note the document holds, as Markdown.
func (a *app) saveNoteDoc(d *noteDoc, n *model.Node) {
	md := strings.TrimRight(d.doc.Text().Markdown(), "\n")
	d.src = md
	a.mutate("note:"+n.ID, func() { n.Note = md })
}

// insertNotePicture puts a picture into the note edited at place, at its
// caret, its file into the map's assets.
func (a *app) insertNotePicture(place string, n *model.Node, data []byte, ext string) {
	d := a.noteDocs[place]
	if d == nil || d.id != n.ID {
		return
	}
	name, b, err := a.saveAsset(data, ext)
	if err != nil {
		a.tell(err.Error())
		return
	}
	d.doc.InsertAttachment(notePicture(name, b))
	a.saveNoteDoc(d, n)
}

// notePictureButton inserts into the note edited at place the picture on
// the clipboard, or one picked.
func (a *app) notePictureButton(place string, n *model.Node) {
	// Over an empty note it stood for one note in many: ⌘V and a dropped
	// file put a picture in as well; it shows once there are words (0.114.1).
	if !richNote(n.Note) || strings.TrimSpace(n.Note) == "" {
		return
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … }) (left as it is: the if has an init, an else, or leaves the function)
	if ghostButton("插入图片", "插入剪贴板里的图片；没有就选择图片文件。也可以把图片文件拖进备注").Clicked() {
		if data := a.plat.ClipboardImage(); len(data) > 0 {
			a.insertNotePicture(place, n, data, ".png")
			return
		}
		id := n.ID
		a.plat.PickImage(func(path string) {
			node := a.file.Node(id)
			if path == "" || node == nil {
				return
			}
			if data, err := os.ReadFile(path); err == nil {
				a.insertNotePicture(place, node, data, strings.ToLower(filepath.Ext(path)))
			}
		})
	}
}

// A note's picture is written as Markdown's image, of the file in the
// map's assets folder: ![图片](asset:<file>).
const assetScheme = "asset:"

// notePictureMark is a note's picture in its Markdown.
var notePictureMark = regexp.MustCompile(`!\[[^\]]*\]\(` + assetScheme + `[^)]*\)`)

// notePictureWidth is how wide a note shows a picture at most.
const notePictureWidth = 320

func notePicture(name string, b *ui.Bitmap) *richtext.Attachment {
	w, h := b.Size()
	k := min(1, float32(notePictureWidth)/float32(w))
	return &richtext.Attachment{Image: b, Name: "图片", URL: assetScheme + name, Width: float32(w) * k, Height: float32(h) * k}
}

// notePictures gives the pictures of a note read from Markdown their
// images, from the map's assets.
func (a *app) notePictures(text richtext.Text) (out richtext.Text, waiting bool) {
	for _, run := range text.Runs(0, text.Len()) {
		att := run.Attributes.Attachment
		if att == nil || !strings.HasPrefix(att.URL, assetScheme) {
			continue
		}
		// Small and read aside, as the canvas's (filePicture): a note shows
		// a picture no wider than notePictureWidth.
		b, loading := a.filePicture(a.imagePath(&model.Image{File: strings.TrimPrefix(att.URL, assetScheme)}), true)
		if b != nil {
			*att = *notePicture(strings.TrimPrefix(att.URL, assetScheme), b)
		}
		waiting = waiting || loading
	}
	return text, waiting
}

// blockStart is a line Markdown starts a block of its own with.
var blockStart = regexp.MustCompile(`^\s*([-*+]\s|\d+[.)]\s|#{1,6}\s|>|` + "```" + `|\|)`)

// keepLines keeps a note's lines apart, as written in plain text: in
// Markdown, lines of text one after another are a paragraph, joined.
func keepLines(note string) string {
	lines := strings.Split(note, "\n")
	var b strings.Builder
	fenced := false
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fenced = !fenced
		}
		b.WriteString(l)
		if i == len(lines)-1 {
			break
		}
		b.WriteByte('\n')
		next := lines[i+1]
		if !fenced && strings.TrimSpace(l) != "" && strings.TrimSpace(next) != "" &&
			!blockStart.MatchString(l) && !blockStart.MatchString(next) {
			b.WriteByte('\n') // a paragraph of its own
		}
	}
	return b.String()
}

// noteHeight is about as high as the note shows, to show it whole up to a
// screenful (beyond, it scrolls): a line a paragraph, wrapped ones too, and
// its pictures.
func noteHeight(text richtext.Text, size float32) float32 {
	h := size * 1.6 // the padding
	for _, p := range text.Paragraphs() {
		lines := 1
		for _, r := range p.Runs {
			lines += len([]rune(r.Text)) / 28
			if att := r.Attributes.Attachment; att != nil && att.Height > 0 {
				h += att.Height
			}
		}
		h += float32(lines) * size * 1.7
	}
	return min(max(h, 96), 520)
}
