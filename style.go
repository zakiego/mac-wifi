package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// The look: grouped rows on raised surfaces over a soft page, as macOS
// System Settings does. Light mode lifts surfaces with a soft shadow; dark
// mode, where shadows don't read, edges them with a hairline instead.

const contentWidth = 640

func pageBg(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return ui.Hex("#141416")
	}
	return ui.Hex("#f4f4f6")
}

func surfaceBg(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return ui.Hex("#1f1f23")
	}
	return ui.Hex("#ffffff")
}

func hairline(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return ui.RGBA(255, 255, 255, 0.08)
	}
	return ui.RGBA(0, 0, 0, 0.07)
}

// pageMuted is secondary text on the page tint; the theme's TextMuted is
// only 4.4:1 on #f4f4f6, so light mode takes a step darker (4.8:1).
func pageMuted(c *ui.Context) ui.Color {
	if c.Theme().Dark {
		return c.Theme().TextMuted
	}
	return ui.Hex("#6b6b74")
}

// surface is a raised group. Elevation is declared once per theme: a
// shadow in light mode (over a transparent border, so forced colors still
// draw an edge), a hairline in dark mode.
func surface(c *ui.Context) ui.Element {
	e := ui.Column(c).Radius(14).Background(surfaceBg(c)).Clip()
	if c.Theme().Dark {
		return e.Border(1, hairline(c))
	}
	return e.Border(1, ui.Transparent).
		Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.05)).
		Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, 0.06))
}

// group is a titled section: a small heading above a surface.
func group(c *ui.Context, title string, body func()) {
	ui.Column(c.Key(title)).Gap(8).Children(func() {
		ui.Row(c).Padding(0, 0, 0, 14).Gap(8).AlignItems(ui.Center).MinHeight(28).Children(func() {
			ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(pageMuted(c)).
				Grow(1).Role(ui.RoleHeading).Level(2)
		})
		surface(c).Gap(1).Dividers(1, hairline(c)).Children(body)
	})
}

// row is one label and value line in a group.
func row(c *ui.Context, label, value string) {
	ui.Row(c.Key(label)).Padding(11, 14).Gap(16).AlignItems(ui.Baseline).Children(func() {
		ui.Text(c, label).NoWrap()
		ui.Text(c, value).Grow(1).TextAlign(ui.End).TextColor(c.Theme().TextMuted).FontFeatures("tnum")
	})
}

func qualityColor(t *ui.Theme, rssi int) ui.Color {
	switch {
	case rssi >= -67:
		return t.Success
	case rssi >= -75:
		return t.Warning
	default:
		return t.Danger
	}
}

func barsLit(rssi int) int {
	switch {
	case rssi == 0:
		return 0
	case rssi >= -55:
		return 4
	case rssi >= -67:
		return 3
	case rssi >= -75:
		return 2
	default:
		return 1
	}
}

// signalBars draws four rising bars, lit by RSSI, in a tinted tile.
func signalBars(c *ui.Context, rssi int, on ui.Color) {
	lit := barsLit(rssi)
	off := c.Theme().Border
	tint := on.Alpha(0.14)
	if lit == 0 {
		tint = hairline(c)
	}
	ui.Box(c).Size(44, 44).Radius(10).Background(tint).Center().Children(func() {
		ui.Box(c).Size(22, 22).Label(fmt.Sprintf("%d of 4 signal bars", lit)).Draw(func(p *ui.Painter, r ui.Rect) {
			gap := r.W * 0.12
			w := (r.W - 3*gap) / 4
			for i := 0; i < 4; i++ {
				h := r.H * float32(i+1) / 4
				col := off
				if i < lit {
					col = on
				}
				x := r.X + float32(i)*(w+gap)
				p.FillPath((&ui.Path{}).MoveTo(x, r.Y+r.H).LineTo(x, r.Y+r.H-h).
					LineTo(x+w, r.Y+r.H-h).LineTo(x+w, r.Y+r.H).Close(), col)
			}
		})
	})
}

// status is a colored dot plus text, never a pill. The dot carries the
// color; the label stays in the text color, which passes contrast.
func status(c *ui.Context, label string, col ui.Color) ui.Element {
	return ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(8, 8).Radius(4).Background(col)
		ui.Text(c, label).FontWeight(600)
	})
}

// loading is the spinner line shown while data is read.
func loading(c *ui.Context, label string) {
	ui.Row(c).Padding(14).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Spinner(c).Label("Loading")
		ui.Text(c, label).TextColor(c.Theme().TextMuted)
	})
}
