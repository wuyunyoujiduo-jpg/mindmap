package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/shared/constant"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/versions"
)

// The AI's window (aiFloat in view.go, which shows aiPanel) chats with
// Claude or DeepSeek about the map. Each question carries the map as an
// outline with the nodes' IDs, and the questions before it keep a line in
// the map's place (dropSnapshots); the model answers, and when asked to
// change the map it proposes edits through the propose_edits tool, which
// the user reviews and applies, as one step that undo takes back.

// Providers of the assistant.
const (
	providerClaude   = ""
	providerDeepSeek = "deepseek"
)

// aiModels are the Claude models offered, the first being the default.
var aiModels = []struct{ id, name string }{
	{"claude-opus-5-5", "Claude Opus 5.5（推荐）"},
	{"claude-sonnet-5-5", "Claude Sonnet 5.5（更快）"},
	{"claude-haiku-5-5", "Claude Haiku 5.5（最便宜）"},
	{"claude-fable-5-2", "Claude Fable 5.2（最强）"},
}

// aiModelsBefore are the models offered once and no more. One of them
// kept in the settings is the user's choice still: it goes on being sent
// (aiModel), and the settings show it as chosen, by its name here; a
// model the app never offered, written into the settings' file, by its
// ID.
var aiModelsBefore = []struct{ id, name string }{
	{"claude-fable-5-1", "Claude Fable 5.1（上一版）"},
}

// Scopes of what the AI sees.
const (
	scopeCanvas  = iota // the canvas shown
	scopeSubtree        // the selected node and what is below it
	scopeFile           // every canvas of the file
	scopeNone           // no map: a question of its own, or a new map
)

// aiEdit is one change the AI proposes.
type aiEdit struct {
	Op     string   `json:"op"`     // "add", "update", "delete" or "move"
	ID     string   `json:"id"`     // the node changed, deleted or moved
	Parent string   `json:"parent"` // where a node is added or moved: an ID or a ref
	Ref    string   `json:"ref"`    // a name for an added node, for later edits to use
	Title  string   `json:"title"`
	Note   string   `json:"note"`
	Tags   []string `json:"tags"`
	Status string   `json:"status"` // "", "none", "idea", "todo", "doing" or "done"
	Due    string   `json:"due"`    // "", "none" or YYYY-MM-DD
	Links  []string `json:"links"`  // links to add: pages, code files (path:line)
}

type aiProposal struct {
	Summary    string   `json:"summary"`
	Operations []aiEdit `json:"operations"`
	// NewMap, instead, is a map to create (propose_new_map).
	NewMap *aiNewMap `json:"newMap,omitempty"`
}

// aiNewMap is a new map the AI proposes: its name and its nodes.
type aiNewMap struct {
	Name    string `json:"name"`
	Outline string `json:"outline"` // a Markdown list, nested by two spaces
}

// Proposal states.
const (
	proposalPending = iota
	proposalApplied
	proposalDiscarded
	proposalFailed
)

// aiCall is a tool call of a reply.
type aiCall struct{ id, name, input string }

// aiReply is a reply of either provider, as the panel shows it.
type aiReply struct {
	texts     []string
	calls     []aiCall
	truncated bool
	refusal   string
	// commit adds the reply to the conversation sent to its provider.
	commit func(ai *aiState)
}

// toolAnswer is what became of a proposal, sent with the next message.
type toolAnswer struct {
	id, text string
	isError  bool
}

// chatMsg is a message shown in the panel.
type chatMsg struct {
	role      string // "user", "assistant" or "error"
	text      string
	proposal  *aiProposal
	toolUseID string
	state     int
	result    string     // what applying did
	files     []aiAttach // attached to a message of the user's
	names     []string   // of the files, of a conversation kept
	// baseline is the commit of the code a proposal brings the map up to
	// date with: applying it records it as the map's code baseline.
	baseline *model.Baseline
	material []string // the material a new map was made of
	// sent is where the conversation stood as a message of the user's was
	// sent, for asking it again; nil in a conversation kept and opened.
	sent *sentMark
}

// sentMark is how much of the conversation as sent there was before a
// message, and the tool calls' answers that went with it.
type sentMark struct {
	claude, ds int
	answers    []toolAnswer
}

// snapMark is where the snapshot the last question brought is in the
// conversation as sent: the message, for Claude the block of it, and the
// snapshot itself, which the block's text, or DeepSeek's message, begins
// with. gone is the line put in its place when the next question brings
// a newer one (dropSnapshot).
type snapMark struct {
	msg, block int
	text, gone string
}

