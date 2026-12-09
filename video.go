package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
)

// A video kept in 收集 is a file, as it was before: what tells it is its
// name's ending (isVideo). It shows as one where it is looked at: on its
// card its first picture, which plays without sound under the pointer, as
// a grid of videos does; in its details a player with its sound, its keys
// and its time; larger over the window (videoBig). The user dropped one in
// and saw a card with a random name and nothing of it, the AI having had
// nothing but that name.
//
// The players are the system's (MyGo's ui/video: AVFoundation on macOS),
// opened as they are first shown and closed once they are not, a frame
// later (sweepVideos): a wall scrolled past keeps none open.

// videoExts are the endings of the files that are videos.
var videoExts = []string{".mp4", ".mov", ".m4v", ".webm", ".mkv", ".avi", ".3gp"}

// isVideo tells whether a clip is a video: a file of a video's ending.
func isVideo(c *library.Clip) bool {
	return c.Kind == library.KindFile && slices.Contains(videoExts, strings.ToLower(filepath.Ext(cmpOr(c.File, c.Name))))
}

// clipKindLabel is the word of a clip's kind, a video's 视频.
func clipKindLabel(c *library.Clip) string {
	if isVideo(c) {
		return "视频"
	}
	return library.KindLabel(c.Kind)
}

// vidPlayer is a player of the app's: the system's, or why there is none.
type vidPlayer struct {
	p      *ui.VideoPlayer
	err    error
	used   int  // the frame it was last asked for in
	held   int  // the parts made that show it, till each goes (ui.OnCleanup)
	posed  bool // its first picture shows, held: what a card shows at rest
	played bool // played by the user: no more held at its first picture
	seen   vidState
}

// vidState is what the views show of a player: read once as they are
// made (now), and followed while they show it (follow), the player's
// signals changing as it plays, which a view made once does not see.
type vidState struct {
	ready, buffering, playing bool
	err                       string
	w, h                      int
	length                    time.Duration
}

func (v *vidPlayer) read() vidState {
	st := vidState{ready: v.p.Ready(), buffering: v.p.Buffering(), playing: v.p.Playing(), length: v.p.Duration()}
	if err := v.p.Err(); err != nil {
		st.err = err.Error()
	}
	st.w, st.h = v.p.Size()
	return st
}

// now is the player's state, for the view being made, which follow has
// made anew as it changes.
func (v *vidPlayer) now() vidState {
	defer wrote(inLib)
	v.seen = ui.Untrack(v.read)
	v.follow()
	return v.seen
}

// follow has the views made anew when what they show of the player
// changes: ready, playing, buffering, its size and length. Where it is
// follows of itself (videoPlayer's time and slider), not making the
// views anew at each picture.
func (v *vidPlayer) follow() {
	ui.Watch(v.read, func(st, _ vidState) {
		defer wrote(inLib)
		if st != v.seen {
			v.seen = st
			touch()
		}
	})
}

// broken tells what keeps it from showing, or nothing.
func (v *vidPlayer) broken() error {
	if v.err != nil {
		return v.err
	}
	if st := v.now(); st.err != "" {
		return errors.New(st.err)
	}
	return nil
}

// videoOf is the player of key, opened on the file at path when there is
// none: without sound, which the details give it when it is played.
func (a *app) videoOf(key, path string) *vidPlayer {
	defer wrote(inLib)
	if a.vids == nil {
		a.vids = map[string]*vidPlayer{}
	}
	v := a.vids[key]
	if v == nil {
		v = &vidPlayer{}
		if path == "" {
			v.err = fmt.Errorf("文件不见了")
		} else if p, err := video.Open(path); err != nil {
			v.err = err
		} else {
			v.p = p.SetMuted(true)
		}
		a.vids[key] = v
	}
	v.used = a.vidFrame
	v.held++
	ui.OnCleanup(func() { defer wrote(inLib); v.held-- })
	return v
}

