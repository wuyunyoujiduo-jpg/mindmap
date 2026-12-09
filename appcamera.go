package main

import (
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// camera is where a canvas is looked at from: the screen position of the
// map's origin and the zoom, and the node selected on it.
type camera struct {
	X, Y   float32
	Zoom   float32
	placed bool // X and Y were set for the canvas's size
	// placedAs is the structure it was placed for: a phone draws a mind
	// map growing to the right (drawnStructure), placed anew.
	placedAs model.Structure
	selected string
}

// cam returns the camera of the canvas shown.
func (a *app) cam() *camera {
	if a.doc == nil {
		return &camera{Zoom: 1}
	}
	if a.exportCam != nil {
		return a.exportCam
	}
	if a.drawnCam != nil {
		return a.drawnCam
	}
	c := a.cams[a.doc.ID]
	if c == nil {
		c = &camera{Zoom: 1}
		a.cams[a.doc.ID] = c
	}
	return c
}

// setZoom zooms around the point (x, y) of the canvas, its center when
// negative.
func (a *app) setZoomAt(z, x, y float32) {
	defer wrote(inMap | inLib)
	c := a.cam()
	z = min(max(z, 0.3), 3)
	if x < 0 {
		x, y = a.vp.W/2, a.vp.H/2
	}
	c.X = x - (x-c.X)*z/c.Zoom
	c.Y = y - (y-c.Y)*z/c.Zoom
	c.Zoom = z
}

func (a *app) setZoom(z float32) { a.setZoomAt(z, -1, -1) }

// zoomSteps are where the buttons and the keys zoom to, 100% among them.
var zoomSteps = []float32{0.3, 0.5, 0.67, 0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2, 2.5, 3}

// zoomStep zooms in (or out) to the next step: from 95%, in to 100%.
func (a *app) zoomStep(in bool) {
	z := a.cam().Zoom
	if in {
		for _, s := range zoomSteps {
			if s > z+0.001 {
				a.setZoom(s)
				return
			}
		}
		return
	}
	for i := len(zoomSteps) - 1; i >= 0; i-- {
		if zoomSteps[i] < z-0.001 {
			a.setZoom(zoomSteps[i])
			return
		}
	}
}

// zoomBy zooms by a factor bit by bit, as a pinch or the wheel do, around
// (x, y): passing 100%, it stops there, and, held (a gesture's small
// steps), goes on once the gesture has gone some way further; a mouse's
// wheel, by notches, goes on with the next.
func (a *app) zoomBy(f, x, y float32, hold bool) {
	defer wrote(inMap)
	z := a.cam().Zoom
	if z == 1 && hold {
		if a.zoomHold == 0 {
			a.zoomHold = 1
		}
		a.zoomHold *= f
		if a.zoomHold < 1.12 && a.zoomHold > 1/1.12 {
			return // held at 100%
		}
		f, a.zoomHold = a.zoomHold, 1
	}
	next := z * f
	if z < 1 && next > 1 || z > 1 && next < 1 {
		next, a.zoomHold = 1, 1
	}
	a.setZoomAt(next, x, y)
}

// pinch zooms the map by a pinch on the touchpad over it, around the
// pointer.
func (a *app) pinch(magnification float32) {
	if a.doc == nil || a.mode != viewMap || !a.overCanvas || a.presenting {
		return
	}
	a.zoomBy(1+magnification, a.pointer[0], a.pointer[1], true)
}

// recenter puts the map back at the left middle of the canvas, at zoom 1.
func (a *app) recenter() {
	defer wrote(inMap | inLib)
	c := a.cam()
	c.Zoom, c.placed = 1, false
	a.reveal = false
}
