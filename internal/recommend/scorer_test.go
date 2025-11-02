package recommend

import (
	"dnsense/internal/probe"
	"testing"
)

func TestScoreServers_Basic(t *testing.T) {
	stats := []probe.ServerStats{
		{
			Server:      probe.DNSServer{Address: "1.1.1.1", Name: "Fast"},
			SuccessRate: 1.0,
			P95Ms:       20,
			JitterMs:    5,
		},
		{
			Server:      probe.DNSServer{Address: "8.8.8.8", Name: "Slow"},
			SuccessRate: 0.95,
			P95Ms:       100,
			JitterMs:    30,
		},
		{
			Server:      probe.DNSServer{Address: "223.5.5.5", Name: "Unreliable"},
			SuccessRate: 0.5,
			P95Ms:       50,
			JitterMs:    20,
		},
	}

	weights := DefaultWeights()
	scored := ScoreServers(stats, weights)

	if len(scored) != 3 {
		t.Fatalf("Expected 3 scored servers, got %d", len(scored))
	}

	// Fast server should score highest
	if scored[0].Stats.Server.Name != "Fast" {
		t.Errorf("Expected 'Fast' to be top, got %s", scored[0].Stats.Server.Name)
	}

	// Unreliable should score lowest
	if scored[2].Stats.Server.Name != "Unreliable" {
		t.Errorf("Expected 'Unreliable' to be last, got %s", scored[2].Stats.Server.Name)
	}

	// Scores should be in descending order
	if scored[0].Score < scored[1].Score {
		t.Error("Scores not in descending order")
	}
	if scored[1].Score < scored[2].Score {
		t.Error("Scores not in descending order")
	}
}

func TestScoreServers_EmptyInput(t *testing.T) {
	scored := ScoreServers(nil, DefaultWeights())
	if scored != nil {
		t.Error("Expected nil for empty input")
	}
}

func TestComputeScore_PerfectServer(t *testing.T) {
	stats := probe.ServerStats{
		SuccessRate: 1.0,
		P95Ms:       10,
		JitterMs:    2,
	}

	score := computeScore(stats, DefaultWeights(), 100, 50)

	if score < 90 {
		t.Errorf("Expected high score for perfect server, got %.1f", score)
	}
}

func TestComputeScore_PoorServer(t *testing.T) {
	stats := probe.ServerStats{
		SuccessRate:     0.3,
		P95Ms:           500,
		JitterMs:        100,
		TCPFallbackRate: 0.5,
	}

	score := computeScore(stats, DefaultWeights(), 500, 100)

	if score > 30 {
		t.Errorf("Expected low score for poor server, got %.1f", score)
	}
}

func TestGenerateReason(t *testing.T) {
	stats := probe.ServerStats{
		SuccessRate: 0.99,
		P95Ms:       25,
		JitterMs:    8,
	}

	reason := generateReason(stats, 95.0)

	if reason == "" {
		t.Error("Expected non-empty reason")
	}

	// Should mention reliability and latency
	if len(reason) < 10 {
		t.Errorf("Reason too short: %s", reason)
	}
}

func TestGetTopRecommendations(t *testing.T) {
	stats := []probe.ServerStats{
		{Server: probe.DNSServer{Name: "A"}, SuccessRate: 1.0, P95Ms: 10},
		{Server: probe.DNSServer{Name: "B"}, SuccessRate: 0.99, P95Ms: 20},
		{Server: probe.DNSServer{Name: "C"}, SuccessRate: 0.95, P95Ms: 30},
		{Server: probe.DNSServer{Name: "D"}, SuccessRate: 0.90, P95Ms: 40},
	}

	top := GetTopRecommendations(stats, DefaultWeights(), 2)

	if len(top) != 2 {
		t.Fatalf("Expected 2 recommendations, got %d", len(top))
	}

	if top[0].Stats.Server.Name != "A" {
		t.Errorf("Expected A to be first, got %s", top[0].Stats.Server.Name)
	}
}

func TestGenerateRecommendation(t *testing.T) {
	stats := []probe.ServerStats{
		{Server: probe.DNSServer{Name: "Primary"}, SuccessRate: 1.0, P95Ms: 10},
		{Server: probe.DNSServer{Name: "Secondary"}, SuccessRate: 0.99, P95Ms: 20},
		{Server: probe.DNSServer{Name: "Tertiary"}, SuccessRate: 0.95, P95Ms: 30},
	}

	rec := GenerateRecommendation(stats, DefaultWeights())

	if rec == nil {
		t.Fatal("Expected non-nil recommendation")
	}

	if rec.Primary.Stats.Server.Name != "Primary" {
		t.Errorf("Expected Primary, got %s", rec.Primary.Stats.Server.Name)
	}

	if rec.Secondary.Stats.Server.Name != "Secondary" {
		t.Errorf("Expected Secondary, got %s", rec.Secondary.Stats.Server.Name)
	}

	if rec.Tertiary.Stats.Server.Name != "Tertiary" {
		t.Errorf("Expected Tertiary, got %s", rec.Tertiary.Stats.Server.Name)
	}
}

func TestWeights_CustomValues(t *testing.T) {
	stats := []probe.ServerStats{
		{Server: probe.DNSServer{Name: "A"}, SuccessRate: 1.0, P95Ms: 10, JitterMs: 3},
		{Server: probe.DNSServer{Name: "B"}, SuccessRate: 0.99, P95Ms: 20, JitterMs: 5},
		{Server: probe.DNSServer{Name: "C"}, SuccessRate: 0.95, P95Ms: 50, JitterMs: 15},
	}

	// Test that different weights produce different orderings
	defaultScored := ScoreServers(stats, DefaultWeights())
	latencyScored := ScoreServers(stats, Weights{Latency: 0.8, Stability: 0.2, Locality: 0.0})
	stabilityScored := ScoreServers(stats, Weights{Latency: 0.2, Stability: 0.8, Locality: 0.0})

	// All should have 3 results
	if len(defaultScored) != 3 || len(latencyScored) != 3 || len(stabilityScored) != 3 {
		t.Fatal("Expected 3 scored servers in each result")
	}

	// Scores should be different with different weights
	if defaultScored[0].Score == latencyScored[0].Score && defaultScored[0].Score == stabilityScored[0].Score {
		t.Error("Expected different scores with different weights")
	}

	// Server A should consistently rank high (best on all metrics)
	if defaultScored[0].Stats.Server.Name != "A" {
		t.Errorf("Expected A to rank first with default weights, got %s", defaultScored[0].Stats.Server.Name)
	}
}
