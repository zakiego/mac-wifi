package main

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mac-wifi-disk/internal/collect"
)

// testApp returns an app whose background updates queue up, as Window.Update
// would hand them to the main thread.
func testApp(t *testing.T) *app {
	t.Helper()
	queue := make(chan func(), 64)
	return newApp(func(fn func()) { queue <- fn })
}

func redactedWiFi() collect.WiFi {
	return collect.WiFi{
		Interface: "en1", Connected: true, SSIDHidden: true, BSSIDHidden: true,
		Security: "WPA2 Personal", PHYMode: "802.11ac",
		Channel: 36, Band: "5 GHz", ChannelWidth: "20 MHz",
		RSSI: -73, Noise: -101, TxRate: 78, MCS: 1,
		IP: "192.168.18.146", Router: "192.168.18.1",
	}
}

func TestWiFiScreenRedacted(t *testing.T) {
	a := testApp(t)
	tt := ui.NewTester(a.view, 520, 760)
	if !tt.HasText("Reading Wi-Fi…") {
		t.Errorf("loading state: %q", tt.Texts())
	}

	a.setWiFi(redactedWiFi(), nil, time.Date(2026, 11, 28, 9, 30, 0, 0, time.Local))
	a.wifi.pings = []pingResult{
		{Name: "Router", Host: "192.168.18.1", RTT: 4550 * time.Microsecond},
		{Name: "1.1.1.1", Host: "1.1.1.1", Err: errors.New("timeout")},
	}
	tt.Frame()
	for _, want := range []string{
		"Hidden network", hiddenByMacOS, "Fair", "en1 · WPA2 Personal",
		"-73 dBm", "-101 dBm", "28 dB",
		"36 · 5 GHz · 20 MHz", "78 Mbps", "192.168.18.146", "192.168.18.1",
		"4.5 ms", "no reply", "Updated 09:30:00",
	} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if m, ok := tt.AccessByRole(ui.RoleMeter, "Signal strength"); !ok || m.Now != -73 {
		t.Errorf("signal meter %+v, found %v", m, ok)
	}
	if h, ok := tt.AccessByRole(ui.RoleHeading, "Hidden network"); !ok || h.Level != 1 {
		t.Errorf("network heading %+v, found %v", h, ok)
	}
	for _, g := range []string{"Signal", "Connection", "Latency"} {
		if h, ok := tt.AccessByRole(ui.RoleHeading, g); !ok || h.Level != 2 {
			t.Errorf("%s heading %+v, found %v", g, h, ok)
		}
	}
}

// The scroll view takes the keyboard focus, so Page Down scrolls the page
// without a mouse.
func TestKeyboardScrolls(t *testing.T) {
	a := testApp(t)
	a.setWiFi(redactedWiFi(), nil, time.Now())
	a.wifi.pings = []pingResult{{Name: "Router", RTT: time.Millisecond}}
	tt := ui.NewTester(a.view, 420, 360)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Wi-Fi details") {
		t.Fatal("Tab doesn't focus the scroll view")
	}
	before, _ := tt.Find("Latency")
	tt.Key(0, ui.KeyPageDown)
	tt.Advance(time.Second)
	after, _ := tt.Find("Latency")
	if after.Y >= before.Y {
		t.Errorf("Page Down didn't scroll: y %v -> %v", before.Y, after.Y)
	}
}

func TestWiFiScreenVisibleName(t *testing.T) {
	a := testApp(t)
	w := redactedWiFi()
	w.SSID, w.SSIDHidden, w.BSSID, w.BSSIDHidden = "Home 5G", false, "a4:2b:b0:12:34:56", false
	a.setWiFi(w, nil, time.Now())
	tt := ui.NewTester(a.view, 520, 760)
	if !tt.HasText("Home 5G") || !tt.HasText("a4:2b:b0:12:34:56") || tt.HasText(hiddenByMacOS) {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestWiFiScreenStates(t *testing.T) {
	for _, tc := range []struct {
		name string
		w    collect.WiFi
		err  error
		want string
	}{
		{"off", collect.WiFi{Interface: "en0", PowerOff: true}, nil, "Wi-Fi is off"},
		{"disconnected", collect.WiFi{Interface: "en0"}, nil, "Not connected"},
		{"error", collect.WiFi{}, errors.New("no Wi-Fi hardware port found"), "Couldn't read Wi-Fi"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp(t)
			a.setWiFi(tc.w, tc.err, time.Now())
			tt := ui.NewTester(a.view, 520, 760)
			if !tt.HasText(tc.want) {
				t.Errorf("want %q in %q", tc.want, tt.Texts())
			}
		})
	}
}

func TestFormatMillis(t *testing.T) {
	if got := formatMillis(4550 * time.Microsecond); got != "4.5 ms" {
		t.Errorf("got %q", got)
	}
	if got := formatMillis(27300 * time.Microsecond); got != "27 ms" {
		t.Errorf("got %q", got)
	}
}
