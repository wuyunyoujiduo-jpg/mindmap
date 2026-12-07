package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/embed"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Semantic search of the library, clips related to a clip or a node,
// reviews of what was kept, and links from nodes to clips.

// embedFunc makes vectors of texts; tests replace it.
type embedFunc func(ctx context.Context, e library.Embedder, texts []string) ([][]float32, error)

func embedWith(ctx context.Context, e library.Embedder, texts []string) ([][]float32, error) {
	return e.Embed(ctx, texts)
}

func (a *app) embedder() library.Embedder {
	if a.cfg.NoEmbed {
		return library.Embedder{}
	}
	return library.Embedder{URL: a.cfg.EmbedURL, Key: a.cfg.EmbedKey, Model: a.cfg.EmbedModel, Local: a.localModel()}
}

// embedQueries makes the vectors of queries not made yet, then calls done;
// at once when semantic search is off.
func (a *app) embedQueries(queries []string, done func()) {
	e := a.embedder()
	var todo []string
	for _, q := range queries {
		if _, ok := a.qvecs[q]; !ok && q != "" && e.On() {
			todo = append(todo, q)
		}
	}
	if len(todo) == 0 {
		done()
		return
	}
	embed := a.embed
	a.async(func() (any, error) {
		return embed(context.Background(), e, todo)
	}, func(v any, err error) {
		if vecs, ok := v.([][]float32); ok && err == nil {
			for i, q := range todo {
				a.qvecs[q] = vecs[i]
			}
		} else if err != nil {
			a.embedErr = err.Error()
		}
		done()
	})
}

// An embedRun is a run of making the clips' vectors: what is left of it
// to do, taken once (the clips were all gone through again after each
// batch, and the text of every one left made each time), and how many
// batches are kept in memory and not written yet.
type embedRun struct {
	lib     *library.Library
	model   string
	todo    []string
	unsaved int
}

const (
	embedBatch = 16 // clips a batch
	// embedWriteEvery is how many batches are made between two writings
	// of the vectors' file, which is written whole: after each batch, a
	// first indexing wrote some megabytes in the window's turn every
	// second or so, and the window stuttered.
	embedWriteEvery = 8
)

// embedLibrary makes the vectors of the clips that have none or changed,
// a batch at a time, in the background. The vectors kept are read first,
// and written as they are made, away from the window as well.
func (a *app) embedLibrary() {
	e := a.embedder()
	if !e.On() || a.embedBusy || a.lib == nil || a.embedErr != "" {
		return
	}
	lib, model := a.lib, e.Name()
	run := &a.collect.embed
	if run.lib != lib || run.model != model {
		*run = embedRun{lib: lib, model: model}
	}
	if !lib.HasVectors(model) {
		a.embedBusy = true
		dir := lib.Dir
		a.async(func() (any, error) { return library.ReadVectors(dir, model), nil }, func(v any, _ error) {
			a.embedBusy = false
			if vs, ok := v.(*library.Vectors); ok && lib == a.lib {
				lib.UseVectors(vs)
				a.embedLibrary()
			}
		})
		return
	}
	var ids, texts []string
	for len(ids) == 0 {
		if len(run.todo) == 0 {
			// Looked at again when a run is done, for what changed meanwhile.
			if run.todo = lib.ToEmbed(model); len(run.todo) == 0 {
				break
			}
		}
		if a.embedTotal == 0 {
			a.embedTotal, a.embedSince, a.embedResult = len(run.todo), a.now(), ""
		}
		a.embedLeft = len(run.todo)
		n := min(embedBatch, len(run.todo))
		ids, texts = lib.EmbedTexts(run.todo[:n]) // those of them there still
		run.todo = run.todo[n:]
	}
	// What was made and is not written yet is, with the next batch's work
	// or, the run over, by itself.
	var write func() error
	if run.unsaved >= embedWriteEvery || len(ids) == 0 && run.unsaved > 0 {
		write, run.unsaved = lib.VectorsWriter(), 0
	}
	if len(ids) == 0 && write == nil {
		// A run over: said, when it was long enough to have shown.
		if a.embedTotal > 1 && a.now().Sub(a.embedSince) > 2*time.Second {
			a.embedResult = fmt.Sprintf("已为 %d 条建立语义索引", a.embedTotal)
		}
		a.embedTotal, a.embedLeft = 0, 0
		return
	}
	a.embedBusy = true
	embed := a.embed
	a.async(func() (any, error) {
		if write != nil {
			if err := write(); err != nil {
				return nil, err
			}
		}
		if len(ids) == 0 {
			return [][]float32(nil), nil
		}
		return embed(context.Background(), e, texts)
	}, func(v any, err error) {
		a.embedBusy = false
		if lib != a.lib {
			a.embedTotal, a.embedLeft = 0, 0
			return // another folder since
		}
		vecs, _ := v.([][]float32)
		if err == nil && len(vecs) != len(ids) {
			err = errors.New("向量模型的回复有误")
		}
		if err != nil {
			a.embedErr = err.Error()
			a.embedTotal, a.embedLeft = 0, 0
			run.todo = nil
			if run.unsaved > 0 { // what was made before it failed is kept
				keep := lib.VectorsWriter()
				run.unsaved, a.embedBusy = 0, true
				a.async(func() (any, error) { return nil, keep() }, func(any, error) { a.embedBusy = false })
			}
			return
		}
		if len(ids) > 0 {
			lib.KeepVectors(model, ids, texts, vecs)
			run.unsaved++
		}
		// Nothing of the library's that is synced was written: the vectors
		// are this computer's, made again on another.
		a.embedLibrary()
	})
}