// aiState is the conversation of the AI's window.
type aiState struct {
	provider  string                       // of the conversation, which stays with it
	claude    []anthropic.BetaMessageParam // the conversation, as sent to Claude
	ds        []dsMessage                  // or to DeepSeek
	snap      *snapMark                    // the one snapshot of the map in it
	msgs      []chatMsg
	draft     string
	attach    []aiAttach // attached to the draft
	busy      bool
	scope     int
	focus     bool   // the field takes the keyboard in the next frame (askAboutTopic)
	settings  bool   // the settings form is shown
	extra     string // context an action adds to the next message, after the map
	rounds    int    // replies in a row that only looked things up in the library
	continued int    // replies cut short that were asked to go on, since the user's message
	turn      int    // counts the requests, so that a late piece of a reply is dropped
	key       string // what the conversation is about: a map's path, or the library
	chatID    string // the conversation's, as kept
	streaming string // the text of the reply coming
	// answers answer the proposals of the last reply; the next message
	// sends them first, as the APIs require.
	answers []toolAnswer
	// syncBase is the commit of the code the request is about (see
	// syncWithCode), which its proposals bring the map up to date with.
	syncBase *model.Baseline
	nextSync *model.Baseline // the next request's syncBase
	// material is the links of the material the request lists (see
	// aiMaterialToMap): a map made of it gets what it left out.
	material     []string
	nextMaterial []string
	cancel       context.CancelFunc
	scroll       *ui.ScrollState // where the conversation is scrolled (scrollState)
	keyDraft     string
	baseDraft    string
}

// aiSender sends a request to Claude; tests replace it. onText, when not
// nil, is given the reply's text as it comes, off the main thread.
type aiSender func(ctx context.Context, cfg config, params anthropic.BetaMessageNewParams, onText func(string)) (*anthropic.BetaMessage, error)

// providerKey is the API key of the provider chosen, from the settings or
// the environment.
func providerKey(cfg config) string {
	if cfg.AIProvider == providerDeepSeek {
		return deepseekKey(cfg)
	}
	return aiKey(cfg)
}

func providerModelName(cfg config) string {
	if cfg.AIProvider == providerDeepSeek {
		id := deepseekModel(cfg)
		for _, m := range deepseekModels {
			if m.id == id {
				return m.name
			}
		}
		return id
	}
	return aiModelName(aiModel(cfg))
}

// A reply asked for whole has aiDeadline to come in. A reply streamed has
// no such end: a long one (a map made of a repository) took more than
// any, and was cut as an error of the network, short of the way that
// asks a reply cut at its length to go on. It is given up only when it
// brings nothing for aiIdle: no text, no part of a tool's call, no sign
// of life of the server's (a ping while the model thinks).
var (
	aiDeadline = 5 * time.Minute
	aiIdle     = 90 * time.Second
)

// errIdle is why a stream that stopped coming was given up.
var errIdle = plainError("AI 的回复中断了：等了一分半也没有新内容。可以再问一次。")

// An idleWatch gives up a request whose reply stops coming.
type idleWatch struct {
	timer  *time.Timer
	cancel context.CancelCauseFunc
}

// watchIdle is ctx, canceled when the reply brings nothing for aiIdle,
// and its watch, which is told of what comes (body) and stopped at the
// end. The time until the reply's head counts too.
func watchIdle(ctx context.Context) (context.Context, *idleWatch) {
	defer wrote(inLib)
	ctx, cancel := context.WithCancelCause(ctx)
	w := &idleWatch{cancel: cancel}
	w.timer = time.AfterFunc(aiIdle, func() { cancel(errIdle) })
	return ctx, w
}

func (w *idleWatch) stop() {
	w.timer.Stop()
	w.cancel(nil)
}

// body is a reply's body, each read of which that brings something
// gives the reply aiIdle more.
func (w *idleWatch) body(rc io.ReadCloser) io.ReadCloser { return &idleBody{rc, w} }

type idleBody struct {
	io.ReadCloser
	w *idleWatch
}

func (b *idleBody) Read(p []byte) (int, error) {
	defer wrote(inLib)
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.w.timer.Reset(aiIdle)
	}
	return n, err
}

// why is the error of a request as the user is to read it: that the
// reply stopped coming, when that is why ctx was canceled, and not that
// it was stopped, which is the user's doing.
func (w *idleWatch) why(ctx context.Context, err error) error {
	if err != nil && context.Cause(ctx) == errIdle {
		return errIdle
	}
	return err
}

