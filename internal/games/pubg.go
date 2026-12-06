package games

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lol/internal/db"
)

// PubgModeStats 单模式生涯数据（squad / squad-fpp / duo / solo）
type PubgModeStats struct {
	Mode          string  `json:"mode"`
	RoundsPlayed  int     `json:"roundsPlayed"`
	Wins          int     `json:"wins"`
	Top10s        int     `json:"top10s"`
	Kills         int     `json:"kills"`
	Assists       int     `json:"assists"`
	Losses        int     `json:"losses"`
	DamageDealt   float64 `json:"damageDealt"`
	HeadshotKills int     `json:"headshotKills"`
	LongestKill   float64 `json:"longestKill"`
	AvgDamage     float64 `json:"avgDamage"`
	KD            float64 `json:"kd"`
	WinRate       float64 `json:"winRate"`
}

// PubgPlayerSummary PUBG 官方 API 玩家查询结果
type PubgPlayerSummary struct {
	PlayerID        string          `json:"playerId"`
	PlayerName      string          `json:"playerName"`
	Platform        string          `json:"platform"`
	RecentMatchIDs  []string        `json:"recentMatchIds"`
	Modes           []PubgModeStats `json:"modes"`
	FetchedAt       string          `json:"fetchedAt"`
}

// DetectPubgConfigPath 自动探测 PUBG GameUserSettings.ini 路径
func DetectPubgConfigPath(customPath string) string {
	if strings.TrimSpace(customPath) != "" {
		return customPath
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return ""
	}
	candidate := filepath.Join(localAppData, "TslGame", "Saved", "Config", "WindowsNoEditor", "GameUserSettings.ini")
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}
	return candidate
}

// BackupPubgConfig 将当前的 GameUserSettings.ini 备份为命名方案
func BackupPubgConfig(store *db.Store, customPath, name, note string) (*db.PubgConfigProfile, error) {
	if store == nil {
		return nil, fmt.Errorf("database store not initialized")
	}
	srcPath := DetectPubgConfigPath(customPath)
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, fmt.Errorf("未找到 PUBG 配置文件 (%s): %w", srcPath, err)
	}

	if strings.TrimSpace(name) == "" {
		name = "配置方案 " + time.Now().Format("01-02 15:04")
	}

	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	dir := filepath.Join(appData, "lol-helper", "pubg_profiles")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	destPath := filepath.Join(dir, fmt.Sprintf("pubg_%d.ini", time.Now().UnixNano()))
	if err := os.WriteFile(destPath, data, 0644); err != nil {
		return nil, err
	}

	saved, err := store.AddPubgProfile(db.PubgConfigProfile{
		Name:     name,
		Note:     note,
		FilePath: destPath,
	})
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

// RestorePubgConfig 将已备份的配置方案写回 GameUserSettings.ini
func RestorePubgConfig(store *db.Store, profileID int64, customPath string) error {
	if store == nil {
		return fmt.Errorf("database store not initialized")
	}
	prof, err := store.GetPubgProfileByID(profileID)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(prof.FilePath)
	if err != nil {
		return fmt.Errorf("备份文件不存在: %w", err)
	}
	destPath := DetectPubgConfigPath(customPath)
	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(destPath, data, 0644)
}

func DeletePubgProfileWithFile(store *db.Store, profileID int64) error {
	if store == nil {
		return fmt.Errorf("database store not initialized")
	}
	if prof, err := store.GetPubgProfileByID(profileID); err == nil && prof.FilePath != "" {
		_ = os.Remove(prof.FilePath)
	}
	return store.DeletePubgProfile(profileID)
}