// searchQueryVector asks for the vector of the library's search once the
// typing has paused.
func (a *app) searchQueryVector() {
	c := ui.Current()
	q := strings.TrimSpace(a.libQuery)
	if q == "" || !a.embedder().On() || a.qPending[q] {
		return
	}
	if _, ok := a.qvecs[q]; ok {
		return
	}
	if wait := 400*time.Millisecond - a.now().Sub(a.libQueryAt); wait > 0 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(wait)
		return
	}
	a.qPending[q] = true
	a.embedQueries([]string{q}, func() { delete(a.qPending, q) })
}

// relatedSection lists the clips like the one shown.
func (a *app) relatedSection(clip *library.Clip) {
	model := a.embedder().Name()
	key := fmt.Sprint(clip.ID, a.lib.Version, model)
	if a.relatedFor != key {
		a.relatedFor, a.relatedList = key, a.lib.Related(clip, model, 5)
	}
	hits := a.relatedList
	if len(hits) == 0 {
		return
	}
	section(iconLibrary, "相关资料", nil, func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			for _, h := range hits {
				// TODO(mygo 1.0): clipLink no longer takes a context: give the key to the element it makes with .Key
				a.clipLink(h.Clip)
			}
		})
	})
}

// clipLink is a clip's line that shows it in the library when clicked.
func (a *app) clipLink(clip *library.Clip) {
	row := ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label("打开资料 " + clip.Label())
	row.OnClick(func() {
		id := clip.ID
		a.later(func() { a.showClip(id) })
	})
	row.Children(func() {
		glyph(kindIcon(clip.Kind), 13, s.Palette.Accent)
		ui.Text(clip.Label()).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if clip.Desc != "" {
			ui.Text(library.Mask(clip.Desc)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(2), s.MinWidth(0))
		}
	})
}

// showClip shows a clip in the library.
func (a *app) showClip(id string) {
	if a.lib.Find(id) == nil {
		a.saveErr = "链接的资料已不存在"
		return
	}
	a.showLibrary()
	a.libSel, a.libQuery, a.libCat, a.libTag, a.libKind = id, "", "", "", kindAll
}

