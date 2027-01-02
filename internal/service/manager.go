package service

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"lol/internal/analysis"
	"lol/internal/config"
	"lol/internal/hudtoast"
	"lol/internal/lcu"
	"lol/internal/livegame"
	"lol/internal/sysmon"

	"github.com/gorilla/websocket"
)

type LogEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"` // "info", "success", "warn", "error"
	Message string `json:"message"`
}

type ServiceStatus struct {
	Connected       bool              `json:"connected"`
	Port            int               `json:"port"`
	Phase           string            `json:"phase"`
	Summoner        *lcu.SummonerInfo `json:"summoner"`
	StatusMessage   string            `json:"statusMessage"`
	LobbyMembers    int               `json:"lobbyMembers"`
	LobbyReady      bool              `json:"lobbyReady"`
	TargetMembers   int               `json:"targetMembers"`
}

type Manager struct {
	mu           sync.RWMutex
	client       *lcu.Client
	analyzer     *analysis.Analyzer
	lastAnalysis *analysis.MatchAnalysisResult
	status       ServiceStatus
	logs         []LogEntry
	maxLogs      int
	eventEmitter func(eventName string, data ...interface{})

	// Automation flow states
	isSearching          bool
	isPlayAgainTriggered bool
	queueCancel          context.CancelFunc
	playAgainCancel      context.CancelFunc
	benchCancel          context.CancelFunc
	todayStats           *analysis.TodayStats
	myChatPID            string
	lastFriendsEmit      time.Time
	wasInProgress        bool
	stopChan             chan struct{}
	liveMonitor          *livegame.LiveMonitor
}

func NewManager(eventEmitter func(eventName string, data ...interface{})) *Manager {
	mgr := &Manager{
		eventEmitter: eventEmitter,
		maxLogs:      200,
		logs:         make([]LogEntry, 0, 200),
		status: ServiceStatus{
			Connected: false,
			Phase:     "None",
		},
		stopChan:    make(chan struct{}),
		liveMonitor: livegame.NewLiveMonitor(),
	}

	mgr.liveMonitor.SetCallbacks(
		func(info livegame.DeathInfo) {
			cfg := config.Get()
			minSec := cfg.DeathVideo.MinRespawnSeconds
			if minSec <= 0 {
				minSec = 15
			}
			if info.RespawnTimer > 0 && info.RespawnTimer < float64(minSec) {
				mgr.AddLog("info", "[局内感知] 玩家阵亡 (复活 %.0f秒 < 阈值 %d秒)，跳过死亡视频弹窗", info.RespawnTimer, minSec)
				return
			}
			mgr.AddLog("warn", "[局内感知] 玩家阵亡！复活倒计时: %.0f秒", info.RespawnTimer)
			if mgr.eventEmitter != nil {
				mgr.eventEmitter("live:player_died", info)
			}
		},
		func() {
			mgr.AddLog("success", "[局内感知] 玩家已复活！自动关闭视频娱乐窗")
			if mgr.eventEmitter != nil {
				mgr.eventEmitter("live:player_respawned", true)
			}
		},
		func(info livegame.DeathInfo) {
			if mgr.eventEmitter != nil {
				mgr.eventEmitter("live:tick", info)
			}
		},
	)

	mgr.liveMonitor.SetEventCallback(func(ev livegame.GameEvent) {
		cfg := config.Get()
		if !cfg.SoundPack.Enabled {
			return
		}
		allow := false
		switch ev.Type {
		case "first_blood":
			allow = cfg.SoundPack.FirstBlood
		case "triple_kill", "quadra_kill", "penta_kill":
			allow = cfg.SoundPack.MultiKill
		case "objective_steal":
			allow = cfg.SoundPack.ObjectiveSteal
		case "death_streak":
			allow = cfg.SoundPack.DeathStreak
		}
		if !allow {
			return
		}
		mgr.AddLog("info", "[局内彩蛋] 触发事件: %s (x%d)", ev.Type, ev.Count)
		if mgr.eventEmitter != nil {
			mgr.eventEmitter("live:game_event", ev)
		}
	})

	return mgr
}

func (m *Manager) AddLog(level, format string, a ...interface{}) {
	msg := fmt.Sprintf(format, a...)
	now := time.Now().Format("15:04:05")
	entry := LogEntry{
		Time:    now,
		Level:   level,
		Message: msg,
	}

	m.mu.Lock()
	m.logs = append(m.logs, entry)
	if len(m.logs) > m.maxLogs {
		m.logs = m.logs[1:]
	}
	m.mu.Unlock()

	if m.eventEmitter != nil {
		m.eventEmitter("log:new", entry)
	}
}

func (m *Manager) GetLogs() []LogEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	copied := make([]LogEntry, len(m.logs))
	copy(copied, m.logs)
	return copied
}

func (m *Manager) ClearLogs() {
	m.mu.Lock()
	m.logs = make([]LogEntry, 0, m.maxLogs)
	m.mu.Unlock()
	if m.eventEmitter != nil {
		m.eventEmitter("log:clear", true)
	}
}

func (m *Manager) GetStatus() ServiceStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.status
}

