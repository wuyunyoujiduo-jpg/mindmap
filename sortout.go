package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Sorting out the inbox: what is written down quickly lands there, and
// the AI says, for each task, the topic of a map it belongs under. Each
// suggestion is shown on its task, to take or to leave: nothing moves by
// itself.

// taskPlace is where the AI would put a task: a topic of a map.
type taskPlace struct {
	path, sheet, node string
	label             string // 导图 › 主题 › 主题
}

const placeSystem = "你帮用户把收件箱里的任务归到合适的导图主题下。只根据给出的主题列表选择，拿不准的任务不要归。"

// suggestPlaces asks the AI where the open tasks of the inbox belong.
func (a *app) suggestPlaces() {
	if a.tasks.placing {
		return
	}
	if providerKey(a.cfg) == "" {
		a.tell("先在 AI 设置里选好模型")
		a.openKeySettings()
		return
	}
	var tasks []taskItem
	for _, it := range a.taskItems() {
		if it.path == a.inboxPath() && !it.done() {
			tasks = append(tasks, it)
		}
	}
	if len(tasks) == 0 {
		return
	}
	topics := a.placeTopics()
	if len(topics) == 0 {
		a.tell("还没有可以归位的导图")
		return
	}
	titles := make([]string, len(tasks))
	for i, it := range tasks {
		titles[i] = it.node.Title
	}
	a.tasks.placing, a.tasks.placeErr = true, ""
	a.askPlaces("任务", titles, topics, func(got map[int]taskPlace, err error) {
		a.tasks.placing = false
		if err != nil {
			a.tasks.placeErr = err.Error()
			return
		}
		a.tasks.places = map[string]taskPlace{}
		for i, p := range got {
			a.tasks.places[tasks[i].node.ID] = p
		}
		if len(got) == 0 {
			a.tasks.placeErr = "AI 觉得这些任务都不属于现有的主题，可以在任务的菜单里选「移到导图…」自己放"
		}
	})
}

// placeTopics are the topics the AI chooses from: of every map but the
// inbox, its central topic and the two levels below it.
func (a *app) placeTopics() []taskPlace {
	var topics []taskPlace
	for _, fi := range a.files {
		if fi.Path == a.inboxPath() {
			continue
		}
		f := a.file
		if fi.Path != a.path {
			f = a.indexed(fi.Path)
		}
		if f == nil {
			continue
		}
		for _, d := range f.Sheets {
			var walk func(n *model.Node, trail string, depth int)
			walk = func(n *model.Node, trail string, depth int) {
				if len(topics) >= 400 {
					return
				}
				label := trail + n.Title
				topics = append(topics, taskPlace{fi.Path, d.ID, n.ID, label})
				if depth < 2 {
					for _, ch := range n.Children {
						walk(ch, label+" › ", depth+1)
					}
				}
			}
			if d.Root != nil {
				walk(d.Root, mapName(fi.Path)+" › ", 0)
			}
		}
	}
	return topics
}

// askPlaces asks the AI which of the topics each of the items, of a kind
// said in what, belongs under; done gets the places by the items' indexes,
// those it was sure of only.
func (a *app) askPlaces(what string, items []string, topics []taskPlace, done func(map[int]taskPlace, error)) {
	var b strings.Builder
	b.WriteString(what + "：\n")
	for i, it := range items {
		fmt.Fprintf(&b, "%d. %s\n", i+1, it)
	}
	b.WriteString("\n主题（编号 路径）：\n")
	for i, p := range topics {
		fmt.Fprintf(&b, "t%d %s\n", i+1, p.label)
	}
	b.WriteString("\n回答 JSON：{\"places\":[{\"task\":序号,\"topic\":\"主题编号\"}]}，拿不准的不要列出。")
	cfg, send, sendDS, prompt := a.cfg, a.sendAI, a.sendDeepSeek, b.String()
	system := strings.ReplaceAll(placeSystem, "任务", what)
	a.async(func() (any, error) {
		return askJSON(context.Background(), cfg, send, sendDS, system, prompt)
	}, func(v any, err error) {
		if err != nil {
			done(nil, errors.New("AI 没有给出建议："+err.Error()))
			return
		}
		text, _ := v.(string)
		var out struct {
			Places []struct {
				Task  int    `json:"task"`
				Topic string `json:"topic"`
			} `json:"places"`
		}
		i, j := strings.Index(text, "{"), strings.LastIndex(text, "}")
		if i < 0 || j < i || json.Unmarshal([]byte(text[i:j+1]), &out) != nil {
			done(nil, errors.New("AI 没有按格式回答，请重试"))
			return
		}
		got := map[int]taskPlace{}
		for _, p := range out.Places {
			var k int
			if _, err := fmt.Sscanf(p.Topic, "t%d", &k); err != nil || k < 1 || k > len(topics) || p.Task < 1 || p.Task > len(items) {
				continue // made up
			}
			got[p.Task-1] = topics[k-1]
		}
		done(got, nil)
	})
}

