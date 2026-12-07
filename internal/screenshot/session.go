package screenshot

import (
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// screenShot 是一块屏幕：冻结的截图、它的选区窗口和编辑状态。
type screenShot struct {
	index   int
	display mygo.Display
	bmp     *ui.Bitmap
	scale   float32 // 截图像素 / DIP
	ed      *editor
	win     *mygo.Window
	hover   pt
	drawn   atomic.Bool // its window drew a frame: it shows
	// off is where the window is on its display: (0, 0) but when macOS
	// kept it below the menu bar. The shot is drawn that much up and to
	// the left, so that it lies on the screen as it was.
	off     pt
	textKey int    // 每次新开文字输入换一个 key，输入框状态不沿用
	touch   func() // 状态变了：重画，控件重做
}

// session 是一次截图：每块屏幕一个全屏窗口，最先框选的那块屏幕独占编辑。
type session struct {
	shots []*screenShot
	owner int // 正在编辑的屏幕，-1 表示还没人框选
	ended bool
	onEnd func()
	// deliver 收下导出的图片和要做的事。截图窗口关掉后、在后台调用。
	deliver func(png []byte, act Action)
}

// captureScreens 截下所有屏幕。任意 goroutine 调用。
func captureScreens() ([]*screenShot, error) {
	displays := mygo.Screen.Displays()
	shots := make([]*screenShot, len(displays))
	errs := make([]error, len(displays))
	var wg sync.WaitGroup
	start := time.Now()
	for i, d := range displays {
		wg.Go(func() {
			img, err := captureDisplay(d)
			if err != nil {
				errs[i] = err
				return
			}
			t := time.Now()
			bmp := ui.NewBitmap(img)
			Log("屏幕 %d：转成位图 %d ms", i, time.Since(t).Milliseconds())
			shots[i] = &screenShot{
				index:   i,
				display: d,
				bmp:     bmp,
				scale:   float32(img.Bounds().Dx()) / float32(d.Bounds.Width),
				ed:      &editor{},
			}
		})
	}
	wg.Wait()
	Log("截下 %d 块屏幕共 %d ms", len(displays), time.Since(start).Milliseconds())
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return shots, nil
}

// openSession 给每块屏幕铺一个选区窗口，并把焦点给鼠标所在的屏幕。任意 goroutine 调用。
func openSession(shots []*screenShot, deliver func([]byte, Action), onEnd func()) *session {
	s := &session{shots: shots, owner: -1, onEnd: onEnd, deliver: deliver}
	cursor := mygo.Screen.CursorScreenPoint()
	focus := shots[0]
	for _, sh := range shots {
		b := sh.display.Bounds
		sh.win = mygo.NewWindow(mygo.WindowOptions{
			Title:             "截图",
			X:                 b.X,
			Y:                 b.Y,
			Width:             b.Width,
			Height:            b.Height,
			Hidden:            true,
			Frameless:         true,
			DisableResize:     true,
			DisableMinimize:   true,
			DisableMaximize:   true,
			DisableFullScreen: true,
			DisableShadow:     true,
			AlwaysOnTop:       true,
			SkipTaskbar:       true,
			// A panel shows over full-screen apps, on any display's Space,
			// and takes the keyboard without activating the app: a regular
			// window activating it switched away from a full-screen app.
			Panel:           true,
			BackgroundColor: "#000",
			Content:         ui.View(s.view(sh)),
		})
		if cursor.X >= b.X && cursor.X < b.X+b.Width && cursor.Y >= b.Y && cursor.Y < b.Y+b.Height {
			focus = sh
		}
	}
	for _, sh := range shots {
		w, b := sh.win, sh.display.Bounds
		w.Update(func() {
			raiseOverlay(w)
			w.SetBounds(b)
			w.ShowInactive()
			w.SetBounds(b) // again, at the level above the menu bar
			wb := w.Bounds()
			sh.off = pt{float32(wb.X - b.X), float32(wb.Y - b.Y)}
			if sh.off != (pt{}) {
				Log("屏幕 %d 的截图窗口位置偏了 %v，按偏移对齐", sh.index, sh.off)
			}
		})
	}
	focus.win.Update(func() {
		focus.win.Focus()
		Log("截图窗口已显示在屏幕 %d", focus.index)
	})
	return s
}

func (s *session) view(sh *screenShot) func() {
	return func() {
		c := ui.Current()
		sh.drawn.Store(true)
		e := sh.ed
		// What the shot's state is drawn of is asked again when the pointer
		// or a key changed it (MyGo 1.0: a view runs once): the drawing
		// repainted, the toolbar and the field made anew.
		ver := ui.NewSignal(0)
		var root ui.Element
		sh.touch = func() {
			ver.Update(func(n int) int { return n + 1 })
			root.Repaint()
		}
		avoid := func() []ui.Rect { // 落在控件上的按下交给控件
			var out []ui.Rect
			if s.showBar(sh) {
				at := toolbarOrigin(e.sel, toolbarW, toolbarH, e.bounds)
				out = append(out, ui.Rect{X: at.X, Y: at.Y, W: toolbarW, H: toolbarH})
			}
			if e.editing {
				out = append(out, ui.Rect{X: e.editAt.X, Y: e.editAt.Y, W: textInputWidth(e), H: textLineHeight})
			}
			return out
		}
		s.shortcuts(sh)
		c.Root().Style(style.Background(style.RGB(0, 0, 0)))
		// The pointer moved, pressed or not: the cursor follows it. A move
		// alone remakes nothing: a toolbar made anew under the pointer lost
		// the click about to come.
		moved := ui.NewSignal(pt{})
		root = ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill),
			style.Cursor(func() style.CursorShape { ver.Get(); moved.Get(); return e.cursor(sh.hover) }))
		root.OnPointer(func(ev ui.PointerEvent) {
			if s.input(sh, ev, avoid()) {
				sh.touch()
			}
		})
		root.OnPointerMove(func(x, y float32) {
			sh.hover = pt{x, y}
			e.move(sh.hover)
			moved.Set(sh.hover)
			root.Repaint()
		})
		root.Draw(func(p *ui.Painter, r ui.Rect) {
			e.bounds = ui.Rect{W: r.W, H: r.H}
			// The display's shot, where it lies under the window; the
			// marks in the window's own place.
			p.Image(sh.bmp, ui.Rect{X: -sh.off.X, Y: -sh.off.Y, W: sh.size().X, H: sh.size().Y}, ui.FillBox)
			for _, m := range e.visibleMarks() {
				drawMark(p, m, pt{})
			}
			drawChrome(p, e, sh.scale)
		})
		root.Children(func() {
			ui.Dynamic(func() {
				ver.Get()
				size := c.Size().Get()
				e.bounds = ui.Rect{W: size.Width, H: size.Height}
				if e.editing {
					s.textInput(sh)
				}
				if s.showBar(sh) {
					s.toolbar(sh, toolbarOrigin(e.sel, toolbarW, toolbarH, e.bounds))
				}
			})
		})
	}
}