func (m *Manager) setConnected(connected bool, port int, client *lcu.Client) {
	m.mu.Lock()
	m.status.Connected = connected
	m.status.Port = port
	m.client = client
	if connected {
		m.status.StatusMessage = ""
		m.analyzer = analysis.NewAnalyzer(client)
	} else {
		m.analyzer = nil
		m.status.Phase = "None"
		m.status.Summoner = nil
		m.status.LobbyMembers = 0
		m.status.LobbyReady = false
	}
	currStatus := m.status
	m.mu.Unlock()

	if m.eventEmitter != nil {
		m.eventEmitter("status:change", currStatus)
	}
}

func (m *Manager) setDisconnectedWithMessage(msg string) {
	m.mu.Lock()
	changed := m.status.Connected || m.status.StatusMessage != msg
	m.status.Connected = false
	m.status.Port = 0
	m.status.Phase = "None"
	m.status.Summoner = nil
	m.status.StatusMessage = msg
	m.status.LobbyMembers = 0
	m.status.LobbyReady = false
	m.client = nil
	m.analyzer = nil
	currStatus := m.status
	m.mu.Unlock()

	if changed && m.eventEmitter != nil {
		m.eventEmitter("status:change", currStatus)
	}
}

func (m *Manager) setLobbyProgress(members int, ready bool, target int) {
	m.mu.Lock()
	if m.status.LobbyMembers == members && m.status.LobbyReady == ready && m.status.TargetMembers == target {
		m.mu.Unlock()
		return
	}
	m.status.LobbyMembers = members
	m.status.LobbyReady = ready
	m.status.TargetMembers = target
	currStatus := m.status
	m.mu.Unlock()

	if m.eventEmitter != nil {
		m.eventEmitter("status:change", currStatus)
	}
}

func (m *Manager) setPhase(phase string) {
	m.mu.Lock()
	m.status.Phase = phase
	if phase != "Lobby" {
		m.status.LobbyMembers = 0
		m.status.LobbyReady = false
	}
	currStatus := m.status
	m.mu.Unlock()

	if m.eventEmitter != nil {
		m.eventEmitter("status:change", currStatus)
	}
}

func (m *Manager) updateSummoner(info *lcu.SummonerInfo) {
	m.mu.Lock()
	m.status.Summoner = info
	currStatus := m.status
	m.mu.Unlock()

	if m.eventEmitter != nil {
		m.eventEmitter("status:change", currStatus)
	}
}

// Start launches background monitoring loop
func (m *Manager) Start() {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				m.AddLog("error", "后台监控发生未捕获异常: %v，5秒后重启监控...", r)
				time.Sleep(5 * time.Second)
				m.Start()
			}
		}()

		for {
			select {
			case <-m.stopChan:
				return
			default:
			}

			port, token, err := lcu.GetCredentials()
			if err != nil {
				m.setDisconnectedWithMessage(err.Error())
				time.Sleep(2 * time.Second)
				continue
			}

			client := lcu.NewClient(port, token)
			m.setConnected(true, port, client)
			m.AddLog("info", "检测到英雄联盟客户端 (端口: %d)，正在建立长连接...", port)

			// Fetch summoner profile
			go func() {
				defer func() {
					if r := recover(); r != nil {
						// ignore summoner fetch panic
					}
				}()
				time.Sleep(1 * time.Second)
				if client == nil {
					return
				}
				if summoner, err := client.GetCurrentSummoner(); err == nil {
					m.updateSummoner(summoner)
					m.AddLog("info", "欢迎召唤师: %s (Lv.%d)", summoner.DisplayName, summoner.SummonerLevel)
				}
			}()

			// Query initial gameflow phase immediately
			go func() {
				defer func() {
					if r := recover(); r != nil {
						// ignore initial phase panic
					}
				}()
				time.Sleep(500 * time.Millisecond)
				if client == nil {
					return
				}
				status, body, err := client.Request(http.MethodGet, "/lol-gameflow/v1/gameflow-phase", nil)
				if err == nil && status == http.StatusOK {
					var initialPhase string
					if err := json.Unmarshal(body, &initialPhase); err == nil && initialPhase != "" {
						m.handlePhaseChange(initialPhase, client)
					}
				}
			}()

			if err := m.listenWebSocket(port, token, client); err != nil {
				m.AddLog("warn", "与客户端连接断开: %v，准备重连...", err)
				m.setConnected(false, 0, nil)
				time.Sleep(3 * time.Second)
			}
		}
	}()
}

func (m *Manager) Stop() {
	if m.liveMonitor != nil {
		m.liveMonitor.Stop()
	}
	close(m.stopChan)
}