// sendToClaude calls the Messages API with the official SDK, streaming the
// reply when onText takes its text.
func sendToClaude(ctx context.Context, cfg config, params anthropic.BetaMessageNewParams, onText func(string)) (*anthropic.BetaMessage, error) {
	var opts []option.RequestOption
	if key := aiKey(cfg); key != "" {
		opts = append(opts, option.WithAPIKey(key))
	}
	if cfg.AIBaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.AIBaseURL))
	}
	if onText == nil {
		client := anthropic.NewClient(append(opts, option.WithRequestTimeout(aiDeadline))...)
		return client.Beta.Messages.New(ctx, params)
	}
	ctx, watch := watchIdle(ctx)
	defer watch.stop()
	// The body is watched, not the events: the SDK keeps the pings to
	// itself, and they are what comes while the model thinks.
	opts = append(opts, option.WithMiddleware(func(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
		resp, err := next(req)
		if resp != nil && resp.Body != nil {
			resp.Body = watch.body(resp.Body)
		}
		return resp, err
	}))
	client := anthropic.NewClient(opts...)
	stream := client.Beta.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	var msg anthropic.BetaMessage
	for stream.Next() {
		ev := stream.Current()
		if err := msg.Accumulate(ev); err != nil {
			return nil, err
		}
		if ev.Type == "content_block_delta" && ev.Delta.Type == "text_delta" && ev.Delta.Text != "" {
			onText(ev.Delta.Text)
		}
	}
	if err := stream.Err(); err != nil {
		return nil, watch.why(ctx, err)
	}
	return &msg, nil
}

// aiKey is the API key of the settings, else of the environment.
func aiKey(cfg config) string {
	if cfg.AIKey != "" {
		return cfg.AIKey
	}
	return os.Getenv("ANTHROPIC_API_KEY")
}

func aiModel(cfg config) string {
	if cfg.AIModel != "" {
		return cfg.AIModel
	}
	return aiModels[0].id
}

const aiSystemPrompt = `你是「MyMind」思维导图项目管理工具里的助手。用户用思维导图管理项目：模块、功能、实现细节、待优化点和任务。

每条用户消息都附带导图的当前快照：一份缩进大纲，每个主题前面的 [id] 是它的 ID，后面可能有标签（#标签）、任务（状态、截止日期）和备注。快照总是最新的，以它为准。

回答用户的问题时，简洁地用中文回答，可以引用主题标题。导图上的每一项在界面上叫「主题」（中心主题、子主题），回答时也这样称呼，不要说「节点」。

当用户要求修改导图（添加、整理、拆分任务、补充备注、改状态、移动、删除等）时，调用 propose_edits 工具，把这一次的所有修改放在一次调用里。用户会先看到修改清单，确认后才会应用，所以不要在文字里重复列出修改内容，只用一两句话说明思路。
- 引用已有主题时，必须使用快照里的 ID，不要编造 ID。
- 新增的主题给一个 ref（如 "r1"），后面的修改可以用这个 ref 作为父主题。
- 标题保持简短，细节写进备注。
- 不需要修改的字段留空字符串（tags 留空数组）。
- 不要删除用户没有要求删除的内容。

当用户要新建一张导图（而不是改当前这张）时，调用 propose_new_map：给导图起个简短的名字，主题写成 Markdown 列表（两个空格缩进一层，"- [ ] 文字" 是待做任务）。用户确认后才会创建并打开它。`

// snapshot writes the map the AI sees as an outline with the nodes' IDs.
func (a *app) snapshot(scope int) string {
	var b strings.Builder
	var write func(n *model.Node, depth int)
	write = func(n *model.Node, depth int) {
		b.WriteString(strings.Repeat("  ", depth))
		fmt.Fprintf(&b, "- [%s] %s", n.ID, n.Title)
		for _, t := range n.Tags {
			b.WriteString(" #" + t)
		}
		if n.Task != nil {
			fmt.Fprintf(&b, "（任务：%s", n.Task.Status.Label())
			if n.Task.Due != nil {
				fmt.Fprintf(&b, "，截止 %s", n.Task.Due.Format("2006-01-02"))
			}
			if n.Task.Priority != model.PriorityNone {
				fmt.Fprintf(&b, "，优先级%s", n.Task.Priority.Label())
			}
			b.WriteString("）")
		}
		for _, l := range n.Links {
			b.WriteString(" <" + l + ">")
		}
		if n.Image != nil {
			b.WriteString("（附图片）")
		}
		if n.Collapsed {
			b.WriteString("（已折叠）")
		}
		b.WriteString("\n")
		if note := strings.TrimSpace(n.Note); note != "" {
			for _, line := range strings.Split(note, "\n") {
				fmt.Fprintf(&b, "%s  > %s\n", strings.Repeat("  ", depth), line)
			}
		}
		for _, c := range n.Children {
			write(c, depth+1)
		}
	}
	sheet := func(d *model.Document) {
		fmt.Fprintf(&b, "画布「%s」（结构：%s）\n", d.Name(), d.Structure.Label())
		write(d.Root, 0)
		if len(d.Floating) > 0 {
			b.WriteString("自由主题（不在树上）：\n")
			for _, f := range d.Floating {
				write(f, 0)
			}
		}
	}
	fmt.Fprintf(&b, "今天是 %s。\n", a.now().Format("2006-01-02"))
	switch scope {
	case scopeFile:
		for _, d := range a.file.Sheets {
			sheet(d)
			b.WriteString("\n")
		}
	case scopeSubtree:
		n, _ := a.selectedNode()
		if n == nil {
			n = a.doc.Root
		}
		fmt.Fprintf(&b, "画布「%s」中选中的主题及其下级：\n", a.doc.Name())
		write(n, 0)
	default:
		sheet(a.doc)
	}
	return b.String()
}

