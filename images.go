package main

import (
	"bytes"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A node can show a picture: pasted, dropped from Finder or picked in a
// dialog. Its file goes into the map's assets folder; the node shows it
// small above its title, and a click shows it large.

// Sizes of a node's picture at zoom 1: it fits in thumbMaxW×thumbMaxH.
const (
	thumbMaxW = 220
	thumbMaxH = 160
	thumbGap  = 6
)

// isImageFile tells whether a file is a picture a node takes: those 收集
// takes for pictures.
func isImageFile(path string) bool { return library.IsImage(path) }

// thumbSize is the size a picture shows at in its node, at zoom 1.
func thumbSize(img *model.Image) (float32, float32) {
	if img == nil || img.W <= 0 || img.H <= 0 {
		return 0, 0
	}
	w, h := float32(img.W), float32(img.H)
	k := min(thumbMaxW/w, thumbMaxH/h, 1)
	return max(w*k, 24), max(h*k, 24)
}

// imagePath is where the file of a node's picture is.
func (a *app) imagePath(img *model.Image) string {
	return filepath.Join(model.AssetsDir(a.path), img.File)
}

// attachImage gives a node a picture of data, whose extension is ext,
// writing it into the map's assets folder.
func (a *app) attachImage(n *model.Node, data []byte, ext string) error {
	if n == nil || a.path == "" {
		return errors.New("没有选中的主题")
	}
	name, b, err := a.saveAsset(data, ext)
	if err != nil {
		return err
	}
	w, h := b.Size()
	a.mutate("", func() { n.Image = &model.Image{File: name, W: w, H: h} })
	a.reveal = n.ID == a.selected // the node grew: keep it in view
	return nil
}

// saveAsset keeps a picture in the map's assets folder, returning its
// file's name there and the picture.
func (a *app) saveAsset(data []byte, ext string) (string, *ui.Bitmap, error) {
	if a.path == "" {
		return "", nil, errors.New("导图还没有保存")
	}
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		return "", nil, errors.New("无法识别的图片格式")
	}
	dir := model.AssetsDir(a.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, err
	}
	name := model.NewID() + strings.ToLower(ext)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", nil, err
	}
	a.keepPicture(path, b)
	return name, b, nil
}

// copyImage puts a node's picture on the clipboard, as PNG.
func (a *app) copyImage(img *model.Image) {
	data, err := os.ReadFile(a.imagePath(img))
	if err == nil && !strings.HasSuffix(strings.ToLower(img.File), ".png") {
		var m image.Image
		if m, _, err = image.Decode(bytes.NewReader(data)); err == nil {
			var buf bytes.Buffer
			err = png.Encode(&buf, m)
			data = buf.Bytes()
		}
	}
	if err != nil {
		a.tell("复制失败：" + err.Error())
		return
	}
	a.plat.CopyImage(data)
	a.tell("已复制图片")
}

// imageMenu is the menu of a picture: copy it, show its file.
func (a *app) imageMenu(m *ui.Menu, img *model.Image) {
	if m.Item("复制图片").Chosen() {
		a.copyImage(img)
	}
	if !onPhone && m.Item(revealWord()).Chosen() {
		a.plat.ShowInFolder(a.imagePath(img))
	}
}

// attachImageFile gives a node the picture in a file.
func (a *app) attachImageFile(n *model.Node, path string) error {
	if !isImageFile(path) {
		return errors.New("只支持 PNG、JPEG、GIF、WebP、BMP 图片")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return a.attachImage(n, data, filepath.Ext(path))
}

// pasteImage gives the selected node the picture on the clipboard, or of
// the first picture file copied in Finder. It reports whether there was
// one.
func (a *app) pasteImage() bool {
	n, _ := a.selectedNode()
	if n == nil {
		return false
	}
	var err error
	if data := a.plat.ClipboardImage(); len(data) > 0 {
		err = a.attachImage(n, data, ".png")
	} else {
		found := false
		for _, f := range a.plat.ClipboardFiles() {
			if isImageFile(f) {
				err, found = a.attachImageFile(n, f), true
				break
			}
		}
		if !found {
			return false
		}
	}
	if err != nil {
		a.saveErr = err.Error()
	}
	return true
}

func (a *app) removeImage(n *model.Node) {
	a.mutate("", func() { n.Image = nil })
}

// thumbnail shows a node's picture at w×h; a click shows it large.
func (a *app) thumbnail(n *model.Node, w, h float32) ui.Element {
	// Read away from the window's work, small (filePicture): a map of
	// many pictures, each decoded whole as it was first drawn, held the
	// window still when it was opened. Its room is known from the node.
	b, loading := a.filePicture(a.imagePath(n.Image), true)
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if b == nil && loading {
		// TODO(mygo 1.0): .Background(s.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		return ui.Box().Key("image").Style(s.Width(w), s.Height(h)).Style(s.Radius(6), s.Background(s.Palette.Text.Alpha(0.06)))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if b == nil {
		return ui.Box().Key("image").Style(s.Width(w), s.Height(h)).Style(s.Radius(6), s.Background(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("图片缺失").Style(s.FontSize(min(12, h/3)), s.TextColor(s.Palette.TextMuted))
		})
	}
	img := ui.Image(b).Fit(ui.Contain).Key("image").Style(s.Width(w), s.Height(h)).Style(s.Radius(6), s.Cursor(s.CursorPointer)).
		Label("图片：" + n.Title).Tooltip("看大图")
	// A click selects the picture, which Delete then takes off the node;
	// a double click shows it large.
	// TODO(mygo 1.0): this handler changes a.selected, a.multi, a.selImage, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	img.OnClick(func() {
		a.selected, a.multi, a.selImage = n.ID, nil, n.ID
		a.canvas.Focus()
	})
	// TODO(mygo 1.0): DoubleClicked() is gone: use .OnPointer and the event's click count
	if img.DoubleClicked() {
		a.lightbox = n.ID
	}
	if a.selImage == n.ID && a.selected == n.ID {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		img.Style(s.BorderWidth(2.5), s.BorderColor(s.Palette.Accent))
	}
	return img
}

