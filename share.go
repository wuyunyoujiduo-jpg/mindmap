package main

import (
	"fmt"

	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/sharein"
)

// What comes in from outside the app (0.110, the user's: a link or words
// met in another app were copied, MyMind opened, and pasted): on a phone
// the system's share sheet lists MyMind (internal/sharein); on a computer
// a mymind:// address, which a bookmark of the browser opens (shareMark),
// and files dropped on the app's icon in the Dock. What comes is kept in
// 收集 at once, shown there and said, with 撤销.

// urlScheme is the app's addresses' (mygo.json's urlSchemes).
const urlScheme = "mymind"

// incoming is one thing given to the app from outside it.
type incoming struct {
	text    string   // words, or a web address
	subject string   // the title given with it, as a page's
	url     string   // the page it is of
	files   []string // files to keep
	ours    bool     // the files are the app's copies, removed once kept
}

// shareInbox is what the share sheet gives, where there is one: Android.
func shareInbox() sharein.Inbox {
	if !onPhone {
		return nil
	}
	in, err := sharein.NewInbox()
	if err != nil {
		return nil
	}
	return in
}

// takeShared keeps what was shared since the app last looked: as it opens
// and whenever it is come back to, which the share sheet brings it to.
func (a *app) takeShared() {
	defer wrote(inServices)
	if a.inbox == nil {
		return
	}
	for _, s := range a.inbox.Take() {
		a.receive(incoming{text: s.Text, subject: s.Subject, files: s.Files, ours: true})
	}
}

// openURL takes a mymind:// address: mymind://add?url=…&title=…&text=…,
// a page and the words chosen on it, or words alone; mymind://note,
// mymind://voice and mymind://today, the phone's shortcuts.
func (a *app) openURL(raw string) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != urlScheme {
		return
	}
	switch cmpOr(u.Host, strings.Trim(u.Opaque, "/")) {
	case "add":
	// A phone's icon held (sharein's shortcuts, 0.115): what is done most
	// away from a computer, straight from the home screen.
	case "note": // 记一条: today's bar open, its line taking the words
		a.goPlace(placeToday)
		a.openBar()
		return
	case "voice": // 说一条: the microphone, as its key at the bar
		a.goPlace(placeToday)
		if a.listener != nil && !a.voice.on {
			a.listen()
		}
		return
	case "today":
		a.goPlace(placeToday)
		return
	default:
		a.tell("MyMind 不认识这个链接：" + raw)
		return
	}
	q := u.Query()
	a.receive(incoming{text: q.Get("text"), subject: q.Get("title"), url: q.Get("url")})
}

// openFile keeps a file given to the app by the system: dropped on its icon,
// or opened with it.
func (a *app) openFile(path string) {
	a.receive(incoming{files: []string{path}})
}

// receive keeps what came in: a page as a link (the words chosen on it its
// note), words as a 随记, files as clips of their own; then shows 收集 with
// the last of them chosen and says so, with 撤销.
func (a *app) receive(in incoming) {
	defer wrote(inLib | inMemo)
	var kept []*library.Clip
	fail := ""
	// What was there before: one shared again is said as kept already,
	// and 撤销 is not to take it away (it trashed the clip the user had).
	had := map[string]bool{}
	for _, c := range a.lib.Clips {
		had[c.ID] = true
	}
	text := strings.TrimSpace(in.text)
	link := strings.TrimSpace(in.url)
	subject := strings.TrimSpace(in.subject)
	if link == "" && library.IsURL(text) {
		link, text = text, ""
	}
	switch {
	case link != "" && library.IsURL(link):
		c := &library.Clip{Kind: library.KindLink, URL: link, Source: "分享"}
		if subject != link {
			c.Title = subject
		}
		c.Note = text // what was chosen on the page: the page's own words come with it later
		if c, err := a.kept(c, a.lib.Add(c, a.now())); err == nil {
			kept = append(kept, c)
		} else {
			fail = err.Error()
		}
	case text != "":
		if subject != "" && !strings.Contains(text, subject) {
			text = subject + "\n" + text
		}
		if c, err := a.addClipText(text, "分享"); err == nil {
			kept = append(kept, c)
		} else {
			fail = err.Error()
		}
	}
	done := func() {
		var fresh []*library.Clip
		for _, c := range kept {
			if !had[c.ID] {
				fresh = append(fresh, c)
			}
		}
		a.received(fresh, fail)
	}
	if len(in.files) == 0 {
		done()
		return
	}
	a.keepFiles(in.files, "分享", func(out []*library.Clip, failed int, first error) {
		kept = append(kept, out...)
		if failed > 0 {
			fail = filesFailed(failed, len(out), first)
		}
		if in.ours {
			for _, f := range in.files {
				os.Remove(f)
				os.Remove(filepath.Dir(f)) // the folder it was copied into, if empty
			}
		}
		done()
	})
}

