package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mac-wifi-disk/internal/collect"
)

// testApp returns an app whose background updates queue up until the test
// runs them with drain, on the test goroutine, as the main thread would.
func testApp(t *testing.T) (*app, func(*ui.Tester, int)) {
	t.Helper()
	queue := make(chan func(), 64)
	a := newApp("/Users/ada", func(fn func()) { queue <- fn })
	drain := func(tt *ui.Tester, n int) {
		t.Helper()
		for range n {
			select {
			case fn := <-queue:
				fn()
			case <-time.After(2 * time.Second):
				t.Fatal("timed out waiting for a background update")
			}
		}
		tt.Frame()
	}
	return a, drain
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
	a, _ := testApp(t)
	tt := ui.NewTester(a.view, 560, 660)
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
		hiddenByMacOS, "Fair", "en1 · 802.11ac · WPA2 Personal",
		"RSSI -73 dBm · Noise -101 dBm · SNR 28 dB",
		"36 · 5 GHz · 20 MHz", "78 Mbps (MCS 1)", "192.168.18.146", "192.168.18.1",
		"4.5 ms", "no reply", "Updated 09:30:00 · refreshes every 5 s",
	} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if m, ok := tt.AccessByRole(ui.RoleMeter, "Signal strength"); !ok || m.Now != -73 {
		t.Errorf("signal meter %+v, found %v", m, ok)
	}
}

func TestWiFiScreenVisibleName(t *testing.T) {
	a, _ := testApp(t)
	w := redactedWiFi()
	w.SSID, w.SSIDHidden, w.BSSID, w.BSSIDHidden = "Home 5G", false, "a4:2b:b0:12:34:56", false
	a.setWiFi(w, nil, time.Now())
	tt := ui.NewTester(a.view, 560, 660)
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
		{"error", collect.WiFi{}, errors.New("no Wi-Fi hardware port found"), "no Wi-Fi hardware port found"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := testApp(t)
			a.setWiFi(tc.w, tc.err, time.Now())
			tt := ui.NewTester(a.view, 560, 660)
			if !tt.HasText(tc.want) {
				t.Errorf("want %q in %q", tc.want, tt.Texts())
			}
		})
	}
}

func openDisk(t *testing.T, a *app) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.view, 560, 900)
	if err := tt.Click("Disk"); err != nil {
		t.Fatal(err)
	}
	if a.tab != 1 {
		t.Fatalf("tab %d after clicking Disk", a.tab)
	}
	return tt
}

func TestDiskScreenVolumes(t *testing.T) {
	a, _ := testApp(t)
	a.setVolumes([]collect.Volume{
		{Name: "Startup disk", Mount: "/System/Volumes/Data", Total: 245_000_000_000, Free: 9_300_000_000},
		{Name: "Backup Drive", Mount: "/Volumes/Backup Drive", Total: 1_000_000_000_000, Free: 578_000_000_000},
	}, nil)
	tt := openDisk(t, a)
	for _, want := range []string{
		"Startup disk", "/System/Volumes/Data", "9.3 GB free", "235.7 GB used of 245.0 GB (96%)",
		"Backup Drive", "578.0 GB free", "422.0 GB used of 1.0 TB (42%)",
	} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	m, ok := tt.AccessByRole(ui.RoleMeter, "Startup disk usage")
	if !ok || m.Max != 245_000_000_000 || m.Now != 235_700_000_000 {
		t.Errorf("usage meter %+v, found %v", m, ok)
	}
}

func TestDiskScreenScan(t *testing.T) {
	a, drain := testApp(t)
	a.setVolumes(nil, nil)
	a.scanFn = func(ctx context.Context, progress func(collect.ScanProgress)) ([]collect.DirSize, error) {
		progress(collect.ScanProgress{Done: 1, Total: 4, Current: "Library", Files: 12345, Bytes: 4_200_000_000})
		return []collect.DirSize{
			{Path: "/Users/ada/Library", Bytes: 80_000_000_000},
			{Path: "/Users/ada/Library/Caches", Bytes: 20_000_000_000},
			{Path: "/Users/ada/Movies", Bytes: 5_500_000_000},
		}, nil
	}
	tt := openDisk(t, a)
	if !tt.HasText("No volumes found.") {
		t.Errorf("texts %q", tt.Texts())
	}
	if err := tt.Click("Scan"); err != nil {
		t.Fatal(err)
	}
	if !a.disk.scan.running || !tt.HasText("Cancel") {
		t.Fatalf("not running after Scan: %q", tt.Texts())
	}

	drain(tt, 1) // progress
	for _, want := range []string{"Scanning ~/Library…", "1 of 4 top-level items · 12,345 files · 4.2 GB"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if p, ok := tt.AccessByRole(ui.RoleProgress, "Scan progress"); !ok || p.Now != 0.25 {
		t.Errorf("progress %+v, found %v", p, ok)
	}

	drain(tt, 1) // results
	for _, want := range []string{"~/Library", "~/Library/Caches", "~/Movies", "80.0 GB", "20.0 GB", "5.5 GB"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %q", want, tt.Texts())
		}
	}
	if tt.HasText("Cancel") || !tt.HasText("Scan") {
		t.Errorf("buttons after the scan: %q", tt.Texts())
	}
}

func TestDiskScreenScanCancel(t *testing.T) {
	a, drain := testApp(t)
	a.setVolumes(nil, nil)
	started := make(chan struct{})
	a.scanFn = func(ctx context.Context, progress func(collect.ScanProgress)) ([]collect.DirSize, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	tt := openDisk(t, a)
	if err := tt.Click("Scan"); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	drain(tt, 1)
	if a.disk.scan.running || !tt.HasText("Scan cancelled.") || !tt.HasText("Scan") {
		t.Errorf("after cancel: running %v, texts %q", a.disk.scan.running, tt.Texts())
	}
}

func TestFormatting(t *testing.T) {
	for n, want := range map[uint64]string{0: "0 B", 999: "999 B", 1000: "1.0 kB", 1_500_000: "1.5 MB", 245_000_000_000: "245.0 GB", 2_000_000_000_000: "2.0 TB"} {
		if got := formatBytes(n); got != want {
			t.Errorf("formatBytes(%d) = %q, want %q", n, got, want)
		}
	}
	if got := formatCount(1234567); got != "1,234,567" {
		t.Errorf("formatCount = %q", got)
	}
	a := &app{home: "/Users/ada"}
	if a.shortPath("/Users/ada/Library") != "~/Library" || a.shortPath("/Users/adam") != "/Users/adam" {
		t.Error("shortPath")
	}
}
