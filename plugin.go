package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/wuyunyoujiduo-jpg/mindmap/internal/embed"
)

// The semantic search plugin: the embedding model, downloaded on demand
// from the public mindmap-models repository, through GitHub or, when
// GitHub is slow or blocked, the jsDelivr CDN that mirrors it. The model
// is split into parts under jsDelivr's size limit; a manifest gives their
// sizes and SHA-256, which every part and the whole are checked against.

// pluginSources are where the plugin's files are, tried in turn.
var pluginSources = []string{
	"https://raw.githubusercontent.com/wuyunyoujiduo-jpg/mindmap-models/main/embed/",
	"https://cdn.jsdelivr.net/gh/wuyunyoujiduo-jpg/mindmap-models@main/embed/",
	"https://fastly.jsdelivr.net/gh/wuyunyoujiduo-jpg/mindmap-models@main/embed/",
}

// pluginManifest describes the plugin's file and its parts.
type pluginManifest struct {
	Name    string `json:"name"`
	Version int    `json:"version"`
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
	Parts   []struct {
		File   string `json:"file"`
		Size   int64  `json:"size"`
		SHA256 string `json:"sha256"`
	} `json:"parts"`
}

// pluginDir is the app's folder of plugins.
func pluginDir() string {
	p := configPath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), "plugins")
}

// pluginPath is where the model plugin goes.
func pluginPath() string {
	if d := pluginDir(); d != "" {
		return filepath.Join(d, embed.FileName)
	}
	return ""
}

// installedManifest is the manifest of the plugin installed, nil for none.
func installedManifest() *pluginManifest {
	data, err := os.ReadFile(pluginPath() + ".json")
	if err != nil {
		return nil
	}
	var m pluginManifest
	if json.Unmarshal(data, &m) != nil {
		return nil
	}
	return &m
}

// pluginGetter fetches a URL's body; tests replace it.
type pluginGetter func(ctx context.Context, url string) ([]byte, error)

func httpGet(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s 返回 %d", req.URL.Host, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

// fetchFrom gets a file of the plugin from the first source that serves
// it whole, as its SHA-256 says when one is given.
func fetchFrom(ctx context.Context, get pluginGetter, file, sum string) ([]byte, error) {
	var errs []string
	for _, src := range pluginSources {
		data, err := get(ctx, src+file)
		if err == nil && sum != "" && sha(data) != sum {
			err = errors.New("文件校验不符")
		}
		if err == nil {
			return data, nil
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		errs = append(errs, err.Error())
	}
	return nil, fmt.Errorf("所有下载地址都失败了：%s", strings.Join(errs, "；"))
}

func sha(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// downloadPlugin downloads the model in the background, telling how far it
// got, and installs it.
func (a *app) downloadPlugin() {
	if a.pluginBusy {
		return
	}
	a.pluginBusy, a.pluginErr, a.pluginDone = true, "", 0
	a.pluginSince, a.pluginResult = a.now(), ""
	ctx, cancel := context.WithCancel(context.Background())
	a.pluginCancel = cancel
	get, post := a.pluginGet, a.post
	progress := func(done int64) { post(func() { a.pluginDone = done }) }
	dst := pluginPath()
	a.async(func() (any, error) {
		defer cancel()
		data, err := fetchFrom(ctx, get, "manifest.json", "")
		if err != nil {
			return nil, err
		}
		var m pluginManifest
		if err := json.Unmarshal(data, &m); err != nil || len(m.Parts) == 0 {
			return nil, errors.New("插件清单无法读取")
		}
		post(func() { a.pluginSize = m.Size })
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, err
		}
		tmp, err := os.CreateTemp(filepath.Dir(dst), ".plugin-*.tmp")
		if err != nil {
			return nil, err
		}
		defer os.Remove(tmp.Name())
		h := sha256.New()
		var done int64
		for _, p := range m.Parts {
			part, err := fetchFrom(ctx, get, p.File, p.SHA256)
			if err != nil {
				tmp.Close()
				return nil, err
			}
			tmp.Write(part)
			h.Write(part)
			done += int64(len(part))
			progress(done)
		}
		if err := tmp.Close(); err != nil {
			return nil, err
		}
		if hex.EncodeToString(h.Sum(nil)) != m.SHA256 {
			return nil, errors.New("下载的文件校验不符，请重试")
		}
		if _, err := embed.Load(tmp.Name()); err != nil {
			return nil, fmt.Errorf("下载的模型无法读取：%w", err)
		}
		if err := os.Rename(tmp.Name(), dst); err != nil {
			return nil, err
		}
		meta, _ := json.Marshal(m)
		_ = os.WriteFile(dst+".json", meta, 0o644)
		return m, nil
	}, func(_ any, err error) {
		a.pluginBusy, a.pluginCancel = false, nil
		if err != nil {
			if errors.Is(err, context.Canceled) {
				err = errors.New("已取消")
			}
			a.pluginErr = err.Error()
			return
		}
		reloadLocalModel()
		a.collect.plugin = pluginHere{}
		a.embedErr, a.qvecs = "", map[string][]float32{}
		a.pluginResult = "语义检索插件已装好" // the card of its download turns into this
		a.embedLibrary()
	})
}

// removePlugin removes the model, and its clips' vectors with it.
func (a *app) removePlugin() {
	_ = os.Remove(pluginPath())
	_ = os.Remove(pluginPath() + ".json")
	reloadLocalModel()
	a.collect.plugin = pluginHere{}
	a.qvecs = map[string][]float32{}
}

// pluginInstalled tells whether the model plugin is there.
func pluginInstalled() bool {
	_, err := os.Stat(pluginPath())
	return err == nil
}

// pluginHere is the plugin as it was last looked at: whether it is
// installed, and its manifest.
type pluginHere struct {
	looked    bool
	at        time.Time
	installed bool
	manifest  *pluginManifest
}

// pluginLook is how long what was seen of the plugin's files is taken as
// they are: put there or removed by the app, they are looked at at once.
const pluginLook = 3 * time.Second

// pluginState tells whether the plugin is installed, and its manifest,
// as of a look at its files not long ago: the settings' page asked for
// both at every frame, a file looked for and another read and parsed.
func (a *app) pluginState() (installed bool, m *pluginManifest) {
	p := &a.collect.plugin
	if now := a.now(); !p.looked || now.Sub(p.at) >= pluginLook || now.Before(p.at) {
		*p = pluginHere{looked: true, at: now, installed: pluginInstalled()}
		if p.installed {
			p.manifest = installedManifest()
		}
	}
	return p.installed, p.manifest
}

// pluginSettings is the plugin's part of the library's settings.
func (a *app) pluginSettings() {
	installed, manifest := a.pluginState()
	ui.Column().Style(s.Gap(6)).Children(func() {
		// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		switch {
		case a.pluginBusy:
			a.pluginProgress()
		case installed:
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				label := "✓ 语义检索插件已安装"
				if m := manifest; m != nil {
					label += fmt.Sprintf("（版本 %d）", m.Version)
				}
				ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.Success), s.Grow(1))
				if busyClicked(busyKey("检查更新", "看看有没有更新的插件", a.pluginChecking, true, false), a.pluginChecking, true) {
					a.checkPluginUpdate()
				}
				button("删除").Style(s.FontSize(12)).Tooltip("删除后收集只按关键词搜索，可以随时再下载").OnClick(func() {
					a.removePlugin()
				})
			})
		case a.localModel() != nil:
			ui.Text("✓ 正在使用应用自带的模型").Style(s.FontSize(12), s.TextColor(s.Palette.Success))
		default:
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text("语义检索插件：离线、免费、不上传内容，按意思搜资料并推荐相关资料。约 23MB，下载一次即可。").
					Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
				inkButton("下载插件", true).OnClick(func() {
					a.downloadPlugin()
				})
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.pluginErr != "" {
			ui.Text("下载失败："+a.pluginErr).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.pluginNote != "" {
			ui.Text(a.pluginNote).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
	})
}

