package collect

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sample(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseHardwarePorts(t *testing.T) {
	if got := ParseHardwarePorts(string(sample(t, "hardwareports.txt"))); got != "en1" {
		t.Errorf("got %q, want en1", got)
	}
	if got := ParseHardwarePorts("Hardware Port: Ethernet\nDevice: en0\n"); got != "" {
		t.Errorf("no Wi-Fi port: got %q", got)
	}
}

func TestParseAirportRedacted(t *testing.T) {
	w := WiFi{MCS: -1}
	if err := ParseAirport(sample(t, "airport_redacted.json"), "en1", &w); err != nil {
		t.Fatal(err)
	}
	want := WiFi{
		Interface: "en1", Connected: true,
		SSIDHidden: true, Security: "WPA2 Personal", PHYMode: "802.11ac", CountryCode: "ID",
		Channel: 36, Band: "5 GHz", ChannelWidth: "20 MHz",
		RSSI: -73, Noise: -101, TxRate: 78, MCS: 1,
	}
	if w != want {
		t.Errorf("got  %+v\nwant %+v", w, want)
	}
	if w.SNR() != 28 || w.SignalQuality() != "Fair" {
		t.Errorf("SNR %d quality %q", w.SNR(), w.SignalQuality())
	}
	// BSSID isn't in this output at all, so it's unknown rather than hidden.
	if w.BSSIDHidden {
		t.Error("BSSID marked hidden without a redacted value")
	}
}

func TestParseAirportVisible(t *testing.T) {
	w := WiFi{MCS: -1}
	if err := ParseAirport(sample(t, "airport_visible.json"), "", &w); err != nil {
		t.Fatal(err)
	}
	if w.Interface != "en0" || w.SSID != "CoffeeShop 6E" || w.SSIDHidden || w.BSSID != "a4:2b:b0:12:34:56" {
		t.Errorf("names: %+v", w)
	}
	if w.Channel != 37 || w.Band != "6 GHz" || w.ChannelWidth != "160 MHz" || w.TxRate != 1729 || w.MCS != 9 {
		t.Errorf("radio: %+v", w)
	}
	if w.Security != "WPA3 Personal" || w.SignalQuality() != "Excellent" {
		t.Errorf("security %q quality %q", w.Security, w.SignalQuality())
	}
}

func TestParseAirportOff(t *testing.T) {
	w := WiFi{}
	if err := ParseAirport(sample(t, "airport_off.json"), "en0", &w); err != nil {
		t.Fatal(err)
	}
	if w.Connected || !w.PowerOff {
		t.Errorf("got %+v", w)
	}
}

func TestParseAirportBadJSON(t *testing.T) {
	if err := ParseAirport([]byte("not json"), "en0", &WiFi{}); err == nil {
		t.Error("want an error")
	}
}

func TestParseChannel(t *testing.T) {
	for _, tc := range []struct {
		in           string
		ch           int
		band, widthS string
	}{
		{"36 (5GHz, 20MHz)", 36, "5 GHz", "20 MHz"},
		{"6 (2GHz, 40MHz)", 6, "2.4 GHz", "40 MHz"},
		{"149 (5GHz, 80MHz)", 149, "5 GHz", "80 MHz"},
		{"11", 11, "2.4 GHz", ""},
		{"", 0, "", ""},
	} {
		ch, band, width := parseChannel(tc.in)
		if ch != tc.ch || band != tc.band || width != tc.widthS {
			t.Errorf("%q: got %d %q %q", tc.in, ch, band, width)
		}
	}
}

func TestParseIPConfigSummary(t *testing.T) {
	s := ParseIPConfigSummary(string(sample(t, "ipconfig_redacted.txt")))
	want := IPConfigSummary{SSID: Redacted, BSSID: Redacted, Security: "WPA2_PSK", IP: "192.168.18.146", Router: "192.168.18.1"}
	if s != want {
		t.Errorf("got %+v, want %+v", s, want)
	}
	s = ParseIPConfigSummary(string(sample(t, "ipconfig_visible.txt")))
	want = IPConfigSummary{SSID: "CoffeeShop 6E", BSSID: "a4:2b:b0:12:34:56", Security: "WPA3_SAE", IP: "10.0.0.42", Router: "10.0.0.1"}
	if s != want {
		t.Errorf("got %+v, want %+v", s, want)
	}
}

func TestApplyKeepsKnownNames(t *testing.T) {
	w := WiFi{SSID: "Home"}
	IPConfigSummary{SSID: Redacted, BSSID: Redacted}.Apply(&w)
	if w.SSID != "Home" || w.SSIDHidden || !w.BSSIDHidden {
		t.Errorf("got %+v", w)
	}
}

func TestParseAirportNetwork(t *testing.T) {
	if got := ParseAirportNetwork("Current Wi-Fi Network: Home 5G\n"); got != "Home 5G" {
		t.Errorf("got %q", got)
	}
	if got := ParseAirportNetwork("You are not associated with an AirPort network.\n"); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestParseRouteDefault(t *testing.T) {
	r := ParseRouteDefault(string(sample(t, "route_default.txt")))
	if r.Gateway != "192.168.18.1" || r.Interface != "en1" {
		t.Errorf("got %+v", r)
	}
}

func TestParsePing(t *testing.T) {
	d, ok := ParsePing(string(sample(t, "ping_ok.txt")))
	if !ok || d != 4550*time.Microsecond {
		t.Errorf("got %v %v", d, ok)
	}
	if _, ok := ParsePing(string(sample(t, "ping_timeout.txt"))); ok {
		t.Error("timeout parsed as a reply")
	}
}

// fakeRunner answers commands from samples, keyed by "name arg arg".
func fakeRunner(t *testing.T, answers map[string]string) Runner {
	return func(_ context.Context, name string, args ...string) ([]byte, error) {
		key := strings.TrimSpace(name + " " + strings.Join(args, " "))
		file, ok := answers[key]
		if !ok {
			return nil, errors.New("unexpected command: " + key)
		}
		if strings.HasPrefix(file, "!") {
			return []byte(file[1:]), nil
		}
		return sample(t, file), nil
	}
}

func TestReadWiFiRedacted(t *testing.T) {
	c := NewCollector(fakeRunner(t, map[string]string{
		"networksetup -listallhardwareports":      "hardwareports.txt",
		"system_profiler SPAirPortDataType -json": "airport_redacted.json",
		"ipconfig getsummary en1":                 "ipconfig_redacted.txt",
		"networksetup -getairportnetwork en1":     "!You are not associated with an AirPort network.\n",
	}))
	w, err := c.ReadWiFi(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !w.Connected || !w.SSIDHidden || !w.BSSIDHidden || w.SSID != "" {
		t.Errorf("names: %+v", w)
	}
	if w.IP != "192.168.18.146" || w.Router != "192.168.18.1" || w.RSSI != -73 {
		t.Errorf("addresses: %+v", w)
	}
}

func TestReadWiFiNameSource(t *testing.T) {
	// With Location access the app reads the name itself, so the redacted
	// tool output doesn't hide it.
	c := NewCollector(fakeRunner(t, map[string]string{
		"networksetup -listallhardwareports":      "hardwareports.txt",
		"system_profiler SPAirPortDataType -json": "airport_redacted.json",
		"ipconfig getsummary en1":                 "ipconfig_redacted.txt",
	}))
	c.SetNames(func(iface string) (string, string) {
		if iface != "en1" {
			t.Errorf("iface = %q", iface)
		}
		return "1000Dinar_plus", "aa:bb:cc:dd:ee:ff"
	})
	w, err := c.ReadWiFi(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if w.SSID != "1000Dinar_plus" || w.SSIDHidden || w.BSSID != "aa:bb:cc:dd:ee:ff" || w.BSSIDHidden {
		t.Errorf("names: %+v", w)
	}
}

func TestReadWiFiNameSourceDenied(t *testing.T) {
	// Without access the source returns nothing and the name stays hidden.
	c := NewCollector(fakeRunner(t, map[string]string{
		"networksetup -listallhardwareports":      "hardwareports.txt",
		"system_profiler SPAirPortDataType -json": "airport_redacted.json",
		"ipconfig getsummary en1":                 "ipconfig_redacted.txt",
		"networksetup -getairportnetwork en1":     "!You are not associated with an AirPort network.\n",
	}))
	c.SetNames(func(string) (string, string) { return "", "" })
	w, err := c.ReadWiFi(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !w.SSIDHidden || !w.BSSIDHidden || w.SSID != "" {
		t.Errorf("names: %+v", w)
	}
}

func TestReadWiFiFallbacks(t *testing.T) {
	// ipconfig getsummary fails, so the IP and router come from getifaddr
	// and the default route.
	c := NewCollector(fakeRunner(t, map[string]string{
		"networksetup -listallhardwareports":      "hardwareports.txt",
		"system_profiler SPAirPortDataType -json": "airport_redacted.json",
		"networksetup -getairportnetwork en1":     "!Current Wi-Fi Network: Office\n",
		"ipconfig getifaddr en1":                  "!192.168.18.146\n",
		"route -n get default":                    "route_default.txt",
	}))
	w, err := c.ReadWiFi(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if w.SSID != "Office" || w.SSIDHidden || w.IP != "192.168.18.146" || w.Router != "192.168.18.1" {
		t.Errorf("got %+v", w)
	}
}

func TestReadWiFiNoPort(t *testing.T) {
	c := NewCollector(fakeRunner(t, map[string]string{
		"networksetup -listallhardwareports": "!Hardware Port: Ethernet\nDevice: en0\n",
	}))
	if _, err := c.ReadWiFi(context.Background()); err == nil {
		t.Error("want an error without a Wi-Fi port")
	}
}

func TestPing(t *testing.T) {
	c := NewCollector(fakeRunner(t, map[string]string{
		"ping -c 3 -i 0.2 -t 3 -q 192.168.18.1": "ping_ok.txt",
		"ping -c 3 -i 0.2 -t 3 -q 10.255.255.1": "ping_timeout.txt",
	}))
	if d, err := c.Ping(context.Background(), "192.168.18.1"); err != nil || d <= 0 {
		t.Errorf("got %v %v", d, err)
	}
	if _, err := c.Ping(context.Background(), "10.255.255.1"); err == nil {
		t.Error("want an error on 100% loss")
	}
}