// nodeRelatedSection is the material a node may be about, not linked to
// it yet: clips, and nodes of other maps, a click linking each.
func (a *app) nodeRelatedSection(n *model.Node) {
	clips, nodes := a.relatedOfCached(n)
	if len(clips)+len(nodes) == 0 {
		return
	}

	id := n.ID
	attach := func(link string) {
		a.later(func() {
			if node := a.file.Node(id); node != nil {
				a.addLink(node, link)
			}
		})
	}
	field("可能相关", func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, h := range clips {
				clip := h.Clip
				ui.Row().Key("nc"+clip.ID).Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0)).Children(func() { a.clipLink(clip) })
					ui.Link("挂上", "").Style(s.FontSize(11), s.Padding(fingerPad(), fingerPad()*0.6)).Label("挂上 " + clip.Label()).Tooltip("把这条资料挂到主题上").OnClick(func() {
						attach(clipScheme + clip.ID)
					})
				})
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, p := range nodes {
				p := p
				ui.Row().Key("nn"+p.id).Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					row := ui.Row().Style(s.Gap(6), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Cursor(s.CursorPointer), s.MinHeight(fingerRow()), s.Align(s.Center)).Label("前往 " + p.title)
					row.OnClick(func() {
						a.later(func() { a.goToNode(p.path, p.sheet, p.id) })
					})
					row.Children(func() {
						ui.Text("🔗").Style(s.FontSize(12), s.NoShrink(true))
						ui.Text(p.title).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.MaxLines(1))
					})
					ui.Link("挂上", "").Style(s.FontSize(11), s.Padding(fingerPad(), fingerPad()*0.6)).Label("挂上 " + p.title).Tooltip("链接到另一张导图的这个主题").OnClick(func() {
						attach(a.nodeLinkTo(p.path, p.id))
					})
				})
			}
			ui.Text("按标题、标签和意思在收集和其他导图里找到的").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// relatedPause is how long the writing of a topic's title rests before
// what the topic may be about is looked for again.
const relatedPause = 400 * time.Millisecond

// relatedRuns counts the times relatedOf was worked out, for the tests.
var relatedRuns int

// relatedOfCached is relatedOf, worked out again as what it is made of
// changes: the topic's title, tags and links, the clips, the other maps,
// or a query's vector that comes. Not as anything else of the open map
// does: a note written, or a topic dragged, a frame a change, looked
// through the clips and the maps at each. And as the topic's own title is
// written, once the writing rests (relatedPause), with what was found
// before shown until then; relatedWait is how long until, for the page to
// ask for a frame then.
func (a *app) relatedOfCached(n *model.Node) ([]library.Hit, []place) {
	q := strings.TrimSpace(n.Title + " " + strings.Join(n.Tags, " "))
	key := fmt.Sprint(n.ID, "\n", q, "\n", n.Links, a.lib.Version, a.otherMapsSig(), a.qvecs[q] != nil)
	a.relatedWait = 0
	if a.relatedKey == key {
		return a.relatedClips, a.relatedNodes
	}
	if wait := relatedPause - a.now().Sub(a.changed); a.relatedNode == n.ID && wait > 0 {
		a.relatedWait = wait
		return a.relatedClips, a.relatedNodes
	}
	a.relatedKey, a.relatedNode = key, n.ID
	a.relatedClips, a.relatedNodes = a.relatedOf(n)
	relatedRuns++
	return a.relatedClips, a.relatedNodes
}

// clipScheme starts links to clips: "clip:id".
const clipScheme = "clip:"

// clipBacklinks are the nodes of every map that link to a clip.
func (a *app) clipBacklinks(id string) []backlink {
	return a.refIndex().to[clipScheme+id]
}

