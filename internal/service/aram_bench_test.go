package service

import (
	"testing"

	"lol/internal/config"
)

func TestPickBenchSwapTargetFromConfig(t *testing.T) {
	cfg := config.AramBenchConfig{
		Enabled:      true,
		AutoSwap:     true,
		PriorityMode: "hybrid",
		PriorityTiers: []config.AramBenchTier{
			{Name: "A", ChampionIDs: []int{101, 102}},
			{Name: "B", ChampionIDs: []int{201, 202}},
			{Name: "C", ChampionIDs: []int{}},
		},
		FavoriteChampions: []int{301, 302},
	}

	// Same A-tier hero already held -> must NOT swap to another A-tier hero
	if got := pickBenchSwapTargetFromConfig(cfg, []int{102, 201, 301}, 101); got != 0 {
		t.Fatalf("expected 0 when holding A-tier hero, got %d", got)
	}

	// Holding B-tier hero with A-tier hero on bench -> must pick one of A-tier
	seen := map[int]bool{}
	for i := 0; i < 40; i++ {
		got := pickBenchSwapTargetFromConfig(cfg, []int{101, 102, 202}, 201)
		if got != 101 && got != 102 {
			t.Fatalf("expected A-tier hero (101 or 102), got %d", got)
		}
		seen[got] = true
	}
	if !seen[101] || !seen[102] {
		t.Logf("warning: random draw only saw %+v in 40 trials", seen)
	}

	// Hybrid fallback to ordered FavoriteChampions when no tier hero is on bench
	if got := pickBenchSwapTargetFromConfig(cfg, []int{302, 301}, 999); got != 301 {
		t.Fatalf("expected ordered fallback 301, got %d", got)
	}

	// Tiers-only mode ignores FavoriteChampions
	tiersOnly := cfg
	tiersOnly.PriorityMode = "tiers"
	if got := pickBenchSwapTargetFromConfig(tiersOnly, []int{301, 302}, 999); got != 0 {
		t.Fatalf("expected 0 in tiers-only mode when only ordered favorites are on bench, got %d", got)
	}

	// Ordered-only mode ignores PriorityTiers
	orderedOnly := cfg
	orderedOnly.PriorityMode = "ordered"
	if got := pickBenchSwapTargetFromConfig(orderedOnly, []int{101, 302}, 999); got != 302 {
		t.Fatalf("expected 302 in ordered-only mode, got %d", got)
	}
}
