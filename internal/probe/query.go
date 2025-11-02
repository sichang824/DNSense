package probe

import (
	"fmt"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// QueryDNS performs a single DNS query and returns the result.
func QueryDNS(server DNSServer, domain string, qtype string, timeout time.Duration) ProbeResult {
	result := ProbeResult{
		Server:    server,
		Domain:    domain,
		QType:     qtype,
		Timestamp: time.Now(),
	}

	// Ensure server address has port
	addr := server.Address
	if !strings.Contains(addr, ":") {
		addr = addr + ":53"
	}

	// Create DNS message
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), stringToQType(qtype))
	msg.RecursionDesired = true

	// Try UDP first
	client := &dns.Client{
		Timeout: timeout,
		Net:     "udp",
	}

	start := time.Now()
	resp, rtt, err := client.Exchange(msg, addr)
	elapsed := time.Since(start)

	// If UDP fails or truncated, try TCP
	if err != nil || (resp != nil && resp.Truncated) {
		client.Net = "tcp"
		start = time.Now()
		resp, rtt, err = client.Exchange(msg, addr)
		elapsed = time.Since(start)
		result.ViaTCP = true
	}

	if err != nil {
		result.Error = err.Error()
		result.RTTMs = elapsed.Seconds() * 1000
		return result
	}

	result.OK = true
	result.RTTMs = float64(rtt.Milliseconds())

	// NXDOMAIN is a valid response
	if resp.Rcode == dns.RcodeNameError {
		result.OK = true
	}

	return result
}

// stringToQType converts string query type to dns.Type.
func stringToQType(qtype string) uint16 {
	switch strings.ToUpper(qtype) {
	case "A":
		return dns.TypeA
	case "AAAA":
		return dns.TypeAAAA
	case "CNAME":
		return dns.TypeCNAME
	case "MX":
		return dns.TypeMX
	case "TXT":
		return dns.TypeTXT
	case "NS":
		return dns.TypeNS
	default:
		return dns.TypeA
	}
}

// QueryWithRetry performs a DNS query with retry logic.
func QueryWithRetry(server DNSServer, domain string, qtype string, timeout time.Duration, maxRetries int) ProbeResult {
	var result ProbeResult

	for attempt := 0; attempt <= maxRetries; attempt++ {
		result = QueryDNS(server, domain, qtype, timeout)
		if result.OK {
			return result
		}
		// Brief pause before retry
		if attempt < maxRetries {
			time.Sleep(50 * time.Millisecond)
		}
	}

	return result
}

// BatchQuery performs multiple queries concurrently.
func BatchQuery(servers []DNSServer, domains []string, qtype string, timeout time.Duration, rounds int) []ProbeResult {
	results := make([]ProbeResult, 0)
	resultChan := make(chan ProbeResult, len(servers)*len(domains)*rounds)

	// Launch goroutines for each server-domain-round combination
	for _, server := range servers {
		for _, domain := range domains {
			for round := 1; round <= rounds; round++ {
				go func(srv DNSServer, dom string, r int) {
					result := QueryDNS(srv, dom, qtype, timeout)
					result.Round = r
					resultChan <- result
				}(server, domain, round)
			}
		}
	}

	// Collect results
	total := len(servers) * len(domains) * rounds
	for i := 0; i < total; i++ {
		results = append(results, <-resultChan)
	}

	close(resultChan)
	return results
}

// AggregateByServer groups results by server and computes statistics.
func AggregateByServer(results []ProbeResult) map[string]ServerStats {
	grouped := make(map[string][]ProbeResult)

	// Group by server address
	for _, r := range results {
		key := r.Server.Address
		grouped[key] = append(grouped[key], r)
	}

	// Compute stats for each server
	stats := make(map[string]ServerStats)
	for addr, serverResults := range grouped {
		stats[addr] = computeServerStats(serverResults)
	}

	return stats
}

// computeServerStats calculates aggregate statistics for a server.
func computeServerStats(results []ProbeResult) ServerStats {
	if len(results) == 0 {
		return ServerStats{}
	}

	stats := ServerStats{
		Server: results[0].Server,
		Count:  len(results),
	}

	var latencies []float64
	var nxdomainLatencies []float64
	tcpCount := 0

	for _, r := range results {
		if r.OK {
			stats.Success++
			latencies = append(latencies, r.RTTMs)

			// Track NXDOMAIN separately (domain contains "does-not-exist" or similar)
			if strings.Contains(r.Domain, "does-not-exist") || strings.Contains(r.Domain, "invalid") {
				nxdomainLatencies = append(nxdomainLatencies, r.RTTMs)
			}

			if r.ViaTCP {
				tcpCount++
			}
		}
	}

	stats.SuccessRate = float64(stats.Success) / float64(stats.Count)
	stats.TCPFallbackRate = float64(tcpCount) / float64(stats.Count)

	if len(latencies) > 0 {
		// Reuse existing ComputeStats logic
		measurements := make([]Measurement, len(latencies))
		for i, lat := range latencies {
			measurements[i] = Measurement{RTTMs: lat, OK: true}
		}
		basicStats := ComputeStats(measurements)
		stats.AvgMs = basicStats.AvgMs
		stats.P50Ms = basicStats.P50Ms
		stats.P95Ms = basicStats.P95Ms
		stats.MinMs = basicStats.MinMs
		stats.MaxMs = basicStats.MaxMs
		stats.JitterMs = basicStats.JitterMs
	}

	if len(nxdomainLatencies) > 0 {
		sum := 0.0
		for _, lat := range nxdomainLatencies {
			sum += lat
		}
		stats.NXDomainAvgMs = sum / float64(len(nxdomainLatencies))
	}

	return stats
}

// FormatStats returns a human-readable summary of server statistics.
func FormatStats(stats ServerStats) string {
	return fmt.Sprintf(
		"%s (%s): Success=%.1f%%, Avg=%.1fms, P50=%.1fms, P95=%.1fms, Jitter=%.1fms, TCP=%.1f%%",
		stats.Server.Name,
		stats.Server.Address,
		stats.SuccessRate*100,
		stats.AvgMs,
		stats.P50Ms,
		stats.P95Ms,
		stats.JitterMs,
		stats.TCPFallbackRate*100,
	)
}
