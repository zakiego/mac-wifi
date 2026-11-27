<img src="assets/icon.svg" width="64" height="64" alt="">

# mac-wifi

A small native macOS Wi-Fi monitor: a window, a menu bar item and a CLI. One Go binary, no cgo, no web view.

Website: https://mac-wifi.zakiego.com

## Install

```bash
curl -fsSL https://github.com/zakiego/mac-wifi/releases/latest/download/install.sh | sh
```

It downloads the latest release, checks its signature, installs `mac-wifi.app` in `/Applications` (or `~/Applications` when it can't write there) and opens it. Run it again to update. To remove the app:

```bash
curl -fsSL https://github.com/zakiego/mac-wifi/releases/latest/download/install.sh | sh -s -- --uninstall
```

To use the CLI, link the binary onto your `PATH`:

```bash
mkdir -p ~/.local/bin
ln -sf /Applications/mac-wifi.app/Contents/MacOS/mac-wifi ~/.local/bin/mac-wifi
```

The disk image (`.dmg`) is on the [releases page](https://github.com/zakiego/mac-wifi/releases) too. Both work on Apple silicon and Intel Macs.

## What it shows

Refreshed every 5 seconds, with latency checked every 15:

- Network name (SSID) and BSSID
- Signal: RSSI, noise and SNR, with a signal meter and a quality label (Excellent, Good, Fair, Poor)
- Channel, band (2.4, 5 or 6 GHz) and channel width
- Transmit rate, security and PHY mode
- Interface IP address and router IP
- Ping latency to the router and to 1.1.1.1

macOS hides the SSID and BSSID from apps without Location Services access, so the app asks for it on first launch. It only uses that access to read the network name, never your location. If you decline, the app shows "Hidden network" and "hidden by macOS" instead of failing. You can turn it on later in System Settings > Privacy & Security > Location Services. The `mac-wifi` CLI runs under your terminal's permission, so it still shows the name as hidden.

## Menu bar

The app adds a status item to the menu bar: signal bars plus the RSSI (for example `-71 dBm`). Its menu lists the same details, plus Show Window, Copy Details and Quit. Closing the window hides it, and the menu bar item or the Dock icon brings it back.

## CLI

The same binary works from the terminal:

```bash
mac-wifi status            # print the details and exit
mac-wifi status --json     # machine-readable
mac-wifi status --no-ping  # skip the latency checks
mac-wifi watch --every 5s  # one line per refresh until Ctrl-C
mac-wifi help
```

`status` exits with 1 when Wi-Fi can't be read. Without a command, the binary opens the window and the menu bar item.

## How it gets the data

No private APIs and no cgo. It runs the standard command-line tools and parses their output:

| Data | Source |
| --- | --- |
| Wi-Fi interface name | `networksetup -listallhardwareports` |
| Signal, channel, rate, security | `system_profiler SPAirPortDataType -json` |
| SSID, BSSID, IP, router | `ipconfig getsummary <if>`, falling back to `networksetup -getairportnetwork`, `ipconfig getifaddr` and `route -n get default` |
| Latency | `ping -c 3` |

The collectors live in [`internal/collect`](internal/collect). Each parser is unit-tested against captured sample output in [`internal/collect/testdata`](internal/collect/testdata), and the CLI tests run against the same samples, so no test depends on the machine it runs on.

## Build from source

You need Go 1.27 or newer. With an older Go, the Makefile sets `GOTOOLCHAIN=auto`, which downloads the right toolchain.

```bash
git clone https://github.com/zakiego/mac-wifi.git
cd mac-wifi

make test    # parsers, CLI and headless UI tests
make dev     # run with live reload
make build   # build the .app and .dmg into build/darwin-arm64/
open build/darwin-arm64/mac-wifi.app
```

The build is ad-hoc signed, not notarized. If macOS blocks a `.dmg` copy you downloaded in a browser, right-click the app and choose Open. The install script doesn't hit this, since `curl` sets no quarantine flag.

Set `MAC_WIFI_DEBUG=1` to log each refresh to stderr. `MAC_WIFI_SHOTS=<dir> go test -run TestWorstCase .` writes worst-case renders of the window as PNGs.

## Releasing

1. Bump `version` in `mygo.json` and add its section to `CHANGELOG.md`.
2. Run `make release`. It tests, builds for Apple silicon and Intel, signs the update archive and uploads everything, `install.sh` included, to a draft GitHub release.
3. Publish the draft. The install command always fetches the latest published release.

Signing needs the update key at `~/Library/Application Support/mygo/update-keys/mygo-update.key`. Keep a copy in a password manager: installs only accept archives signed with it.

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
