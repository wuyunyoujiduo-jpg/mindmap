package main

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/ghsync"
)

// Moving the sync to another place (0.118.4). A choice of where in the
// settings only shows that place's fields; the move is asked for, and
// confirmed in a window that says what it does and what the place holds.
// The user's rule: "切换存储要保证当前是最新的，然后切换后以当前本地为最新
// 进行同步", and "其他节点最好有个锁，禁止同步". So a move is two rounds:
// one with the place left, which brings what the other devices did and
// leaves a lock there in the same commit; then one with the new place,
// this device's files the latest (ghsync.Config.Replace). A device that
// finds the lock stops (ghsync.MovedError, a.syncMoved), says where the
// sync went, and once moved too, merges into the new place: it is the
// latest there already. A device never synced with the place it leaves
// is one setting up: it merges, nothing taken out.

const (
	movingLatest = "latest" // this device's files are the new place's
	movingJoin   = "join"   // merged into it
)

// switchAsk is the window of a move: where to, what the place holds, and
// how far the move has come.
type switchAsk struct {
	open    bool
	to      string
	peeking bool
	look    ghsync.Look
	peekErr string
	step    int    // the round going on, 1 or 2; 0 when none
	err     string // why the round with the place left failed
}

// syncShown is the place the settings show: the one synced with, or the
// one chosen to look at.
func (a *app) syncShown() string {
	if a.syncView != "" {
		return a.syncView
	}
	return a.syncKind()
}

// placeAddr is where the place of kind is: its address, never its keys
// (a lock left there says it to the other devices).
func (a *app) placeAddr(kind string) string {
	switch kind {
	case syncDAV:
		return a.cfg.SyncDAV
	case syncOSS:
		return a.cfg.SyncOSS
	}
	return a.cfg.SyncRepo
}

// largestFor is the largest file the place of kind takes.
func largestFor(kind string) int64 {
	if kind == syncGitHub {
		return ghsync.MaxFile
	}
	return ghsync.StoreMax
}

// moveLatest tells whether a move from here sends this device's files as
// the latest: it has synced with the place it leaves, which still is
// this device's. Else it joins the new place.
func (a *app) moveLatest() bool {
	return a.syncMoved == nil && a.syncReady() && ghsync.Synced(a.dir, a.syncConfigFor(a.syncKind()))
}

// askSwitch opens the window of a move to kind, and reads what that place
// holds.
func (a *app) askSwitch(kind string) {
	defer wrote(inLib | inSync)
	sw := &a.syncSwitch
	*sw = switchAsk{open: true, to: kind, peeking: true}
	cfg, dir, peek := a.syncConfigFor(kind), a.dir, a.syncPeek
	a.async(func() (any, error) { return peek(context.Background(), dir, cfg) }, func(v any, err error) {
		defer wrote(inLib | inSync)
		if sw.to != kind {
			return
		}
		sw.peeking = false
		if err != nil {
			sw.peekErr = err.Error()
			return
		}
		sw.look, _ = v.(ghsync.Look)
	})
}

// runSwitch makes the move: a round with the place left, unless skipOld
// or it is not this device's to leave, then one with the new place.
func (a *app) runSwitch(skipOld bool) {
	defer wrote(inLib | inSync)
	sw := &a.syncSwitch
	to := sw.to
	sw.err = ""
	if skipOld || !a.moveLatest() {
		a.switchTo(to, movingJoin)
		return
	}
	sw.step = 1
	old := a.syncConfigFor(a.syncKind())
	old.Lock = ghsync.Moving(a.placeName(to), to, strings.TrimSpace(a.placeAddr(to)), a.now())
	a.syncRound(old, func(_ ghsync.Result, err error) {
		defer wrote(inLib | inSync)
		if err != nil {
			sw.step, sw.err = 0, err.Error()
			return
		}
		a.switchTo(to, movingLatest)
	})
}