// clipPlacesSection tells where a clip is used: the nodes linking to it,
// or, when none does, where it may go, a click linking it there.
func (a *app) clipPlacesSection(clip *library.Clip) {
	back := a.clipBacklinks(clip.ID)
	title := "还没放进导图"
	if len(back) > 0 {
		title = fmt.Sprintf("用在 %d 处", len(back))
	}
	ref := clipScheme + clip.ID
	place := func() {
		a.attachRef = ref
		a.openPalette(paletteAttach)
	}
	section(iconMap, title, func() {
		// Later, for one not placed yet: it waits on 今天 till it is.
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case len(back) > 0:
		case clip.ToPlace:
			ui.Text("待归位").Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted))
		default:
			ghostButton("稍后归位", "先放进「等着归位」，之后再决定挂到哪").OnClick(func() {
				a.later(func() { a.markToPlace(clip) })
			})
		}
		softButton("放到导图…", "挂到某张导图的某个主题上").Style(s.Height(28)).OnClick(func() {
			a.later(place)
		})
	}, func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, b := range back {
				row := ui.Row().Key(fmt.Sprint("cb", i)).Style(s.Gap(6), s.Cursor(s.CursorPointer), s.MinHeight(fingerRow()), s.Align(s.Center)).Label("前往 " + b.title)
				row.OnClick(func() {
					b := b
					a.later(func() { a.goToNode(b.path, b.sheet, b.id) })
				})
				row.Children(func() {
					ui.Text("↩").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					ui.Text(mapName(b.path)+" › "+b.title).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.MaxLines(1))
				})
			}
			if len(back) > 0 {
				return
			}
			places := a.placesOf(clip)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(places) == 0 {
				ui.Text("挂到导图的主题上，资料就和项目串起来了").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				return
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, p := range places {
				ui.Row().Key(fmt.Sprint("place", i)).Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text("建议："+p.title).Style(s.FontSize(12), s.Grow(1), s.Shrink(1), s.MinWidth(0), s.MaxLines(2))
					// TODO(mygo 1.0): button no longer takes a context: give the key to the element it makes with .Key
					button("挂上").Style(s.FontSize(11)).Tooltip("把这条资料挂到「" + p.title + "」").OnClick(func() {
						p := p
						a.later(func() {
							if err := a.attachTo(p.path, p.id, ref, "资料"); err != nil {
								a.libFail(err.Error())
							}
						})
					})
				})
			}
		})
	})
}

// placesOf are where a clip may go, worked out again as the clips or the
// maps change.
func (a *app) placesOf(clip *library.Clip) []place {
	key := fmt.Sprint(clip.ID, a.lib.Version, a.refIndex().sig)
	if a.placesKey != key {
		a.placesKey, a.placesList = key, a.placesFor(clip, 3)
	}
	return a.placesList
}

// recentClips are the clips kept in the last days, newest first.
func (a *app) recentClips(days int) []*library.Clip {
	since := a.now().AddDate(0, 0, -days)
	var out []*library.Clip
	for _, c := range a.lib.Clips {
		if c.Created.After(since) {
			out = append(out, c)
		}
	}
	return out
}

// aiReview asks the AI to sum up what was kept in the last days.
func (a *app) aiReview(days int) {
	clips := a.recentClips(days)
	if len(clips) == 0 {
		a.libFail(fmt.Sprintf("最近 %d 天没有收藏资料。", days))
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "最近 %d 天收藏的 %d 条资料：\n", days, len(clips))
	for i, c := range clips {
		if i == 80 {
			fmt.Fprintf(&b, "…还有 %d 条\n", len(clips)-i)
			break
		}
		b.WriteString("\n" + library.Brief(c, ""))
	}
	prompt := fmt.Sprintf("回顾我最近 %d 天收藏的资料（见下文）：按主题归纳成几组，每组说清讲了什么、有什么值得用的结论或行动，写出依据的资料标题；最后列出最值得深入看的 3 条和可以跟进的事。用 Markdown，简洁。", days)
	a.showLibrary()
	a.aiOpen = true
	a.ai.draft = prompt
	a.ai.extra = b.String()
	a.aiSend()
}

