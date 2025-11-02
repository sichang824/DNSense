SHELL := /bin/bash

.PHONY: help dev test build tidy clean install-deps install-wails frontend-install frontend-build wails-dev wails-build package package-all package-macos package-windows package-linux icon-macos

help:
	@echo "Available targets:"
	@echo "  dev              - run Wails app in development mode"
	@echo "  test             - go test ./..."
	@echo "  build            - build Wails app for production"
	@echo "  package          - build for all default platforms"
	@echo "  package-macos    - build for macOS (universal)"
	@echo "  package-windows  - build for Windows (amd64)"
	@echo "  package-linux    - build for Linux (amd64, arm64)"
	@echo "  tidy             - go mod tidy"
	@echo "  clean            - remove build artifacts"
	@echo "  install-deps     - install all dependencies"
	@echo "  install-wails    - install Wails CLI"
	@echo "  frontend-install - install frontend dependencies"
	@echo "  frontend-build   - build frontend only"
	@echo "  icon-macos       - generate .icns from cmd/dnsense/Icon.png"

# Default platforms for cross-platform packaging (override as needed)
PACKAGE_PLATFORMS ?= darwin/universal,windows/amd64,linux/amd64,linux/arm64
dev: wails-dev

wails-dev:
	@WAILS_BIN="$$(command -v wails || true)"; \
	if [ -z "$$WAILS_BIN" ]; then \
		for p in "$$(go env GOBIN 2>/dev/null)/wails" "$$(go env GOPATH 2>/dev/null)/bin/wails" "$$HOME/go/bin/wails"; do \
			if [ -x "$$p" ]; then WAILS_BIN="$$p"; break; fi; \
		done; \
	fi; \
	if [ -z "$$WAILS_BIN" ]; then echo "Wails CLI not found. Run 'make install-wails' first."; exit 1; fi; \
	"$$WAILS_BIN" dev

test:
	go test -v ./...

build: wails-build

wails-build:
	@WAILS_BIN="$$(command -v wails || true)"; \
	if [ -z "$$WAILS_BIN" ]; then \
		for p in "$$(go env GOBIN 2>/dev/null)/wails" "$$(go env GOPATH 2>/dev/null)/bin/wails" "$$HOME/go/bin/wails"; do \
			if [ -x "$$p" ]; then WAILS_BIN="$$p"; break; fi; \
		done; \
	fi; \
	if [ -z "$$WAILS_BIN" ]; then echo "Wails CLI not found. Run 'make install-wails' first."; exit 1; fi; \
	"$$WAILS_BIN" build -clean

tidy:
	go mod tidy

clean:
	rm -rf build/
	rm -rf frontend/dist/
	rm -rf frontend/node_modules/

install-wails:
	@echo "Installing Wails CLI..."
	go install github.com/wailsapp/wails/v2/cmd/wails@latest
	@echo "Verifying installation..."
	@if command -v wails >/dev/null 2>&1; then \
		wails version; \
	else \
		SUGGEST_DIR=""; \
		GOBIN_DIR="$$(go env GOBIN)"; \
		GOPATH_DIR="$$(go env GOPATH)"; \
		if [ -n "$$GOBIN_DIR" ]; then SUGGEST_DIR="$$GOBIN_DIR"; \
		elif [ -n "$$GOPATH_DIR" ]; then SUGGEST_DIR="$$GOPATH_DIR/bin"; \
		else SUGGEST_DIR="$$HOME/go/bin"; fi; \
		echo "Warning: wails not in PATH. Add $$SUGGEST_DIR to PATH"; \
	fi

frontend-install:
	@echo "Installing frontend dependencies..."
	cd frontend && npm install

frontend-build:
	@echo "Building frontend..."
	cd frontend && npm run build

install-deps: tidy install-wails frontend-install
	@echo "All dependencies installed successfully!"

