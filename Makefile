# The checks run in the toolchain images (stages "dev" and "frontend-dev" of the Dockerfile), so nothing but Docker is
# needed on the machine. RACE=0 leaves out the race detector where it cannot start (.agents/memory/checks.md).
RACE ?= 1
PKG ?= ./...
IMAGE := application-tracker-app
UI_IMAGE := application-tracker-frontend
RELEASE_IMAGE := application-tracker:local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
CACHE := $(HOME)/.cache/application-tracker

RUN = mkdir -p $(CACHE) && docker run --rm --user "$$(id -u):$$(id -g)" -e HOME=/tmp \
	-e GOMODCACHE=/cache/mod -e GOCACHE=/cache/build -e GOLANGCI_LINT_CACHE=/cache/lint \
	-v "$(CACHE):/cache" -v "$(CURDIR):/src" -w /src $(IMAGE)
RUN_UI = docker run --rm --user "$$(id -u):$$(id -g)" -e HOME=/tmp -v "$(CURDIR)/frontend:/src/frontend" $(UI_IMAGE)

.PHONY: image fmt lint test check ui-install ui-check build install backup update

image:
	docker build --target dev -t $(IMAGE) .
	docker build --target frontend-dev -t $(UI_IMAGE) .

fmt:
	$(RUN) golangci-lint fmt ./cmd/... ./internal/... ./deploy/...

lint:
	$(RUN) sh -c 'golangci-lint run $(PKG) && shellcheck deploy/*.sh && go mod tidy -diff'

# -count=1: a kept build cache must not answer for tests that did not run
test:
	$(RUN) go test -count=1 $(if $(filter-out 0,$(RACE)),-race) $(PKG)

check: lint test

ui-install:
	$(RUN_UI) npm ci

ui-check:
	$(RUN_UI) sh -c 'npx tsc --noEmit && npx oxlint src && npx prettier --check src && npx vitest run'

# The release image of this checkout
build:
	docker build --build-arg VERSION="$(VERSION)" -t $(RELEASE_IMAGE) .

# Installs this checkout instead of a published release
install: build
	TRACKER_IMAGE=$(RELEASE_IMAGE) sh deploy/install.sh

# Packs the data of the installed tracker into its folder backups/
backup:
	sh deploy/backup.sh

# Backs the installed tracker up and puts the latest release in place
update: backup
	mkdir -p $(CACHE)
	curl -fsSL -o $(CACHE)/install.sh https://github.com/bdumitrua/application-tracker/releases/latest/download/install.sh
	sh $(CACHE)/install.sh
