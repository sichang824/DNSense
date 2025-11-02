SHELL := /bin/bash

.PHONY: help dev run test build tidy package clean

# Resolve fyne CLI path: prefer PATH, fallback to GOBIN and GOPATH/bin
FYNE_BIN := $(shell \
	if command -v fyne >/dev/null 2>&1; then command -v fyne; \
	elif [ -x "$$(go env GOBIN)/fyne" ]; then echo "$$(go env GOBIN)/fyne"; \
	elif [ -x "$$(go env GOPATH)/bin/fyne" ]; then echo "$$(go env GOPATH)/bin/fyne"; \
	else echo ""; fi)

# Optional icon: prefer ./Icon.png, fallback to ./cmd/dnsense/Icon.png (use absolute path)
ICON_FILE := $(if $(wildcard ./Icon.png),./Icon.png,$(if $(wildcard ./cmd/dnsense/Icon.png),./cmd/dnsense/Icon.png,))
ICON_FILE_ABS := $(if $(ICON_FILE),$(abspath $(ICON_FILE)),)
ICON_FLAG := $(if $(ICON_FILE_ABS),-icon $(ICON_FILE_ABS),)

help:
	@echo "Available targets:"
	@echo "  dev      - run app (alias of run)"
	@echo "  run      - go run cmd/dnsense/main.go"
	@echo "  test     - go test ./..."
	@echo "  build    - build binary to bin/dnsscout"
	@echo "  tidy     - go mod tidy"
	@echo "  package  - package macOS app bundle"
	@echo "  clean    - remove build artifacts"

dev: run

run:
	go run ./cmd/dnsense

test:
	go test -v ./...

build:
	mkdir -p bin
	go build -o bin/dnsscout ./cmd/dnsense

tidy:
	go mod tidy

package: build
	@echo "Packaging macOS app bundle..."
	@[ -n "$(FYNE_BIN)" ] || { echo "fyne CLI not found. Install with:"; echo "  go install fyne.io/tools/cmd/fyne@latest"; echo "  # or: GOBIN=/opt/homebrew/bin go install fyne.io/tools/cmd/fyne@latest"; exit 1; }
	$(FYNE_BIN) package -os darwin $(ICON_FLAG) -name "DNS Scout" -src ./cmd/dnsense

clean:
	rm -rf bin/
	rm -rf *.app
	rm -f dnsscout
