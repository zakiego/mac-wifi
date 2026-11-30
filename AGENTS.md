# AGENTS.md

mac-wifi: a small native macOS Wi-Fi monitor. A window, a menu bar item and a CLI show live signal, channel, speed and latency. One Go binary built with MyGo, no cgo, no web view. `README.md` is the source of truth for scope and behavior. Read the section you're working on before writing code.

## Layout

```
*.go                    the app: window, menu bar, CLI and the refresh loop (MyGo)
internal/collect/       command runners and parsers, with captured output in testdata/
internal/wifiname/      the Swift native module that reads the network name with Location access
apps/site               the website and docs (Next.js, Fumadocs)
site/, og/              the old static landing page, still live until the domain moves to apps/site
scripts/                the style check and the release script
docs/style/             the shared writing, code, ui and git rules
```

## Rules

- No private APIs. Data comes from the standard macOS tools, parsed in `internal/collect` (`README.md`, "How it gets the data").
- Every parser is tested against captured output in `internal/collect/testdata`, so no test depends on the machine. Network names, addresses and hardware addresses in testdata are made up or `<redacted>`.
- Location Services is only used to read the network name. Without it the app shows "Hidden network" instead of failing (`README.md`).
- The app's version also lives in `mygo.json`, and `CHANGELOG.md` holds the release notes the updater shows. Only the release PR moves them (`mac-wifi-release`).
- A change to what the app shows, the CLI or a data source updates `apps/site/content/docs` and `README.md` in the same PR (`CONTRIBUTING.md`).

## Commands

```bash
make test                                 # go vet and go test: parsers, CLI and headless UI tests
make dev                                  # the app with live reload
make build                                # .app and .dmg in build/darwin-arm64/
pnpm install                              # site dependencies
pnpm dev:site                             # site at http://localhost:4897
pnpm --filter @mac-wifi/site typecheck
pnpm --filter @mac-wifi/site test
pnpm --filter @mac-wifi/site build
bash scripts/check-style.sh               # writing rules (pnpm check:style)
bash scripts/check-style.test.sh          # the style check's self-test
node scripts/release.ts check             # changelog and version agree
node scripts/release.ts suggest           # the next bump, read from Unreleased
```

CI (`.github/workflows/ci.yml`) runs the Go, site and style checks on every push and PR. `release.yml` builds and publishes the app when a `v*` tag is pushed.

In T3, `t3.json` declares Setup Worktree, Clean Worktree, App dev, Site dev, Test and Typecheck. Import the actions in Settings > Projects > Actions.

## Versions and changelog

- SemVer. The version lives only in the root `package.json` `"version"`. It is `0.0.0` until the first release, which is `0.1.0`.
- The changelog is `apps/site/content/docs/changelog.mdx` (https://mac-wifi.zakiego.com/docs/changelog). Every user-visible PR adds one short line under `## Unreleased` in the same PR, ending with its PR link once the PR is open. `node scripts/release.ts check` fails when the changelog and the version disagree.
- A release is a PR from `release/vX.Y.Z`, opened with `node scripts/release.ts open <bump>`. Merging it is the maintainer's yes, and `node scripts/release.ts tag-merged` tags it after. Other PRs never bump the version. Never bump it by hand.
- `docs/style/git.md` has the full rules.

In this repo, MyGo also needs the version in `mygo.json`, and the updater shows `CHANGELOG.md` as release notes. The release PR syncs both (`mac-wifi-release`). mac-wifi released 0.1.0 and 0.2.0 before this changelog existed.

## Style

- `docs/style/writing.md`: every piece of text. `bash scripts/check-style.sh` checks it.
- `docs/style/code.md`: every code change.
- `docs/style/ui.md`: the public site's shared look.
- `docs/style/git.md`: branches, commits, pull requests, changelog entries and releases.
- `PRODUCT.md`, `DESIGN.md`, `docs/site-contract.md`: what is specific to this product.

In this repo:

- The product name is lowercase, `mac-wifi`, even at the start of a sentence.
- The MyGo skills in `.agents/skills/mygo-*` come from MyGo. Don't edit them here.

## Skills

Repo workflows live in `.agents/skills/` (`.claude/skills` links there). Use them instead of improvising:

- `mac-wifi-changelog`: add an Unreleased entry for a user-visible change.
- `mac-wifi-release`: tag the merged release, open the next release PR.
- `mac-wifi-pr`: checks and conventions before opening a PR against `main`.
- `mygo-maintenance`, `mygo-native-modules`: MyGo's own guides for the app and the Swift module.
