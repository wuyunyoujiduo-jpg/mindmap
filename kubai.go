package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/png"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The icons of the app's places and lists are Kubai Icons
// (https://github.com/kubai087/kubai-icons, MIT), drawn as bitmaps by
// tools/kubai/gen.mjs, MyGo's SVG having no filters: each at rest, soft,
// and as it is under the pointer or chosen, in the accent and in the pose
// the set gives it on hover (a lid lifts, a bulb lights). kubaiIcon goes
// from one to the other. The small marks on keys and tools stay drawn
// lines (icons.go): these are for what is gone to.

//go:embed kubai/*.png
var kubaiFS embed.FS

var kubaiBitmaps = map[string]*ui.Bitmap{}

func kubaiBitmap(name string) *ui.Bitmap {
	if b, ok := kubaiBitmaps[name]; ok {
		return b
	}
	var b *ui.Bitmap
	if data, err := kubaiFS.ReadFile("kubai/" + name + ".png"); err == nil {
		if img, err := png.Decode(bytes.NewReader(data)); err == nil {
			b = ui.NewBitmap(img)
		}
	}
	kubaiBitmaps[name] = b
	return b
}

// kubaiGray is the icon name at rest with its color taken out: what a
// key of the top row wears that is not the AI's, so that one spark has the
// color and the others wait in gray till the pointer is on them.
func kubaiGray(name string) *ui.Bitmap {
	key := name + "-gray"
	if b, ok := kubaiBitmaps[key]; ok {
		return b
	}
	var b *ui.Bitmap
	if data, err := kubaiFS.ReadFile("kubai/" + name + ".png"); err == nil {
		if img, err := png.Decode(bytes.NewReader(data)); err == nil {
			r := img.Bounds()
			out := image.NewNRGBA(r)
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
					l := uint8((299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000)
					out.SetNRGBA(x, y, color.NRGBA{l, l, l, c.A})
				}
			}
			b = ui.NewBitmap(out)
		}
	}
	kubaiBitmaps[key] = b
	return b
}

// kubaiIcon shows the icon name in a square of size: soft at rest, in the
// accent and in its hover pose when on, one fading into the other.
func kubaiIcon(name string, size float32, on bool) ui.Element {
	return kubaiIconOf(name, size, on, false)
}

// kubaiIconOf is kubaiIcon, gray at rest when quiet.
func kubaiIconOf(name string, size float32, on, quiet bool) ui.Element {
	box := ui.Box().Key("kubai:"+name).Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true)).PassThrough(true)
	paint := kubaiPaint(name, quiet)
	return box.Draw(func(p *ui.Painter, r ui.Rect) { paint(p, r, on) })
}

// kubaiPaint draws the icon name in r, lit or at rest: soft, or gray when
// quiet. Lit or not at once, with no cross-fade.
func kubaiPaint(name string, quiet bool) func(p *ui.Painter, r ui.Rect, on bool) {
	c := ui.Current()
	rest, lit := kubaiBitmap(name), kubaiBitmap(name+"-on")
	dim := float32(1)
	if quiet {
		rest = kubaiGray(name)
		if themeNow(c).Dark {
			dim = 0.6 // gray on the dark row is nearly white: held back
		}
	}
	return func(p *ui.Painter, r ui.Rect, on bool) {
		k := b2f(on)
		for _, l := range []struct {
			b *ui.Bitmap
			a float32
		}{{rest, (1 - k) * dim}, {lit, k}} {
			if l.b == nil || l.a <= 0.01 {
				continue
			}
			w, h := l.b.Size()
			p.ImageRegion(l.b, ui.Rect{W: float32(w), H: float32(h)}, r, ui.ImageOptions{Tint: s.RGBA(255, 255, 255, l.a)})
		}
	}
}

// kubaiKey is a key of the top row that is one of these icons: lit under
// the pointer and while what it opens is open; quiet, it is gray till
// then (all but the AI's spark, which alone has the color at rest).
func kubaiKey(name, label, tip string, open, quiet bool) ui.Element {
	b := ui.Box().Key("key:"+label).Style(s.Width(keyHeight), s.Height(keyHeight)).Style(s.Radius(radiusPill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Background(s.Palette.
		Text.Alpha(0))).Label(label).Tooltip(tip)
	hoverLook(b)
	if open {
		b.Style(s.Background(s.Palette.Accent.Alpha(0.12)))
	} else { // a breath of the accent (0.114)
		b.Style(s.Hover(s.Background(s.Palette.Accent.Alpha(0.08))))
	}
	press(b, 0.92)
	// Lit under the pointer as it is painted (Painter.Hovered): the top
	// row was made anew as the pointer came and went (0.119.3).
	paint := kubaiPaint(name, quiet)
	const size = 26
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		paint(p, ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, open || p.Hovered())
	})
	return b
}
