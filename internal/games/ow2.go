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

// OW2PlayerSummary 守望先锋 2 公开生涯概要
type OW2PlayerSummary struct {
	BattleTag   string        `json:"battleTag"`
	Username    string        `json:"username"`
	Avatar      string        `json:"avatar"`
	Title       string        `json:"title"`
	Endorsement int           `json:"endorsement"`
	Privacy     string        `json:"privacy"`
	Ranks       []OW2RoleRank `json:"ranks"`
	FetchedAt   string        `json:"fetchedAt"`
}

// QueryOW2Player 调用 OverFast 公开接口查询守望先锋 2 生涯概要
func QueryOW2Player(battleTag string) (*OW2PlayerSummary, error) {
	tag := strings.TrimSpace(battleTag)
	if tag == "" {
		return nil, fmt.Errorf("请输入战网 ID（例如 Player#1234 或 Player-1234）")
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
		return nil, fmt.Errorf("无法连接 OverFast 接口: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("未找到玩家 [%s]，请确认战网 ID 大小写与编号是否正确", tag)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("OW2 数据接口返回异常 (HTTP %d)", resp.StatusCode)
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
		BattleTag:   tag,
		Username:    raw.Username,
		Avatar:      raw.Avatar,
		Title:       raw.Title,
		Endorsement: raw.Endorsement.Level,
		Privacy:     raw.Privacy,
		Ranks:       ranks,
		FetchedAt:   time.Now().Format("15:04:05"),
	}, nil
}
