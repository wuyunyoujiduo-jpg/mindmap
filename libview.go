package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// libraryView is the library in the main area: a field to keep text and
// links, the filters, the clips found, and the clip chosen.
func (a *app) libraryView() {
	l := a.lib
	root := ui.Column().Key("library").Style(style.Grow(1)).Label("收集")
	// TODO(mygo 1.0): DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })
	if files := root.DroppedFiles(); len(files) > 0 {
		a.later(func() { a.dropClips(files) })
	}
	sel := l.Find(a.libSel)
	if wide := l.Find(a.collect.wide); wide != nil && wide == sel && !narrowLayout && wideKind(wide) {
		// The clip written in a wide column, in the place of the wall.
		root.Children(func() { a.clipWide(wide) })
		a.libraryDialogs()
		return
	}
	a.collect.wide = ""
	root.Children(func() {
		// One calm column in the middle of the page; with a clip chosen, the
		// list and, beside it, the clip, the page's height.
		ui.Row().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
			ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(func() {
				// The wall takes the room there is: more columns in a wide window.
				pageColumn("lib-column", true).Style(style.MaxWidth(100000)).Children(func() { a.libraryColumn() })
			})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if a.growShown() {
				// A branch being grown of the tag chosen, in the clip's place.
				sheet("grow-sheet", 420, a.closeGrow, func() {
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					ui.ScrollView().Key("grow:"+a.collect.grow.tag).Style(style.Grow(1), style.Basis(0), style.Gap(12)).Style(style.Padding(18, 18, 24)).Children(func() {
						a.growSheet()
					})
				})
			} else if sel != nil {
				// The clip chosen, in a column at the page's right.
				sheet("clip-sheet", 420, func() { a.libSel = "" }, func() {
					// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
					ui.ScrollView().Key("clip-detail:"+sel.ID).Style(style.Grow(1), style.Basis(0), style.Gap(12)).Style(style.Padding(14, 18, 20)).Children(func() {
						a.clipDetail(sel)
					})
				})
			}
		})
	})
	a.libraryDialogs()
}

// libraryColumn is the library but the clip chosen: its heading, the line
// to keep something, the filters and the clips found.
func (a *app) libraryColumn() {
	c := ui.Current()
	l := a.lib
	func() {
		memos := 0
		for _, cl := range l.Clips {
			if ofKind(cl, kindMemos) {
				memos++
			}
		}
		// Its head says what is shown: all of it, in figures, or what the
		// left column and the search narrow it to, and how many that leaves.
		sub, figs := "随记和资料", []figure{{len(l.Clips), "条"}, {memos, "条随记"}, {len(l.Unorganized()), "条未整理"}}
		if len(a.libFilters()) > 0 { // the conditions are chips under the head, each with its ✕
			sub, figs = "", []figure{{len(a.libHits()), "条符合"}}
		}
		// The room the wall has, as clipWall works it out: with a clip
		// chosen in a small window, the search goes under the name.
		// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
		w, _ := c.Size()
		room := w - 12 - 56 - 20
		if a.sideShown() {
			room -= sideWidthOf
		}
		if a.lib.Find(a.libSel) != nil || a.collect.grow.tag != "" {
			room -= sheetTakes("clip-sheet", 420)
		}
		pageHeadOver("lib-head", "收集", sub, figs, func() {
			a.growKey() // with a tag chosen: its clips grown into a branch of a map (grow.go)
			// What is being organized and indexed is told in cards at the
			// window's top right (jobsView), and on the clip itself.
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if n := len(l.Broken); n > 0 {
				ui.Textf("%d 条资料的文件损坏", n).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.NoWrap(true)).
					Tooltip("这些文件无法读取，已跳过：.library/clips/ 下的 " + strings.Join(l.Broken, "、"))
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if a.embedErr != "" {
				ui.Text("语义检索不可用").Style(style.FontSize(12), style.TextColor(style.Palette.Warning), style.NoWrap(true)).Tooltip(a.embedErr + "（在设置里检查向量模型）")
			}
			width := float32(200)
			if narrowLayout { // the page's width, under the head (pageHead)
				// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
				w, _ := c.Size()
				width = w - 2*pagePad()
			}
			search := searchBox("lib-search", &a.libQuery, "搜索资料", "搜索收集", "按标题、内容、摘要、标签和关键词查找资料", width)
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			if a.libQuery != "" && search.Shortcut(0, ui.KeyEscape) {
				a.libQuery = ""
			}
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if search.Changed() {
				a.libQueryAt = a.now()
			}
			a.searchQueryVector()
		}, room < 520)
		a.pluginBanner()
		if narrowLayout {
			a.phoneKinds()
		}
		a.clipFilters()
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.libErr != "" {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Row().Style(style.Padding(0, 0, 6)).Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text(a.libErr).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.Grow(1))
				// TODO(mygo 1.0): this handler changes a.libErr, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				ui.Link("知道了", "").Style(style.FontSize(12)).OnClick(func() {
					a.libErr = ""
				})
			})
		}
		a.clipPlaceBar()
		hits := a.libHits()
		ui.Row().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(hits) == 0 {
				// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
				ui.Column().Style(style.Grow(1), style.Basis(0)).Style(style.Padding(8, 0, 16)).Children(func() {
					icon, title := "lightbulb", "还没有资料"
					msg := "在上面记点什么、粘贴链接，或把图片和文件拖进来。\n在任何应用里复制内容后按 " + keyLabel(a.clipKey()) + "，也能直接存到收集。"
					if narrowLayout {
						msg = "在下面记一条随记，或者贴一个链接、一张图片。"
					}
					var clear func()
					if len(l.Clips) > 0 || a.libKind == kindMaps {
						icon, title, msg = "search", "没有符合条件的资料", "换一个分类或标签，或者清掉搜索的词。"
						if fs := a.libFilters(); len(fs) > 0 { // which conditions, and the way out of them
							title = "没有符合「" + a.libFilterWords() + "」的资料"
							msg = "点上面某个条件的 ✕ 去掉它，或者全部清除。"
							if len(fs) > 1 {
								msg = "这几个条件是同时生效的。" + msg
							}
							clear = a.clearLibFilters
						}
					}
					if a.libReview != reviewOff {
						icon, title, msg = "history", "还没有可以回顾的", "一周以前的随记会在这里，每天换几条。"
					}
					var act func()
					if clear != nil && a.libReview == reviewOff {
						act = func() {
							textKey("全部清除", "清除全部筛选", "回到全部").OnClick(func() {
								clear()
							})
						}
					}
					emptyState("wall", icon, title, msg, act)
				})
			} else {
				a.clipWall(hits)
			}
		})
	}()
}

// wallStep is how many clips the wall shows at first, and more at a time.
const wallStep = 60

