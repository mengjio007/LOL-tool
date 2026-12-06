package games

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OW2RoleRank 守望先锋 2 分位置段位
type OW2RoleRank struct {
	Role     string `json:"role"`     // tank / damage / support
	Division string `json:"division"` // diamond / master ...
	Tier     int    `json:"tier"`
	RankIcon string `json:"rankIcon"`
}

// OW2RecentMatch 守望先锋 2 最近单局战绩
type OW2RecentMatch struct {
	MapName      string `json:"mapName"`
	Hero         string `json:"hero"`
	Mode         string `json:"mode"`
	Result       string `json:"result"` // win / loss / draw
	Eliminations int    `json:"eliminations"`
	Deaths       int    `json:"deaths"`
	Assists      int    `json:"assists"`
	Damage       int    `json:"damage"`
	Healing      int    `json:"healing"`
	Duration     string `json:"duration"`
	PlayedAt     string `json:"playedAt"`
}

// OW2PlayerSummary 守望先锋 2 生涯与最近战绩概要
type OW2PlayerSummary struct {
	BattleTag     string           `json:"battleTag"`
	Username      string           `json:"username"`
	Avatar        string           `json:"avatar"`
	Title         string           `json:"title"`
	Endorsement   int              `json:"endorsement"`
	Privacy       string           `json:"privacy"`
	Region        string           `json:"region"` // cn / global
	Source        string           `json:"source"`
	GamesPlayed   int              `json:"gamesPlayed"`
	WinRate       float64          `json:"winRate"`
	Ranks         []OW2RoleRank    `json:"ranks"`
	RecentMatches []OW2RecentMatch `json:"recentMatches"`
	FetchedAt     string           `json:"fetchedAt"`
}

// QueryOW2Player 调用 OverFast 公开接口查询守望先锋 2 国际服生涯概要
func QueryOW2Player(battleTag string) (*OW2PlayerSummary, error) {
	tag := strings.TrimSpace(battleTag)
	if tag == "" {
		return nil, fmt.Errorf("请输入国际服战网 ID（例如 Player#1234 或 Player-1234）")
	}
	apiTag := strings.ReplaceAll(tag, "#", "-")
	targetURL := fmt.Sprintf("https://overfast-api.tekrop.fr/players/%s/summary", url.PathEscape(apiTag))

	client := &http.Client{Timeout: 12 * time.Second}
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GameHub-Assistant/2.2")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("无法连接 OverFast 国际服接口: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("国际服未找到玩家 [%s]（如为国服账号请切换到上方「国服」模式）", tag)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("OW2 国际服接口返回异常 (HTTP %d)", resp.StatusCode)
	}

	var raw struct {
		Username    string `json:"username"`
		Avatar      string `json:"avatar"`
		Title       string `json:"title"`
		Privacy     string `json:"privacy"`
		Endorsement struct {
			Level int `json:"level"`
		} `json:"endorsement"`
		Competitive struct {
			PC map[string]struct {
				Division string `json:"division"`
				Tier     int    `json:"tier"`
				RankIcon string `json:"rank_icon"`
			} `json:"pc"`
		} `json:"competitive"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("解析 OW2 数据失败: %w", err)
	}

	ranks := make([]OW2RoleRank, 0, 3)
	for _, role := range []string{"tank", "damage", "support"} {
		if r, ok := raw.Competitive.PC[role]; ok && r.Division != "" {
			ranks = append(ranks, OW2RoleRank{
				Role:     role,
				Division: r.Division,
				Tier:     r.Tier,
				RankIcon: r.RankIcon,
			})
		}
	}

	return &OW2PlayerSummary{
		BattleTag:     tag,
		Username:      raw.Username,
		Avatar:        raw.Avatar,
		Title:         raw.Title,
		Endorsement:   raw.Endorsement.Level,
		Privacy:       raw.Privacy,
		Region:        "global",
		Source:        "OverFast (国际服)",
		Ranks:         ranks,
		RecentMatches: []OW2RecentMatch{},
		FetchedAt:     time.Now().Format("15:04:05"),
	}, nil
}

// QueryOW2CNPlayer 通过 Overstats 兼容国服接口查询国服生涯与最近对局
func QueryOW2CNPlayer(battleTag, apiBase, token string) (*OW2PlayerSummary, error) {
	tag := strings.TrimSpace(battleTag)
	if tag == "" {
		return nil, fmt.Errorf("请输入国服战网 ID（例如 老清秀、#5707）")
	}
	base := strings.TrimRight(strings.TrimSpace(apiBase), "/")
	if base == "" {
		return nil, fmt.Errorf("未配置国服 Overstats 接口地址。你可以直接点击上方「网易大神国服战绩小窗」免配置查看完整最近战绩，或在下方填入 Overstats API 地址")
	}

	client := &http.Client{Timeout: 10 * time.Second}
	apiTag := strings.ReplaceAll(tag, "#", "-")

	// Try standard Overstats / compatible routes
	candidateURLs := []string{
		fmt.Sprintf("%s/api/player/%s", base, url.PathEscape(apiTag)),
		fmt.Sprintf("%s/players/%s", base, url.PathEscape(apiTag)),
		fmt.Sprintf("%s/player?battletag=%s", base, url.QueryEscape(tag)),
	}

	var body []byte
	var lastErr error
	for _, u := range candidateURLs {
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "GameHub-Assistant/2.2")
		req.Header.Set("Accept", "application/json")
		if strings.TrimSpace(token) != "" {
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
			req.Header.Set("X-Token", strings.TrimSpace(token))
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("无法连接国服接口 (%s): %w", base, err)
			break
		}
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		resp.Body.Close()
		if resp.StatusCode == http.StatusOK && len(b) > 2 {
			body = b
			lastErr = nil
			break
		}
		lastErr = fmt.Errorf("国服接口返回 HTTP %d", resp.StatusCode)
	}
	if lastErr != nil {
		return nil, fmt.Errorf("%v（也可直接点击上方「网易大神国服战绩小窗」查看最近对局）", lastErr)
	}

	var raw struct {
		Username    string  `json:"username"`
		Name        string  `json:"name"`
		Avatar      string  `json:"avatar"`
		Title       string  `json:"title"`
		Endorsement int     `json:"endorsement"`
		GamesPlayed int     `json:"gamesPlayed"`
		WinRate     float64 `json:"winRate"`
		Ranks       []OW2RoleRank `json:"ranks"`
		RecentMatches []OW2RecentMatch `json:"recentMatches"`
		Matches       []OW2RecentMatch `json:"matches"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("解析国服接口返回数据失败: %w", err)
	}
	uname := raw.Username
	if uname == "" {
		uname = raw.Name
	}
	if uname == "" {
		uname = tag
	}
	matches := raw.RecentMatches
	if len(matches) == 0 {
		matches = raw.Matches
	}
	if matches == nil {
		matches = []OW2RecentMatch{}
	}
	ranks := raw.Ranks
	if ranks == nil {
		ranks = []OW2RoleRank{}
	}

	return &OW2PlayerSummary{
		BattleTag:     tag,
		Username:      uname,
		Avatar:        raw.Avatar,
		Title:         raw.Title,
		Endorsement:   raw.Endorsement,
		Privacy:       "CN",
		Region:        "cn",
		Source:        "国服 API (" + base + ")",
		GamesPlayed:   raw.GamesPlayed,
		WinRate:       raw.WinRate,
		Ranks:         ranks,
		RecentMatches: matches,
		FetchedAt:     time.Now().Format("15:04:05"),
	}, nil
}
