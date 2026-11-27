package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"strings"

	"github.com/egoist/mygo"
)

// menuBar is the status item in the macOS menu bar: signal bars plus the
// RSSI, and a menu with the details. All of it runs on the main thread.
type menuBar struct {
	tray *mygo.Tray
	lit  int
	show func()
}

func newMenuBar(show func()) *menuBar {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "signal",
		Icon:           barsIcon(0),
		IconIsTemplate: true,
		ToolTip:        "Wi-Fi signal",
	})
	if err != nil {
		log.Println("menu bar:", err)
		return nil
	}
	return &menuBar{tray: tray, lit: -1, show: show}
}

func (m *menuBar) update(s wifiState) {
	if m == nil {
		return
	}
	lit := 0
	title := ""
	if s.loaded && s.err == nil && s.info.Connected {
		lit = barsLit(s.info.RSSI)
		if s.info.RSSI != 0 {
			title = trayTitle(s.info.RSSI)
		}
	}
	if lit != m.lit {
		m.tray.SetIcon(barsIcon(lit), true)
		m.lit = lit
	}
	m.tray.SetTitle(title)
	if debug {
		log.Printf("menu bar: title=%q bars=%d items=%d", title, lit, len(summaryLines(s))+1)
	}
	m.tray.SetToolTip(networkTitle(s))
	m.tray.SetMenu(m.menu(s))
}

// trayTitle pads the RSSI with figure spaces, as wide as a digit, so the
// item keeps its width as the value changes between -9 and -100.
func trayTitle(rssi int) string {
	return strings.ReplaceAll(fmt.Sprintf("%4d", rssi), " ", " ") + " dBm"
}

func (m *menuBar) menu(s wifiState) *mygo.Menu {
	items := []*mygo.MenuItem{{Label: networkTitle(s), Disabled: true}}
	for _, l := range summaryLines(s) {
		items = append(items, &mygo.MenuItem{Label: l[0] + ": " + l[1], Disabled: true})
	}
	text := summaryText(s)
	items = append(items,
		mygo.Separator(),
		&mygo.MenuItem{Label: "Show Window", Click: func(*mygo.MenuItem, *mygo.Window) { m.show() }},
		&mygo.MenuItem{Label: "Copy Details", Disabled: len(summaryLines(s)) == 0,
			Click: func(*mygo.MenuItem, *mygo.Window) { mygo.Clipboard.WriteText(text) }},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleQuit},
	)
	return mygo.NewMenu(items)
}

var barsIcons = map[int][]byte{}

// barsIcon draws four rising bars as a template image (black on
// transparent, which macOS tints for the menu bar): lit bars solid, the
// others faint. 18x18 points, drawn at 2x.
func barsIcon(lit int) []byte {
	if b, ok := barsIcons[lit]; ok {
		return b
	}
	const size, scale = 18, 2
	img := image.NewNRGBA(image.Rect(0, 0, size*scale, size*scale))
	barW, gap, bottom := 3*scale, 1*scale, 15*scale
	x0 := (size*scale - (4*barW + 3*gap)) / 2
	for i := 0; i < 4; i++ {
		h := (3 + 3*i) * scale
		alpha := uint8(70)
		if i < lit {
			alpha = 255
		}
		x := x0 + i*(barW+gap)
		for y := bottom - h; y < bottom; y++ {
			for xx := x; xx < x+barW; xx++ {
				img.SetNRGBA(xx, y, color.NRGBA{A: alpha})
			}
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	barsIcons[lit] = buf.Bytes()
	return buf.Bytes()
}