// QueryPubgPlayer 调用官方 PUBG Developer API 查询玩家生涯数据
func QueryPubgPlayer(apiKey, platform, playerName string) (*PubgPlayerSummary, error) {
	apiKey = strings.TrimSpace(apiKey)
	playerName = strings.TrimSpace(playerName)
	if apiKey == "" {
		return nil, fmt.Errorf("请先填写 PUBG Developer API Key（可在 developer.pubg.com 免费申请）")
	}
	if playerName == "" {
		return nil, fmt.Errorf("请输入 PUBG 游戏 ID（区分大小写）")
	}
	if platform == "" {
		platform = "steam"
	}

	client := &http.Client{Timeout: 12 * time.Second}
	playerURL := fmt.Sprintf("https://api.pubg.com/shards/%s/players?filter[playerNames]=%s",
		url.PathEscape(platform), url.QueryEscape(playerName))

	body, status, err := pubgGet(client, apiKey, playerURL)
	if err != nil {
		return nil, err
	}
	if status == 401 {
		return nil, fmt.Errorf("PUBG API Key 无效或已过期 (HTTP 401)")
	}
	if status == 404 {
		return nil, fmt.Errorf("未找到玩家 [%s]（注意 PUBG ID 区分大小写，且平台需匹配 %s）", playerName, platform)
	}
	if status == 429 {
		return nil, fmt.Errorf("PUBG API 请求频率受限 (HTTP 429)，请稍后再试")
	}
	if status >= 400 {
		return nil, fmt.Errorf("PUBG API 返回异常状态码 %d", status)
	}

	var playersResp struct {
		Data []struct {
			ID         string `json:"id"`
			Attributes struct {
				Name string `json:"name"`
			} `json:"attributes"`
			Relationships struct {
				Matches struct {
					Data []struct {
						ID string `json:"id"`
					} `json:"data"`
				} `json:"matches"`
			} `json:"relationships"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &playersResp); err != nil || len(playersResp.Data) == 0 {
		return nil, fmt.Errorf("未能解析 PUBG 玩家数据")
	}

	p := playersResp.Data[0]
	matchIDs := make([]string, 0, 10)
	for i, m := range p.Relationships.Matches.Data {
		if i >= 10 {
			break
		}
		matchIDs = append(matchIDs, m.ID)
	}

	// 拉取 Lifetime 生涯统计
	lifetimeURL := fmt.Sprintf("https://api.pubg.com/shards/%s/players/%s/seasons/lifetime",
		url.PathEscape(platform), url.PathEscape(p.ID))
	ltBody, ltStatus, err := pubgGet(client, apiKey, lifetimeURL)
	modes := make([]PubgModeStats, 0)
	if err == nil && ltStatus == 200 {
		var ltResp struct {
			Data struct {
				Attributes struct {
					GameModeStats map[string]struct {
						RoundsPlayed  int     `json:"roundsPlayed"`
						Wins          int     `json:"wins"`
						Top10s        int     `json:"top10s"`
						Kills         int     `json:"kills"`
						Assists       int     `json:"assists"`
						Losses        int     `json:"losses"`
						DamageDealt   float64 `json:"damageDealt"`
						HeadshotKills int     `json:"headshotKills"`
						LongestKill   float64 `json:"longestKill"`
					} `json:"gameModeStats"`
				} `json:"attributes"`
			} `json:"data"`
		}
		if json.Unmarshal(ltBody, &ltResp) == nil {
			order := []string{"squad", "squad-fpp", "duo", "duo-fpp", "solo", "solo-fpp"}
			for _, mode := range order {
				raw, ok := ltResp.Data.Attributes.GameModeStats[mode]
				if !ok || raw.RoundsPlayed == 0 {
					continue
				}
				denom := float64(raw.Losses)
				if denom <= 0 {
					denom = 1
				}
				modes = append(modes, PubgModeStats{
					Mode:          mode,
					RoundsPlayed:  raw.RoundsPlayed,
					Wins:          raw.Wins,
					Top10s:        raw.Top10s,
					Kills:         raw.Kills,
					Assists:       raw.Assists,
					Losses:        raw.Losses,
					DamageDealt:   raw.DamageDealt,
					HeadshotKills: raw.HeadshotKills,
					LongestKill:   raw.LongestKill,
					AvgDamage:     raw.DamageDealt / float64(raw.RoundsPlayed),
					KD:            float64(raw.Kills) / denom,
					WinRate:       float64(raw.Wins) * 100 / float64(raw.RoundsPlayed),
				})
			}
		}
	}

	return &PubgPlayerSummary{
		PlayerID:       p.ID,
		PlayerName:     p.Attributes.Name,
		Platform:       platform,
		RecentMatchIDs: matchIDs,
		Modes:          modes,
		FetchedAt:      time.Now().Format("15:04:05"),
	}, nil
}

func pubgGet(client *http.Client, apiKey, targetURL string) ([]byte, int, error) {
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/vnd.api+json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("网络请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return body, resp.StatusCode, err
}