# Generate macOS .icns from PNG
icon-macos:
	@echo "Generating macOS .icns from cmd/dnsense/Icon.png...";
	rm -rf build/icons.iconset;
	mkdir -p build/icons.iconset;
	sips -z 16 16 cmd/dnsense/Icon.png --out build/icons.iconset/icon_16x16.png;
	sips -z 32 32 cmd/dnsense/Icon.png --out build/icons.iconset/icon_16x16@2x.png;
	sips -z 32 32 cmd/dnsense/Icon.png --out build/icons.iconset/icon_32x32.png;
	sips -z 64 64 cmd/dnsense/Icon.png --out build/icons.iconset/icon_32x32@2x.png;
	sips -z 128 128 cmd/dnsense/Icon.png --out build/icons.iconset/icon_128x128.png;
	sips -z 256 256 cmd/dnsense/Icon.png --out build/icons.iconset/icon_128x128@2x.png;
	sips -z 256 256 cmd/dnsense/Icon.png --out build/icons.iconset/icon_256x256.png;
	sips -z 512 512 cmd/dnsense/Icon.png --out build/icons.iconset/icon_256x256@2x.png;
	sips -z 512 512 cmd/dnsense/Icon.png --out build/icons.iconset/icon_512x512.png;
	sips -z 1024 1024 cmd/dnsense/Icon.png --out build/icons.iconset/icon_512x512@2x.png;
	iconutil -c icns build/icons.iconset -o cmd/dnsense/Icon.icns;
	@echo "Created cmd/dnsense/Icon.icns"

package: package-all

package-all:
	@WAILS_BIN="$$(command -v wails || true)"; \
	if [ -z "$$WAILS_BIN" ]; then \
		for p in "$$(go env GOBIN 2>/dev/null)/wails" "$$(go env GOPATH 2>/dev/null)/bin/wails" "$$HOME/go/bin/wails"; do \
			if [ -x "$$p" ]; then WAILS_BIN="$$p"; break; fi; \
		done; \
	fi; \
	if [ -z "$$WAILS_BIN" ]; then echo "Wails CLI not found. Run 'make install-wails' first."; exit 1; fi; \
	"$$WAILS_BIN" build -clean -platform $(PACKAGE_PLATFORMS)

package-macos: icon-macos
	@WAILS_BIN="$$(command -v wails || true)"; \
	if [ -z "$$WAILS_BIN" ]; then \
		for p in "$$(go env GOBIN 2>/dev/null)/wails" "$$(go env GOPATH 2>/dev/null)/bin/wails" "$$HOME/go/bin/wails"; do \
			if [ -x "$$p" ]; then WAILS_BIN="$$p"; break; fi; \
		done; \
	fi; \
	if [ -z "$$WAILS_BIN" ]; then echo "Wails CLI not found. Run 'make install-wails' first."; exit 1; fi; \
	"$$WAILS_BIN" build -clean -platform darwin/universal; \
	cp -f cmd/dnsense/Icon.icns build/bin/dnsense.app/Contents/Resources/iconfile.icns || true; \
	/usr/libexec/PlistBuddy -c "Print :CFBundleIconFile" build/bin/dnsense.app/Contents/Info.plist >/dev/null 2>&1 || true; \
	echo "macOS icon replaced with cmd/dnsense/Icon.icns"

package-windows:
	@WAILS_BIN="$$(command -v wails || true)"; \
	if [ -z "$$WAILS_BIN" ]; then \
		for p in "$$(go env GOBIN 2>/dev/null)/wails" "$$(go env GOPATH 2>/dev/null)/bin/wails" "$$HOME/go/bin/wails"; do \
			if [ -x "$$p" ]; then WAILS_BIN="$$p"; break; fi; \
		done; \
	fi; \
	if [ -z "$$WAILS_BIN" ]; then echo "Wails CLI not found. Run 'make install-wails' first."; exit 1; fi; \
	"$$WAILS_BIN" build -clean -platform windows/amd64

package-linux:
	@WAILS_BIN="$$(command -v wails || true)"; \
	if [ -z "$$WAILS_BIN" ]; then \
		for p in "$$(go env GOBIN 2>/dev/null)/wails" "$$(go env GOPATH 2>/dev/null)/bin/wails" "$$HOME/go/bin/wails"; do \
			if [ -x "$$p" ]; then WAILS_BIN="$$p"; break; fi; \
		done; \
	fi; \
	if [ -z "$$WAILS_BIN" ]; then echo "Wails CLI not found. Run 'make install-wails' first."; exit 1; fi; \
	"$$WAILS_BIN" build -clean -platform linux/amd64,linux/arm64
