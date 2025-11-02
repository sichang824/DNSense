package probe

import (
	"math"
	"testing"
)

func TestComputeStats_Basic(t *testing.T) {
	samples := []Measurement{
		{RTTMs: 50, OK: true}, {RTTMs: 60, OK: true}, {RTTMs: 70, OK: true}, {RTTMs: 80, OK: true}, {RTTMs: 90, OK: true},
		{RTTMs: 100, OK: true}, {RTTMs: 110, OK: true}, {RTTMs: 120, OK: true}, {RTTMs: 130, OK: true}, {RTTMs: 140, OK: true},
	}

	stats := ComputeStats(samples)

	if stats.Count != 10 || stats.Success != 10 {
		t.Fatalf("unexpected counts: %+v", stats)
	}
	if !approxEqual(stats.AvgMs, 95, 1e-9) {
		t.Fatalf("avg expected 95, got %v", stats.AvgMs)
	}
	if !approxEqual(stats.P50Ms, 95, 1e-9) {
		t.Fatalf("p50 expected 95, got %v", stats.P50Ms)
	}
	if !approxEqual(stats.P95Ms, 140, 1e-9) {
		t.Fatalf("p95 expected 140, got %v", stats.P95Ms)
	}
	if !approxEqual(stats.MinMs, 50, 1e-9) || !approxEqual(stats.MaxMs, 140, 1e-9) {
		t.Fatalf("min/max mismatch: min %v max %v", stats.MinMs, stats.MaxMs)
	}
}

func TestComputeStats_WithFailures(t *testing.T) {
	samples := []Measurement{
		{RTTMs: 50, OK: false}, {RTTMs: 60, OK: true}, {RTTMs: 70, OK: false}, {RTTMs: 80, OK: true},
	}
	stats := ComputeStats(samples)
	if stats.Count != 4 || stats.Success != 2 {
		t.Fatalf("unexpected counts: %+v", stats)
	}
	if !approxEqual(stats.SuccessRate, 0.5, 1e-9) {
		t.Fatalf("success rate expected 0.5, got %v", stats.SuccessRate)
	}
	if !approxEqual(stats.AvgMs, 70, 1e-9) { // (60+80)/2
		t.Fatalf("avg expected 70, got %v", stats.AvgMs)
	}
}

func approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}