// takePlace moves a task where the AI suggested.
func (a *app) takePlace(it taskItem) {
	p, ok := a.tasks.places[it.node.ID]
	if !ok {
		return
	}
	delete(a.tasks.places, it.node.ID)
	a.moveTaskUndoably(it, p.path, p.node, p.label)
}

// moveTaskUndoably moves a task under a topic of a map and says so, with
// the way to take it back: under the topic it was under before.
func (a *app) moveTaskUndoably(it taskItem, toPath, toID, label string) {
	back, err := a.moveTaskBack(it, toPath, toID)
	if err != nil {
		a.tell("没有移过去：" + err.Error())
		return
	}
	// Chosen, it is no longer where it was chosen: the page was laid out
	// for details that showed no more, and Escape could not put them away.
	if a.tasks.sel == it.key() {
		a.tasks.sel, a.tasks.draftOf = "", ""
	}
	said := "已放到「" + label + "」下"
	if back == nil {
		a.tell(said)
		return
	}
	a.tellUndo(said, back)
}

// moveTaskBack moves a task under a topic of a map, and gives the way to
// take it back, under the topic it was under before and where among the
// others (nil if it was under none).
func (a *app) moveTaskBack(it taskItem, toPath, toID string) (func(), error) {
	was, at := "", -1
	src := a.file
	if it.path != a.path {
		src = a.indexed(it.path)
	}
	if src != nil {
		if d := src.SheetOf(it.node.ID); d != nil {
			if _, parent := d.Find(it.node.ID); parent != nil {
				was = parent.ID
				at = slices.IndexFunc(parent.Children, func(n *model.Node) bool { return n.ID == it.node.ID })
			}
		}
	}
	if err := a.moveNodeAcross(it.path, it.node.ID, toPath, toID); err != nil {
		return nil, err
	}
	if was == "" {
		return nil, nil
	}
	from, id := it.path, it.node.ID
	return func() {
		if err := a.moveNodeAcross(toPath, id, from, was); err != nil {
			a.tell("没有放回去：" + err.Error())
			return
		}
		// Back where it was among the others, not after them all.
		_ = a.editMapAt(from, "放回原位", func(f *model.File) error {
			d := f.SheetOf(was)
			if d == nil {
				return nil
			}
			parent, _ := d.Find(was)
			i := slices.IndexFunc(parent.Children, func(n *model.Node) bool { return n.ID == id })
			if i < 0 || at < 0 || at >= len(parent.Children) || i == at {
				return nil
			}
			n := parent.Children[i]
			parent.Children = slices.Insert(slices.Delete(parent.Children, i, i+1), at, n)
			return nil
		})
	}, nil
}

// undoAll takes back, last first, what a batch did: one 撤销 for all.
func undoAll(backs []func()) func() {
	return func() {
		for i := len(backs) - 1; i >= 0; i-- {
			backs[i]()
		}
	}
}

// takeAllPlaces takes every place the AI offered, of tasks and of clips,
// and says so with one 撤销 for all of them.
func (a *app) takeAllPlaces() { a.takePlaces(true, true) }

// takePlaces takes the places the AI offered, of tasks, of clips or both.
func (a *app) takePlaces(tasks, clips bool) {
	n := 0
	var backs []func()
	for _, it := range a.taskItems() {
		if !tasks {
			break
		}
		if p, ok := a.tasks.places[it.node.ID]; ok {
			if back, err := a.moveTaskBack(it, p.path, p.node); err == nil {
				n++
				if back != nil {
					backs = append(backs, back)
				}
			}
		}
	}
	if tasks {
		a.tasks.places = nil
		a.tasks.read = a.tasks.read.AddDate(-1, 0, 0)
	}
	for id := range a.clipPlaces {
		if !clips {
			break
		}
		if cl := a.lib.Find(id); cl != nil {
			if back, err := a.placeClip(cl); err == nil {
				n++
				backs = append(backs, back)
			}
		}
	}
	if clips {
		a.clipPlaces = nil
	}
	a.tellUndo(fmt.Sprintf("已归位 %d 条", n), undoAll(backs))
}

