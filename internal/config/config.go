package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type AlgorithmConfig struct {
	CustomWeightsEnabled bool `json:"customWeightsEnabled"` // 是否开启自定义权重
	DamageWeight         int  `json:"damageWeight"`         // 01 输出压制贡献 (默认 22)
	TankWeight           int  `json:"tankWeight"`           // 02 承伤抗压贡献 (默认 14)
	HealWeight           int  `json:"healWeight"`           // 03 治疗护盾贡献 (默认 8)
	KdaWeight            int  `json:"kdaWeight"`            // 04 参团/KDA (默认 14)
	WinRateWeight        int  `json:"winRateWeight"`        // 05 胜率基石 (默认 16)
	StreakWeight         int  `json:"streakWeight"`         // 06 连胜/连败心态 (默认 12)
	GuardianWeight       int  `json:"guardianWeight"`       // 07 出装与理解 (默认 6)
	RankTierWeight       int  `json:"rankTierWeight"`       // 08 排位段位 (默认 4)
	HighlightWeight      int  `json:"highlightWeight"`      // 09 高光爆发与推塔 (默认 4)
	StrictTiltPenalty    bool `json:"strictTiltPenalty"`    // 连败破防熔断降级 (默认 true)
}

type DeathVideoConfig struct {
	Enabled            bool   `json:"enabled"`            // 是否开启死亡视频弹窗
	Source             string `json:"source"`             // "local" 或 "douyin" (默认 "local")
	LocalFolder        string `json:"localFolder"`        // 本地自定义视频文件夹路径
	Volume             int    `json:"volume"`             // 默认音量 (0-100, 默认 40)
	AutoCloseOnRespawn bool   `json:"autoCloseOnRespawn"` // 复活自动关闭 (默认 true)
	ShowCountdown      bool   `json:"showCountdown"`      // 显示复活倒计时条 (默认 true)
	MinRespawnSeconds  int    `json:"minRespawnSeconds"`  // 最低触发复活时长(秒)，低于该值不弹窗打扰 (默认 15)
}

type AramBenchTier struct {
	Name        string `json:"name"`        // 层级名称 (例如 "A" / "B" / "C" 或自定义)
	ChampionIDs []int  `json:"championIds"` // 同层级内等优先级，备选池出现多个时随机选择
}

type AramBenchConfig struct {
	Enabled           bool            `json:"enabled"`           // 是否开启大乱斗本命英雄监控 (默认 false)
	AutoSwap          bool            `json:"autoSwap"`          // 备选池出现本命英雄时自动秒换 (默认 true)
	PriorityMode      string          `json:"priorityMode"`      // "ordered" | "tiers" | "hybrid" (默认 "hybrid")
	FavoriteChampions []int           `json:"favoriteChampions"` // 本命英雄 ID 列表 (按拖拽优先级排序)
	PriorityTiers     []AramBenchTier `json:"priorityTiers"`     // 分层优先级 (默认 A/B/C，支持自定义增删)
}

type TiltGuardConfig struct {
	Enabled              bool `json:"enabled"`              // 是否开启防红温守护提示 (默认 true)
	PauseAutoQueueOnTilt bool `json:"pauseAutoQueueOnTilt"` // 连败达到阈值时自动暂停智能排队 (默认 false)
	LossStreakLimit      int  `json:"lossStreakLimit"`      // 触发冷静提醒的连败场次阈值 (默认 3)
}

type SoundPackConfig struct {
	Enabled        bool `json:"enabled"`        // 是否开启局内高光/搞怪音效彩蛋 (默认 false)
	Volume         int  `json:"volume"`         // 音量 0-100 (默认 70)
	FirstBlood     bool `json:"firstBlood"`     // 一血提示音
	MultiKill      bool `json:"multiKill"`      // 三杀/四杀/五杀燃爆音效
	ObjectiveSteal bool `json:"objectiveSteal"` // 抢龙音效
	DeathStreak    bool `json:"deathStreak"`    // 连死3次搞怪提醒
}

