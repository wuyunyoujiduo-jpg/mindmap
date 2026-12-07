# MyGo 1.0 (the move from 0.11)

The user chose, on 2026-12-07, to move the app to MyGo 1.0 (v1.0.0-beta.4,
published that day) at once. 1.0 replaces the immediate-mode `ui` (a view
of `func(c *ui.Context)` run every frame) with a retained one: a view runs
once, and what changes is bound to signals. The guide is
`docs/ui/migration.md` in the module cache; `go tool mygo migrate-ui` did
what is mechanical (contexts dropped, style chains to `Style(…)`, plain
`if x.Clicked() {…}` to `OnClick`), and left 2170 TODOs in 120 files.

## The bridge: the app rebuilt as before, but on what happened

The app's state is its plain fields (`app`), read by views written with
plain `if` and `for`. To bring 80 000 lines over without writing them
anew, each region of the window is a `ui.Dynamic` that reads one signal,
`redraw`, and so is made anew when it changes, as the old frame was:

- `touch()` bumps `redraw`. It is called after every input in the window
  (the root's `ObserveInput`, the bump posted with `c.Post`, so that it
  follows the handler), after every `later`, `async` result and timer,
  and by every menu's and dialog's handlers (overlays are outside the
  root's input).
- What was asked of the frame is asked of events: `Hovered()` as a look
  is `s.Hover(…)`, as state an `OnHover` that keeps it and touches;
  `Dragged()` is `OnPointer`/`Draggable`; `c.After(d)` is
  `c.After(d, touch)`; a size read is `c.Size().Get()` (tracked: the
  region is made anew as the window changes size).
- Made anew, an element loses its focus: the text fields keep their key,
  and the one focused is focused again after the run (`refocus`).

Then, part by part, what changes often (the fields typed in, the canvas's
drags, the scrolls) gets signals of its own, and leaves the bridge.

## Learnt on the way

- A region made anew between a press and its release loses the click
  (the element pressed is gone): the bump that follows input comes after
  a release or a key, never after a press or a move. A move without a
  press repaints (`Repaint`) and moves the cursor's signal, and remakes
  nothing (`internal/screenshot`, whose toolbar's keys took no click).

## How a part is brought over (the bridge's words)

What the bridge gives (`bridge.go`), to write 0.11's ways in 1.0:

- A poll is a handler: `if x.Clicked() {…}` is `x.OnClick(func() { defer
  touch(); … })`, as `Submitted` (`OnSubmit`, on the field's own type,
  before `Style`/`Key`), `Changed` (`OnChange`), `PressedOutside`
  (`OnPressOutside`), a menu's `Chosen` (`m.Item(…).OnClick`). A key:
  `ui.Shortcut(mods, key, fn)` for the window's, `el.OnShortcut(mods, key,
  fn)` for an element's; `el.OnKey(func(ev ui.KeyEvent) bool)` for many.
  A handler ends with `touch()` (the bridge makes the views anew).
  `a.later(fn)` runs fn at once from a handler, and after the view is made
  while it is made.
- A look under the pointer is a state of the style: `s.Hover(…)`,
  `s.Pressed(…)`, `s.Focused(…)`, `s.FocusWithin(…)` (a box round a
  field), `s.GroupHover(…)` (a part shown when its row, `.Group()`, is
  pointed at). What shows or is laid out only under the pointer is
  `hovered(el)`, which makes the views anew as the pointer comes and goes.
  `Pressed()` as state is `OnPointer`/`OnPress`; nothing is made anew
  while the pointer is held (`held`), so what moves under a drag reads a
  signal of its own in its style (`s.Left(func() float32 {…})`).
- A field of the app's string: `textInput(&v)`, `textInputBase`,
  `textArea`, `textAreaBase`. A flag or a choice a widget sets:
  `bind(&v)` (`ui.Switch(bind(&on), label)`, `ui.Dialog(bind(&open), …)`).
- A scroll container keeps where it was: `scrollView()`, and
  `keptScroll(el)` for a list.
- A wait: `wake(c, d)`; a size: `winSize(c)`; from a goroutine,
  `winUpdate(w, fn)` or `c.Post(func() { …; touch() })`.
- A shadow is `s.Shadow(s.BoxShadow{…})`, an inner line `inLine(col)`
  with `Inset`; none is `s.Shadow(s.BoxShadow{})`.
- No element comes in or goes with an animation (`s.Enter`, `s.Exit`):
  made anew at each change, it would come in again at every click. Colors
  glide (`easeLook`, `hoverLook`), a key gives (`press`).
- `el.Focus()` in a view is `el.AutoFocus()`.
