# DnSense (dnsense)

DNS stability testing, insight, and system DNS management app built with Go and Fyne.

## Features

- **DNS Performance Testing**: Concurrent testing of multiple DNS servers with detailed metrics (latency, jitter, success rate)
- **Smart Recommendations**: AI-powered scoring algorithm to recommend optimal DNS configurations
- **System Integration**: Direct macOS DNS configuration with backup/restore capabilities
- **Modern UI**: Beautiful glass-morphism inspired interface built with Fyne

## Requirements

- Go 1.22+
- macOS (for system DNS management)

## Installation

```bash
# Clone repository
git clone <repo-url>
cd dnsense

# Install dependencies
go mod download

# Build
make build
```

## Usage

### Run Development Version

```bash
make dev
```

### Build Binary

```bash
make build
# Binary will be in bin/dnsscout
```

### Package macOS App

```bash
# Install fyne CLI first
go install fyne.io/fyne/v2/cmd/fyne@latest

# Package
make package
```

### Run Tests

```bash
make test
```

## Features Overview

### Tests Tab

- Add/remove DNS servers
- Configure test parameters (rounds, timeout, concurrency)
- View real-time results with success rates and latency metrics
- Visual status indicators

### Analysis Tab

- Adjust scoring weights (latency, stability, locality)
- View top 3 recommendations with detailed reasoning
- One-click apply to system

### System DNS Tab

- View current network services and DNS configuration
- Apply recommended or custom DNS servers
- Create/restore configuration snapshots
- Requires administrator privileges

## Default DNS Servers

- 192.168.1.1 (Router)
- 223.5.5.5 (AliDNS)
- 119.29.29.29 (DNSPod)
- 1.1.1.1 (Cloudflare)
- 8.8.8.8 (Google)

## Test Domains

- apple.com
- cloudflare.com
- bilibili.com
- qq.com

## Configuration

Configuration is stored in `$XDG_CONFIG_HOME/dnsscout/` (default: `~/.config/dnsscout/`)

- `snapshot.json`: DNS configuration backups

## Architecture

```
cmd/dnsense/          # Main entry point
internal/
  config/             # Configuration management
  probe/              # DNS query and testing logic
  recommend/          # Scoring and recommendation algorithm
  systemdns/          # macOS system DNS integration
  ui/                 # Fyne UI components
```

## License

MIT

- internal/recommend: scoring and suggestions
- internal/systemdns: system DNS adapters
- internal/config: config management
