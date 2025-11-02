SHELL := /bin/bash

.PHONY: help dev run test build tidy package

help:
	@echo "Available targets:"
	@echo "  dev      - run app (alias of run)"
	@echo "  run      - go run cmd/dnsense/main.go"
	@echo "  test     - go test ./..."
	@echo "  build    - build binary to bin/dnsense"
	@echo "  tidy     - go mod tidy"
	@echo "  package  - package app (placeholder)"

dev: run

run:
	go run ./cmd/dnsense

test:
	go test -v ./...

build:
	mkdir -p bin
	go build -o bin/dnsense ./cmd/dnsense

tidy:
	go mod tidy

package:
	@echo "Packaging with fyne to be added"