func (m *Manager) listenWebSocket(port int, token string, client *lcu.Client) error {
	wsURL := fmt.Sprintf("wss://127.0.0.1:%d", port)
	auth := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", "riot", token)))

	header := http.Header{}
	header.Set("Authorization", "Basic "+auth)

	dialer := websocket.Dialer{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	u, _ := url.Parse(wsURL)
	conn, _, err := dialer.Dial(u.String(), header)
	if err != nil {
		return err
	}
	defer conn.Close()

	m.AddLog("success", "已成功订阅 LCU 事件总线，自动化引擎就绪！")

	// Subscribe to OnJsonApiEvent
	if err := conn.WriteMessage(websocket.TextMessage, []byte(`[5, "OnJsonApiEvent"]`)); err != nil {
		return err
	}

	type lcuEventMsg struct {
		Data      json.RawMessage `json:"data"`
		EventType string          `json:"event_type"`
		Uri       string          `json:"uri"`
	}

	for {
		msgType, message, err := conn.ReadMessage()
		if err != nil {
			return err
		}

		if msgType != websocket.TextMessage {
			continue
		}

		prefix := []byte(`[8,"OnJsonApiEvent",`)
		idx := bytes.Index(message, prefix)
		if idx == -1 {
			continue
		}

		rawJSON := message[idx+len(prefix) : len(message)-1]
		var evt lcuEventMsg
		if err := json.Unmarshal(rawJSON, &evt); err != nil {
			continue
		}

		// Gameflow Phase Listener
		if evt.Uri == "/lol-gameflow/v1/gameflow-phase" {
			var phase string
			if err := json.Unmarshal(evt.Data, &phase); err == nil {
				m.handlePhaseChange(phase, client)
			}
		}

		// Real-time ARAM Bench Instant Listener (zero-delay reaction to bench updates!)
		if evt.Uri == "/lol-champ-select/v1/session" && len(evt.Data) > 0 {
			cfg := config.Get()
			if cfg.AramBench.Enabled && hasAramBenchTargets(cfg.AramBench) {
				if session, err := lcu.ParseChampSelectBenchSession(evt.Data); err == nil && session != nil && (session.BenchEnabled || len(session.BenchChampionIDs) > 0) {
					targetID := pickBenchSwapTargetFromConfig(cfg.AramBench, session.BenchChampionIDs, session.LocalChampionID)
					if targetID > 0 && cfg.AramBench.AutoSwap {
						go func(tid int) {
							if err := client.BenchSwap(tid); err == nil {
								champName := m.resolveChampionDisplayName(tid)
								m.AddLog("success", "[大乱斗秒抢] >>> 事件瞬时秒抢本命英雄成功：【%s】(ID: %d)！<<<", champName, tid)
								hudtoast.ShowOverLOL("秒抢成功", fmt.Sprintf("已为你换到【%s】", champName), hudtoast.KindSuccess, 2600*time.Millisecond)
								if m.eventEmitter != nil {
									m.eventEmitter("aram:bench_swapped", map[string]interface{}{"championId": tid, "championName": champName})
								}
							}
						}(targetID)
					}
				}
			}
		}

		// Real-time Friend Chat Message Listener (supports both /messages/{id} and conversation lastMessage updates)
		if (evt.EventType == "Create" || evt.EventType == "Update") && strings.HasPrefix(evt.Uri, "/lol-chat/v1/conversations/") {
			if strings.Contains(evt.Uri, "/messages") {
				if convID, ok := lcu.ExtractConversationIDFromMessageURI(evt.Uri); ok {
					var raw struct {
						ID             string `json:"id"`
						FromPID        string `json:"fromPid"`
						FromID         string `json:"fromId"`
						FromSummonerID int64  `json:"fromSummonerId"`
						Body           string `json:"body"`
						Timestamp      string `json:"timestamp"`
						Type           string `json:"type"`
					}
					if json.Unmarshal(evt.Data, &raw) == nil && raw.Type != "system" && strings.TrimSpace(raw.Body) != "" {
						from := raw.FromPID
						if from == "" {
							from = raw.FromID
						}
						myPID := m.ensureMyChatPID(client)
						msg := lcu.ChatMessage{
							ID:             raw.ID,
							ConversationID: convID,
							FromPID:        from,
							FromSummonerID: raw.FromSummonerID,
							Body:           raw.Body,
							Timestamp:      raw.Timestamp,
							Type:           "chat",
							IsSelf:         lcu.SameChatPeer(from, myPID),
						}
						if m.eventEmitter != nil {
							m.eventEmitter("chat:message", msg)
						}
					}
				}
			} else {
				// Conversation-level update (e.g. new incoming message creates/updates conversation.lastMessage)
				var conv struct {
					ID          string `json:"id"`
					PID         string `json:"pid"`
					Type        string `json:"type"`
					LastMessage *struct {
						ID             string `json:"id"`
						FromPID        string `json:"fromPid"`
						FromID         string `json:"fromId"`
						FromSummonerID int64  `json:"fromSummonerId"`
						Body           string `json:"body"`
						Timestamp      string `json:"timestamp"`
						Type           string `json:"type"`
					} `json:"lastMessage"`
				}
				if json.Unmarshal(evt.Data, &conv) == nil && conv.Type == "chat" && conv.LastMessage != nil && conv.LastMessage.Type != "system" && strings.TrimSpace(conv.LastMessage.Body) != "" {
					lm := conv.LastMessage
					from := lm.FromPID
					if from == "" {
						from = lm.FromID
					}
					convID := conv.ID
					if convID == "" {
						convID = conv.PID
					}
					myPID := m.ensureMyChatPID(client)
					msg := lcu.ChatMessage{
						ID:             lm.ID,
						ConversationID: convID,
						FromPID:        from,
						FromSummonerID: lm.FromSummonerID,
						Body:           lm.Body,
						Timestamp:      lm.Timestamp,
						Type:           "chat",
						IsSelf:         lcu.SameChatPeer(from, myPID),
					}
					if m.eventEmitter != nil {
						m.eventEmitter("chat:message", msg)
					}
				}
			}
		}

		// Friend Online Status Listener (throttled)
		if strings.HasPrefix(evt.Uri, "/lol-chat/v1/friends") {
			m.mu.Lock()
			shouldEmit := time.Since(m.lastFriendsEmit) >= 2*time.Second
			if shouldEmit {
				m.lastFriendsEmit = time.Now()
			}
			m.mu.Unlock()
			if shouldEmit && m.eventEmitter != nil {
				m.eventEmitter("chat:friends_changed", true)
			}
		}
	}
}

func (m *Manager) handlePhaseChange(phase string, client *lcu.Client) {
	defer func() {
		if r := recover(); r != nil {
			m.AddLog("error", "处理阶段转换异常: %v", r)
		}
	}()

	if client == nil {
		return
	}

	cfg := config.Get()
	m.setPhase(phase)
	m.AddLog("info", "游戏阶段状态转换 ➔ %s", phase)

	// 2.0 局内对局感知生命周期控制 (2999 端口: 死亡视频 + 局内音效彩蛋)
	if phase == "InProgress" {
		if (cfg.DeathVideo.Enabled || cfg.SoundPack.Enabled) && m.liveMonitor != nil {
			m.AddLog("info", "[局内感知] 对局已进入战场，激活实时事件与死亡监控 (2999端口)")
			m.liveMonitor.Start()
		}
	} else {
		if m.liveMonitor != nil {
			m.liveMonitor.Stop()
		}
	}

	// Whenever leaving Lobby/ChampSelect, cancel active watchers immediately
	m.mu.Lock()
	if phase != "Lobby" && m.queueCancel != nil {
		m.queueCancel()
		m.queueCancel = nil
		m.isSearching = false
	}
	if phase != "ChampSelect" && m.benchCancel != nil {
		m.benchCancel()
		m.benchCancel = nil
	}
	if phase == "Lobby" && m.playAgainCancel != nil {
		m.playAgainCancel()
		m.playAgainCancel = nil
	}
	m.mu.Unlock()

	switch phase {
	case "Lobby":
		m.mu.Lock()
		m.isPlayAgainTriggered = false
		if m.queueCancel != nil {
			m.queueCancel()
			m.queueCancel = nil
		}
		if !cfg.AutoQueue {
			m.isSearching = false
			m.mu.Unlock()
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		m.queueCancel = cancel
		m.isSearching = true
		m.mu.Unlock()

		go func() {
			defer func() {
				if r := recover(); r != nil {
					m.AddLog("error", "智能排队协程异常: %v", r)
				}
				m.mu.Lock()
				m.isSearching = false
				m.queueCancel = nil
				m.mu.Unlock()
			}()
			m.AddLog("info", "[智能排队] 检测到处于房间中，将在 2 秒后确认全员就绪...")
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
			m.executeAutoQueue(ctx, client)
		}()

	case "Matchmaking":
		m.mu.Lock()
		m.isSearching = true
		m.mu.Unlock()

	case "ReadyCheck":
		m.mu.Lock()
		m.isSearching = false
		m.mu.Unlock()

		if !cfg.AutoAccept {
			m.AddLog("info", "[对局就绪] 自动接受已关闭，请手动点击接受。")
			return
		}

		delay := cfg.AcceptDelayMs
		if delay < 0 {
			delay = 0
		}
		m.AddLog("warn", "[对局就绪] 发现匹配对局！将在 %d ms 后自动接受...", delay)

		go func() {
			defer func() {
				if r := recover(); r != nil {
					m.AddLog("error", "自动接受协程异常: %v", r)
				}
			}()
			time.Sleep(time.Duration(delay) * time.Millisecond)
			if client == nil {
				return
			}
			if err := client.AcceptMatch(); err != nil {
				m.AddLog("error", "[自动接受失败] %v", err)
			} else {
				m.AddLog("success", "[自动接受成功] >>> 已成功自动接受对局！<<<")
			}
		}()

	case "ChampSelect", "InProgress":
		m.mu.Lock()
		m.isSearching = false
		m.isPlayAgainTriggered = false
		if phase == "InProgress" {
			m.wasInProgress = true
		}
		if phase == "ChampSelect" {
			if m.benchCancel != nil {
				m.benchCancel()
			}
			bCtx, bCancel := context.WithCancel(context.Background())
			m.benchCancel = bCancel
			go m.watchAramBench(bCtx, client)
			go m.announceTeamSide(bCtx, client)
		}
		m.mu.Unlock()
		go func() {
			defer func() {
				if r := recover(); r != nil {
					m.AddLog("error", "战绩评估协程异常: %v", r)
				}
			}()
			time.Sleep(1500 * time.Millisecond)
			m.AddLog("info", "[战绩分析] 进入选人/对局阶段，正在自动评估玩家最近10场战绩...")
			if res, err := m.GetMatchAnalysis(); err == nil && res != nil && res.HasData {
				m.AddLog("success", "[战绩分析] 玩家战绩与马匹评定已完成！(蓝方:%d人, 红方:%d人)", len(res.BlueTeam), len(res.RedTeam))
			}
		}()

	case "WaitingForStats":
		m.mu.Lock()
		m.isSearching = false
		endedMatch := m.wasInProgress
		m.wasInProgress = false
		m.mu.Unlock()
		m.AddLog("info", "[对局结算] 游戏已结束，正在等待客户端加载战绩数据...")
		if endedMatch {
			m.handlePostMatchWellness()
		}

	case "PreEndOfGame":
		m.mu.Lock()
		m.isSearching = false
		m.mu.Unlock()
		if cfg.AutoPlayAgain {
			go func() {
				defer func() {
					if r := recover(); r != nil {
					}
				}()
				m.AddLog("info", "[对局结算] 检测到荣誉点赞界面，正在自动跳过...")
				if client != nil {
					_, _, _ = client.Request(http.MethodPost, "/lol-pre-end-of-game/v1/skip-pre-end-of-game", nil)
				}
			}()
		}

	case "EndOfGame":
		m.mu.Lock()
		m.isSearching = false
		if !m.isPlayAgainTriggered && cfg.AutoPlayAgain {
			m.isPlayAgainTriggered = true
			if m.playAgainCancel != nil {
				m.playAgainCancel()
			}
			ctx, cancel := context.WithCancel(context.Background())
			m.playAgainCancel = cancel
			m.mu.Unlock()
			go func() {
				defer func() {
					if r := recover(); r != nil {
						m.AddLog("error", "再来一局协程异常: %v", r)
					}
					m.mu.Lock()
					m.playAgainCancel = nil
					m.mu.Unlock()
				}()
				m.AddLog("info", "[对局结算] 已进入战绩结算界面，正在点击【再来一局】返回组队房间...")
				for i := 0; i < 8; i++ {
					select {
					case <-ctx.Done():
						return
					case <-time.After(1 * time.Second):
					}
					if client == nil {
						return
					}
					_, _, _ = client.Request(http.MethodPost, "/lol-pre-end-of-game/v1/skip-pre-end-of-game", nil)
					status, _, err := client.Request(http.MethodPost, "/lol-lobby/v2/play-again", nil)
					if err == nil && (status == http.StatusOK || status == http.StatusNoContent) {
						m.AddLog("success", "[对局结算] >>> 已成功点击【再来一局】，正在返回组队房间... <<<")
						return
					}
				}
				m.AddLog("warn", "[对局结算] 自动点击【再来一局】未响应，请手动点击。")
			}()
		} else {
			m.mu.Unlock()
		}

	default:
		m.mu.Lock()
		m.isSearching = false
		m.mu.Unlock()
	}
}

func (m *Manager) executeAutoQueue(ctx context.Context, client *lcu.Client) {
	defer func() {
		if r := recover(); r != nil {
			m.AddLog("error", "自动排队执行异常: %v", r)
		}
	}()

	if client == nil {
		return
	}

	cfg := config.Get()
	if cfg.TiltGuard.PauseAutoQueueOnTilt {
		if ts, err := m.GetTodayStats(); err == nil && ts != nil && ts.TiltWarning {
			m.AddLog("warn", "[防红温冷静锁] 今日已连败 %d 场（阈值 %d 场），已自动暂停智能排队，建议休息几分钟！", -ts.CurrentStreak, cfg.TiltGuard.LossStreakLimit)
			return
		}
	}
	if cfg.Wellness.BedtimeEnabled {
		if IsPastBedtime(time.Now(), cfg.Wellness.BedtimeHour, cfg.Wellness.BedtimeMinute) {
			m.AddLog("warn", "[防熬夜守护] 已到设定休息时间 (%02d:%02d)，已自动暂停智能排队，早点休息！", cfg.Wellness.BedtimeHour, cfg.Wellness.BedtimeMinute)
			if m.eventEmitter != nil {
				m.eventEmitter("wellness:bedtime_reached", map[string]interface{}{"reason": "time"})
			}
			return
		}
		if cfg.Wellness.MaxGamesTonight > 0 {
			if ts, err := m.GetTodayStats(); err == nil && ts != nil && ts.Games >= cfg.Wellness.MaxGamesTonight {
				m.AddLog("warn", "[防熬夜守护] 今日已完成 %d/%d 局目标，已自动暂停智能排队，早点休息！", ts.Games, cfg.Wellness.MaxGamesTonight)
				if m.eventEmitter != nil {
					m.eventEmitter("wellness:bedtime_reached", map[string]interface{}{"reason": "games", "games": ts.Games})
				}
				return
			}
		}
	}
	targetMembers := cfg.TargetMembers
	lastLoggedMembers := -1
	lastLoggedLeader := false
	hasLoggedLeader := false
	lastStatusTime := time.Time{}
	lastErrorTime := time.Time{}

	for i := 0; ; i++ {
		select {
		case <-ctx.Done():
			return
		default:
		}

		st, err := client.GetLobbyStatus()
		if err != nil || st == nil {
			m.setLobbyProgress(0, false, targetMembers)
			m.AddLog("info", "[智能排队] 已退出组队房间，已停止自动排队。")
			return
		}
		m.setLobbyProgress(st.MemberCount, st.CanStartActivity, targetMembers)

		// 人数要求判定：若 targetMembers > 0，必须达到目标人数才开；0为不限人数
		countSatisfied := (targetMembers <= 0) || (st.MemberCount >= targetMembers)

		if countSatisfied && st.CanStartActivity && st.IsLeader {
			now := time.Now()
			shouldLogAttempt := lastErrorTime.IsZero() || now.Sub(lastErrorTime) >= 10*time.Second
			if shouldLogAttempt {
				if targetMembers > 0 {
					m.AddLog("success", "[智能排队] >>> 房间已达目标人数 (%d/%d人) 且全员就绪！立即发起排队... <<<", st.MemberCount, targetMembers)
				} else {
					m.AddLog("success", "[智能排队] >>> 房间全员就绪 (%d人)！立即发起排队... <<<", st.MemberCount)
				}
			}

			if err := client.StartMatchmaking(); err != nil {
				if shouldLogAttempt {
					lastErrorTime = now
					m.AddLog("error", "[智能排队] 发起排队失败: %v（将继续监测并在可排队时重试）", err)
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(2 * time.Second):
				}
				continue
			}
			m.AddLog("success", "[智能排队] >>> 已成功进入排队队列！<<<")
			return
		}

		// 限制日志刷屏频率：仅在人数/房主状态变动或每隔10秒心跳时输出一次提示
		now := time.Now()
		leaderChanged := !hasLoggedLeader || st.IsLeader != lastLoggedLeader
		shouldLog := (st.MemberCount != lastLoggedMembers) || leaderChanged || now.Sub(lastStatusTime) >= 10*time.Second
		if shouldLog {
			lastLoggedMembers = st.MemberCount
			lastLoggedLeader = st.IsLeader
			hasLoggedLeader = true
			lastStatusTime = now

			if !st.IsLeader {
				if targetMembers > 0 {
					m.AddLog("info", "[智能排队] 当前不是房主 (%d/%d人)，持续等待房主转移... (已等待 %d 秒)", st.MemberCount, targetMembers, i+1)
				} else {
					m.AddLog("info", "[智能排队] 当前不是房主 (%d人)，持续等待房主转移... (已等待 %d 秒)", st.MemberCount, i+1)
				}
			} else if !countSatisfied {
				m.AddLog("info", "[智能排队] 目标人数 %d 人，当前房间 %d 人，等待队友进房... (已等待 %d 秒)", targetMembers, st.MemberCount, i+1)
			} else {
				m.AddLog("info", "[智能排队] 房间人数已达标 (%d人)，正在等待全员就绪/选定分路... (已等待 %d 秒)", st.MemberCount, i+1)
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(1 * time.Second):
		}
	}
}

func (m *Manager) TriggerMatchmaking() error {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return fmt.Errorf("客户端未连接")
	}
	m.AddLog("info", "[手动排队] 正在发起寻找对局...")
	return client.StartMatchmaking()
}

func (m *Manager) CancelMatchmaking() error {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return fmt.Errorf("客户端未连接")
	}
	m.AddLog("info", "[手动取消] 正在取消寻找对局...")
	return client.StopMatchmaking()
}

func (m *Manager) TriggerAccept() error {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return fmt.Errorf("客户端未连接")
	}
	m.AddLog("info", "[手动接受] 正在点击接受对局...")
	return client.AcceptMatch()
}

