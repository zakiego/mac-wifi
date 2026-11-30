# mac-wifi

A small native macOS Wi-Fi monitor: a window, a menu bar item and a CLI. One Go binary, no cgo, no web view.

## Users

Mac users who want to know how good their Wi-Fi really is, and where in the house it drops. Some live in the terminal and want `mac-wifi status --json` for scripts.

## Surfaces

- Window: the network, signal, connection and latency, refreshed every 5 seconds.
- Menu bar item: signal bars plus the RSSI, with a menu of the details, Show Window, Copy Details and Quit.
- CLI: `mac-wifi status`, `status --json`, `status --no-ping`, `watch --every 5s` and `help`.
- Public site (`apps/site`): the landing page at `/` and the docs under `/docs`. See `docs/site-contract.md`. Until the domain moves, `site/` still serves the old landing page.

## Product truth

- Refreshed every 5 seconds, with latency checked every 15.
- Quality labels follow the RSSI: Excellent from -55 dBm, Good from -67, Fair from -75, Poor below that.
- No private APIs and no cgo. It runs `networksetup`, `system_profiler`, `ipconfig`, `route` and `ping` and parses their output.
- macOS hides the SSID and BSSID from apps without Location Services access. The app asks for it on first launch, only uses it to read the network name, and shows "Hidden network" without it.
- Wi-Fi only. Disk usage lives in a separate app.
- The app is ad-hoc signed, not notarized. Updates are signed with the release key and checked before they install.

## Visual authority

The app follows `DESIGN.md` ("Grouped" rows on raised surfaces). The public site follows `docs/style/ui.md`.