// sweepVideos closes the players that no part shows now: called as a
// frame begins. A part is not made anew at each frame, as the bridge's
// were till 0.119.3: its player is held for as long as the part lasts
// (videoOf's ui.OnCleanup), not for as long as it is asked for in each
// frame, which closed the details' player at the first frame that did
// not make them anew (a key of the clip's page, 0.119.3; TestVideoClip
// on macOS, whose player tells of its frames as it opens).
func (a *app) sweepVideos() {
	defer wrote(inLib)
	for k, v := range a.vids {
		if v.held <= 0 && v.used < a.vidFrame {
			if v.p != nil {
				v.p.Close()
			}
			delete(a.vids, k)
		}
	}
	a.vidFrame++
}

// closeVideos closes the players of a clip now, not a frame on: its file
// is about to be moved away, which a system that holds an open file in
// its place (Windows) refuses.
func (a *app) closeVideos(id string) {
	defer wrote(inLib)
	for _, k := range []string{"card:" + id, "play:" + id} {
		if v := a.vids[k]; v != nil {
			if v.p != nil {
				v.p.Close()
			}
			delete(a.vids, k)
		}
	}
}

// holdFirst keeps a player at its first picture: once it has one, paused
// and back at its start. It plays till then, without sound, for a player
// paused before its first picture shows none.
func holdFirst(v *vidPlayer) {
	defer wrote(inLib)
	switch {
	case !v.p.Ready():
	case !v.posed:
		v.p.Pause()
		v.p.Seek(0)
		v.posed = true
	case v.p.Playing():
		v.p.Pause()
		v.p.Seek(0)
	}
}

// videoTime says a length as a clock does: 1:05, 1:02:05.
func videoTime(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// videoCard is a video's face on its card: its poster, a picture taken
// of it once and kept (read away from the window's work, as every
// picture of a card), a round key of play over it and its length at its
// corner; under the pointer, a player of it, without sound. A player on
// each card of the wall was heavy, the review found: the wall builds all
// its cards, scrolled past or not.
func (a *app) videoCard(clip *library.Clip, hovered bool) {
	poster := posterPath(clip)
	a.lookPoster(clip)
	var pic *ui.Bitmap
	if a.vidPosterHas[clip.ID] {
		pic, _ = a.cardPicture(poster)
	}
	ui.Box().Key("video-face").Style(style.Height(110), style.Width(style.Fill), style.Radius(8), style.Overflow(style.Clip), style.Background(style.Hex("#1d1d1f"))).PassThrough(true).Children(func() {
		defer wrote(inLib | inMemo)
		if pic != nil {
			ui.Image(pic).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill)).PassThrough(true)
		}
		playing := false
		if hovered {
			if v := a.videoOf("card:"+clip.ID, a.lib.FilePath(clip)); v.broken() == nil {
				ui.Video(v.p).Fit(ui.Cover).Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0)).PassThrough(true)
				ui.Effect(func() { // under the pointer it plays, once it can
					if v.p.Ready() && !v.p.Playing() {
						v.p.SetLoop(true).Play()
					}
				})
				playing = v.now().ready
			}
		}
		if !playing {
			ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Children(func() {
				ui.Box().Style(style.Width(34), style.Height(34)).Style(style.Radius(17), style.Background(style.Hex("#000000").Alpha(0.45)), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Children(func() {
					glyph(iconPlay, 13, style.Hex("#ffffff"))
				})
			})
		}
		if d := a.videoLen(clip); d > 0 {
			ui.Box().Style(style.Position(style.Absolute), style.Right(6), style.Bottom(6), style.Padding(1, 6), style.Radius(5), style.Background(style.Hex("#000000").Alpha(0.55))).PassThrough(true).Children(func() {
				ui.Text(videoTime(d)).Style(style.FontSize(textCaption), style.TextColor(style.Hex("#ffffff")), style.NoWrap(true))
			})
		}
	})
}