// clipWall is the wall of cards: three columns, one beside a clip chosen,
// each card as tall as what it says and put in the column that is
// shortest, as notes pinned to a wall are, so that a short note leaves no
// hole under it. The newest are at the top, read across.
func (a *app) clipWall(hits []library.Hit) {
	// As many columns as the room has, each about a card wide: three in
	// an ordinary window, five on a large screen, one or more beside a
	// clip chosen. A card is never stretched across a wide window.
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	w, _ := c.Size()
	room := w - 12 - 56 - 20
	if a.sideShown() {
		room -= sideWidthOf
	}
	if a.lib.Find(a.libSel) != nil || a.collect.grow.tag != "" {
		room -= sheetTakes("clip-sheet", 420)
	}
	cols := min(max(int(room/300), 1), 6)
	gap := float32(12)
	if narrowLayout { // two narrow columns on a phone, as flomo's and the draft's
		cols, gap = 2, 10
	}
	// More of them shown is of the wall as it was narrowed then: narrowed
	// anew, it begins at its first cards again (it never did, and a wall
	// once read to its end built every card of each one after it).
	if of := (wallOf{a.lib, a.libQuery, a.libKind, a.libCat, a.libTag, a.libDay, a.libReview, a.libWalk}); a.collect.wallOf != of {
		a.collect.wallOf, a.wallShown = of, 0
	}
	shown := min(len(hits), max(a.wallShown, wallStep))
	tall := make([]float32, cols)
	in := make([][]*library.Clip, cols)
	tops := make([][]float32, cols) // where each card of a column begins, as guessed
	for _, h := range hits[:shown] {
		k := 0
		for j := range tall {
			if tall[j] < tall[k] {
				k = j
			}
		}
		in[k] = append(in[k], h.Clip)
		tops[k] = append(tops[k], tall[k])
		tall[k] += clipTall(h.Clip, cols) + 8
	}
	// The arrows go where they point on the wall: up and down its column,
	// left and right to the card beside, the one whose top is nearest; the
	// details follow. Not while something is written in.
	if !a.barOpen && !c.FocusTakesText() && shown > 0 {
		dx, dy := 0, 0
		// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
		switch {
		case c.Shortcut(0, ui.KeyDown):
			dy = 1
		case c.Shortcut(0, ui.KeyUp):
			dy = -1
		case c.Shortcut(0, ui.KeyRight):
			dx = 1
		case c.Shortcut(0, ui.KeyLeft):
			dx = -1
		}
		if dx != 0 || dy != 0 {
			col, row := -1, -1
			for k := range in {
				for r, cl := range in[k] {
					if cl.ID == a.libSel {
						col, row = k, r
					}
				}
			}
			switch {
			case col < 0: // none chosen: the first
				col, row = 0, 0
			case dy != 0:
				row = min(max(row+dy, 0), len(in[col])-1)
			default:
				to := col + dx
				for to >= 0 && to < cols && len(in[to]) == 0 {
					to += dx
				}
				if to >= 0 && to < cols {
					y, near := tops[col][row], 0
					for r, top := range tops[to] {
						if abs32(top-y) < abs32(tops[to][near]-y) {
							near = r
						}
					}
					col, row = to, near
				}
			}
			if len(in[col]) > 0 {
				a.libSel, a.libTagText = in[col][row].ID, ""
				a.libReveal = a.libSel
			}
		}
	}
	ui.ScrollView().Key(fmt.Sprint("clips:", cols)).Style(style.Grow(1), style.Basis(0)).Children(func() {
		// The cards stand apart on the page, each told by a hairline: with
		// columns of uneven ends one gray ground under them all showed as
		// holes, and the user asked for them apart.
		ui.Row().Key("ground").Style(style.Padding(2, 1), style.Gap(gap), style.Align(style.Start), style.Width(style.Fill)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for k := range cols {
				ui.Column().Key(k).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Gap(gap)).Children(func() {
					for _, clip := range in[k] {
						if clip.Kind == kindMap {
							ui.Box().Key(clip.ID).Style(style.Width(style.Fill)).Children(func() { a.mapRow(clip) })
						} else {
							// TODO(mygo 1.0): clipRow no longer takes a context: give the key to the element it makes with .Key
							a.clipRow(clip)
						}
					}
				})
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if rest := len(hits) - shown; rest > 0 {
			// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
			ui.Column().Style(style.Padding(12, 0, 4)).Style(style.Align(style.Center), style.Width(style.Fill)).Children(func() {
				// TODO(mygo 1.0): this handler changes a.wallShown, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				textKey(fmt.Sprintf("再显示 %d 条", min(rest, wallStep)), "再显示", "还有 "+fmt.Sprint(rest)+" 条").OnClick(func() {
					a.wallShown = shown + wallStep
				})
			})
		}
		ui.Box().Style(style.Height(24))
	})
}

// clipTall is about how tall a clip's card is on a wall of cols columns:
// enough to tell which column is shortest.
func clipTall(clip *library.Clip, cols int) float32 {
	per := 24 // the characters of a line
	if cols == 1 {
		per = 44
	}
	// Up to most lines, and no more of the text read than fills them: the
	// whole of every text was cut into lines and made runes at each
	// frame, to count seven of them.
	lines := func(s string, most int) float32 {
		n := 0
		for s = strings.TrimSpace(s); n < most; {
			line, rest, more := strings.Cut(s, "\n")
			n += 1 + utf8.RuneCountInString(firstRunes(line, (most-n)*per))/per
			if !more {
				break
			}
			s = rest
		}
		return float32(min(n, most))
	}
	if isMemo(clip) {
		return 32 + lines(clip.Text, 7)*24 + 34
	}
	h := float32(32 + 24 + 34)
	if clip.Kind == library.KindImage || isVideo(clip) {
		h += 120
	}
	if sub := cmpOr(cmpOr(cmpOr(clip.Desc, clip.Summary), cmpOr(clip.Note, clip.Text)), clip.URL); sub != "" {
		h += lines(sub, 3) * 22
	}
	return h
}

// libraryDialogs are the library's questions.
func (a *app) libraryDialogs() {
	// Deleted, it goes to the trash with 撤销 (deleteClipUndoably): the
	// links are what is asked about.
	gone := fmt.Sprintf("它挂在 %d 个主题上，删除后这些链接会失效。删除后可以撤销。", len(a.clipBacklinks(a.libSel)))
	// What nothing links to goes at once, with a way back; what a topic
	// links to is asked about first, for the links would break.
	if a.libConfirm && len(a.clipBacklinks(a.libSel)) == 0 {
		a.libConfirm = false
		a.deleteClipUndoably(a.libSel)
		return
	}
	// TODO(mygo 1.0): ui.AlertDialog takes a signal in 1.0, not a pointer: keep a.libConfirm in a *ui.Signal and pass it
	// TODO(mygo 1.0): ui.AlertDialog returns nothing in 1.0: each button is a ui.AlertButton{Label, Destructive, OnClick} that runs what it does; Escape closes the alert, running none
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch ui.AlertDialog(&a.libConfirm, "删除这条资料？", gone, "取消", "删除") {
	case 1:
		a.deleteClipUndoably(a.libSel)
	}
}

// deleteClipUndoably deletes a clip and says so, with the way to take it
// back.
func (a *app) deleteClipUndoably(id string) {
	a.closeVideos(id)
	taken, err := a.lib.Trash(id, a.now())
	if err != nil {
		a.libFail(err.Error())
		return
	}
	a.noteLibraryWrite()
	a.clipGone(id)
	if a.libSel == id {
		a.libSel = ""
	}
	a.emptyTrashLater()
	a.tellUndo("已删除", func() {
		// Into the library as it is now: read again since, as after a
		// sync, the one the clip was taken from is no longer shown.
		if err := a.lib.PutBack(taken); err != nil {
			a.tell("没能恢复：" + err.Error())
			return
		}
		a.noteLibraryWrite()
	})
}

// trashLife is how long the file of a clip deleted waits in the library's
// trash to be taken back: longer than the toast that offers it shows.
const trashLife = 10 * time.Minute

