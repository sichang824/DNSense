# DnSense (dnsense)

DNS stability testing, insight, and system DNS management app built with Go and Fyne.

- Desktop UI: Fyne v2
- Probing: miekg/dns
- Platforms: macOS first

## Make targets
- make dev / run: start the app
- make test: run unit tests
- make build: build binary into bin/
- make tidy: tidy go modules
- make package: package app (TBD)

## Structure
- cmd/dnsense: entrypoint
- internal/ui: Fyne UI
- internal/probe: probing and stats
- internal/recommend: scoring and suggestions
- internal/systemdns: system DNS adapters
- internal/config: config management
