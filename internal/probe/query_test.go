package probe

import (
	"testing"
	"time"
)

func TestQueryDNS_Success(t *testing.T) {
	// Test against a real DNS server (1.1.1.1)
	server := DNSServer{Address: "1.1.1.1:53", Name: "Cloudflare"}
	result := QueryDNS(server, "cloudflare.com", "A", 2*time.Second)

	if !result.OK {
		t.Errorf("Expected successful query, got error: %s", result.Error)
	}
	if result.RTTMs <= 0 {
		t.Errorf("Expected positive RTT, got %f", result.RTTMs)
	}
	if result.Domain != "cloudflare.com" {
		t.Errorf("Expected domain cloudflare.com, got %s", result.Domain)
	}
	if result.QType != "A" {
		t.Errorf("Expected qtype A, got %s", result.QType)
	}
}

func TestQueryDNS_Timeout(t *testing.T) {
	// Use a non-routable IP to force timeout
	server := DNSServer{Address: "192.0.2.1:53", Name: "Timeout Test"}
	result := QueryDNS(server, "example.com", "A", 100*time.Millisecond)

	if result.OK {
		t.Error("Expected timeout, but query succeeded")
	}
	if result.Error == "" {
		t.Error("Expected error message for timeout")
	}
}

func TestQueryDNS_NXDOMAIN(t *testing.T) {
	server := DNSServer{Address: "1.1.1.1:53", Name: "Cloudflare"}
	result := QueryDNS(server, "does-not-exist-12345.invalid", "A", 2*time.Second)

	// NXDOMAIN should be considered "OK" (valid response)
	if !result.OK {
		t.Errorf("Expected NXDOMAIN to be OK, got error: %s", result.Error)
	}
	if result.RTTMs <= 0 {
		t.Errorf("Expected positive RTT for NXDOMAIN, got %f", result.RTTMs)
	}
}

func TestQueryDNS_DefaultPort(t *testing.T) {
	// Test that missing port defaults to :53
	server := DNSServer{Address: "1.1.1.1", Name: "Cloudflare"}
	result := QueryDNS(server, "cloudflare.com", "A", 2*time.Second)

	if !result.OK {
		t.Errorf("Expected successful query with default port, got error: %s", result.Error)
	}
}

func TestQueryDNS_IPv6(t *testing.T) {
	server := DNSServer{Address: "2606:4700:4700::1111", Name: "Cloudflare IPv6"}
	result := QueryDNS(server, "cloudflare.com", "AAAA", 2*time.Second)

	// May fail if IPv6 is not available, so we just check it doesn't panic
	if result.Domain != "cloudflare.com" {
		t.Errorf("Expected domain cloudflare.com, got %s", result.Domain)
	}
}
