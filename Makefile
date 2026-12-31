# The web UI is built into internal/ui/dist and embedded by `go build`.
# Without `make web` the binary works but serves a "UI not built" page.

.PHONY: all web build rendezvous desktop test test-web site site-test site-engines formal release clean

all: web build

web:
	cd web && npm ci && npm run build

build:
	go build -o kalka ./cmd/kalka
	go build -o kalka-plugin-gh ./cmd/kalka-plugin-gh
	go build -o kalka-plugin-jira ./cmd/kalka-plugin-jira

# The rendezvous server a team hosts (docs/rendezvous.md): its own binary,
# with nothing of the client.
rendezvous:
	go build -o kalka-rendezvous ./cmd/kalka-rendezvous

# The desktop shell for this host (cgo on macOS and Linux; Linux needs
# libgtk-4-dev and libwebkitgtk-6.0-dev). make release builds Kalka.app and
# the other desktop packages.
desktop:
	MACOSX_DEPLOYMENT_TARGET=11.0 go build -tags desktop,production -o kalka-desktop ./cmd/kalka-desktop

test: test-web
	go test -race ./...
	go test ./internal/blueprint/modelref

test-web:
	cd web && npm test

# The documentation site, in site/dist, and every link in it followed.
# SITE_REF is the tag or branch it describes.
SITE_REF ?= main
site:
	cd web && npm ci
	cd site && npm ci
	go run ./tools/site -ref "$(SITE_REF)"
	cd site && npm run build
	go run ./tools/site -check site/dist

# The built site in a browser: Google Chrome, or the program CHROME names.
site-test:
	cd site && npm test

# kalka view in the browser in the engines of the others too. It downloads
# them: Firefox, and WebKit, which is Safari's.
site-engines:
	cd site && npx playwright install --with-deps firefox webkit
	cd site && BROWSERS="chromium firefox webkit" node test/engines.mjs

# The Alloy checks of docs/core-model.md: needs Java and the Alloy jar
# (formal/README.md), so it is no part of make test.
formal:
	go run ./tools/formal

# Every artifact this host can build, in dist/: make release VERSION=0.2.0
# Signing settings: see tools/release/signing.go (unsigned without them).
release: web
	@test -n "$(VERSION)" || (echo "usage: make release VERSION=x.y.z" && exit 2)
	go run ./tools/release -version $(VERSION)

clean:
	rm -rf kalka kalka-desktop kalka-plugin-gh kalka-plugin-jira kalka-rendezvous internal/ui/dist/assets internal/ui/dist/index.html
