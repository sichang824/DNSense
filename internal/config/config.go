package config

import (
	"bufio"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
	servers := make([]string, 0, 5)
	if gw, err := defaultGateway(); err == nil && gw != "" {
		servers = append(servers, gw)
	}
	servers = append(servers,
		"223.5.5.5",
		"119.29.29.29",
		"1.1.1.1",
		"8.8.8.8",
	)
	return servers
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

// defaultGateway attempts to determine the local default gateway IP
// on supported platforms (darwin, linux). Returns an empty string if not found.
func defaultGateway() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		return defaultGatewayDarwin()
	case "linux":
		return defaultGatewayLinux()
	default:
		return "", errors.New("unsupported platform")
	}
}

func defaultGatewayDarwin() (string, error) {
	out, err := exec.Command("route", "-n", "get", "default").Output()
	if err == nil {
		lines := strings.SplitSeq(string(out), "\n")
		for line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "gateway:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 && net.ParseIP(fields[1]) != nil {
					return fields[1], nil
				}
			}
		}
	}
	// Fallback using netstat if route output format changes
	out, err = exec.Command("sh", "-c", "netstat -rn | awk '/^default/ {print $2; exit}'").Output()
	if err == nil {
		gw := strings.TrimSpace(string(out))
		if net.ParseIP(gw) != nil {
			return gw, nil
		}
	}
	return "", errors.New("default gateway not found")
}

func defaultGatewayLinux() (string, error) {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return "", err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	// Skip header
	if !scanner.Scan() {
		return "", errors.New("empty /proc/net/route")
	}
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 11 {
			continue
		}
		destHex := fields[1]
		gatewayHex := fields[2]
		flagsHex := fields[3]
		if destHex != "00000000" {
			continue
		}
		flags, err := strconv.ParseInt(flagsHex, 16, 64)
		if err != nil {
			continue
		}
		// RTF_GATEWAY (0x2)
		if flags&0x2 == 0 {
			continue
		}
		gw, err := hexToIPv4LE(gatewayHex)
		if err != nil {
			continue
		}
		if net.ParseIP(gw) != nil && gw != "0.0.0.0" {
			return gw, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", errors.New("default gateway not found")
}

// hexToIPv4LE converts a 32-bit hex string in little-endian to dotted IPv4.
func hexToIPv4LE(hexStr string) (string, error) {
	v, err := strconv.ParseUint(hexStr, 16, 32)
	if err != nil {
		return "", err
	}
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(v))
	ip := net.IPv4(b[0], b[1], b[2], b[3])
	return ip.String(), nil
}