// aiSend sends the draft, with the map, or what the library holds when it
// is shown, and waits for the reply in the background.
func (a *app) aiSend() {
	defer wrote(inLib | inAI)
	draft, extra, files, sync, material := a.ai.draft, a.ai.extra, a.ai.attach, a.ai.nextSync, a.ai.nextMaterial
	a.ai.nextSync, a.ai.nextMaterial = nil, nil
	a.switchChat() // the conversation about what is shown
	a.ai.draft, a.ai.extra, a.ai.attach = draft, extra, files
	ai := &a.ai
	text := strings.TrimSpace(ai.draft)
	if text == "" && len(files) > 0 {
		text = "请看附件。"
	}
	if text == "" || ai.busy || a.doc == nil && !a.libOpen {
		return
	}
	if providerKey(a.cfg) == "" {
		ai.settings = true
		ai.msgs = append(ai.msgs, chatMsg{role: "error", text: "请先在设置中填写 API Key。"})
		return
	}
	if ai.provider != a.cfg.AIProvider && len(ai.claude)+len(ai.ds) > 0 {
		*ai = aiState{scope: ai.scope, draft: ai.draft, attach: ai.attach, key: ai.key} // another provider: a new conversation
	}
	if a.cfg.AIProvider == providerDeepSeek && len(claudeImages(files)) > 0 {
		ai.msgs = append(ai.msgs, chatMsg{role: "error", text: errNoImages.Error()})
		return
	}
	ai.provider = a.cfg.AIProvider
	ai.rounds, ai.continued = 0, 0
	ai.syncBase = sync // nil for a message of the user's, about something else
	ai.material = material
	// Proposals left unanswered are discarded by sending on.
	for i := range ai.msgs {
		if ai.msgs[i].proposal != nil && ai.msgs[i].state == proposalPending {
			a.answerProposal(i, false)
		}
	}
	// What the question brings: the map as it is now, or what 收集 holds,
	// which the next question's takes the place of; and with it what an
	// action gives besides, which stays.
	q := aiQuestion{text: text, files: files}
	if a.aiOnProjects() {
		q.snapshot, q.gone = "项目概况：\n"+a.projectsSnapshot(), projectsGone
	} else if a.libOpen || a.doc == nil {
		q.snapshot, q.gone = "收集：\n"+a.librarySnapshot(), libraryGone
	} else if ai.scope == scopeNone {
		q.extra = "（这次没有附带导图内容。要新建导图时用 propose_new_map。）"
	} else {
		q.snapshot, q.gone = "导图快照：\n"+a.snapshot(ai.scope), snapshotGone
	}
	if ai.extra != "" {
		q.extra = strings.TrimPrefix(q.extra+"\n\n"+ai.extra, "\n\n")
		ai.extra = ""
	}
	ai.msgs = append(ai.msgs, chatMsg{role: "user", text: text, files: files,
		sent: &sentMark{len(ai.claude), len(ai.ds), slices.Clone(ai.answers)}})
	ai.draft, ai.attach = "", nil
	a.aiTurn(q)
}

// aiQuestion is a message of the user's as sent: its words and files,
// and before them the snapshot of the map (or of 收集) and what else goes
// with it. Its words empty, only the answers to the last reply's tool
// calls are sent.
type aiQuestion struct {
	snapshot, gone string // gone: the line a later question leaves in the snapshot's place
	extra          string
	text           string
	files          []aiAttach
}

