package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

const hiddenByMacOS = "hidden by macOS"

func (a *app) view(c *ui.Context) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Padding(12, 20, 0, 20).Children(func() {
			ui.Tabs(c, &a.tab, "Wi-Fi", "Disk")
		})
		switch a.tab {
		case 0:
			a.wifiView(c)
		default:
			a.diskView(c)
		}
	})
}

// field is one label and value row.
func field(c *ui.Context, label, value string) {
	t := c.Theme()
	ui.Row(c.Key(label)).Gap(12).AlignItems(ui.Baseline).Children(func() {
		ui.Text(c, label).TextColor(t.TextMuted).Width(120)
		ui.Text(c, value).Grow(1).FontFeatures("tnum")
	})
}

func (a *app) wifiView(c *ui.Context) {
	t := c.Theme()
	w := a.wifi.info
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).Padding(20).Gap(16).Children(func() {
			switch {
			case !a.wifi.loaded:
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Spinner(c).Label("Loading")
					ui.Text(c, "Reading Wi-Fi…").TextColor(t.TextMuted)
				})
				return
			case a.wifi.err != nil:
				ui.Text(c, "Couldn't read Wi-Fi").FontSize(20).Bold()
				ui.Text(c, a.wifi.err.Error()).TextColor(t.Danger)
				return
			case w.PowerOff:
				ui.Text(c, "Wi-Fi is off").FontSize(20).Bold()
				ui.Text(c, "Turn it on in Control Center to see connection details.").TextColor(t.TextMuted)
				return
			case !w.Connected:
				ui.Text(c, "Not connected").FontSize(20).Bold()
				ui.Textf(c, "%s isn't joined to a network.", w.Interface).TextColor(t.TextMuted)
				return
			}

			ssid := w.SSID
			if w.SSIDHidden || ssid == "" {
				ssid = hiddenByMacOS
			}
			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					title := ui.Text(c, ssid).FontSize(22).Bold().SingleLine()
					if w.SSIDHidden {
						title.TextColor(t.TextMuted)
					}
					ui.Text(c, strings.Join(nonEmpty(w.Interface, w.PHYMode, w.Security), " · ")).TextColor(t.TextMuted)
				})
				ui.Badge(c, w.SignalQuality())
			})
			if w.SSIDHidden || w.BSSIDHidden {
				ui.Text(c, "macOS hides the network name and BSSID from apps without Location Services access. "+
					"Allow it in System Settings > Privacy & Security > Location Services to see them.").
					FontSize(12).TextColor(t.TextMuted)
			}

			if w.RSSI != 0 {
				ui.Column(c).Gap(6).Children(func() {
					rssi := float64(w.RSSI)
					ui.Meter(c, min(max(rssi, -90), -30), -90, -30, &ui.MeterLevels{Warning: -67, Critical: -75}).Label("Signal strength")
					parts := []string{fmt.Sprintf("RSSI %d dBm", w.RSSI)}
					if w.Noise != 0 {
						parts = append(parts, fmt.Sprintf("Noise %d dBm", w.Noise), fmt.Sprintf("SNR %d dB", w.SNR()))
					}
					ui.Text(c, strings.Join(parts, " · ")).TextColor(t.TextMuted).FontFeatures("tnum")
				})
			}

			ui.Column(c).Gap(8).Children(func() {
				field(c, "Network", ssid)
				bssid := w.BSSID
				switch {
				case w.BSSIDHidden:
					bssid = hiddenByMacOS
				case bssid == "":
					bssid = "unknown"
				}
				field(c, "BSSID", bssid)
				field(c, "Channel", channelText(w.Channel, w.Band, w.ChannelWidth))
				field(c, "Tx rate", txRateText(w.TxRate, w.MCS))
				field(c, "IP address", orDash(w.IP))
				field(c, "Router", orDash(w.Router))
			})

			if len(a.wifi.pings) > 0 {
				ui.Divider(c)
				ui.Column(c).Gap(8).Children(func() {
					ui.Text(c, "Latency").Bold()
					for _, p := range a.wifi.pings {
						v := "no reply"
						if p.Err == nil {
							v = formatMillis(p.RTT)
						}
						field(c, p.Name, v)
					}
				})
			}

			if !a.wifi.updated.IsZero() {
				ui.Textf(c, "Updated %s · refreshes every 5 s", a.wifi.updated.Format("15:04:05")).
					FontSize(12).TextColor(t.TextMuted)
			}
		})
	})
}

