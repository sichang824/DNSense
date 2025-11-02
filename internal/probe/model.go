package probe

import "time"

// DNSServer represents a DNS resolver to test.
type DNSServer struct {
	Address string `json:"address"` // IP:port or IP (default :53)
	Name    string `json:"name"`    // Human-readable name
	Notes   string `json:"notes"`   // Optional notes
}

// TestTarget represents a domain to query.
type TestTarget struct {
	Domain string  `json:"domain"` // e.g., "apple.com"
	Type   string  `json:"type"`   // A, AAAA, CNAME, NXDOMAIN
	Weight float64 `json:"weight"` // Scoring weight (default 1.0)
}

// ProbeResult represents a single DNS query result.
type ProbeResult struct {
	Server    DNSServer `json:"server"`
	Domain    string    `json:"domain"`
	Round     int       `json:"round"`
	RTTMs     float64   `json:"rtt_ms"`
	OK        bool      `json:"ok"`
	ViaTCP    bool      `json:"via_tcp"`
	QType     string    `json:"qtype"`
	Timestamp time.Time `json:"timestamp"`
	Error     string    `json:"error,omitempty"`
}

// ServerStats aggregates test results for a single DNS server.
type ServerStats struct {
	Server          DNSServer `json:"server"`
	Count           int       `json:"count"`
	Success         int       `json:"success"`
	SuccessRate     float64   `json:"success_rate"`
	AvgMs           float64   `json:"avg_ms"`
	P50Ms           float64   `json:"p50_ms"`
	P95Ms           float64   `json:"p95_ms"`
	MinMs           float64   `json:"min_ms"`
	MaxMs           float64   `json:"max_ms"`
	JitterMs        float64   `json:"jitter_ms"`
	TCPFallbackRate float64   `json:"tcp_fallback_rate"`
	NXDomainAvgMs   float64   `json:"nxdomain_avg_ms"`
}