func (s *session) showBar(sh *screenShot) bool {
	e := sh.ed
	return e.hasSel && !e.dragging() && s.owner == sh.index
}

func (s *session) shortcuts(sh *screenShot) {
	e := sh.ed
	key := func(mods ui.Modifiers, k ui.Key, fn func()) {
		ui.Shortcut(mods, k, func() { fn(); sh.touch() })
	}
	key(0, ui.KeyEscape, func() {
		if e.editing {
			e.commitText()
		} else {
			s.end()
		}
	})
	key(0, ui.KeyEnter, func() {
		if e.editing {
			e.commitText()
		} else if e.hasSel {
			s.copy(sh) // 回车复制，同 ✓
		}
	})
	// 输入文字时 ⌘Z、⌘C 等留给输入框：它有焦点，先拿到。
	key(ui.Cmd, ui.KeyZ, func() {
		if !e.editing {
			e.undo()
		}
	})
	key(ui.Cmd, ui.KeyC, func() {
		if !e.editing && e.hasSel {
			s.copy(sh)
		}
	})
	key(ui.Cmd, ui.KeyS, func() {
		if !e.editing && e.hasSel {
			s.save(sh)
		}
	})
	key(ui.Shift, ui.KeyEnter, func() {
		if !e.editing && e.hasSel {
			s.keep(sh)
		}
	})
}

func (s *session) input(sh *screenShot, ev ui.PointerEvent, avoid []ui.Rect) bool {
	e := sh.ed
	p := pt{ev.X, ev.Y}
	switch ev.Kind {
	case ui.PointerMove: // a move pressed: a drag
		sh.hover = p
		e.move(p)
		return true
	case ui.PointerPress:
		for _, r := range avoid {
			if contains(r, p) {
				return false
			}
		}
		if ev.Button == 1 { // 右键取消
			s.end()
			return true
		}
		if ev.Button != 0 || (s.owner != -1 && s.owner != sh.index) {
			return true
		}
		if e.down(p, ev.Clicks) == resultCopy { // 双击选区：复制
			s.copy(sh)
		}
		if e.editing {
			sh.textKey++
		}
		return true
	case ui.PointerRelease:
		if e.drag == dragNone {
			return false
		}
		e.up(p)
		switch {
		case e.hasSel:
			s.owner = sh.index
		case s.owner == sh.index:
			s.owner = -1
		}
		return true
	}
	return false
}