type WellnessConfig struct {
	BreakReminderEnabled   bool `json:"breakReminderEnabled"`   // 对局感知护眼/喝水提醒 (默认 false)
	BreakIntervalMinutes   int  `json:"breakIntervalMinutes"`   // 提醒间隔分钟数 (默认 60)
	BedtimeEnabled         bool `json:"bedtimeEnabled"`         // 防熬夜守护 (默认 false)
	BedtimeHour            int  `json:"bedtimeHour"`            // 最晚小时 0-23 (默认 0 = 00:30)
	BedtimeMinute          int  `json:"bedtimeMinute"`          // 最晚分钟 0-59 (默认 30)
	MaxGamesTonight        int  `json:"maxGamesTonight"`        // 今晚最多对局数 (0 = 不限)
	AutoShutdownAfterMatch bool `json:"autoShutdownAfterMatch"` // 打完当前局 60 秒倒计时关机 (默认 false，单次触发后自动复位)
}

type FriendChatConfig struct {
	Enabled      bool `json:"enabled"`      // 是否开启应用内好友聊天 (开启后才在此处收发聊天与统计未读)
	SoundEnabled bool `json:"soundEnabled"` // 收到新消息时是否播放提示音
	Volume       int  `json:"volume"`       // 提示音音量 10-100 (默认 75)
}

type GamesHubConfig struct {
	EnabledModules      []string `json:"enabledModules"`      // 启用的游戏模块: lol, pubg, cs2, ow2, singleplayer
	AutoSwitchOnLaunch  bool     `json:"autoSwitchOnLaunch"`  // 检测到游戏启动时自动切换 Workspace
	PubgApiKey          string   `json:"pubgApiKey"`          // PUBG 官方开发者 API Key
	PubgPlatform        string   `json:"pubgPlatform"`        // steam / kakao / psn / xbox
	PubgConfigPath      string   `json:"pubgConfigPath"`      // PUBG GameUserSettings.ini 自定义路径
	Cs2GsiEnabled       bool     `json:"cs2GsiEnabled"`       // 开启 CS2 GSI 本地实时状态接收
	Cs2GsiPort          int      `json:"cs2GsiPort"`          // CS2 GSI HTTP 端口 (默认 59822)
	Cs2DeathVideoBridge bool     `json:"cs2DeathVideoBridge"` // CS2 阵亡时联动死亡摸鱼视频
	Cs2CfgDir           string   `json:"cs2CfgDir"`           // CS2 cfg 目录路径
}

type ScreenshotConfig struct {
	Enabled             bool   `json:"enabled"`             // 是否启用全局截图快捷键
	Hotkey              string `json:"hotkey"`              // 默认 "Alt+A"，冲突时静默失效
	HideWindowOnCapture bool   `json:"hideWindowOnCapture"` // 截图时自动隐藏主窗口
}