// switchTo moves the sync to the place of kind, and syncs with it as how
// says (movingLatest, movingJoin): kept in the settings until it ends
// well, so that a round cut short is the same round again.
func (a *app) switchTo(kind, how string) {
	defer wrote(inCfg | inLib | inSync)
	sw := &a.syncSwitch
	from := a.syncWhere()
	a.cfg.SyncKind, a.cfg.SyncMoving = kind, how
	a.cfg.save()
	a.syncView, a.syncMoved = "", nil
	a.syncErr, a.syncCheck, a.syncLast = "", "", ghsync.Result{}
	a.syncAt, a.syncHold = time.Time{}, time.Time{}
	sw.step = 2
	if how == movingJoin {
		sw.step = 1
	}
	a.syncRound(a.syncConfig(), func(_ ghsync.Result, err error) {
		defer wrote(inLib | inSync)
		sw.step = 0
		if err != nil {
			sw.err = "已换到" + a.syncWhere() + "，第一次同步没成功（会自动再试）：" + err.Error()
			return
		}
		sw.open = false
		switch how {
		case movingLatest:
			a.tell(spaced("已换到" + a.syncWhere() + "，以这台为准同步好了；" + from + "已上锁"))
		default:
			a.tell(spaced("已换到" + a.syncWhere() + "，这台的导图和收集已合并进去"))
		}
	})
}

// syncSwitchView is the window of a move.
func (a *app) syncSwitchView() {
	defer wrote(inLib | inSync)
	sw := &a.syncSwitch
	if !sw.open {
		return
	}
	c := ui.Current()
	t := themeNow(c)
	to, from := a.placeName(sw.to), a.syncWhere()
	latest := a.moveLatest()
	busy := sw.step > 0
	modal("sync-switch", &sw.open, func() {
		ui.Column().Style(s.Width(modalRoom("sync-switch", 400)), s.Gap(14)).Children(func() {
			modalHead(spaced("换到"+to+"？"), nil, nil)
			steps := []string{
				"先和" + from + "同步一次，把别的设备的改动拿下来，这台就是最新的",
				"在" + from + "上加锁：其他设备不再往那里同步，会提示它们也换过去",
				"把这台的导图和收集作为最新传到" + to + "。那里原有、这台没有的文件，从同步里拿掉（还在它的历史里）",
			}
			if !latest {
				steps = []string{"把这台的导图和收集合并到" + to + "：两边的都留下，不删任何一边的"}
				if a.syncMoved != nil {
					steps[0] = to + "上已是最新：这台的改动合并进去，不会丢"
				}
			}
			ui.Column().Style(s.Gap(10)).Children(func() {
				for i, step := range steps {
					ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
						mono(ui.Text(fmt.Sprint(i+1)).Style(s.FontSize(13), s.TextColor(faint(t))))
						ui.Text(spaced(step)).Style(s.FontSize(13), s.LineHeight(1.45), s.TextColor(ink2(t)), s.Grow(1), s.Basis(0), s.MinWidth(0))
					})
				}
			})
			// What the place holds, read as the window opened.
			ui.Column().Style(s.Padding(8, 10), s.Radius(8), s.Background(s.Palette.Text.Alpha(0.04)), s.Gap(4)).Children(func() {
				small := func(text string, col s.Color) {
					ui.Text(spaced(text)).Style(s.FontSize(12), s.LineHeight(1.45), s.TextColor(col))
				}
				switch l := sw.look; {
				case sw.peeking:
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Spinner()
						small("正在看"+to+"上有什么…", s.Palette.TextMuted)
					})
				case sw.peekErr != "":
					small("✕ "+sw.peekErr, s.Palette.Danger)
				case l.Empty:
					small(to+"上还是空的，这台的文件会都传上去", s.Palette.TextMuted)
				default:
					says := fmt.Sprintf("%s上已有 %d 张导图、%d 个其他文件", to, l.Maps, l.Rest)
					if !l.At.IsZero() {
						says += "，上次是" + l.By + "在 " + l.At.Local().Format("01-02 15:04") + " 同步的"
					}
					small(says, s.Palette.TextMuted)
					if latest && l.There > 0 {
						small(fmt.Sprintf("其中 %d 个这台没有，会从同步里拿掉", l.There), s.Palette.Warning)
					}
					if l.Moved != nil {
						small(to+"是"+l.Moved.By+"换走时上的锁，换过去会解开", s.Palette.TextMuted)
					}
				}
			})
			if busy {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					defer wrote(inSync)
					ui.Spinner()
					msg := a.syncMsg
					if msg == "" {
						msg = "正在同步…"
					}
					ui.Text(msg).Style(s.FontSize(12.5), s.TextColor(ink2(t)))
					if latest || sw.step == 2 {
						mono(ui.Textf("第 %d 步，共 2 步", sw.step).Style(s.FontSize(12), s.TextColor(faint(t))))
					}
				})
			}
			if sw.err != "" {
				ui.Text(spaced(sw.err)).Style(s.FontSize(12), s.LineHeight(1.45), s.TextColor(s.Palette.Danger))
			}
			ui.Row().Style(s.Gap(6), s.Justify(s.End), s.Width(s.Fill)).Children(func() {
				switch {
				case sw.err != "" && a.syncKind() == sw.to: // moved; its first round fails
					accentButton("好", "关上，同步会自动再试").OnClick(func() { defer wrote(inLib | inSync); sw.open = false })
					return
				case sw.err != "":
					busyClick(busyKey("不先同步，直接合并", "不和"+from+"同步，也不上锁：这台的文件合并到"+to, false, !busy, false), false, !busy, func() {
						a.runSwitch(true)
					})
				}
				busyClick(busyKey("取消", "不换，还同步到"+from, false, !busy, false), false, !busy, func() {
					defer wrote(inLib | inSync)
					sw.open = false
				})
				can := !busy && !sw.peeking && sw.peekErr == ""
				label := "换过去"
				if sw.err != "" {
					label = "再试一次"
				}
				busyClick(busyKey(label, "按上面的步骤换到"+to, busy, can, true), busy, can, func() {
					a.runSwitch(false)
				})
			})
		})
	})
}