// embedPresets are embedding models the settings fill in.
var embedPresets = []struct{ name, url, model, note string }{
	{"Ollama（本机，免费离线）", "http://localhost:11434/v1", "bge-m3", "先安装 Ollama（ollama.com），在终端运行 ollama pull bge-m3"},
	{"硅基流动", "https://api.siliconflow.cn/v1", "BAAI/bge-m3", "在 cloud.siliconflow.cn 注册并创建 API Key，bge-m3 免费"},
	{"OpenAI", "https://api.openai.com/v1", "text-embedding-3-small", "需要 OpenAI 的 API Key"},
}

// embedSettings is the settings' part on the embedding model of the
// library's semantic search.
func (a *app) embedSettings() {
	d := &a.embedDrafts
	rowsField("检索", "", func() {
		on := !a.cfg.NoEmbed
		switchRow(&on, "语义检索", "按意思检索资料（如搜「数据库变慢」能找到「SQL 优化」），并推荐相关资料", func() {
			a.cfg.NoEmbed = !on
			a.cfg.save()
			a.embedErr, a.qvecs = "", map[string][]float32{}
			a.embedLibrary()
		})
	})
	if a.cfg.NoEmbed {
		return
	}
	field("离线插件", func() {
		ui.Column().Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			switch {
			case a.cfg.EmbedURL == "":
				a.pluginSettings()
			case a.cfg.EmbedURL != "":
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text("正在使用外部向量模型 "+a.cfg.EmbedModel).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
					// TODO(mygo 1.0): this handler changes a.cfg.EmbedURL, a.cfg.EmbedKey, a.cfg.EmbedModel, a.embedDrafts, a.embedErr, a.embedTest, a.qvecs, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					button("改用离线插件").Style(s.FontSize(12)).OnClick(func() {
						a.cfg.EmbedURL, a.cfg.EmbedKey, a.cfg.EmbedModel = "", "", ""
						a.embedDrafts = [3]string{}
						a.cfg.save()
						a.embedErr, a.embedTest, a.qvecs = "", "", map[string][]float32{}
						a.embedLibrary()
					})
				})
			}
		})
	})
	rowsField("外部向量模型", "更准；支持任何 OpenAI 兼容的 /embeddings 接口。填了就用它，不用离线插件。", func() {
		setRow("常用的", "点一个填上地址和模型", func() {
			for _, p := range embedPresets {
				// TODO(mygo 1.0): this handler changes d[0], d[2], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				// TODO(mygo 1.0): button no longer takes a context: give the key to the element it makes with .Key
				button(p.name).Style(s.FontSize(12)).Tooltip(p.note).OnClick(func() {
					d[0], d[2] = p.url, p.model
				})
			}
		})
		setLine()
		setRow("接口地址", "", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep d[0] in a *ui.Signal and pass it
			ui.TextInput(&d[0]).Placeholder("如 http://localhost:11434/v1").Key("embed-url").Label("向量接口地址").Style(s.Width(280))
		})
		setLine()
		setRow("API Key", "Ollama 不需要", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep d[1] in a *ui.Signal and pass it
			ui.TextInput(&d[1]).Password(true).Placeholder("sk-…").Key("embed-key").Label("向量 API Key").Style(s.Width(280))
		})
		setLine()
		setRow("模型", "", func() {
			// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep d[2] in a *ui.Signal and pass it
			ui.TextInput(&d[2]).Placeholder("如 bge-m3").Key("embed-model").Label("向量模型").Style(s.Width(280))
		})
		setLine()
		ui.Column().Style(s.Padding(12, 0), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				changed := d[0] != a.cfg.EmbedURL || d[1] != a.cfg.EmbedKey || d[2] != a.cfg.EmbedModel
				inkButton("保存并测试", changed || a.embedErr != "").OnClick(func() {
					a.cfg.EmbedURL = strings.TrimRight(strings.TrimSpace(d[0]), "/")
					a.cfg.EmbedKey = strings.TrimSpace(d[1])
					a.cfg.EmbedModel = strings.TrimSpace(d[2])
					a.cfg.save()
					a.embedErr, a.embedTest = "", "测试中…"
					a.qvecs = map[string][]float32{}
					if !a.embedder().On() {
						a.embedTest = "未设置外部向量模型"
					} else {
						a.embedQueries([]string{"测试"}, func() {
							if a.embedErr != "" {
								a.embedTest = "✕ " + a.embedErr
								return
							}
							a.embedTest = "✓ 连接成功，正在为资料建立语义索引"
							a.embedLibrary()
						})
					}
				})
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if a.embedTest != "" {
					col := s.Palette.TextMuted
					if strings.HasPrefix(a.embedTest, "✕") {
						col = s.Palette.Danger
					}
					ui.Text(a.embedTest).Style(s.FontSize(12), s.TextColor(col), s.Grow(1))
				}
			})
		})
	})
}

