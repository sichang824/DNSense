package recommend

import (
	"dnsense/internal/probe"
	"math"
	"sort"
)

// Weights defines scoring weights for different metrics.
type Weights struct {
	Latency   float64 // Weight for latency (P95)
	Stability float64 // Weight for jitter and success rate
	Locality  float64 // Weight for CDN affinity (future)
}

// DefaultWeights returns sensible default weights.
func DefaultWeights() Weights {
	return Weights{
		Latency:   0.4,
		Stability: 0.5,
		Locality:  0.1,
	}
}

// ScoredServer represents a DNS server with its computed score.
type ScoredServer struct {
	Stats  probe.ServerStats
	Score  float64
	Reason string
}

// ScoreServers computes scores for all servers based on their statistics.
// Score range: 0-100, higher is better.
func ScoreServers(stats []probe.ServerStats, weights Weights) []ScoredServer {
	if len(stats) == 0 {
		return nil
	}

	scored := make([]ScoredServer, 0, len(stats))

	// Normalize metrics across all servers
	maxP95 := 0.0
	maxJitter := 0.0
	for _, s := range stats {
		if s.P95Ms > maxP95 {
			maxP95 = s.P95Ms
		}
		if s.JitterMs > maxJitter {
			maxJitter = s.JitterMs
		}
	}

	// Avoid division by zero
	if maxP95 == 0 {
		maxP95 = 1
	}
	if maxJitter == 0 {
		maxJitter = 1
	}

	for _, s := range stats {
		score := computeScore(s, weights, maxP95, maxJitter)
		reason := generateReason(s, score)
		scored = append(scored, ScoredServer{
			Stats:  s,
			Score:  score,
			Reason: reason,
		})
	}

	// Sort by score descending
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	return scored
}

// computeScore calculates a 0-100 score for a server.
func computeScore(stats probe.ServerStats, weights Weights, maxP95, maxJitter float64) float64 {
	// Base score starts at 100
	score := 100.0

	// Penalty for latency (normalized P95)
	normalizedP95 := stats.P95Ms / maxP95
	latencyPenalty := normalizedP95 * 50 * weights.Latency
	score -= latencyPenalty

	// Penalty for jitter (normalized)
	normalizedJitter := stats.JitterMs / maxJitter
	jitterPenalty := normalizedJitter * 30 * weights.Stability
	score -= jitterPenalty

	// Penalty for low success rate
	successPenalty := (1 - stats.SuccessRate) * 100 * weights.Stability
	score -= successPenalty

	// Penalty for TCP fallback (indicates UDP issues)
	tcpPenalty := stats.TCPFallbackRate * 20 * weights.Stability
	score -= tcpPenalty

	// Penalty for very high latency (absolute threshold)
	if stats.P95Ms > 200 {
		score -= 10
	}
	if stats.P95Ms > 500 {
		score -= 20
	}

	// Bonus for excellent performance
	if stats.SuccessRate >= 0.99 && stats.P95Ms < 30 && stats.JitterMs < 10 {
		score += 5
	}

	// Clamp to 0-100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return math.Round(score*10) / 10 // Round to 1 decimal
}

// generateReason creates a human-readable explanation for the score.
func generateReason(stats probe.ServerStats, score float64) string {
	reasons := []string{}

	if stats.SuccessRate >= 0.99 {
		reasons = append(reasons, "Excellent reliability")
	} else if stats.SuccessRate >= 0.95 {
		reasons = append(reasons, "Good reliability")
	} else if stats.SuccessRate < 0.8 {
		reasons = append(reasons, "Poor reliability")
	}

	if stats.P95Ms < 30 {
		reasons = append(reasons, "very low latency")
	} else if stats.P95Ms < 100 {
		reasons = append(reasons, "low latency")
	} else if stats.P95Ms > 200 {
		reasons = append(reasons, "high latency")
	}

	if stats.JitterMs < 10 {
		reasons = append(reasons, "stable")
	} else if stats.JitterMs > 50 {
		reasons = append(reasons, "unstable")
	}

	if stats.TCPFallbackRate > 0.1 {
		reasons = append(reasons, "frequent TCP fallback")
	}

	if len(reasons) == 0 {
		return "Average performance"
	}

	result := reasons[0]
	for i := 1; i < len(reasons); i++ {
		result += ", " + reasons[i]
	}

	return result
}

// GetTopRecommendations returns the top N recommended servers.
func GetTopRecommendations(stats []probe.ServerStats, weights Weights, topN int) []ScoredServer {
	scored := ScoreServers(stats, weights)
	if len(scored) > topN {
		return scored[:topN]
	}
	return scored
}

// Recommendation represents a DNS configuration recommendation.
type Recommendation struct {
	Primary   ScoredServer
	Secondary ScoredServer
	Tertiary  ScoredServer
}

// GenerateRecommendation creates a primary/backup/tertiary recommendation.
func GenerateRecommendation(stats []probe.ServerStats, weights Weights) *Recommendation {
	top := GetTopRecommendations(stats, weights, 3)
	if len(top) == 0 {
		return nil
	}

	rec := &Recommendation{}
	if len(top) > 0 {
		rec.Primary = top[0]
	}
	if len(top) > 1 {
		rec.Secondary = top[1]
	}
	if len(top) > 2 {
		rec.Tertiary = top[2]
	}

	return rec
}
