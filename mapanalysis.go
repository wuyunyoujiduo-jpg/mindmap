package main

import (
	"context"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/atomicfile"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/library"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/model"
)

// Maps are analyzed by the AI as clips are organized: a line on what the
// map is, a summary, a category, tags, keywords and synonyms, which the
// search finds it by. An analysis is kept beside the library, in
// .library/maps/, one file a map, not in the map: writing it touches no
// map, its history or what is being edited. It is keyed by the map's path
// relative to the maps folder, and follows the map when it is renamed in
// the app; one renamed elsewhere takes it back by its content's hash.

// mapMetaDir is where the maps' analyses are kept.
func (a *app) mapMetaDir() string { return filepath.Join(a.dir, ".library", "maps") }

// mapMeta is the file of a map's analysis.
type mapMeta struct {
	Path string `json:"path"` // of the map, relative to the maps folder, with slashes
	model.Analysis
}

// mapKey is a map's path relative to the maps folder, with slashes.
func (a *app) mapKey(path string) string {
	rel, err := filepath.Rel(a.dir, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

func mapMetaName(key string) string {
	h := sha1.Sum([]byte(key))
	return hex.EncodeToString(h[:8]) + ".json"
}

// loadMapMetas reads the analyses again when their folder changed: when
// one was written, or the sync brought some. The folder is looked at once
// a tick (looked), not at each asking: 收集's wall asks at every frame,
// and the search for every map at each letter typed. What the app writes
// itself it reads at once (readMapMetas).
func (a *app) loadMapMetas() {
	at := a.looked()
	if a.mapMetas != nil && a.mapMetaFor == a.dir && at == a.mapMetaLooked && !at.tick.IsZero() {
		return
	}
	a.mapMetaLooked = at
	a.readMapMetas()
}

// readMapMetas reads the analyses again if their folder changed, now.
func (a *app) readMapMetas() {
	dir := a.mapMetaDir()
	mt := modTime(dir)
	if a.mapMetas != nil && mt.Equal(a.mapMetaMod) && a.mapMetaFor == a.dir {
		return
	}
	a.mapMetaMod, a.mapMetaFor = mt, a.dir
	a.mapMetas = map[string]*model.Analysis{}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var m mapMeta
		if json.Unmarshal(data, &m) == nil && m.Path != "" {
			an := m.Analysis
			a.mapMetas[m.Path] = &an
		}
	}
	a.mapMetaVersion++
}

// analysisOf is the analysis of a map, nil when there is none.
func (a *app) analysisOf(path string) *model.Analysis {
	a.loadMapMetas()
	return a.mapMetas[a.mapKey(path)]
}

// writeMapMeta keeps the analysis of a map, by its key.
func (a *app) writeMapMeta(key string, an *model.Analysis) error {
	dir := a.mapMetaDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(mapMeta{Path: key, Analysis: *an}, "", "  ")
	if err != nil {
		return err
	}
	if err := atomicfile.Write(filepath.Join(dir, mapMetaName(key)), data, 0o644); err != nil {
		return err
	}
	a.readMapMetas()
	a.mapMetas[key] = an
	a.mapMetaVersion++
	return nil
}

// removeMapMeta drops the analysis of a map deleted.
func (a *app) removeMapMeta(path string) {
	key := a.mapKey(path)
	if err := os.Remove(filepath.Join(a.mapMetaDir(), mapMetaName(key))); err == nil {
		a.readMapMetas()
		delete(a.mapMetas, key)
		a.mapMetaVersion++
	}
}

// moveMapMetas has the analyses follow the maps moved: follow gives a
// path's new place.
func (a *app) moveMapMetas(follow func(string) string) {
	a.loadMapMetas()
	type move struct {
		from, to string
		an       *model.Analysis
	}
	var moves []move
	for key, an := range a.mapMetas {
		from := filepath.Join(a.dir, filepath.FromSlash(key))
		if to := follow(from); to != from {
			moves = append(moves, move{key, a.mapKey(to), an})
		}
	}
	for _, m := range moves {
		if a.writeMapMeta(m.to, m.an) == nil {
			_ = os.Remove(filepath.Join(a.mapMetaDir(), mapMetaName(m.from)))
			delete(a.mapMetas, m.from)
		}
	}
}

// adoptMapMeta gives a map without an analysis the one left by a map that
// is no more, whose content was the same: the map renamed or moved in
// Finder.
func (a *app) adoptMapMeta(path string, f *model.File) *model.Analysis {
	a.loadMapMetas()
	key := a.mapKey(path)
	if an := a.mapMetas[key]; an != nil {
		return an
	}
	hash := f.ContentHash()
	for k, an := range a.mapMetas {
		if an.Hash != hash {
			continue
		}
		if _, err := os.Stat(filepath.Join(a.dir, filepath.FromSlash(k))); err == nil {
			continue // still there: a copy, which keeps its own
		}
		if a.writeMapMeta(key, an) == nil {
			_ = os.Remove(filepath.Join(a.mapMetaDir(), mapMetaName(k)))
			delete(a.mapMetas, k)
		}
		return an
	}
	return nil
}

// mapFile is a map's content: the open map's as edited, or the file's.
func (a *app) mapFile(path string) *model.File {
	if path == a.path && a.file != nil {
		return a.file
	}
	return a.indexed(path)
}

// mapAnalysisPrompt is what the AI is given of a map.
func (a *app) mapAnalysisPrompt(path string, f *model.File) string {
	done, total := 0, 0
	for _, d := range f.Sheets {
		dd, tt := d.Root.Progress()
		done, total = done+dd, total+tt
	}
	text := f.Outline(6000)
	if total > 0 {
		text = fmt.Sprintf("任务：%d 个，完成 %d 个\n\n", total, done) + text
	}
	clip := library.Clip{Kind: kindMap, Title: mapName(path), Text: text, Created: modTime(path)}
	return organizePromptFor(&clip, a.organizePrompt())
}

// kindMap marks a map among the clips the library's search finds.
const kindMap = library.KindMap

// analyzeMap asks the AI to analyze a map.
func (a *app) analyzeMap(path string) {
	if a.mapWorking != "" || providerKey(a.cfg) == "" {
		return
	}
	f := a.mapFile(path)
	if f == nil {
		return
	}
	key, hash := a.mapKey(path), f.ContentHash()
	prompt := a.mapAnalysisPrompt(path, f)
	a.mapWorking, a.mapErr = path, ""
	cfg := a.cfg
	send, sendDS := a.sendAI, a.sendDeepSeek
	a.async(func() (any, error) {
		return askOrganize(context.Background(), cfg, send, sendDS, prompt, nil)
	}, func(v any, err error) {
		auto := a.mapAuto
		a.mapWorking, a.mapAuto = "", false
		o, _ := v.(*clipOrganized)
		if err != nil || o == nil {
			if err == nil {
				err = plainError("AI 没有回答")
			}
			a.mapErr = "AI 分析失败：" + aiError(err)
			if auto { // no more by itself until the settings change
				a.mapAutoFailed = cfg.AIProvider + providerKey(cfg)
				a.mapErr = "自动分析失败，已暂停：" + aiError(err)
			}
			return
		}
		an := &model.Analysis{Desc: o.Desc, Summary: o.Summary, Category: o.Category, Tags: o.Tags,
			Keywords: o.Keywords, Synonyms: o.Synonyms, Analysis: o.Analysis, Hash: hash, Updated: a.now()}
		if err := a.writeMapMeta(key, an); err != nil {
			a.mapErr = "保存分析失败：" + err.Error()
		}
	})
}

// mapAnalysisSection shows the open map's analysis in the canvas panel,
// and analyzes it.
func (a *app) mapAnalysisSection() {
	an := a.adoptMapMeta(a.path, a.file)
	// Another map being analyzed is a wait as any: its sign comes by
	// waitShown, not before it has lasted, nor gone at once (it was a
	// bare spinner, there from the first frame).
	other := a.mapWorking != "" && a.mapWorking != a.path
	spin := waitShown("map-analysis-other", other)
	// TODO(mygo 1.0): section no longer takes a context: give the key to the element it makes with .Key
	section(iconSparkle, "AI 分析", func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case a.mapWorking == a.path: // said in the card, by its steps
		case other:
			if spin {
				ui.Spinner().Style(style.Width(13), style.Height(13))
			}
			ui.Text("正在分析「"+mapName(a.mapWorking)+"」").Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.MaxWidth(150))

		case providerKey(a.cfg) != "":
			label := "分析导图"
			if an != nil {
				label = "重新分析"
			}
			button(label).Style(style.FontSize(12), style.Padding(2, 10)).Disabled(a.mapWorking != "").
				Tooltip("让 AI 读这张导图，写一句话说明、摘要、分类、标签和检索用的关键词、同义词，方便以后搜索").OnClick(func() {
				a.analyzeMap(a.path)
			})
		}
	}, func() {
		if a.mapWorking == a.path {
			stageLines("map-analysis", []string{"读了这张导图的主题和备注"}, "AI 正在写说明、摘要和关键词…")
		} else {
			stageOver("map-analysis")
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.mapErr != "" {
			ui.Row().Key("failed").Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
				ui.Text(a.mapErr).Style(style.FontSize(12), style.TextColor(style.Palette.Danger), style.Grow(1), style.Shrink(1), style.MinWidth(0))
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if a.mapWorking == "" && providerKey(a.cfg) != "" && sparkKey("重试", "再分析一次").Clicked() {
					a.later(func() { a.analyzeMap(a.path) })
				}
			})
		}
		if providerKey(a.cfg) != "" {
			auto := !a.cfg.MapAutoOff
			switchRow(&auto, "自动分析导图", "导图停止编辑 2 分钟后，AI 自动分析或更新；其他改过的导图也会依次分析", func() {
				a.cfg.MapAutoOff = !auto
				a.mapAutoFailed, a.mapErr = "", ""
				a.cfg.save()
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if an == nil {
			msg := "AI 分析这张导图后，搜索时也能按它讲的内容、同义词找到它；收集和 AI 助手也能检索到。"
			if providerKey(a.cfg) == "" {
				msg += "先在 AI 助手的设置里填写 API Key。"
			}
			ui.Text(msg).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted))
			return
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if an.Hash != a.file.ContentHash() {
			ui.Text("导图改过了，分析是 "+an.Updated.Format("01-02 15:04")+" 的").Style(style.FontSize(11), style.TextColor(style.Palette.Warning))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if an.Desc != "" {
			ui.Text(an.Desc).Style(style.FontSize(13)).Selectable()
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if an.Summary != "" {
			ui.Text(an.Summary).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted)).Selectable()
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if an.Category != "" || len(an.Tags) > 0 {
			ui.Row().Style(style.Wrap(true), style.Gap(4), style.GapY(4)).Children(func() {
				if an.Category != "" {
					// TODO(mygo 1.0): .Background(style.Palette.Accent.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(style.Padding(1, 8), style.Radius(999), style.Background(style.Palette.Accent.Alpha(0.14))).Children(func() {
						ui.Text(an.Category).Style(style.FontSize(11), style.TextColor(style.Palette.Accent))
					})
				}
				for _, tag := range an.Tags {
					ui.Text("#"+tag).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
				}
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if words := slices.Concat(an.Keywords, an.Synonyms); len(words) > 0 {
			ui.Text("检索词："+strings.Join(words, "、")).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
		}
		if an.Analysis != "" {
			// TODO(mygo 1.0): markdownView no longer takes a context: give the key to the element it makes with .Key
			markdownView(an.Analysis, 12)
		}
	})
}

// mapClips are the maps as clips, for the library's search: their
// analysis, and their nodes' titles and notes as text. They are made
// again when a map or an analysis changes, and never kept as clips.
func (a *app) mapClips() []*library.Clip {
	sig := a.mapsState()
	if sig == a.mapClipsSig {
		return a.mapClipsList
	}
	var clips []*library.Clip
	for _, fi := range a.files {
		f := a.mapFile(fi.Path)
		if f == nil {
			continue
		}
		c := &library.Clip{ID: "map:" + fi.Path, Kind: kindMap, Title: mapName(fi.Path), Created: fi.Modified, Updated: fi.Modified}
		var text strings.Builder
		for _, d := range f.Sheets {
			d.Walk(func(n, _ *model.Node, _ int) bool {
				if text.Len() < 60000 {
					text.WriteString(n.Title + "\n")
					if n.Note != "" {
						text.WriteString(n.Note + "\n")
					}
				}
				return true
			})
		}
		c.Text = text.String()
		if an := a.adoptMapMeta(fi.Path, f); an != nil {
			c.Desc, c.Summary, c.Category, c.Tags = an.Desc, an.Summary, an.Category, an.Tags
			c.Keywords, c.Synonyms, c.Analysis = an.Keywords, an.Synonyms, an.Analysis
		}
		clips = append(clips, c)
	}
	a.mapClipsSig, a.mapClipsList, a.mapIndex = sig, clips, nil
	return clips
}

// mapsSeen is the maps as they were when what is worked out of them
// (mapClips, and the links of every map with it) was last asked for.
type mapsSeen struct {
	dir     string
	metas   int             // the analyses, by their count of changes
	list    *model.FileInfo // the list of the maps' files, which each scan of the folder makes anew
	n       int
	sum     uint64      // of their paths and times
	path    string      // the open map, as edited
	file    *model.File //
	edits   int
	changed time.Time
	version int
}

// mapsState names the state of the maps: another when a map's file, the
// open map as edited, or an analysis changed. It is asked for by every
// card of 收集's wall, at every frame (the map a clip is on), and was a
// look at the analyses' folder and a string of every map's path and time
// each time, 29 ms a frame for 150 maps and 120 cards: now a count, moved
// on by comparing what the app holds, with the folder looked at once a
// tick and the files' paths and times gone through only when the folder
// of maps was scanned again.
func (a *app) mapsState() string {
	s := &a.collect.maps
	a.loadMapMetas() // the analyses, as written or brought by the sync: once a tick
	moved := s.version == 0 || s.dir != a.dir || s.metas != a.mapMetaVersion
	var list *model.FileInfo
	if len(a.files) > 0 {
		list = &a.files[0]
	}
	if list != s.list || len(a.files) != s.n {
		h := fnv.New64a()
		for _, f := range a.files {
			h.Write([]byte(f.Path))
			var at [9]byte
			binary.LittleEndian.PutUint64(at[:], uint64(f.Modified.UnixNano()))
			h.Write(at[:]) // and a byte between two
		}
		moved = moved || len(a.files) != s.n || h.Sum64() != s.sum
		s.list, s.n, s.sum = list, len(a.files), h.Sum64()
	}
	path, file := a.path, a.file
	if path == "" || file == nil {
		path, file = "", nil
	}
	if path != s.path || file != s.file || file != nil && (s.edits != a.edits || !s.changed.Equal(a.changed)) {
		moved = true
	}
	if moved {
		s.dir, s.metas, s.path, s.file, s.edits, s.changed = a.dir, a.mapMetaVersion, path, file, a.edits, a.changed
		s.version++
	}
	return strconv.Itoa(s.version)
}

// searchMaps finds maps by the words of their analysis and content.
func (a *app) searchMaps(query string, keep func(*library.Clip) bool) []library.Hit {
	clips := a.mapClips()
	if a.mapIndex == nil {
		a.mapIndex = library.NewIndex(clips)
	}
	return a.mapIndex.Search(query, keep)
}

// otherMapsSig says the maps but the open one as they are: which they
// are, their files' times, and their analyses.
func (a *app) otherMapsSig() uint64 {
	h := fnv.New64a()
	word := func(s string) { _, _ = h.Write([]byte(s)); _, _ = h.Write([]byte{0}) }
	word(a.dir)
	word(a.path)
	word(strconv.Itoa(a.mapMetaVersion))
	var at [8]byte
	for _, f := range a.files {
		if f.Path == a.path {
			continue
		}
		word(f.Path)
		binary.LittleEndian.PutUint64(at[:], uint64(f.Modified.UnixNano()))
		_, _ = h.Write(at[:])
	}
	return h.Sum64()
}

// othersIndexed counts the times the other maps were indexed, for the
// tests.
var othersIndexed int

// searchOtherMaps finds the maps other than the open one by the words of
// their analysis and content: what a topic's page looks in for what the
// topic may be about (relatedOf), which is never of its own map. Its
// index is made again when one of those maps changes, not as the open
// map is written in: looked for with searchMaps, whose index is of every
// map with the open one as edited, a key typed with a topic's page
// showing indexed the whole folder again, 150 ms of sixty maps.
func (a *app) searchOtherMaps(query string) []library.Hit {
	if sig := a.otherMapsSig(); a.othersIndex == nil || a.othersSig != sig {
		var clips []*library.Clip
		for _, c := range a.mapClips() {
			if mapPathOf(c) != a.path {
				clips = append(clips, c)
			}
		}
		a.othersIndex, a.othersSig = library.NewIndex(clips), sig
		othersIndexed++
	}
	return a.othersIndex.Search(query, nil)
}

// mapPathOf is the path of a map found as a clip.
func mapPathOf(c *library.Clip) string { return strings.TrimPrefix(c.ID, "map:") }

// mapRow is a map in the library's list: a click opens it.
func (a *app) mapRow(clip *library.Clip) {
	path := mapPathOf(clip)
	row := ui.Row().Style(style.Padding(8, 10), style.Gap(10), style.Radius(8), style.Cursor(style.CursorPointer)).Label("导图 " + clip.Title).
		Tooltip("打开导图")
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	row.Style(style.Hover(style.Background(style.Palette.SurfaceHover)))
	row.OnClick(func() {
		a.later(func() {
			a.libOpen = false
			a.openMap(path)
		})
	})
	row.Children(func() {
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
				tile(iconMap, tileBlue, 20)
				ui.Text(clip.Title).Style(style.FontSize(13), style.FontWeight(style.Bold), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
				ui.Text("导图").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.NoWrap(true))
			})
			sub := cmpOr(clip.Desc, clip.Summary)
			if sub == "" {
				sub = "还没有 AI 分析 · " + a.relDir(path)
			}
			ui.Text(sub).Style(style.FontSize(12), style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if clip.Category != "" {
			ui.Text(clip.Category).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted), style.NoWrap(true), style.NoShrink(true))
		}
	})
}

