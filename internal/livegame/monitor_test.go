package livegame

import "testing"

func TestEvaluateLiveEvent(t *testing.T) {
	deaths := 0

	if ev := evaluateLiveEvent(rawLiveEvent{EventName: "FirstBlood", Recipient: "MePlayer"}, "MePlayer", &deaths); ev == nil || ev.Type != "first_blood" {
		t.Fatalf("expected first_blood, got %+v", ev)
	}
	if ev := evaluateLiveEvent(rawLiveEvent{EventName: "Multikill", KillerName: "MePlayer", KillStreak: 5}, "MePlayer", &deaths); ev == nil || ev.Type != "penta_kill" {
		t.Fatalf("expected penta_kill, got %+v", ev)
	}
	if ev := evaluateLiveEvent(rawLiveEvent{EventName: "BaronKill", KillerName: "MePlayer", Stolen: "True"}, "MePlayer", &deaths); ev == nil || ev.Type != "objective_steal" {
		t.Fatalf("expected objective_steal, got %+v", ev)
	}

	// 3 consecutive deaths trigger death_streak
	evaluateLiveEvent(rawLiveEvent{EventName: "ChampionKill", VictimName: "MePlayer"}, "MePlayer", &deaths)
	evaluateLiveEvent(rawLiveEvent{EventName: "ChampionKill", VictimName: "MePlayer"}, "MePlayer", &deaths)
	ev := evaluateLiveEvent(rawLiveEvent{EventName: "ChampionKill", VictimName: "MePlayer"}, "MePlayer", &deaths)
	if ev == nil || ev.Type != "death_streak" || ev.Count != 3 {
		t.Fatalf("expected death_streak count 3, got %+v", ev)
	}

	// Getting a kill resets consecutive deaths
	evaluateLiveEvent(rawLiveEvent{EventName: "ChampionKill", KillerName: "MePlayer"}, "MePlayer", &deaths)
	if deaths != 0 {
		t.Fatalf("expected deaths reset to 0, got %d", deaths)
	}
}
