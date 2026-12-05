package livegame

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type DeathInfo struct {
	IsDead       bool    `json:"isDead"`
	RespawnTimer float64 `json:"respawnTimer"`
	ChampionName string  `json:"championName"`
	SummonerName string  `json:"summonerName"`
}

type GameEvent struct {
	Type  string `json:"type"` // "first_blood", "triple_kill", "quadra_kill", "penta_kill", "objective_steal", "death_streak"
	Count int    `json:"count"`
	Actor string `json:"actor"`
}

type LiveMonitor struct {
	client            *http.Client
	running           bool
	stopCh            chan struct{}
	mu                sync.Mutex
	wasDead           bool
	onDeath           func(info DeathInfo)
	onRespawn         func()
	onTick            func(info DeathInfo)
	onEvent           func(ev GameEvent)
	activeName        string
	seenEvents        map[int]bool
	consecutiveDeaths int
}

func NewLiveMonitor() *LiveMonitor {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	return &LiveMonitor{
		client: &http.Client{
			Transport: tr,
			Timeout:   1200 * time.Millisecond,
		},
		stopCh: make(chan struct{}),
	}
}

func (m *LiveMonitor) SetCallbacks(onDeath func(info DeathInfo), onRespawn func(), onTick func(info DeathInfo)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onDeath = onDeath
	m.onRespawn = onRespawn
	m.onTick = onTick
}

func (m *LiveMonitor) SetEventCallback(onEvent func(ev GameEvent)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onEvent = onEvent
}

func (m *LiveMonitor) Start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.stopCh = make(chan struct{})
	m.wasDead = false
	m.activeName = ""
	m.seenEvents = make(map[int]bool)
	m.consecutiveDeaths = 0
	m.mu.Unlock()

	go m.pollLoop()
}

func (m *LiveMonitor) Stop() {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return
	}
	m.running = false
	close(m.stopCh)
	m.mu.Unlock()
}

func (m *LiveMonitor) pollLoop() {
	ticker := time.NewTicker(600 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			m.checkState()
			m.checkGameEvents()
		}
	}
}

func (m *LiveMonitor) checkState() {
	// 1. 获取当前玩家名字 (若尚未缓存)
	if m.activeName == "" {
		resp, err := m.client.Get("https://127.0.0.1:2999/liveclientdata/activeplayer")
		if err == nil && resp.StatusCode == http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			var act struct {
				SummonerName   string `json:"summonerName"`
				RiotIdGameName string `json:"riotIdGameName"`
			}
			if err := json.Unmarshal(body, &act); err == nil {
				if act.RiotIdGameName != "" {
					m.activeName = act.RiotIdGameName
				} else {
					m.activeName = act.SummonerName
				}
			}
		}
	}

	// 2. 获取 playerlist
	resp, err := m.client.Get("https://127.0.0.1:2999/liveclientdata/playerlist")
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return
	}

	var players []struct {
		SummonerName string  `json:"summonerName"`
		ChampionName string  `json:"championName"`
		IsDead       bool    `json:"isDead"`
		RespawnTimer float64 `json:"respawnTimer"`
	}
	if err := json.Unmarshal(body, &players); err != nil || len(players) == 0 {
		return
	}

	var mePlayer *struct {
		SummonerName string  `json:"summonerName"`
		ChampionName string  `json:"championName"`
		IsDead       bool    `json:"isDead"`
		RespawnTimer float64 `json:"respawnTimer"`
	}

	// 匹配自己
	if m.activeName != "" {
		for i := range players {
			p := &players[i]
			if strings.EqualFold(p.SummonerName, m.activeName) || strings.Contains(p.SummonerName, m.activeName) {
				mePlayer = p
				break
			}
		}
	}

	// 如果按名字找不到（或单人对局），降级取第一个
	if mePlayer == nil && len(players) > 0 {
		mePlayer = &players[0]
	}

	if mePlayer == nil {
		return
	}

	isDead := mePlayer.IsDead
	respawnTimer := mePlayer.RespawnTimer

	// 状态机翻转处理
	m.mu.Lock()
	wasDead := m.wasDead
	onDeath := m.onDeath
	onRespawn := m.onRespawn
	onTick := m.onTick
	m.mu.Unlock()

	info := DeathInfo{
		IsDead:       isDead,
		RespawnTimer: respawnTimer,
		ChampionName: mePlayer.ChampionName,
		SummonerName: mePlayer.SummonerName,
	}

	if isDead && !wasDead {
		// 死亡发生瞬间
		m.mu.Lock()
		m.wasDead = true
		m.mu.Unlock()
		if onDeath != nil {
			onDeath(info)
		}
	} else if wasDead && (!isDead || respawnTimer <= 0) {
		// 复活瞬间
		m.mu.Lock()
		m.wasDead = false
		m.mu.Unlock()
		if onRespawn != nil {
			onRespawn()
		}
	} else if wasDead && isDead {
		// 持续死亡中：派发倒计时 tick
		if onTick != nil {
			onTick(info)
		}
	}
}