// moveNodeAcross moves a node, with what is below it, under a node of
// another map, or of its own, each map saved as an edit of it. The node
// keeps its ID, so that what links to it follows.
func (a *app) moveNodeAcross(fromPath, id, toPath, toID string) error {
	src := a.file
	if fromPath != a.path {
		src = a.indexed(fromPath)
	}
	if src == nil || src.Node(id) == nil {
		return errors.New("任务已不存在")
	}
	n := src.Node(id)
	if n.Contains(toID) {
		return errors.New("不能放到它自己下面")
	}
	c := n.Clone()
	if fromPath != toPath {
		copyAssets(c, model.AssetsDir(fromPath), model.AssetsDir(toPath))
	}
	take := func(f *model.File) error {
		d := f.SheetOf(id)
		if d == nil {
			return errors.New("任务已不存在")
		}
		_, err := d.Delete(id)
		return err
	}
	put := func(f *model.File) error {
		d := f.SheetOf(toID)
		if d == nil {
			return errors.New("目标主题已不存在")
		}
		target, _ := d.Find(toID)
		target.Children = append(target.Children, c)
		target.Collapsed = false
		return nil
	}
	defer func() { a.tasks.read = a.tasks.read.AddDate(-1, 0, 0) }()
	if fromPath == toPath {
		return a.editMapAt(fromPath, "移动任务", func(f *model.File) error {
			if err := take(f); err != nil {
				return err
			}
			return put(f)
		})
	}
	// Where it is in its map, for a step of the open map taken back to
	// put it there again (movesFollow).
	was := ""
	if d := src.SheetOf(id); d != nil {
		if _, p := d.Find(id); p != nil {
			was = p.ID
		}
	}
	if err := a.editMapAt(toPath, "从「"+mapName(fromPath)+"」移来", put); err != nil {
		return err
	}
	if err := a.editMapAt(fromPath, "移到「"+mapName(toPath)+"」", take); err != nil {
		return err
	}
	// One of the two is the open map, and its half of the move a step of
	// its history: ⌘Z there brought the task back while it stayed in the
	// other map too, or took it out of the one map that had it. The move
	// is followed as a branch moved to another map is (movedOut), by the
	// open map's step.
	switch a.path {
	case fromPath:
		a.followMove(&movedOut{from: fromPath, to: toPath, under: toID, nodes: []*model.Node{n.Clone()}, there: true})
	case toPath:
		a.followMove(&movedOut{from: toPath, to: fromPath, into: true, under: was, nodes: []*model.Node{n.Clone()}})
	}
	return nil
}

// placeBar is the inbox's line of the AI: a button that asks it where
// the tasks belong, and, once it answered, one that takes all it said.
func (a *app) placeBar(open int) {
	if open == 0 {
		return
	}

	if !a.tasks.placing {
		stageOver("place-tasks")
	}
	// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
	ui.Row().Key("place-bar").Style(style.Padding(6, 4, 2)).Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case a.tasks.placing:
			// What it is doing, by its steps: a wait that cannot be counted.
			stageLines("place-tasks", []string{"读了收件箱的任务和各导图的主题"}, "AI 正在给每个任务找去处…")
		case len(a.tasks.places) > 0:
			ui.Textf("AI 建议了 %d 个任务的去处，逐个确认，或", len(a.tasks.places)).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
			ghostButton("全部放过去", "按建议把这些任务移到对应的主题下").OnClick(func() {
				a.later(func() { a.takePlaces(true, false) })
			})
			// TODO(mygo 1.0): this handler changes a.tasks.places, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			addButton("不用了", "不采纳这些建议").OnClick(func() {
				a.tasks.places = nil
			})
		default:
			again := "AI 归位"
			if a.tasks.placeErr != "" {
				col := style.Palette.TextMuted
				if placeFailed(a.tasks.placeErr) { // it failed: said here, with the way to try again
					col, again = style.Palette.Danger, "重试"
				}
				ui.Text(a.tasks.placeErr).Style(style.FontSize(textSmall), style.TextColor(col), style.Shrink(1), style.MinWidth(0))
			} else {
				ui.Text("记下的任务先在这里，再放进导图。").Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
			}
			ui.Spacer()
			sparkKey(again, "让 AI 建议每个任务该放到哪张导图的哪个主题下，你确认后才移动").OnClick(func() {
				a.later(a.suggestPlaces)
			})
		}
	})
}

