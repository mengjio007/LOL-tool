package games

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// CS2LiveState 描述 CS2 GSI 实时对局状态
type CS2LiveState struct {
	Connected    bool   `json:"connected"`
	MapName      string `json:"mapName"`
	Mode         string `json:"mode"`
	MapPhase     string `json:"mapPhase"`
	RoundPhase   string `json:"roundPhase"`
	RoundNum     int    `json:"roundNum"`
	ScoreCT      int    `json:"scoreCT"`
	ScoreT       int    `json:"scoreT"`
	PlayerName   string `json:"playerName"`
	Team         string `json:"team"`
	Health       int    `json:"health"`
	Armor        int    `json:"armor"`
	Money        int    `json:"money"`
	Kills        int    `json:"kills"`
	Deaths       int    `json:"deaths"`
	Assists      int    `json:"assists"`
	MVPs         int    `json:"mvps"`
	ActiveWeapon string `json:"activeWeapon"`
	UpdatedAt    string `json:"updatedAt"`
}

type CS2GSIServer struct {
	mu           sync.RWMutex
	port         int
	server       *http.Server
	state        CS2LiveState
	wasAlive     bool
	deathBridge  bool
	onUpdate     func(CS2LiveState)
	onPlayerDied func(playerName string)
	onRespawned  func()
}

func NewCS2GSIServer(
	port int,
	deathBridge bool,
	onUpdate func(CS2LiveState),
	onPlayerDied func(playerName string),
	onRespawned func(),
) *CS2GSIServer {
	if port <= 0 {
		port = 59822
	}
	return &CS2GSIServer{
		port:         port,
		deathBridge:  deathBridge,
		onUpdate:     onUpdate,
		onPlayerDied: onPlayerDied,
		onRespawned:  onRespawned,
	}
}

func (g *CS2GSIServer) SetDeathBridge(enabled bool) {
	g.mu.Lock()
	g.deathBridge = enabled
	g.mu.Unlock()
}

func (g *CS2GSIServer) GetState() CS2LiveState {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.state
}

func (g *CS2GSIServer) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/cs2/gsi", g.handleGSI)
	g.server = &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", g.port),
		Handler: mux,
	}
	go func() {
		_ = g.server.ListenAndServe()
	}()
	return nil
}

func (g *CS2GSIServer) Stop() {
	if g.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = g.server.Shutdown(ctx)
	}
}

func (g *CS2GSIServer) handleGSI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusOK)
		return
	}
	defer r.Body.Close()

	var payload struct {
		Map struct {
			Name   string `json:"name"`
			Mode   string `json:"mode"`
			Phase  string `json:"phase"`
			Round  int    `json:"round"`
			TeamCT struct {
				Score int `json:"score"`
			} `json:"team_ct"`
			TeamT struct {
				Score int `json:"score"`
			} `json:"team_t"`
		} `json:"map"`
		Round struct {
			Phase string `json:"phase"`
		} `json:"round"`
		Player struct {
			Name  string `json:"name"`
			Team  string `json:"team"`
			State struct {
				Health int `json:"health"`
				Armor  int `json:"armor"`
				Money  int `json:"money"`
			} `json:"state"`
			MatchStats struct {
				Kills   int `json:"kills"`
				Deaths  int `json:"deaths"`
				Assists int `json:"assists"`
				MVPs    int `json:"mvps"`
			} `json:"match_stats"`
			Weapons map[string]struct {
				Name  string `json:"name"`
				State string `json:"state"`
			} `json:"weapons"`
		} `json:"player"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	activeWeapon := ""
	for _, wp := range payload.Player.Weapons {
		if wp.State == "active" {
			activeWeapon = strings.TrimPrefix(wp.Name, "weapon_")
			break
		}
	}

	next := CS2LiveState{
		Connected:    true,
		MapName:      payload.Map.Name,
		Mode:         payload.Map.Mode,
		MapPhase:     payload.Map.Phase,
		RoundPhase:   payload.Round.Phase,
		RoundNum:     payload.Map.Round,
		ScoreCT:      payload.Map.TeamCT.Score,
		ScoreT:       payload.Map.TeamT.Score,
		PlayerName:   payload.Player.Name,
		Team:         payload.Player.Team,
		Health:       payload.Player.State.Health,
		Armor:        payload.Player.State.Armor,
		Money:        payload.Player.State.Money,
		Kills:        payload.Player.MatchStats.Kills,
		Deaths:       payload.Player.MatchStats.Deaths,
		Assists:      payload.Player.MatchStats.Assists,
		MVPs:         payload.Player.MatchStats.MVPs,
		ActiveWeapon: activeWeapon,
		UpdatedAt:    time.Now().Format("15:04:05"),
	}

	g.mu.Lock()
	prevAlive := g.wasAlive
	nowAlive := next.Health > 0
	g.wasAlive = nowAlive
	bridge := g.deathBridge
	g.state = next
	g.mu.Unlock()

	if g.onUpdate != nil {
		g.onUpdate(next)
	}
	if bridge {
		if prevAlive && !nowAlive && next.MapPhase == "live" && g.onPlayerDied != nil {
			g.onPlayerDied(next.PlayerName)
		} else if !prevAlive && nowAlive && g.onRespawned != nil {
			g.onRespawned()
		}
	}
	w.WriteHeader(http.StatusOK)
}

// DetectCS2CfgDir 尝试探测常见 Steam 路径下的 CS2 cfg 目录
func DetectCS2CfgDir(customDir string) string {
	if strings.TrimSpace(customDir) != "" {
		return customDir
	}
	candidates := []string{
		`C:\Program Files (x86)\Steam\steamapps\common\Counter-Strike Global Offensive\game\csgo\cfg`,
		`D:\SteamLibrary\steamapps\common\Counter-Strike Global Offensive\game\csgo\cfg`,
		`E:\SteamLibrary\steamapps\common\Counter-Strike Global Offensive\game\csgo\cfg`,
		`D:\Steam\steamapps\common\Counter-Strike Global Offensive\game\csgo\cfg`,
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return candidates[0]
}

// InstallCS2GSIConfig 一键写入 CS2 官方 GSI 配置文件
func InstallCS2GSIConfig(cfgDir string, port int) (string, error) {
	dir := DetectCS2CfgDir(cfgDir)
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return "", fmt.Errorf("未找到 CS2 cfg 目录 (%s)，请手动选择路径", dir)
	}
	if port <= 0 {
		port = 59822
	}
	content := fmt.Sprintf(`"GameHub CS2 Integration"
{
 "uri" "http://127.0.0.1:%d/cs2/gsi"
 "timeout" "5.0"
 "buffer"  "0.1"
 "throttle" "0.2"
 "heartbeat" "15.0"
 "data"
 {
   "provider"            "1"
   "map"                 "1"
   "round"               "1"
   "player_id"           "1"
   "player_state"        "1"
   "player_weapons"      "1"
   "player_match_stats"  "1"
 }
}
`, port)

	target := filepath.Join(dir, "gamestate_integration_gamehub.cfg")
	if err := os.WriteFile(target, []byte(content), 0644); err != nil {
		return "", err
	}
	return target, nil
}
