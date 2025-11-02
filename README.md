<div align="center">

<img src="./cmd/dnsense/Icon.png" alt="DNSense Logo" width="160" />

<h1>DNSense (dnsense)</h1>

<p>
DNS stability testing, insights, and system DNS management app built with Go (Wails) + React/Vite.
</p>

</div>

## Features

- **DNS Performance Testing**: Concurrent tests across multiple DNS servers with metrics (latency, jitter, success rate)
- **Smart Recommendations**: Weighted scoring to suggest optimal DNS configurations
- **System Integration (macOS)**: Apply DNS to network services, snapshot/restore
- **Modern UI**: Rendered via system WebView (Wails) with React + TailwindCSS

## UI Preview

![Tests](./docs/Snipaste_2025-11-02_21-21-30.png)

![Analysis](./docs/Snipaste_2025-11-02_21-21-41.png)

![System DNS](./docs/Snipaste_2025-11-02_21-21-50.png)

## Requirements

- Go 1.22+
- Node.js 18+
- Wails v2 CLI (`go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- macOS for system DNS management (Linux/Windows can run tests/UI without system changes)

## Installation

```bash
# Clone repository
git clone <repo-url>
cd dnsense

# Install all deps (Go + frontend + Wails CLI)
make install-deps
```

## Development

```bash
# Start Wails in dev mode (auto-runs Vite dev server with HMR)
make dev
```

- Hot reload for the React UI is enabled.
- Open DevTools from the app menu (platform-specific) if needed.

## Build

```bash
make build
# Outputs production bundles under build/
# - macOS: build/bin/DNSense and an .app bundle
```

## Tests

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

### System DNS Tab (macOS)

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

Configuration is stored in `$XDG_CONFIG_HOME/dnsense/` (default: `~/.config/dnsense/`)

- `snapshot.json`: DNS configuration backups

## Architecture

```
main.go               # Wails entry (system WebView)
frontend/             # React + Vite + TailwindCSS UI
internal/
  app/                # Wails-bound Go APIs consumed by frontend
  config/             # Configuration management
  probe/              # DNS query and testing logic
  recommend/          # Scoring and recommendation algorithm
  systemdns/          # macOS system DNS integration & snapshots
  ui/                 # (legacy) Fyne UI components
```

## License

MIT License — see [LICENSE](./LICENSE)
