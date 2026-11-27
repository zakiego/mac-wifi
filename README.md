<img src="assets/icon.svg" width="64" height="64" alt="">

# mac-wifi-disk

A small native macOS utility that shows your Wi-Fi connection and disk usage in one window. It's written in Go with [MyGo](https://mygo.run) (native UI, no web view, no cgo).

## What it shows

**Wi-Fi tab**, refreshed every 5 seconds:

- Network name (SSID) and BSSID
- Signal: RSSI, noise and SNR, with a signal-strength meter
- Channel, band (2.4, 5 or 6 GHz) and channel width
- PHY mode, security and transmit rate (with MCS index)
- Interface IP address and router IP
- Ping latency to the router and to 1.1.1.1, every 15 seconds

macOS hides the SSID and BSSID from apps that don't have Location Services access. When that happens the app says "hidden by macOS" instead of failing. To see the real names, allow the app in System Settings > Privacy & Security > Location Services.

**Disk tab**:

- Every local volume with used, free and total space and a usage bar. APFS volumes that share a container are shown once, since they share the same free space. Refreshed every 30 seconds.
- A Scan button that finds the 20 biggest folders in your home folder, up to two levels deep (so `~/Library` and `~/Library/Caches` can both show up). The scan runs in the background with a progress bar, can be cancelled, and is read-only. It never moves or deletes anything, doesn't follow symlinks, and doesn't cross into other mounted volumes. Sizes count allocated blocks, so sparse files like VM disk images count what they really use.

macOS may ask for permission the first time the scan reaches folders like Documents, Desktop or Downloads. Folders you don't allow are skipped.

## How it gets the data

No private APIs and no cgo. It runs the standard command-line tools and parses their output:

| Data | Source |
| --- | --- |
| Wi-Fi interface name | `networksetup -listallhardwareports` |
| Signal, channel, rate, security | `system_profiler SPAirPortDataType -json` |
| SSID, BSSID, IP, router | `ipconfig getsummary <if>`, falling back to `networksetup -getairportnetwork`, `ipconfig getifaddr` and `route -n get default` |
| Latency | `ping -c 3` |
| Volumes | `df -kP` |
| Folder sizes | a read-only walk of the home folder in Go |

The collectors live in [`internal/collect`](internal/collect). Each parser is unit-tested against captured sample output in [`internal/collect/testdata`](internal/collect/testdata), so the tests don't depend on the machine they run on.

## Build and run

You need Go. MyGo needs Go 1.27 or newer; with an older Go, `GOTOOLCHAIN=auto` downloads the right toolchain.

```bash
git clone https://github.com/zakiego/mac-wifi-disk.git
cd mac-wifi-disk

# run the tests (parsers plus headless UI tests)
GOTOOLCHAIN=auto go vet ./... && GOTOOLCHAIN=auto go test ./...

# run with live reload while developing
GOTOOLCHAIN=auto go tool mygo dev

# build the .app and .dmg into build/darwin-arm64/
GOTOOLCHAIN=auto go tool mygo build -platform darwin/arm64
open build/darwin-arm64/mac-wifi-disk.app
```

Use `-platform darwin/universal` for a build that runs on both Apple silicon and Intel Macs.

The build is ad-hoc signed, not notarized. If macOS blocks a copy you downloaded, right-click the app and choose Open.

To see each refresh logged in the terminal, run the binary inside the bundle with `MAC_WIFI_DISK_DEBUG=1`:

```bash
MAC_WIFI_DISK_DEBUG=1 build/darwin-arm64/mac-wifi-disk.app/Contents/MacOS/mac-wifi-disk
```

## Project layout

```
main.go                 window setup and the background refresh loops
app.go                  app state, scan start/cancel, formatting
view.go                 the Wi-Fi and Disk tabs
main_test.go            headless UI tests (ui.NewTester)
internal/collect/       command runners and parsers, with tests and testdata
mygo.json               app name, identifier and version
resources/icon.png      app icon
```