// videoDetail is a video in its details: a player, a click on its picture
// playing or pausing it, and under it its keys: play, the time and where
// it is, which a drag moves, its sound, and larger.
func (a *app) videoDetail(clip *library.Clip) {
	c := ui.Current()
	if a.videoBig == clip.ID {
		// Shown larger over the window: one picture of it at a time.
		t := themeNow(c)
		ui.Box().Key("video-away").Style(style.Height(56), style.Width(style.Fill), style.Radius(10), style.Background(blockFill(t)), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Text("正在放大播放").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
		})
		return
	}
	a.videoPlayer(clip, 600, 340, false) // narrowed to the column
}

// videoPlayer draws the player of a clip's video in a room w by h at
// most: its picture as large as its shape allows, and its keys under it.
func (a *app) videoPlayer(clip *library.Clip, w, h float32, big bool) {
	defer wrote(inLib | inMemo)
	c := ui.Current()
	t := themeNow(c)
	v := a.videoOf("play:"+clip.ID, a.lib.FilePath(clip))
	if err := v.broken(); err != nil {
		ui.Column().Key("video-broken").Style(style.Gap(4), style.Width(style.Fill), style.Padding(14), style.Radius(10), style.Background(blockFill(t))).Children(func() {
			ui.Text("这个视频在这里放不了").Style(style.FontSize(textSmall), style.FontWeight(700))
			ui.Text("可能是系统不支持它的编码。可以点下面的文件名，用默认应用打开。").Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted))
		})
		return
	}
	ui.Effect(func() {
		if !v.played {
			holdFirst(v)
		}
	})
	st := v.now()
	// As wide as the room, or as its height allows its shape: in the
	// details, as wide as the column, whatever its width.
	vw, vh := st.w, st.h
	shape := float32(16) / 9
	if vw > 0 && vh > 0 {
		shape = float32(vw) / float32(vh)
	}
	pw := min(w, h*shape)
	toggle := func() {
		defer wrote(inLib)
		if ui.Untrack(v.p.Playing) && v.played {
			v.p.Pause()
			return
		}
		v.played = true
		v.p.SetMuted(a.videoMuted).SetLoop(false)
		v.p.Play()
	}
	ui.Column().Key("video-player").Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
		pic := ui.Box().Key("video-picture").Style(style.Width(pw), style.MaxWidth(style.Percent(100)), style.AspectRatio(shape), style.Radius(10), style.Overflow(style.Clip), style.Background(style.Hex("#000000")), style.Cursor(style.CursorPointer)).
			Label("视频画面").Tooltip("点一下播放或暂停")
		pic.OnClick(func() {
			toggle()
		})
		pic.Children(func() {
			defer wrote(inLib | inMemo)
			ui.Video(v.p).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill)).Label("视频 " + clip.Label()).PassThrough(true)
			if !v.played || !st.playing {
				ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Children(func() {
					ui.Box().Style(style.Width(48), style.Height(48)).Style(style.Radius(24), style.Background(style.Hex("#000000").Alpha(0.45)), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true).Children(func() {
						glyph(iconPlay, 18, style.Hex("#ffffff"))
					})
				})
			}
			if st.buffering || !st.ready {
				ui.Spinner().Style(style.Width(18), style.Height(18)).Style(style.Position(style.Absolute), style.Right(10), style.Top(10))
			}
		})
		ui.Row().Key("video-keys").Style(style.Gap(8), style.Align(style.Center), style.Width(pw), style.MaxWidth(style.Percent(100))).Children(func() {
			playing := v.played && st.playing
			name, tip := "播放", "播放"
			if playing {
				name, tip = "暂停", "暂停"
			}
			key := ui.Box().Key("video-play").Style(style.Width(28), style.Height(28)).Style(style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).Label(name).Tooltip(tip)
			key.Style(style.Hover(style.Background(style.Palette.Text.Alpha(0.06))))
			key.OnClick(func() {
				toggle()
			})
			key.Children(func() {
				if playing {
					ui.Row().Style(style.Gap(3)).PassThrough(true).Children(func() {
						ui.Box().Style(style.Width(3), style.Height(11)).Style(style.Radius(1), style.Background(style.Palette.Text))
						ui.Box().Style(style.Width(3), style.Height(11)).Style(style.Radius(1), style.Background(style.Palette.Text))
					})
				} else {
					glyph(iconPlay, 11, style.Palette.Text)
				}
			})
			all := st.length
			// Where it is follows the player of itself, as it plays.
			ui.Text(func() string { return videoTime(v.p.Position()) }).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true), style.NoShrink(true))
			at := ui.NewSignal(0.0)
			ui.Watch(func() float64 { return v.p.Position().Seconds() }, func(x, _ float64) { at.Set(x) })
			ui.Slider(at, 0, max(all.Seconds(), 0.001)).Key("video-seek").Label("播放位置").Style(style.Grow(1), style.Shrink(1), style.MinWidth(40)).OnChange(func() {
				defer wrote(inLib)
				defer touch()
				v.played = true // a drag is the user's: the picture is no more held
				v.p.Seek(time.Duration(at.Peek() * float64(time.Second)))
			})
			ui.Text(videoTime(all)).Style(style.FontSize(textCaption), style.TextColor(style.Palette.TextMuted), style.NoWrap(true), style.NoShrink(true))
			word, tip := "静音", "关掉声音"
			if a.videoMuted {
				word, tip = "开声音", "打开声音"
			}
			textKey(word, "声音", tip).OnClick(func() {
				defer wrote(inLib)
				a.videoMuted = !a.videoMuted
				if v.played {
					v.p.SetMuted(a.videoMuted)
				}
			})
			if !big {
				textKey("放大", "放大播放", "放大播放").OnClick(func() {
					defer wrote(inLib)
					a.videoBig = clip.ID
				})
			}
		})
	})
}