// pluginProgress shows how far the download got, with a way to stop it.
func (a *app) pluginProgress() {
	ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Spinner()
		label := "正在下载语义检索插件…"
		if a.pluginSize > 0 {
			label = fmt.Sprintf("正在下载语义检索插件… %.1f / %.1f MB", float64(a.pluginDone)/1e6, float64(a.pluginSize)/1e6)
			progressBar(float32(a.pluginDone)/float32(a.pluginSize), 120)
		}
		ui.Text(label).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Grow(1))
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.pluginCancel != nil && ui.Link("取消", "").Style(s.FontSize(12)).Clicked() {
			a.pluginCancel()
		}
	})
}

// checkPluginUpdate downloads the plugin again when a newer one is out.
func (a *app) checkPluginUpdate() {
	have := installedManifest()
	get := a.pluginGet
	a.pluginNote, a.pluginChecking = "", true
	a.async(func() (any, error) {
		data, err := fetchFrom(context.Background(), get, "manifest.json", "")
		if err != nil {
			return nil, err
		}
		var m pluginManifest
		return &m, json.Unmarshal(data, &m)
	}, func(v any, err error) {
		a.pluginChecking = false
		m, _ := v.(*pluginManifest)
		switch {
		case err != nil:
			a.pluginNote = "检查失败：" + err.Error()
		case have != nil && m.SHA256 == have.SHA256:
			a.pluginNote = "已是最新版本"
		default:
			a.pluginNote = ""
			a.downloadPlugin()
		}
	})
}

// pluginBanner offers the plugin in the library once, until downloaded or
// declined.
func (a *app) pluginBanner() {
	if a.cfg.PluginDeclined || a.cfg.NoEmbed || a.cfg.EmbedURL != "" || (a.localModel() != nil && !a.pluginBusy) || a.noLocalModel {
		return
	}

	// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Key("plugin-banner").Style(s.Padding(8, 12), s.Gap(10), s.Align(s.Center), s.Background(s.Palette.Accent.Alpha(0.08))).Children(func() {
		if a.pluginBusy {
			a.pluginProgress()
			return
		}
		ui.Text("✦ 下载语义检索插件（约 23MB，离线免费），就能按意思搜资料，比如搜「数据库变慢」找到「SQL 优化」。").
			Style(s.FontSize(12), s.Grow(1))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.pluginErr != "" {
			ui.Text("下载失败，可以重试").Style(s.FontSize(12), s.TextColor(s.Palette.Danger)).Tooltip(a.pluginErr)
		}
		inkButton("下载", true).OnClick(func() {
			a.downloadPlugin()
		})
		// TODO(mygo 1.0): this handler changes a.cfg.PluginDeclined, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		button("不用了").Tooltip("以后可以在设置 → 资料整理里下载").OnClick(func() {
			a.cfg.PluginDeclined = true
			a.cfg.save()
		})
	})
}
