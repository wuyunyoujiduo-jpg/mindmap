package main

import (
	"strings"
	"testing"
)

// 问 AI of a topic opens the AI on its branch, the field ready to write
// in, with questions of that topic offered.
func TestAskAboutTopic(t *testing.T) {
	a, tt := newTestApp(t)
	a.cfg.AIKey = "sk-ant-test"
	slow := find(t, a, "列表加载慢")
	a.askAboutTopic(slow.ID)
	tt.Frame()
	tt.Frame()
	if !a.aiOpen || a.ai.scope != scopeSubtree || a.selected != slow.ID {
		t.Fatalf("open %v, scope %d, chosen %q", a.aiOpen, a.ai.scope, a.selected)
	}
	if !tt.Focused("AI 消息") {
		t.Fatal("the field does not take the keyboard")
	}
	if !tt.HasText("「列表加载慢」还缺哪些要考虑的？") {
		t.Fatalf("texts %q", tt.Texts())
	}
	tt.Type("为什么慢")
	tt.Frame()
	if !strings.Contains(a.ai.draft, "为什么慢") {
		t.Fatalf("draft %q", a.ai.draft)
	}
	snapshot(t, tt, "ai-topic")
}
