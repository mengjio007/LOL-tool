package analysis

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"lol/internal/config"
	"lol/internal/db"
	"lol/internal/lcu"
)

type ChampionStat struct {
	ChampionID   int     `json:"championId"`
	ChampionName string  `json:"championName"`
	Games        int     `json:"games"`
	Wins         int     `json:"wins"`
	WinRate      float64 `json:"winRate"`
}

type RecentMatchItem struct {
	GameID       int64  `json:"gameId"`
	QueueID      int    `json:"queueId"`
	QueueName    string `json:"queueName"`
	GameMode     string `json:"gameMode"`
	GameCreation int64  `json:"gameCreation"`
	GameDuration int    `json:"gameDuration"`
	ChampionID   int    `json:"championId"`
	ChampionName string `json:"championName"`
	ChampLevel   int    `json:"champLevel"`
	Win          bool   `json:"win"`
	Kills        int    `json:"kills"`
	Deaths       int    `json:"deaths"`
	Assists      int    `json:"assists"`
	DamageDealt  int    `json:"damageDealt"`
	DamageTaken  int    `json:"damageTaken"`
	GoldEarned   int    `json:"goldEarned"`
	CS           int    `json:"cs"`
	Items        []int  `json:"items"`
	MultiKill    string `json:"multiKill,omitempty"`
}

func queueIDToName(queueID int, gameMode string) string {
	switch queueID {
	case 420:
		return "单双排位"
	case 440:
		return "灵活组排"
	case 450:
		return "极地大乱斗"
	case 430, 400:
		return "匹配模式"
	case 1700:
		return "斗魂竞技场"
	case 900, 1900:
		return "无限火力"
	case 1020:
		return "克隆模式"
	}
	switch strings.ToUpper(gameMode) {
	case "ARAM":
		return "极地大乱斗"
	case "CHERRY":
		return "斗魂竞技场"
	case "URF":
		return "无限火力"
	case "CLASSIC":
		return "召唤师峡谷"
	default:
		if gameMode != "" {
			return gameMode
		}
		return "常规对局"
	}
}

type PlayerAnalysis struct {
	SummonerID       int64          `json:"summonerId"`
	Puuid            string         `json:"puuid"`
	SummonerName     string         `json:"summonerName"`
	Team             string         `json:"team"` // "blue" or "red"
	IsSelf           bool           `json:"isSelf"`
	Role             string         `json:"role"`
	RankTier         string         `json:"rankTier"` // e.g. "钻石 II"
	TotalGames       int            `json:"totalGames"`
	Wins             int            `json:"wins"`
	Losses           int            `json:"losses"`
	WinRate          float64        `json:"winRate"` // 0.0 ~ 100.0
	AvgKills         float64        `json:"avgKills"`
	AvgDeaths        float64        `json:"avgDeaths"`
	AvgAssists       float64        `json:"avgAssists"`
	AvgKP            float64        `json:"avgKp"`
	KDA              float64        `json:"kda"`

	// 6-Tier Architecture & Composite Score
	Score            int            `json:"score"`           // 综合战力分，基准 100
	HorseTier        string         `json:"horseTier"`       // "s_plus", "s", "a", "b", "c", "d"
	HorseRank        string         `json:"horseRank"`       // "S+ 特等", "S 上等", "A 中等", "B 次等", "C 下等", "D 劣等"
	HorseName        string         `json:"horseName"`       // "降维通天代", "全场掌舵者", "中流砥柱", "状态摇摆者", "红温突破口", "下水道纯牛马"
	HorseTag         string         `json:"horseTag"`        // e.g. "输出占比35%/五杀收割"

	// Tactical & Combat Metrics
	AvgDamage        int            `json:"avgDamage"`       // 场均输出伤害
	AvgDamageTaken   int            `json:"avgDamageTaken"`  // 场均承伤
	AvgMitigated     int            `json:"avgMitigated"`    // 场均伤害减免
	AvgHeal          int            `json:"avgHeal"`         // 场均治疗与护盾
	AvgTurretDamage  int            `json:"avgTurretDamage"` // 场均拆塔伤害
	DamageShare      float64        `json:"damageShare"`     // 全队伤害占比 (0.0 ~ 100.0)
	DamageTakenShare float64        `json:"damageTakenShare"`// 全队承伤占比 (0.0 ~ 100.0)
	HealShare        float64        `json:"healShare"`       // 全队治疗占比 (0.0 ~ 100.0)
	GuardianRatio    float64        `json:"guardianRatio"`   // 守护者系列出装占比 (0.0 ~ 100.0)
	PentaCount       int            `json:"pentaCount"`      // 近期五杀次数
	QuadraCount      int            `json:"quadraCount"`     // 近期四杀次数
	TripleCount      int            `json:"tripleCount"`     // 近期三杀次数
	Streak           int            `json:"streak"`          // 当前连胜(>0)或连败(<0)
	IsTilted         bool           `json:"isTilted"`        // 是否当天连败破防

	Tags             []string          `json:"tags"`
	TopChampions     []ChampionStat    `json:"topChampions"`
	RecentMatches    []RecentMatchItem `json:"recentMatches"`
	PremadeGroup     string            `json:"premadeGroup"` // "A", "B", ... when premade squad detected
	PremadeSize      int            `json:"premadeSize"`  // 2, 3, 4, 5
	UserTag          string         `json:"userTag"`      // "carry", "troll", "toxic", "afk", "note"
	UserNote         string         `json:"userNote"`
	recentGameIDs    []int64
}

type MatchAnalysisResult struct {
	Phase       string           `json:"phase"`
	HasData     bool             `json:"hasData"`
	BlueTeam    []PlayerAnalysis `json:"blueTeam"`
	RedTeam     []PlayerAnalysis `json:"redTeam"`
	LastUpdated string           `json:"lastUpdated"`
}

type TodayStats struct {
	Date          string  `json:"date"`
	Games         int     `json:"games"`
	Wins          int     `json:"wins"`
	Losses        int     `json:"losses"`
	WinRate       float64 `json:"winRate"`
	CurrentStreak int     `json:"currentStreak"` // >0 win streak, <0 loss streak
	AvgKDA        float64 `json:"avgKda"`
	TiltWarning   bool    `json:"tiltWarning"`
}

type ChampionOption struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type GameTeamTotals struct {
	TeamDamage      map[int]int
	TeamDamageTaken map[int]int
	TeamHeal        map[int]int
	TeamPlayerCount map[int]int
}

type Analyzer struct {
	client       *lcu.Client
	championsMu  sync.RWMutex
	championDict map[int]string
	gamesMu      sync.RWMutex
	gameStats    map[int64]*GameTeamTotals
	fetchSem     chan struct{} // 全局并发限流槽位，保护本地客户端不被高并发连接打崩
}

func NewAnalyzer(client *lcu.Client) *Analyzer {
	return &Analyzer{
		client:       client,
		championDict: make(map[int]string),
		gameStats:    make(map[int64]*GameTeamTotals),
		fetchSem:     make(chan struct{}, 8), // 最多同时 8 个请求打向 LCU
	}
}

func (a *Analyzer) getGameTeamTotals(gameID int64) *GameTeamTotals {
	if a == nil || a.client == nil || gameID == 0 {
		return nil
	}
	a.gamesMu.RLock()
	cached, ok := a.gameStats[gameID]
	a.gamesMu.RUnlock()
	if ok {
		return cached
	}

	// 全局限流控制：进入并发限制管道
	if a.fetchSem != nil {
		a.fetchSem <- struct{}{}
		defer func() { <-a.fetchSem }()
	}

	// 获取锁后二次检查缓存，避免并发重复抓取相同对局
	a.gamesMu.RLock()
	cached, ok = a.gameStats[gameID]
	a.gamesMu.RUnlock()
	if ok {
		return cached
	}

	status, body, err := a.client.Request(http.MethodGet, fmt.Sprintf("/lol-match-history/v1/games/%d", gameID), nil)
	if err != nil || status != http.StatusOK {
		return nil
	}

	var game struct {
		Participants []struct {
			TeamID int `json:"teamId"`
			Stats  struct {
				TotalDamageDealtToChampions int `json:"totalDamageDealtToChampions"`
				TotalDamageTaken            int `json:"totalDamageTaken"`
				TotalHeal                   int `json:"totalHeal"`
			} `json:"stats"`
		} `json:"participants"`
	}
	if err := json.Unmarshal(body, &game); err != nil || len(game.Participants) == 0 {
		return nil
	}

	totals := &GameTeamTotals{
		TeamDamage:      make(map[int]int),
		TeamDamageTaken: make(map[int]int),
		TeamHeal:        make(map[int]int),
		TeamPlayerCount: make(map[int]int),
	}
	for _, p := range game.Participants {
		totals.TeamDamage[p.TeamID] += p.Stats.TotalDamageDealtToChampions
		totals.TeamDamageTaken[p.TeamID] += p.Stats.TotalDamageTaken
		totals.TeamHeal[p.TeamID] += p.Stats.TotalHeal
		totals.TeamPlayerCount[p.TeamID]++
	}

	a.gamesMu.Lock()
	if len(a.gameStats) > 500 {
		a.gameStats = make(map[int64]*GameTeamTotals)
	}
	a.gameStats[gameID] = totals
	a.gamesMu.Unlock()

	return totals
}

// LoadChampions caches champion ID to Chinese name mapping
func (a *Analyzer) LoadChampions() {
	defer func() {
		if r := recover(); r != nil {
			// ignore panic in background champion loading
		}
	}()
	if a == nil || a.client == nil {
		return
	}
	status, body, err := a.client.Request(http.MethodGet, "/lol-game-data/assets/v1/champion-summary.json", nil)
	if err != nil || status != http.StatusOK {
		return
	}

	var champions []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &champions); err == nil {
		a.championsMu.Lock()
		for _, c := range champions {
			a.championDict[c.ID] = c.Name
		}
		a.championsMu.Unlock()
	}
}