// askJSON asks the configured model a question to answer in JSON, and
// gives its text.
func askJSON(ctx context.Context, cfg config, send aiSender, sendDS deepseekSender, system, prompt string) (string, error) {
	if cfg.AIProvider == providerDeepSeek {
		resp, err := sendDS(ctx, cfg, dsRequest{Model: deepseekModel(cfg), MaxTokens: 16000, Messages: []dsMessage{
			{Role: "system", Content: system}, {Role: "user", Content: prompt},
		}, ResponseFormat: &dsFormat{Type: "json_object"}}, nil)
		if err != nil {
			return "", err
		}
		return resp.Choices[0].Message.Content, nil
	}
	resp, err := send(ctx, cfg, anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(aiModel(cfg)),
		MaxTokens: 4000,
		System:    []anthropic.BetaTextBlockParam{{Text: system}},
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(prompt))},
	}, nil)
	if err != nil {
		return "", err
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return "", errors.New("请求被模型拒绝")
	}
	var text string
	for _, block := range resp.Content {
		if b, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			text += b.Text
		}
	}
	return text, nil
}

// The same for 随记 and the library: the AI says the topic each note or
// clip not yet on a map belongs under; taken, a topic of it is added
// there, linked to it.

// suggestClipPlaces asks where the clips belong: those of them no topic
// links to yet, the first 40.
func (a *app) suggestClipPlaces(clips []*library.Clip) {
	if a.clipPlacing {
		return
	}
	if providerKey(a.cfg) == "" {
		a.tell("先在 AI 设置里选好模型")
		a.openKeySettings()
		return
	}
	var loose []*library.Clip
	for _, cl := range clips {
		if len(a.clipBacklinks(cl.ID)) == 0 && len(loose) < 40 {
			loose = append(loose, cl)
		}
	}
	if len(loose) == 0 {
		a.clipPlaceErr = "这些都已经在导图里了"
		return
	}
	topics := a.placeTopics()
	if len(topics) == 0 {
		a.tell("还没有可以归位的导图")
		return
	}
	items := make([]string, len(loose))
	for i, cl := range loose {
		text := cl.Label()
		for _, more := range []string{cl.Summary, cl.Desc, cl.Text} {
			if more = strings.TrimSpace(library.Mask(more)); more != "" && more != text {
				if r := []rune(more); len(r) > 120 {
					more = string(r[:120])
				}
				text += "（" + strings.ReplaceAll(more, "\n", " ") + "）"
				break
			}
		}
		items[i] = text
	}
	a.clipPlacing, a.clipPlaceErr = true, ""
	a.askPlaces("资料", items, topics, func(got map[int]taskPlace, err error) {
		a.clipPlacing = false
		if err != nil {
			a.clipPlaceErr = err.Error()
			return
		}
		a.clipPlaces = map[string]taskPlace{}
		for i, p := range got {
			a.clipPlaces[loose[i].ID] = p
		}
		if len(got) == 0 {
			a.clipPlaceErr = "AI 觉得这些都不属于现有的主题"
		}
	})
}

// takeClipPlace adds a topic of the clip where the AI suggested, linked
// to it; the clip stays in the library.
func (a *app) takeClipPlace(cl *library.Clip) bool {
	p, ok := a.clipPlaces[cl.ID]
	if !ok {
		return false
	}
	back, err := a.placeClip(cl)
	if err != nil {
		a.tell("没有放过去：" + err.Error())
		return false
	}
	a.tellUndo("已放到「"+p.label+"」下", back)
	return true
}

