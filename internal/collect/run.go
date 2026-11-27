package collect

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Runner runs a command and returns its standard output. Tests swap it for
// one that returns captured samples.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// ExecRunner runs real commands.
func ExecRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return out, fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return out, nil
}

// Collector reads Wi-Fi state. The zero value is not usable; use
// NewCollector.
type Collector struct {
	run   Runner
	names NameSource

	mu    sync.Mutex
	iface string
}

// NewCollector returns a Collector that runs commands with run, or real
// commands when run is nil.
func NewCollector(run Runner) *Collector {
	if run == nil {
		run = ExecRunner
	}
	return &Collector{run: run}
}

// NameSource reads the SSID and BSSID of an interface in the app's own
// process, which macOS lets see them once it has Location access. Empty
// values mean it couldn't.
type NameSource func(iface string) (ssid, bssid string)

// SetNames makes ReadWiFi ask src for the network name before the
// command-line tools, whose output macOS redacts. Call it before the first
// ReadWiFi.
func (c *Collector) SetNames(src NameSource) { c.names = src }

// WiFiInterface returns the BSD name of the Wi-Fi port, looked up once.
func (c *Collector) WiFiInterface(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.iface != "" {
		return c.iface, nil
	}
	out, err := c.run(ctx, "networksetup", "-listallhardwareports")
	if err != nil {
		return "", err
	}
	name := ParseHardwarePorts(string(out))
	if name == "" {
		return "", errors.New("no Wi-Fi hardware port found")
	}
	c.iface = name
	return name, nil
}

// ReadWiFi gathers a snapshot from system_profiler, ipconfig, networksetup
// and route. Only a missing Wi-Fi port or unreadable system_profiler output
// is an error; the other sources fill in what they can.
func (c *Collector) ReadWiFi(ctx context.Context) (WiFi, error) {
	iface, err := c.WiFiInterface(ctx)
	if err != nil {
		return WiFi{}, err
	}
	w := WiFi{Interface: iface, MCS: -1}

	out, err := c.run(ctx, "system_profiler", "SPAirPortDataType", "-json")
	if err != nil {
		return w, err
	}
	if err := ParseAirport(out, iface, &w); err != nil {
		return w, err
	}
	if !w.Connected {
		return w, nil
	}

	if c.names != nil {
		ssid, bssid := c.names(iface)
		setName(&w.SSID, &w.SSIDHidden, ssid)
		setName(&w.BSSID, &w.BSSIDHidden, bssid)
	}
	if out, err := c.run(ctx, "ipconfig", "getsummary", iface); err == nil {
		ParseIPConfigSummary(string(out)).Apply(&w)
	}
	if w.SSID == "" {
		if out, err := c.run(ctx, "networksetup", "-getairportnetwork", iface); err == nil {
			if name := ParseAirportNetwork(string(out)); name != "" {
				w.SSID, w.SSIDHidden = name, false
			}
		}
	}
	if w.IP == "" {
		if out, err := c.run(ctx, "ipconfig", "getifaddr", iface); err == nil {
			w.IP = strings.TrimSpace(string(out))
		}
	}
	if w.Router == "" {
		if out, err := c.run(ctx, "route", "-n", "get", "default"); err == nil {
			if r := ParseRouteDefault(string(out)); r.Interface == iface {
				w.Router = r.Gateway
			}
		}
	}
	return w, nil
}

// Ping sends three quick pings to host and returns the average round trip.
func (c *Collector) Ping(ctx context.Context, host string) (time.Duration, error) {
	out, err := c.run(ctx, "ping", "-c", "3", "-i", "0.2", "-t", "3", "-q", host)
	if d, ok := ParsePing(string(out)); ok {
		return d, nil
	}
	if err != nil {
		return 0, err
	}
	return 0, fmt.Errorf("no reply from %s", host)
}

var pingRe = regexp.MustCompile(`= [\d.]+/([\d.]+)/[\d.]+/[\d.]+ ms`)

// ParsePing reads the average from ping's "round-trip min/avg/max/stddev"
// line. ok is false when no packet came back.
func ParsePing(out string) (time.Duration, bool) {
	m := pingRe.FindStringSubmatch(out)
	if m == nil {
		return 0, false
	}
	ms, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	return time.Duration(ms * float64(time.Millisecond)), true
}