// syncMovedCard says, on a device whose place was left, where the sync
// went, and takes it there: that place's fields shown, its address as
// the lock says.
func (a *app) syncMovedCard() {
	m := a.syncMoved
	if m == nil {
		return
	}
	c := ui.Current()
	t := themeNow(c)
	rowsField("", "", func() {
		ui.Column().Style(s.Padding(14, 0, 12), s.Gap(10), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
				glyph(iconLock, 16, ink2(t)).Style(s.Margin(2, 0, 0, 0))
				ui.Column().Style(s.Gap(2), s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					ui.Text(spaced("同步已换到"+m.To)).Style(s.FontSize(13.5), s.FontWeight(600))
					when := ""
					if !m.At.IsZero() {
						when = "在 " + m.At.Local().Format("01-02 15:04") + " "
					}
					ui.Text(spaced(m.By+when+"换的，"+a.syncWhere()+"已上锁，这台暂停同步。在这里填好"+m.To+"换过去，这台的改动会合并进去，不会丢。")).
						Style(s.FontSize(12), s.LineHeight(1.45), s.TextColor(s.Palette.TextMuted))
				})
			})
			if a.syncShown() == m.Kind || !knownKind(m.Kind) {
				return
			}
			ui.Row().Style(s.Justify(s.End), s.Width(s.Fill)).Children(func() {
				accentButton("去换过去", "看"+m.To+"的设置").OnClick(func() {
					defer wrote(inSync)
					a.syncView = m.Kind
					if i := draftOfAddr(m.Kind); i >= 0 && a.syncDrafts[i] == "" {
						a.syncDrafts[i] = m.Where
					}
				})
			})
		})
	})
}

// knownKind tells whether kind is a place this version syncs with.
func knownKind(kind string) bool {
	return kind == syncDAV || kind == syncOSS || kind == syncGitHub
}

