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

- A composition goes with the focus (`textEdit.blur`, 1.0.0-beta.6): what
  an input method holds is dropped, not committed, and no handler of the
  app's runs before. What the app can do: ask the keyboard for no
  suggestions (`Autocorrect(false)`), keep the focus on a key that acts
  on the words (`KeepFocus`) and commit them there with a selection set
  (`SetTextSelection` commits first). `asTyped`, `commitTyping`
  (bridge.go; `docs/notes/phone.md`, 0.117.2).

- What an element opens (a menu drawn in the window, the drawer) is not
  inside it: its `ObserveInput` sees nothing there, and a press in it is
  not `held`. The drawer is a layer the app makes, and is `observed`; a
  menu is MyGo's, and the views wait while one shows (`menuShows`,
  0.117.3).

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

## What the tests found once it ran (0.115)

- An element has one handler of each kind but `OnKey` and `OnChange`,
  which run all given: the last `OnFocus`, `OnPointer`, `OnClick`,
  `OnHover`, `OnPress`, `ObserveInput` given replaces the ones before. A
  helper that sets one on an element its caller sets too loses it:
  `onFocus(el, fn)` and `onPointer(el, fn)` run each (the field's caret
  kept and the line it is, `focusAs`; a topic's press and a phone's
  finger carrying it), `handleInput(el, fn, also…)` gives the observers
  of the element's one `ObserveInput`; a row's own click beside its
  caller's is a release seen by `onPointer` (`sideRowSub`).
- `ui.Spans` makes its text with a pointer handler: a topic's title
  written so took the press, and its drag never began (`ui.Text` unless
  the title has links).
