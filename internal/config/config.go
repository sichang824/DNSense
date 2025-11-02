package config

import (
	"os"
	"path/filepath"
)

// Dir returns the config directory for dnsense.
func Dir() string {
	if base, err := os.UserConfigDir(); err == nil {
		return filepath.Join(base, "dnsense")
	}
	return "."
}

// DefaultServers returns a starter set of common DNS resolvers.
func DefaultServers() []string {
	return []string{
		"192.168.1.1",
		"223.5.5.5",
		"119.29.29.29",
		"1.1.1.1",
		"8.8.8.8",
	}
}

// DefaultDomains returns default test domains.
func DefaultDomains() []string {
	return []string{
		"apple.com",
		"cloudflare.com",
		"bilibili.com",
		"qq.com",
	}
}