// What stands where a snapshot was, once a later question brought a
// newer one.
const (
	snapshotGone = "（当时的导图快照已省略，以最新的为准）"
	libraryGone  = "（当时的收集概况已省略，以最新的为准）"
	projectsGone = "（当时的项目概况已省略，以最新的为准）"
)

// dropSnapshot puts a line in the place of the snapshot the question
// before brought, as a new question brings its own: each question sent
// the whole map and none was ever taken out, so that the tenth question
// of a conversation sent ten maps, nine of them of no use and some of
// them wrong by then.
//
// For Claude the thinking blocks of the replies since that question go
// with it. A thinking block is signed over all that was sent before it
// and is refused (a 400) when any of that is changed after, on the
// current models; without the blocks the turns are plain text and tool
// calls, which may be sent after a change. The model loses what it
// thought in the last turn and no more: the blocks of the turns before
// went the same way a question earlier.
func (ai *aiState) dropSnapshot() {
	defer wrote(inLib | inAI)
	m := ai.snap
	ai.snap = nil
	if m == nil {
		return
	}
	if ai.provider == providerDeepSeek {
		if m.msg < len(ai.ds) && strings.HasPrefix(ai.ds[m.msg].Content, m.text) {
			ai.ds[m.msg].Content = m.gone + ai.ds[m.msg].Content[len(m.text):]
		}
		return
	}
	if m.msg >= len(ai.claude) || m.block >= len(ai.claude[m.msg].Content) {
		return // taken back since (a request that failed, a question asked again)
	}
	was := ai.claude[m.msg].Content[m.block].OfText
	if was == nil || !strings.HasPrefix(was.Text, m.text) {
		return
	}
	// New blocks, not the old ones changed: a request made before holds
	// them still.
	content := slices.Clone(ai.claude[m.msg].Content)
	content[m.block] = anthropic.NewBetaTextBlock(m.gone + was.Text[len(m.text):])
	ai.claude[m.msg].Content = content
	for i := m.msg + 1; i < len(ai.claude); i++ {
		ai.claude[i].Content = withoutThinking(ai.claude[i].Content)
	}
}

// withoutThinking is a message's blocks less the model's thinking.
func withoutThinking(blocks []anthropic.BetaContentBlockParamUnion) []anthropic.BetaContentBlockParamUnion {
	thinks := func(b anthropic.BetaContentBlockParamUnion) bool {
		return b.OfThinking != nil || b.OfRedactedThinking != nil
	}
	if !slices.ContainsFunc(blocks, thinks) {
		return blocks
	}
	out := slices.DeleteFunc(slices.Clone(blocks), thinks)
	if len(out) == 0 { // a message may not be empty
		out = append(out, anthropic.NewBetaTextBlock("（没有文字）"))
	}
	return out
}

