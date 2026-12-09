package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/wuyunyoujiduo-jpg/mindmap/internal/homewidget"
)

// The widget on a phone's home screen (internal/homewidget): today's tasks
// as 今天 counts them (dueToday: what is late first), a tap away from the
// app's 今天 and its ＋ from 记一条. The app gives it its words as they
// change, at the tick's two seconds, of what is already gathered: nothing
// read of the disk for it, and nothing given that it has already.

// homeBoard is the phone's widget, nil elsewhere or where it cannot be.
func homeBoard() homewidget.Board {
	if !onPhone {
		return nil
	}
	b, err := homewidget.NewBoard()
	if err != nil {
		return nil
	}
	return b
}

// boardLines is how many of today's tasks the widget shows; the rest are
// said in a count.
const boardLines = 6

// boardText is what the widget shows of today: a head with the count, and
// a task a line, the late marked.
func (a *app) boardText(now time.Time) (head, body string) {
	due := a.dueToday(now)
	day := today(now)
	if len(due) == 0 {
		done := len(a.doneToday(now))
		if done > 0 {
			return "今天", fmt.Sprintf("今天的都做完了，做了 %d 件", done)
		}
		return "今天", "今天没有要做的"
	}
	var b strings.Builder
	for i, it := range due {
		if i == boardLines {
			fmt.Fprintf(&b, "\n还有 %d 件", len(due)-boardLines)
			break
		}
		if i > 0 {
			b.WriteByte('\n')
		}
		title := strings.Join(strings.Fields(it.node.Title), " ")
		if title == "" {
			title = "（无标题）"
		}
		if it.late(day) {
			b.WriteString("逾期 · ")
		} else {
			b.WriteString("○ ")
		}
		b.WriteString(title)
	}
	return fmt.Sprintf("今天 · %d 件要做", len(due)), b.String()
}

// boardTick gives the widget today's words when they are not what it has.
func (a *app) boardTick(now time.Time) {
	defer wrote(inTasks)
	if a.board == nil {
		return
	}
	head, body := a.boardText(now)
	if head == a.boardHead && body == a.boardBody {
		return
	}
	if err := a.board.Show(head, body); err != nil {
		return // tried again at the next tick
	}
	a.boardHead, a.boardBody = head, body
}