// received shows what was kept, and says it, with 撤销, or why nothing was.
func (a *app) received(kept []*library.Clip, fail string) {
	defer wrote(inLib | inMemo)
	if len(kept) == 0 {
		if fail != "" {
			a.tell("没能收进来：" + fail)
		}
		return
	}
	a.showLibrary()
	a.libSel = kept[len(kept)-1].ID
	msg := "已收进收集：" + kept[len(kept)-1].Label()
	if len(kept) > 1 {
		msg = fmt.Sprintf("已收进收集 %d 条", len(kept))
	}
	if fail != "" {
		msg += "；" + fail
	}
	ids := make([]string, len(kept))
	for i, c := range kept {
		ids[i] = c.ID
	}
	a.tellUndo(msg, func() {
		defer wrote(inLib | inMemo)
		for _, id := range ids {
			if _, err := a.lib.Trash(id, a.now()); err == nil {
				a.clipGone(id)
				if a.libSel == id {
					a.libSel = ""
				}
			}
		}
		a.noteLibraryWrite()
		a.emptyTrashLater()
	})
}

// shareMark is a bookmark's address for a browser: the page shown, its
// title and the words chosen on it, sent to MyMind by mymind://.
const shareMark = `javascript:(()=>{const e=encodeURIComponent;location.href='mymind://add?url='+e(location.href)+'&title='+e(document.title)+'&text='+e(String(getSelection()))})()`

// shareSettings says the ways in from elsewhere, in the settings' 资料整理.
func (a *app) shareSettings() {
	rowsField("从别处收进来", "收进来的都在收集里，标着来源「分享」。", func() {
		if onPhone {
			setRow("系统分享", "在别的 App 里点分享，选「收进 MyMind」：网页、文字、图片、视频和 PDF 都行", func() {})
			return
		}
		setRow("浏览器书签", "复制后在浏览器里新建一个书签，把网址换成它；在网页上点这个书签，就把网页和选中的文字收进来", func() {
			button("复制书签").OnClick(func() {
				defer wrote(inServices)
				a.plat.CopyText(shareMark)
				a.tell("已复制，去浏览器里新建书签粘贴进网址")
			})
		})
		setLine()
		setRow("拖到程序坞", "把图片、PDF、视频或文本文件拖到程序坞里的 MyMind 图标上", func() {})
	})
	rowsField("从别的笔记应用导入", "每条笔记成为一条随记，带着时间、标签和图片；笔记之间的链接保留。不会发给 AI。", func() {
		setRow("flomo、Notion", "flomo 导出的 HTML，Notion 导出的 Markdown（zip 或解压后的文件夹）", func() {
			button("选择文件…").OnClick(func() {
				a.askImportNotesFile()
			})
		})
		if onPhone { // a phone's files are chosen one by one
			return
		}
		setLine()
		setRow("Obsidian 或文件夹", "Obsidian 的库，或者任意一个放着 Markdown 笔记的文件夹", func() {
			button("选择文件夹…").OnClick(func() {
				a.askImportNotesFolder()
			})
		})
	})
}