// searchMapsText answers search_maps: the n maps that match best, with
// their nodes that match.
func (a *app) searchMapsText(query string, n int) (string, int) {
	hits := a.searchMaps(query, nil)
	if strings.TrimSpace(query) == "" {
		hits = nil
	}
	if len(hits) > n {
		hits = hits[:n]
	}
	if len(hits) == 0 {
		return "没有找到相关的导图。", 0
	}
	words := strings.Fields(query)
	var b strings.Builder
	for _, h := range hits {
		c := h.Clip
		path := mapPathOf(c)
		fmt.Fprintf(&b, "- 导图「%s」（路径：%s）", c.Title, a.mapKey(path))
		if c.Category != "" {
			b.WriteString(" 分类：" + c.Category)
		}
		if len(c.Tags) > 0 {
			b.WriteString(" 标签：" + strings.Join(c.Tags, "、"))
		}
		b.WriteString("\n")
		if s := cmpOr(c.Desc, c.Summary); s != "" {
			b.WriteString("  " + s + "\n")
		}
		if f := a.mapFile(path); f != nil {
			var lines []string
			for _, d := range f.Sheets {
				d.Walk(func(nd *model.Node, _ *model.Node, _ int) bool {
					if len(lines) >= 5 {
						return false
					}
					for _, w := range words {
						if nd.Matches(w) {
							lines = append(lines, nd.Title)
							break
						}
					}
					return true
				})
			}
			if len(lines) > 0 {
				b.WriteString("  匹配的主题：" + strings.Join(lines, "；") + "\n")
			}
		}
	}
	return b.String(), len(hits)
}