// emptyTrashLater clears the trash, once what was just put there has
// waited its time, of what has: the room a large file took is given back
// without the app being left first.
func (a *app) emptyTrashLater() {
	if a.post == nil {
		return // no window: cleared as a library is next opened
	}
	post := a.post
	time.AfterFunc(trashLife+time.Second, func() {
		post(func() {
			if a.lib != nil {
				a.lib.EmptyTrash(a.now().Add(-trashLife))
			}
		})
	})
}

// collectState is more of what 收集 holds from a frame to the next.
type collectState struct {
	// The category of the clip catFor, as it is typed in its details.
	catFor, catText string
	// The pictures read (thumbs.go).
	pics pictures
	// What the wall was narrowed to when more of it was asked for.
	wallOf wallOf
	// What was worked out of a text the details show, by what it is of,
	// kept while the text is the same (same).
	sames map[string]sameAs
	// What was typed in a clip's details and is not kept yet (typed.go).
	typed typed
	// The maps as they were when what is worked out of them was
	// (mapsState), the thoughts' links (refs.go) and the material of the
	// open map.
	maps     mapsSeen
	thoughts thoughtsLinks
	material mapMaterial
	// The thoughts that name the clip shown, and those it names.
	mentions mentions
	// How many clips are of each kind (side.go).
	kinds kindsCounted
	// The files being copied into the library (clips.go).
	adding adding
	// What [[ offers, for a part typed (wikilinks.go).
	offers offersMade
	// The run of making the clips' vectors (libmore.go).
	embed embedRun
	// The plugin as it is installed, looked at once in a while (plugin.go).
	plugin pluginHere
	// A branch of a map being grown of a tag's clips (grow.go).
	grow growState
	// The clip written in the wide column (clipWide), by its ID.
	wide string
}

// wallOf is what the wall is narrowed to.
type wallOf struct {
	lib          *library.Library
	query        string
	kind         int
	cat, tag     string
	day          time.Time
	review, walk int
}

// A sameAs is what was worked out of a text, with the text.
type sameAs struct {
	of  string
	out any
}

// same is what work makes of a text, worked out once while the text is
// the same: for what the details of a clip show of a text at every frame
// that is not the clip's own words (what was typed, a part opened). The
// text is compared each time, which costs nothing while it is the same
// string and the length of it when it is another alike; so what is kept
// is never of other words than those shown.
func (a *app) same(key, of string, work func() any) any {
	if s, ok := a.collect.sames[key]; ok && s.of == of {
		return s.out
	}
	if a.collect.sames == nil {
		a.collect.sames = map[string]sameAs{}
	}
	out := work()
	a.collect.sames[key] = sameAs{of, out}
	return out
}

// firstRunes is the first n characters of s.
func firstRunes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	i := 0
	for at := range s {
		if i == n {
			return s[:at]
		}
		i++
	}
	return s
}

// A cardLook is what a clip's card shows of its words: its name, and its
// text, or the line under its name, cut to what a card holds, its secrets
// in dots, about what is searched for. Worked out once for the clip's
// words and what is searched (Clip.Once): drawn at every frame, the cards
// of a wall had the rules of a secret tried on the whole of every text
// each time, most of a frame of 收集.
type cardLook struct{ label, body string }

// cardFor is what a card is worked out for beside the clip's words.
type cardFor struct{ query string }

func cardOf(clip *library.Clip, query string) *cardLook {
	return clip.Once(cardFor{query}, func() any {
		look := &cardLook{label: clip.Label()}
		if isMemo(clip) {
			text := clip.Masked(library.PartText)
			if cut := firstRunes(text, 600); len(cut) < len(text) {
				text = cut + "…"
			}
			look.body = library.Excerpt(text, query, 400)
			return look
		}
		var sub string
		switch {
		case clip.Desc != "":
			sub = clip.Masked(library.PartDesc)
		case summaryShown(clip): // as the details show it
			sub = clip.Masked(library.PartSummary)
		case clip.Note != "":
			sub = clip.Masked(library.PartNote)
		case clip.Text != "":
			sub = clip.Masked(library.PartText)
		default:
			sub = library.Mask(clip.URL)
		}
		if clip.Title == "" && !strings.HasSuffix(look.label, "…") && strings.TrimSpace(sub) == look.label {
			sub = "" // the label says it all
		}
		if sub != "" {
			look.body = library.Excerpt(firstRunes(sub, 3000), query, 140)
		}
		return look
	}).(*cardLook)
}

// collectShown tells whether 收集's page shows.
func (a *app) collectShown() bool {
	return a.libOpen && !a.projOpen && !a.skillsOpen && !a.tasks.open
}

// libFail says what went wrong with a thing collected where it is looked
// at: on 收集's page in the line under its head, which stays till it is
// read; on any other page in a toast. Kept for 收集's page alone, what
// failed on 今天 or on a map was said where nobody was looking.
func (a *app) libFail(msg string) {
	if a.collectShown() {
		a.libErr = msg
		return
	}
	a.tell(msg)
}

// libHits are the clips the search and the filters find.
func (a *app) libHits() []library.Hit {
	e := a.embedder()
	q := strings.TrimSpace(a.libQuery)
	a.mapClips()
	k := libHitsKey{a.libQuery, a.libKind, a.libCat, a.libTag, a.lib, a.lib.Version, e.Name(), a.qvecs[q] != nil, a.mapClipsSig, a.libDay,
		a.libReview, a.libWalk, today(a.now())}
	if a.libHitsFor == k {
		return a.libHitsList
	}
	a.libHitsFor, a.libHitsList = k, a.searchClips()
	return a.libHitsList
}

// libHitsKey is what the clips found depend on.
type libHitsKey struct {
	query    string
	kind     int
	cat, tag string
	lib      *library.Library
	version  int
	model    string
	vector   bool
	maps     string // the maps' state (mapClips)
	day      time.Time
	review   int // the way of looking back, its turn and its day
	walk     int
	today    time.Time
}

func (a *app) searchClips() []library.Hit {
	if a.libReview != reviewOff { // looking back: a few old notes, whatever is filtered
		var hits []library.Hit
		for _, c := range a.reviewClips() {
			hits = append(hits, library.Hit{Clip: c})
		}
		return hits
	}
	keep := func(c *library.Clip) bool {
		switch {
		case !ofKind(c, a.libKind):
			return false
		case !a.libDay.IsZero() && !sameDay(dayOf(c).In(a.libDay.Location()), a.libDay):
			return false
		case c.Kind == kindMap && (a.libCat == "-" || a.libCat == "★"):
			return false
		case a.libCat == "-" && !c.NeedsOrganizing():
			return false
		case a.libCat == "★" && !c.Starred:
			return false
		case a.libCat == secretCat && (c.Kind == kindMap || !c.Secret()):
			return false
		case a.libCat != "" && a.libCat != secretCat && a.libCat != "-" && a.libCat != "★" && c.Category != a.libCat:
			return false
		case a.libTag != "" && !slices.Contains(c.Tags, a.libTag):
			return false
		}
		return true
	}
	if a.libKind == kindMaps {
		return a.searchMaps(a.libQuery, keep)
	}
	var hits []library.Hit
	if e := a.embedder(); e.On() {
		hits = a.lib.SearchBoth(a.libQuery, a.qvecs[strings.TrimSpace(a.libQuery)], e.Name(), keep)
	} else {
		hits = a.lib.Search(a.libQuery, keep)
	}
	// The maps are not material: the sidebar, 今天 and ⌘K have them.
	return hits
}