// lightboxView shows the picture of the node a.lightbox names over the
// window, as large as fits; a click or Escape closes it.
func (a *app) lightboxView() {
	// "note:<id>" shows a picture of the node's note, a.notePic.
	c := ui.Current()
	id, inNote := strings.CutPrefix(a.lightbox, "note:")
	n, _ := a.doc.Find(id)
	shown := (*model.Image)(nil)
	if n != nil {
		shown = n.Image
		if inNote {
			shown = a.notePic
		}
	}
	if shown == nil {
		a.lightbox = ""
		return
	}
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, h := c.Size()
	iw, ih := float32(shown.W), float32(shown.H)
	k := min(w*0.9/iw, (h*0.9-40)/ih, 2)
	overlay := ui.Box().Key("lightbox").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Background(s.RGBA(0, 0, 0, 0.85)), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Focusable().FocusRing(false).AutoFocus().
		Label("大图")
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	if overlay.Clicked() || overlay.Shortcut(0, ui.KeyEscape) || overlay.OverlayShortcut(0, ui.KeyEscape) {
		a.lightbox = ""
	}
	overlay.Children(func() {
		// Whole, once read; the small one of its node meanwhile.
		b, _ := a.filePicture(a.imagePath(shown), false)
		if b == nil {
			b, _ = a.filePicture(a.imagePath(shown), true)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if b != nil {
			img := shown
			pic := ui.Image(b).Fit(ui.Contain).Key("large").Style(s.Width(iw*k), s.Height(ih*k)).Style(s.Radius(8)).Label("大图：" + n.Title)
			pic.ContextMenu(func(m *ui.Menu) { a.imageMenu(m, img) })
		}
		if overlay.Shortcut(ui.Cmd, ui.KeyC) {
			a.copyImage(shown)
		}
		// What it is, and the key that copies it: the picture's menu and
		// ⌘C do too, which a phone has not, and which were said here in
		// the words of a pointer and a keyboard.
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Textf("%s · %d×%d", n.Title, shown.W, shown.H).Style(s.FontSize(12), s.TextColor(s.RGBA(255, 255, 255, 0.8))).PassThrough(true)
			key := ui.Box().Key("copy-large").Style(s.Padding(4, 10), s.Radius(radiusSmall), s.Cursor(s.CursorPointer), s.Background(s.RGBA(255, 255, 255, 0.14))).Label("复制图片").Tooltip("把这张图片复制到剪贴板")
			hoverLook(key)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			key.Style(s.Hover(s.Background(s.RGBA(255, 255, 255, 0.24))))
			key.Children(func() {
				ui.Text("复制").Style(s.FontSize(12), s.TextColor(s.RGBA(255, 255, 255, 0.92))).PassThrough(true)
			})
			key.OnClick(func() {
				a.copyImage(shown)
			})
		})
	})
}

// imageSection is the picture part of the node panel.
func (a *app) imageSection(n *model.Node) {
	ui.Field("图片", func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			if n.Image != nil {
				w, h := thumbSize(n.Image)
				k := min(1, (a.panelWidth-32)/w)
				// TODO(mygo 1.0): thumbnail no longer takes a context: give the key to the element it makes with .Key
				a.thumbnail(n, w*k, h*k)
			}
			ui.Row().Style(s.Margin(0, 0, 0, -8), s.Gap(2)).Children(func() {
				label := "添加图片…"
				if n.Image != nil {
					label = "替换…"
				}
				ghostButton(label, "选择图片文件").OnClick(func() {
					id := n.ID
					a.plat.PickImage(func(path string) {
						if path == "" {
							return
						}
						if node, _ := a.doc.Find(id); node != nil {
							if err := a.attachImageFile(node, path); err != nil {
								a.saveErr = err.Error()
							}
						}
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if n.Image != nil && button("删除图片").Style(s.TextColor(s.Palette.Danger)).Clicked() {
					a.removeImage(n)
				}
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if n.Image == nil {
				ui.Text("也可以选中主题后粘贴图片，或把图片文件拖到主题上。").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			}
		})
	})
}