func (a *Analyzer) getChampionName(id int) string {
	if a == nil {
		return fmt.Sprintf("英雄%d", id)
	}
	a.championsMu.RLock()
	defer a.championsMu.RUnlock()
	if name, ok := a.championDict[id]; ok && name != "" {
		return name
	}
	return fmt.Sprintf("英雄%d", id)
}

func (a *Analyzer) getRankTier(puuid string) string {
	if a == nil || a.client == nil || puuid == "" {
		return "未定级"
	}
	status, body, err := a.client.Request(http.MethodGet, fmt.Sprintf("/lol-ranked/v1/ranked-stats/%s", puuid), nil)
	if err != nil || status != http.StatusOK {
		return "未定级"
	}

	var ranked struct {
		Queues []struct {
			QueueType    string `json:"queueType"`
			Tier         string `json:"tier"`
			Division     string `json:"division"`
			LeaguePoints int    `json:"leaguePoints"`
		} `json:"queues"`
	}
	if err := json.Unmarshal(body, &ranked); err != nil {
		return "未定级"
	}

	tierMap := map[string]string{
		"IRON": "黑铁", "BRONZE": "青铜", "SILVER": "白银", "GOLD": "黄金",
		"PLATINUM": "铂金", "EMERALD": "翡翠", "DIAMOND": "钻石",
		"MASTER": "大师", "GRANDMASTER": "宗师", "CHALLENGER": "王者",
	}

	for _, q := range ranked.Queues {
		if q.QueueType == "RANKED_SOLO_5x5" && q.Tier != "" && q.Tier != "NONE" {
			cnTier := tierMap[q.Tier]
			if cnTier == "" {
				cnTier = q.Tier
			}
			if q.Division != "" && q.Division != "NA" {
				return fmt.Sprintf("%s %s (%d LP)", cnTier, q.Division, q.LeaguePoints)
			}
			return fmt.Sprintf("%s (%d LP)", cnTier, q.LeaguePoints)
		}
	}
	return "无单排段位"
}

// resolvePlayerInfo retrieves the player's Riot ID (GameName#TagLine) or displayName
func (a *Analyzer) resolvePlayerInfo(summonerID int64, puuid string) (resolvedName string, resolvedPuuid string, resolvedID int64) {
	defer func() {
		if r := recover(); r != nil {
			resolvedName = ""
		}
	}()
	resolvedPuuid = puuid
	resolvedID = summonerID

	if a == nil || a.client == nil {
		return "", resolvedPuuid, resolvedID
	}

	// 1. Try v2 puuid endpoint if puuid is present
	if puuid != "" {
		status, body, err := a.client.Request(http.MethodGet, fmt.Sprintf("/lol-summoner/v2/summoners/puuid/%s", puuid), nil)
		if err == nil && status == http.StatusOK {
			var summ struct {
				SummonerID  int64  `json:"summonerId"`
				Puuid       string `json:"puuid"`
				DisplayName string `json:"displayName"`
				GameName    string `json:"gameName"`
				TagLine     string `json:"tagLine"`
			}
			if err := json.Unmarshal(body, &summ); err == nil {
				if summ.SummonerID > 0 && resolvedID == 0 {
					resolvedID = summ.SummonerID
				}
				if summ.GameName != "" {
					if summ.TagLine != "" {
						resolvedName = fmt.Sprintf("%s#%s", summ.GameName, summ.TagLine)
					} else {
						resolvedName = summ.GameName
					}
					return resolvedName, resolvedPuuid, resolvedID
				} else if summ.DisplayName != "" {
					resolvedName = summ.DisplayName
					return resolvedName, resolvedPuuid, resolvedID
				}
			}
		}
	}

	// 2. Try v1 summonerId endpoint if summonerID is present
	if summonerID > 0 {
		status, body, err := a.client.Request(http.MethodGet, fmt.Sprintf("/lol-summoner/v1/summoners/%d", summonerID), nil)
		if err == nil && status == http.StatusOK {
			var summ struct {
				SummonerID  int64  `json:"summonerId"`
				Puuid       string `json:"puuid"`
				DisplayName string `json:"displayName"`
				GameName    string `json:"gameName"`
				TagLine     string `json:"tagLine"`
			}
			if err := json.Unmarshal(body, &summ); err == nil {
				if summ.Puuid != "" && resolvedPuuid == "" {
					resolvedPuuid = summ.Puuid
				}
				if summ.GameName != "" {
					if summ.TagLine != "" {
						resolvedName = fmt.Sprintf("%s#%s", summ.GameName, summ.TagLine)
					} else {
						resolvedName = summ.GameName
					}
					return resolvedName, resolvedPuuid, resolvedID
				} else if summ.DisplayName != "" {
					resolvedName = summ.DisplayName
					return resolvedName, resolvedPuuid, resolvedID
				}
			}
		}
	}

	return "", resolvedPuuid, resolvedID
}

