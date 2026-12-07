package main

import (
	"bytes"
	"embed"
	"image/png"
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The app's icon, chosen in the settings: the desk (the default and the
// one in the app bundle: a white note on the app's violet-blue, three
// lines each led by a dot of a map's color, the last ticked, the AI's
// spark); the vivid note on a bright color, coral, blue or teal; 收集's
// cards with the AI's spark; or knowledge in orbit around the spark. The
// choice shows in the Dock (macOS) or the taskbar (Windows) while the app
// runs.

//go:embed appicons/*.png
var appIconFiles embed.FS

type appIcon struct{ key, name, file, tray string }

var appIcons = []appIcon{
	{"", "工作台", "appicons/desk.png", "appicons/tray-vivid.png"},
	{"vivid-coral", "珊瑚", "appicons/vivid.png", "appicons/tray-vivid.png"},
	{"vivid-blue", "深蓝", "appicons/vivid-blue.png", "appicons/tray-vivid.png"},
	{"vivid-teal", "青绿", "appicons/vivid-teal.png", "appicons/tray-vivid.png"},
	{"cards", "知识卡片", "appicons/cards.png", "appicons/tray-cards.png"},
	{"orbit", "知识星图", "appicons/orbit.png", "appicons/tray-orbit.png"},
}

// trayIcon is the menu bar's icon of the key: black on clear, which macOS
// tints.
func trayIcon(key string) []byte {
	ic := appIcons[0]
	for _, i := range appIcons {
		if i.key == key {
			ic = i
		}
	}
	data, _ := appIconFiles.ReadFile(ic.tray)
	return data
}

// appIconPNG is the icon of the key, the default for one unknown.
func appIconPNG(key string) []byte {
	for _, ic := range appIcons {
		if ic.key == key {
			data, _ := appIconFiles.ReadFile(ic.file)
			return data
		}
	}
	data, _ := appIconFiles.ReadFile(appIcons[0].file)
	return data
}

// setIcon makes the icon of the key the app's, and remembers it.
func (a *app) setIcon(key string) {
	if a.cfg.Icon == key {
		return
	}
	a.cfg.Icon = key
	a.cfg.save()
	a.plat.SetAppIcon(appIconPNG(key), trayIcon(key))
}

// iconBitmap is an icon's picture for the settings, decoded once.
func (a *app) iconBitmap(key string) *ui.Bitmap {
	if b, ok := a.iconBitmaps[key]; ok {
		return b
	}
	img, err := png.Decode(bytes.NewReader(appIconPNG(key)))
	if err != nil {
		return nil
	}
	if a.iconBitmaps == nil {
		a.iconBitmaps = map[string]*ui.Bitmap{}
	}
	a.iconBitmaps[key] = ui.NewBitmap(img)
	return a.iconBitmaps[key]
}

// iconSettings lets the app's icon be chosen.
func (a *app) iconSettings() {
	field("应用图标", func() {
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Wrap(true), s.GapY(8)).Children(func() {
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for _, ic := range appIcons {
					on := a.cfg.Icon == ic.key
					box := ui.Column().Key("icon:"+ic.name).Style(s.Padding(8, 10), s.Gap(6), s.Radius(12), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label("图标 " + ic.name)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					switch {
					case on:
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						box.Style(s.Background(s.Palette.Accent.Alpha(0.1))).Style(s.BorderWidth(2), s.BorderColor(s.Palette.Accent))
					case box.Hovered():
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						box.Style(s.Background(s.Palette.Text.Alpha(0.05))).Style(s.BorderWidth(2), s.BorderColor(s.RGBA(0, 0, 0, 0)))
					default:
						// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
						box.Style(s.BorderWidth(2), s.BorderColor(s.RGBA(0, 0, 0, 0)))
					}
					box.OnClick(func() {
						key := ic.key
						a.later(func() { a.setIcon(key) })
					})
					box.Children(func() {
						if b := a.iconBitmap(ic.key); b != nil {
							ui.Image(b).Style(s.Width(64), s.Height(64)).PassThrough(true)
						}
						col := s.Palette.TextMuted
						if on {
							col = s.Palette.Accent
						}
						ui.Text(ic.name).Style(s.FontSize(textSmall), s.TextColor(col)).PassThrough(true)
					})
				}
			})
			ui.Text("换上的图标在程序坞（Windows 是任务栏）和菜单栏里显示；访达和启动台里仍是默认的「工作台」。").
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// groundSettings lets the color of the window's ground be chosen, and
// with it the shade of the trays.
func (a *app) groundSettings() {
	c := ui.Current()
	t := c.Theme()
	rowsField("外观", "", func() {
		// Light, dark, or as the system is; said where it is looked for.
		looks := []string{"", "light", "dark"}
		at := max(slices.Index(looks, a.cfg.Appearance), 0)
		pick := func() {
			if i := segmented("appearance", "深浅", []string{"跟随系统", "浅色", "深色"}, at); i != at {
				a.cfg.Appearance = looks[i]
				a.cfg.save()
				a.plat.SetAppearance(looks[i])
			}
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if narrowLayout { // its name over it, the three across the screen
			ui.Column().Style(s.Padding(12, 0), s.Gap(10), s.Width(s.Fill)).Children(func() {
				ui.Text("深浅").Style(s.FontSize(textBody))
				ui.Row().Style(s.Width(s.Fill)).Children(pick)
			})
		} else {
			setRow("深浅", "跟随系统时，随系统的外观一起变", func() {
				ui.Row().Style(s.Width(260), s.NoShrink(true)).Children(pick)
			})
		}
		if onPhone { // a phone's page is white, whatever the ground
			return
		}
		setLine()
		setRow("底色", "页面的底色，卡片始终是白的；只在浅色外观下生效", func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, g := range grounds {
				on := a.cfg.Ground == g.key
				box := ui.Row().Key("ground:"+g.key).Style(s.Height(30), s.Padding(0, 12, 0, 8), s.Gap(7), s.Radius(radiusPill), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label("底色 " + g.name)
				key(box, t)
				if on {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					box.Style(s.Background(s.Palette.Accent.Alpha(0.14)))
				}
				// TODO(mygo 1.0): this handler changes a.cfg.Ground, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				box.OnClick(func() {
					a.cfg.Ground = g.key
					a.cfg.save()
				})
				box.Children(func() {
					// TODO(mygo 1.0): .Background(s.Hex(g.ground)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Border(s.Palette.Text.Alpha(0.16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(14), s.Height(14)).Style(s.Radius(7), s.Background(s.Hex(g.ground)), s.BorderWidth(1), s.BorderColor(s.Palette.Text.Alpha(0.16))).PassThrough(true)
					txt := ui.Text(g.name).Style(s.FontSize(textSmall)).PassThrough(true)
					if on {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .FontWeight is an attribute now: put s.FontWeight(…) in the element's Style, given a signal or a function of the state
						txt.Style(s.FontWeight(700)).Style(s.TextColor(t.Accent.MixOklab(t.Text, 0.3)))
					}
				})
			}
		})
	})
}

// updateSettings shows the version, and checks for a newer one.
func (a *app) updateSettings() {
	if a.apkUpdates() { // an Android app's: by the system's installer (apkupdate.go)
		a.apkSettings()
		return
	}
	if onPhone { // no updater on a phone: the newest package, installed over this one
		rowsField("版本", "下载后打开安装包即可更新，导图和收集都还在。", func() {
			setRow(appName+" "+version, "", func() {
				button("下载最新版…").OnClick(func() {
					a.plat.OpenURL(apkURL)
				})
			})
		})
		return
	}
	rowsField("版本", "", func() {
		setRow(appName+" "+version, "", func() {
			button("检查更新…").OnClick(func() {
				a.plat.CheckUpdates()
			})
		})
		setLine()
		auto := a.plat.AutoUpdates()
		switchRow(&auto, "自动检查更新", "每天检查一次；有新版本时显示更新说明，点「安装更新」后自动下载并重启", func() {
			a.plat.SetAutoUpdates(auto)
		})
	})
}
