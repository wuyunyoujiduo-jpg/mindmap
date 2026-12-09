package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/gitbase"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

const proposeEditsDescription = "向用户提出对导图的一组修改。用户确认后才会应用。一次请求的所有修改放在一次调用里。"

// editsSchema is the JSON schema of propose_edits's input.
func editsSchema() map[string]any {
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	op := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"op":     map[string]any{"type": "string", "enum": []string{"add", "update", "delete", "move"}, "description": "add 新增主题；update 修改主题；delete 删除主题及其下级；move 把主题移到新的父主题下"},
			"id":     str("update / delete / move 的目标主题 ID；add 时留空"),
			"parent": str("add / move 时的父主题：已有主题的 ID，或本次新增主题的 ref；其他操作留空"),
			"ref":    str("add 时给新主题起的引用名，如 r1；其他操作留空"),
			"title":  str("add 时的标题；update 时的新标题，不改留空"),
			"note":   str("备注；不改留空"),
			"tags":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "update 时替换为这些标签，add 时设置的标签；不改留空数组"},
			"status": map[string]any{"type": "string", "enum": []string{"", "none", "idea", "todo", "doing", "done"}, "description": "任务状态：idea 想法，todo 待做，doing 进行中，done 完成，none 取消任务；不改留空"},
			"due":    str("截止日期 YYYY-MM-DD，none 表示清除；不改留空"),
			"links":  map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "要添加的链接：网址；代码文件的相对路径（可带 :行号）；收集里的资料 clip:<资料ID>；导图或其主题 mindmap:<导图路径>#<主题ID>。没有留空数组"},
		},
		"required":             []string{"op", "id", "parent", "ref", "title", "note", "tags", "status", "due", "links"},
		"additionalProperties": false,
	}
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"summary":    str("一句话概括这组修改"),
			"operations": map[string]any{"type": "array", "items": op},
		},
		"required":             []string{"summary", "operations"},
		"additionalProperties": false,
	}
}

// proposeEditsTool is the tool Claude proposes edits with. Strict mode
// keeps its input valid against the schema.
func proposeEditsTool() anthropic.BetaToolUnionParam {
	schema := editsSchema()
	tool := anthropic.BetaToolParam{
		Name:        "propose_edits",
		Description: anthropic.String(proposeEditsDescription),
		Strict:      anthropic.Bool(true),
		InputSchema: anthropic.BetaToolInputSchemaParam{
			Properties:  schema["properties"],
			Required:    schema["required"].([]string),
			ExtraFields: map[string]any{"additionalProperties": false},
		},
	}
	return anthropic.BetaToolUnionParam{OfTool: &tool}
}

// answerProposal applies or discards the proposal of message i, and
// prepares the tool result the next request starts with.
func (a *app) answerProposal(i int, apply bool) {
	defer wrote(inLib | inAI)
	ai := &a.ai
	m := &ai.msgs[i]
	if m.state != proposalPending {
		return
	}
	result := "用户没有应用这些修改。"
	if apply && a.file == nil && m.proposal.NewMap == nil {
		m.state, m.result = proposalFailed, "没有打开的导图"
		result = "应用失败：没有打开的导图。"
	} else if apply && m.proposal.NewMap != nil {
		if name, err := a.createMapFromAI(m.proposal.NewMap, m.material); err != nil {
			m.state, m.result = proposalFailed, err.Error()
			result = "创建失败：" + err.Error()
		} else {
			m.state, m.result = proposalApplied, "已新建导图「"+name+"」并打开"
			result = "用户已创建导图「" + name + "」，现在打开的就是它。"
		}
	} else if apply {
		n, err := a.applyEdits(m.proposal.Operations, m.baseline)
		switch {
		case err != nil:
			m.state, m.result = proposalFailed, err.Error()
			result = "应用失败：" + err.Error()
		case n == 0:
			m.state, m.result = proposalApplied, "导图已与代码一致，代码基线已更新到 "+gitbase.Short(m.baseline.Commit)
			result = "用户已确认导图与代码一致。"
		default:
			m.state, m.result = proposalApplied, fmt.Sprintf("已应用 %d 项修改（可撤销）", n)
			if m.baseline != nil {
				m.result += "，代码基线已更新到 " + gitbase.Short(m.baseline.Commit)
			}
			result = fmt.Sprintf("用户已应用这 %d 项修改。", n)
		}
	} else {
		m.state = proposalDiscarded
	}
	ai.answers = append(ai.answers, toolAnswer{id: m.toolUseID, text: result})
	a.saveChat()
}

// applyEdits makes the proposed edits, all or none, as one step of the
// history, and returns how many it made. With a baseline, the map is up
// to date with that code: it is recorded in the same step, which undo
// takes back with the edits.
func (a *app) applyEdits(ops []aiEdit, base *model.Baseline) (int, error) {
	if len(ops) == 0 && base == nil {
		return 0, errors.New("没有修改")
	}
	if _, err := editFile(a.file.Clone(), ops); err != nil { // all or none
		return 0, err
	}
	var done []aiEdit
	a.mutate("", func() {
		done, _ = editFile(a.file, ops)
		if base != nil {
			b := *base
			a.file.Baseline = &b
		}
	})
	ops = done
	// The canvas object stays; show the one with the last node touched.
	for i := len(ops) - 1; i >= 0; i-- {
		if d := a.file.SheetOf(ops[i].ID); d != nil && ops[i].Op != "delete" {
			a.showSheet(d.ID)
			a.selectNode(ops[i].ID)
			break
		}
	}
	return len(ops), nil
}