// AnalyzePlayer evaluates a single player's recent 10 games
func (a *Analyzer) AnalyzePlayer(summonerID int64, puuid, name, team, role string) (res PlayerAnalysis) {
	defer func() {
		if r := recover(); r != nil {
			res = PlayerAnalysis{
				SummonerID:   summonerID,
				Puuid:        puuid,
				SummonerName: name,
				Team:         team,
				Role:         role,
				RankTier:     "分析异常",
				Tags:         make([]string, 0),
				TopChampions: make([]ChampionStat, 0),
				HorseTier:    "mid",
				HorseName:    "中等马",
				HorseTag:     "数据异常",
			}
		}
	}()

	res = PlayerAnalysis{
		SummonerID:   summonerID,
		Puuid:        puuid,
		SummonerName: name,
		Team:         team,
		Role:         role,
		RankTier:     "查询中...",
		Tags:         make([]string, 0),
		TopChampions: make([]ChampionStat, 0),
		HorseTier:    "mid",
		HorseName:    "中等马",
		HorseTag:     "稳健发挥",
	}

	if a == nil || a.client == nil {
		res.HorseTag = "客户端未连接"
		return res
	}

	// Always resolve name if empty or generic placeholder
	if res.SummonerName == "" || res.SummonerName == "队友" || res.SummonerName == "对手" || res.SummonerName == "未知玩家" {
		rName, rPuuid, rID := a.resolvePlayerInfo(summonerID, puuid)
		if rName != "" {
			res.SummonerName = rName
		}
		if puuid == "" && rPuuid != "" {
			puuid = rPuuid
			res.Puuid = rPuuid
		}
		if res.SummonerID == 0 && rID > 0 {
			res.SummonerID = rID
		}
	}

	if puuid == "" {
		res.HorseTag = "未获取到ID"
		return res
	}

	// Fetch rank tier
	res.RankTier = a.getRankTier(puuid)

	// Fetch recent 20 matches (大样本检验)
	url := fmt.Sprintf("/lol-match-history/v1/products/lol/%s/matches?begIndex=0&endIndex=19", puuid)
	status, body, err := a.client.Request(http.MethodGet, url, nil)
	if err != nil || status != http.StatusOK {
		res.HorseTag = "战绩不公开或无记录"
		return res
	}

	var matchData struct {
		Games struct {
			Games []struct {
				GameID       int64  `json:"gameId"`
				QueueID      int    `json:"queueId"`
				GameMode     string `json:"gameMode"`
				GameCreation int64  `json:"gameCreation"`
				GameDuration int    `json:"gameDuration"`
				Participants []struct {
					ParticipantID int `json:"participantId"`
					TeamID        int `json:"teamId"`
					ChampionID    int `json:"championId"`
					Stats         struct {
						Win                         bool `json:"win"`
						Kills                       int  `json:"kills"`
						Deaths                      int  `json:"deaths"`
						Assists                     int  `json:"assists"`
						TotalDamageDealtToChampions int  `json:"totalDamageDealtToChampions"`
						TotalDamageTaken            int  `json:"totalDamageTaken"`
						DamageSelfMitigated         int  `json:"damageSelfMitigated"`
						TotalHeal                   int  `json:"totalHeal"`
						DamageDealtToTurrets        int  `json:"damageDealtToTurrets"`
						TimeCCingOthers             int  `json:"timeCCingOthers"`
						Item0                       int  `json:"item0"`
						Item1                       int  `json:"item1"`
						Item2                       int  `json:"item2"`
						Item3                       int  `json:"item3"`
						Item4                       int  `json:"item4"`
						Item5                       int  `json:"item5"`
						Item6                       int  `json:"item6"`
						GoldEarned                  int  `json:"goldEarned"`
						TotalMinionsKilled          int  `json:"totalMinionsKilled"`
						NeutralMinionsKilled        int  `json:"neutralMinionsKilled"`
						ChampLevel                  int  `json:"champLevel"`
						PentaKills                  int  `json:"pentaKills"`
						QuadraKills                 int  `json:"quadraKills"`
						TripleKills                 int  `json:"tripleKills"`
						FirstBloodKill              bool `json:"firstBloodKill"`
					} `json:"stats"`
				} `json:"participants"`
				ParticipantIdentities []struct {
					ParticipantID int `json:"participantId"`
					Player        struct {
						Puuid        string `json:"puuid"`
						GameName     string `json:"gameName"`
						TagLine      string `json:"tagLine"`
						SummonerName string `json:"summonerName"`
					} `json:"player"`
				} `json:"participantIdentities"`
			} `json:"games"`
		} `json:"games"`
	}

	if err := json.Unmarshal(body, &matchData); err != nil || len(matchData.Games.Games) == 0 {
		res.HorseRank = "B 次等"
		res.HorseTier = "b"
		res.HorseName = "状态摇摆者"
		res.HorseTag = "暂无近期对局"
		return res
	}

	games := matchData.Games.Games

	for _, g := range games {
		if g.GameID > 0 {
			res.recentGameIDs = append(res.recentGameIDs, g.GameID)
		}
	}

	// Concurrently prefetch full game stats for uncached matches
	var uncachedIDs []int64
	for _, g := range games {
		if g.GameID > 0 {
			a.gamesMu.RLock()
			_, ok := a.gameStats[g.GameID]
			a.gamesMu.RUnlock()
			if !ok {
				uncachedIDs = append(uncachedIDs, g.GameID)
			}
		}
	}
	if len(uncachedIDs) > 0 {
		var wg sync.WaitGroup
		for _, gid := range uncachedIDs {
			wg.Add(1)
			go func(id int64) {
				defer wg.Done()
				a.getGameTeamTotals(id)
			}(gid)
		}
		wg.Wait()
	}

	totalKills, totalDeaths, totalAssists := 0, 0, 0
	totalDmg, totalTank, totalMitigated, totalHeal, totalTurretDmg, totalCC := 0, 0, 0, 0, 0, 0
	pentaCount, quadraCount, tripleCount, fbCount := 0, 0, 0, 0
	dmgShareSum, tankShareSum, healShareSum := 0.0, 0.0, 0.0
	shareCount := 0
	guardianGamesCount := 0
	validGuardianGamesCount := 0
	streakDeathsSum := 0

	champMap := make(map[int]*ChampionStat)
	streak := 0
	streakDecided := false

	for i, g := range games {
		targetPartID := -1
		for _, pi := range g.ParticipantIdentities {
			if pi.Player.Puuid == puuid {
				targetPartID = pi.ParticipantID
				if res.SummonerName == "" || res.SummonerName == "队友" || res.SummonerName == "对手" || res.SummonerName == "未知玩家" {
					if pi.Player.GameName != "" {
						if pi.Player.TagLine != "" {
							res.SummonerName = fmt.Sprintf("%s#%s", pi.Player.GameName, pi.Player.TagLine)
						} else {
							res.SummonerName = pi.Player.GameName
						}
					} else if pi.Player.SummonerName != "" {
						res.SummonerName = pi.Player.SummonerName
					}
				}
				break
			}
		}

		if targetPartID == -1 && len(g.Participants) > 0 {
			targetPartID = 1
		}

		// Find target team ID
		targetTeamID := 100
		for idx, p := range g.Participants {
			pID := p.ParticipantID
			if pID == 0 {
				pID = idx + 1
			}
			if pID == targetPartID {
				if p.TeamID != 0 {
					targetTeamID = p.TeamID
				} else if idx >= 5 {
					targetTeamID = 200
				}
				break
			}
		}

		teamDmg, teamTank, teamHeal := 0, 0, 0
		playerCount := 0
		if totals := a.getGameTeamTotals(g.GameID); totals != nil {
			teamDmg = totals.TeamDamage[targetTeamID]
			teamTank = totals.TeamDamageTaken[targetTeamID]
			teamHeal = totals.TeamHeal[targetTeamID]
			playerCount = totals.TeamPlayerCount[targetTeamID]
		}

		for idx, p := range g.Participants {
			pID := p.ParticipantID
			if pID == 0 {
				pID = idx + 1
			}
			if pID == targetPartID || len(g.Participants) == 1 {
				res.TotalGames++
				if p.Stats.Win {
					res.Wins++
					if !streakDecided {
						if streak >= 0 {
							streak++
						} else {
							streakDecided = true
						}
					}
				} else {
					res.Losses++
					if !streakDecided {
						if streak <= 0 {
							streak--
							streakDeathsSum += p.Stats.Deaths
						} else {
							streakDecided = true
						}
					}
				}

				totalKills += p.Stats.Kills
				totalDeaths += p.Stats.Deaths
				totalAssists += p.Stats.Assists

				totalDmg += p.Stats.TotalDamageDealtToChampions
				totalTank += p.Stats.TotalDamageTaken
				totalMitigated += p.Stats.DamageSelfMitigated
				totalHeal += p.Stats.TotalHeal
				totalTurretDmg += p.Stats.DamageDealtToTurrets
				totalCC += p.Stats.TimeCCingOthers

				pentaCount += p.Stats.PentaKills
				quadraCount += p.Stats.QuadraKills
				tripleCount += p.Stats.TripleKills
				if p.Stats.FirstBloodKill {
					fbCount++
				}

				// Calculate team shares from full game details
				if teamDmg > 0 && playerCount > 1 {
					dmgShareSum += (float64(p.Stats.TotalDamageDealtToChampions) / float64(teamDmg)) * 100.0
					if teamTank > 0 {
						tankShareSum += (float64(p.Stats.TotalDamageTaken) / float64(teamTank)) * 100.0
					}
					if teamHeal > 0 {
						healShareSum += (float64(p.Stats.TotalHeal) / float64(teamHeal)) * 100.0
					}
					shareCount++
				}

				// Check Guardian Items: 2051(号角), 3112(宝珠), 3177(战刃), 3184(战锤)
				hasGuardian := false
				inventory := []int{p.Stats.Item0, p.Stats.Item1, p.Stats.Item2, p.Stats.Item3, p.Stats.Item4, p.Stats.Item5}
				completedItemsCount := 0
				for _, itemID := range inventory {
					if itemID == 2051 || itemID == 3112 || itemID == 3177 || itemID == 3184 {
						hasGuardian = true
					}
					if itemID > 0 {
						completedItemsCount++
					}
				}

				// Duration-aware Guardian evaluation:
				// If game duration is >= 20 mins (1200s) and player has 5-6 full items, selling Guardian is standard; don't penalize.
				if hasGuardian {
					guardianGamesCount++
					validGuardianGamesCount++
				} else if g.GameDuration < 1140 || completedItemsCount < 5 {
					// Game ended before full build, so missing guardian was an intentional choice
					validGuardianGamesCount++
				}

				// Record champion stat
				cStat, exists := champMap[p.ChampionID]
				if !exists {
					cStat = &ChampionStat{
						ChampionID:   p.ChampionID,
						ChampionName: a.getChampionName(p.ChampionID),
					}
					champMap[p.ChampionID] = cStat
				}
				cStat.Games++
				if p.Stats.Win {
					cStat.Wins++
				}

				multi := ""
				if p.Stats.PentaKills > 0 {
					multi = "五杀"
				} else if p.Stats.QuadraKills > 0 {
					multi = "四杀"
				} else if p.Stats.TripleKills > 0 {
					multi = "三杀"
				}
				res.RecentMatches = append(res.RecentMatches, RecentMatchItem{
					GameID:       g.GameID,
					QueueID:      g.QueueID,
					QueueName:    queueIDToName(g.QueueID, g.GameMode),
					GameMode:     g.GameMode,
					GameCreation: g.GameCreation,
					GameDuration: g.GameDuration,
					ChampionID:   p.ChampionID,
					ChampionName: a.getChampionName(p.ChampionID),
					ChampLevel:   p.Stats.ChampLevel,
					Win:          p.Stats.Win,
					Kills:        p.Stats.Kills,
					Deaths:       p.Stats.Deaths,
					Assists:      p.Stats.Assists,
					DamageDealt:  p.Stats.TotalDamageDealtToChampions,
					DamageTaken:  p.Stats.TotalDamageTaken,
					GoldEarned:   p.Stats.GoldEarned,
					CS:           p.Stats.TotalMinionsKilled + p.Stats.NeutralMinionsKilled,
					Items:        []int{p.Stats.Item0, p.Stats.Item1, p.Stats.Item2, p.Stats.Item3, p.Stats.Item4, p.Stats.Item5, p.Stats.Item6},
					MultiKill:    multi,
				})
				break
			}
		}
		if i >= 19 {
			break
		}
	}

	if res.TotalGames > 0 {
		res.WinRate = float64(res.Wins) / float64(res.TotalGames) * 100.0
		res.AvgKills = float64(totalKills) / float64(res.TotalGames)
		res.AvgDeaths = float64(totalDeaths) / float64(res.TotalGames)
		res.AvgAssists = float64(totalAssists) / float64(res.TotalGames)
		res.AvgKP = res.AvgKills + res.AvgAssists
		if totalDeaths > 0 {
			res.KDA = float64(totalKills+totalAssists) / float64(totalDeaths)
		} else {
			res.KDA = float64(totalKills + totalAssists)
		}

		res.AvgDamage = totalDmg / res.TotalGames
		res.AvgDamageTaken = totalTank / res.TotalGames
		res.AvgMitigated = totalMitigated / res.TotalGames
		res.AvgHeal = totalHeal / res.TotalGames
		res.AvgTurretDamage = totalTurretDmg / res.TotalGames
		res.PentaCount = pentaCount
		res.QuadraCount = quadraCount
		res.TripleCount = tripleCount
		res.Streak = streak

		if shareCount > 0 {
			res.DamageShare = dmgShareSum / float64(shareCount)
			res.DamageTakenShare = tankShareSum / float64(shareCount)
			res.HealShare = healShareSum / float64(shareCount)
		} else {
			res.DamageShare = 20.0
			res.DamageTakenShare = 20.0
		}

		if validGuardianGamesCount > 0 {
			res.GuardianRatio = (float64(guardianGamesCount) / float64(validGuardianGamesCount)) * 100.0
		}
	}

	// Top champions
	champList := make([]ChampionStat, 0, len(champMap))
	for _, cs := range champMap {
		if cs.Games > 0 {
			cs.WinRate = float64(cs.Wins) / float64(cs.Games) * 100.0
		}
		champList = append(champList, *cs)
	}
	sort.Slice(champList, func(i, j int) bool {
		return champList[i].Games > champList[j].Games
	})
	if len(champList) > 3 {
		champList = champList[:3]
	}
	res.TopChampions = champList

	// Check Tilt (连败破防红温状态)
	if streak <= -3 {
		avgDeathsInStreak := float64(streakDeathsSum) / float64(-streak)
		if avgDeathsInStreak >= 7.5 || res.AvgKP <= 14.0 {
			res.IsTilted = true
		}
	}

	// ==========================================
	// 2.0 千分制战力评分引擎与多维度自定义加权 (Base: 500 / 0 ~ 1000)
	// ==========================================
	calculateCompositeScoreV2(&res, streak)

	// Generate visual tags
	tags := make([]string, 0)
	if streak >= 3 {
		tags = append(tags, fmt.Sprintf("%d连胜 🔥", streak))
	} else if streak <= -3 {
		tags = append(tags, fmt.Sprintf("%d连败 ⚠️", -streak))
	}

	if res.PentaCount > 0 {
		tags = append(tags, fmt.Sprintf("👑 五杀×%d", res.PentaCount))
	} else if res.QuadraCount > 0 {
		tags = append(tags, fmt.Sprintf("⚔️ 四杀×%d", res.QuadraCount))
	}

	if res.GuardianRatio >= 25.0 {
		tags = append(tags, fmt.Sprintf("🛡️ 守护者偏好 %.0f%%", res.GuardianRatio))
	}

	if res.DamageShare >= 26.0 {
		tags = append(tags, fmt.Sprintf("💥 伤害占比 %.0f%%", res.DamageShare))
	} else if res.DamageTakenShare >= 30.0 {
		tags = append(tags, fmt.Sprintf("🛡️ 承伤占比 %.0f%%", res.DamageTakenShare))
	}

	if res.AvgTurretDamage >= 3200 {
		tags = append(tags, "🏰 拆塔分奴")
	}

	if len(champList) > 0 && champList[0].Games >= 3 {
		tags = append(tags, fmt.Sprintf("常玩%s", champList[0].ChampionName))
	}

	res.Tags = tags
	return res
}

