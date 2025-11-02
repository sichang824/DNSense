package app

import (
	"context"
    "dnsense/internal/config"
	"dnsense/internal/probe"
	"dnsense/internal/recommend"
	"dnsense/internal/systemdns"
	"fmt"
	"log"
	"time"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// Startup is called when the app starts
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	log.Println("DNSense application started")
}

// TestConfig represents test configuration
type TestConfig struct {
	Servers []probe.DNSServer `json:"servers"`
	Domains []string          `json:"domains"`
	Rounds  int               `json:"rounds"`
	Timeout int               `json:"timeout"` // milliseconds
}

// RunDNSTest executes DNS tests and returns aggregated results
func (a *App) RunDNSTest(config TestConfig) (map[string]probe.ServerStats, error) {
	log.Printf("Running DNS test with %d servers, %d domains, %d rounds",
		len(config.Servers), len(config.Domains), config.Rounds)

	timeout := time.Duration(config.Timeout) * time.Millisecond

	// Run batch query
	results := probe.BatchQuery(config.Servers, config.Domains, "A", timeout, config.Rounds)

	// Aggregate by server
	stats := probe.AggregateByServer(results)

	log.Printf("Test completed: %d server results", len(stats))
	return stats, nil
}

// GetRecommendations returns DNS recommendations based on test results
func (a *App) GetRecommendations(statsMap map[string]probe.ServerStats, latencyWeight, stabilityWeight, localityWeight float64) ([]recommend.ScoredServer, error) {
	log.Printf("Generating recommendations for %d servers", len(statsMap))

	// Convert map to slice
	stats := make([]probe.ServerStats, 0, len(statsMap))
	for _, s := range statsMap {
		stats = append(stats, s)
	}

	// Create weights
	weights := recommend.Weights{
		Latency:   latencyWeight,
		Stability: stabilityWeight,
		Locality:  localityWeight,
	}

	// Get top 3 recommendations
	recommendations := recommend.GetTopRecommendations(stats, weights, 3)

	log.Printf("Generated %d recommendations", len(recommendations))
	return recommendations, nil
}

// GetSystemDNS returns current system DNS configuration
func (a *App) GetSystemDNS() (map[string][]string, error) {
	log.Println("Fetching system DNS configuration")

	services, err := systemdns.ListNetworkServices()
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	result := make(map[string][]string)

	for _, service := range services {
		servers, err := systemdns.GetServiceDNS(service)
		if err != nil {
			log.Printf("Warning: failed to get DNS for %s: %v", service, err)
			continue
		}
		result[service] = servers
	}

	log.Printf("Retrieved DNS config for %d services", len(result))
	return result, nil
}

// SetSystemDNS applies DNS servers to specified network services
func (a *App) SetSystemDNS(service string, servers []string) error {
	log.Printf("Setting DNS %v for service %s", servers, service)

	if err := systemdns.SetNameServers(service, servers); err != nil {
		return fmt.Errorf("failed to set DNS for %s: %w", service, err)
	}

	log.Println("DNS configuration applied successfully")
	return nil
}

// CreateSnapshot creates a backup of current DNS configuration
func (a *App) CreateSnapshot() (*systemdns.Snapshot, error) {
	log.Println("Creating DNS snapshot")

	snapshot, err := systemdns.CaptureSnapshot()
	if err != nil {
		return nil, fmt.Errorf("failed to capture snapshot: %w", err)
	}

	// Save to default path
	path := systemdns.DefaultSnapshotPath()
	if err := systemdns.SaveSnapshot(snapshot, path); err != nil {
		return nil, fmt.Errorf("failed to save snapshot: %w", err)
	}

	log.Println("Snapshot created successfully")
	return snapshot, nil
}

// LoadSnapshot loads a saved DNS snapshot
func (a *App) LoadSnapshot() (*systemdns.Snapshot, error) {
	log.Println("Loading DNS snapshot")

	path := systemdns.DefaultSnapshotPath()
	snapshot, err := systemdns.LoadSnapshot(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load snapshot: %w", err)
	}

	log.Println("Snapshot loaded successfully")
	return snapshot, nil
}

// RestoreSnapshot restores DNS configuration from a snapshot
func (a *App) RestoreSnapshot() error {
	log.Println("Restoring DNS snapshot")

	snapshot, err := a.LoadSnapshot()
	if err != nil {
		return fmt.Errorf("failed to load snapshot: %w", err)
	}

	if err := systemdns.RestoreSnapshot(snapshot); err != nil {
		return fmt.Errorf("failed to restore snapshot: %w", err)
	}

	log.Println("Snapshot restored successfully")
	return nil
}

// GetDefaultServers returns a list of default DNS servers
func (a *App) GetDefaultServers() []probe.DNSServer {
    addrs := config.DefaultServers()
    servers := make([]probe.DNSServer, 0, len(addrs))
    for i, addr := range addrs {
        name := serverNameForAddress(addr, i)
        servers = append(servers, probe.DNSServer{Address: addr, Name: name})
    }
    return servers
}

func serverNameForAddress(addr string, index int) string {
    switch addr {
    case "223.5.5.5":
        return "AliDNS"
    case "119.29.29.29":
        return "DNSPod"
    case "1.1.1.1":
        return "Cloudflare"
    case "8.8.8.8":
        return "Google DNS"
    default:
        if index == 0 {
            return "Router"
        }
        return addr
    }
}

// GetDefaultDomains returns a list of default test domains
func (a *App) GetDefaultDomains() []string {
	return []string{
		"apple.com",
		"cloudflare.com",
		"bilibili.com",
		"qq.com",
	}
}
