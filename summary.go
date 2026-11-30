package main

import (
	"fmt"
	"strings"

	"mac-wifi/internal/collect"
)

// networkTitle is the one-line name of the connection state, shared by the
// window, the menu bar and the CLI.
func networkTitle(s wifiState) string {
	w := s.info
	switch {
	case !s.loaded:
		return "Reading Wi-Fi…"
	case s.err != nil:
		return "Couldn't read Wi-Fi"
	case w.PowerOff:
		return "Wi-Fi is off"
	case !w.Connected:
		return "Not connected"
	case w.SSIDHidden || w.SSID == "":
		return "Hidden network"
	default:
		return w.SSID
	}
}

// summaryLines are the details under the title, as label and value pairs,
// for the menu bar menu, the CLI and Copy Details.
func summaryLines(s wifiState) [][2]string {
	w := s.info
	if !s.loaded || s.err != nil || !w.Connected {
		return nil
	}
	bssid := w.BSSID
	if w.BSSIDHidden {
		bssid = hiddenByMacOS
	}
	lines := [][2]string{
		{"Signal", signalText(w)},
		{"Channel", channelText(w.Channel, w.Band, w.ChannelWidth)},
		{"Tx rate", txRateText(w.TxRate)},
		{"Security", orUnknown(w.Security)},
		{"BSSID", orUnknown(bssid)},
		{"IP address", orUnknown(w.IP)},
		{"Router", orUnknown(w.Router)},
	}
	for _, p := range s.pings {
		lines = append(lines, [2]string{p.Name + " ping", pingText(p)})
	}
	return lines
}

func signalText(w collect.WiFi) string {
	if w.RSSI == 0 {
		return "unknown"
	}
	s := fmt.Sprintf("%d dBm, %s", w.RSSI, w.SignalQuality())
	if w.SNR() != 0 {
		s += fmt.Sprintf(" (SNR %d dB)", w.SNR())
	}
	return s
}

func pingText(p pingResult) string {
	if p.Err != nil {
		return "no reply"
	}
	return formatMillis(p.RTT)
}

// summaryText is the plain-text report used by Copy Details and the CLI.
func summaryText(s wifiState) string {
	var b strings.Builder
	b.WriteString(networkTitle(s))
	b.WriteByte('\n')
	lines := summaryLines(s)
	width := 0
	for _, l := range lines {
		width = max(width, len(l[0]))
	}
	for _, l := range lines {
		fmt.Fprintf(&b, "  %-*s  %s\n", width, l[0], l[1])
	}
	return b.String()
}
