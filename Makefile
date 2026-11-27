GO := GOTOOLCHAIN=auto go
UPDATE_KEY := $(HOME)/Library/Application Support/mygo/update-keys/mygo-update.key

.PHONY: test dev build release

# Parsers, CLI and headless UI tests.
test:
	$(GO) vet ./...
	$(GO) test ./...

# Run with live reload.
dev:
	$(GO) tool mygo dev

# Build the .app and .dmg into build/darwin-arm64/.
build:
	$(GO) tool mygo build -platform darwin/arm64

# Build for Apple silicon and Intel, sign the update archive, and upload
# everything (install.sh included) to a draft GitHub release of the
# version in mygo.json. Needs gh signed in and the update key.
release: test
	MYGO_UPDATER_PRIVATE_KEY="$$(cat "$(UPDATE_KEY)")" $(GO) tool mygo build -platform darwin/universal -upload