// draftOfAddr is the field of the settings that holds the address of
// the place of kind (syncDrafts).
func draftOfAddr(kind string) int {
	switch kind {
	case syncDAV:
		return 2
	case syncOSS:
		return 5
	case syncGitHub:
		return 0
	}
	return -1
}

// syncSwitchCard stands for the 同步 card while another place is shown:
// its connection checked, and the move asked for.
func (a *app) syncSwitchCard(kind string, can bool, saveDrafts func()) {
	from, to := a.syncWhere(), a.placeName(kind)
	says := "先和" + from + "同步一次，再以这台为准传过去"
	if !a.moveLatest() {
		says = "这台的导图和收集合并进去，不删任何一边的"
	}
	rowsField("", "", func() {
		ui.Column().Style(s.Padding(12, 0, 10), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
					ui.Text(spaced("换到" + to)).Style(s.FontSize(13.5))
					ui.Text(spaced(says)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				busyClick(busyKey("检查连接", "看看填的对不对", a.syncChecking, can, false), a.syncChecking, can, func() {
					saveDrafts()
					a.checkSync(kind)
				})
				ready := can && a.dir != "" && !a.syncBusy
				busyClick(busyKey("换过去…", "确认后换到"+to, false, ready, true), false, ready, func() {
					saveDrafts()
					if a.syncReadyFor(kind) {
						a.askSwitch(kind)
					}
				})
			})
			a.syncCheckLine()
		})
	})
}

// checkSync checks the place of kind as its fields are: that it is
// reached and may be written.
func (a *app) checkSync(kind string) {
	defer wrote(inSync)
	a.syncChecking, a.syncCheck = true, ""
	cfg, check := a.syncConfigFor(kind), a.syncCheckRepo
	if cfg.Store != nil {
		st, name := cfg.Store, cfg.Store.Name()
		a.async(func() (any, error) { return nil, ghsync.CheckStore(context.Background(), st) }, func(_ any, err error) {
			defer wrote(inSync)
			a.syncChecking = false
			if err != nil {
				a.syncCheck = "✕ " + err.Error()
			} else {
				a.syncCheck = "✓ 已连接" + name + "，文件夹可以读写"
				if name == ghsync.OSSName {
					a.syncCheck = "✓ 已连接" + name + "，Bucket 可以读写"
				}
			}
		})
		return
	}
	a.async(func() (any, error) { return check(context.Background(), cfg) }, func(v any, err error) {
		defer wrote(inSync)
		a.syncChecking = false
		r, _ := v.(*ghsync.Repo)
		switch {
		case err != nil:
			a.syncCheck = "✕ " + err.Error()
		case !r.Private:
			a.syncCheck = "⚠ 已连接，但这是公开仓库：任何人都能看到你的导图和资料，建议在 GitHub 里改成私有"
		default:
			a.syncCheck = "✓ 已连接私有仓库 " + r.FullName
		}
	})
}

// syncCheckLine says what the last check found, under its key.
func (a *app) syncCheckLine() {
	if a.syncCheck == "" {
		return
	}
	col := s.Palette.TextMuted
	switch {
	case strings.HasPrefix(a.syncCheck, "✓"):
		col = s.Palette.Success
	case strings.HasPrefix(a.syncCheck, "⚠"):
		col = s.Palette.Warning
	case strings.HasPrefix(a.syncCheck, "✕"):
		col = s.Palette.Danger
	}
	ui.Text(a.syncCheck).Style(s.FontSize(12), s.TextColor(col))
}

// spaced puts a space between Chinese and the Latin of a name joined to
// it (同步到 WebDAV), as the app's words are written: the names of the
// places are said in sentences made of pieces.
func spaced(text string) string {
	var b strings.Builder
	var prev rune
	for _, r := range text {
		latin := r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r))
		wasLatin := prev < 0x80 && (unicode.IsLetter(prev) || unicode.IsDigit(prev))
		if prev != 0 && (latin && unicode.Is(unicode.Han, prev) || wasLatin && unicode.Is(unicode.Han, r)) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}
