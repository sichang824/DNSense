# Changelog

All notable changes to DNS Scout will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- DNS performance testing with concurrent queries
- Support for multiple DNS servers (Router, AliDNS, DNSPod, Cloudflare, Google)
- Real-time metrics: latency (avg, P50, P95), jitter, success rate, TCP fallback rate
- Smart recommendation engine with configurable weights (latency, stability, locality)
- Top 3 DNS server recommendations with detailed reasoning
- macOS system DNS integration
  - List network services and current DNS configuration
  - Apply DNS settings to network services
  - Create and restore DNS configuration snapshots
- Modern glass-morphism UI with Fyne
  - Tests tab: server management and testing
  - Analysis tab: recommendations and scoring
  - System DNS tab: system integration
- Custom theme with semi-transparent cards and status indicators
- TDD approach with comprehensive test coverage for core modules

### Technical

- Go 1.22+ with miekg/dns for native DNS queries
- Fyne v2 for cross-platform GUI
- Platform-specific system DNS adapters (macOS via networksetup/scutil)
- Modular architecture: probe, recommend, systemdns, ui, config

## [0.1.0] - 2025-11-02

### Added

- Initial MVP release
- Core DNS testing functionality
- Basic UI implementation
- macOS system DNS support