// dropClips keeps files dropped on the library: each of them, one that
// cannot be kept not stopping those after it, and how many could not is
// said.
func (a *app) dropClips(files []string) {
	a.keepFiles(files, "拖入", func(clips []*library.Clip, failed int, err error) {
		if n := len(clips); n > 0 {
			a.libSel = clips[n-1].ID
		}
		if failed > 0 {
			a.libFail(filesFailed(failed, len(clips), err))
		}
	})
}

// clipFilters are what the wall is narrowed by: the kinds, with the ways
// to look back beside them; then the tags, the most used first.
func (a *app) clipFilters() {
	c := ui.Current()
	t := c.Theme()
	// Which kind and which tag show is chosen in the left column (libSide);
	// here, what narrows further, and how many are found.
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Row().Key("lib-tags").Style(style.Padding(2, 0, 8)).Style(style.MinHeight(40), style.Gap(6), style.Wrap(true), style.GapY(6), style.Align(style.Center)).Children(func() {
		chip := func(key, label string) bool {
			// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			b := ui.Box().Key("cat:"+key).Style(style.Height(26), style.Padding(0, 10), style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
				Accent.Alpha(0.12))).Label(label).
				Transition(easeLook)
			b.Children(func() {
				// TODO(mygo 1.0): .TextColor(t.Accent.MixOklab(t.Text, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(label).Style(style.FontSize(textCaption), style.FontWeight(700), style.TextColor(t.Accent.MixOklab(t.Text, 0.3)), style.NoWrap(true))
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			return b.Clicked()
		}
		if a.libReview != reviewOff {
			name := map[int]string{reviewDaily: "每日回顾", reviewWalk: "随机漫步"}[a.libReview]
			if chip("review", name+" ✕") {
				a.libReview = reviewOff
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if a.libReview == reviewWalk && softButton("换一条", "再随机看一条").Clicked() {
				a.libWalk++
			}
			return
		}
		// Each condition a chip with its own ✕, which takes off that one;
		// with more than one, the way out of them all after them.
		fs := a.libFilters()
		for _, f := range fs {
			if filterChip(f.word) {
				a.later(f.clear)
			}
		}
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if len(fs) > 1 && textLink("全部清除", "清除筛选").Clicked() {
			a.later(a.clearLibFilters)
		}
		a.vaultState()
		ui.Spacer()
		a.materialBar()
	})
}

func kindIcon(kind string) icon {
	switch kind {
	case library.KindLink:
		return iconLink
	case library.KindImage:
		return iconImage
	case library.KindFile:
		return iconFile
	}
	return iconText
}

// clipRow is a clip in the list.
func (a *app) clipRow(clip *library.Clip) {
	c := ui.Current()
	t := c.Theme()
	memo := isMemo(clip)
	kcol := clipColor(clip.Kind)
	look := cardOf(clip, a.libQuery)
	row := ui.Column().Style(style.Width(style.Fill), style.Padding(16, 18), style.Gap(12), style.Radius(radiusCard), style.Cursor(style.CursorPointer)).
		Label("资料 " + look.label).Drag(clipDrag{clip.ID}).
		// With its words too, so that it reaches a map open in a window
		// of its own (MyGo gives the value to the typed drops of the
		// process's other windows), and another app as text.
		DragData(transfer.TextData(look.label))
	// A white card, as all are: a note is its text, the others have their
	// kind's icon by their title.
	wallCard(row, t)
	if a.libSel == clip.ID {
		chosenCard(row, t)
		if a.libReveal == clip.ID { // gone to by the keyboard
			// TODO(mygo 1.0): .ScrollIntoView takes ui.ScrollIntoViewOptions{Align: …} in 1.0 (zero: as little as shows it) and returns nothing
			row.ScrollIntoView()
			a.libReveal = ""
		}
	}
	// TODO(mygo 1.0): this handler changes a.libSel, a.libTagText, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	row.OnClick(func() {
		if a.libSel == clip.ID {
			a.libSel = ""
		} else {
			a.libSel, a.libTagText = clip.ID, ""
		}
	})
	row.ContextMenu(func(m *ui.Menu) { a.clipMenu(m, clip) })
	row.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if memo {
			ui.Column().Style(style.Gap(6), style.Width(style.Fill)).PassThrough(true).Children(func() {
				a.noteText(look.body, 15, 7)
			})
		} else {
			ui.Row().Style(style.Gap(10), style.Align(style.Center)).PassThrough(true).Children(func() {
				glyph(kindTile(clip.Kind), 16, style.Palette.TextMuted)
				ui.Text(look.label).Style(style.FontSize(14), style.FontWeight(700), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.MaxLines(2))
				if clip.Starred {
					glyph(iconStarFilled, 12, style.Palette.Warning)
				}
			})
			if isVideo(clip) {
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				a.videoCard(clip, row.Hovered())
			}
			if clip.Kind == library.KindImage {
				// Its picture small, read away from the window's work; a
				// pale block in its room until it is.
				if b, loading := a.cardPicture(a.lib.FilePath(clip)); b != nil {
					ui.Image(b).Fit(ui.Cover).Style(style.Height(110), style.Width(style.Fill), style.Radius(8)).PassThrough(true)
				} else if loading {
					ui.Box().Key("picture-loading").Style(style.Height(110), style.Width(style.Fill), style.Radius(8), style.Background(blockFill(t))).PassThrough(true)
				}
			}
			if look.body != "" {
				ui.Text(look.body).Style(style.FontSize(textBody), style.LineHeight(1.55), style.TextColor(style.Palette.TextMuted), style.MaxLines(3)).PassThrough(true)
			}
		}
		a.clipPlaceLine(clip)
		ui.Row().Style(style.Gap(6), style.Wrap(true), style.GapY(4), style.Align(style.Center)).Children(func() {
			_, ink := tinted(t, kcol)
			kind := clipKindLabel(clip)
			if memo {
				kind = "随记"
			}
			mapDot(kcol, 6)
			// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(kind).Style(style.FontSize(textCaption), style.FontWeight(700), style.TextColor(ink), style.NoWrap(true))
			ui.Text(clip.Created.Format("1/2 15:04")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true))
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, tag := range clip.Tags {
				if i == 3 {
					break
				}
				b := ui.Text("#"+tag).Key("t"+tag).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true), style.Cursor(style.CursorPointer))
				// TODO(mygo 1.0): this handler changes a.libTag, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					a.libTag = tag
				})
			}
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if s, ok := a.libStatus[clip.ID]; ok {
				col := style.Palette.TextMuted
				if strings.Contains(s, "失败") {
					col = style.Palette.Danger
				}
				ui.Text(s).Style(style.FontSize(textCaption), style.TextColor(col), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
			}
			// The map it is on, by its color.
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if back := a.clipBacklinks(clip.ID); len(back) > 0 {
				ui.Spacer()
				ui.Row().Style(style.Gap(5), style.Align(style.Center), style.Shrink(1), style.MinWidth(0)).Children(func() {
					mapDot(a.mapColor(back[0].path), 7)
					ui.Text("在 "+mapName(back[0].path)).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
				})
			}
		})
	})
}