// AnalyzeCurrentMatch inspects champ select or live in-progress game
func (a *Analyzer) AnalyzeCurrentMatch() (*MatchAnalysisResult, error) {
	if a.client == nil {
		return nil, fmt.Errorf("LCU客户端未连接")
	}

	a.LoadChampions()

	// Get local summoner info to accurately detect ally team vs enemy team
	localPuuid := ""
	var localSummID int64
	if curr, err := a.client.GetCurrentSummoner(); err == nil && curr != nil {
		localPuuid = curr.Puuid
		localSummID = curr.SummonerID
	}

	result := &MatchAnalysisResult{
		HasData:     false,
		BlueTeam:    make([]PlayerAnalysis, 0),
		RedTeam:     make([]PlayerAnalysis, 0),
		LastUpdated: time.Now().Format("15:04:05"),
	}

	// 1. Try Champ Select
	csStatus, csBody, err := a.client.Request(http.MethodGet, "/lol-champ-select/v1/session", nil)
	if err == nil && csStatus == http.StatusOK {
		var cs struct {
			MyTeam []struct {
				SummonerID       int64  `json:"summonerId"`
				Puuid            string `json:"puuid"`
				AssignedPosition string `json:"assignedPosition"`
			} `json:"myTeam"`
			TheirTeam []struct {
				SummonerID       int64  `json:"summonerId"`
				Puuid            string `json:"puuid"`
				AssignedPosition string `json:"assignedPosition"`
			} `json:"theirTeam"`
		}

		if err := json.Unmarshal(csBody, &cs); err == nil && len(cs.MyTeam) > 0 {
			result.Phase = "ChampSelect"
			result.HasData = true

			// Check if myTeam members have missing puuids (e.g. ranked solo queue anonymity)
			hasMissingPuuid := false
			for _, m := range cs.MyTeam {
				if m.SummonerID == 0 && m.Puuid == "" {
					hasMissingPuuid = true
					break
				}
			}

			type ChatMember struct {
				Puuid    string `json:"puuid"`
				GameName string `json:"game_name"`
				GameTag  string `json:"game_tag"`
			}
			chatMembers := make([]ChatMember, 0)

			if hasMissingPuuid {
				cStatus, cBody, cErr := a.client.Request(http.MethodGet, "/lol-chat/v1/conversations", nil)
				if cErr == nil && cStatus == http.StatusOK {
					var convs []struct {
						ID   string `json:"id"`
						Type string `json:"type"`
					}
					if json.Unmarshal(cBody, &convs) == nil {
						for _, c := range convs {
							if c.Type == "championSelect" {
								pStatus, pBody, pErr := a.client.Request(http.MethodGet, fmt.Sprintf("/lol-chat/v1/conversations/%s/participants", c.ID), nil)
								if pErr == nil && pStatus == http.StatusOK {
									json.Unmarshal(pBody, &chatMembers)
								}
								break
							}
						}
					}
				}
			}

			var wg sync.WaitGroup
			var mu sync.Mutex

			if len(chatMembers) > 0 {
				for _, cm := range chatMembers {
					if cm.Puuid != "" {
						wg.Add(1)
						go func(pId, gName, gTag string) {
							defer wg.Done()
							defer func() {
								if r := recover(); r != nil {
									// ignore individual player panic
								}
							}()
							fullName := gName
							if gName != "" && gTag != "" {
								fullName = fmt.Sprintf("%s#%s", gName, gTag)
							}
							p := a.AnalyzePlayer(0, pId, fullName, "blue", "")
							if pId == localPuuid {
								p.IsSelf = true
							}
							mu.Lock()
							result.BlueTeam = append(result.BlueTeam, p)
							mu.Unlock()
						}(cm.Puuid, cm.GameName, cm.GameTag)
					}
				}
			} else {
				// Analyze My Team (Blue / Teammates)
				for _, m := range cs.MyTeam {
					if m.SummonerID > 0 || m.Puuid != "" {
						wg.Add(1)
						go func(sId int64, pId, role string) {
							defer wg.Done()
							defer func() {
								if r := recover(); r != nil {
								}
							}()
							p := a.AnalyzePlayer(sId, pId, "", "blue", role)
							if (pId != "" && pId == localPuuid) || (sId > 0 && sId == localSummID) {
								p.IsSelf = true
							}
							mu.Lock()
							result.BlueTeam = append(result.BlueTeam, p)
							mu.Unlock()
						}(m.SummonerID, m.Puuid, m.AssignedPosition)
					}
				}
			}

			// Analyze Their Team (Red / Opponents if visible)
			for _, m := range cs.TheirTeam {
				if m.SummonerID > 0 || m.Puuid != "" {
					wg.Add(1)
					go func(sId int64, pId, role string) {
						defer wg.Done()
						defer func() {
							if r := recover(); r != nil {
							}
						}()
						p := a.AnalyzePlayer(sId, pId, "", "red", role)
						mu.Lock()
						result.RedTeam = append(result.RedTeam, p)
						mu.Unlock()
					}(m.SummonerID, m.Puuid, m.AssignedPosition)
				}
			}

			wg.Wait()
			detectPremadeSquads(result.BlueTeam)
			detectPremadeSquads(result.RedTeam)
			attachPlayerNotes(result)
			return result, nil
		}
	}

	// 2. Try In-Game Gameflow Session
	gfStatus, gfBody, err := a.client.Request(http.MethodGet, "/lol-gameflow/v1/session", nil)
	if err == nil && gfStatus == http.StatusOK {
		var gf struct {
			Phase    string `json:"phase"`
			GameData struct {
				TeamOne []struct {
					SummonerID   int64  `json:"summonerId"`
					SummonerName string `json:"summonerName"`
					Puuid        string `json:"puuid"`
					SelectedRole string `json:"selectedRole"`
				} `json:"teamOne"`
				TeamTwo []struct {
					SummonerID   int64  `json:"summonerId"`
					SummonerName string `json:"summonerName"`
					Puuid        string `json:"puuid"`
					SelectedRole string `json:"selectedRole"`
				} `json:"teamTwo"`
			} `json:"gameData"`
		}

		if err := json.Unmarshal(gfBody, &gf); err == nil && (len(gf.GameData.TeamOne) > 0 || len(gf.GameData.TeamTwo) > 0) {
			result.Phase = gf.Phase
			result.HasData = true

			// Check which team contains the local player:
			// If local player is in TeamTwo, then TeamTwo is 我方 (BlueTeam / "blue") and TeamOne is 敌方 (RedTeam / "red")
			// If local player is in TeamOne (or default), TeamOne is 我方 (BlueTeam / "blue") and TeamTwo is 敌方 (RedTeam / "red")
			isLocalInTeamTwo := false
			for _, p := range gf.GameData.TeamTwo {
				if (localPuuid != "" && p.Puuid == localPuuid) ||
					(localSummID > 0 && p.SummonerID == localSummID) {
					isLocalInTeamTwo = true
					break
				}
			}

			teamOneRoleTag := "blue"
			teamTwoRoleTag := "red"
			if isLocalInTeamTwo {
				teamOneRoleTag = "red"
				teamTwoRoleTag = "blue"
			}

			var wg sync.WaitGroup
			var mu sync.Mutex

			for _, p := range gf.GameData.TeamOne {
				if p.SummonerID > 0 || p.Puuid != "" {
					wg.Add(1)
					go func(sId int64, puuid, name, role string) {
						defer wg.Done()
						defer func() {
							if r := recover(); r != nil {
							}
						}()
						item := a.AnalyzePlayer(sId, puuid, name, teamOneRoleTag, role)
						if (puuid != "" && puuid == localPuuid) || (sId > 0 && sId == localSummID) {
							item.IsSelf = true
						}
						mu.Lock()
						if teamOneRoleTag == "blue" {
							result.BlueTeam = append(result.BlueTeam, item)
						} else {
							result.RedTeam = append(result.RedTeam, item)
						}
						mu.Unlock()
					}(p.SummonerID, p.Puuid, p.SummonerName, p.SelectedRole)
				}
			}

			for _, p := range gf.GameData.TeamTwo {
				if p.SummonerID > 0 || p.Puuid != "" {
					wg.Add(1)
					go func(sId int64, puuid, name, role string) {
						defer wg.Done()
						defer func() {
							if r := recover(); r != nil {
							}
						}()
						item := a.AnalyzePlayer(sId, puuid, name, teamTwoRoleTag, role)
						if (puuid != "" && puuid == localPuuid) || (sId > 0 && sId == localSummID) {
							item.IsSelf = true
						}
						mu.Lock()
						if teamTwoRoleTag == "blue" {
							result.BlueTeam = append(result.BlueTeam, item)
						} else {
							result.RedTeam = append(result.RedTeam, item)
						}
						mu.Unlock()
					}(p.SummonerID, p.Puuid, p.SummonerName, p.SelectedRole)
				}
			}

			wg.Wait()
			detectPremadeSquads(result.BlueTeam)
			detectPremadeSquads(result.RedTeam)
			attachPlayerNotes(result)
			return result, nil
		}
	}

	return result, nil
}