type LiveTranslateConfig struct {
	Mode                string `json:"mode"`                // "local" | "hybrid" | "cloud"
	SourceLang          string `json:"sourceLang"`          // "ja" | "en" | "ko" | "auto"
	TargetLang          string `json:"targetLang"`          // "zh" | "en"
	FilterLevel         string `json:"filterLevel"`         // "strict" | "normal" | "loose"
	LocalASREngine      string `json:"localAsrEngine"`      // "sensevoice" | "whisper_turbo"
	LocalLLMModel       string `json:"localLlmModel"`       // "sakura" | "sakura7b" | "qwen" | custom .gguf filename
	CloudAPIBase        string `json:"cloudApiBase"`        // OpenAI-compatible base URL
	CloudAPIKey         string `json:"cloudApiKey"`         // API key for cloud LLM
	CloudModel          string `json:"cloudModel"`          // e.g. "Qwen/Qwen2.5-7B-Instruct"
	CloudASRMode        string `json:"cloudAsrMode"`        // "whisper_api" | "audio_llm"
	CloudASREndpoint    string `json:"cloudAsrEndpoint"`    // e.g. "https://api.siliconflow.cn/v1/audio/transcriptions"
	CloudASRKey         string `json:"cloudAsrKey"`         // Optional separate key for ASR
	CloudASRModel       string `json:"cloudAsrModel"`       // e.g. "FunAudioLLM/SenseVoiceSmall"
	ShowOverlay         bool   `json:"showOverlay"`         // Show floating translucent subtitle bar
	Bilingual           bool   `json:"bilingual"`           // Show original text above translation
	OverlayFontSize     int    `json:"overlayFontSize"`     // 16..38 (default 22)
	OverlayOpacity      int    `json:"overlayOpacity"`      // 35..95 (default 78)
	OverlayClickThrough bool   `json:"overlayClickThrough"` // Mouse pass-through mode
	OverlayYPercent     int    `json:"overlayYPercent"`     // 10..95 (default 85)
}

type Config struct {
	AutoAccept     bool                `json:"autoAccept"`
	AcceptDelayMs  int                 `json:"acceptDelayMs"`
	AutoQueue      bool                `json:"autoQueue"`
	TargetMembers  int                 `json:"targetMembers"` // 0: 不限, 1: 单人, 2: 双排, 3: 三排, 4: 四排, 5: 五黑
	AutoPlayAgain  bool                `json:"autoPlayAgain"`
	AutoHonor      bool                `json:"autoHonor"`
	StartWithOS    bool                `json:"startWithOS"`
	MinimizeToTray bool                `json:"minimizeToTray"`
	AlwaysOnTop    bool                `json:"alwaysOnTop"`
	Theme          string              `json:"theme"` // "hextech" (黑金), "aurora" (冷炭极光), "arcane" (双城赛博)
	FontScale      string              `json:"fontScale"` // "auto", "compact", "standard", "large", "extra-large"
	Algorithm      AlgorithmConfig     `json:"algorithm"`
	DeathVideo     DeathVideoConfig    `json:"deathVideo"`
	AramBench      AramBenchConfig     `json:"aramBench"`
	TiltGuard      TiltGuardConfig     `json:"tiltGuard"`
	SoundPack      SoundPackConfig     `json:"soundPack"`
	Wellness       WellnessConfig      `json:"wellness"`
	FriendChat     FriendChatConfig    `json:"friendChat"`
	GamesHub       GamesHubConfig      `json:"gamesHub"`
	Screenshot     ScreenshotConfig    `json:"screenshot"`
	LiveTranslate  LiveTranslateConfig `json:"liveTranslate"`
}