// placeClip adds a topic linked to a clip under the topic the AI offered
// for it, and gives the way to take it back: the topic made goes; the clip
// was never moved.
func (a *app) placeClip(cl *library.Clip) (func(), error) {
	p := a.clipPlaces[cl.ID]
	delete(a.clipPlaces, cl.ID)
	n := model.NewNode(firstSentence(cl.Label()))
	var note []string
	for _, s := range []string{cl.Desc, cl.Summary, cl.Note} {
		if s = strings.TrimSpace(s); s != "" {
			note = append(note, s)
		}
	}
	if cl.Kind == library.KindText && strings.TrimSpace(cl.Text) != n.Title {
		note = append(note, cl.Text)
	}
	n.Note = sealedOut(strings.Join(note, "\n\n")) // a secret stays in the clip
	n.Links = []string{clipScheme + cl.ID}
	if cl.URL != "" {
		n.Links = append(n.Links, cl.URL)
	}
	err := a.editMapAt(p.path, "放进资料", func(f *model.File) error {
		d := f.SheetOf(p.node)
		if d == nil {
			return errors.New("目标主题已不存在")
		}
		target, _ := d.Find(p.node)
		target.Children = append(target.Children, n)
		target.Collapsed = false
		return nil
	})
	if err != nil {
		return nil, err
	}
	path, id := p.path, n.ID
	return func() {
		err := a.editMapAt(path, "撤销放进的资料", func(f *model.File) error {
			d := f.SheetOf(id)
			if d == nil {
				return errors.New("那个主题已不存在")
			}
			_, err := d.Delete(id)
			return err
		})
		if err != nil {
			a.tell("没有撤销：" + err.Error())
		}
	}, nil
}

// clipPlaceBar is the line of the AI's suggestions over a list of clips:
// while it is asked, what it said, and the way to take all of it.
func (a *app) clipPlaceBar() {
	if !a.clipPlacing && len(a.clipPlaces) == 0 && a.clipPlaceErr == "" {
		return
	}
	if !a.clipPlacing {
		stageOver("place-clips")
	}
	ui.Row().Key("clip-place-bar").Style(style.Padding(4, 4), style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case a.clipPlacing:
			stageLines("place-clips", []string{"读了这些资料和各导图的主题"}, "AI 正在给每条找去处…")
		case len(a.clipPlaces) > 0:
			ui.Textf("AI 建议了 %d 条的去处，逐条确认，或", len(a.clipPlaces)).Style(style.FontSize(textSmall), style.TextColor(style.Palette.TextMuted))
			ghostButton("全部放过去", "按建议在对应的主题下各加一个主题，链接到它").OnClick(func() {
				a.later(func() {
					a.takePlaces(false, true)
				})
			})
			// TODO(mygo 1.0): this handler changes a.clipPlaces, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			addButton("不用了", "不采纳这些建议").OnClick(func() {
				a.clipPlaces = nil
			})
		default:
			col := style.Palette.TextMuted
			if placeFailed(a.clipPlaceErr) {
				col = style.Palette.Danger
			}
			ui.Text(a.clipPlaceErr).Style(style.FontSize(textSmall), style.TextColor(col), style.Shrink(1), style.MinWidth(0))
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if placeFailed(a.clipPlaceErr) && sparkKey("重试", "再让 AI 看一遍").Clicked() {
				a.later(a.askAllPlaces)
			}
			// TODO(mygo 1.0): this handler changes a.clipPlaceErr, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			addButton("知道了", "").OnClick(func() {
				a.clipPlaceErr = ""
			})
		}
	})
}

// clipPlaceLine is the AI's suggestion on a clip: where, and the buttons
// to take it or leave it.
func (a *app) clipPlaceLine(cl *library.Clip) {
	p, ok := a.clipPlaces[cl.ID]
	if !ok {
		return
	}

	ui.Row().Key("clip-place:"+cl.ID).Style(style.Gap(6), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
		ui.Text("→ "+p.label).Style(style.FontSize(textSmall), style.TextColor(style.Palette.Accent), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		// TODO(mygo 1.0): ghostButton no longer takes a context: give the key to the element it makes with .Key
		ghostButton("放过去", "在「"+p.label+"」下加一个主题，链接到它").Label("放过去 " + cl.Label()).OnClick(func() {
			a.later(func() { a.takeClipPlace(cl) })
		})
		// TODO(mygo 1.0): iconButton no longer takes a context: give the key to the element it makes with .Key
		iconButton(iconClose, "不放 "+cl.Label(), "不采纳这个建议", 22, true).OnClick(func() {
			delete(a.clipPlaces, cl.ID)
		})
	})
}

// placeFailed tells whether what is said of the AI's places is a failure
// (the AI did not answer, or not as asked) and not an answer with nothing
// to place: a failure is said in the danger's color, with 重试.
func placeFailed(msg string) bool {
	return strings.HasPrefix(msg, "AI 没有")
}
