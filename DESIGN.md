# mac-wifi design

Where the design rules live:

- `docs/style/ui.md`: the look this site shares with the maintainer's other projects (tokens, type, header, footer, buttons, the landing page's section order).
- `docs/site-contract.md`: what is specific to this product's landing page and docs.
- `PRODUCT.md`: who it's for and the facts the UI must not contradict.

This file records design calls about mac-wifi as they're made. A rule that would hold for any project doesn't belong here.

## Decisions

- 2026-11-28, Wi-Fi screen look. Variants: 1 Grouped (macOS Settings-style raised cards and grouped rows), 2 Gauge (one big signal arc, details as tiles), 3 Live (signal history chart first, details in one list). Kept: Grouped. Picked by Claude, not Zaki: he said to go on without naming one, so the variant closest to TASTE.md was kept.
- 2026-11-28, scope: the app is Wi-Fi only. Zaki: "Just wifi bro, not disk", "disk already in another t3 project". The Disk tab, volume list and folder scan were removed.
- 2026-11-28, surfaces: Zaki asked for more than a flat window ("Make it more beautiful bro :) why you so.... flat"). Use raised surfaces on a tinted page: a shadow in light mode, a hairline in dark mode, never both.
- 2026-11-30, public site. The landing page was rebuilt in `apps/site` (Next.js and Fumadocs, per `docs/style/ui.md`), keeping the window, menu bar and terminal stage as its hero. Its mark is the menu bar item's four bars, since the app icon's violet doesn't fit the shared tokens. The old page in `site/` stays live until the domain moves.
