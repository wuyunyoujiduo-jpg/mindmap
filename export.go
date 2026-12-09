package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/xmind"
)

// The canvas shown exports as a PNG picture of the whole map, drawn off
// screen as the canvas draws it, without its grid and controls, at twice
// its size for sharp text on Retina screens.

const exportScale = 2

// A picture is no larger than this, however large the map: its longer
// side in pixels, and all its pixels. A map of a thousand topics in a
// column was 2918×49132 at twice its size, 1.47 GB to draw into, with the
// window still for six seconds. A larger map is drawn at a smaller scale,
// and the toast says so.
const (
	exportMaxSide   = 16384
	exportMaxPixels = 32 << 20
)

// exportFit is the scale a map of w by h is drawn at: twice its size, or
// what fits the picture's bounds.
func exportFit(w, h float32) float32 {
	s := float32(exportScale)
	if side := max(w, h) * s; side > exportMaxSide {
		s *= exportMaxSide / side
	}
	if px := float64(w*s) * float64(h*s); px > exportMaxPixels {
		s *= float32(math.Sqrt(exportMaxPixels / px))
	}
	return s
}

// askExportImage asks where to save the picture of the canvas shown. The
// canvas is drawn at once, the window's work; the picture is packed and
// written away from it, the canvas's export key waiting meanwhile, and a
// toast says what came of it.
func (a *app) askExportImage() {
	defer wrote(inServices)
	if a.doc == nil {
		return
	}
	if a.imageBusy {
		a.tell("上一张图片还在导出，等它好了再试")
		return
	}
	a.commitEditIfAny()
	name := mapName(a.path)
	if len(a.file.Sheets) > 1 {
		name += " - " + a.sheetName(a.doc.ID)
	}
	a.plat.SaveFile(name+".png", "png", func(path string) {
		defer wrote(inMap)
		if path == "" {
			return
		}
		if !strings.EqualFold(filepath.Ext(path), ".png") {
			path += ".png"
		}
		img, scale, err := a.drawImage()
		if err != nil {
			a.saveErr = "导出失败: " + err.Error()
			return
		}
		a.imageBusy = true
		a.async(func() (any, error) {
			var buf bytes.Buffer
			if err := png.Encode(&buf, img); err != nil {
				return nil, err
			}
			return nil, os.WriteFile(path, buf.Bytes(), 0o644)
		}, func(_ any, err error) {
			defer wrote(inServices | inMap)
			a.imageBusy = false
			if err != nil {
				a.saveErr = "导出失败: " + err.Error()
				return
			}
			a.plat.ShowInFolder(path)
			if scale < exportScale {
				a.tell(fmt.Sprintf("图片已导出。导图很大，按 %d%% 的大小画的，放大看会不够清楚", int(scale/exportScale*100+0.5)))
			} else {
				a.tell("图片已导出")
			}
		})
	})
}

// drawImage draws the canvas shown into a picture, and tells the scale it
// was drawn at (exportFit).
func (a *app) drawImage() (img *image.RGBA, scale float32, err error) {
	defer wrote(inMap | inLib | inPlace)
	if a.doc == nil {
		return nil, 0, fmt.Errorf("没有打开的导图")
	}
	// What only the screen shows is put aside while drawing.
	selected, boxes, vp, reveal := a.selected, a.boxes, a.vp, a.reveal
	multi := a.multi
	tagFilter, search, taskFilter := a.tagFilter, a.search, a.taskFilter
	a.selected, a.multi, a.tagFilter, a.search, a.taskFilter = "", nil, "", "", taskFilterNone
	a.exportCam = &camera{Zoom: 1, placed: true}
	defer func() {
		defer wrote(inMap | inPlace)
		a.selected, a.multi, a.boxes, a.vp, a.reveal = selected, multi, boxes, vp, reveal
		a.tagFilter, a.search, a.taskFilter = tagFilter, search, taskFilter
		a.exportCam = nil
		if r := recover(); r != nil {
			err = fmt.Errorf("%v", r)
		}
	}()
	// The canvas made anew when the camera is set (the bridge's way, but
	// of this picture alone: the windows are left as they are).
	ver := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			ver.Get()
			was := building
			building = true
			defer func() { building = was }()
			a.canvasArea()
		})
	}, 200, 200)
	tt.Frame()
	// The bounds of every box laid out in the first frame, floating topics
	// too, wherever they are, with a margin.
	const margin = 40
	first := true
	var minX, minY, maxX, maxY float32
	for _, b := range a.boxes.Boxes {
		if first {
			minX, minY, maxX, maxY, first = b.X, b.Y, b.X+b.W, b.Y+b.H, false
			continue
		}
		minX, minY = min(minX, b.X), min(minY, b.Y)
		maxX, maxY = max(maxX, b.X+b.W), max(maxY, b.Y+b.H)
	}
	if first {
		return nil, 0, fmt.Errorf("导图是空的")
	}
	a.exportCam.X, a.exportCam.Y = margin-minX, margin-minY
	ver.Set(1)
	w, h := maxX-minX+2*margin, maxY-minY+2*margin
	// The scale before the size: each draws a frame, and the size first
	// drew the whole map once at its own size for nothing.
	scale = exportFit(w, h)
	tt.SetScale(scale)
	tt.Resize(float32(int(w+0.5)), float32(int(h+0.5)))
	tt.Frame()
	return tt.Image(), scale, nil
}

