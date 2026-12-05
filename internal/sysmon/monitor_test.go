package sysmon

import "testing"

func TestClassifyNetwork(t *testing.T) {
	if got := ClassifyNetwork(20, 4, 3); got != "excellent" {
		t.Fatalf("expected excellent, got %q", got)
	}
	if got := ClassifyNetwork(75, 18, 3); got != "good" {
		t.Fatalf("expected good, got %q", got)
	}
	if got := ClassifyNetwork(140, 45, 3); got != "unstable" {
		t.Fatalf("expected unstable, got %q", got)
	}
	if got := ClassifyNetwork(0, 0, 0); got != "offline" {
		t.Fatalf("expected offline, got %q", got)
	}
}

func TestReadMemoryStats(t *testing.T) {
	used, total, pct := readMemoryStats()
	if total <= 0 || pct < 0 || pct > 100 || used < 0 {
		t.Fatalf("unexpected memory stats: used=%.1f total=%.1f pct=%d", used, total, pct)
	}
}