func (m *Manager) GetMatchAnalysis() (*analysis.MatchAnalysisResult, error) {
	m.mu.RLock()
	analyzer := m.analyzer
	last := m.lastAnalysis
	m.mu.RUnlock()

	if analyzer == nil {
		return last, fmt.Errorf("客户端未连接")
	}

	res, err := analyzer.AnalyzeCurrentMatch()
	if err == nil && res != nil {
		m.mu.Lock()
		m.lastAnalysis = res
		m.mu.Unlock()
		if m.eventEmitter != nil {
			m.eventEmitter("analysis:update", res)
		}
		return res, nil
	}
	return last, err
}

func (m *Manager) SendChatMessage(msg string) error {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return fmt.Errorf("客户端未连接")
	}
	m.AddLog("info", "[手动发言] 正在发送战报到房间聊天: %s", msg)
	return client.SendChatMessage(msg)
}

func (m *Manager) GenerateHorseReport() string {
	return m.GenerateHorseReportWithMode("teammates")
}

func (m *Manager) GenerateHorseReportWithMode(mode string) string {
	m.mu.RLock()
	analyzer := m.analyzer
	last := m.lastAnalysis
	m.mu.RUnlock()
	if analyzer == nil || last == nil {
		return ""
	}
	return analyzer.GenerateHorseReportWithMode(last, mode)
}