// backupSettings is the settings' part on backups.
func (a *app) backupSettings() {
	// By hand, then by itself: a row a thing, the folder and the last time
	// each on its own, not run together in a word under a name.
	rowsField("手动", "", func() {
		setRow("立即备份", "把导图文件夹（含收集的资料、图片和附件）打包成一个 zip", func() {
			if busyClicked(busyKey("立即备份…", "选一个地方，存下一份 zip", a.backupBusy, true, false), a.backupBusy, true) {
				a.backupNow()
			}
		})
	})
	pick := func() {
		a.plat.PickFolder(func(dir string) {
			if dir != "" {
				a.cfg.BackupDir, a.cfg.BackupOff, a.cfg.BackupLast = dir, false, time.Time{}
				a.cfg.save()
				a.autoBackup()
			}
		})
	}
	rowsField("自动", "两台电脑之间同步，用「同步」页的 GitHub，或把导图文件夹放进 iCloud 云盘，两种选一种：共用一个云盘文件夹的两台电脑，最多一台再开 GitHub 同步，否则两边会互相覆盖。另外定期备份到别的地方。", func() {
		dir := a.backupDir()
		on := dir != ""
		was := on
		switchRow(&on, "每天自动备份", "每天第一次打开时备份一份，写完读一遍确认完好，保留最近 14 份", func() {
			switch {
			case was: // off: the folder is forgotten
				a.cfg.BackupDir, a.cfg.BackupOff = "", true
				a.cfg.save()
			case onPhone: // a phone keeps none unless asked where
				pick()
			default: // on: where it was by default, which 更换… changes
				a.cfg.BackupOff, a.cfg.BackupLast = false, time.Time{}
				a.cfg.save()
				a.autoBackup()
			}
		})
		if dir == "" {
			return
		}
		setLine()
		where := dir
		if a.cfg.BackupDir == "" {
			where = "本机 · " + dir
		}
		setRow("备份到", where, func() {
			ui.Row().Style(s.Gap(6)).Children(func() {
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if !onPhone && button(revealWord()).Tooltip("打开备份所在的文件夹").Clicked() {
					_ = os.MkdirAll(dir, 0o755)
					a.plat.ShowInFolder(dir)
				}
				button("更换…").Tooltip("更换自动备份的文件夹").OnClick(func() {
					pick()
				})
			})
		})
		setLine()
		last := "还没有备份过"
		if !a.cfg.BackupLast.IsZero() {
			last = relTime(a.now(), a.cfg.BackupLast) + " · " + a.cfg.BackupLast.Format("2006-01-02 15:04")
			if a.cfg.BackupFiles > 0 && a.backupErr == "" {
				last += fmt.Sprintf(" · 已校验 %d 个文件", a.cfg.BackupFiles)
			}
		}
		setRow("上次备份", last, nil)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.backupErr != "" {
			setLine()
			ui.Text("自动备份失败："+a.backupErr).Style(s.FontSize(textSmall), s.TextColor(s.Palette.Danger), s.Margin(10, 0))
		}
	})
	a.restoreRows()
}

// The embedding model of the library's semantic search is a plugin: not
// in the app, but downloaded when wanted (see plugin.go) into the app's
// folder. Where MINDMAP_EMBED_MODEL says, or among the app's resources
// (a build from source can put it there), it is taken as well.

