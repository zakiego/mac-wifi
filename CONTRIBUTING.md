# Contributing

Thanks for looking. mac-wifi is a personal project with one maintainer, so small, focused pull requests get reviewed fastest. For anything bigger than a bug fix, open an issue first so we can agree on the approach.

## Setup

- The app and the CLI: the Go package at the repo root (MyGo, no cgo, no web view).
- `internal/collect`: the command runners and parsers, with captured output in `testdata`.
- `apps/site`: the website and docs (Next.js, Fumadocs).

You need macOS and Go (the version in `go.mod`; the Makefile sets `GOTOOLCHAIN=auto`). The site needs Node 24 and pnpm (the version in `package.json`).

```bash
make dev          # the app with live reload
pnpm install
pnpm dev:site     # the site at http://localhost:4897
```

## Before you open a PR

```bash
make test         # go vet and go test: parsers, CLI and headless UI tests
pnpm --filter @mac-wifi/site typecheck
pnpm --filter @mac-wifi/site test
pnpm --filter @mac-wifi/site build
```

CI runs the same checks.

## Conventions

- Commits, branches, pull requests and changelog entries follow [docs/style/git.md](docs/style/git.md). In short: [Conventional Commits](https://www.conventionalcommits.org), one logical change per commit, and a change someone using mac-wifi would notice adds one line under `## Unreleased` in `apps/site/content/docs/changelog.mdx`.
- Text follows [docs/style/writing.md](docs/style/writing.md), code follows [docs/style/code.md](docs/style/code.md), and anything visible follows [docs/style/ui.md](docs/style/ui.md). `bash scripts/check-style.sh` checks the writing rules.
- Add or update tests for behavior changes. A new parser gets captured sample output in `internal/collect/testdata`, with network names, addresses and hardware addresses replaced by made-up ones.
- If a change touches what the app shows, the CLI or where the data comes from, update the docs in `apps/site/content/docs` in the same PR.
- Don't put real names, network names, phone numbers, emails or tokens in tests, fixtures or docs. Use placeholders that are plainly made up.

`AGENTS.md` has the full set of conventions.

## Security

Found a vulnerability? Don't open an issue or a pull request. Follow [SECURITY.md](SECURITY.md).

## Code of conduct

Taking part means following the [code of conduct](CODE_OF_CONDUCT.md).

## License

By contributing, you agree your work is released under the [MIT License](LICENSE).