- Nothing is made anew in a build (no `touch` in a view); a handler's
  effect is seen as the views are made after it, not further down the
  same making: a flag set and read in one making is set in the handler
  (`taskdetail.go`'s `apply`), and what a popover or a window shut by
  itself says is read at the top of the next making (`tagOfferAt`,
  `vaultAsk.shown`, `windowFlag`), not after it is made again.
  `bind(&v)`'s effect sets `*v` only after the handlers ran: `keepField`
  sets the app's string first, in its own `OnChange`.
- A string a field is bound to is the app's, kept between makings
  (`stableStr(key, v)`): a local one is a new field each time, and the
  focus goes (the right column's title).
- The focus given back as the views are made anew does not scroll
  (`PreventScroll`): only a focus sent somewhere new shows it. A list
  made anew forgets the line it was keeping for its focus: the outline
  keeps the line written in, and the one the focus is sent to, with
  `List.Keep`, which builds it wherever it is; `TrackScroll` sets the
  place back after layout, over a `ScrollTo` given as the list is made.
- A `ScrollState` is written as the frame is presented: a wheel turn and
  a making in one frame lost the turn (`scrollPends`).
- A redraw is posted to every window living (`windowsLive`): posted to
  the last made, a hidden capture window kept the main one still.
- A menu drawn in the window (`PopoverMenuButton`, a phone's) is closed
  by its button made anew: its `Open` is a signal kept (`menuOpen`).
- `ui.Field` names the first control in it by its own words when the
  control's label is its placeholder: give them apart.
- A `Pose` has its own origin, the middle unless `OriginX`/`OriginY` are
  set (`style.Frac(0)`); `style.Origin` does not reach it.
- `richtext.Editor`'s paragraphs take the press: what its element wants
  of a click is seen by `ObserveInput`. Its `CaretRect`/`ContentHeight`
  read the editor shown: read them before making the next.
- The tests: `Tester.Find` is the whole box, clipped by nothing, and
  where it is shown, scrolled (0.11's was the part in view); `HasText`
  reads no placeholder; `Menu` reads the system's menu only (`tester.Menu`
  adds those drawn in the window). The tester's frame makes nothing anew
  while the pointer is held or an input method composes, as the app's,
  and runs one frame more after each input, for what it posted
  (`testkit_test.go`). A second window of one test is `anotherTester`.
- A focus moved by the making itself asks for no making: a window made
  anew over a field takes the focus, the one it replaced gave it back,
  and `keepFocus` made the views anew for each, frame after frame, till
  the memory ran out (the tour over 今天, `TestPhoneAudit`). In a build
  (`building`) it records the focus and leaves the views be.
- A layer over the window (`ui.Dialog`, `ui.Popover`, `mobile.Sheet`) is
  not inside the window's root, whose `ObserveInput` makes the views anew
  after a click: each has its own (`observed`), or a click in it that
  calls no `touch` (the tour's 下一步) is not seen till the next input.
- A flag a sheet is shown by is read before it is set: `sheet` set it
  each making, and a sheet put away by back or a finger opened again at
  once. What it said is read at the top, as `windowFlag`'s.
- The last `ui.Shortcut` of a key made is the one that takes it, and an
  overlay's (`OverlayShortcut`, a sheet's Escape) before any: what a
  window's Escape must do is said where it is made, not by two.
- `ObserveInput` sees what comes to the element or one inside it: the
  canvas saw a double click of the keys over its corner as its own, and
  made a topic under 层级 (`boxOf("canvas-bar")`).
- `mygo vet` reads what a view calls: a signal read in a view is read
  once on purpose (`readOnce`, which makes the views anew when it
  changes; `ui.Untrack`), and what follows a player as it plays is a
  `Watch` or a text of a function (`video.go`'s `vidState`, its time and
  slider), not the views made anew at each picture. A signal is set in
  a handler or a `Watch`'s apply, not in a view nor an `Effect`.
- A `List` measures a row at the width its content asks (fit-content),
  places it at its own: a text area asks for no width, and its words
  were measured a few a line, the outline's lines of tasks standing 20,
  40, 60 too high. A row a text area grows in is given the list's
  width, as last laid out (`outlineView`'s `rowW`, `keepBox`); a `Fill`
  is no width there, nor a grid, nor a column round the area.
- A virtual list past the side of a page sideways (the board's columns
  on a phone) builds no row till it is scrolled to: a test scrolls there
  before it looks (`TestPhonePages`).
- `ui.Dialog`'s panel is at most 560 wide: what a window holds wider ran
  past its side over the page, unclipped (the settings). `modal` sets
  its limit to the window less 40 (`TestWindowHoldsWhatItShows`).
- A press beside the one bar puts it away, a right click's too (0.11
  kept it open under a row's menu): `home-kept`'s picture differs so.
- `segmented` grows on a basis of 0, which in a column (a `Box`) is its
  height: the sync's 坚果云 | GitHub fell to a line. It is put in a `Row`.
- A key in a test is found as `keyLabel` writes it: a Mac writes ⌃⌥V,
  and the settings' test failed on CI's Mac only (0.115.0's first run).
- A video's pictures for the AI and its poster are read with
  `video.Reader` (1.0), off the main thread through `a.async`
  (`videoread.go`): the player's way, a `Tester` framed inside the
  window's frame, took none on Windows nor on Linux's GStreamer on 1.0
  (0.115.0's CI). The player's way is kept for where there is no Reader
  (Android). While it reads, the window does not draw a frame each frame:
  the reading's end draws. A test holds `a.async` to see it under way.
  GStreamer here: `apt-get install gstreamer1.0-plugins-base
  gstreamer1.0-plugins-good gstreamer1.0-libav`.
- Windows' runner draws on the CPU, slower on 1.0: the wall's five
  frames are given a second there (`TestWallWorkedOutOnce`).
- beta.5 (2026-12-08): `mygo vet` reports the window's values read in a
  view's body as it reports a signal's (`c.Theme()`, `c.Modifiers()`,
  `c.Zoom()`, …). The bridge's views are made anew at each redraw, so
  such a read was right but for the window turning light or dark: the
  region follows the theme now (`bridged`), and a view reads it once on
  purpose by `themeNow(c)` (`ui.Untrack(c.Theme)`), 157 places at once.
  In a style's function, which follows it, `c.Theme()` stays.
- A row's hover (`hoverOf`) is a field the views are made anew by. MyGo
  tells nothing of an element gone, and enters the new one only after a
  frame, if the pointer is on it: a leave dropped for a redraw asked and
  not made, or a pointer gone before the new one was entered, left rows
  lit for good, the directory's ⋯ shown down it (0.116.1). Every leave
  is taken now, and one made as under the pointer and not entered within
  `hoverSure` is left (`TestTreeRowLeftAsMadeAnew`).

- beta.6 (0.116.2): fixes only for what the app uses. A theme's change is
  taken in one frame where `ui.Instant` is called in a watch of
  `c.Theme()`; the app's views are made anew on it (`bridge.go`), so it
  needs nothing of that.
- beta.9 (0.119.3): native sheets (`mygo.PresentSheet`), a blur in any
  window, toggle groups' members, the wheel's ease, a touch's
  `takesVerticalDrag`, Linux's choice of GPU: nothing the app needed;
  all its checks and the real app held as they were.
- beta.13 (0.120.1): a finger's long press on a source of a drag
  lifts it, as Android's and Flutter's lists do, and its let-go where it
  was is a `PointerCancel` (touch.go's `was.lifted`). `OnDragMissed`
  makes an element a source as `Drag` does (`dragSource`): a phone's
  topic had it with no `Drag`, and the topic a finger carried
  (`carryTopic`) went nowhere (`TestPhoneMapFingers`). It is the
  desktop's alone now. New, of use: `tt.Remakes()`, each `Dynamic`'s
  making with its cause (`RemakeSameKey`: a key changed that prints the
  same; none in `TestActionBudgets`), and the log's "made its elements
  anew 3 times in a row": the outline was made whole twice as it opened,
  its rows given the list's width once measured (`boxOf`), which MyGo's
  list lays them out at already; gone. The log's line still comes when
  mygo-automation switches views faster than a hand (each within
  250 ms): a step a second apart gives none.

## Driving the real app (mygo-automation, 0.117.9)

MyGo's `plugins/automation` lets an agent drive the built app from
outside: its elements as a screen reader has them, a press, a click, keys,
a screenshot of the real window. `automation_e2e.go` imports it under the
tag `e2e` only; `tools/drive.sh` builds it, starts it on a fresh home
(under Xvfb on Linux, with GTK 4.14: `apt-get install libgtk-4-1
fonts-noto-cjk`; this container has Xvfb) and prints the socket. What it
gives that `ui.Tester` does not: the real window's fonts and dialogs, and
the dev build's own checks on its standard error.

- The views are made anew at each redraw, so a ref (`@e7`) is stale at
  the next snapshot: act by `key=` (`key="ink:下一步"`, `key=vault-pass`)
  or on the refs a `--settle` diff has just given.
- `press` (a screen reader's press) did nothing on a settings tab, a Box
  with `OnClick`; `click` (the pointer) chose it. Elements a screen reader
  cannot press are worth a look, part by part.
- Its first run said, on its standard error, "reads a signal outside any
  binding" of six reads: four were `c.Theme()` left in views at beta.5
  (`canvasArea`, `nodeView`, `inkButton`, `button`), made `themeNow(c)`;
  `winSize` and the canvas's `c.Modifiers()` are read so on purpose, the
  region being made anew as they change. `go tool mygo vet` had not
  seen the four.

## The rewrite to 1.0's way (0.119.0)

The user found the app slow since 1.0: a click on a topic, a letter in
its note, remade the whole window (`budget_test.go`, MINDMAP_BUDGET=1:
some 350 elements made for a click, 1050 for a letter of a title, none
reused). The bridge remakes all on `redraw`; 1.0 means what changes to
be remade alone. Asked "按规范 全部推倒重来" and "一个版本发布": the
parts were moved one by one on `main`, tests green at each, and released
as 0.119.0 (with 0.118.4's, never released) once every action the user
does most was within its budget. The bridge is still there: what is left
is 今天's lists keyed row by row (made again at each nudge as a whole,
`placeKey`), undo (a copy of the map restored: all anew), and the
bridge's own removal.

- The window is a frame made once (`bridgedApp`): `a.pre` does what each
  frame did before the views (ticks, the theme, the layout's width),
  under a `ui.Watch` of `redraw`, ahead of the regions (a Watch made at
  the window's level runs before what is nested in it). The frame is
  made anew only as its size, theme or `frameKey` change.
- Each part of it is a `region` (a `DynamicOn`): its key decides when it
  is made anew. A nil key is `redraw` (the bridge's way), so a part is
  given a real key when it is moved over, and `TestActionBudgets` shows
  what that saved.
- `siteID`s are counted per region (`siteCount[siteWin]`), each reset as
  its region is made: a region not made anew keeps its ids. A list's
  rows are built by MyGo after the region is done, as they come into
  view: they count under their own key (`listSites`, `rowSites`), else
  a card's id changed between the two presses of a double click
  (`TestBoardShowsTasksOfEveryCanvas`).
- `later` work runs after the region that asked for it (`afterBuilds`).
- `touch` (anything may have changed: the epoch moves, all is made
  anew) and `nudge` (what keyed parts tell by their keys): the pointer's
  and keys' catch-all (`observed`), a field's letter, a topic chosen,
  the wheel are nudges. A part with a key is made anew at a touch
  whatever its key says, so what is not yet told by keys stays right.
  `madeAnew()` took the place of the redraw's count in the checks of a
  field's focus lost "as it was made anew".
- The canvas: `canvasPrep` works the layout out once a change (a Watch
  of `redraw`) into a signal of `canvasState`; the topics are a
  `ui.For` of `topicItem`s, a comparable value of all a topic shows
  (`model.Node.Look`, chosen, edited, its words while edited, the
  zoom, the epoch…), on a layer whose `LivePose` is the camera: a pan
  or the wheel remakes no topic, a click two, a letter one. A topic's
  boxes in the window are `laidAt` (the layer's place counted). A
  picture made of the map and a phone's pinch make it whole
  (`canvasWhole`), as before.
- `MINDMAP_BUDGET=why` prints, per action, which parts were made anew
  and what touched: the list of what to move next.
- The net under the keys (`statemark.go`): the app's fields are printed
  after each making (reflect, maps by their contents, pointers to
  structs a level in, the map's tree left out), with a few package maps
  the views keep (`globalPrint`). A nudge that finds a field changed
  that is not in `hotFields` makes all anew: a handler that changes a
  field without saying so (the catch-all used to cover it) still shows.
  A part with a key has in it only the hot fields it shows: the bar and
  what floats the focus (`focusKey`: `focusIn` and the field written
  in), the left column and the map's head the unsaved mark, the undo's
  keys and `model.File.Look`, the topic's column the topic chosen, its
  look, the map's edits (what links to it changes elsewhere) and its
  note editor's version and caret (`noteDocKey`). A cache the views
  write (`vidFrame`, `measured`, `sideItems`…) is hot, or every nudge
  would be a touch: `MINDMAP_BUDGET=why` names them.
- The test kit's `Frame()` is a nudge, as the app's frame after an
  input (it made all anew before, which hid a stale part). A test that
  sets a hot field or a cache directly touches (`a.noteDocs = nil`), and
  a test of a wait's end touches as the app's wake does.
- Two makings where there was one: an editor's offers are worked out
  before it learns, in the same making, that it has the focus (it read
  "had it at the last frame", when every input made all). A change of
  that focus touches once more (`clipRich`, `noteEditor`).
- Rows of a `ui.For` are made outside any region: what they read as
  they are made is read under `ui.Untrack` (on purpose: their items
  follow it), else MyGo's check says it is read once and never again.
- Hover is a nudge (`hoverOf`): a part's key carries what of it is under
  the pointer (`keyed.hover`, `hoversOf` of the part's name), and a
  topic's row its own (`topicItem.hover`, from `a.topicSites`), so the
  note's peek comes and goes with its topic alone, and a pointer over a
  topic that shows nothing for it makes nothing (it made all before).
- A field's words are its part's (`bound` writes `wordsIn` of the part
  it is made in, `wordsOf` in the part's key): a letter typed makes anew
  that part, and the net leaves the string to it (`owned`) only while the
  field is there: the bar closed over words kept shows them by the
  string, which is the net's again. A letter in the bar made 426 anew,
  now 48.
- The outline's lines are the canvas's way too: the region keyed by the
  map, its rows a `ui.List` of `outlineItem`s worked out at each change
  (`outlinePrep`), a row made anew only as its item changes. What its
  keys and drags read of the rows as they come is `outlineNow`. A letter
  in a line made 297 anew, now 41.
- Driving it: a click that fails leaves the focus where it was, and the
  keys typed next go there: Enter on the left column's list renames the
  map (`tree.go`), as Finder's does, and a map was renamed so. Check each
  click before the keys.
- 收集's page is parts too: the place keyed by the clips' version, the
  window and the map's edits (`placeKey`), its column so (`libColumnKey`),
  the clip chosen and the clip written wide each a part made at each
  change. A clip's words are counted in the library's version as the
  typing pauses: its card on the wall follows then. A letter in a clip
  beside 300 clips made 518 anew, now 60.
- `ui.Untrack` round a part does not reach the `Children` made in it,
  nor what is attached to it (`AttachTo`): a rich text's words read there
  are read with `ui.Untrack` where they are read (`docSelection`,
  `richOffers`, `d.save`), and the theme with `themeNow`, never
  `c.Theme()`. `TestActionBudgets` fails on any read outside a binding
  (`Tester.Untracked`), as the real app's log names them. MyGo names the
  first frame outside itself, which for a rich text is `richtext`'s own:
  to find the app's line, a copy of MyGo with `untrackedAt` printing the
  whole stack, by `go mod edit -replace`, for the while.
- The real app's `--settle` waited its 10 s on 今天 and its calendar
  (so did 0.118.4): it drew without rest, though a redraw was asked only
  every 2 s (counted by each `ask`). Three causes, found by a copy of
  MyGo listing `e.moving` and where each frame loop was made: 进行中's
  dots breathed anew at each making (`liveDot`, its breaths now counted
  from the touch, `epoch`, on the window's clock `c.Now()`); a switch's
  pill, its hairline given in a `Style` after `ui.Animate`'s, faded it in
  as it was made anew (all of a look in one `Style`, with the
  transition); and the week's `ui.ScrollState`, moving as it was made,
  made the net find `tasks` changed at every nudge: all anew every 2 s
  (a scroll's state is `heavy`, unprinted). `TestPagesRest` nudges each
  page at rest, the motion on, and fails on what still moves or a nudge
  that is a touch. `Tester.Animating` says that something moves, not
  what: a `MovingDesc` patched into the copy said.
- A transition matched to the element before it (`Match`) runs at every
  making if any of what it animates differs, however little, from the
  first style to the last: a look is given whole before the element is
  shown, not in parts after.
- A key taken (`handleInput`), Enter or Tab in a title, a topic dropped
  nudge: the net makes all anew only for a field no key follows. A child
  added by Tab made 511 anew, now 173; Enter kept 416, now 106; a drag,
  with its toast (the notice hot, in the over part's key), 419, now 255.
  Undo still made all at 0.119.0: the map was a copy restored (0.119.1:
  adopted, below).
- The tick's look every 2 s (a file changed outside) and the autosave's
  wait were wakes, each a touch: the window made all anew every 2 s,
  idle. They nudge now (`lookIn`): what the look changes, the net makes
  anew. The other wakes touch still: what they wait for is shown by time,
  not by a field (the panel's related, a card's step).
- ⌘J over the canvas opened the bar with no focus, since before 0.119:
  the canvas, made after, took the focus back (`keepFocus`), and the
  field's word that it had come was of the field made before. A field
  sent the focus is the field's at once (`sendFocus`), and what had it
  lets go. `TestActionBudgets` types in the bar after the canvas's keys.

## No whole remake at a touch (0.119.1)

The epoch and `wholeAsked` are left only for what asks a whole remake by
name (`redrawNow`); a touch is a redraw like a nudge, and what changed is
found by the keys.

- `printsGen` is in every part's key: the net (`unmarkedChange`) bumps it
  when a field that is not hot changed, and only then is all made anew.
  A hot field is followed by the keys of the parts that show it, or is
  shown nowhere. The tick's own changes are made after the net looked:
  it compares the prints itself and bumps by `changedAside`, or the
  parts made next show what was before.
- What the tick and the save only keep account of is hot, or the window
  is made whole at each: every 2 s the tasks' look at the maps' files
  (`tasksLooked`, `index`, `tasksGathered`), and a save's `modTime`,
  `base`, `dirSeen`, `savedAt`, `files`, `tree`. The head keys on
  `savedAt`; the maps' list read anew is `memo.scans`, which the net
  follows, and a save noted in it `filesSaved`, in the side's and 收集's
  keys. The tasks' `serial` counts only gatherings whose items differ
  (`itemsPrint`, with the topics' looks): a save gathered the same items
  and made all anew. A tick at rest makes nothing, a save 54
  (`TestActionBudgets`: "a tick at rest", "the save after a pause").
  The net prints the tick's fields as it does a nudge's
  (`MINDMAP_BUDGET=why`: "tick:"). In a test the clock is set once: a
  new `a.now` func is a field changed.
- A part that measures or waits remakes itself, not the window:
  `wake` and `boxOf`/`keepBox` and `readOnce` record the part they were
  read in (`partAnew`, the site up to `/row:`) and bump its count
  (`woken`), in its key. A height measured after it is shown is
  `fitTo(el, used, measure)`.
- A save made as a view is made is not seen by the keys: what is typed is
  kept at the event (`OnChange`, a field's `onFocus` as it is left,
  `leftSaves`).
- Undo adopts the copy into the map (`File.Adopt`): the topics keep their
  pointers and only those that changed are made anew (130, was all). A
  topic moved by a change of another is moved at paint (`boxShift`, the
  box now from `state.Peek`), its row kept.
- `MINDMAP_WHOLE=1 go test .` makes, after each frame of every test, the
  window whole beside the window made by keys, and fails where they
  differ: a part whose key misses what it shows. Run it after any key is
  changed (some tests that count frames are left out, `wholeSkip`).
- ⌘Z did nothing after Escape on the canvas, since 0.119.0: Escape with
  nothing to let go lets the canvas's focus go, and its keys were the
  only undo. The map's undo and redo are the window's shortcuts too
  (`ui.Shortcut`), which a focused field or the canvas takes first
  (`TestUndoWhereverTheFocus`).
- Every item of a menu showed nothing till the next click on a Mac,
  found at 0.119.1 (移到废纸篓 on 项目's card trashed the map and seemed
  to do nothing). MyGo 1.0 opens a menu button's menu, and a
  context menu, as the pointer goes down; the menu takes the press from
  the element, and the system's menu takes its release in a loop of its
  own. MyGo tells observers a press canceled only while it holds one, so
  `observed` never saw the release: `pointerDown` stayed, `held()` held
  every redraw (up to 20 s). Every menu's build ends the press
  (`menuTakesPress`, in `withMenu`, `contextMenu` for every context menu,
  the view picker's `ui.MenuButton`), and a drag of data out of the
  window ends it as the drag does (`dragOut`). A test's menu does not
  take the release: `TestDeleteMapFromCard` presses the ⋯ and does not
  let go, as a Mac. A new menu is given by `withMenu` or `contextMenu`,
  never `el.Menu` or `el.ContextMenu` itself. A failed trash says why in
  a toast, not in the map's head, which 项目 does not show.

## What was left of the bridge's ways, read again (0.119.3)

The user asked, after the menus of 0.119.2, what else did not keep to
1.0's rules. Three kinds were found and mended; what is left is below.

- **A press whose release is not seen.** Besides the system's menus:
  a release outside the window goes to the element pressed, not over
  the root (`ObserveInput` sees a release only where the pointer is),
  and a press on a bar that moves the window (`DragWindow`) is the
  window server's, which takes the release. Either left `pointerDown`
  set, and every redraw waited for the next click, or 20 s. MyGo gives
  no pressed state, but it tells an `OnPointerMove` only while it holds
  no press: the first move after is the press's end (`movedFree`), heard
  on `observed`'s roots and on the canvas, which has a move handler of
  its own (only the innermost one hears a move). `TestPressEndsUnseen`.
  The press hold itself stays: a pressed element made anew loses its
  press (MyGo clears `pressed` as a node goes), and with it the click.
- **Regions with no key** (`region(name, nil, …)`) were made anew at
  every redraw: a hover or a key anywhere remade 看板 (74 elements),
  概览 (52), 项目's page (76, its key was `redraw.Peek()`), the clip's
  details. Each has a key of the hot fields it shows (`mapViewKey`,
  `projectsKey`, `clipLookKey`, `phoneFootKey`); the rest is the net's.
  A clip's details follow its editors by `clipDocsKey`: their version,
  selection and focus, as `noteDocKey` does a note's. Without the focus
  in it, the first letter typed after a click remade the details with a
  stale focus, which kept what was typed as if the field were left, and
  remade the window (1409 elements a letter). `MINDMAP_WHOLE=1` found
  the misses; the budget holds a nudge on 项目, 看板 and 概览 at 1.
- **What lived by being asked for at each redraw.** The video players
  were closed when a frame had not asked for them (`sweepVideos`, by
  `used`): right while every part was made anew at each nudge, wrong
  once the clip's details had a key. The details' player was closed at
  the first nudge that did not remake them, which macOS's and Windows'
  players give as they open: `TestVideoClip` failed on CI only, Linux's
  player here telling of nothing. A player is held now for as long as
  the part that made it lasts (`held`, by `ui.OnCleanup` in `videoOf`),
  and the test nudges the details three times. A thing kept for the
  parts that show it is kept by their lifetime, not by their being made:
  look for `used`/`frame` marks before a part is given a key (the
  pictures' `frame` only spares from eviction, and a picture on screen
  is held by its element).
- **Hover by remaking.** `hovered()` remade the part it is in as the
  pointer came and went; the rows of the left column and the cards of
  项目 are not parts of their own, so each hover remade the whole column,
  or the page of cards (28–46 elements in a test, more with more maps).
  They are groups now (`Element.Group`), and what shows under the
  pointer is a style (`s.GroupHover`): the name read first, the ⋯ in the
  room of the count and the star (`groupMore`, `awayOnHover(gap)`: width
  0 and a margin of minus the row's gap, so the row is as it was), the
  key to a map over its count. What is drawn lit under the pointer reads
  it as it is painted (`Painter.Hovered`, the top row's `kubaiKey`), or is
  two marks one over the other (`hoverGlyph`). A state taken from a hover
  remake by accident shows then: a phone's drawer was put away by its
  row's tap only because the row's hover remade the layer; it is in the
  layer's key now (`drawerChosenAgain`).
- What is left on purpose: `hovered()` where the hover makes something
  (a video's player on its card, a note shown by its mark, 图解's lines
  of the box pointed at), and in parts of their own (a card of the wall,
  the history's rows, the jobs' cards). The app's state is still fields
  followed by the net (statemark) rather than signals, and the long
  lists (收集's wall) build every card; both are the next steps of the
  rewrite, each a version of its own.
- A key given twice under one parent is what MyGo warns of in the log
  ("given twice under one parent"): `rowsField` with no name gave
  "field:" to each card of the sync's switch; it gives no key now.

## Long lists and work at each frame (0.120)

- A long list is a `ui.List` with `MadeWhileShown` where it is as tall
  as its rows in a page that scrolls as a whole: 收集's wall (a list a
  column), 今天's done list, the AI's record (`agentLines`: the heads
  and entries one list). The 再显示 under them went: each was a cap on
  rows built at every frame, and kept every row once shown. A row is
  made after the region that made the list is done (`rowSites`, which
  names the regions in it by their window too). What a list's rows add
  to as they are made is listed with the list (`rowsNow` for ⇧), not by
  the rows, made or not. A row cuts what is drawn outside its edge (a
  card's ring): give the rows room (`RowStyle`) and draw the list out by
  as much (`wallRing`).
- What is done a step a frame has a loop of its own, `ui.OnFrame`, made
  with the window and started as there is work (`grabsGo`): the video's
  pictures were stepped after each region made, and asked the next step
  by remaking all (the net saw `grabs` change), a frame of the whole
  window each. Building a card in a list's row came after that step, and
  the grab it asked for waited for the next input (`TestVideoSeenByTheAI`).

## The state in parts, each write said (0.120)

- The app's state is sixteen parts (`state.go`: `inServices` … `inViews`,
  each field of the app's in one, the package's maps of the views in
  `inViews`). A function that writes a part says so at its head, as a
  store's Update does: `defer wrote(inLib | inMap)`. The lines are
  `tools/declwrites`'s, from what each function writes (an assignment,
  ++, delete, clear, & taken, another package's method with a pointer,
  through an interface); run it after a change, and CI's test job runs
  it with `-check`. A function literal says its own: a handler made in
  a view says what it writes as it runs.
- A write through a pointer to a word, a number, a flag or a time (a
  field bound: `bound`, `bind`, `switchRow`, the date picker) says where,
  by hand: `defer wroteAt(v)`, which finds the part by the address. The
  tool fails where one is missing. A method that writes given as a value
  (`a.plat.ShowCapture` as a menu's func) is put in a function literal:
  given, it would write where it is called, which says nothing.
- A write is a handler's (`dirtyParts`: the next nudge prints those
  parts, and a change is a change of theirs, `partGen`) or the views'
  as they are made (`builtParts`: caches, taken in as they are, no
  change; `building`, or `aside` for what runs as the views do: a key,
  the flush's `ui.Flush`, `pre` after the tick). The tick runs as a
  handler (`aside = 0` round it): what it changes is shown.
- A check runs only once nothing is being made (`notMaking`): a function
  says what it wrote as it returns, so one still running, under a part
  being made, has not said it yet.
- What the prints do not go into (`heavy`): another app (`main`: its
  frame count changed every frame, and the map window's app, printing
  it, was remade without end till the tests ran out of memory), the
  map's tree, the history (held by `hist`, a hot field, as well as
  `hists`). What points into the state may be another part's too (memo
  held the library): a write through a pointer adds the parts its type
  is in.
- A field's words are left out of their part's print while a field shows
  them (`owned`: the region's key has them, `wordsOf`); as the field goes
  they are printed again, which `wordsAnew` says as the part's
  (`wroteAt`), and `bound` as it takes them: the 今天 page made anew as
  收集 found the task's title "written and not said".
- The tests fail on what was written and not said (`undeclaredFails`,
  "made: tasks"); the tester takes in what a test itself writes before
  each input (`tester.in`). `MINDMAP_WROTE=<field> go test -run <test> .`
  finds it: at each `wrote` it prints which of the field's own fields
  changed since the one before, and the two places. The app looks once a
  second for what was not said (`safetyNet`), logs it ("状态改了而没有说")
  and takes it in.
- A region follows the parts its view reads, its first argument:
  `region(inMap|inLib|inViews, "sheet-tabs", …)`, made anew as one of
  them changes (`gens`), not at every change of any (`printsGen`, which
  only the live dot counts by now). The tool writes it in too, from what
  the view and all it calls read; what a handler reads is not (an
  argument to an `On…` of MyGo's, `ObserveInput`, `Shortcut`, `Post`…;
  one kept in a struct of the app's or a field, or appended; a branch
  `if !building`, `later`'s), nor what a region in it reads. A function
  called through a field or a variable is what the app sets it to, and a
  parameter what its callers give; one the tool cannot tell (a range's,
  a function given as a value and called with what is not seen) makes
  the region follow every part. `go run ./tools/declwrites -check -why`
  lists those calls; `-why-at file:line` how a region reaches one. Of
  27 regions none follows all now; the tick after a save made 49
  elements and not 423 (`TestActionBudgets`), and the AI's words as they
  come, the sync's steps and a download no longer make the page anew.
  `MINDMAP_WHOLE=1` holds the parts made against the whole made anew.
- A helper that hands its function on through one of its own
  (`fieldEnds`'s `run(esc)`) is read as running it: give it straight to
  the handler (`OnShortcut(…, func() { esc(); touch() })`).
- What a view writes of a signal as it is made, MyGo logs ("writes a
  signal while a component's body, a memo or an effect runs"), and the
  tests now fail on it (`ownedFails`, `tt.OwnedWrites`; the real app's
  log showed four, which no test had looked at). A toast is posted
  (`toasts`: `c.Post`), as a handler's; the signal of a field's words
  (`bound`) and of a flag (`bind`) is a mirror of the app's value, set
  as the view is made when the app changed it, and says so
  (`OwnedWrite()`, as MyGo's editor's `mirror`). MyGo's own is left out
  of the check: `PassThrough(true)` made under the pointer finds the hover
  anew there and then and shows a tooltip (beta.9's `inputmore.go`,
  `tooltip.go`), told at the line of ours that called it
  (`passThroughAt`). Where a write is not known, a copy of MyGo with
  `debug.Stack()` in `reportOwnedWrite` and `go mod edit -replace` shows
  its stack (put `go.mod` back after).

## A click lost to the focus going (0.120.1)

A press that takes the focus from an editor whose focus is in a part's
key (`keepFocus`: `noteIn`, a rich editor's `touch()` as it changes)
makes the part anew between the press and the release: the release is
on a new button, and the click is lost. 完成 of a note's popover on the
canvas did nothing so, while Escape and ⌘↩ closed it. What is pressed
by an editor to act on it, or to close it, is `KeepFocus()` (the
popover's head and 完成, 发送, the offers of [[): the focus stays and
nothing is made anew. A test of such a key presses and lets go frames
apart (`tt.PressButton`, `tt.Frame`, `tt.ReleaseButton`): `tt.Click`
does both in one, and found nothing (`TestTaskCheckAndNotePopover`).