// localModelPaths are where the model is looked for, the first found used.
var localModelPaths = func() []string {
	var out []string
	if p := os.Getenv("MINDMAP_EMBED_MODEL"); p != "" {
		out = append(out, p)
	}
	if p := pluginPath(); p != "" {
		out = append(out, p)
	}
	if dir := resourcesDir(); dir != "" {
		out = append(out, filepath.Join(dir, embed.FileName))
	}
	return out
}

var (
	localMu     sync.Mutex
	localLoaded bool
	localModel  *embed.Model
)

// loadLocalModel reads the model once, nil when there is none.
func loadLocalModel() *embed.Model {
	localMu.Lock()
	defer localMu.Unlock()
	if !localLoaded {
		localLoaded = true
		for _, p := range localModelPaths() {
			if m, err := embed.Load(p); err == nil {
				localModel = m
				break
			}
		}
	}
	return localModel
}

// reloadLocalModel reads the model again, as after it was downloaded or
// removed.
func reloadLocalModel() *embed.Model {
	localMu.Lock()
	localLoaded, localModel = false, nil
	localMu.Unlock()
	return loadLocalModel()
}

func (a *app) localModel() *embed.Model {
	if a.noLocalModel {
		return nil
	}
	return loadLocalModel()
}

// mentions are the thoughts that name a clip and those it names, as of a
// state of the library and of the clip's text.
type mentions struct {
	lib      *library.Library
	version  int
	id, text string
	by, of   []*library.Clip
}

// clipMentions tells which thoughts name a clip (<clip:id> in their words)
// and which it names: the links among what is collected, both ways, each a
// click from the other. Nothing shows for a clip with neither.
func (a *app) clipMentions(clip *library.Clip) {
	// Looked for once for the clip and the library as they are: every
	// clip's text was read for its name at each frame its details showed.
	m := &a.collect.mentions
	if m.lib != a.lib || m.version != a.lib.Version || m.id != clip.ID || m.text != clip.Text {
		*m = mentions{lib: a.lib, version: a.lib.Version, id: clip.ID, text: clip.Text}
		mark := "<" + clipScheme + clip.ID + ">"
		for _, cl := range a.lib.Clips {
			if cl.ID != clip.ID && strings.Contains(cl.Text, mark) {
				m.by = append(m.by, cl)
			}
		}
		if strings.Contains(clip.Text, "<"+clipScheme) {
			for _, found := range clipRef.FindAllStringSubmatch(clip.Text, -1) {
				if cl := a.lib.Find(found[1]); cl != nil && cl.ID != clip.ID && !slices.Contains(m.of, cl) {
					m.of = append(m.of, cl)
				}
			}
		}
	}
	by, of := m.by, m.of
	if len(by)+len(of) == 0 {
		return
	}
	rows := func(key, head string, list []*library.Clip) {
		if len(list) == 0 {
			return
		}
		ui.Text(head).Style(s.FontSize(textCaption), s.TextColor(s.Palette.TextMuted))
		for _, cl := range list {
			id := cl.ID
			row := ui.Row().Key(key+id).Style(s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer), s.MinHeight(fingerRow())).Label("前往 " + cl.Label())
			row.OnClick(func() {
				a.later(func() { a.libSel, a.libTagText = id, "" })
			})
			row.Children(func() {
				// TODO(mygo 1.0): .Background(clipColor(cl.Kind)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(6), s.Height(6)).Style(s.Radius(3), s.Background(clipColor(cl.Kind)), s.NoShrink(true))
				ui.Text(cl.Label()).Style(s.FontSize(12), s.TextColor(s.Palette.Accent), s.MaxLines(1))
			})
		}
	}
	section(iconLink, fmt.Sprintf("和 %d 条相连", len(by)+len(of)), nil, func() {
		ui.Column().Style(s.Gap(5)).Children(func() {
			rows("by:", "提到它的", by)
			rows("of:", "它提到的", of)
		})
	})
}
