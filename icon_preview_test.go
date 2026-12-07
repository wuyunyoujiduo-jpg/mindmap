package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The map's icon at the sizes it shows, for the snapshots.
func TestIconPreview(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Gap(16), s.Background(s.Hex("#F5F5F5"))).Children(func() {
			for _, size := range []float32{14, 16, 20, 32, 64} {
				ui.Row().Style(s.Gap(14), s.Align(s.Center)).Children(func() {
					glyph(iconFolder, size, s.Palette.TextMuted)
					glyph(iconMap, size, s.Palette.TextMuted)
					glyph(iconText, size, s.Palette.TextMuted)
					glyph(iconMap, size, s.Hex("#E8833A"))
					ui.Text("使用指南").Style(s.FontSize(13))
				})
			}
		})
	}, 360, 300)
	tt.Frame()
	snapshot(t, tt, "icon-map")
}
