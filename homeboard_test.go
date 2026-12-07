package main

import (
	"strings"
	"testing"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// shownBoard is a widget that keeps what it is given.
type shownBoard struct{ shown [][2]string }

func (b *shownBoard) Show(head, body string) error {
	b.shown = append(b.shown, [2]string{head, body})
	return nil
}

// The widget on the home screen shows today's tasks as 今天 counts them,
// the late first and marked, and is given them again only when they change.
func TestHomeBoardShowsToday(t *testing.T) {
	a, _ := newTestApp(t)
	b := &shownBoard{}
	a.board = b
	a.boardTick(testNow)
	if len(b.shown) != 1 || b.shown[0][1] != "今天没有要做的" {
		t.Fatalf("an empty day: %q", b.shown)
	}
	a.addTask("今天 买菜", nil)
	a.addTask("交报告", nil)
	yesterday := today(testNow).AddDate(0, 0, -1)
	a.editTask(taskNamed(t, a, "交报告"), "", func(n *model.Node) { n.Task.Due = &yesterday })
	a.boardTick(testNow)
	a.boardTick(testNow) // nothing changed: nothing given
	if len(b.shown) != 2 {
		t.Fatalf("given %d times: %q", len(b.shown), b.shown)
	}
	head, body := b.shown[1][0], b.shown[1][1]
	if head != "今天 · 2 件要做" || body != "逾期 · 交报告\n○ 买菜" {
		t.Fatalf("shows %q / %q", head, body)
	}
	for _, name := range []string{"买菜", "交报告"} {
		a.editTask(taskNamed(t, a, name), "", func(n *model.Node) { n.Task.Status = model.StatusDone; n.Task.DoneAt = &testNow })
	}
	a.boardTick(testNow)
	if last := b.shown[len(b.shown)-1]; last[0] != "今天" || !strings.HasPrefix(last[1], "今天的都做完了") {
		t.Fatalf("all done: %q", last)
	}
}