// clipColor is the color of a kind of clip: amber notes, blue links,
// rose pictures, green documents.
func clipColor(kind string) style.Color {
	switch kind {
	case library.KindText:
		return style.Hex("#E8A13A")
	case library.KindLink:
		return style.Hex("#3B8FE0")
	case library.KindImage:
		return style.Hex("#D95C8C")
	}
	return style.Hex("#3DAA7D")
}

// clipMenu is the menu of a clip.
func (a *app) clipMenu(m *ui.Menu, clip *library.Clip) {
	// In parts, as the topics' menu: opening it, where it goes, copying
	// it, and deleting it apart at the foot. Twelve rows in one list were
	// too many to read, the user found.
	if clip.URL != "" && m.Item("打开链接").Chosen() {
		a.plat.OpenURL(clip.URL)
	}
	if p := a.lib.FilePath(clip); p != "" && m.Item("打开文件").Chosen() {
		a.plat.OpenPath(p)
	}
	star := "加星标"
	if clip.Starred {
		star = "取消星标"
	}
	if m.Item(star).Chosen() {
		clip.Starred = !clip.Starred
		a.saveClip(clip)
	}
	// A password that nothing tells from a word: the whole of it sealed.
	// It is here with no second password set too, and leads to setting
	// one: looked for here, it was not to be found (the user asked how).
	if clip.Kind == library.KindText || clip.Kind == library.KindLink {
		switch {
		case clip.Locked && a.vault.On():
			if m.Item("取消整条加密").Chosen() {
				a.later(func() { a.lockWhole(clip, false) })
			}
		case a.vault.On():
			if m.Item("整条加密").Chosen() {
				a.later(func() { a.lockWhole(clip, true) })
			}
		default:
			if m.Item("整条加密…").Chosen() {
				a.later(func() { a.askVault(askSetup, func() { a.lockWhole(clip, true) }) })
			}
		}
	}
	m.Separator()
	if a.doc != nil && m.Item("加到当前导图").Chosen() {
		a.clipIntoMap(clip)
	}
	// To be put on a map later: it waits on 今天 till then. Not asked of
	// every clip: one is at home here.
	switch {
	case clip.Kind == kindMap:
	case clip.ToPlace:
		if m.Item("不用归位了").Chosen() {
			a.later(func() { clip.ToPlace = false; a.saveClip(clip) })
		}
	case len(a.clipBacklinks(clip.ID)) == 0:
		if m.Item("标为待归位").Chosen() {
			a.later(func() { a.markToPlace(clip) })
		}
	}
	if m.Item("转成任务").Chosen() {
		a.later(func() { a.clipToTask(clip) })
	}
	m.Separator()
	m.Submenu("复制", func(m *ui.Menu) {
		if m.Item("复制内容").Chosen() {
			a.later(func() { a.copyClip(clip) })
		}
		if m.Item("复制资料链接").Chosen() {
			a.plat.CopyText(clipScheme + clip.ID)
			a.tell("已复制，可以粘贴到主题的链接里")
		}
		if m.Item("生成分享卡片…").Chosen() {
			a.openCard(clip)
		}
	})
	if m.Item("问 AI").Chosen() {
		a.libSel, a.aiOpen = clip.ID, true
	}
	if m.Item("AI 重新整理").Disabled(providerKey(a.cfg) == "").Chosen() {
		a.organizeClip(clip.ID)
	}
	m.Separator()
	if m.Item("删除").Chosen() {
		a.libSel, a.libConfirm = clip.ID, true
	}
}

