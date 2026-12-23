# The Go checks run in the toolchain image (stage "dev" of the Dockerfile), so nothing is installed on the machine.
# RACE=0 leaves out the race detector where it cannot start (.agents/memory/checks.md).
RACE ?= 1
PKG ?= ./...
IMAGE := application-tracker-go-app
CACHE := $(HOME)/.cache/application-tracker-go

RUN = mkdir -p $(CACHE) && docker run --rm --user "$$(id -u):$$(id -g)" -e HOME=/tmp \
	-e GOMODCACHE=/cache/mod -e GOCACHE=/cache/build -e GOLANGCI_LINT_CACHE=/cache/lint \
	-v "$(CACHE):/cache" -v "$(CURDIR):/src" -w /src $(IMAGE)

.PHONY: image fmt lint test check build

image:
	docker build --target dev -t $(IMAGE) .

fmt:
	$(RUN) golangci-lint fmt ./cmd/... ./internal/...

lint:
	$(RUN) golangci-lint run $(PKG)

test:
	$(RUN) go test $(if $(filter-out 0,$(RACE)),-race) $(PKG)

check: lint test
	$(RUN) go mod tidy -diff

build:
	cd frontend && npm run build
	CGO_ENABLED=0 go build -trimpath -o bin/tracker ./cmd/tracker
