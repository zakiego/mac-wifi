package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"time"

	"mac-wifi-disk/internal/collect"
)

const cliUsage = `Usage: mac-wifi-disk [command] [flags]

Without a command, opens the window and the menu bar item.

Commands:
  status   print the current Wi-Fi details and exit
  watch    print one line per refresh until Ctrl-C

Flags:
  status --json       print JSON instead of text
  status --no-ping    skip the latency checks
  watch  --every 5s   time between refreshes
`

// runCLI handles a command-line invocation. ok is false when args aren't a
// CLI command, so main opens the app instead.
func runCLI(args []string, stdout, stderr io.Writer, col *collect.Collector) (code int, ok bool) {
	if len(args) == 0 {
		return 0, false
	}
	switch args[0] {
	case "status":
		fs := flag.NewFlagSet("status", flag.ContinueOnError)
		fs.SetOutput(stderr)
		asJSON := fs.Bool("json", false, "print JSON")
		noPing := fs.Bool("no-ping", false, "skip latency checks")
		if err := fs.Parse(args[1:]); err != nil {
			return 2, true
		}
		s := readState(context.Background(), col, !*noPing)
		if *asJSON {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			enc.Encode(jsonReport(s))
		} else {
			fmt.Fprint(stdout, summaryText(s))
		}
		if s.err != nil {
			fmt.Fprintln(stderr, "error:", s.err)
			return 1, true
		}
		return 0, true
	case "watch":
		fs := flag.NewFlagSet("watch", flag.ContinueOnError)
		fs.SetOutput(stderr)
		every := fs.Duration("every", 5*time.Second, "time between refreshes")
		if err := fs.Parse(args[1:]); err != nil {
			return 2, true
		}
		for {
			s := readState(context.Background(), col, false)
			fmt.Fprintln(stdout, watchLine(s))
			time.Sleep(max(*every, time.Second))
		}
	case "help", "-h", "--help":
		fmt.Fprint(stdout, cliUsage)
		return 0, true
	}
	return 0, false
}

// readState reads Wi-Fi once, and pings when asked and connected.
func readState(ctx context.Context, col *collect.Collector, ping bool) wifiState {
	rctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	w, err := col.ReadWiFi(rctx)
	s := wifiState{loaded: true, info: w, err: err, updated: time.Now()}
	if ping && err == nil && w.Connected {
		s.pings = pingAll(ctx, col, w.Router)
	}
	return s
}

// watchLine is one compact line: time, RSSI, quality, channel, rate.
func watchLine(s wifiState) string {
	at := s.updated.Format("15:04:05")
	w := s.info
	if s.err != nil || !w.Connected {
		return at + "  " + networkTitle(s)
	}
	return fmt.Sprintf("%s  %4d dBm  %-9s  %-24s  %s", at, w.RSSI, w.SignalQuality(),
		channelText(w.Channel, w.Band, w.ChannelWidth), txRateText(w.TxRate))
}

type jsonWiFi struct {
	Connected    bool               `json:"connected"`
	PowerOff     bool               `json:"power_off"`
	Interface    string             `json:"interface"`
	SSID         *string            `json:"ssid"`
	SSIDHidden   bool               `json:"ssid_hidden"`
	BSSID        *string            `json:"bssid"`
	RSSI         int                `json:"rssi_dbm,omitempty"`
	Noise        int                `json:"noise_dbm,omitempty"`
	SNR          int                `json:"snr_db,omitempty"`
	Quality      string             `json:"quality,omitempty"`
	Channel      int                `json:"channel,omitempty"`
	Band         string             `json:"band,omitempty"`
	ChannelWidth string             `json:"channel_width,omitempty"`
	TxRate       int                `json:"tx_rate_mbps,omitempty"`
	Security     string             `json:"security,omitempty"`
	PHYMode      string             `json:"phy_mode,omitempty"`
	IP           string             `json:"ip,omitempty"`
	Router       string             `json:"router,omitempty"`
	LatencyMS    map[string]float64 `json:"latency_ms,omitempty"`
	Error        string             `json:"error,omitempty"`
}

func jsonReport(s wifiState) jsonWiFi {
	w := s.info
	r := jsonWiFi{
		Connected: w.Connected, PowerOff: w.PowerOff, Interface: w.Interface,
		SSIDHidden: w.SSIDHidden, RSSI: w.RSSI, Noise: w.Noise, SNR: w.SNR(),
		Channel: w.Channel, Band: w.Band, ChannelWidth: w.ChannelWidth,
		TxRate: w.TxRate, Security: w.Security, PHYMode: w.PHYMode, IP: w.IP, Router: w.Router,
	}
	if w.Connected {
		r.Quality = w.SignalQuality()
	}
	if w.SSID != "" {
		r.SSID = &w.SSID
	}
	if w.BSSID != "" {
		r.BSSID = &w.BSSID
	}
	if s.err != nil {
		r.Error = s.err.Error()
	}
	for _, p := range s.pings {
		if p.Err != nil {
			continue
		}
		if r.LatencyMS == nil {
			r.LatencyMS = map[string]float64{}
		}
		r.LatencyMS[p.Host] = float64(p.RTT.Microseconds()) / 1000
	}
	return r
}