// detectPremadeSquads groups players within the same team who share >= 2 recent match IDs
func detectPremadeSquads(players []PlayerAnalysis) {
	n := len(players)
	if n < 2 {
		return
	}
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			if ra < rb {
				parent[rb] = ra
			} else {
				parent[ra] = rb
			}
		}
	}

	gameSets := make([]map[int64]struct{}, n)
	for i, p := range players {
		if len(p.recentGameIDs) == 0 {
			continue
		}
		s := make(map[int64]struct{}, len(p.recentGameIDs))
		for _, gid := range p.recentGameIDs {
			s[gid] = struct{}{}
		}
		gameSets[i] = s
	}

	for i := 0; i < n; i++ {
		if len(gameSets[i]) == 0 {
			continue
		}
		for j := i + 1; j < n; j++ {
			if len(gameSets[j]) == 0 {
				continue
			}
			shared := 0
			for gid := range gameSets[i] {
				if _, ok := gameSets[j][gid]; ok {
					shared++
					if shared >= 2 {
						union(i, j)
						break
					}
				}
			}
		}
	}

	groups := make(map[int][]int)
	for i := 0; i < n; i++ {
		r := find(i)
		groups[r] = append(groups[r], i)
	}

	var roots []int
	for r, members := range groups {
		if len(members) >= 2 {
			roots = append(roots, r)
		}
	}
	sort.Ints(roots)

	labels := []string{"A", "B", "C", "D"}
	for idx, r := range roots {
		label := fmt.Sprintf("%d", idx+1)
		if idx < len(labels) {
			label = labels[idx]
		}
		members := groups[r]
		for _, mIdx := range members {
			players[mIdx].PremadeGroup = label
			players[mIdx].PremadeSize = len(members)
		}
	}
}

func attachPlayerNotes(res *MatchAnalysisResult) {
	if res == nil {
		return
	}
	store := db.GetStore()
	if store == nil {
		return
	}
	notes, err := store.GetPlayerNotesMap()
	if err != nil || len(notes) == 0 {
		return
	}
	for i := range res.BlueTeam {
		if n, ok := notes[res.BlueTeam[i].Puuid]; ok {
			res.BlueTeam[i].UserTag = n.Tag
			res.BlueTeam[i].UserNote = n.Note
		}
	}
	for i := range res.RedTeam {
		if n, ok := notes[res.RedTeam[i].Puuid]; ok {
			res.RedTeam[i].UserTag = n.Tag
			res.RedTeam[i].UserNote = n.Note
		}
	}
}

func formatTeammateHorse(p PlayerAnalysis) string {
	name := p.SummonerName
	if idx := strings.Index(name, "#"); idx != -1 {
		name = name[:idx]
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "未知玩家"
	}

	rank := strings.ReplaceAll(strings.TrimSpace(p.HorseRank), " ", "")
	horseName := strings.TrimSpace(p.HorseName)
	var tierDesc string
	switch {
	case rank != "" && horseName != "":
		tierDesc = rank + "·" + horseName
	case horseName != "":
		tierDesc = horseName
	case rank != "":
		tierDesc = rank
	default:
		tierDesc = "战力待定"
	}

	if p.TotalGames > 0 {
		return fmt.Sprintf("%s(%s %.0f%%胜 %.1fKDA)", name, tierDesc, p.WinRate, p.KDA)
	}
	if p.HorseTag != "" {
		return fmt.Sprintf("%s(%s·%s)", name, tierDesc, p.HorseTag)
	}
	return fmt.Sprintf("%s(%s)", name, tierDesc)
}

// GenerateHorseReport generates the default per-teammate horse report
func (a *Analyzer) GenerateHorseReport(res *MatchAnalysisResult) string {
	return a.GenerateHorseReportWithMode(res, "teammates")
}

// GenerateHorseReportWithMode generates a report by template mode:
// "teammates" (default): per-teammate horse info (+ enemy highlights when available)
// "summary": concise ally/enemy carry & weak-link summary
// "streaks": hot streak / tilt alerts + premade squad info
func (a *Analyzer) GenerateHorseReportWithMode(res *MatchAnalysisResult, mode string) (report string) {
	defer func() {
		if r := recover(); r != nil {
			report = "【对局战报】解析异常"
		}
	}()
	if res == nil || !res.HasData {
		return "【对局战报】暂无对局数据"
	}

	cleanName := func(raw string) string {
		if idx := strings.Index(raw, "#"); idx != -1 {
			raw = raw[:idx]
		}
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return "未知玩家"
		}
		return raw
	}

	switch mode {
	case "summary":
		var allyTop, allyBottom, enemyTop, enemyBottom []string
		for _, p := range res.BlueTeam {
			name := cleanName(p.SummonerName)
			if (p.HorseTier == "s_plus" || p.HorseTier == "s") && !p.IsSelf {
				allyTop = append(allyTop, fmt.Sprintf("%s(%s)", name, p.HorseRank))
			} else if (p.HorseTier == "d" || p.HorseTier == "c") && !p.IsSelf {
				allyBottom = append(allyBottom, fmt.Sprintf("%s(%s)", name, p.HorseRank))
			}
		}
		for _, p := range res.RedTeam {
			name := cleanName(p.SummonerName)
			if p.HorseTier == "s_plus" || p.HorseTier == "s" {
				enemyTop = append(enemyTop, fmt.Sprintf("%s(%s)", name, p.HorseRank))
			} else if p.HorseTier == "d" || p.HorseTier == "c" {
				enemyBottom = append(enemyBottom, fmt.Sprintf("%s(%s)", name, p.HorseRank))
			}
		}
		var parts []string
		if len(allyTop) > 0 {
			parts = append(parts, "💪我方大核: "+strings.Join(allyTop, ", "))
		}
		if len(allyBottom) > 0 {
			parts = append(parts, "⚠️我方防崩: "+strings.Join(allyBottom, ", "))
		}
		if len(enemyTop) > 0 {
			parts = append(parts, "🚨敌方大爹: "+strings.Join(enemyTop, ", "))
		}
		if len(enemyBottom) > 0 {
			parts = append(parts, "🎯敌方突破口: "+strings.Join(enemyBottom, ", "))
		}
		if len(parts) == 0 {
			return "【对局简报】双方战力均衡，稳扎稳打即可！"
		}
		return "【对局简报】" + strings.Join(parts, " | ")

	case "streaks":
		var hot, tilted, squads []string
		collectTeam := func(prefix string, team []PlayerAnalysis) {
			seenSquad := make(map[string][]string)
			for _, p := range team {
				name := cleanName(p.SummonerName)
				if p.Streak >= 3 {
					hot = append(hot, fmt.Sprintf("%s%s(🔥%d连胜)", prefix, name, p.Streak))
				} else if p.IsTilted || p.Streak <= -3 {
					cnt := -p.Streak
					if cnt < 3 {
						cnt = 3
					}
					tilted = append(tilted, fmt.Sprintf("%s%s(🚨%d连败)", prefix, name, cnt))
				}
				if p.PremadeGroup != "" && p.PremadeSize >= 2 {
					key := prefix + p.PremadeGroup
					seenSquad[key] = append(seenSquad[key], name)
				}
			}
			for key, members := range seenSquad {
				squads = append(squads, fmt.Sprintf("%s车队(%s)", key, strings.Join(members, "+")))
			}
		}
		collectTeam("我方", res.BlueTeam)
		collectTeam("敌方", res.RedTeam)

		var parts []string
		if len(hot) > 0 {
			parts = append(parts, "连胜手感: "+strings.Join(hot, ", "))
		}
		if len(tilted) > 0 {
			parts = append(parts, "连败预警: "+strings.Join(tilted, ", "))
		}
		if len(squads) > 0 {
			parts = append(parts, "开黑车队: "+strings.Join(squads, "; "))
		}
		if len(parts) == 0 {
			return "【状态预警】当前未检测到明显连胜/连败或开黑车队"
		}
		return "【状态预警】" + strings.Join(parts, " | ")
	}

	// Default: "teammates"
	var allyEntries []string
	for _, p := range res.BlueTeam {
		entry := formatTeammateHorse(p)
		if p.PremadeGroup != "" && p.PremadeSize >= 2 {
			entry += fmt.Sprintf("[车队%s]", p.PremadeGroup)
		}
		allyEntries = append(allyEntries, entry)
	}

	var enemyTop []string
	var enemyBottom []string
	for _, p := range res.RedTeam {
		name := cleanName(p.SummonerName)
		if p.HorseTier == "s_plus" || p.HorseTier == "s" {
			enemyTop = append(enemyTop, fmt.Sprintf("%s(%s,%s)", name, p.HorseRank, p.HorseTag))
		} else if p.HorseTier == "d" || p.HorseTier == "c" {
			enemyBottom = append(enemyBottom, fmt.Sprintf("%s(%s,突破口)", name, p.HorseRank))
		}
	}

	var sections []string
	if len(allyEntries) > 0 {
		sections = append(sections, "【队友马匹】"+strings.Join(allyEntries, " | "))
	}
	if len(enemyTop) > 0 {
		sections = append(sections, fmt.Sprintf("🚨敌方通天大爹: %s", strings.Join(enemyTop, "; ")))
	}
	if len(enemyBottom) > 0 {
		sections = append(sections, fmt.Sprintf("🎯敌方下水道突破口: %s", strings.Join(enemyBottom, "; ")))
	}

	if len(sections) == 0 {
		return "【对局战报】暂无队友战绩数据"
	}
	return strings.Join(sections, " | ")
}

