package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Asked on 今天, the AI is given the projects, not what 收集 holds, and
// lists the tasks of all of them by a tool the app answers: which
// projects are stuck was a question it had nothing to answer by.
func TestAIKnowsTheProjects(t *testing.T) {
	a, tt := newTestApp(t)
	if _, err := a.createMapFromAI(&aiNewMap{Name: "发布计划", Outline: "- [ ] 写公告\n- [ ] 打包\n- [ ] 发邮件"}, nil); err != nil {
		t.Fatal(err)
	}
	day := today(testNow) // Saturday the 10th of October 2026
	set := func(title string, fn func(task *model.Task)) {
		t.Helper()
		if !a.editTask(taskNamed(t, a, title), "测试", func(n *model.Node) { fn(n.Task) }) {
			t.Fatalf("%s not changed", title)
		}
	}
	on := func(n int) *time.Time { d := day.AddDate(0, 0, n); return &d }
	set("写公告", func(task *model.Task) { task.Due = on(-3) })
	set("打包", func(task *model.Task) { task.Due, task.Status = on(1), model.StatusDoing })
	set("发邮件", func(task *model.Task) { task.Status, task.DoneAt = model.StatusDone, on(-1) })
	a.flush()

	text, n := a.projectsText()
	if n != len(a.files) || !strings.Contains(text, "「发布计划」") ||
		!strings.Contains(text, "没做完 2 项（进行中 1，逾期 1，本周到期 2）；本周做完 1 项；最近一次做完任务 2026-10-09（昨天）") ||
		!strings.Contains(text, "逾期最久的：写公告") {
		t.Fatalf("list_projects, %d of %d maps:\n%s", n, len(a.files), text)
	}
	late, n := a.tasksText("late", "")
	if n != 1 || !strings.Contains(late, "[发布计划] 写公告（待做，2026-10-07，逾期 3 天）") {
		t.Fatalf("list_tasks late, %d:\n%s", n, late)
	}
	if done, n := a.tasksText("done_week", a.mapKey(a.path)); n != 1 || !strings.Contains(done, "发邮件") || !strings.Contains(done, "10-09 做完") {
		t.Fatalf("list_tasks done_week, %d:\n%s", n, done)
	}
	if doing, n := a.tasksText("doing", a.mapKey(a.path)); n != 1 || !strings.Contains(doing, "打包") {
		t.Fatalf("list_tasks doing, %d:\n%s", n, doing)
	}
	if none, n := a.tasksText("open", "没有的.mm"); n != 0 || !strings.Contains(none, "找不到这张导图") {
		t.Fatalf("a map that is not: %q", none)
	}
	// What it says is late is what 今天 has as late.
	lateShown := 0
	for _, it := range a.taskItems() {
		if it.late(day) {
			lateShown++
		}
	}
	if lateShown != 1 {
		t.Fatalf("%d late on 今天", lateShown)
	}

	fake := &fakeClaude{replies: []string{`{
		"id": "m1", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
		"stop_reason": "tool_use",
		"content": [{"type": "tool_use", "id": "toolu_1", "name": "list_tasks", "input": {"which": "late", "map": ""}}],
		"usage": {"input_tokens": 10, "output_tokens": 10}
	}`, `{
		"id": "m2", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
		"stop_reason": "end_turn",
		"content": [{"type": "text", "text": "「发布计划」卡住了：写公告逾期 3 天。"}],
		"usage": {"input_tokens": 10, "output_tokens": 10}
	}`}}
	a.sendAI = fake.send
	a.cfg.AIKey = "sk-ant-test"

	// In the map, the question brings the map.
	if a.aiOnProjects() || a.chatKey() != a.path {
		t.Fatal("a map shown is asked of as all the projects")
	}
	a.goToday()
	tt.Frame()
	if !a.aiOnProjects() || !strings.HasPrefix(a.chatKey(), "projects:") {
		t.Fatalf("今天 is not asked of as the projects: key %q", a.chatKey())
	}
	if err := tt.Click("AI 助手"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("· 关于所有项目") || !tt.HasText("这周哪些项目卡住了？") {
		t.Fatalf("texts %q", tt.Texts())
	}
	snapshot(t, tt, "ai-projects-empty")
	if err := tt.Click("这周哪些项目卡住了？"); err != nil {
		t.Fatal(err)
	}
	for range 4 {
		tt.Frame()
	}
	if len(fake.requests) != 2 {
		t.Fatalf("%d requests", len(fake.requests))
	}
	first, _ := json.Marshal(fake.requests[0].Messages)
	if !strings.Contains(string(first), "项目概况：") || !strings.Contains(string(first), "用户正在看「今天」页") ||
		!strings.Contains(string(first), "「发布计划」") || !strings.Contains(string(first), "今天要做的和已逾期的") ||
		strings.Contains(string(first), "资料库：") {
		t.Fatalf("the question brought:\n%s", first)
	}
	names := ""
	for _, tool := range fake.requests[0].Tools {
		names += tool.OfTool.Name + " "
	}
	if !strings.Contains(names, "list_projects") || !strings.Contains(names, "list_tasks") || strings.Contains(names, "propose_edits") {
		t.Fatalf("tools %s", names)
	}
	second, _ := json.Marshal(fake.requests[1].Messages)
	if !strings.Contains(string(second), "逾期 3 天") {
		t.Fatalf("the tool's answer:\n%s", second)
	}
	if !tt.HasText("📋 列出各项目逾期的任务：1 项") {
		t.Fatalf("texts %q", tt.Texts())
	}
	snapshot(t, tt, "ai-projects")

	// 项目 too; 收集 is asked of as before.
	a.showProjects()
	if !a.aiOnProjects() || !strings.Contains(a.projectsSnapshot(), "用户正在看「项目」页") {
		t.Fatal("项目 is not asked of as the projects")
	}
	a.goCollect()
	if a.aiOnProjects() || !strings.HasPrefix(a.chatKey(), "library:") {
		t.Fatal("收集 is asked of as the projects")
	}
}