// videoBigView is a video larger, over the window: Escape or a click
// beside it closes it, and it plays on in the details.
func (a *app) videoBigView() {
	defer wrote(inLib | inMemo)
	c := ui.Current()
	clip := a.lib.Find(a.videoBig)
	if clip == nil || !isVideo(clip) {
		a.videoBig = ""
		return
	}
	w, h := winSize(c)
	shade := ui.Box().Key("video-big").Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0), style.Background(style.RGBA(0, 0, 0, 0.82)), style.Align(style.Center), style.Justify(style.Center)).
		Focusable().FocusRing(false).AutoFocus().Label("放大播放")
	shut := func() {
		defer wrote(inLib)
		a.videoBig = ""
		touch()
	}
	shade.OnClick(shut).OnShortcut(0, ui.KeyEscape, shut).OverlayShortcut(0, ui.KeyEscape, shut)
	shade.Children(func() {
		ui.Column().Key("video-big-room").Style(style.Padding(16), style.Radius(14), style.Background(style.Palette.Background)).Children(func() {
			a.videoPlayer(clip, min(w-120, 1280), min(h-160, 760), true)
		})
	})
}

// The pictures of a video are taken away from the clip's job, in a queue
// of their own (a.grabs), a step at each of the window's frames: read by
// a Reader where the system has one (videoread.go), else with a player
// of its own shown in a window that is not on the screen (a Tester, which
// draws on the CPU what the system decoded), opened, its first picture
// waited for, then each time gone to and what shows kept once it changed.
// Of a video to organize, a few for the AI (grabShots), the first of
// them its poster; of a video only shown, its poster. Its time is counted
// while the window shows, for a window not seen draws no frame; and what
// could not be seen is not kept, so that it is tried again. The review of
// 0.98.0 found the clip queue held for the length of a grab, a grab timed
// out on a window put behind another, and that failure kept.

