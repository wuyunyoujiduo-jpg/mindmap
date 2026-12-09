package main

import (
	"regexp"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A thought and a task are kept each as what it is, a clip of 收集 and a
// topic of a map, and one is made of the other by a link: the task made
// of a thought links to it (clip:id), and the thought stays, with its
// tags, its picture and what the AI made of it; a task kept as a thought
// has its name and its note written down, and links to that.

// clipToTask makes a task of a clip, in the inbox: its first line names
// it, and it links to the clip, which stays in 收集.
func (a *app) clipToTask(cl *library.Clip) {
	defer wrote(inLib | inTasks | inMemo)
	title := cl.Label()
	if isMemo(cl) {
		title = sealedOut(cl.Text)
	}
	title, _, _ = strings.Cut(strings.TrimSpace(refToken.ReplaceAllString(title, "")), "\n")
	title = strings.NewReplacer("**", "", "- ", "").Replace(title)
	if bare := strings.TrimSpace(tagInTitle.ReplaceAllString(title, "")); bare != "" {
		title = bare // its tags are the task's own
	}
	title = strings.Join(strings.Fields(title), " ")
	if title == "" {
		title = cl.Label()
	}
	if r := []rune(title); len(r) > 60 {
		title = string(r[:60]) + "…"
	}
	n := model.NewNode(title)
	n.SetStatus(model.StatusTodo, a.now())
	n.Links = []string{clipScheme + cl.ID}
	if cl.URL != "" {
		n.Links = append(n.Links, cl.URL)
	}
	n.Tags = slices.Clone(cl.Tags)
	err := a.ensureInbox()
	if err == nil {
		err = a.editMapAt(a.inboxPath(), "随记转成任务", func(f *model.File) error {
			f.Sheets[0].Root.Children = append(f.Sheets[0].Root.Children, n)
			return nil
		})
	}
	if err != nil {
		a.tell("没有转成：" + err.Error())
		return
	}
	a.tasks.read = time.Time{}
	a.tell("已转成任务，在收件箱：" + title)
}

// taskToMemo keeps a task's name and note as a thought of 收集. With
// keep, the task stays and links to it; else the task is no more.
func (a *app) taskToMemo(it taskItem, keep bool) {
	defer wrote(inTasks)
	a.saveTaskDrafts()
	var cl *library.Clip
	if had := a.taskClips(it.node); len(had) > 0 && !keep {
		cl = had[0] // it has its thought already: only the task goes
	} else {
		text := it.node.Title
		if note := strings.TrimSpace(it.node.Note); note != "" {
			text += "\n\n" + note
		}
		var err error
		if cl, err = a.addMemo(text, "任务"); err != nil {
			a.tell("没有存下：" + err.Error())
			return
		}
		if len(it.node.Tags) > 0 {
			for _, tag := range it.node.Tags {
				if !slices.Contains(cl.Tags, tag) {
					cl.Tags = append(cl.Tags, tag)
				}
			}
			a.saveClip(cl)
		}
	}
	if keep {
		ref := clipScheme + cl.ID
		a.editTask(it, "任务存为随记", func(n *model.Node) {
			if !slices.Contains(n.Links, ref) {
				n.Links = append(n.Links, ref)
			}
		})
		a.tell("已存为随记，任务上有它的链接")
		return
	}
	// Taken away as a task deleted is, with the way back (0.114.1: it went
	// for good): the thought stays in 收集 either way.
	back, err := a.removeTask(it)
	if err != nil {
		a.tell("随记存下了，任务没有去掉：" + err.Error())
		return
	}
	if a.tasks.sel == it.key() {
		a.tasks.sel, a.tasks.draftOf = "", ""
	}
	a.tasks.read = time.Time{}
	a.tellUndo("已改成随记，在收集里", back)
}

// tagInTitle is a tag written in a thought's words.
var tagInTitle = regexp.MustCompile(`#[^\s#]+`)

// taskClips are the clips a task links to.
func (a *app) taskClips(n *model.Node) []*library.Clip {
	defer wrote(inLib | inMemo)
	var out []*library.Clip
	for _, l := range n.Links {
		if id, ok := strings.CutPrefix(l, clipScheme); ok && a.lib != nil {
			if cl := a.lib.Find(id); cl != nil {
				out = append(out, cl)
			}
		}
	}
	return out
}

// taskThoughts shows, in a task's details, the thoughts it links to, each
// read there and opened in 收集 by a click. With none, nothing: to keep the
// task as one, or to make it one, is in the task's menu (taskMenu), not a
// section saying there is none with two keys under it (0.114.1).
func (a *app) taskThoughts(it taskItem) {
	c := ui.Current()
	t := themeNow(c)
	clips := a.taskClips(it.node)
	if len(clips) == 0 {
		return
	}
	section(iconPencil, "随记", nil, func() {
		for _, cl := range clips {
			card := paper(ui.Column().Key("thought:"+cl.ID).Style(s.Padding(10, 12), s.Gap(4), s.Radius(radiusRow), s.Width(s.Fill), s.Cursor(s.CursorPointer)).Label("打开随记 "+refName(cl)).Tooltip("在收集里打开"), t)
			card.OnClick(func() {
				a.later(func() {
					defer wrote(inLib)
					a.saveTaskDrafts()
					a.openList(kindAll, "")
					a.libSel = cl.ID
				})
			})
			card.Children(func() {
				defer wrote(inLib | inMemo)
				body := library.Mask(cl.Text) // as on the wall
				if !isMemo(cl) || strings.TrimSpace(body) == "" {
					body = cl.Label()
				}
				a.noteText(body, textSmall+1, 6)
			})
		}
	})
}