// SearchAndAnalyzePlayer searches for a summoner by name, riot id, or puuid, and runs the 6-tier combat analysis
func (a *Analyzer) SearchAndAnalyzePlayer(query string) (*PlayerAnalysis, error) {
	defer func() {
		if r := recover(); r != nil {
			// recover from any unexpected panic
		}
	}()

	if a == nil || a.client == nil {
		return nil, fmt.Errorf("英雄联盟客户端未连接，请先启动游戏客户端")
	}

	query = strings.TrimSpace(query)

	var targetSummonerID int64
	var targetPuuid string
	var targetName string

	// 1. If query is empty or asking for self, fetch current summoner
	if query == "" || query == "我" || query == "self" || query == "当前账号" || query == "我自己" {
		curr, err := a.client.GetCurrentSummoner()
		if err != nil {
			return nil, fmt.Errorf("获取当前登录账号失败: %w", err)
		}
		targetSummonerID = curr.SummonerID
		targetPuuid = curr.Puuid
		targetName = curr.DisplayName
	} else if len(query) > 40 && !strings.Contains(query, "#") && !strings.Contains(query, " ") {
		// 2. Query looks like a PUUID
		targetPuuid = query
	} else {
		// 3. Query is a summoner name or Riot ID (e.g. "GameName#Tag" or "Name")
		// Strategy A: /lol-summoner/v1/summoners?name=<name>
		status, body, err := a.client.Request(http.MethodGet, "/lol-summoner/v1/summoners?name="+url.QueryEscape(query), nil)
		if err == nil && status == http.StatusOK {
			var s lcu.SummonerInfo
			if json.Unmarshal(body, &s) == nil && (s.SummonerID > 0 || s.Puuid != "") {
				targetSummonerID = s.SummonerID
				targetPuuid = s.Puuid
				targetName = s.DisplayName
			}
		}

		// Strategy B: If query contains '#', try searching by gameName
		if targetSummonerID == 0 && targetPuuid == "" && strings.Contains(query, "#") {
			parts := strings.SplitN(query, "#", 2)
			gameName := parts[0]
			status, body, err := a.client.Request(http.MethodGet, "/lol-summoner/v1/summoners?name="+url.QueryEscape(gameName), nil)
			if err == nil && status == http.StatusOK {
				var s lcu.SummonerInfo
				if json.Unmarshal(body, &s) == nil && (s.SummonerID > 0 || s.Puuid != "") {
					targetSummonerID = s.SummonerID
					targetPuuid = s.Puuid
					targetName = s.DisplayName
				}
			}
		}

		// Strategy C: POST /lol-summoner/v2/summoners/names with [query]
		if targetSummonerID == 0 && targetPuuid == "" {
			reqBody, _ := json.Marshal([]string{query})
			status, body, err := a.client.Request(http.MethodPost, "/lol-summoner/v2/summoners/names", reqBody)
			if err == nil && status == http.StatusOK {
				var list []lcu.SummonerInfo
				if json.Unmarshal(body, &list) == nil && len(list) > 0 {
					targetSummonerID = list[0].SummonerID
					targetPuuid = list[0].Puuid
					targetName = list[0].DisplayName
				}
			}
		}

		// Strategy D: Search friend list /lol-chat/v1/friends
		if targetSummonerID == 0 && targetPuuid == "" {
			status, body, err := a.client.Request(http.MethodGet, "/lol-chat/v1/friends", nil)
			if err == nil && status == http.StatusOK {
				var friends []struct {
					SummonerID int64  `json:"summonerId"`
					Puuid      string `json:"puuid"`
					Name       string `json:"name"`
					GameName   string `json:"gameName"`
					GameTag    string `json:"gameTag"`
				}
				if json.Unmarshal(body, &friends) == nil {
					lowerQuery := strings.ToLower(query)
					for _, f := range friends {
						fullName := strings.ToLower(fmt.Sprintf("%s#%s", f.GameName, f.GameTag))
						if strings.ToLower(f.Name) == lowerQuery || strings.ToLower(f.GameName) == lowerQuery || fullName == lowerQuery {
							targetSummonerID = f.SummonerID
							targetPuuid = f.Puuid
							if f.GameName != "" {
								targetName = fmt.Sprintf("%s#%s", f.GameName, f.GameTag)
							} else {
								targetName = f.Name
							}
							break
						}
					}
				}
			}
		}
	}

	if targetSummonerID == 0 && targetPuuid == "" {
		return nil, fmt.Errorf("未找到召唤师「%s」，请确认名称是否正确", query)
	}

	// Run player analysis using the 5-pillar composite scoring engine
	res := a.AnalyzePlayer(targetSummonerID, targetPuuid, targetName, "blue", "NONE")
	if res.TotalGames == 0 && res.SummonerName == "" {
		return nil, fmt.Errorf("未能拉取到该玩家近期的有效对局记录")
	}

	return &res, nil
}

func calculateCompositeScoreV2(res *PlayerAnalysis, streak int) {
	algoCfg := config.Get().Algorithm
	weights := algoCfg
	if !weights.CustomWeightsEnabled {
		weights = config.DefaultAlgorithm
	}

	// 1. 输出压制分 (0 ~ 100)
	var dmgSub float64
	if res.DamageShare >= 34.0 {
		dmgSub = 100
	} else if res.DamageShare >= 29.0 {
		dmgSub = 88
	} else if res.DamageShare >= 25.0 {
		dmgSub = 75
	} else if res.DamageShare >= 21.0 {
		dmgSub = 62
	} else if res.DamageShare >= 17.0 {
		dmgSub = 50
	} else if res.DamageShare >= 13.0 {
		dmgSub = 32
	} else {
		dmgSub = 15
	}

	// 2. 承伤抗压分 (0 ~ 100)
	var tankSub float64
	if res.DamageTakenShare >= 35.0 || (res.AvgMitigated >= 26000 && res.DamageTakenShare >= 28.0) {
		tankSub = 100
	} else if res.DamageTakenShare >= 30.0 {
		tankSub = 85
	} else if res.DamageTakenShare >= 25.0 {
		tankSub = 72
	} else if res.DamageTakenShare >= 20.0 {
		tankSub = 58
	} else if res.DamageTakenShare >= 16.0 {
		tankSub = 45
	} else {
		tankSub = 22
	}

	// 3. 治疗护盾分 (0 ~ 100)
	var healSub float64
	if res.HealShare >= 40.0 && res.AvgHeal >= 12000 {
		healSub = 100
	} else if res.HealShare >= 28.0 {
		healSub = 80
	} else if res.HealShare >= 18.0 {
		healSub = 65
	} else {
		healSub = 50
	}

	// 4. KDA与参团率分 (0 ~ 100)
	var kdaSub float64
	if res.KDA >= 4.5 || res.AvgKP >= 70.0 {
		kdaSub = 100
	} else if res.KDA >= 3.5 || res.AvgKP >= 60.0 {
		kdaSub = 85
	} else if res.KDA >= 2.8 || res.AvgKP >= 50.0 {
		kdaSub = 70
	} else if res.KDA >= 2.0 {
		kdaSub = 52
	} else if res.KDA >= 1.4 {
		kdaSub = 32
	} else {
		kdaSub = 15
	}

	// 5. 胜率基石分 (0 ~ 100)
	var winSub float64
	if res.WinRate >= 72.0 {
		winSub = 100
	} else if res.WinRate >= 62.0 {
		winSub = 86
	} else if res.WinRate >= 54.0 {
		winSub = 70
	} else if res.WinRate >= 48.0 {
		winSub = 50
	} else if res.WinRate >= 40.0 {
		winSub = 32
	} else {
		winSub = 12
	}

	// 6. 心态与即时连胜连败 (0 ~ 100)
	var streakSub float64
	if streak >= 5 {
		streakSub = 100
	} else if streak >= 3 {
		streakSub = 88
	} else if streak >= 1 {
		streakSub = 68
	} else if streak == 0 {
		streakSub = 50
	} else if streak <= -4 {
		streakSub = 10
		res.IsTilted = true
	} else if streak <= -2 {
		streakSub = 28
	} else {
		streakSub = 42
	}

	// 7. 出装与游戏理解 (0 ~ 100)
	var guardianSub float64
	if res.GuardianRatio >= 35.0 {
		guardianSub = 100
	} else if res.GuardianRatio >= 20.0 {
		guardianSub = 82
	} else if res.GuardianRatio >= 10.0 {
		guardianSub = 66
	} else if res.GuardianRatio == 0.0 && res.AvgDeaths >= 8.5 && res.WinRate <= 45.0 {
		guardianSub = 15
	} else {
		guardianSub = 45
	}

	// 8. 排位段位基准 (0 ~ 100)
	var rankSub float64
	if strings.Contains(res.RankTier, "王者") || strings.Contains(res.RankTier, "宗师") {
		rankSub = 100
	} else if strings.Contains(res.RankTier, "大师") {
		rankSub = 88
	} else if strings.Contains(res.RankTier, "钻石") {
		rankSub = 72
	} else if strings.Contains(res.RankTier, "翡翠") {
		rankSub = 58
	} else if strings.Contains(res.RankTier, "铂金") {
		rankSub = 48
	} else if strings.Contains(res.RankTier, "黄金") {
		rankSub = 38
	} else {
		rankSub = 28
	}

	// 9. 高光爆发与拆塔分 (0 ~ 100)
	var highlightSub float64 = 40
	if res.PentaCount >= 1 {
		highlightSub = 100
	} else if res.QuadraCount >= 1 {
		highlightSub = 85
	} else if res.TripleCount >= 2 || res.AvgTurretDamage >= 3500 {
		highlightSub = 75
	} else if res.AvgTurretDamage >= 2200 {
		highlightSub = 58
	}

	// 权重归一化与千分制计算
	totalW := float64(weights.DamageWeight + weights.TankWeight + weights.HealWeight + weights.KdaWeight + weights.WinRateWeight + weights.StreakWeight + weights.GuardianWeight + weights.RankTierWeight + weights.HighlightWeight)
	if totalW <= 0 {
		totalW = 100
	}

	rawScore := (dmgSub*float64(weights.DamageWeight) +
		tankSub*float64(weights.TankWeight) +
		healSub*float64(weights.HealWeight) +
		kdaSub*float64(weights.KdaWeight) +
		winSub*float64(weights.WinRateWeight) +
		streakSub*float64(weights.StreakWeight) +
		guardianSub*float64(weights.GuardianWeight) +
		rankSub*float64(weights.RankTierWeight) +
		highlightSub*float64(weights.HighlightWeight)) / totalW

	finalScore := int(rawScore * 10)

	// 连败破防熔断安全惩罚
	if weights.StrictTiltPenalty && res.IsTilted {
		finalScore -= 120
		if finalScore > 480 {
			finalScore = 480
		}
	}

	if finalScore < 80 {
		finalScore = 80
	} else if finalScore > 1000 {
		finalScore = 1000
	}

	res.Score = finalScore

	// 6 档千分制战力金字塔映射 (S+ / S / A / B / C / D)
	if finalScore >= 880 {
		res.HorseTier = "s_plus"
		res.HorseRank = "S+ 特等"
		res.HorseName = "降维通天代"
	} else if finalScore >= 740 {
		res.HorseTier = "s"
		res.HorseRank = "S 上等"
		res.HorseName = "全场掌舵者"
	} else if finalScore >= 580 {
		res.HorseTier = "a"
		res.HorseRank = "A 中等"
		res.HorseName = "中流砥柱"
	} else if finalScore >= 420 {
		res.HorseTier = "b"
		res.HorseRank = "B 次等"
		res.HorseName = "状态摇摆者"
	} else if finalScore >= 260 {
		res.HorseTier = "c"
		res.HorseRank = "C 下等"
		res.HorseName = "红温突破口"
	} else {
		res.HorseTier = "d"
		res.HorseRank = "D 劣等"
		res.HorseName = "下水道纯牛马"
	}

	// 描述性标签
	if res.PentaCount >= 1 {
		res.HorseTag = fmt.Sprintf("五杀弑神大爹(Penta×%d)", res.PentaCount)
	} else if res.DamageShare >= 30.0 {
		res.HorseTag = fmt.Sprintf("全队输出占比%.0f%%/绝对大核", res.DamageShare)
	} else if res.DamageTakenShare >= 34.0 {
		res.HorseTag = fmt.Sprintf("全队承伤占比%.0f%%/钢铁真前排", res.DamageTakenShare)
	} else if res.HealShare >= 40.0 {
		res.HorseTag = fmt.Sprintf("全队治愈占比%.0f%%/救赎天使", res.HealShare)
	} else if res.IsTilted {
		res.HorseTag = fmt.Sprintf("当天%d连败红温破防", -streak)
	} else if res.GuardianRatio >= 35.0 {
		res.HorseTag = fmt.Sprintf("守护者信仰(%.0f%%)/顶级理解", res.GuardianRatio)
	} else if finalScore >= 740 {
		res.HorseTag = "核心掌舵/大局稳健"
	} else if finalScore < 260 {
		res.HorseTag = "连败送头/下水道天坑"
	} else {
		res.HorseTag = "均势发挥/稳健基石"
	}
}

