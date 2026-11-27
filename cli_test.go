package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mac-wifi-disk/internal/collect"
)

// fixtureCollector answers commands from internal/collect/testdata, so the
// CLI runs against captured output instead of this machine.
func fixtureCollector(t *testing.T, answers map[string]string) *collect.Collector {
	t.Helper()
	return collect.NewCollector(func(_ context.Context, name string, args ...string) ([]byte, error) {
		key := strings.TrimSpace(name + " " + strings.Join(args, " "))
		file, ok := answers[key]
		if !ok {
			return nil, errors.New("unexpected command: " + key)
		}
		return os.ReadFile(filepath.Join("internal", "collect", "testdata", file))
	})
}

var redactedAnswers = map[string]string{
	"networksetup -listallhardwareports":      "hardwareports.txt",
	"system_profiler SPAirPortDataType -json": "airport_redacted.json",
	"ipconfig getsummary en1":                 "ipconfig_redacted.txt",
	"networksetup -getairportnetwork en1":     "ping_timeout.txt", // no "Network:" line
	"ping -c 3 -i 0.2 -t 3 -q 192.168.18.1":   "ping_ok.txt",
	"ping -c 3 -i 0.2 -t 3 -q 1.1.1.1":        "ping_timeout.txt",
}

func TestCLIStatusText(t *testing.T) {
	var out, errOut bytes.Buffer
	code, ok := runCLI([]string{"status"}, &out, &errOut, fixtureCollector(t, redactedAnswers))
	if !ok || code != 0 {
		t.Fatalf("code %d ok %v stderr %q", code, ok, errOut.String())
	}
	for _, want := range []string{
		"Hidden network\n", "Signal        -73 dBm, Fair (SNR 28 dB)", "Channel       36 · 5 GHz · 20 MHz",
		"BSSID         hidden by macOS", "Router ping   4.5 ms", "1.1.1.1 ping  no reply",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in:\n%s", want, out.String())
		}
	}
}

func TestCLIStatusJSON(t *testing.T) {
	var out, errOut bytes.Buffer
	code, _ := runCLI([]string{"status", "--json", "--no-ping"}, &out, &errOut, fixtureCollector(t, redactedAnswers))
	if code != 0 {
		t.Fatalf("code %d stderr %q", code, errOut.String())
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	if got["ssid"] != nil || got["ssid_hidden"] != true || got["rssi_dbm"] != float64(-73) ||
		got["quality"] != "Fair" || got["router"] != "192.168.18.1" || got["latency_ms"] != nil {
		t.Errorf("got %v", got)
	}
}

func TestCLIStatusError(t *testing.T) {
	var out, errOut bytes.Buffer
	code, _ := runCLI([]string{"status"}, &out, &errOut, fixtureCollector(t, map[string]string{}))
	if code != 1 || !strings.Contains(out.String(), "Couldn't read Wi-Fi") || errOut.Len() == 0 {
		t.Errorf("code %d out %q err %q", code, out.String(), errOut.String())
	}
}

func TestCLINotACommand(t *testing.T) {
	for _, args := range [][]string{nil, {"-psn_0_12345"}} {
		if _, ok := runCLI(args, &bytes.Buffer{}, &bytes.Buffer{}, nil); ok {
			t.Errorf("%q handled as CLI; it should open the app", args)
		}
	}
	var out bytes.Buffer
	if code, ok := runCLI([]string{"help"}, &out, &bytes.Buffer{}, nil); !ok || code != 0 || !strings.Contains(out.String(), "status") {
		t.Errorf("help: %d %v %q", code, ok, out.String())
	}
}

func TestWatchLine(t *testing.T) {
	s := wifiState{loaded: true, info: redactedWiFi(), updated: time.Date(2026, 11, 28, 9, 30, 5, 0, time.UTC)}
	if got := watchLine(s); !strings.HasPrefix(got, "09:30:05   -73 dBm  Fair") || !strings.Contains(got, "78 Mbps") {
		t.Errorf("got %q", got)
	}
	s.info = collect.WiFi{Interface: "en0"}
	if got := watchLine(s); got != "09:30:05  Not connected" {
		t.Errorf("got %q", got)
	}
}
