package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// dropOnFolder takes a map dropped on a row into the folder dir.
// While a map is dragged over the row, it shows in the accent.
func (a *app) dropOnFolder(row ui.Element, dir string) {
	dropped(row, func(d fileDrag) {
		if d.Path != "" {
			a.later(func() { a.moveMap(d.Path, dir) })
		}
	})
	dropLook(row, func(d fileDrag) bool { return d.Path != "" }, s.Background(s.Palette.Accent.Alpha(0.16)))
}

// The kinds the list of 资料 shows (app.libKind).
const (
	kindAll  = iota
	kindMaps // the maps
	kindDocs // text and files
	kindLinks
	kindImages
	kindMemos  // the notes of 随记
	kindVideos // the files that are videos
)

// ofKind tells whether a clip, or a map as one, is of a kind of the list.
func ofKind(c *library.Clip, kind int) bool {
	switch kind {
	case kindMaps:
		return c.Kind == kindMap
	case kindMemos:
		return c.Kind == library.KindText
	case kindDocs:
		return c.Kind != kindMap && c.Kind != library.KindLink && c.Kind != library.KindImage && c.Kind != library.KindText && !isVideo(c)
	case kindImages:
		return c.Kind == library.KindImage
	case kindVideos:
		return isVideo(c)
	case kindLinks:
		return c.Kind == library.KindLink
	}
	return true
}