// vidShots are the pictures taken of a video for the AI, kept till the
// app is closed, and its length.
type vidShots struct {
	pics [][]byte // JPEGs, in time's order
	dur  time.Duration
}

// say tells the AI what it is sent of the video.
func (s vidShots) say() string {
	if len(s.pics) == 0 {
		return ""
	}
	return fmt.Sprintf("时长 %s，附 %d 张按时间顺序截取的画面", videoTime(s.dur), len(s.pics))
}

// frameGrab is the taking of a video's pictures, a step a frame.
type frameGrab struct {
	id     string
	forAI  bool      // the clip's organizing waits for it, and goes on once done
	reads  int       // the Reader's readings asked, the last the one waited for (videoread.go)
	readAt time.Time // when the one waited for was asked: zero when none is
	played bool      // the Reader read nothing: the player's way
	p      *ui.VideoPlayer
	tt     *ui.Tester
	at     []time.Duration
	i      int
	steps  int
	spent  time.Duration // the time it was stepped, the window showing
	lastAt time.Time
	last   uint64 // what the picture before showed, to tell a new one
	shots  vidShots
}

// grabShots is how many pictures the AI sees of a video.
const grabShots = 4

// queueGrab asks for a video's pictures: for the AI, or its poster alone.
// One for the AI goes ahead of the posters (a wall of new videos queues
// one each), and a poster's grab asked for by the AI takes its pictures
// again: its one picture was given the AI for four (the review of 0.98.3).
func (a *app) queueGrab(id string, forAI bool) {
	defer wrote(inLib)
	for k, g := range a.grabs {
		if g.id != id {
			continue
		}
		if forAI && !g.forAI {
			// Its times again, for the AI, and its time from now; not yet
			// stepped, it goes where one for the AI goes (the review of
			// 0.99.1: it waited behind the posters).
			g.forAI = true
			g.at, g.i, g.steps, g.shots.pics, g.spent = nil, 0, 0, nil, 0
			if g.p == nil && g.readAt.IsZero() {
				a.grabs = slices.Delete(a.grabs, k, k+1)
				a.grabs = slices.Insert(a.grabs, a.aiGrabAt(), g)
			}
		}
		return
	}
	g := &frameGrab{id: id, forAI: forAI}
	at := len(a.grabs)
	if forAI {
		at = a.aiGrabAt()
	}
	a.grabs = slices.Insert(a.grabs, at, g)
	a.grabsGo()
}

// grabsGo starts the loop that steps the grabs, a step a frame of the
// window (MyGo 1.0's ui.OnFrame, made with the window: grabLoop), while
// there are some and the first is not being read; it stops by itself.
// Asked as a grab is queued, a reading ends, or one may have hung. Till
// 0.120 a step was taken after each region made, and asked the next by
// making them all anew: a frame of all the window's parts for each.
func (a *app) grabsGo() {
	if a.grabLoop != nil && len(a.grabs) > 0 && !a.grabLoop.Running() {
		a.grabLoop.Start()
	}
}

// grabLoopMade makes the loop of the grabs, with the window.
func (a *app) grabLoopMade() {
	a.grabLoop = ui.OnFrame(func(ui.Frame) bool {
		a.stepGrab()
		// Not while it is read: the reading's end starts it again.
		return len(a.grabs) > 0 && a.grabs[0].readAt.IsZero()
	})
}

// aiGrabAt is where a grab for the AI goes in the queue: after those for
// the AI, and after the one being stepped.
func (a *app) aiGrabAt() int {
	at := 0
	for at < len(a.grabs) && (a.grabs[at].forAI || a.grabs[at].p != nil || !a.grabs[at].readAt.IsZero()) {
		at++
	}
	return at
}

// grabbingForAIOf tells whether a clip's organizing waits on its pictures.
func (a *app) grabbingForAIOf(id string) bool {
	for _, g := range a.grabs {
		if g.id == id && g.forAI {
			return true
		}
	}
	return false
}