// editFile makes the edits on a file, stopping at the first that fails.
// It returns the edits with the IDs of the nodes they made or changed.
func editFile(f *model.File, in []aiEdit) ([]aiEdit, error) {
	defer wrote(inLib)

	ops := slices.Clone(in)
	refs := map[string]string{} // ref -> the ID of the node added
	resolve := func(id string) string {
		if r, ok := refs[id]; ok {
			return r
		}
		return id
	}
	find := func(id string) (*model.Document, *model.Node, error) {
		id = resolve(id)
		d := f.SheetOf(id)
		if d == nil {
			return nil, nil, fmt.Errorf("找不到主题 %s", id)
		}
		n, _ := d.Find(id)
		return d, n, nil
	}
	for i := range ops {
		op := &ops[i]
		switch op.Op {
		case "add":
			d, parent, err := find(op.Parent)
			if err != nil {
				return nil, err
			}
			n, _ := d.AddChild(parent.ID, strings.TrimSpace(op.Title))
			if op.Ref != "" {
				refs[op.Ref] = n.ID
			}
			op.ID = n.ID
			setFields(n, *op)
		case "update":
			_, n, err := find(op.ID)
			if err != nil {
				return nil, err
			}
			op.ID = n.ID
			if t := strings.TrimSpace(op.Title); t != "" {
				n.Title = t
			}
			setFields(n, *op)
		case "delete":
			d, n, err := find(op.ID)
			if err != nil {
				return nil, err
			}
			if n == d.Root {
				return nil, errors.New("不能删除中心主题")
			}
			_, _ = d.Delete(n.ID)
		case "move":
			d, n, err := find(op.ID)
			if err != nil {
				return nil, err
			}
			_, parent, err := find(op.Parent)
			if err != nil {
				return nil, err
			}
			if f.SheetOf(parent.ID) != d {
				return nil, errors.New("不能把主题移到另一个画布")
			}
			if err := d.Move(n.ID, parent.ID, -1); err != nil {
				return nil, err
			}
			op.ID = n.ID
		default:
			return nil, fmt.Errorf("未知的修改 %q", op.Op)
		}
	}
	return ops, nil
}

// setFields sets what an add or update gives besides the title.
func setFields(n *model.Node, op aiEdit) {
	if note := strings.TrimSpace(op.Note); note != "" {
		n.Note = note
	}
	if len(op.Tags) > 0 {
		n.Tags = cleanTags(op.Tags)
	}
	for _, l := range op.Links {
		if l = strings.TrimSpace(l); l != "" && !slices.Contains(n.Links, l) {
			n.Links = append(n.Links, l)
		}
	}
	switch op.Status {
	case "":
	case "none":
		n.DropTask()
	default:
		n.SetStatus(model.Status(op.Status), time.Now())
	}
	switch op.Due {
	case "":
	case "none":
		if n.Task != nil {
			n.Task.Due = nil
		}
	default:
		if t, err := time.ParseInLocation("2006-01-02", op.Due, time.Local); err == nil {
			if n.Task == nil {
				n.Task = &model.Task{Status: model.StatusTodo}
			}
			n.Task.Due = &t
		}
	}
}

// describeEdit says what an edit does, for the proposal card.
func (a *app) describeEdit(op aiEdit, added map[string]string) string {
	title := func(id string) string {
		if t, ok := added[id]; ok {
			return t
		}
		if d := a.file.SheetOf(id); d != nil {
			n, _ := d.Find(id)
			return n.Title
		}
		return id
	}
	var extra []string
	if op.Note != "" {
		extra = append(extra, "备注")
	}
	if len(op.Tags) > 0 {
		extra = append(extra, "标签 #"+strings.Join(op.Tags, " #"))
	}
	switch op.Status {
	case "":
	case "none":
		extra = append(extra, "取消任务")
	default:
		extra = append(extra, "状态："+model.Status(op.Status).Label())
	}
	if op.Due != "" && op.Due != "none" {
		extra = append(extra, "截止 "+op.Due)
	}
	tail := ""
	if len(extra) > 0 {
		tail = "（" + strings.Join(extra, "，") + "）"
	}
	switch op.Op {
	case "add":
		if op.Ref != "" {
			added[op.Ref] = op.Title
		}
		return fmt.Sprintf("＋ 在「%s」下新增「%s」%s", title(op.Parent), op.Title, tail)
	case "update":
		s := fmt.Sprintf("✎ 修改「%s」", title(op.ID))
		if op.Title != "" && op.Title != title(op.ID) {
			s += "，标题改为「" + op.Title + "」"
		}
		return s + tail
	case "delete":
		return fmt.Sprintf("✕ 删除「%s」及其下级", title(op.ID))
	case "move":
		return fmt.Sprintf("→ 把「%s」移到「%s」下", title(op.ID), title(op.Parent))
	}
	return op.Op
}
