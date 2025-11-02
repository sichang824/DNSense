//go:build darwin

package systemdns

import (
	"bufio"
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

// ListNetworkServices returns available macOS network services (e.g., "Wi-Fi").
func ListNetworkServices() ([]string, error) {
	cmd := exec.Command("networksetup", "-listallnetworkservices")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	scanner := bufio.NewScanner(bytes.NewReader(out))
	var services []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "An asterisk") || strings.HasPrefix(line, "*") {
			continue
		}
		services = append(services, line)
	}
	return services, nil
}

// CurrentNameServers reads active nameservers using scutil --dns.
func CurrentNameServers() ([]string, error) {
	cmd := exec.Command("sh", "-c", "scutil --dns | awk '/nameserver\\[[0-9]+\\]/{print $3}'")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	var ns []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		l := strings.TrimSpace(line)
		if l != "" {
			ns = append(ns, l)
		}
	}
	return ns, nil
}

// SetNameServers sets DNS servers for a given service. Requires admin privileges.
func SetNameServers(service string, servers []string) error {
	if strings.TrimSpace(service) == "" || len(servers) == 0 {
		return errors.New("service and servers must be provided")
	}
	args := append([]string{"-setdnsservers", service}, servers...)
	cmd := exec.Command("networksetup", args...)
	return cmd.Run()
}