// aiTurn sends the answers to the last reply's tool calls, and the user's
// message when there is one, with its files, and waits for the reply in the background.
func (a *app) aiTurn(q aiQuestion) {
	defer wrote(inLib | inAI)
	ai := &a.ai
	answers := ai.answers
	ai.answers = nil
	ai.busy = true
	ai.toEnd()
	text, files := q.text, q.files
	// The snapshot and what goes with it, as one text before the words.
	lead := strings.TrimPrefix(q.snapshot+"\n\n"+q.extra, "\n\n")
	lead = strings.TrimSuffix(lead, "\n\n")
	if text != "" && lead != "" {
		ai.dropSnapshot() // a new question: the one before keeps a line of its map
	}

	ctx, cancel := context.WithCancel(context.Background())
	ai.cancel = cancel
	cfg := a.cfg
	claudeLen, dsLen := len(ai.claude), len(ai.ds)
	// The reply's text shows as it comes.
	ai.turn++
	turn := ai.turn
	ai.streaming = ""
	post := a.post
	onText := func(s string) {
		post(func() {
			defer wrote(inLib | inAI)
			if ai.turn == turn && ai.busy {
				ai.streaming += s
				ai.toEnd()
			}
		})
	}
	done := func(v any, err error) {
		defer wrote(inLib | inAI)
		cancel()
		r, _ := v.(aiReply)
		if err != nil || r.refusal != "" {
			// Take the turn back, so the next message sends it again.
			ai.claude, ai.ds = ai.claude[:claudeLen], ai.ds[:dsLen]
			ai.answers = append(answers, ai.answers...)
		}
		a.aiReceive(r, err)
	}
	if ai.provider == providerDeepSeek {
		for _, an := range answers {
			ai.ds = append(ai.ds, dsMessage{Role: "tool", ToolCallID: an.id, Content: an.text})
		}
		if text != "" {
			content := lead + "\n\n" + text
			if t := attachText(files); t != "" {
				content = lead + "\n\n" + t + "\n\n" + text
			}
			if q.snapshot != "" {
				ai.snap = &snapMark{msg: len(ai.ds), text: q.snapshot, gone: q.gone}
			}
			ai.ds = append(ai.ds, dsMessage{Role: "user", Content: content})
		}
		req := a.deepseekRequest()
		send := a.sendDeepSeek
		a.async(func() (any, error) {
			resp, err := send(ctx, cfg, req, onText)
			if err != nil {
				return nil, err
			}
			return deepseekReply(resp), nil
		}, done)
		return
	}
	var blocks []anthropic.BetaContentBlockParamUnion
	for _, an := range answers {
		blocks = append(blocks, anthropic.NewBetaToolResultBlock(an.id, an.text, an.isError))
	}
	if text != "" {
		if lead != "" { // none when going on from a reply cut short
			if q.snapshot != "" {
				ai.snap = &snapMark{msg: len(ai.claude), block: len(blocks), text: q.snapshot, gone: q.gone}
			}
			blocks = append(blocks, anthropic.NewBetaTextBlock(lead))
		}
		if t := attachText(files); t != "" {
			blocks = append(blocks, anthropic.NewBetaTextBlock(t))
		}
		blocks = append(blocks, claudeImages(files)...)
		blocks = append(blocks, anthropic.NewBetaTextBlock(text))
	}
	ai.claude = append(ai.claude, anthropic.NewBetaUserMessage(blocks...))
	params := a.aiParams()
	send := a.sendAI
	a.async(func() (any, error) {
		resp, err := send(ctx, cfg, params, onText)
		if err != nil {
			return nil, err
		}
		return claudeReply(resp), nil
	}, done)
}

// aiSystem is the system prompt: on the map, and on the library.
func aiSystem() string { return aiSystemPrompt + "\n\n" + libraryPrompt + "\n\n" + projectsPrompt }

// aiEdits tells whether the assistant may propose edits: when the map is
// what the conversation is about.
func (a *app) aiEdits() bool { return !a.libOpen && a.doc != nil }

func (a *app) aiParams() anthropic.BetaMessageNewParams {
	m := aiModel(a.cfg)
	p := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(m),
		MaxTokens: 32000,
		// The tools and the system prompt are the same at every request of
		// a conversation, and are kept by the API to be read again at a
		// tenth of their price (the mark on the system prompt covers the
		// tools, which come before it). The messages have no mark: what
		// is long in them is the map, which each question changes.
		System:   []anthropic.BetaTextBlockParam{{Text: aiSystem(), CacheControl: anthropic.NewBetaCacheControlEphemeralParam()}},
		Messages: slices.Clone(a.ai.claude),
		Tools:    libraryToolsClaude(),
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortMedium,
		},
	}
	p.Tools = append([]anthropic.BetaToolUnionParam{newMapToolClaude()}, p.Tools...)
	if a.aiEdits() {
		p.Tools = append([]anthropic.BetaToolUnionParam{proposeEditsTool()}, p.Tools...)
	}
	// A refusal of the model's safeguards is answered again by another
	// model the API picks, where the model has such fallbacks.
	// Not through a relay (AIBaseURL), which may refuse a beta it does not know.
	if m != "claude-haiku-5-5" && a.cfg.AIBaseURL == "" {
		p.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		p.Fallbacks = anthropic.BetaFallbacksParamUnion{OfDefault: constant.ValueOf[constant.Default]()}
	}
	return p
}

// claudeReply turns Claude's answer into what the panel shows.
func claudeReply(resp *anthropic.BetaMessage) aiReply {
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		// Said in the app's words, whatever the category, which may be
		// none: an empty one read as no refusal, and the reply with no
		// commit was taken (0.114.1).
		why := "AI 拒绝回答这条"
		switch resp.StopDetails.Category {
		case "cyber":
			why += "（涉及网络安全）"
		case "bio":
			why += "（涉及生物安全）"
		}
		return aiReply{refusal: why}
	}
	r := aiReply{truncated: resp.StopReason == anthropic.BetaStopReasonMaxTokens}
	for _, block := range resp.Content {
		switch b := block.AsAny().(type) {
		case anthropic.BetaTextBlock:
			if s := strings.TrimSpace(b.Text); s != "" {
				r.texts = append(r.texts, s)
			}
		case anthropic.BetaToolUseBlock:
			input := b.JSON.Input.Raw()
			if input == "" {
				raw, _ := json.Marshal(b.Input)
				input = string(raw)
			}
			r.calls = append(r.calls, aiCall{id: b.ID, name: b.Name, input: input})
		}
	}
	param := resp.ToParam()
	r.commit = func(ai *aiState) { defer wrote(inLib | inAI); ai.claude = append(ai.claude, param) }
	return r
}