var (
	DefaultAlgorithm = AlgorithmConfig{
		CustomWeightsEnabled: false,
		DamageWeight:         22,
		TankWeight:           14,
		HealWeight:           8,
		KdaWeight:            14,
		WinRateWeight:        16,
		StreakWeight:         12,
		GuardianWeight:       6,
		RankTierWeight:       4,
		HighlightWeight:      4,
		StrictTiltPenalty:    true,
	}

	DefaultDeathVideo = DeathVideoConfig{
		Enabled:            false,
		Source:             "local",
		LocalFolder:        "",
		Volume:             40,
		AutoCloseOnRespawn: true,
		ShowCountdown:      true,
		MinRespawnSeconds:  15,
	}

	DefaultAramBench = AramBenchConfig{
		Enabled:           false,
		AutoSwap:          true,
		PriorityMode:      "hybrid",
		FavoriteChampions: []int{},
		PriorityTiers: []AramBenchTier{
			{Name: "A", ChampionIDs: []int{}},
			{Name: "B", ChampionIDs: []int{}},
			{Name: "C", ChampionIDs: []int{}},
		},
	}

	DefaultTiltGuard = TiltGuardConfig{
		Enabled:              true,
		PauseAutoQueueOnTilt: false,
		LossStreakLimit:      3,
	}

	DefaultSoundPack = SoundPackConfig{
		Enabled:        false,
		Volume:         70,
		FirstBlood:     true,
		MultiKill:      true,
		ObjectiveSteal: true,
		DeathStreak:    true,
	}

	DefaultWellness = WellnessConfig{
		BreakReminderEnabled:   false,
		BreakIntervalMinutes:   60,
		BedtimeEnabled:         false,
		BedtimeHour:            0,
		BedtimeMinute:          30,
		MaxGamesTonight:        0,
		AutoShutdownAfterMatch: false,
	}

	DefaultFriendChat = FriendChatConfig{
		Enabled:      false,
		SoundEnabled: true,
		Volume:       75,
	}

	DefaultGamesHub = GamesHubConfig{
		EnabledModules:      []string{"lol", "pubg", "cs2", "ow2", "singleplayer"},
		AutoSwitchOnLaunch:  false,
		PubgApiKey:          "",
		PubgPlatform:        "steam",
		PubgConfigPath:      "",
		Cs2GsiEnabled:       true,
		Cs2GsiPort:          59822,
		Cs2DeathVideoBridge: false,
		Cs2CfgDir:           "",
	}

	DefaultScreenshot = ScreenshotConfig{
		Enabled:             true,
		Hotkey:              "Alt+A",
		HideWindowOnCapture: true,
	}

	DefaultLiveTranslate = LiveTranslateConfig{
		Mode:                "local",
		SourceLang:          "ja",
		TargetLang:          "zh",
		FilterLevel:         "strict",
		LocalASREngine:      "sensevoice",
		LocalLLMModel:       "sakura",
		CloudAPIBase:        "https://api.siliconflow.cn/v1",
		CloudAPIKey:         "",
		CloudModel:          "Qwen/Qwen2.5-7B-Instruct",
		CloudASRMode:        "whisper_api",
		CloudASREndpoint:    "https://api.siliconflow.cn/v1/audio/transcriptions",
		CloudASRKey:         "",
		CloudASRModel:       "FunAudioLLM/SenseVoiceSmall",
		ShowOverlay:         true,
		Bilingual:           false,
		OverlayFontSize:     22,
		OverlayOpacity:      78,
		OverlayClickThrough: false,
		OverlayYPercent:     85,
	}

	defaultConfig = Config{
		AutoAccept:     true,
		AcceptDelayMs:  800,
		AutoQueue:      true,
		TargetMembers:  1,
		AutoPlayAgain:  true,
		AutoHonor:      true,
		StartWithOS:    false,
		MinimizeToTray: true,
		AlwaysOnTop:    false,
		Theme:          "titanium",
		FontScale:      "auto",
		Algorithm:      DefaultAlgorithm,
		DeathVideo:     DefaultDeathVideo,
		AramBench:      DefaultAramBench,
		TiltGuard:      DefaultTiltGuard,
		SoundPack:      DefaultSoundPack,
		Wellness:       DefaultWellness,
		FriendChat:     DefaultFriendChat,
		GamesHub:       DefaultGamesHub,
		Screenshot:     DefaultScreenshot,
		LiveTranslate:  DefaultLiveTranslate,
	}
	cfgMu      sync.RWMutex
	saveMu     sync.Mutex
	currentCfg Config
	configPath string
)

func init() {
	currentCfg = defaultConfig
	exePath, err := os.Executable()
	if err == nil {
		configPath = filepath.Join(filepath.Dir(exePath), "config.json")
	} else {
		configPath = "config.json"
	}
	_ = Load()
}

func Default() Config {
	return defaultConfig
}

func Get() Config {
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	return currentCfg
}