func (m *Manager) SearchPlayerAnalysis(query string) (*analysis.PlayerAnalysis, error) {
	m.mu.RLock()
	analyzer := m.analyzer
	m.mu.RUnlock()

	if analyzer == nil {
		return nil, fmt.Errorf("英雄联盟客户端未连接，请先启动游戏客户端")
	}

	return analyzer.SearchAndAnalyzePlayer(query)
}

func (m *Manager) GetMatchDetail(gameID int64) (*analysis.MatchDetail, error) {
	m.mu.RLock()
	analyzer := m.analyzer
	m.mu.RUnlock()

	if analyzer == nil {
		return nil, fmt.Errorf("英雄联盟客户端未连接，请先启动游戏客户端")
	}
	return analyzer.GetMatchDetail(gameID)
}

func (m *Manager) GetTodayStats() (*analysis.TodayStats, error) {
	m.mu.RLock()
	analyzer := m.analyzer
	cached := m.todayStats
	m.mu.RUnlock()
	if analyzer == nil {
		if cached != nil {
			return cached, nil
		}
		return &analysis.TodayStats{Date: time.Now().Format("2006-01-02")}, nil
	}
	stats, err := analyzer.GetTodayStats()
	if err == nil && stats != nil {
		m.mu.Lock()
		m.todayStats = stats
		m.mu.Unlock()
		return stats, nil
	}
	if cached != nil {
		return cached, nil
	}
	return stats, err
}

