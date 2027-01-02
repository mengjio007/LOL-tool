package service

import (
	"testing"
	"time"
)

func TestPickBenchSwapTarget(t *testing.T) {
	favs := []int{81, 51, 202} // Ezreal > Caitlyn > Jhin

	// Bench has Jhin and Caitlyn, current is non-favorite -> pick Caitlyn (higher priority)
	if got := pickBenchSwapTarget(favs, []int{202, 51}, 1); got != 51 {
		t.Fatalf("expected 51, got %d", got)
	}
	// Current is already Caitlyn (rank 1), bench has Jhin (rank 2) -> do NOT downgrade
	if got := pickBenchSwapTarget(favs, []int{202}, 51); got != 0 {
		t.Fatalf("expected 0 when bench is lower priority, got %d", got)
	}
	// Current is Caitlyn (rank 1), bench has Ezreal (rank 0) -> upgrade to Ezreal
	if got := pickBenchSwapTarget(favs, []int{81}, 51); got != 81 {
		t.Fatalf("expected 81 upgrade, got %d", got)
	}
}

func TestIsPastBedtime(t *testing.T) {
	// Bedtime 00:30 should NOT trigger at 15:00 afternoon, SHOULD trigger at 00:45
	afternoon := time.Date(2026, 12, 6, 15, 0, 0, 0, time.Local)
	lateNight := time.Date(2026, 12, 6, 0, 45, 0, 0, time.Local)
	if IsPastBedtime(afternoon, 0, 30) {
		t.Fatalf("00:30 bedtime should not trigger at 15:00")
	}
	if !IsPastBedtime(lateNight, 0, 30) {
		t.Fatalf("00:30 bedtime should trigger at 00:45")
	}

	// Bedtime 23:00 should trigger at 23:15 AND at 01:00
	evening := time.Date(2026, 12, 6, 23, 15, 0, 0, time.Local)
	afterMidnight := time.Date(2026, 12, 7, 1, 0, 0, 0, time.Local)
	if !IsPastBedtime(evening, 23, 0) {
		t.Fatalf("23:00 bedtime should trigger at 23:15")
	}
	if !IsPastBedtime(afterMidnight, 23, 0) {
		t.Fatalf("23:00 bedtime should trigger at 01:00")
	}

	// Bedtime 04:00 should NOT trigger at 02:30 or 15:00, SHOULD trigger at 04:15
	earlyMorning := time.Date(2027, 1, 1, 2, 30, 0, 0, time.Local)
	atFourFifteen := time.Date(2027, 1, 1, 4, 15, 0, 0, time.Local)
	if IsPastBedtime(earlyMorning, 4, 0) {
		t.Fatalf("04:00 bedtime should not trigger at 02:30")
	}
	if IsPastBedtime(afternoon, 4, 0) {
		t.Fatalf("04:00 bedtime should not trigger at 15:00")
	}
	if !IsPastBedtime(atFourFifteen, 4, 0) {
		t.Fatalf("04:00 bedtime should trigger at 04:15")
	}
}

func TestFormatTeamSideMessage(t *testing.T) {
	if got := formatTeamSideMessage(1); got != "【当前阵营】蓝色方" {
		t.Fatalf("team 1 = %q, want 蓝色方", got)
	}
	if got := formatTeamSideMessage(2); got != "【当前阵营】红色方" {
		t.Fatalf("team 2 = %q, want 红色方", got)
	}
	if got := formatTeamSideMessage(0); got != "" {
		t.Fatalf("team 0 = %q, want empty", got)
	}
}
