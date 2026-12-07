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
