package recommend

import "dnsense/internal/probe"

// Score computes a simple score (0-100) from stats; higher is better.
// This is a placeholder and will be improved.
func Score(s probe.Stats) float64 {
	if s.Success == 0 {
		return 0
	}
	// Start from 100, subtract weighted latency and instability
	score := 100.0
	score -= 0.2 * s.P95Ms
	score -= 0.1 * (s.P95Ms - s.P50Ms)
	score -= 100.0 * (1.0 - s.SuccessRate)
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score
}