func channelText(ch int, band, width string) string {
	if ch == 0 {
		return "—"
	}
	return strings.Join(nonEmpty(fmt.Sprint(ch), band, width), " · ")
}

func txRateText(rate, mcs int) string {
	if rate == 0 {
		return "—"
	}
	if mcs >= 0 {
		return fmt.Sprintf("%d Mbps (MCS %d)", rate, mcs)
	}
	return fmt.Sprintf("%d Mbps", rate)
}

func orDash(s string) string {
	if s == "" {
		return "—"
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

func (a *app) diskView(c *ui.Context) {
	t := c.Theme()
	s := &a.disk.scan
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).Padding(20).Gap(16).Children(func() {
			ui.Text(c, "Volumes").FontSize(18).Bold()
			switch {
			case !a.disk.loaded:
				ui.Text(c, "Reading volumes…").TextColor(t.TextMuted)
			case a.disk.err != nil:
				ui.Text(c, a.disk.err.Error()).TextColor(t.Danger)
			case len(a.disk.volumes) == 0:
				ui.Text(c, "No volumes found.").TextColor(t.TextMuted)
			}
			for _, v := range a.disk.volumes {
				ui.Column(c.Key(v.Mount)).Gap(6).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
						ui.Text(c, v.Name).Bold()
						ui.Text(c, v.Mount).TextColor(t.TextMuted).FontSize(12).Grow(1).SingleLine()
						ui.Textf(c, "%s free", formatBytes(v.Free)).FontFeatures("tnum")
					})
					total := float64(v.Total)
					ui.Meter(c, float64(v.Used()), 0, total, &ui.MeterLevels{Warning: 0.8 * total, Critical: 0.95 * total}).
						Label(v.Name + " usage")
					ui.Textf(c, "%s used of %s (%.0f%%)", formatBytes(v.Used()), formatBytes(v.Total), v.UsedFraction()*100).
						TextColor(t.TextMuted).FontSize(12).FontFeatures("tnum")
				})
			}

			ui.Divider(c)

			ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, "Biggest folders").FontSize(18).Bold()
					ui.Text(c, "Top 20 folders in your home folder, up to two levels deep. Read-only: nothing is moved or deleted.").
						FontSize(12).TextColor(t.TextMuted)
				})
				if s.running {
					ui.Button(c, "Cancel").OnClick(a.cancelScan)
				} else {
					ui.PrimaryButton(c, "Scan").OnClick(a.startScan)
				}
			})

			switch {
			case s.running:
				ui.Column(c).Gap(6).Children(func() {
					ui.Progress(c, s.progress.Fraction()).Label("Scan progress")
					where := "Starting…"
					if s.progress.Current != "" {
						where = "Scanning " + a.shortPath(a.home+"/"+s.progress.Current) + "…"
					}
					ui.Text(c, where).TextColor(t.TextMuted).SingleLine()
					ui.Textf(c, "%d of %d top-level items · %s files · %s",
						s.progress.Done, s.progress.Total, formatCount(s.progress.Files), formatBytes(s.progress.Bytes)).
						FontSize(12).TextColor(t.TextMuted).FontFeatures("tnum")
				})
			case s.cancelled:
				ui.Text(c, "Scan cancelled.").TextColor(t.TextMuted)
			case s.err != nil:
				ui.Text(c, "Scan failed: "+s.err.Error()).TextColor(t.Danger)
			case s.finished && len(s.results) == 0:
				ui.Text(c, "No folders found.").TextColor(t.TextMuted)
			case s.finished:
				ui.Textf(c, "Scanned in %.1f s.", s.took.Seconds()).FontSize(12).TextColor(t.TextMuted)
			}

			if !s.running && len(s.results) > 0 {
				largest := float64(s.results[0].Bytes)
				ui.Column(c).Gap(10).Children(func() {
					for i, r := range s.results {
						name := a.shortPath(r.Path)
						ui.Row(c.Key(r.Path)).Gap(10).AlignItems(ui.Center).Children(func() {
							ui.Textf(c, "%d", i+1).Width(22).TextColor(t.TextMuted).FontFeatures("tnum")
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.Text(c, name).SingleLine()
								ui.Meter(c, float64(r.Bytes), 0, largest, &ui.MeterLevels{NormalColor: t.Accent}).
									Label(name + " size")
							})
							ui.Text(c, formatBytes(r.Bytes)).Width(76).TextAlign(ui.End).FontFeatures("tnum")
						})
					}
				})
			}
		})
	})
}
