// Package collect gathers Wi-Fi and disk information on macOS by running
// system command-line tools and parsing their output. It uses no cgo.
//
// Every parser takes raw command output, so tests run against captured
// samples in testdata instead of the live machine.
package collect

import (
	"bufio"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Redacted is what macOS prints in place of the SSID and BSSID when the
// calling process has no Location Services permission.
const Redacted = "<redacted>"

// WiFi is a snapshot of the Wi-Fi interface.
type WiFi struct {
	Interface string // BSD name, e.g. en0 or en1
	Connected bool
	PowerOff  bool

	SSID         string
	SSIDHidden   bool // macOS redacted the SSID
	BSSID        string
	BSSIDHidden  bool // macOS redacted the BSSID
	Security     string
	PHYMode      string
	CountryCode  string
	Channel      int
	Band         string // "2.4 GHz", "5 GHz" or "6 GHz"
	ChannelWidth string // e.g. "80 MHz"
	RSSI         int    // dBm, 0 when unknown
	Noise        int    // dBm, 0 when unknown
	TxRate       int    // Mbps, 0 when unknown
	MCS          int    // -1 when unknown

	IP     string
	Router string
}

// SNR is the signal-to-noise ratio in dB, or 0 when either side is unknown.
func (w WiFi) SNR() int {
	if w.RSSI == 0 || w.Noise == 0 {
		return 0
	}
	return w.RSSI - w.Noise
}

// SignalQuality describes RSSI in plain words.
func (w WiFi) SignalQuality() string {
	switch {
	case w.RSSI == 0:
		return "Unknown"
	case w.RSSI >= -55:
		return "Excellent"
	case w.RSSI >= -67:
		return "Good"
	case w.RSSI >= -75:
		return "Fair"
	default:
		return "Poor"
	}
}

// ParseHardwarePorts returns the device name of the Wi-Fi port from
// `networksetup -listallhardwareports`, or "" if there is none.
func ParseHardwarePorts(out string) string {
	sc := bufio.NewScanner(strings.NewReader(out))
	isWiFi := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if v, ok := strings.CutPrefix(line, "Hardware Port:"); ok {
			name := strings.TrimSpace(v)
			isWiFi = name == "Wi-Fi" || name == "AirPort"
			continue
		}
		if v, ok := strings.CutPrefix(line, "Device:"); ok && isWiFi {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

type airportDoc struct {
	SPAirPortDataType []struct {
		Interfaces []airportIface `json:"spairport_airport_interfaces"`
	} `json:"SPAirPortDataType"`
}

type airportIface struct {
	Name    string          `json:"_name"`
	Status  string          `json:"spairport_status_information"`
	Current *airportNetwork `json:"spairport_current_network_information"`
}

type airportNetwork struct {
	Name        string          `json:"_name"`
	BSSID       string          `json:"spairport_network_bssid"`
	Channel     json.RawMessage `json:"spairport_network_channel"`
	CountryCode string          `json:"spairport_network_country_code"`
	MCS         json.RawMessage `json:"spairport_network_mcs"`
	PHYMode     string          `json:"spairport_network_phymode"`
	Rate        json.RawMessage `json:"spairport_network_rate"`
	Security    string          `json:"spairport_security_mode"`
	SignalNoise string          `json:"spairport_signal_noise"`
}

// ParseAirport fills w from `system_profiler SPAirPortDataType -json`.
// iface picks the interface; empty picks the first one that isn't awdl or
// llw. It returns an error only when the JSON can't be read.
func ParseAirport(data []byte, iface string, w *WiFi) error {
	var doc airportDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("parse system_profiler output: %w", err)
	}
	var found *airportIface
	for _, sec := range doc.SPAirPortDataType {
		for i := range sec.Interfaces {
			it := &sec.Interfaces[i]
			if iface != "" && it.Name == iface {
				found = it
				break
			}
			if iface == "" && found == nil && !strings.HasPrefix(it.Name, "awdl") && !strings.HasPrefix(it.Name, "llw") {
				found = it
			}
		}
	}
	if found == nil {
		return nil
	}
	if w.Interface == "" {
		w.Interface = found.Name
	}
	w.PowerOff = found.Status == "spairport_status_off"
	n := found.Current
	if n == nil || found.Status != "spairport_status_connected" {
		w.Connected = false
		return nil
	}
	w.Connected = true
	setName(&w.SSID, &w.SSIDHidden, n.Name)
	setName(&w.BSSID, &w.BSSIDHidden, n.BSSID)
	w.Security = prettySecurity(n.Security)
	w.PHYMode = n.PHYMode
	w.CountryCode = n.CountryCode
	w.Channel, w.Band, w.ChannelWidth = parseChannel(rawString(n.Channel))
	w.RSSI, w.Noise = parseSignalNoise(n.SignalNoise)
	w.TxRate = rawInt(n.Rate, 0)
	w.MCS = rawInt(n.MCS, -1)
	return nil
}

// setName stores a name that macOS may have redacted. An empty value
// leaves what's there, so a later source can fill it.
func setName(dst *string, hidden *bool, v string) {
	v = strings.TrimSpace(v)
	switch {
	case v == "":
	case v == Redacted:
		if *dst == "" {
			*hidden = true
		}
	default:
		*dst, *hidden = v, false
	}
}

func rawString(r json.RawMessage) string {
	if len(r) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(r, &s) == nil {
		return s
	}
	return string(r)
}

func rawInt(r json.RawMessage, def int) int {
	s := strings.Trim(rawString(r), `" `)
	if s == "" {
		return def
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

var channelRe = regexp.MustCompile(`^\s*(\d+)\s*(?:\(([^)]*)\))?`)

// parseChannel reads "36 (5GHz, 80MHz)" into 36, "5 GHz", "80 MHz".
func parseChannel(s string) (int, string, string) {
	m := channelRe.FindStringSubmatch(s)
	if m == nil {
		return 0, "", ""
	}
	ch, _ := strconv.Atoi(m[1])
	var band, width string
	for part := range strings.SplitSeq(m[2], ",") {
		p := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(part), " ", ""))
		switch {
		case strings.HasSuffix(p, "GHZ"):
			num := strings.TrimSuffix(p, "GHZ")
			if num == "2" {
				num = "2.4"
			}
			band = num + " GHz"
		case strings.HasSuffix(p, "MHZ"):
			width = strings.TrimSuffix(p, "MHZ") + " MHz"
		}
	}
	if band == "" && ch > 0 {
		// Without a band hint, channels 1 to 14 are 2.4 GHz.
		if ch <= 14 {
			band = "2.4 GHz"
		} else {
			band = "5 GHz"
		}
	}
	return ch, band, width
}

var dbmRe = regexp.MustCompile(`-?\d+`)

// parseSignalNoise reads "-73 dBm / -101 dBm".
func parseSignalNoise(s string) (rssi, noise int) {
	nums := dbmRe.FindAllString(s, 2)
	if len(nums) > 0 {
		rssi, _ = strconv.Atoi(nums[0])
	}
	if len(nums) > 1 {
		noise, _ = strconv.Atoi(nums[1])
	}
	return rssi, noise
}

var securityNames = map[string]string{
	"none":                  "Open",
	"wep":                   "WEP",
	"wpa_personal":          "WPA Personal",
	"wpa_personal_mixed":    "WPA/WPA2 Personal",
	"wpa2_personal":         "WPA2 Personal",
	"wpa2_personal_mixed":   "WPA2/WPA3 Personal",
	"wpa3_personal":         "WPA3 Personal",
	"wpa3_transition":       "WPA2/WPA3 Personal",
	"wpa_enterprise":        "WPA Enterprise",
	"wpa2_enterprise":       "WPA2 Enterprise",
	"wpa3_enterprise":       "WPA3 Enterprise",
	"wpa_enterprise_mixed":  "WPA/WPA2 Enterprise",
	"wpa2_enterprise_mixed": "WPA2/WPA3 Enterprise",
	"owe":                   "Enhanced Open",
}

func prettySecurity(s string) string {
	key := strings.TrimPrefix(s, "spairport_security_mode_")
	if v, ok := securityNames[key]; ok {
		return v
	}
	return key
}

// IPConfigSummary is the part of `ipconfig getsummary <if>` the app uses.
type IPConfigSummary struct {
	SSID     string
	BSSID    string
	Security string
	IP       string
	Router   string
}

// ParseIPConfigSummary reads `ipconfig getsummary <if>`. It takes top-level
// keys and the first IPv4 address and router.
func ParseIPConfigSummary(out string) IPConfigSummary {
	var s IPConfigSummary
	sc := bufio.NewScanner(strings.NewReader(out))
	depth := 0
	section := ""
	inAddresses := false
	for sc.Scan() {
		raw := sc.Text()
		line := strings.TrimSpace(raw)
		key, val, hasColon := strings.Cut(line, " : ")
		if !hasColon {
			if k, ok := strings.CutSuffix(line, " :"); ok {
				key, val, hasColon = k, "", true
			}
		}
		opens := strings.HasSuffix(line, "{")
		closes := line == "}"
		if hasColon && depth == 1 {
			switch key {
			case "SSID":
				s.SSID = val
			case "BSSID":
				s.BSSID = val
			case "Security":
				s.Security = val
			}
			if opens {
				section = key
			}
		}
		if section == "IPv4" && hasColon {
			switch {
			case key == "Addresses" && opens:
				inAddresses = true
			case inAddresses && key == "0" && s.IP == "":
				s.IP = val
			case key == "Router" && s.Router == "":
				s.Router = val
			}
		}
		if opens {
			depth++
		}
		if closes {
			depth--
			inAddresses = false
			if depth <= 1 {
				section = ""
			}
		}
	}
	return s
}

// Apply merges the summary into w, without overwriting values from
// system_profiler with redacted ones.
func (s IPConfigSummary) Apply(w *WiFi) {
	setName(&w.SSID, &w.SSIDHidden, s.SSID)
	setName(&w.BSSID, &w.BSSIDHidden, s.BSSID)
	if w.Security == "" && s.Security != "" {
		w.Security = s.Security
	}
	if s.IP != "" {
		w.IP = s.IP
	}
	if s.Router != "" {
		w.Router = s.Router
	}
}

// ParseAirportNetwork reads `networksetup -getairportnetwork <if>`, which
// prints "Current Wi-Fi Network: NAME" on older macOS versions. It returns
// "" when the output says nothing usable.
func ParseAirportNetwork(out string) string {
	for line := range strings.Lines(out) {
		if _, v, ok := strings.Cut(line, "Network:"); ok {
			v = strings.TrimSpace(v)
			if v != Redacted {
				return v
			}
		}
	}
	return ""
}

// DefaultRoute is the gateway and interface of the default route.
type DefaultRoute struct {
	Gateway   string
	Interface string
}

// ParseRouteDefault reads `route -n get default`.
func ParseRouteDefault(out string) DefaultRoute {
	var r DefaultRoute
	for line := range strings.Lines(out) {
		k, v, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "gateway":
			r.Gateway = strings.TrimSpace(v)
		case "interface":
			r.Interface = strings.TrimSpace(v)
		}
	}
	return r
}