type rawLiveEvent struct {
	EventID    int    `json:"EventID"`
	EventName  string `json:"EventName"`
	KillerName string `json:"KillerName"`
	VictimName string `json:"VictimName"`
	Recipient  string `json:"Recipient"`
	KillStreak int    `json:"KillStreak"`
	Stolen     string `json:"Stolen"`
}

func matchPlayerName(candidate, activeName string) bool {
	if candidate == "" || activeName == "" {
		return false
	}
	return strings.EqualFold(candidate, activeName) || strings.Contains(strings.ToLower(candidate), strings.ToLower(activeName))
}

func evaluateLiveEvent(ev rawLiveEvent, activeName string, consecutiveDeaths *int) *GameEvent {
	switch ev.EventName {
	case "FirstBlood":
		if matchPlayerName(ev.Recipient, activeName) {
			return &GameEvent{Type: "first_blood", Count: 1, Actor: activeName}
		}
	case "Multikill":
		if matchPlayerName(ev.KillerName, activeName) && ev.KillStreak >= 3 {
			evType := "triple_kill"
			if ev.KillStreak == 4 {
				evType = "quadra_kill"
			} else if ev.KillStreak >= 5 {
				evType = "penta_kill"
			}
			return &GameEvent{Type: evType, Count: ev.KillStreak, Actor: activeName}
		}
	case "BaronKill", "DragonKill", "HeraldKill":
		if matchPlayerName(ev.KillerName, activeName) && strings.EqualFold(ev.Stolen, "True") {
			return &GameEvent{Type: "objective_steal", Count: 1, Actor: activeName}
		}
	case "ChampionKill":
		if matchPlayerName(ev.KillerName, activeName) {
			*consecutiveDeaths = 0
		} else if matchPlayerName(ev.VictimName, activeName) {
			*consecutiveDeaths++
			if *consecutiveDeaths >= 3 {
				return &GameEvent{Type: "death_streak", Count: *consecutiveDeaths, Actor: activeName}
			}
		}
	}
	return nil
}

func (m *LiveMonitor) checkGameEvents() {
	m.mu.Lock()
	onEvent := m.onEvent
	activeName := m.activeName
	m.mu.Unlock()
	if onEvent == nil || activeName == "" {
		return
	}

	resp, err := m.client.Get("https://127.0.0.1:2999/liveclientdata/eventdata")
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		return
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return
	}

	var payload struct {
		Events []rawLiveEvent `json:"Events"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return
	}

	m.mu.Lock()
	if m.seenEvents == nil {
		m.seenEvents = make(map[int]bool)
	}
	var triggered []GameEvent
	for _, ev := range payload.Events {
		if m.seenEvents[ev.EventID] {
			continue
		}
		m.seenEvents[ev.EventID] = true
		if ge := evaluateLiveEvent(ev, activeName, &m.consecutiveDeaths); ge != nil {
			triggered = append(triggered, *ge)
		}
	}
	m.mu.Unlock()

	for _, ge := range triggered {
		onEvent(ge)
	}
}

// GetRandomVideoFromFolder 从指定文件夹中随机选取一个视频文件
func GetRandomVideoFromFolder(folder string) (string, error) {
	if folder == "" {
		return "", fmt.Errorf("视频文件夹路径为空")
	}

	entries, err := os.ReadDir(folder)
	if err != nil {
		return "", fmt.Errorf("读取视频目录失败: %w", err)
	}

	validExts := map[string]bool{
		".mp4":  true,
		".webm": true,
		".mkv":  true,
		".mov":  true,
		".avi":  true,
	}

	var videoFiles []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if validExts[ext] {
			videoFiles = append(videoFiles, filepath.Join(folder, e.Name()))
		}
	}

	if len(videoFiles) == 0 {
		return "", fmt.Errorf("目录中未找到支持的视频文件 (.mp4/.webm)")
	}

	rand.Seed(time.Now().UnixNano())
	chosen := videoFiles[rand.Intn(len(videoFiles))]
	return chosen, nil
}