func (s *session) textInput(sh *screenShot) {
	e := sh.ed
	txt := ui.NewSignal(e.editText)
	ui.Effect(func() { e.editText = txt.Get() })
	ui.TextInputBase(txt).OnSubmit(func() {
		e.commitText()
		sh.touch()
	}).Key(sh.textKey).
		Style(style.Position(style.Absolute), style.Left(e.editAt.X), style.Top(e.editAt.Y), style.Width(textInputWidth(e)), style.FontSize(textSize), style.FontWeight(style.Weight(
			textWeight)), style.TextColor(colorOf(e.color)), style.SingleLine(true)).AutoFocus()
}

func textInputWidth(e *editor) float32 {
	return max(60, e.sel.X+e.sel.W-e.editAt.X)
}

const (
	toolbarBtn = float32(30)
	toolbarH   = float32(36)
	toolbarPad = float32(4)
	toolbarSep = float32(9) // 分隔线 1 + 左右各 4
	toolbarDot = float32(22)
	// 4 个工具、分隔线、4 种颜色、分隔线、撤销和 4 个操作，子元素间隔 2。
	toolbarW = 9*toolbarBtn + 4*toolbarDot + 2*toolbarSep + 16*2 + 2*toolbarPad
)

var (
	toolbarBg   = style.RGB(0xFA, 0xFA, 0xFA)
	iconGray    = style.RGB(0x44, 0x44, 0x44)
	iconActive  = style.RGB(0x1E, 0x6F, 0xFF)
	iconCancel  = style.RGB(0xE5, 0x48, 0x4D)
	iconConfirm = style.RGB(0x22, 0xA8, 0x4A)
)

func (s *session) toolbar(sh *screenShot, at pt) {
	e := sh.ed
	// TODO(mygo 1.0): .Left(at.X) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Top(at.Y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Position(style.Absolute), style.Left(at.X), style.Top(at.Y), style.Padding(toolbarPad), style.Gap(2), style.Align(style.Center), style.Background(toolbarBg), style.Radius(8), style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 12, Spread: 0, Color: style.RGBA(0, 0, 0, 0.3)}), style.Cursor(style.CursorDefault)).Style(style.Width(toolbarW), style.Height(toolbarH)).
		Children(func() {
			for _, t := range []struct {
				icon *ui.SVG
				tip  string
				tool tool
			}{
				{iconRect, "矩形", toolRect},
				{iconArrow, "箭头", toolArrow},
				{iconPen, "画笔", toolPen},
				{iconText, "文字", toolText},
			} {
				color := iconGray
				btn := toolButton(t.icon, t.tip)
				if e.tool == t.tool {
					color = iconActive
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					btn.Style(style.Background(style.RGBA(0x1E, 0x6F, 0xFF, 0.12)))
				}
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				btn.Style(style.TextColor(color))
				btn.OnClick(func() {
					defer sh.touch()
					e.setTool(t.tool)
				})
			}
			ui.Box().Style(style.Width(1), style.Height(20)).Style(style.Margin(0, 4, 0, 4), style.Background(style.RGBA(0, 0, 0, 0.15)))
			for i, col := range markColors {
				// TODO(mygo 1.0): this handler changes e.color, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				colorDot(i, col, colorOf(e.color) == col).OnClick(func() {
					defer sh.touch()
					e.color = col
					if e.tool == toolNone {
						e.setTool(toolRect) // 选了颜色就是要画
					}
				})
			}
			ui.Box().Style(style.Width(1), style.Height(20)).Style(style.Margin(0, 4, 0, 4), style.Background(style.RGBA(0, 0, 0, 0.15)))
			toolButton(iconUndo, "撤销 "+cmdLabel("Z")).Style(style.TextColor(iconGray)).OnClick(func() {
				defer sh.touch()
				e.undo()
			})
			toolButton(iconClose, "取消 Esc").Style(style.TextColor(iconCancel)).OnClick(func() {
				defer sh.touch()
				s.end()
			})
			toolButton(iconSave, "保存 "+cmdLabel("S")).Style(style.TextColor(iconGray)).OnClick(func() {
				defer sh.touch()
				s.save(sh)
			})
			toolButton(iconLibrary, "存到收集 ⇧↩").Style(style.TextColor(iconGray)).OnClick(func() {
				defer sh.touch()
				s.keep(sh)
			})
			toolButton(iconCheck, "复制到剪贴板 ↩").Style(style.TextColor(iconConfirm)).OnClick(func() {
				defer sh.touch()
				s.copy(sh)
			})
		})
}

