//go:build darwin

package systemdns

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Snapshot represents a saved DNS configuration.
type Snapshot struct {
	Timestamp time.Time                `json:"timestamp"`
	Services  map[string]ServiceConfig `json:"services"`
}

// ServiceConfig holds DNS configuration for a network service.
type ServiceConfig struct {
	Service     string   `json:"service"`
	NameServers []string `json:"nameservers"`
}

// CaptureSnapshot saves the current DNS configuration for all services.
func CaptureSnapshot() (*Snapshot, error) {
	services, err := ListNetworkServices()
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}

	snapshot := &Snapshot{
		Timestamp: time.Now(),
		Services:  make(map[string]ServiceConfig),
	}

	for _, service := range services {
		ns, err := GetServiceDNS(service)
		if err != nil {
			// Skip services that fail (e.g., inactive)
			continue
		}
		snapshot.Services[service] = ServiceConfig{
			Service:     service,
			NameServers: ns,
		}
	}

	return snapshot, nil
}

// GetServiceDNS retrieves DNS servers for a specific service.
func GetServiceDNS(service string) ([]string, error) {
	cmd := exec.Command("networksetup", "-getdnsservers", service)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	output := strings.TrimSpace(string(out))
	
	// Handle "There aren't any DNS Servers set" case
	if strings.Contains(output, "aren't any") || strings.Contains(output, "DHCP") {
		return []string{}, nil
	}

	var servers []string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			servers = append(servers, line)
		}
	}

	return servers, nil
}

// SaveSnapshot writes snapshot to disk.
func SaveSnapshot(snapshot *Snapshot, path string) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal snapshot: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write snapshot: %w", err)
	}

	return nil
}

// LoadSnapshot reads snapshot from disk.
func LoadSnapshot(path string) (*Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read snapshot: %w", err)
	}

	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return nil, fmt.Errorf("unmarshal snapshot: %w", err)
	}

	return &snapshot, nil
}

// RestoreSnapshot applies a saved DNS configuration.
func RestoreSnapshot(snapshot *Snapshot) error {
	var errors []string

	for service, config := range snapshot.Services {
		if len(config.NameServers) == 0 {
			// Restore to DHCP/empty
			cmd := exec.Command("networksetup", "-setdnsservers", service, "empty")
			if err := cmd.Run(); err != nil {
				errors = append(errors, fmt.Sprintf("%s: %v", service, err))
			}
		} else {
			if err := SetNameServers(service, config.NameServers); err != nil {
				errors = append(errors, fmt.Sprintf("%s: %v", service, err))
			}
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("restore errors: %s", strings.Join(errors, "; "))
	}

	return nil
}

// DefaultSnapshotPath returns the default path for DNS snapshots.
func DefaultSnapshotPath() string {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		home, _ := os.UserHomeDir()
		configDir = filepath.Join(home, ".config")
	}
	return filepath.Join(configDir, "dnsscout", "snapshot.json")
}