func (m *Manager) GetChampionOptions() []analysis.ChampionOption {
	m.mu.RLock()
	analyzer := m.analyzer
	m.mu.RUnlock()
	if analyzer == nil {
		return analysis.DefaultAramChampions
	}
	return analyzer.GetChampionOptions()
}

func (m *Manager) ensureMyChatPID(client *lcu.Client) string {
	m.mu.RLock()
	pid := m.myChatPID
	m.mu.RUnlock()
	if pid != "" || client == nil {
		return pid
	}
	if fetched, err := client.GetMyChatPID(); err == nil && fetched != "" {
		m.mu.Lock()
		m.myChatPID = fetched
		m.mu.Unlock()
		return fetched
	}
	return ""
}

func (m *Manager) GetFriends() ([]lcu.FriendInfo, error) {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return []lcu.FriendInfo{}, nil
	}
	return client.GetFriends()
}

func (m *Manager) GetFriendMessages(friendPID string) ([]lcu.ChatMessage, error) {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return []lcu.ChatMessage{}, nil
	}
	myPID := m.ensureMyChatPID(client)
	return client.GetFriendMessages(friendPID, myPID)
}

func (m *Manager) SendFriendMessage(friendPID, body string) (*lcu.ChatMessage, error) {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return nil, fmt.Errorf("客户端未连接")
	}
	myPID := m.ensureMyChatPID(client)
	return client.SendFriendMessage(friendPID, body, myPID)
}