type todayGameSample struct {
	GameCreationMs int64
	Win            bool
	Kills          int
	Deaths         int
	Assists        int
}

func computeTodayStats(samples []todayGameSample, now time.Time, lossLimit int) *TodayStats {
	if lossLimit <= 0 {
		lossLimit = 3
	}
	todayStr := now.Format("2006-01-02")
	stats := &TodayStats{Date: todayStr}

	var todayGames []todayGameSample
	for _, s := range samples {
		if s.GameCreationMs <= 0 {
			continue
		}
		t := time.UnixMilli(s.GameCreationMs).In(now.Location())
		if t.Format("2006-01-02") == todayStr {
			todayGames = append(todayGames, s)
		}
	}

	if len(todayGames) == 0 {
		return stats
	}

	// Ensure newest first
	sort.Slice(todayGames, func(i, j int) bool {
		return todayGames[i].GameCreationMs > todayGames[j].GameCreationMs
	})

	totalK, totalD, totalA := 0, 0, 0
	streakDecided := false
	for _, g := range todayGames {
		stats.Games++
		if g.Win {
			stats.Wins++
		} else {
			stats.Losses++
		}
		totalK += g.Kills
		totalD += g.Deaths
		totalA += g.Assists

		if !streakDecided {
			if stats.CurrentStreak == 0 {
				if g.Win {
					stats.CurrentStreak = 1
				} else {
					stats.CurrentStreak = -1
				}
			} else if stats.CurrentStreak > 0 && g.Win {
				stats.CurrentStreak++
			} else if stats.CurrentStreak < 0 && !g.Win {
				stats.CurrentStreak--
			} else {
				streakDecided = true
			}
		}
	}

	stats.WinRate = float64(stats.Wins) * 100.0 / float64(stats.Games)
	denom := float64(totalD)
	if denom < 1 {
		denom = 1
	}
	stats.AvgKDA = float64(totalK+totalA) / denom
	if stats.CurrentStreak <= -lossLimit {
		stats.TiltWarning = true
	}
	return stats
}

// GetTodayStats fetches current summoner's match history for today and computes streak / tilt status
func (a *Analyzer) GetTodayStats() (*TodayStats, error) {
	if a == nil || a.client == nil {
		return &TodayStats{Date: time.Now().Format("2006-01-02")}, nil
	}
	curr, err := a.client.GetCurrentSummoner()
	if err != nil || curr == nil || curr.Puuid == "" {
		return &TodayStats{Date: time.Now().Format("2006-01-02")}, err
	}

	endpoint := fmt.Sprintf("/lol-match-history/v1/products/lol/%s/matches?begIndex=0&endIndex=20", curr.Puuid)
	status, body, err := a.client.Request(http.MethodGet, endpoint, nil)
	if err != nil || status != http.StatusOK {
		return &TodayStats{Date: time.Now().Format("2006-01-02")}, fmt.Errorf("获取今日战绩失败")
	}

	var mh struct {
		Games struct {
			Games []struct {
				GameCreation int64 `json:"gameCreation"`
				Participants []struct {
					Stats struct {
						Win     bool `json:"win"`
						Kills   int  `json:"kills"`
						Deaths  int  `json:"deaths"`
						Assists int  `json:"assists"`
					} `json:"stats"`
				} `json:"participants"`
			} `json:"games"`
		} `json:"games"`
	}
	if err := json.Unmarshal(body, &mh); err != nil {
		return &TodayStats{Date: time.Now().Format("2006-01-02")}, err
	}

	samples := make([]todayGameSample, 0, len(mh.Games.Games))
	for _, g := range mh.Games.Games {
		if len(g.Participants) == 0 {
			continue
		}
		st := g.Participants[0].Stats
		samples = append(samples, todayGameSample{
			GameCreationMs: g.GameCreation,
			Win:            st.Win,
			Kills:          st.Kills,
			Deaths:         st.Deaths,
			Assists:        st.Assists,
		})
	}

	cfg := config.Get()
	return computeTodayStats(samples, time.Now(), cfg.TiltGuard.LossStreakLimit), nil
}

// DefaultAramChampions provides popular ARAM picks even when the client is offline
var DefaultAramChampions = []ChampionOption{
	{ID: 81, Name: "伊泽瑞尔 (Ezreal)"},
	{ID: 51, Name: "凯特琳 (Caitlyn)"},
	{ID: 202, Name: "烬 (Jhin)"},
	{ID: 99, Name: "拉克丝 (Lux)"},
	{ID: 22, Name: "艾希 (Ashe)"},
	{ID: 222, Name: "金克丝 (Jinx)"},
	{ID: 145, Name: "卡莎 (Kai'Sa)"},
	{ID: 110, Name: "韦鲁斯 (Varus)"},
	{ID: 126, Name: "杰斯 (Jayce)"},
	{ID: 63, Name: "布兰德 (Brand)"},
	{ID: 101, Name: "泽拉斯 (Xerath)"},
	{ID: 115, Name: "吉格斯 (Ziggs)"},
	{ID: 45, Name: "维迦 (Veigar)"},
	{ID: 134, Name: "辛德拉 (Syndra)"},
	{ID: 103, Name: "阿狸 (Ahri)"},
	{ID: 55, Name: "卡特琳娜 (Katarina)"},
	{ID: 360, Name: "莎弥拉 (Samira)"},
	{ID: 238, Name: "劫 (Zed)"},
	{ID: 157, Name: "亚索 (Yasuo)"},
	{ID: 777, Name: "永恩 (Yone)"},
	{ID: 64, Name: "李青 (Lee Sin)"},
	{ID: 555, Name: "派克 (Pyke)"},
	{ID: 412, Name: "锤石 (Thresh)"},
	{ID: 53, Name: "布里茨 (Blitzcrank)"},
	{ID: 25, Name: "莫甘娜 (Morgana)"},
	{ID: 76, Name: "奈德丽 (Nidalee)"},
	{ID: 67, Name: "薇恩 (Vayne)"},
	{ID: 96, Name: "克格莫 (Kog'Maw)"},
	{ID: 517, Name: "塞拉斯 (Sylas)"},
	{ID: 266, Name: "亚托克斯 (Aatrox)"},
	{ID: 57, Name: "扭曲树精 (Maokai)"},
	{ID: 17, Name: "迅捷斥候 (Teemo)"},
	{ID: 236, Name: "圣枪游侠 (Lucian)"},
	{ID: 54, Name: "熔岩巨兽 (Malphite)"},
	{ID: 7, Name: "诡术妖姬 (Leblanc)"},
	{ID: 105, Name: "潮汐海灵 (Fizz)"},
	{ID: 4, Name: "卡牌大师 (TwistedFate)"},
}

