SHELL := /bin/bash

.PHONY: help dev test build tidy clean install-deps install-wails frontend-install frontend-build wails-dev wails-build

help:
	@echo "Available targets:"
	@echo "  dev              - run Wails app in development mode"
	@echo "  test             - go test ./..."
	@echo "  build            - build Wails app for production"
	@echo "  tidy             - go mod tidy"
	@echo "  clean            - remove build artifacts"
	@echo "  install-deps     - install all dependencies"
	@echo "  install-wails    - install Wails CLI"
	@echo "  frontend-install - install frontend dependencies"
	@echo "  frontend-build   - build frontend only"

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
	"$$WAILS_BIN" build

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