// clipCopyText is what copying a clip puts on the clipboard.
func clipCopyText(c *library.Clip) string {
	var parts []string
	for _, s := range []string{c.Title, c.URL, c.Note, c.Text} {
		if s = strings.TrimSpace(s); s != "" && !slices.Contains(parts, s) {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, "\n\n")
}

func (a *app) saveClip(c *library.Clip) {
	delete(a.collect.typed.ids, c.ID) // what was typed in it is kept with the rest
	if err := a.lib.Save(c, a.now()); err != nil {
		a.libFail("没有存下：" + err.Error())
	}
	a.noteLibraryWrite()
}

// clipIntoMap adds a clip to the open map and shows it there.
func (a *app) clipIntoMap(clip *library.Clip) {
	if err := a.clipToMap(clip); err != nil {
		a.libFail(err.Error())
		return
	}
	a.libOpen = false
	a.reveal = true
}

// clipDetail shows and edits the clip chosen, as a page to read: its
// title and line large and edited in place, its properties in rows, what
// the AI made of it in a card of its own, and the user's note in another.
func (a *app) clipDetail(clip *library.Clip) {
	c := ui.Current()
	t := c.Theme()
	// The bar: what it is and when, and what to do with it.
	ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
		tile(kindTile(clip.Kind), clipColor(clip.Kind), 22)
		kind := clipKindLabel(clip)
		if isMemo(clip) {
			kind = "随记" // as its card says
		}
		// TODO(mygo 1.0): .TextColor(clipColor(clip.Kind)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(kind).Style(style.FontSize(textCaption), style.FontWeight(style.Bold), style.TextColor(clipColor(clip.Kind)), style.NoWrap(true), style.Margin(0, 0, 0, 4))
		ui.Text(cmpOr(clip.Source, "手动")+" · "+clip.Created.Format("2006-01-02 15:04")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.
			TextMuted), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Margin(0, 0, 0, 4))
		star := iconStar
		if clip.Starred {
			star = iconStarFilled
		}
		// TODO(mygo 1.0): this handler changes clip.Starred, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		iconButton(star, "星标", map[bool]string{true: "取消星标", false: "加星标"}[clip.Starred], 28, true).OnClick(func() {
			clip.Starred = !clip.Starred
			a.saveClip(clip)
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if !narrowLayout && wideKind(clip) && iconButton(iconExpand, "展开写", "展开写：在宽栏里写", 28, true).Clicked() {
			a.collect.wide = clip.ID
		}
		iconButton(iconShare, "分享卡片", "生成分享卡片", 28, true).OnClick(func() {
			a.openCard(clip)
		})
		iconButton(iconMore, "资料菜单", "更多", 28, true).Menu(func(m *ui.Menu) { a.clipMenu(m, clip) })
		// TODO(mygo 1.0): c.Shortcut is gone: use ui.Shortcut(mods, key, func() { … })
		esc := !a.barOpen && a.videoBig == "" && !a.richOffering() && c.Shortcut(0, ui.KeyEscape) // the video larger closes first, the offers at the caret go first
		if esc && c.FocusTakesText() {                                                            // out of the field first; the next closes
			esc, a.escLeave = false, true
		}
		a.escRest()
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if !narrowLayout && iconButton(iconClose, "关闭详情", "关闭", 28, true).Clicked() || esc { // a phone's is ‹ 收集
			a.libSel = ""
		}
	})
	status, failed := a.libStatus[clip.ID], strings.Contains(a.libStatus[clip.ID], "失败")
	// What is being read or written shows in its own part below (AI 整理),
	// in the shape of what will come: nothing above the title, which would
	// push the page down and back.
	working := status != "" && !failed

	// The title and the line saying what it is, large, edited in place.
	// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
	ui.Column().Style(style.Gap(2)).Style(style.Margin(4, -6, 0)).Children(func() {
		// A part with a secret in it is in dots, and not written in, till
		// the secrets are asked for (fieldText).
		a.lineField(t, clip, "title", clip.Title, func(title *string) ui.Element {
			if narrowLayout { // a long title wraps on a phone, cut at its side on one line
				lines := 1
				if *title == "" { // what stands for it, which grows no field: as many lines as it takes, about
					// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
					w, _ := c.Size()
					lines = min(4, 1+len([]rune(clip.Label()))*int(textHeadline)/int(max(w-2*pagePad()-20, 100)))
				}
				// TODO(mygo 1.0): inlineArea no longer takes a context: give the key to the element it makes with .Key
				return inlineArea(title, textHeadline, lines, 4, wordsLabel(clip), "资料标题").Style(style.FontWeight(700), style.LineHeight(1.3))
			}
			// TODO(mygo 1.0): inlineInput no longer takes a context: give the key to the element it makes with .Key
			return inlineInput(title, textHeadline, true, wordsLabel(clip), "资料标题")
		}, func(title string) {
			title = strings.ReplaceAll(title, "\n", " ") // a title is one line, wrapped or not
			clip.Title = title
			a.clipTyped(clip, "title") // kept when the typing pauses (collecttyped.go)
			a.fieldTyped(clip, "title", title, clip.Title)
		})
		a.lineField(t, clip, "desc", clip.Desc, func(desc *string) ui.Element {
			// TODO(mygo 1.0): inlineArea no longer takes a context: give the key to the element it makes with .Key
			return inlineArea(desc, textBody, 1, 4, "加一句说明，说清这是什么（AI 整理时自动生成）", "资料说明").Style(style.TextColor(style.Palette.TextMuted))
		}, func(desc string) {
			clip.Desc = desc
			a.clipTyped(clip, "desc")
			a.fieldTyped(clip, "desc", desc, clip.Desc)
		})
	})

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if clip.Kind == library.KindImage {
		// Whole, once read; a small one of it meanwhile, of the same shape
		// (its card's is cut to the card's).
		b, _ := a.filePicture(a.lib.FilePath(clip), false)
		if b == nil {
			b, _ = a.filePicture(a.lib.FilePath(clip), true)
		}
		if b != nil {
			w, h := b.Size()
			k := min(1, 420/float32(max(w, 1)), 320/float32(max(h, 1)))
			img := ui.Image(b).Fit(ui.Contain).Style(style.Width(float32(w)*k), style.Height(float32(h)*k)).Style(style.Radius(10), style.Cursor(style.CursorPointer)).Tooltip("用默认应用打开")
			img.OnClick(func() {
				a.plat.OpenPath(a.lib.FilePath(clip))
			})
		}
	}

	if isVideo(clip) {
		a.videoDetail(clip)
	}

	// What the AI made of it: above the content when it summed it up (a
	// page, a document, which the summary reads faster), else below, a
	// line or two that the content needs not wait for.
	aiPart := func() {
		// What the AI made of it.
		section(iconSparkle, "AI 整理", func() {
			label := "整理"
			if clip.Organized != nil {
				label = "重新整理"
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if a.libWorking == clip.ID { // one sign of a wait: the shapes below
			} else if ghostButton(label, "让 AI 起标题、写说明、分类、打标签；内容长的再写摘要和分析").Clicked() {
				a.organizeClip(clip.ID)
			}
		}, func() {
			had := clip.Summary != "" || clip.Analysis != "" || len(clip.Synonyms) > 0
			if waitShown("organize:"+clip.ID, working) {
				// What it is doing, then, where nothing is known yet, the
				// shape of what it writes: two lines, three points, a line of
				// words. What was there before stays, fainter, till the new comes.
				ui.Row().Key("org-status").Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					ui.Spinner().Style(style.Width(12), style.Height(12))
					ui.Text(cmpOr(status, "AI 整理中…")).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
				})
				if !had {
					skeletonShapes("organize", func(shade style.Color) {
						ui.Box().Style(style.Height(12), style.Width(style.Percent(96)), style.Radius(6), style.Background(shade))
						ui.Box().Style(style.Height(12), style.Width(style.Percent(72)), style.Radius(6), style.Background(shade))
						for i, w := range []float32{58, 66, 44} {
							// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
							ui.Row().Key(i).Style(style.Gap(9), style.Align(style.Center), style.Width(style.Fill)).Style(style.Margin(2, 0, 0)).Children(func() {
								ui.Box().Style(style.Width(5), style.Height(5)).Style(style.Radius(3), style.NoShrink(true), style.Background(shade))
								// TODO(mygo 1.0): .WidthPercent(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Box().Style(style.Height(12), style.Width(style.Percent(w)), style.Radius(6), style.Background(shade))
							})
						}
						// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
						ui.Box().Style(style.Height(10), style.Width(style.Percent(36)), style.Radius(5), style.Background(shade)).Style(style.Margin(6, 0, 0))
						ui.Box().Style(style.Height(12), style.Width(style.Percent(62)), style.Radius(6), style.Background(shade))
					})
					return
				}
			}
			// What kept it from organizing, said here where it was asked for.
			if a.libNeedKey == clip.ID && providerKey(a.cfg) == "" {
				// TODO(mygo 1.0): .Background(style.Palette.Warning.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Key("need-key").Style(style.Padding(8, 10), style.Gap(8), style.Radius(8), style.Align(style.Center), style.Background(style.Palette.
					Warning.Alpha(0.12))).Children(func() {
					ui.Text("AI 整理要先填写 API Key。").Style(style.FontSize(textSmall), style.Grow(1))
					inkButton("填写 API Key", true).OnClick(func() {
						a.openKeySettings()
					})
				})
			} else if failed {
				// TODO(mygo 1.0): .Background(style.Palette.Danger.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Key("org-failed").Style(style.Padding(8, 10), style.Gap(8), style.Radius(8), style.Align(style.Center), style.Background(style.Palette.
					Danger.Alpha(0.08))).Children(func() {
					ui.Text(status).Style(style.FontSize(textSmall), style.TextColor(style.Palette.Danger), style.Grow(1)).Selectable()
				})
			}
			if clip.Organized == nil {
				if a.libNeedKey != clip.ID && !failed {
					ui.Text("还没整理。点「整理」，AI 会起标题、分类、打标签，内容长的再写摘要。").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
				}
				return
			}
			// A short note has no summary: one written before this was so is
			// kept, and not shown.
			if summaryShown(clip) {
				ui.Text(clip.Masked(library.PartSummary)).Style(style.FontSize(textBody), style.LineHeight(1.55)).Selectable()
			}
			// What is long and seldom read is folded: the points of a long
			// text, and the words it is found by. Laid out, they made the
			// details a page of the AI's words over a line of the user's.
			if analysisShown(clip) {
				if a.foldKey("analysis:"+clip.ID, "分析要点", "") {
					analysis, _ := a.fieldText(clip, "analysis", clip.Analysis) // a secret in it in dots, till shown
					analysis, _ = library.Marks(analysis)                       // the marks are the file's
					// TODO(mygo 1.0): markdownView no longer takes a context: give the key to the element it makes with .Key
					markdownView(analysis, textBody)
				}
			}
			if a.libSynFor != clip.ID || !a.libSynEditing {
				a.libSynFor, a.libSynText = clip.ID, strings.Join(clip.Synonyms, "、")
			}
			if n := len(clip.Synonyms) + len(clip.Keywords); n > 0 && a.foldKey("words:"+clip.ID, "检索词", fmt.Sprint(n)) {
				ui.Column().Style(style.Gap(2)).Children(func() {
					sectionHeader("同义词 · 可修改")
					// TODO(mygo 1.0): inlineInput no longer takes a context: give the key to the element it makes with .Key
					in := inlineInput(&a.libSynText, textSmall, false, "AI 整理时自动生成", "资料同义词").Style(style.Margin(0, -6))
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if in.Changed() {
						a.libSynEditing = true
					}
					// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
					// TODO(mygo 1.0): PressedOutside() is gone: run the code in .OnPressOutside(func() { … })
					if a.libSynEditing && (in.Submitted() || in.PressedOutside()) {
						clip.Synonyms = cleanTags(strings.FieldsFunc(a.libSynText, func(r rune) bool { return r == '、' || r == ',' || r == '，' || r == ';' || r == '；' }))
						a.libSynEditing = false
						a.saveClip(clip)
					}
					if len(clip.Keywords) > 0 {
						// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
						ui.Text("关键词："+strings.Join(clip.Keywords, "、")).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted)).Style(style.Margin(4, 0, 0))
					}
				})
			}
		})
	}
	// Where it goes by what the clip is made of, not by whether it was
	// summed up yet: it does not move under the pointer as the answer comes.
	aiFirst := clipContentLen(clip, nil) >= summaryLen && !briefClip(clip)
	if aiFirst {
		aiPart()
	}

	// The content. What looks like a key or a password in it is in dots
	// until asked for, and with a second password set is sealed: the
	// password is asked then (secretKeys, fieldText).
	keys := false // the keys of its secrets were drawn
	// set takes the text as written; it is kept when the typing pauses, and
	// at once when a part of it is said to be a secret, or no more. The
	// words are edited as they show where they can be (cliprich.go).
	content := func(key, hint, label string, size float32, maxLines int, tags bool, set func(text string)) ui.Element {
		in, drew := a.clipWords(clip, wordsField{field: "text", key: key, label: label, hint: hint, stored: clip.Text,
			size: size, minLines: 3, maxLines: maxLines, tags: tags, set: set})
		keys = keys || drew
		if !drew && clip.Holds(library.PartText) {
			keys = true
			a.secretKeys(clip)
		}
		return in
	}
	// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	switch {
	case clip.Kind == library.KindText:
		section(iconText, "内容", nil, func() {
			content("clip-text", "", "资料内容", textBody+1, 30, true, func(text string) { memoText(clip, text) })
		})
	case clip.Kind == library.KindLink:
		section(iconLink, "网页正文", nil, func() {
			in := content("clip-page", "没读到网页正文时（需要登录的页面、公众号文章等），可以把正文复制粘贴到这里", "网页正文", textBody, 16, false, func(text string) {
				clip.Text = text
			})
			if in.PressedOutside() && clip.Text != "" && clip.Organized == nil && providerKey(a.cfg) != "" && !a.cfg.LibraryManual {
				a.enqueueClip(clip.ID, true)
			}
		})
	case clip.Text != "":
		label := "文件内容"
		if clip.Kind == library.KindImage {
			label = "图中内容（AI 识别）"
			if clip.Scanned {
				label = "图中内容"
			}
		}
		section(kindTile(clip.Kind), label, nil, func() {
			text, _ := a.fieldText(clip, "text", clip.Text)
			// Its beginning, cut once for the text as it is: a file's text
			// was made one line, whole, at every frame.
			shown, _ := a.same("file-text", text, func() any {
				text, _ := library.Marks(text)
				return library.Excerpt(text, "", 3000)
			}).(string)
			ui.Text(shown).Style(style.FontSize(textSmall), style.LineHeight(1.5), style.TextColor(style.Palette.TextMuted)).Selectable()
			if clip.Holds(library.PartText) {
				keys = true
				a.secretKeys(clip)
			}
		})
	}

	// The user's note.
	section(iconPencil, "我的备注", nil, func() {
		_, drew := a.clipWords(clip, wordsField{field: "note", key: "clip-note", label: "资料备注", hint: "为什么收藏它、想怎么用…",
			stored: clip.Note, size: textBody, minLines: 1, maxLines: 10, set: func(note string) { clip.Note = note }})
		keys = keys || drew
		if !keys { // the secret is here, or in the title
			a.secretKeys(clip)
		}
	})

	// Where it is used, or where it may go.
	a.clipPlacesSection(clip)
	a.clipMentions(clip)

	// Properties.
	section(iconTag, "信息", nil, func() {
		propRow("分类", func() {
			// The field holds what is typed, a space at its end too, and
			// the clip the same without the spaces at its ends, which the
			// field shows once it is left: the field showing the clip's at
			// every letter, the space of "ML ops" was gone before the o
			// came.
			st := &a.collect
			if st.catFor != clip.ID || strings.TrimSpace(st.catText) != clip.Category {
				st.catFor, st.catText = clip.ID, clip.Category
			}
			// TODO(mygo 1.0): inlineInput no longer takes a context: give the key to the element it makes with .Key
			in := inlineInput(&st.catText, textBody, false, "未分类", "资料分类")
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if in.Changed() {
				clip.Category = strings.TrimSpace(st.catText)
				a.clipTyped(clip, "cat")
			} else if !in.Focused() {
				st.catText = clip.Category
			}
			a.typedLeft(clip, "cat", in)
		})
		propRow("标签", func() {
			for _, tag := range clip.Tags {
				tag := tag
				off := func() {
					clip.Tags = slices.DeleteFunc(slices.Clone(clip.Tags), func(s string) bool { return s == tag })
					a.saveClip(clip)
				}
				// TODO(mygo 1.0): clipTagChip no longer takes a context: give the key to the element it makes with .Key
				chip, x := clipTagChip(tag)
				if chip.Clicked() {
					a.libTag = tag
				}
				if x {
					a.later(off)
				}
				chip.ContextMenu(func(m *ui.Menu) {
					if m.Item("移除标签").Chosen() {
						off()
					}
				})
			}
			// TODO(mygo 1.0): ui.TextInputBase takes a signal in 1.0, not a pointer: keep a.libTagText in a *ui.Signal and pass it
			in := ui.TextInputBase(&a.libTagText).Placeholder("+ 添加").Key("clip-tag").Label("添加标签").
				Style(style.FontSize(textSmall), style.Width(80), style.Padding(3, 6), style.Radius(6))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if in.Focused() {
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				in.Style(style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0.6)))
			} else {
				in.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.05))))
			}
			// TODO(mygo 1.0): this handler changes clip.Tags, a.libTagText, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			in.OnSubmit(func() {
				for _, tag := range cleanTags(strings.Fields(strings.ReplaceAll(a.libTagText, "#", " "))) {
					if !slices.Contains(clip.Tags, tag) {
						clip.Tags = append(clip.Tags, tag)
					}
				}
				a.libTagText = ""
				a.saveClip(clip)
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if clip.URL != "" {
			propRow("链接", func() {
				ui.Link(clip.URL, "").Style(style.FontSize(textSmall), style.MaxLines(1), style.Ellipsis("…"), style.Shrink(1), style.MinWidth(0)).OnClick(func() {
					a.plat.OpenURL(clip.URL)
				})
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if clip.Kind == library.KindFile {
			propRow("文件", func() {
				ui.Link(clip.Name, "").Style(style.FontSize(textSmall), style.MaxLines(1), style.Ellipsis("…"), style.Shrink(1), style.MinWidth(0)).OnClick(func() {
					a.plat.OpenPath(a.lib.FilePath(clip))
				})
			})
		}
	})

	if !aiFirst {
		aiPart()
	}
	a.relatedSection(clip)
	// What was typed is kept as the field it was typed in is left.
	if a.waitsTyped(clip.ID) && !c.FocusTakesText() {
		a.later(a.keepTyped)
	}
}