// aiReceive shows a reply: its text, and the edits it proposes.
func (a *app) aiReceive(r aiReply, err error) {
	defer wrote(inLib | inAI)
	ai := &a.ai
	ai.busy, ai.cancel, ai.streaming = false, nil, ""
	defer a.saveChat()
	ai.toEnd()
	switch {
	case err != nil:
		ai.msgs = append(ai.msgs, chatMsg{role: "error", text: aiError(err)})
		return
	case r.refusal != "":
		ai.msgs = append(ai.msgs, chatMsg{role: "error", text: r.refusal})
		return
	case r.commit == nil: // nothing came back to keep
		ai.msgs = append(ai.msgs, chatMsg{role: "error", text: "AI 没有回答，再试一次"})
		return
	}
	r.commit(ai)
	text := strings.Join(r.texts, "\n\n")
	looked := false // the reply looked things up, and goes on
	for _, call := range r.calls {
		looked = looked || isLibraryTool(call.name)
	}
	if looked {
		if text != "" {
			ai.msgs = append(ai.msgs, chatMsg{role: "assistant", text: text})
		}
		var queries []string
		for _, call := range r.calls {
			if q := toolQuery(call); q != "" {
				queries = append(queries, q)
			}
		}
		// The queries' vectors first, to search by meaning, then the tools.
		ai.busy = true
		a.embedQueries(queries, func() { a.answerLibraryCalls(r.calls) })
		return
	}
	shown := false
	for i, call := range r.calls {
		var p aiProposal
		if r.truncated && i == len(r.calls)-1 { // cut short in it: whatever reads of it is partial
			ai.answers = append(ai.answers, toolAnswer{id: call.id, text: "回复被截断，这次调用不完整，未应用。", isError: true})
			continue
		}
		if call.name == "propose_new_map" {
			var nm aiNewMap
			if json.Unmarshal([]byte(call.input), &nm) != nil || strings.TrimSpace(nm.Name) == "" {
				if !r.truncated { // cut short: asked again below
					ai.msgs = append(ai.msgs, chatMsg{role: "error", text: "无法读取 AI 提出的新导图"})
				}
				ai.answers = append(ai.answers, toolAnswer{id: call.id, text: "无法解析，没有创建。", isError: true})
				continue
			}
			nm.Name = strings.TrimSpace(nm.Name)
			p = aiProposal{Summary: "新建导图「" + nm.Name + "」", NewMap: &nm}
		} else if call.name != "propose_edits" || json.Unmarshal([]byte(call.input), &p) != nil {
			if !r.truncated {
				ai.msgs = append(ai.msgs, chatMsg{role: "error", text: "无法读取 AI 提出的修改"})
			}
			ai.answers = append(ai.answers, toolAnswer{id: call.id, text: "无法解析修改，未应用。", isError: true})
			continue
		}
		msg := chatMsg{role: "assistant", proposal: &p, toolUseID: call.id, baseline: ai.syncBase, material: ai.material}
		if !shown {
			msg.text, shown = text, true
		}
		ai.msgs = append(ai.msgs, msg)
	}
	if !shown && text != "" {
		ai.msgs = append(ai.msgs, chatMsg{role: "assistant", text: text})
	}
	if r.truncated {
		// Cut short at the length a reply may have: asked once to go on in
		// smaller parts, its edits in batches.
		if ai.continued < 1 {
			ai.continued++
			ai.msgs = append(ai.msgs, chatMsg{role: "tool", text: "回复太长被截断了，正在让 AI 分批继续…"})
			a.aiTurn(aiQuestion{text: aiContinuePrompt})
			return
		}
		ai.msgs = append(ai.msgs, chatMsg{role: "error", text: "回复太长，被截断了。可以让 AI 只处理一部分（比如一个分支），或者分几次提。"})
	}
}

// aiContinuePrompt asks a reply cut short to go on.
const aiContinuePrompt = "你上一条回复超出了长度上限，被截断了，没有生效。" +
	"如果是在提出修改：请分批调用 propose_edits，这一批最多 20 项操作，先提最重要的，并在 summary 里说明还剩哪些，用户确认后再提下一批；" +
	"如果是在写回答：从截断的地方接着写，不要重复已写的内容。"

