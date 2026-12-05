package analysis

import (
	"strings"
	"testing"
	"time"
)

func TestGenerateHorseReport_PerTeammateInChampSelect(t *testing.T) {
	a := &Analyzer{}
	res := &MatchAnalysisResult{
		Phase:   "ChampSelect",
		HasData: true,
		BlueTeam: []PlayerAnalysis{
			{
				SummonerName: "PlayerOne#1234",
				HorseTier:    "s_plus",
				HorseRank:    "S+ 特等",
				HorseName:    "降维通天代",
				TotalGames:   15,
				WinRate:      67,
				KDA:          4.2,
			},
			{
				SummonerName: "PlayerTwo#5678",
				HorseTier:    "a",
				HorseRank:    "A 中等",
				HorseName:    "中流砥柱",
				TotalGames:   10,
				WinRate:      50,
				KDA:          2.5,
				IsSelf:       true,
			},
			{
				SummonerName: "PlayerThree",
				HorseTier:    "b",
				HorseRank:    "B 次等",
				HorseName:    "状态摇摆者",
				HorseTag:     "暂无近期对局",
				TotalGames:   0,
			},
		},
	}

	got := a.GenerateHorseReport(res)
	if !strings.HasPrefix(got, "【队友马匹】") {
		t.Fatalf("expected 【队友马匹】 prefix, got %q", got)
	}
	for _, want := range []string{
		"PlayerOne(S+特等·降维通天代 67%胜 4.2KDA)",
		"PlayerTwo(A中等·中流砥柱 50%胜 2.5KDA)",
		"PlayerThree(B次等·状态摇摆者·暂无近期对局)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report %q missing %q", got, want)
		}
	}
	if strings.Contains(got, "#1234") || strings.Contains(got, "#5678") {
		t.Errorf("expected Riot tag suffix stripped from report, got %q", got)
	}
}

func TestGenerateHorseReport_NoData(t *testing.T) {
	a := &Analyzer{}
	if got := a.GenerateHorseReport(nil); got != "【对局战报】暂无对局数据" {
		t.Fatalf("unexpected nil report: %q", got)
	}
	if got := a.GenerateHorseReport(&MatchAnalysisResult{HasData: false}); got != "【对局战报】暂无对局数据" {
		t.Fatalf("unexpected empty report: %q", got)
	}
}

func TestDetectPremadeSquadsAndReportModes(t *testing.T) {
	team := []PlayerAnalysis{
		{SummonerName: "A#1", HorseTier: "s", HorseRank: "S 上等", HorseName: "全场掌舵者", Streak: 4, TotalGames: 10, WinRate: 70, KDA: 4.0, recentGameIDs: []int64{101, 102, 103}},
		{SummonerName: "B#2", HorseTier: "a", HorseRank: "A 中等", HorseName: "中流砥柱", TotalGames: 10, WinRate: 50, KDA: 2.5, recentGameIDs: []int64{101, 102, 200}},
		{SummonerName: "C#3", HorseTier: "d", HorseRank: "D 劣等", HorseName: "下水道纯牛马", Streak: -4, IsTilted: true, TotalGames: 10, WinRate: 20, KDA: 1.1, recentGameIDs: []int64{301, 302}},
	}
	detectPremadeSquads(team)

	if team[0].PremadeGroup != "A" || team[0].PremadeSize != 2 || team[1].PremadeGroup != "A" || team[1].PremadeSize != 2 {
		t.Fatalf("expected A and B in premade group A(2), got %+v %+v", team[0], team[1])
	}
	if team[2].PremadeGroup != "" {
		t.Fatalf("expected C not in premade group, got %q", team[2].PremadeGroup)
	}

	a := &Analyzer{}
	res := &MatchAnalysisResult{Phase: "ChampSelect", HasData: true, BlueTeam: team}
	if s := a.GenerateHorseReportWithMode(res, "summary"); !strings.Contains(s, "我方大核") || !strings.Contains(s, "我方防崩") {
		t.Fatalf("unexpected summary report: %q", s)
	}
	if s := a.GenerateHorseReportWithMode(res, "streaks"); !strings.Contains(s, "4连胜") || !strings.Contains(s, "4连败") || !strings.Contains(s, "车队") {
		t.Fatalf("unexpected streaks report: %q", s)
	}
}

func TestComputeTodayStatsAndTiltWarning(t *testing.T) {
	now := time.Date(2026, 12, 6, 15, 0, 0, 0, time.Local)
	yesterday := now.Add(-24 * time.Hour)
	samples := []todayGameSample{
		{GameCreationMs: now.Add(-10 * time.Minute).UnixMilli(), Win: false, Kills: 3, Deaths: 7, Assists: 5},
		{GameCreationMs: now.Add(-40 * time.Minute).UnixMilli(), Win: false, Kills: 2, Deaths: 8, Assists: 4},
		{GameCreationMs: now.Add(-70 * time.Minute).UnixMilli(), Win: false, Kills: 4, Deaths: 6, Assists: 6},
		{GameCreationMs: now.Add(-100 * time.Minute).UnixMilli(), Win: true, Kills: 10, Deaths: 2, Assists: 9},
		{GameCreationMs: yesterday.UnixMilli(), Win: true, Kills: 20, Deaths: 1, Assists: 10}, // ignored
	}

	st := computeTodayStats(samples, now, 3)
	if st.Games != 4 || st.Wins != 1 || st.Losses != 3 {
		t.Fatalf("unexpected games/wins/losses: %+v", st)
	}
	if st.CurrentStreak != -3 || !st.TiltWarning {
		t.Fatalf("expected -3 loss streak with TiltWarning=true, got %+v", st)
	}
}

func TestFilterPlayableChampions(t *testing.T) {
	raw := []rawChampionSummary{
		{ID: -1, Name: "None", Alias: "None"},
		{ID: 222, Name: "金克丝", Alias: "Jinx"},
		{ID: 3151, Name: "金克丝", Alias: "Strawberry_Jinx"},
		{ID: 157, Name: "亚索", Alias: "Yasuo"},
		{ID: 60157, Name: "亚索", Alias: "Ruby_Yasuo"},
		{ID: 222, Name: "金克丝", Alias: "Jinx"},
		{ID: 81, Name: "伊泽瑞尔", Alias: "Ezreal"},
	}
	got := filterPlayableChampions(raw)
	if len(got) != 3 {
		t.Fatalf("expected 3 unique playable champions, got %d: %+v", len(got), got)
	}
	if got[0].ID != 81 || got[1].ID != 157 || got[2].ID != 222 {
		t.Fatalf("unexpected filtered order/ids: %+v", got)
	}
}