// clipTagChip is a tag of a clip in its details: the tag, which narrows
// 收集 to it, and a ✕ of its own that takes it off the clip. It was taken
// off by the pointer's other key alone, which a phone has not, and which
// nothing on the tag said. It reports the ✕ pressed.
func clipTagChip(tag string) (chip ui.Element, off bool) {
	c := ui.Current()
	t := c.Theme()
	size := float32(textSmall)
	ink := t.Text.MixOklab(t.TextMuted, 0.7)
	// TODO(mygo 1.0): .Border(tagColor(tag).Alpha(0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	chip = ui.Row().Style(style.Padding(size*0.15, size*0.25, size*0.15, size*0.5), style.Gap(size*0.35), style.Radius(4), style.Align(style.Center), style.Cursor(style.CursorPointer), style.BorderWidth(1), style.BorderColor(tagColor(tag).Alpha(0.35))).Label("标签 " + tag).Tooltip("只看这个标签")
	chip.Children(func() {
		ui.Box().Style(style.Width(size*0.45), style.Height(size*0.45)).Style(style.Radius(999), style.Background(tagColor(tag)), style.NoShrink(true)).PassThrough(true)
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("#"+tag).Style(style.FontSize(size), style.TextColor(ink), style.NoWrap(true)).PassThrough(true)
		// TODO(mygo 1.0): .Background(style.Palette.Text.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		x := ui.Box().Key("off").Style(style.Width(16), style.Height(16)).Style(style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
			Text.Alpha(0))).Label("去掉标签 " + tag).Tooltip("去掉这个标签")

		hoverLook(x)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		x.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.1))))
		press(x, 0.9)
		x.Children(func() { glyph(iconClose, 7, ink) })
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		off = x.Clicked()
	})
	return chip, off
}