// grabbingForAI tells whether a clip's organizing waits on its pictures.
func (a *app) grabbingForAI() bool {
	for _, g := range a.grabs {
		if g.forAI {
			return true
		}
	}
	return false
}

// grabDone ends a grab: its poster kept, and the organizing that waited
// for its pictures goes on.
func (a *app) grabDone(g *frameGrab) {
	defer wrote(inLib | inMemo)
	defer touch() // its poster, and the clip's organizing going on, shown
	if g.p != nil {
		g.p.Close()
	}
	if k := slices.Index(a.grabs, g); k >= 0 {
		a.grabs = slices.Delete(a.grabs, k, k+1)
	}
	cl := a.lib.Find(g.id)
	if cl != nil && len(g.shots.pics) > 0 {
		a.savePoster(cl, g.shots.pics[0], g.shots.dur)
	}
	if !g.forAI {
		return
	}
	if a.vidShots == nil {
		a.vidShots = map[string]vidShots{}
	}
	a.vidShots[g.id] = g.shots // used once when empty: tried again after
	// Its organizing, which waited, goes on first.
	a.libQueue = append([]clipJob{{g.id, true}}, a.libQueue...)
	a.nextClipJob()
}

// stepGrab takes a step of the pictures being taken: at each of the
// window's frames while it shows.
func (a *app) stepGrab() {
	defer wrote(inLib | inMemo)
	c := ui.Current()
	if len(a.grabs) == 0 || c.WindowHidden().Peek() {
		return
	}
	g := a.grabs[0]
	done := func() { a.grabDone(g) }
	now := time.Now()
	if !g.lastAt.IsZero() {
		g.spent += min(now.Sub(g.lastAt), 100*time.Millisecond) // a gap is time not shown
	}
	g.lastAt = now
	if g.p == nil && !g.played {
		a.readGrab(g)
		return
	}
	if g.p == nil {
		cl := a.lib.Find(g.id)
		if cl == nil {
			delete(a.libStatus, g.id)
			done()
			return
		}
		p, err := video.Open(a.lib.FilePath(cl))
		if err != nil {
			done()
			return
		}
		g.p = p.SetMuted(true)
		g.tt = ui.NewTester(func() { ui.Video(p).Fit(ui.Contain).Style(style.Width(style.Fill), style.Height(style.Fill)) }, 512, 288)
	}
	if g.spent > 20*time.Second || g.p.Err() != nil {
		done()
		return
	}
	g.tt.Frame()
	if !g.p.Ready() {
		return
	}
	if g.at == nil {
		g.shots.dur = g.p.Duration()
		if vw, vh := g.p.Size(); vw > 0 && vh > 0 {
			k := min(1, 512/float64(max(vw, vh)))
			g.tt.Resize(float32(max(int(float64(vw)*k), 16)), float32(max(int(float64(vh)*k), 16)))
		}
		g.at = shotTimes(g.shots.dur, g.forAI)
		g.p.Pause()
		g.tt.Frame()
		g.last = pictureSum(g.tt.Image()) // what shows before the seek
		g.p.Seek(g.at[0])
		return
	}
	g.steps++
	if g.steps < 4 {
		return // the seek's picture has not come yet
	}
	img := g.tt.Image()
	sum := pictureSum(img)
	if sum == g.last && g.steps < 60 {
		return // the picture before still shows
	}
	g.last = sum
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 72}); err == nil {
		g.shots.pics = append(g.shots.pics, buf.Bytes())
	}
	g.i++
	if g.i == len(g.at) {
		done()
		return
	}
	g.steps = 0
	g.p.Seek(g.at[g.i]) // g.last is what shows till its picture comes
}

