<img src="assets/icon.svg" width="64" height="64" alt="">

# mac-wifi-disk

A small native macOS Wi-Fi monitor: a window, a menu bar item and a CLI. It's written in Go with [MyGo](https://mygo.run) (native UI, no web view, no cgo).

The name is historical. The app used to show disk usage too; that now lives in a separate project.

## What it shows

Refreshed every 5 seconds, with latency checked every 15:

- Network name (SSID) and BSSID
- Signal: RSSI, noise and SNR, with a signal meter and a quality label (Excellent, Good, Fair, Poor)
- Channel, band (2.4, 5 or 6 GHz) and channel width
- Transmit rate, security and PHY mode
- Interface IP address and router IP
- Ping latency to the router and to 1.1.1.1

macOS hides the SSID and BSSID from apps without Location Services access. The app then shows "Hidden network" and "hidden by macOS" instead of failing.

## Menu bar

The app adds a status item to the menu bar: signal bars plus the RSSI (for example `-71 dBm`). Its menu lists the same details, plus Show Window, Copy Details and Quit. Closing the window hides it, and the menu bar item or the Dock icon brings it back.

## CLI

The same binary works from the terminal:

```bash
mac-wifi-disk status            # print the details and exit
mac-wifi-disk status --json     # machine-readable
mac-wifi-disk status --no-ping  # skip the latency checks
mac-wifi-disk watch --every 5s  # one line per refresh until Ctrl-C
mac-wifi-disk help
```

`status` exits with 1 when Wi-Fi can't be read. Without a command, the binary opens the window and the menu bar item.

From a build, the binary is inside the bundle:

```bash
build/darwin-arm64/mac-wifi-disk.app/Contents/MacOS/mac-wifi-disk status
```

## How it gets the data

No private APIs and no cgo. It runs the standard command-line tools and parses their output:

| Data | Source |
| --- | --- |
| Wi-Fi interface name | `networksetup -listallhardwareports` |
| Signal, channel, rate, security | `system_profiler SPAirPortDataType -json` |
| SSID, BSSID, IP, router | `ipconfig getsummary <if>`, falling back to `networksetup -getairportnetwork`, `ipconfig getifaddr` and `route -n get default` |
| Latency | `ping -c 3` |

The collectors live in [`internal/collect`](internal/collect). Each parser is unit-tested against captured sample output in [`internal/collect/testdata`](internal/collect/testdata), and the CLI tests run against the same samples, so no test depends on the machine it runs on.

## Build and run

You need Go. MyGo needs Go 1.27 or newer; with an older Go, `GOTOOLCHAIN=auto` downloads the right toolchain.

```bash
git clone https://github.com/zakiego/mac-wifi-disk.git
cd mac-wifi-disk

# parsers, CLI and headless UI tests
GOTOOLCHAIN=auto go vet ./... && GOTOOLCHAIN=auto go test ./...

# run with live reload while developing
GOTOOLCHAIN=auto go tool mygo dev

# build the .app and .dmg into build/darwin-arm64/
GOTOOLCHAIN=auto go tool mygo build -platform darwin/arm64
open build/darwin-arm64/mac-wifi-disk.app
```

Use `-platform darwin/universal` for a build that runs on both Apple silicon and Intel Macs.

The build is ad-hoc signed, not notarized. If macOS blocks a copy you downloaded, right-click the app and choose Open.

Set `MAC_WIFI_DISK_DEBUG=1` to log each refresh to stderr. `MAC_WIFI_DISK_SHOTS=<dir> go test -run TestWorstCase .` writes worst-case renders of the window as PNGs.

## Project layout

```
main.go                 window, menu bar and the background refresh loop
cli.go                  status, watch and help commands
menubar.go              the menu bar item and its menu
summary.go              text shared by the menu, the CLI and Copy Details
view.go, style.go       the window
*_test.go               headless UI tests (ui.NewTester), CLI tests, worst-case renders
internal/collect/       command runners and parsers, with tests and testdata
```