// answerLibraryCalls answers the library tools a reply called, and goes on.
func (a *app) answerLibraryCalls(calls []aiCall) {
	defer wrote(inLib | inAI)
	ai := &a.ai
	ai.busy = false
	for _, call := range calls {
		if !isLibraryTool(call.name) {
			ai.answers = append(ai.answers, toolAnswer{id: call.id, text: "没有展示给用户：请先完成检索，再单独提出修改。", isError: true})
			continue
		}
		result, shown := a.runLibraryTool(call)
		ai.answers = append(ai.answers, toolAnswer{id: call.id, text: result})
		ai.msgs = append(ai.msgs, chatMsg{role: "tool", text: shown})
	}
	if ai.rounds < 8 {
		ai.rounds++
		a.aiTurn(aiQuestion{})
	} else {
		ai.msgs = append(ai.msgs, chatMsg{role: "error", text: "检索次数太多，已停下。可以换个问法再试。"})
	}
}

func aiError(err error) string {
	if s := deepseekError(err); s != "" {
		return s
	}
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 401:
			return "API Key 无效，请在设置中检查。"
		case 403:
			return "没有权限使用这个模型。"
		case 404:
			return "找不到模型或接口地址，请在设置中检查。"
		case 429:
			return "请求太频繁或额度已用完，请稍后再试。"
		case 529, 500, 502, 503:
			return "Claude 服务繁忙，请稍后再试。"
		}
		return fmt.Sprintf("请求失败（%d）：%s", apiErr.StatusCode, apiErr.Error())
	}
	if errors.Is(err, context.Canceled) {
		return "已停止。"
	}
	var plain plainError
	if errors.As(err, &plain) {
		return string(plain)
	}
	return "网络错误：" + err.Error()
}

// plainError is an error shown as it is: not of the network.
type plainError string

func (e plainError) Error() string { return string(e) }

const newMapDescription = "向用户提议新建一张导图（不改当前导图）。用户确认后才会创建并打开它。"

// newMapSchema is the JSON schema of propose_new_map's input.
func newMapSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"name":    map[string]any{"type": "string", "description": "导图的名字，简短，也是文件名"},
			"outline": map[string]any{"type": "string", "description": "中心主题下的各级主题，Markdown 列表：两个空格缩进一层，\"- [ ] 文字\" 是待做任务；行尾空一格写 <clip:资料ID> 或 <mindmap:导图路径#主题ID> 把资料或导图挂到这个主题上"},
		},
		"required":             []string{"name", "outline"},
		"additionalProperties": false,
	}
}

// newMapToolClaude is the tool Claude proposes a new map with.
func newMapToolClaude() anthropic.BetaToolUnionParam {
	schema := newMapSchema()
	return anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{
		Name:        "propose_new_map",
		Description: anthropic.String(newMapDescription),
		Strict:      anthropic.Bool(true),
		InputSchema: anthropic.BetaToolInputSchemaParam{
			Properties:  schema["properties"],
			Required:    schema["required"].([]string),
			ExtraFields: map[string]any{"additionalProperties": false},
		},
	}}
}

// createMapFromAI creates the map the AI proposed, in the folder of the
// open map, and opens it.
func (a *app) createMapFromAI(nm *aiNewMap, material []string) (string, error) {
	name := strings.NewReplacer("/", "-", "\\", "-").Replace(strings.TrimSpace(nm.Name))
	if name == "" {
		name = "新导图"
	}
	path := freeMapPath(a.currentFolder(), name)
	f := model.NewFile(mapName(path))
	f.Sheets[0].Root.Children = model.ParseOutline(nm.Outline)
	if len(material) > 0 {
		a.keepMaterial(f, material)
	}
	if err := f.Save(path); err != nil {
		return "", err
	}
	_, _ = a.versions.Save(path, f, versions.AI, "AI 新建导图", a.now())
	a.refreshFiles()
	if err := a.open(path); err != nil {
		return "", err
	}
	a.tell("已新建导图「" + mapName(path) + "」")
	return mapName(path), nil
}

// scrollState is where the conversation is scrolled, made the first time.
func (ai *aiState) scrollState() *ui.ScrollState {
	defer wrote(inLib | inAI)
	if ai.scroll == nil {
		ai.scroll = ui.NewScrollState()
	}
	return ai.scroll
}

// toEnd scrolls the conversation to its end, as a reply comes.
func (ai *aiState) toEnd() { ai.scrollState().ScrollTo(0, math.MaxFloat32) }