func Normalize(cfg *Config) {
	if cfg == nil {
		return
	}
	if cfg.Algorithm.DamageWeight == 0 && cfg.Algorithm.WinRateWeight == 0 && cfg.Algorithm.TankWeight == 0 && cfg.Algorithm.KdaWeight == 0 {
		cfg.Algorithm = DefaultAlgorithm
	}
	if cfg.DeathVideo.Source == "" {
		cfg.DeathVideo = DefaultDeathVideo
	}
	if cfg.DeathVideo.MinRespawnSeconds <= 0 {
		cfg.DeathVideo.MinRespawnSeconds = DefaultDeathVideo.MinRespawnSeconds
	}
	if cfg.Theme == "" {
		cfg.Theme = "titanium"
	}
	if cfg.FontScale == "" {
		cfg.FontScale = "auto"
	}
	if cfg.AramBench.PriorityMode != "ordered" && cfg.AramBench.PriorityMode != "tiers" && cfg.AramBench.PriorityMode != "hybrid" {
		cfg.AramBench.PriorityMode = DefaultAramBench.PriorityMode
	}
	if cfg.AramBench.FavoriteChampions == nil {
		cfg.AramBench.FavoriteChampions = []int{}
	}
	if len(cfg.AramBench.PriorityTiers) == 0 {
		cfg.AramBench.PriorityTiers = []AramBenchTier{
			{Name: "A", ChampionIDs: []int{}},
			{Name: "B", ChampionIDs: []int{}},
			{Name: "C", ChampionIDs: []int{}},
		}
	} else {
		for i := range cfg.AramBench.PriorityTiers {
			if cfg.AramBench.PriorityTiers[i].ChampionIDs == nil {
				cfg.AramBench.PriorityTiers[i].ChampionIDs = []int{}
			}
		}
	}
	if cfg.TiltGuard.LossStreakLimit <= 0 {
		cfg.TiltGuard = DefaultTiltGuard
	}
	if cfg.SoundPack.Volume <= 0 && !cfg.SoundPack.Enabled && !cfg.SoundPack.FirstBlood && !cfg.SoundPack.MultiKill {
		cfg.SoundPack = DefaultSoundPack
	} else if cfg.SoundPack.Volume <= 0 {
		cfg.SoundPack.Volume = 70
	}
	if cfg.Wellness.BreakIntervalMinutes <= 0 {
		cfg.Wellness.BreakIntervalMinutes = DefaultWellness.BreakIntervalMinutes
	}
	if cfg.Wellness.BedtimeHour < 0 || cfg.Wellness.BedtimeHour > 23 {
		cfg.Wellness.BedtimeHour = 0
	}
	if cfg.Wellness.BedtimeMinute < 0 || cfg.Wellness.BedtimeMinute > 59 {
		cfg.Wellness.BedtimeMinute = 30
	}
	if cfg.FriendChat.Volume <= 0 {
		cfg.FriendChat = DefaultFriendChat
	} else if cfg.FriendChat.Volume > 100 {
		cfg.FriendChat.Volume = 100
	}
	if len(cfg.GamesHub.EnabledModules) == 0 {
		cfg.GamesHub.EnabledModules = append([]string{}, DefaultGamesHub.EnabledModules...)
	}
	if cfg.GamesHub.PubgPlatform == "" {
		cfg.GamesHub.PubgPlatform = DefaultGamesHub.PubgPlatform
	}
	if cfg.GamesHub.Cs2GsiPort <= 0 || cfg.GamesHub.Cs2GsiPort > 65535 {
		cfg.GamesHub.Cs2GsiPort = DefaultGamesHub.Cs2GsiPort
	}
	if cfg.Screenshot.Hotkey == "" {
		cfg.Screenshot = DefaultScreenshot
	}
	if cfg.LiveTranslate.Mode != "local" && cfg.LiveTranslate.Mode != "hybrid" && cfg.LiveTranslate.Mode != "cloud" {
		cfg.LiveTranslate.Mode = DefaultLiveTranslate.Mode
	}
	if cfg.LiveTranslate.SourceLang == "" {
		cfg.LiveTranslate.SourceLang = DefaultLiveTranslate.SourceLang
	}
	if cfg.LiveTranslate.TargetLang == "" {
		cfg.LiveTranslate.TargetLang = DefaultLiveTranslate.TargetLang
	}
	if cfg.LiveTranslate.FilterLevel != "strict" && cfg.LiveTranslate.FilterLevel != "normal" && cfg.LiveTranslate.FilterLevel != "loose" {
		cfg.LiveTranslate.FilterLevel = DefaultLiveTranslate.FilterLevel
	}
	if cfg.LiveTranslate.LocalASREngine != "sensevoice" && cfg.LiveTranslate.LocalASREngine != "whisper_turbo" {
		cfg.LiveTranslate.LocalASREngine = DefaultLiveTranslate.LocalASREngine
	}
	if cfg.LiveTranslate.LocalLLMModel == "" {
		cfg.LiveTranslate.LocalLLMModel = DefaultLiveTranslate.LocalLLMModel
	}
	if cfg.LiveTranslate.CloudAPIBase == "" {
		cfg.LiveTranslate.CloudAPIBase = DefaultLiveTranslate.CloudAPIBase
	}
	if cfg.LiveTranslate.CloudModel == "" {
		cfg.LiveTranslate.CloudModel = DefaultLiveTranslate.CloudModel
	}
	if cfg.LiveTranslate.CloudASRMode != "whisper_api" && cfg.LiveTranslate.CloudASRMode != "audio_llm" {
		cfg.LiveTranslate.CloudASRMode = DefaultLiveTranslate.CloudASRMode
	}
	if cfg.LiveTranslate.CloudASREndpoint == "" {
		cfg.LiveTranslate.CloudASREndpoint = DefaultLiveTranslate.CloudASREndpoint
	}
	if cfg.LiveTranslate.CloudASRModel == "" {
		cfg.LiveTranslate.CloudASRModel = DefaultLiveTranslate.CloudASRModel
	}
	if cfg.LiveTranslate.OverlayFontSize < 16 || cfg.LiveTranslate.OverlayFontSize > 38 {
		cfg.LiveTranslate.OverlayFontSize = DefaultLiveTranslate.OverlayFontSize
	}
	if cfg.LiveTranslate.OverlayOpacity < 35 || cfg.LiveTranslate.OverlayOpacity > 95 {
		cfg.LiveTranslate.OverlayOpacity = DefaultLiveTranslate.OverlayOpacity
	}
	if cfg.LiveTranslate.OverlayYPercent < 10 || cfg.LiveTranslate.OverlayYPercent > 95 {
		cfg.LiveTranslate.OverlayYPercent = DefaultLiveTranslate.OverlayYPercent
	}
}

func SetInMemory(newCfg Config) {
	Normalize(&newCfg)
	cfgMu.Lock()
	currentCfg = newCfg
	cfgMu.Unlock()
}

func Update(newCfg Config) error {
	Normalize(&newCfg)
	saveMu.Lock()
	defer saveMu.Unlock()

	cfgMu.Lock()
	currentCfg = newCfg
	cfgMu.Unlock()

	return saveLocked()
}

func Load() error {
	cfgMu.Lock()
	defer cfgMu.Unlock()

	data, err := os.ReadFile(configPath)
	if err != nil {
		currentCfg = defaultConfig
		return nil
	}

	loaded := defaultConfig
	if err := json.Unmarshal(data, &loaded); err != nil {
		return err
	}

	Normalize(&loaded)

	currentCfg = loaded
	return nil
}

func Save() error {
	saveMu.Lock()
	defer saveMu.Unlock()
	return saveLocked()
}

func saveLocked() error {
	cfgMu.RLock()
	data, err := json.MarshalIndent(currentCfg, "", "  ")
	cfgMu.RUnlock()
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}