// exportMenu is the menu of the canvas's export button.
func (a *app) exportMenu(m *ui.Menu) {
	m.Item("导出为图片…").Shortcut(ui.Cmd|ui.Shift, ui.KeyE).OnClick(func() {
		defer touch()
		a.later(a.askExportImage)
	})
	m.Item("导出为 Markdown…").OnClick(func() {
		defer touch()
		a.later(a.askExportMarkdown)
	})
	m.Item("导出为 XMind…").OnClick(func() {
		defer touch()
		a.later(a.askExportXMind)
	})
	m.Item("导出为 OPML…").OnClick(func() {
		defer touch()
		a.later(a.askExportOPML)
	})
	m.Item("导出任务到日历（.ics）…").OnClick(func() {
		defer touch()
		a.later(a.askExportICS)
	})
	m.Item("导出演说为 PDF…").OnClick(func() {
		defer touch()
		a.later(a.askExportSlides)
	})
	m.Separator()
	m.Item("复制当前画布为 Markdown").Shortcut(ui.Cmd|ui.Shift, ui.KeyC).OnClick(func() {
		defer touch()
		a.later(a.copyMarkdown)
	})
}

// exportTo asks where to save the open map as a file of the extension,
// and writes it there with write.
func (a *app) exportTo(ext string, write func(path string) error) {
	defer wrote(inServices)
	if a.file == nil {
		return
	}
	a.commitEditIfAny()
	a.flush()
	a.plat.SaveFile(mapName(a.path)+"."+ext, ext, func(path string) {
		defer wrote(inServices | inMap)
		if path == "" {
			return
		}
		if !strings.EqualFold(filepath.Ext(path), "."+ext) {
			path += "." + ext
		}
		if err := write(path); err != nil {
			a.saveErr = "导出失败: " + err.Error()
			return
		}
		a.plat.ShowInFolder(path)
	})
}

// askExportMarkdown saves every canvas of the map as a Markdown outline.
func (a *app) askExportMarkdown() {
	a.exportTo("md", func(path string) error {
		return os.WriteFile(path, []byte(model.MarkdownFile(a.file)), 0o644)
	})
}

// copyMarkdown puts the canvas shown on the clipboard as Markdown, to
// paste into a document or a chat with an AI.
func (a *app) copyMarkdown() {
	defer wrote(inServices)
	if a.doc == nil {
		return
	}
	a.commitEditIfAny()
	a.plat.CopyText(model.Markdown(a.doc))
	a.tell("已复制为 Markdown，可以粘贴给 AI 或文档")
}

// askExportXMind saves the map as an .xmind file, which XMind opens.
func (a *app) askExportXMind() {
	a.exportTo("xmind", func(path string) error {
		var buf bytes.Buffer
		if err := xmind.Export(&buf, a.file, model.AssetsDir(a.path)); err != nil {
			return err
		}
		return os.WriteFile(path, buf.Bytes(), 0o644)
	})
}

// askImportXMind asks for an .xmind file and imports it.
func (a *app) askImportXMind() {
	defer wrote(inServices)
	a.plat.OpenFile("导入 XMind 文件", []string{"xmind"}, func(path string) {
		if path != "" {
			a.importXMind(path)
		}
	})
}

// importXMind makes a map of an .xmind file, in the current folder,
// named after it, and opens it.
func (a *app) importXMind(path string) {
	fail := func(err error) { defer wrote(inMap); a.saveErr = "导入失败: " + err.Error() }
	src, err := os.Open(path)
	if err != nil {
		fail(err)
		return
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		fail(err)
		return
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	dest := freeMapPath(a.currentFolder(), name)
	f, err := xmind.Import(src, info.Size(), model.AssetsDir(dest))
	if err != nil {
		fail(err)
		return
	}
	if err := f.Save(dest); err != nil {
		fail(err)
		return
	}
	a.refreshFiles()
	_ = a.open(dest)
}
