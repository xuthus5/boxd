BUILD_TAGS ?= with_utls,with_quic
MODULE := github.com/xuthus5/boxd
GOEXE := $(shell go env GOEXE)
GO_PACKAGES := $(shell go list ./... | grep -v '/node_modules/')
VERSION ?= 0.1.0
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)

DESKTOP_BIN := bin/boxd-desktop$(GOEXE)
DESKTOP_VERSION ?= 0.1.0
DESKTOP_DATA_DIR ?= ./tmp-desktop-data
DESKTOP_ARGS ?=
DESKTOP_PLATFORM_LDFLAGS := $(if $(filter windows,$(shell go env GOOS)),-H=windowsgui)
WINRES_ICON := resources/icon.png
WINRES_SYSO := cmd/boxd-desktop/rsrc_windows_amd64.syso
WINRES_ICO := cmd/boxd-desktop/rsrc_windows_amd64.ico

.PHONY: build build-desktop package-desktop run-desktop test race vet fmt fmt-check engine-version winres ci

build:
	go build -trimpath -tags "$(BUILD_TAGS)" -ldflags "$(LDFLAGS)" -o bin/boxd$(GOEXE) ./cmd/boxd

winres:
	go run ./cmd/boxd-winres -icon $(WINRES_ICON) -ico $(WINRES_ICO) -arch amd64 -version "$(VERSION)" -out $(WINRES_SYSO)

build-desktop: winres
	go build -trimpath -tags "$(BUILD_TAGS)" -ldflags "$(LDFLAGS) $(DESKTOP_PLATFORM_LDFLAGS)" -o $(DESKTOP_BIN) ./cmd/boxd-desktop

package-desktop:
	scripts/update-notes.sh "$(DESKTOP_VERSION)"
	GOFLAGS="-tags=$(BUILD_TAGS)" go tool mygo build -version "$(DESKTOP_VERSION)"

run-desktop: build-desktop
	@echo "starting $(DESKTOP_BIN) ($(shell go env GOOS)/$(shell go env GOARCH))"
	@$(DESKTOP_BIN) -data-dir "$(DESKTOP_DATA_DIR)" $(DESKTOP_ARGS)

test:
	go test -tags "$(BUILD_TAGS)" $(GO_PACKAGES)

race:
	go test -race -tags "$(BUILD_TAGS)" $(GO_PACKAGES)

vet:
	go vet -tags "$(BUILD_TAGS)" $(GO_PACKAGES)

fmt:
	gofmt -w cmd control internal kernel

fmt-check:
	@unformatted="$$(gofmt -l cmd control internal kernel webfiles.go)"; \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt required for:"; echo "$$unformatted"; exit 1; \
	fi

engine-version:
	go test ./internal/driver/singbox -count=1

ci: fmt-check vet test build
