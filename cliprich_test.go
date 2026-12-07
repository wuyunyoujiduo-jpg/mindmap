package main

import (
	"bytes"
	"image"
	pngenc "image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// A 随记's words are written as they show: a [[ offers at the caret what
// to link to, the arrows and Enter taking one; a # the tags; a selection
// has its bar of formats; and the words are kept plain.
func TestClipRichWriting(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	other, _ := a.addClipText("接口说明文档", "手动")
	other.Title = "接口说明"
	a.saveClip(other)
	tagged, _ := a.addClipText("周会 #周会", "手动")
	note, _ := a.addClipText("登录接口要改", "手动")
	showWall(a, tt)
	a.libSel = note.ID
	tt.Frame()
	if d := a.clipDocs["clip-text"]; d == nil || d.id != note.ID {
		t.Fatalf("the words are not rich: %q", tt.Texts())
	}
	if err := tt.Click("资料内容"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	toEnd(a, "clip-text")
	tt.Frame()
	tt.Type("，见[[接口")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("↑↓ 选择 · 回车选中 · Esc 收起") || !tt.HasText("接口说明") {
		t.Fatalf("nothing offered at the caret: %q", tt.Texts())
	}
	snapshot(t, tt, "clip-rich-offers")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	if want := "登录接口要改，见<clip:" + other.ID + "> "; note.Text != want {
		t.Fatalf("the link chosen: %q, want %q", note.Text, want)
	}
	tt.Type("#周")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("#周会") {
		t.Fatalf("no tag offered: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape) // put away: the words stay
	tt.Frame()
	if tt.HasText("↑↓ 选择 · 回车选中 · Esc 收起") || !strings.HasSuffix(note.Text, "#周") {
		t.Fatalf("Escape: %q %q", note.Text, tt.Texts())
	}
	tt.Type("会 好")
	tt.Frame()
	if !strings.HasSuffix(note.Text, "#周会 好") || !slicesHas(note.Tags, "周会") {
		t.Fatalf("a tag typed: %q %v", note.Text, note.Tags)
	}
	_ = tagged
	// All of it selected: the bar of formats, bold.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("粗体") || !tt.HasText("把选中的设为密码") {
		t.Fatalf("no bar over what is selected: %q", tt.Texts())
	}
	snapshot(t, tt, "clip-rich-format")
	if err := tt.Click("粗体"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !strings.HasPrefix(note.Text, "**登录接口要改，见**<clip:") {
		t.Fatalf("bold: %q", note.Text)
	}
	a.keepTyped()
	if back := a.lib.Find(note.ID); back == nil || back.Text != note.Text {
		t.Fatal("not kept")
	}
}

// toEnd puts the caret of the words edited at key at their end.
func toEnd(a *app, key string) {
	d := a.clipDocs[key]
	n := d.doc.Text().Len()
	d.doc.SetSelection(n, n)
}

func slicesHas(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Words that would not come back the same, or that hold a secret, are
// written in the field of plain words, as before.
func TestClipRichFallsBack(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	note, _ := a.addClipText("3. 从三开始的列表", "手动")
	secret, _ := a.addClipText("家里的 wifi "+library.MarkOpen+"plumtree"+library.MarkClose+" 在楼下", "手动")
	showWall(a, tt)
	for _, cl := range []*library.Clip{note, secret} {
		a.libSel = cl.ID
		a.clipDocs = nil
		tt.Frame()
		tt.Frame()
		if d := a.clipDocs["clip-text"]; d != nil && d.id == cl.ID {
			t.Errorf("%q edited as rich text", cl.Text)
		}
	}
}

// 展开写: a 随记 written in a wide column, the bar of formats at its foot,
// and back to its details by 收起.
func TestClipWide(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	note, _ := a.addClipText("## 接口改版\n- 先灰度\n- [ ] 写迁移说明\n> 观察一周", "手动")
	showWall(a, tt)
	a.libSel = note.ID
	tt.Frame()
	if err := tt.Click("展开写"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.collect.wide != note.ID || !tt.HasText("收起") || !tt.HasText("粗体") || tt.HasText("资料菜单") {
		t.Fatalf("not wide: %q", tt.Texts())
	}
	snapshot(t, tt, "clip-wide")
	if err := tt.Click("资料内容"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	toEnd(a, "wide-text")
	tt.Frame()
	tt.Type("\n再全量")
	tt.Frame()
	if !strings.HasSuffix(note.Text, "> 观察一周\n> 再全量") && !strings.HasSuffix(note.Text, "\n再全量") {
		t.Fatalf("typed: %q", note.Text)
	}
	if err := tt.Click("收起"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.collect.wide != "" || a.libSel != note.ID || !tt.HasText("资料菜单") {
		t.Fatalf("not back to the details: %q", tt.Texts())
	}
}

// A #tag typed is in the accent at once, its words split and the same.
func TestTagSpans(t *testing.T) {
	accent := style.RGBA(1, 2, 3, 1)
	spans := tagSpans([]ui.Span{{Text: "周会 #周会 好"}, {Text: "#设计", Style: style.FontWeight(700)}, {Text: "a#b"}}, accent)
	var words, tags []string
	for _, s := range spans {
		words = append(words, s.Text)
		if style.Resolve(s.Style).TextColor() == accent {
			tags = append(tags, s.Text)
		}
	}
	if strings.Join(words, "") != "周会 #周会 好#设计a#b" || strings.Join(tags, ",") != "#周会" {
		t.Fatalf("words %q, tags %q", words, tags)
	}
	spans = tagSpans([]ui.Span{{Text: "开会 "}, {Text: "#设计", Style: style.FontWeight(700)}}, accent)
	if len(spans) != 2 || style.Resolve(spans[1].Style).TextColor() != accent || style.Resolve(spans[1].Style).FontWeight() != 700 {
		t.Fatalf("a tag after a space in the span before: %+v", spans)
	}
}

// A picture pasted into a clip's words (a topic's note copied) is kept as
// a clip of its own, a link to it in its place: the words keep no picture.
func TestClipRichPictureOut(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.LibraryManual = true
	dir := model.AssetsDir(a.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	png := filepath.Join(dir, "p.png")
	if err := os.WriteFile(png, tinyPNG(t), 0o644); err != nil {
		t.Fatal(err)
	}
	note, _ := a.addClipText("看图", "手动")
	showWall(a, tt)
	a.libSel = note.ID
	tt.Frame()
	if err := tt.Click("资料内容"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	d := a.clipDocs["clip-text"]
	toEnd(a, "clip-text")
	d.doc.InsertAttachment(&richtext.Attachment{Name: "图片", URL: assetScheme + "p.png", Width: 10, Height: 10})
	tt.Frame()
	tt.Frame()
	if !strings.HasPrefix(note.Text, "看图<clip:") || len(a.lib.Clips) != 2 || a.lib.Clips[0].Kind != library.KindImage && a.lib.Clips[1].Kind != library.KindImage {
		t.Fatalf("the picture: %q, %d clips", note.Text, len(a.lib.Clips))
	}
}

func tinyPNG(t *testing.T) []byte {
	var b bytes.Buffer
	if err := pngenc.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