// readMapText answers read_map: a map's outline, by its path relative to
// the maps folder.
func (a *app) readMapText(key string) (result, shown string) {
	key = strings.TrimSpace(filepath.ToSlash(key))
	for _, fi := range a.files {
		if a.mapKey(fi.Path) != key && fi.Path != key {
			continue
		}
		f := a.mapFile(fi.Path)
		if f == nil {
			break
		}
		text := "导图「" + mapName(fi.Path) + "」\n"
		if an := a.analysisOf(fi.Path); an != nil && an.Summary != "" {
			text += "AI 摘要：" + an.Summary + "\n"
		}
		return text + "\n" + f.Outline(12000), "📖 读取导图「" + mapName(fi.Path) + "」"
	}
	return "找不到这张导图：" + key, "没有找到导图 " + key
}

// Maps are analyzed by themselves, one at a time: the open map when it has
// been left unedited a while after a change, then the others whose
// content changed since their analysis. One that fails stops them until
// the provider or key changes.
const (
	mapAutoIdle  = 2 * time.Minute  // the open map unedited this long
	mapAutoEvery = 20 * time.Second // between two analyses
	mapAutoNodes = 3                // maps with fewer nodes are left
)

// autoAnalyzeMaps starts the analysis of a map due, when one is; tick
// calls it.
func (a *app) autoAnalyzeMaps() {
	key := a.cfg.AIProvider + providerKey(a.cfg)
	now := a.now()
	if a.cfg.MapAutoOff || providerKey(a.cfg) == "" || a.mapAutoFailed == key ||
		a.mapWorking != "" || a.libWorking != "" || now.Sub(a.mapAutoAt) < mapAutoEvery {
		return
	}
	if a.mapAutoSkip == nil {
		a.mapAutoSkip = map[string]time.Time{}
	}
	due := func(path string, f *model.File) bool {
		if f == nil || countNodes(f) < mapAutoNodes {
			return false
		}
		an := a.adoptMapMeta(path, f)
		return an == nil || an.Hash != f.ContentHash()
	}
	// The open map, as edited, once it is left a while.
	if a.file != nil && a.path != "" && !a.dirty && !a.conflict && now.Sub(a.changed) >= mapAutoIdle &&
		!a.mapAutoSkip[a.path].Equal(a.changed) {
		a.mapAutoSkip[a.path] = a.changed
		if due(a.path, a.file) {
			a.startAutoAnalysis(a.path)
			return
		}
	}
	// The others, each looked at again when its file changes.
	for _, fi := range a.files {
		if fi.Path == a.path || a.mapAutoSkip[fi.Path].Equal(fi.Modified) {
			continue
		}
		a.mapAutoSkip[fi.Path] = fi.Modified
		if an := a.analysisOf(fi.Path); an != nil && an.Updated.After(fi.Modified) {
			continue // analyzed since it was last written
		}
		if due(fi.Path, a.indexed(fi.Path)) {
			a.startAutoAnalysis(fi.Path)
			return
		}
	}
}

func (a *app) startAutoAnalysis(path string) {
	a.mapAutoAt, a.mapAuto = a.now(), true
	a.analyzeMap(path)
	if a.mapWorking == "" { // not started
		a.mapAuto = false
	}
}

// countNodes counts the nodes of a map, at most up to 100.
func countNodes(f *model.File) int {
	n := 0
	for _, d := range f.Sheets {
		d.Walk(func(*model.Node, *model.Node, int) bool {
			n++
			return n < 100
		})
	}
	return n
}
