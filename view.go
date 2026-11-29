package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

const hiddenByMacOS = "hidden by macOS"

// view is one scroll view of grouped Wi-Fi details. The scroll view takes
// the keyboard focus, so arrow keys and Page Down scroll it without a mouse.
func (a *app) view(c *ui.Context) {
	ui.Scroll(c).Fill().Background(pageBg(c)).Focusable().Label("Wi-Fi details").Children(func() {
		ui.Column(c).Padding(20).Gap(24).MaxWidth(contentWidth+40).FillWidth().Margin(0, ui.Auto).Children(func() {
			a.wifiView(c)
		})
	})
}

func (a *app) wifiView(c *ui.Context) {
	t := c.Theme()
	w := a.wifi.info

	switch {
	case !a.wifi.loaded:
		surface(c).Children(func() { loading(c, "Reading Wi-Fi…") })
		return
	case a.wifi.err != nil:
		header(c, 0, t.Danger, "Couldn't read Wi-Fi", "Retrying…").Tooltip(a.wifi.err.Error())
		return
	case w.PowerOff:
		header(c, 0, t.TextMuted, "Wi-Fi is off", "Turn it on in Control Center.")
		return
	case !w.Connected:
		header(c, 0, t.TextMuted, "Not connected", w.Interface)
		return
	}

	q := qualityColor(t, w.RSSI)
	title := networkTitle(a.wifi)
	surface(c).Padding(16).Children(func() {
		ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
			signalBars(c, w.RSSI, q)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				name := ui.Text(c, title).FontSize(18).Bold().Role(ui.RoleHeading).Level(1)
				if w.SSIDHidden {
					name.Tooltip("macOS hides the name from apps without Location access. Allow mac-wifi in System Settings > Privacy & Security > Location Services.")
				}
				ui.Text(c, strings.Join(nonEmpty(w.Interface, w.Security), " · ")).TextColor(t.TextMuted)
			})
			status(c, w.SignalQuality(), q)
		})
	})

	if w.RSSI != 0 {
		group(c, "Signal", func() {
			ui.Column(c).Padding(14).Gap(14).Children(func() {
				rssi := float64(min(max(w.RSSI, -100), -30))
				ui.Meter(c, rssi, -100, -30, &ui.MeterLevels{Warning: -67, Critical: -75}).Label("Signal strength")
				ui.Row(c).Gap(12).Children(func() {
					stat(c, "RSSI", fmt.Sprintf("%d dBm", w.RSSI))
					if w.Noise != 0 {
						stat(c, "Noise", fmt.Sprintf("%d dBm", w.Noise))
						stat(c, "SNR", fmt.Sprintf("%d dB", w.SNR()))
					}
				})
			})
		})
	}

	bssid := w.BSSID
	switch {
	case w.BSSIDHidden:
		bssid = hiddenByMacOS
	case bssid == "":
		bssid = "unknown"
	}
	group(c, "Connection", func() {
		row(c, "Channel", channelText(w.Channel, w.Band, w.ChannelWidth))
		row(c, "Tx rate", txRateText(w.TxRate))
		row(c, "BSSID", bssid)
		row(c, "IP address", orUnknown(w.IP))
		row(c, "Router", orUnknown(w.Router))
	})

	if len(a.wifi.pings) > 0 {
		group(c, "Latency", func() {
			for _, p := range a.wifi.pings {
				v := "no reply"
				if p.Err == nil {
					v = formatMillis(p.RTT)
				}
				row(c, p.Name, v)
			}
		})
	}

	if !a.wifi.updated.IsZero() {
		ui.Textf(c, "Updated %s", a.wifi.updated.Format("15:04:05")).
			FontSize(12).TextColor(pageMuted(c)).TextAlign(ui.Center)
	}
}

// header is the top surface for the states without a connection.
func header(c *ui.Context, rssi int, col ui.Color, title, sub string) ui.Element {
	return surface(c).Padding(16).Children(func() {
		ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
			signalBars(c, rssi, col)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, title).FontSize(18).Bold().Role(ui.RoleHeading).Level(1)
				if sub != "" {
					ui.Text(c, sub).TextColor(c.Theme().TextMuted)
				}
			})
		})
	})
}

func stat(c *ui.Context, label, value string) {
	ui.Column(c.Key(label)).Grow(1).Basis(0).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(c.Theme().TextMuted)
		ui.Text(c, value).FontSize(16).FontWeight(600).FontFeatures("tnum")
	})
}

func channelText(ch int, band, width string) string {
	if ch == 0 {
		return "unknown"
	}
	return strings.Join(nonEmpty(fmt.Sprint(ch), band, width), " · ")
}

func txRateText(rate int) string {
	if rate == 0 {
		return "unknown"
	}
	return fmt.Sprintf("%d Mbps", rate)
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}

func nonEmpty(parts ...string) []string {
	out := parts[:0:0]
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
