package main

import (
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mac-wifi-disk/internal/collect"
)

// Worst-case data: the longest and oddest values real machines produce.
// Set MAC_WIFI_DISK_SHOTS=<dir> to also write each render as a PNG.

func worstWiFi() collect.WiFi {
	return collect.WiFi{
		Interface: "en1", Connected: true,
		SSID:     "Wiśniewska-Kowalczyk Home 5GHz", // 32 bytes, the 802.11 limit
		BSSID:    "a4:2b:b0:12:34:56",
		Security: "WPA2/WPA3 Enterprise", PHYMode: "802.11be",
		Channel: 233, Band: "6 GHz", ChannelWidth: "320 MHz",
		RSSI: -94, Noise: 0, TxRate: 5764, MCS: 13,
	}
}

func shoot(t *testing.T, tt *ui.Tester, name string) {
	dir := os.Getenv("MAC_WIFI_DISK_SHOTS")
	if dir == "" {
		return
	}
	os.MkdirAll(dir, 0o755)
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	png.Encode(f, tt.Image())
}

// insideWindow fails when a text's box runs past the window's right edge.
func insideWindow(t *testing.T, tt *ui.Tester, width float32, texts ...string) {
	t.Helper()
	for _, s := range texts {
		box, ok := tt.Find(s)
		if !ok {
			t.Errorf("%q not shown", s)
			continue
		}
		if box.X < 0 || box.X+box.W > width+0.5 {
			t.Errorf("%q overflows: x %.0f..%.0f in a %.0f window", s, box.X, box.X+box.W, width)
		}
	}
}

func TestWorstCase(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []float32{400, 520, 1100} {
			name := fmt.Sprintf("%v-%s", width, map[bool]string{false: "light", true: "dark"}[dark])
			t.Run(name, func(t *testing.T) {
				a := testApp(t)
				a.setWiFi(worstWiFi(), nil, time.Now())
				a.wifi.pings = []pingResult{
					{Name: "Router", Err: errors.New("timeout")},
					{Name: "1.1.1.1", Err: errors.New("timeout")},
				}
				tt := ui.NewTesterWith(a.view, int(width), 900, ui.TesterOptions{Dark: dark})
				tt.SetScale(2)
				tt.Frame()
				shoot(t, tt, "wifi-"+name)
				insideWindow(t, tt, width, "Wiśniewska-Kowalczyk Home 5GHz", "en1 · WPA2/WPA3 Enterprise",
					"233 · 6 GHz · 320 MHz", "5764 Mbps", "—", "no reply", "Poor")
				if tt.HasText("Noise") {
					t.Error("Noise shown although it's unknown")
				}
				if m, _ := tt.AccessByRole(ui.RoleMeter, "Signal strength"); m.Now <= m.Min {
					t.Errorf("signal meter empty at -94 dBm: %+v", m)
				}
			})
		}
	}
}