func (m *Manager) InviteFriendToLobby(summonerID int64) error {
	m.mu.RLock()
	client := m.client
	m.mu.RUnlock()
	if client == nil {
		return fmt.Errorf("客户端未连接")
	}
	return client.InviteFriendToLobby(summonerID)
}

// IsPastBedtime checks whether local time `now` has reached or passed the configured bedtime
func IsPastBedtime(now time.Time, hour, minute int) bool {
	h, m := now.Hour(), now.Minute()
	curMins := h*60 + m
	targetMins := hour*60 + minute
	if hour < 6 {
		// Late-night bedtime (e.g. 00:30, 01:00): only active between 00:00 and 05:59
		return h < 6 && curMins >= targetMins
	}
	// Evening bedtime (e.g. 22:30, 23:30): active from target until 04:59 next morning
	return curMins >= targetMins || h < 5
}

func (m *Manager) handlePostMatchWellness() {
	cfg := config.Get()
	if cfg.Wellness.AutoShutdownAfterMatch {
		if err := sysmon.ScheduleShutdown(60); err != nil {
			m.AddLog("error", "[赛后自动关机] 触发定时关机失败: %v", err)
		} else {
			m.AddLog("warn", "[赛后自动关机] 本局已结束！系统将在 60 秒后关机，可在桌面伴侣页一键取消。")
			cfg.Wellness.AutoShutdownAfterMatch = false
			config.SetInMemory(cfg)
			if m.eventEmitter != nil {
				m.eventEmitter("wellness:shutdown_scheduled", map[string]interface{}{"seconds": 60})
			}
		}
	}
	if cfg.Wellness.BedtimeEnabled && IsPastBedtime(time.Now(), cfg.Wellness.BedtimeHour, cfg.Wellness.BedtimeMinute) {
		if m.eventEmitter != nil {
			m.eventEmitter("wellness:bedtime_reached", map[string]interface{}{"reason": "time"})
		}
	}
}

// pickBenchSwapTarget returns the highest-priority favorite champion on the bench if better than currentChampID
func pickBenchSwapTarget(favorites []int, benchIDs []int, currentChampID int) int {
	if len(favorites) == 0 || len(benchIDs) == 0 {
		return 0
	}
	onBench := make(map[int]bool, len(benchIDs))
	for _, id := range benchIDs {
		onBench[id] = true
	}
	currentRank := len(favorites) + 1
	for idx, fav := range favorites {
		if fav == currentChampID {
			currentRank = idx
			break
		}
	}
	for idx, fav := range favorites {
		if idx >= currentRank {
			break
		}
		if onBench[fav] {
			return fav
		}
	}
	return 0
}

func countAramBenchTargets(cfg config.AramBenchConfig) int {
	mode := cfg.PriorityMode
	if mode == "" {
		mode = "hybrid"
	}
	seen := make(map[int]bool)
	if mode == "tiers" || mode == "hybrid" {
		for _, tier := range cfg.PriorityTiers {
			for _, id := range tier.ChampionIDs {
				seen[id] = true
			}
		}
	}
	if mode == "ordered" || mode == "hybrid" {
		for _, id := range cfg.FavoriteChampions {
			seen[id] = true
		}
	}
	return len(seen)
}

func hasAramBenchTargets(cfg config.AramBenchConfig) bool {
	return countAramBenchTargets(cfg) > 0
}