// showLibrary opens the library in the main area.
func (a *app) showLibrary() {
	a.commitEditIfAny()
	a.lightbox, a.presenting = "", false
	a.libOpen, a.tasks.open, a.projOpen, a.skillsOpen = true, false, false, false
	a.libReview = reviewOff
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

// A libFilter is one condition that narrows 收集 now: its word, and what
// takes it off alone.
type libFilter struct {
	word  string
	clear func()
}

// libFilters are the conditions that narrow 收集 now, each with its way
// off: the kind, 星标, 未整理, 含密钥 or a category, the tag, the day, what
// is searched. None when all of it shows. The page says each as a chip
// with its ✕ (clipFilters): one ✕ for them all left no way to take off
// one, the user found.
func (a *app) libFilters() []libFilter {
	if a.libReview != reviewOff {
		return nil
	}
	var fs []libFilter
	if name := map[int]string{kindMemos: "随记", kindLinks: "链接", kindDocs: "文档", kindImages: "图片", kindVideos: "视频", kindMaps: "导图"}[a.libKind]; name != "" {
		fs = append(fs, libFilter{name, func() { a.libKind = kindAll }})
	}
	cat := map[string]string{"★": "星标", "-": "未整理", secretCat: "含密钥"}[a.libCat]
	if cat == "" {
		cat = a.libCat
	}
	if cat != "" {
		fs = append(fs, libFilter{cat, func() { a.libCat = "" }})
	}
	if a.libTag != "" {
		fs = append(fs, libFilter{"#" + a.libTag, func() { a.libTag = "" }})
	}
	if !a.libDay.IsZero() {
		fs = append(fs, libFilter{a.libDay.Format("1月2日"), func() { a.libDay = time.Time{} }})
	}
	if q := strings.TrimSpace(a.libQuery); q != "" {
		fs = append(fs, libFilter{"搜「" + q + "」", func() { a.libQuery = "" }})
	}
	return fs
}

// libFilterWords are the conditions' words, joined.
func (a *app) libFilterWords() string {
	var words []string
	for _, f := range a.libFilters() {
		words = append(words, f.word)
	}
	return strings.Join(words, " · ")
}

// clearLibFilters shows all of 收集 again.
func (a *app) clearLibFilters() {
	a.libKind, a.libCat, a.libTag, a.libQuery, a.libDay = kindAll, "", "", "", time.Time{}
}

// filterChip is a condition that narrows a page, with the ✕ that takes it
// off: the word in the accent on its tint, the ✕ a key of its own that
// darkens under the pointer. It reports the ✕ pressed.
func filterChip(word string) bool {
	c := ui.Current()
	t := c.Theme()
	ink := t.Accent.MixOklab(t.Text, 0.3)
	off := false
	// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key("filter:"+word).Style(style.Height(28), style.Padding(0, 4, 0, 11), style.Gap(3), style.Radius(radiusSmall), style.Align(style.Center), style.NoShrink(true), style.Background(style.Palette.
		Accent.Alpha(0.12))).Label("条件 " + word).Children(func() {
		// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(word).Style(style.FontSize(textSmall), style.FontWeight(700), style.TextColor(ink), style.NoWrap(true), style.MaxWidth(220), style.SingleLine(true))
		// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		x := ui.Box().Key("off").Style(style.Width(20), style.Height(20)).Style(style.Radius(6), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer), style.Background(style.Palette.
			Accent.Alpha(0))).Label("去掉 " + word).Tooltip("去掉这个条件")

		hoverLook(x)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		x.Style(style.Hover(style.Background(style.Palette.Accent.Alpha(0.2))))
		press(x, 0.9)
		x.Children(func() { glyph(iconClose, 9, ink) })
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		off = x.Clicked()
	})
	return off
}

// foldKey is a part folded under a quiet line, its name and how many it
// holds, a click opening it or closing it: what is long and seldom read
// on a clip's details (its analysis, the words it is found by). It tells
// whether the part is open.
func (a *app) foldKey(key, name, count string) bool {
	open := a.folds[key]
	row := ui.Row().Key("fold:"+key).Style(style.Gap(6), style.Align(style.Center), style.Padding(4, 0), style.Cursor(style.CursorPointer)).Label(name)
	// TODO(mygo 1.0): this handler changes a.folds, a.folds[key], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	row.OnClick(func() {
		if a.folds == nil {
			a.folds = map[string]bool{}
		}
		a.folds[key] = !open
	})
	ink := style.Palette.TextMuted
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if row.Hovered() {
		ink = style.Palette.Text
	}
	row.Children(func() {
		ui.Box().Style(style.Width(10), style.Height(10)).Style(style.NoShrink(true)).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			path := new(ui.Path)
			if open {
				path.MoveTo(cx-3.5, cy-1.75).LineTo(cx, cy+1.75).LineTo(cx+3.5, cy-1.75)
			} else {
				path.MoveTo(cx-1.75, cy-3.5).LineTo(cx+1.75, cy).LineTo(cx-1.75, cy+3.5)
			}
			p.StrokePath(path, 1.3, ink)
		})
		ui.Text(name).Style(style.FontSize(textSmall), style.FontWeight(600), style.TextColor(ink)).PassThrough(true)
		if count != "" {
			ui.Text(count).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted)).PassThrough(true)
		}
	})
	return open
}