// colorDot is a color to mark in, ringed when chosen.
func colorDot(i int, col style.Color, on bool) ui.Element {
	names := []string{"红色", "黄色", "绿色", "蓝色"}
	b := ui.ButtonBase().Key(names[i]).Style(style.Width(toolbarDot), style.Height(28)).Label(names[i]).Tooltip(names[i])
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if on {
			p.StrokePath(new(ui.Path).Circle(cx, cy, 9), 2, col)
		}
		p.FillPath(new(ui.Path).Circle(cx, cy, 6), col)
	})
	return b
}

func toolButton(icon *ui.SVG, tip string) ui.Element {
	btn := ui.ButtonBase().Style(style.Width(toolbarBtn), style.Height(28)).Style(style.Radius(4)).Label(tip).Tooltip(tip)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	btn.Style(style.Hover(style.Background(style.RGBA(0, 0, 0, 0.06))))
	btn.Children(func() { ui.Icon(icon).Style(style.Width(18), style.Height(18)) })
	return btn
}

func cmdLabel(key string) string {
	if runtime.GOOS == "darwin" {
		return "⌘" + key
	}
	return "Ctrl+" + key
}

// copy 复制选区到剪贴板并结束截图。
func (s *session) copy(sh *screenShot) {
	sh.ed.commitText()
	s.finish(sh, Copy)
}

// save 把选区存成 PNG 并结束截图。
func (s *session) save(sh *screenShot) {
	sh.ed.commitText()
	s.finish(sh, Save)
}

// keep 把选区存到收集并结束截图。
func (s *session) keep(sh *screenShot) {
	sh.ed.commitText()
	s.finish(sh, Library)
}

// finish 先关掉窗口，再回到主线程渲染导出（不在窗口的帧里做重活）。
func (s *session) finish(sh *screenShot, act Action) {
	if s.ended {
		return
	}
	size, sel, marks := sh.exportArea()
	s.endThen(func() {
		var png []byte
		var err error
		mygo.RunOnMain(func() { png, err = encodePNG(renderSelection(sh.bmp, size, sel, marks, sh.scale)) })
		if err == nil && act == Copy {
			err = mygo.Clipboard.WriteImage(png)
		}
		if err != nil {
			log.Println("截图:", err)
			mygo.Dialog.Error("截图失败", err.Error())
			return
		}
		if s.deliver != nil {
			s.deliver(png, act)
		}
	})
}

// exportArea is the selection and the marks, from the window's place to
// the shot's, and the shot's size.
func (sh *screenShot) exportArea() (pt, ui.Rect, []mark) {
	e := sh.ed
	sel := e.sel
	sel.X, sel.Y = sel.X+sh.off.X, sel.Y+sh.off.Y
	marks := make([]mark, len(e.marks))
	for i, m := range e.marks {
		m.pts = append([]pt(nil), m.pts...)
		for j := range m.pts {
			m.pts[j] = pt{m.pts[j].X + sh.off.X, m.pts[j].Y + sh.off.Y}
		}
		marks[i] = m
	}
	return sh.size(), sel, marks
}

// size is the display's, in points, which its shot covers.
func (sh *screenShot) size() pt {
	if sh.display.Bounds.Width == 0 { // a shot made in a test
		w, h := sh.bmp.Size()
		return pt{float32(w) / sh.scale, float32(h) / sh.scale}
	}
	return pt{float32(sh.display.Bounds.Width), float32(sh.display.Bounds.Height)}
}

// isEnded tells, from any goroutine, whether the shot is over.
func (s *session) isEnded() bool {
	var ended bool
	mygo.RunOnMain(func() { ended = s.ended })
	return ended
}

// end 关闭所有选区窗口。
func (s *session) end() { s.endThen(nil) }

// endThen 隐藏窗口，在后台销毁它们后执行 then。
func (s *session) endThen(then func()) {
	if s.ended {
		return
	}
	s.ended = true
	for _, sh := range s.shots {
		sh.win.Hide()
	}
	go func() {
		for _, sh := range s.shots {
			sh.win.Destroy()
		}
		if then != nil {
			then()
		}
		s.onEnd()
	}()
}