func pickBenchSwapTargetFromConfig(cfg config.AramBenchConfig, benchIDs []int, currentChampID int) int {
	if len(benchIDs) == 0 {
		return 0
	}
	mode := cfg.PriorityMode
	if mode == "" {
		mode = "hybrid"
	}
	if mode == "ordered" {
		return pickBenchSwapTarget(cfg.FavoriteChampions, benchIDs, currentChampID)
	}

	onBench := make(map[int]bool, len(benchIDs))
	for _, id := range benchIDs {
		onBench[id] = true
	}

	var groups [][]int
	assigned := make(map[int]bool)
	for _, tier := range cfg.PriorityTiers {
		var grp []int
		for _, id := range tier.ChampionIDs {
			if id <= 0 || assigned[id] {
				continue
			}
			assigned[id] = true
			grp = append(grp, id)
		}
		if len(grp) > 0 {
			groups = append(groups, grp)
		}
	}
	if mode == "hybrid" {
		for _, id := range cfg.FavoriteChampions {
			if id <= 0 || assigned[id] {
				continue
			}
			assigned[id] = true
			groups = append(groups, []int{id})
		}
	}
	if len(groups) == 0 {
		return 0
	}

	currentGroupIdx := len(groups)
	for gIdx, grp := range groups {
		for _, id := range grp {
			if id == currentChampID {
				currentGroupIdx = gIdx
				break
			}
		}
		if currentGroupIdx != len(groups) {
			break
		}
	}

	for gIdx := 0; gIdx < currentGroupIdx; gIdx++ {
		var candidates []int
		for _, id := range groups[gIdx] {
			if onBench[id] {
				candidates = append(candidates, id)
			}
		}
		if len(candidates) == 1 {
			return candidates[0]
		}
		if len(candidates) > 1 {
			return candidates[rand.Intn(len(candidates))]
		}
	}
	return 0
}

func formatTeamSideMessage(team int) string {
	switch team {
	case 1:
		return "【当前阵营】蓝色方"
	case 2:
		return "【当前阵营】红色方"
	default:
		return ""
	}
}

func (m *Manager) announceTeamSide(ctx context.Context, client *lcu.Client) {
	defer func() {
		if r := recover(); r != nil {
			m.AddLog("error", "自动报阵营协程异常: %v", r)
		}
	}()
	if client == nil {
		return
	}
	var lastErr error
	for i := 0; i < 12; i++ {
		select {
		case <-ctx.Done():
			return
		case <-time.After(700 * time.Millisecond):
		}
		session, err := client.GetChampSelectBenchSession()
		if err != nil || session == nil {
			lastErr = err
			continue
		}
		msg := formatTeamSideMessage(session.LocalTeam)
		if msg == "" {
			continue
		}
		if err := client.SendChatMessage(msg); err == nil {
			m.AddLog("success", "[自动报阵营] >>> 已自动发送到选人房间：%s <<<", msg)
			return
		} else {
			lastErr = err
		}
	}
	if lastErr != nil {
		m.AddLog("warn", "[自动报阵营] 发送红蓝方失败: %v", lastErr)
	}
}

func (m *Manager) watchAramBench(ctx context.Context, client *lcu.Client) {
	defer func() {
		if r := recover(); r != nil {
			m.AddLog("error", "大乱斗备选池监控异常: %v", r)
		}
	}()
	if client == nil {
		return
	}
	if cfg := config.Get(); cfg.AramBench.Enabled && hasAramBenchTargets(cfg.AramBench) {
		m.AddLog("info", "[大乱斗秒抢] 备选池实时监控已启动（模式 %s，已配置 %d 个英雄）", cfg.AramBench.PriorityMode, countAramBenchTargets(cfg.AramBench))
	}

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	lastAlerted := 0
	lastErrLogAt := time.Time{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cfg := config.Get()
			if !cfg.AramBench.Enabled || !hasAramBenchTargets(cfg.AramBench) {
				continue
			}
			session, err := client.GetChampSelectBenchSession()
			if err != nil || session == nil || (!session.BenchEnabled && len(session.BenchChampionIDs) == 0) {
				continue
			}
			targetID := pickBenchSwapTargetFromConfig(cfg.AramBench, session.BenchChampionIDs, session.LocalChampionID)
			if targetID == 0 {
				continue
			}
			if cfg.AramBench.AutoSwap {
				if err := client.BenchSwap(targetID); err == nil {
					if targetID != lastAlerted {
						lastAlerted = targetID
						champName := m.resolveChampionDisplayName(targetID)
						m.AddLog("success", "[大乱斗秒抢] >>> 已自动从备选池抢到本命英雄：【%s】(ID: %d)！<<<", champName, targetID)
						hudtoast.ShowOverLOL("秒抢成功", fmt.Sprintf("已为你换到【%s】", champName), hudtoast.KindSuccess, 2600*time.Millisecond)
						if m.eventEmitter != nil {
							m.eventEmitter("aram:bench_swapped", map[string]interface{}{"championId": targetID, "championName": champName})
						}
					}
				} else if time.Since(lastErrLogAt) >= 3*time.Second {
					lastErrLogAt = time.Now()
					m.AddLog("warn", "[大乱斗秒抢] 尝试换取英雄 (ID: %d) 暂未成功（可能在冷却或未拥有），持续重试中: %v", targetID, err)
				}
			} else if targetID != lastAlerted {
				lastAlerted = targetID
				champName := m.resolveChampionDisplayName(targetID)
				m.AddLog("warn", "[大乱斗提醒] 备选池出现你的本命英雄【%s】(ID: %d)，快手速换取！", champName, targetID)
				hudtoast.ShowOverLOL("本命出现", fmt.Sprintf("备选池出现【%s】", champName), hudtoast.KindWarn, 2800*time.Millisecond)
			}
		}
	}
}

func (m *Manager) resolveChampionDisplayName(id int) string {
	for _, opt := range m.GetChampionOptions() {
		if opt.ID == id && strings.TrimSpace(opt.Name) != "" {
			return opt.Name
		}
	}
	return fmt.Sprintf("英雄#%d", id)
}
