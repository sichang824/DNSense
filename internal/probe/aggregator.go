package probe

import (
	"math"
	"sort"
)

// Measurement represents a single DNS query measurement in milliseconds.
type Measurement struct {
	RTTMs float64
	OK    bool
}

// Stats aggregates latency and reliability metrics for a DNS server.
type Stats struct {
	Count        int
	Success      int
	SuccessRate  float64
	AvgMs        float64
	P50Ms        float64
	P95Ms        float64
	MinMs        float64
	MaxMs        float64
	JitterMs     float64 // simple jitter approximation: P95 - P50
}

// ComputeStats computes aggregate statistics from a set of measurements.
// Only successful measurements contribute to latency stats.
func ComputeStats(measurements []Measurement) Stats {
	stats := Stats{Count: len(measurements)}
	if len(measurements) == 0 {
		return stats
	}

	var values []float64
	var sum float64
	stats.MinMs = math.Inf(1)
	stats.MaxMs = math.Inf(-1)

	for _, m := range measurements {
		if m.OK {
			stats.Success++
			values = append(values, m.RTTMs)
			sum += m.RTTMs
			if m.RTTMs < stats.MinMs {
				stats.MinMs = m.RTTMs
			}
			if m.RTTMs > stats.MaxMs {
				stats.MaxMs = m.RTTMs
			}
		}
	}

	stats.SuccessRate = float64(stats.Success) / float64(stats.Count)
	if stats.Success == 0 {
		// No successful samples: set latency fields to 0
		stats.MinMs, stats.MaxMs = 0, 0
		return stats
	}

	sort.Float64s(values)
	stats.AvgMs = sum / float64(stats.Success)
	stats.P50Ms = median(values)
	stats.P95Ms = percentile(values, 95)
	stats.JitterMs = stats.P95Ms - stats.P50Ms
	return stats
}

func median(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	mid := n / 2
	if n%2 == 1 {
		return sorted[mid]
	}
	return (sorted[mid-1] + sorted[mid]) / 2
}

// percentile computes the nearest-rank percentile (0-100) from sorted data.
func percentile(sorted []float64, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if p <= 0 {
		return sorted[0]
	}
	if p >= 100 {
		return sorted[len(sorted)-1]
	}
	n := len(sorted)
	// Nearest-rank index (1-based), then convert to 0-based
	rank := int(math.Ceil(float64(p) * float64(n) / 100.0))
	if rank < 1 {
		rank = 1
	}
	if rank > n {
		rank = n
	}
	return sorted[rank-1]
}
