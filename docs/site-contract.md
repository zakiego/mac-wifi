# mac-wifi site: design contract

The contract for `apps/site`: the landing page and the docs. Written before building, and the finish gate checks against it. The shared look is in `docs/style/ui.md`. This file only holds what is specific to mac-wifi.

## Audience and task

Mac users who want to know how good their Wi-Fi really is, some of them in the terminal.

Primary task: see in one screen that it shows the signal in three places, then install it with one line.

## Category default and its opposite

- Default: a "network analyzer" product page with a radar sweep, a speed gauge and a pricing table.
- Predictable opposite: a README rendered as a page.
- Neither. The hero shows the real window, the menu bar item and `mac-wifi watch` reading one signal as it drifts.

## Landing page shape

The section order is the one in `docs/style/ui.md`. For mac-wifi:

- Hero: the headline "See how good your Mac's Wi-Fi really is", the sentence "Live signal, channel, speed and latency in a window, the menu bar and your terminal", a primary pill to `/docs` and a secondary pill to the latest release, then the stage: a menu bar, the window screenshot and a terminal running `watch`.
- Middle: "Three places to look" (Window, Menu bar and Terminal cards to their docs pages), "One line to install" (the install command with a copy button, linking `/docs`), "No private APIs" (the three tools it reads, linking `/docs/how-it-works`).
- Closing: "Find the weak spot in your house", with pills to `/docs` and the latest release.

## Content rules

- Facts only: the rows the app really shows, the commands it really runs and the thresholds in `internal/collect/wifi.go`. No invented users, speeds or prices.
- No real network names, BSSIDs or addresses. The window screenshot and the demo use made-up values (`Studio 5G`, private addresses).

## Look

Follows `docs/style/ui.md`, dark only. Specific to mac-wifi:

- The mark is the menu bar item's four signal bars, in text color.
- The stage is a dotted desktop with a menu bar strip, the window and a terminal. Status colors appear only on the quality label in the terminal.

## Docs

- Dark only, like the landing, with the landing's palette (`apps/site/app/globals.css`).
- Pages: Quick start, What it shows, Menu bar, CLI, How it gets the data, Changelog.

## States and sizes

Static page, so no loading or error states. Works at 390, 768, 1024 and 1440 wide. On a phone the copy comes first, and the window and terminal stack inside the stage. With reduced motion the signal holds still.