// pictureSum tells pictures apart: a sum of a few of their pixels.
func pictureSum(img *image.RGBA) uint64 {
	var s uint64
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += max(b.Dy()/16, 1) {
		for x := b.Min.X; x < b.Max.X; x += max(b.Dx()/16, 1) {
			p := img.RGBAAt(x, y)
			s = s*31 + uint64(p.R)<<16 + uint64(p.G)<<8 + uint64(p.B)
		}
	}
	return s
}

// posterPath is where a video's poster is kept: with the app's cache, not
// the library, which is synced. Its length is in a file beside it.
func posterPath(c *library.Clip) string { return posterPathOf(c.ID) }

func posterPathOf(id string) string {
	dir, err := userCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "MyMind", "posters", id+".jpg")
}

// clipGone clears what the app keeps of a clip beside the library, once
// the clip is deleted, here or elsewhere: a video's poster and its
// length, in the app's cache, which stayed there for good. Of a clip
// taken back the poster is taken again.
func (a *app) clipGone(id string) {
	defer wrote(inLib)
	delete(a.vidPosterAsked, id)
	delete(a.vidPosterHas, id)
	delete(a.vidLens, id)
	delete(a.vidShots, id)
	p := posterPathOf(id)
	if p == "" {
		return
	}
	a.forgetPicture(p)
	a.async(func() (any, error) {
		_ = os.Remove(p)
		_ = os.Remove(strings.TrimSuffix(p, ".jpg") + ".len")
		return nil, nil
	}, func(any, error) {})
}

// savePoster keeps a video's poster and its length.
func (a *app) savePoster(c *library.Clip, pic []byte, dur time.Duration) {
	defer wrote(inLib)
	a.posterMaps()
	a.vidLens[c.ID] = dur
	p := posterPath(c)
	if p == "" || os.MkdirAll(filepath.Dir(p), 0o755) != nil {
		return
	}
	if os.WriteFile(p, pic, 0o644) == nil {
		_ = os.WriteFile(strings.TrimSuffix(p, ".jpg")+".len", []byte(strconv.FormatInt(int64(dur/time.Millisecond), 10)), 0o644)
		a.forgetPicture(p) // read as missing before: read again
		a.vidPosterHas[c.ID] = true
	}
}

// videoLen is a video's length, as kept with its poster: 0 when unknown
// (lookPoster reads it).
func (a *app) videoLen(c *library.Clip) time.Duration { return a.vidLens[c.ID] }

// lookPoster looks, once a run and away from the window's work, for a
// video's poster and its length: a grab is queued when there is none.
// Nothing that reads a file belongs in a frame.
func (a *app) lookPoster(c *library.Clip) {
	defer wrote(inLib)
	if a.vidPosterAsked[c.ID] {
		return
	}
	a.posterMaps()
	a.vidPosterAsked[c.ID] = true
	p, id := posterPath(c), c.ID
	if p == "" {
		return
	}
	a.async(func() (any, error) {
		if _, err := os.Stat(p); err != nil {
			return nil, err
		}
		var d time.Duration
		if b, err := os.ReadFile(strings.TrimSuffix(p, ".jpg") + ".len"); err == nil {
			if ms, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil {
				d = time.Duration(ms) * time.Millisecond
			}
		}
		return d, nil
	}, func(v any, err error) {
		defer wrote(inLib)
		if err != nil {
			a.queueGrab(id, false)
			return
		}
		a.vidPosterHas[id] = true
		if d, _ := v.(time.Duration); d > 0 {
			a.vidLens[id] = d
		}
	})
}

// posterMaps makes the maps of the posters, each that is not: one made
// before the others was replaced with them (the review of 0.99.1).
func (a *app) posterMaps() {
	defer wrote(inLib)
	if a.vidPosterAsked == nil {
		a.vidPosterAsked = map[string]bool{}
	}
	if a.vidPosterHas == nil {
		a.vidPosterHas = map[string]bool{}
	}
	if a.vidLens == nil {
		a.vidLens = map[string]time.Duration{}
	}
}
