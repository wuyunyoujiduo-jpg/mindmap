package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

// A video's pictures are read first with MyGo's video.Reader (1.0), which
// decodes the frames asked for with the system's framework, off the main
// thread, in the app's background (a.async): no player, no window, nothing
// waited for frame by frame. Where it reads nothing (Android has none),
// the grab goes on the player's way (stepGrab). On 1.0 the player's way
// took no picture on Windows nor on Linux's GStreamer, where it had: a
// Tester framed inside the window's own frame (0.115.0's CI).

// readGrab reads a grab's pictures with the Reader, in the app's own
// background (a.async), the grab first in the queue: done once they come,
// or on the player's way where none came. Asked for the AI meanwhile, the
// poster's reading is read again. One that hangs is left to end alone.
func (a *app) readGrab(g *frameGrab) {
	defer wrote(inLib | inMemo)
	if !g.readAt.IsZero() {
		if time.Since(g.readAt) > 30*time.Second {
			g.readAt, g.played, g.spent = time.Time{}, true, 0
		}
		return
	}
	cl := a.lib.Find(g.id)
	if cl == nil {
		delete(a.libStatus, g.id)
		a.grabDone(g)
		return
	}
	g.reads++
	n, path, forAI := g.reads, a.lib.FilePath(cl), g.forAI
	g.readAt = time.Now()
	ui.Current().After(31*time.Second, a.grabsGo) // one that hangs is left then
	a.async(func() (any, error) { return readShots(path, forAI), nil }, func(v any, _ error) {
		defer wrote(inLib)
		if n != g.reads || g.readAt.IsZero() {
			return // left, or asked again
		}
		g.readAt = time.Time{}
		r, _ := v.(readOut)
		switch {
		case r.forAI != g.forAI: // asked for the AI while its poster was read
		case r.err == nil && len(r.shots.pics) > 0:
			g.shots = r.shots
			a.grabDone(g)
		default:
			g.played, g.spent = true, 0
		}
		a.grabsGo()
	})
}

// readOut is what the reading of a video came to.
type readOut struct {
	shots vidShots
	forAI bool // what it was read for: a poster's reading is read again for the AI
	err   error
}

// shotTimes are the times of a video's pictures: the middles of its parts,
// so that neither the black of its start nor its end is taken; the
// poster alone, at a tenth.
func shotTimes(dur time.Duration, forAI bool) []time.Duration {
	if !forAI {
		return []time.Duration{dur / 10}
	}
	at := make([]time.Duration, 0, grabShots)
	for k := range grabShots {
		at = append(at, time.Duration(float64(dur)*(float64(k)+0.5)/grabShots))
	}
	return at
}

// readShots reads a video's pictures with a Reader, as JPEGs at most 512
// on their longer side, as the player's way takes them.
func readShots(path string, forAI bool) readOut {
	out := readOut{forAI: forAI}
	r, err := video.NewReader(path, video.ReaderOptions{MaxWidth: 512, MaxHeight: 512})
	if err != nil {
		out.err = err
		return out
	}
	defer r.Close()
	out.shots.dur = r.Duration()
	for _, t := range shotTimes(out.shots.dur, forAI) {
		img, _, err := r.Frame(t)
		if err != nil {
			out.err = err
			return out
		}
		rgba := yuvRGBA(img)
		if rgba == nil {
			out.err = errors.New("video: a picture of a format not known")
			return out
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, rgba, &jpeg.Options{Quality: 72}); err != nil {
			out.err = err
			return out
		}
		out.shots.pics = append(out.shots.pics, buf.Bytes())
	}
	return out
}

// yuvRGBA turns a decoder's picture into RGBA, for a JPEG: nil for one
// whose planes do not hold it.
func yuvRGBA(img *ui.YUVImage) *image.RGBA {
	if img == nil || img.Width <= 0 || img.Height <= 0 {
		return nil
	}
	kr, kb := 0.299, 0.114 // BT.601's
	switch img.Matrix {
	case ui.BT709:
		kr, kb = 0.2126, 0.0722
	case ui.BT2020:
		kr, kb = 0.2627, 0.0593
	}
	kg := 1 - kr - kb
	w, h := img.Width, img.Height
	y0, s0 := img.Planes[0], img.Strides[0]
	if s0 < w || len(y0) < (h-1)*s0+w {
		return nil
	}
	cw, ch := (w+1)/2, (h+1)/2
	chroma := func(x, y int) (float64, float64) { return 128, 128 }
	switch img.Format {
	case ui.NV12:
		p, s := img.Planes[1], img.Strides[1]
		if s < cw*2 || len(p) < (ch-1)*s+cw*2 {
			return nil
		}
		chroma = func(x, y int) (float64, float64) {
			o := (y/2)*s + (x/2)*2
			return float64(p[o]), float64(p[o+1])
		}
	case ui.I420:
		pb, sb, pr, sr := img.Planes[1], img.Strides[1], img.Planes[2], img.Strides[2]
		if sb < cw || sr < cw || len(pb) < (ch-1)*sb+cw || len(pr) < (ch-1)*sr+cw {
			return nil
		}
		chroma = func(x, y int) (float64, float64) {
			return float64(pb[(y/2)*sb+x/2]), float64(pr[(y/2)*sr+x/2])
		}
	default:
		return nil
	}
	clamp := func(v float64) uint8 { return uint8(min(max(v+0.5, 0), 255)) }
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			l := float64(y0[y*s0+x])
			cb, cr := chroma(x, y)
			cb, cr = cb-128, cr-128
			if !img.FullRange { // video's range: luma 16–235, chroma 16–240
				l = (l - 16) * 255 / 219
				cb, cr = cb*255/224, cr*255/224
			}
			r := l + 2*(1-kr)*cr
			b := l + 2*(1-kb)*cb
			g := (l - kr*r - kb*b) / kg
			out.SetRGBA(x, y, color.RGBA{clamp(r), clamp(g), clamp(b), 255})
		}
	}
	return out
}