type rawChampionSummary struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Alias string `json:"alias"`
}

// filterPlayableChampions keeps only real playable Summoner's Rift / ARAM champions,
// excluding PVE/Swarm/DoomBot variants (ID >= 1000 or alias containing "_") and deduplicating by ID and name.
func filterPlayableChampions(raw []rawChampionSummary) []ChampionOption {
	sort.Slice(raw, func(i, j int) bool { return raw[i].ID < raw[j].ID })
	opts := make([]ChampionOption, 0, len(raw))
	seenID := make(map[int]bool, len(raw))
	seenName := make(map[string]bool, len(raw))
	for _, c := range raw {
		if c.ID <= 0 || c.ID >= 1000 {
			continue
		}
		if strings.Contains(c.Alias, "_") {
			continue
		}
		nameKey := strings.ToLower(strings.TrimSpace(c.Name))
		if nameKey == "" || seenID[c.ID] || seenName[nameKey] {
			continue
		}
		seenID[c.ID] = true
		seenName[nameKey] = true
		label := c.Name
		if c.Alias != "" && c.Alias != c.Name {
			label = fmt.Sprintf("%s (%s)", c.Name, c.Alias)
		}
		opts = append(opts, ChampionOption{ID: c.ID, Name: label})
	}
	return opts
}

// GetChampionOptions returns full champion list from LCU if connected, or curated defaults
func (a *Analyzer) GetChampionOptions() []ChampionOption {
	if a != nil && a.client != nil {
		status, body, err := a.client.Request(http.MethodGet, "/lol-game-data/assets/v1/champion-summary.json", nil)
		if err == nil && status == http.StatusOK {
			var raw []rawChampionSummary
			if json.Unmarshal(body, &raw) == nil && len(raw) > 10 {
				opts := filterPlayableChampions(raw)
				if len(opts) > 10 {
					return opts
				}
			}
		}
	}
	return DefaultAramChampions
}

// MatchDetailPlayer represents one of the 10 participants inside a full match breakdown.
type MatchDetailPlayer struct {
	SummonerName  string  `json:"summonerName"`
	Puuid         string  `json:"puuid"`
	TeamID        int     `json:"teamId"` // 100 = blue, 200 = red
	ChampionID    int     `json:"championId"`
	ChampionName  string  `json:"championName"`
	ChampLevel    int     `json:"champLevel"`
	Win           bool    `json:"win"`
	Kills         int     `json:"kills"`
	Deaths        int     `json:"deaths"`
	Assists       int     `json:"assists"`
	DamageDealt   int     `json:"damageDealt"`
	DamageTaken   int     `json:"damageTaken"`
	DamagePercent float64 `json:"damagePercent"`
	GoldEarned    int     `json:"goldEarned"`
	CS            int     `json:"cs"`
	Items         []int   `json:"items"`
	MultiKill     string  `json:"multiKill,omitempty"`
}

// MatchDetail holds full 10-player stats & builds for a single match.
type MatchDetail struct {
	GameID       int64               `json:"gameId"`
	QueueName    string              `json:"queueName"`
	GameDuration int                 `json:"gameDuration"`
	BlueWin      bool                `json:"blueWin"`
	BlueKills    int                 `json:"blueKills"`
	RedKills     int                 `json:"redKills"`
	BlueTeam     []MatchDetailPlayer `json:"blueTeam"`
	RedTeam      []MatchDetailPlayer `json:"redTeam"`
}

// GetMatchDetail fetches the complete 10-player scoreboard & item builds for a match via LCU.
func (a *Analyzer) GetMatchDetail(gameID int64) (*MatchDetail, error) {
	if a == nil || a.client == nil {
		return nil, fmt.Errorf("未连接英雄联盟客户端")
	}
	status, body, err := a.client.Request(http.MethodGet, fmt.Sprintf("/lol-match-history/v1/games/%d", gameID), nil)
	if err != nil {
		return nil, fmt.Errorf("拉取对局详情失败: %w", err)
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("对局详情接口返回 HTTP %d", status)
	}

	var raw struct {
		GameID       int64  `json:"gameId"`
		QueueID      int    `json:"queueId"`
		GameMode     string `json:"gameMode"`
		GameDuration int    `json:"gameDuration"`
		Participants []struct {
			ParticipantID int `json:"participantId"`
			TeamID        int `json:"teamId"`
			ChampionID    int `json:"championId"`
			Stats         struct {
				Win                         bool `json:"win"`
				Kills                       int  `json:"kills"`
				Deaths                      int  `json:"deaths"`
				Assists                     int  `json:"assists"`
				TotalDamageDealtToChampions int  `json:"totalDamageDealtToChampions"`
				TotalDamageTaken            int  `json:"totalDamageTaken"`
				GoldEarned                  int  `json:"goldEarned"`
				TotalMinionsKilled          int  `json:"totalMinionsKilled"`
				NeutralMinionsKilled        int  `json:"neutralMinionsKilled"`
				ChampLevel                  int  `json:"champLevel"`
				Item0                       int  `json:"item0"`
				Item1                       int  `json:"item1"`
				Item2                       int  `json:"item2"`
				Item3                       int  `json:"item3"`
				Item4                       int  `json:"item4"`
				Item5                       int  `json:"item5"`
				Item6                       int  `json:"item6"`
				PentaKills                  int  `json:"pentaKills"`
				QuadraKills                 int  `json:"quadraKills"`
				TripleKills                 int  `json:"tripleKills"`
			} `json:"stats"`
		} `json:"participants"`
		ParticipantIdentities []struct {
			ParticipantID int `json:"participantId"`
			Player        struct {
				Puuid        string `json:"puuid"`
				GameName     string `json:"gameName"`
				TagLine      string `json:"tagLine"`
				SummonerName string `json:"summonerName"`
			} `json:"player"`
		} `json:"participantIdentities"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("解析对局详情失败: %w", err)
	}

	idName := make(map[int]string)
	idPuuid := make(map[int]string)
	for _, pi := range raw.ParticipantIdentities {
		name := strings.TrimSpace(pi.Player.SummonerName)
		if pi.Player.GameName != "" {
			if pi.Player.TagLine != "" {
				name = pi.Player.GameName + "#" + pi.Player.TagLine
			} else {
				name = pi.Player.GameName
			}
		}
		if name == "" {
			name = fmt.Sprintf("玩家#%d", pi.ParticipantID)
		}
		idName[pi.ParticipantID] = name
		idPuuid[pi.ParticipantID] = pi.Player.Puuid
	}

	teamDmg := map[int]int{100: 0, 200: 0}
	for _, p := range raw.Participants {
		teamDmg[p.TeamID] += p.Stats.TotalDamageDealtToChampions
	}

	detail := &MatchDetail{
		GameID:       raw.GameID,
		QueueName:    queueIDToName(raw.QueueID, raw.GameMode),
		GameDuration: raw.GameDuration,
		BlueTeam:     make([]MatchDetailPlayer, 0, 5),
		RedTeam:      make([]MatchDetailPlayer, 0, 5),
	}

	for _, p := range raw.Participants {
		multi := ""
		if p.Stats.PentaKills > 0 {
			multi = "五杀"
		} else if p.Stats.QuadraKills > 0 {
			multi = "四杀"
		} else if p.Stats.TripleKills > 0 {
			multi = "三杀"
		}
		pct := 0.0
		if td := teamDmg[p.TeamID]; td > 0 {
			pct = float64(p.Stats.TotalDamageDealtToChampions) * 100.0 / float64(td)
		}
		entry := MatchDetailPlayer{
			SummonerName:  idName[p.ParticipantID],
			Puuid:         idPuuid[p.ParticipantID],
			TeamID:        p.TeamID,
			ChampionID:    p.ChampionID,
			ChampionName:  a.getChampionName(p.ChampionID),
			ChampLevel:    p.Stats.ChampLevel,
			Win:           p.Stats.Win,
			Kills:         p.Stats.Kills,
			Deaths:        p.Stats.Deaths,
			Assists:       p.Stats.Assists,
			DamageDealt:   p.Stats.TotalDamageDealtToChampions,
			DamageTaken:   p.Stats.TotalDamageTaken,
			DamagePercent: pct,
			GoldEarned:    p.Stats.GoldEarned,
			CS:            p.Stats.TotalMinionsKilled + p.Stats.NeutralMinionsKilled,
			Items:         []int{p.Stats.Item0, p.Stats.Item1, p.Stats.Item2, p.Stats.Item3, p.Stats.Item4, p.Stats.Item5, p.Stats.Item6},
			MultiKill:     multi,
		}
		if p.TeamID == 100 {
			if p.Stats.Win {
				detail.BlueWin = true
			}
			detail.BlueKills += p.Stats.Kills
			detail.BlueTeam = append(detail.BlueTeam, entry)
		} else {
			detail.RedKills += p.Stats.Kills
			detail.RedTeam = append(detail.RedTeam, entry)
		}
	}

	return detail, nil
}
