package main

import (
	"testing"

	"github.com/egoist/mygo/ui/richtext"
)

func label(link string) string { return "「" + link + "」" }

// A clip's words read as rich text and written back are the same: what
// the rich text editor's own Markdown changed (a_b, #标签, two lines, the
// spaces a line begins with) is left as it was.
func TestClipTextKeptAsWritten(t *testing.T) {
	for _, s := range []string{
		"",
		"登录接口要支持短信验证码，旧的 /v1/login 先保留三个月。",
		"a_b_c and 2*3*4 = 24",
		"第一行\n第二行\n\n第三段",
		"- 列表一\n- 列表二\n  - 下一级",
		"1. 一\n2. 二\n3. 三",
		"# 标题\n正文",
		"**粗体** 和 *斜体* 和 ~~删掉~~ 和 `代码`",
		"参考 <clip:abc123> 和 <mindmap:项目/a#n1> 和 <skill:写周报>",
		"https://example.com/a_b?x=1&y=2 看这里",
		"#安全 要过一遍 #周会",
		"  缩进的行\n\t制表",
		"价格 $5 [备注] (括号) > 不是引用",
		"> 引用一句",
		"行尾两个空格  \n下一行",
		"- [ ] 待办\n- [x] 完成",
		"[文档](https://example.com/doc)",
		"```\nfunc main() {\n\tprintln(1)\n}\n```\n之后",
		"** 不是粗体 ** 和 *不是 斜体* 吗",
	} {
		if !clipRichOK(s, label) {
			t.Errorf("not the same:\n in %q\nout %q", s, clipTextOf(parseClipText(s, label), label))
		}
	}
}

// What the editor makes is written so that it is read back the same.
func TestClipTextOfEdits(t *testing.T) {
	text := richtext.TextOf(
		richtext.Paragraph{Style: richtext.ParagraphStyle{Heading: 2}, Runs: []richtext.Run{{Text: "标题"}}},
		richtext.Paragraph{Runs: []richtext.Run{{Text: "很"}, {Text: "重要 ", Attributes: richtext.Attributes{Weight: 700}}, {Text: "的事，见"}, {Text: "接口说明", Attributes: richtext.Attributes{Link: "clip:x1"}}}},
		richtext.Paragraph{Style: richtext.ParagraphStyle{List: richtext.Numbers}, Runs: []richtext.Run{{Text: "一"}}},
		richtext.Paragraph{Style: richtext.ParagraphStyle{List: richtext.Numbers}, Runs: []richtext.Run{{Text: "二"}}},
	)
	got := clipTextOf(text, label)
	want := "## 标题\n很**重要** 的事，见<clip:x1>\n1. 一\n2. 二"
	if got != want {
		t.Fatalf("\n got %q\nwant %q", got, want)
	}
	if !clipRichOK(got, label) {
		t.Fatalf("not read back the same: %q", clipTextOf(parseClipText(got, label), label))
	}
}

// What would not come back the same is said so, and edited as words. A
// link of a note's kind, [名字](clip:abc), is words, as it was.
func TestClipTextNotRich(t *testing.T) {
	for _, s := range []string{
		"3. 从三开始的列表", // numbered anew from 1
	} {
		if clipRichOK(s, label) {
			t.Errorf("%q taken as rich", s)
		}
	}
}

// Words typed by a link, or in its name, are the user's, and kept round
// it; a link's name alone is the app's.
func TestClipTextTypedByLink(t *testing.T) {
	for _, c := range []struct {
		run  string
		want string
	}{
		{"「clip:x1」", "<clip:x1>"},
		{"「clip:x1」吧", "<clip:x1>吧"},
		{"见「clip:x1」", "见<clip:x1>"},
		{"改了名", "<clip:x1>"},
	} {
		text := richtext.TextOf(richtext.Paragraph{Runs: []richtext.Run{{Text: c.run, Attributes: richtext.Attributes{Link: "clip:x1"}}}})
		if got := clipTextOf(text, label); got != c.want {
			t.Errorf("%q: got %q, want %q", c.run, got, c.want)
		}
	}
	web := richtext.TextOf(richtext.Paragraph{Runs: []richtext.Run{{Text: "https://a.com/x 好的", Attributes: richtext.Attributes{Link: "https://a.com/x"}}}})
	if got := clipTextOf(web, label); got != "https://a.com/x 好的" {
		t.Errorf("an address typed by: %q", got)
	}
}
