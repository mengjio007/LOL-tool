package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
	"lol/internal/analysis"
	"lol/internal/articles"
	"lol/internal/config"
	"lol/internal/db"
	"lol/internal/games"
	"lol/internal/hudtoast"
	"lol/internal/lcu"
	"lol/internal/livegame"
	"lol/internal/livetranslate"
	"lol/internal/screenshot"
	"lol/internal/novel"
	"lol/internal/service"
	"lol/internal/sysmon"
	"lol/internal/toolbox"
	"lol/internal/tray"
	"lol/internal/updater"
	"lol/internal/vbcable"
	"lol/internal/voiceplugin"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx         context.Context
	manager     *service.Manager
	gameWatcher       *games.Watcher
	cs2GSI            *games.CS2GSIServer
	screenshotHotkey  *screenshot.HotkeyManager
	voicePlugin       *voiceplugin.Manager
	liveTranslate     *livetranslate.Manager
	novelMgr          *novel.Manager
	trayIcon          *tray.Tray
	forceQuit         bool
	screenshotMu      sync.Mutex
	screenshotActive  bool
	preCaptureState   preCaptureWindowState
	douyinCmd           *exec.Cmd
	douyinMutex         sync.Mutex
	webVideoVisible     bool
	webVideoPort        int
	webVideoPlatformKey string
	webVideoHWND        uintptr
	webVideoPID         uint32
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	updater.CleanupOldFiles()
	if s, err := db.InitDB(); err == nil {
		// SQLite 主存储：优先从 %APPDATA%\lol-helper\app_data.db 读取配置；首次启动自动导入旧配置并持久化
		if val, err := s.GetSetting("app_config"); err == nil && val != "" {
			dbCfg := config.Default()
			if err := json.Unmarshal([]byte(val), &dbCfg); err == nil {
				config.SetInMemory(dbCfg)
			}
		} else {
			cur := config.Get()
			config.Normalize(&cur)
			config.SetInMemory(cur)
			if data, err := json.Marshal(cur); err == nil {
				_ = s.SaveSetting("app_config", string(data))
			}
		}
	} else {
		println("SQLite Init Error:", err.Error())
	}
	a.manager = service.NewManager(func(eventName string, data ...interface{}) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, eventName, data...)
		}
	})
	a.manager.Start()
	a.startGamesHub()
	a.startScreenshotService()
	a.voicePlugin = voiceplugin.NewManager(func(p voiceplugin.InstallProgress) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "voiceplugin:progress", p)
		}
	})
	_ = a.ensureLiveTranslate()
	a.trayIcon = tray.New("LOL 智能助手 "+updater.CurrentVersion, a.ShowMainWindow, a.QuitApp)
	a.trayIcon.Start()
}

// ShowMainWindow brings the hidden/minimized main window back to the foreground.
func (a *App) ShowMainWindow() {
	if a.ctx == nil {
		return
	}
	wailsRuntime.WindowShow(a.ctx)
	wailsRuntime.WindowUnminimise(a.ctx)
}

// QuitApp exits the application cleanly instead of minimizing to the system tray.
func (a *App) QuitApp() {
	a.forceQuit = true
	if a.trayIcon != nil {
		a.trayIcon.Stop()
	}
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

// beforeClose hides the window to the system tray when MinimizeToTray is enabled.
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if a.forceQuit {
		return false
	}
	if config.Get().MinimizeToTray {
		wailsRuntime.WindowHide(ctx)
		return true
	}
	return false
}

// shutdown is called when the app stops
func (a *App) shutdown(ctx context.Context) {
	if a.trayIcon != nil {
		a.trayIcon.Stop()
	}
	_ = a.DestroyWebVideoWindow()
	a.stopScreenshotService()
	a.stopGamesHub()
	if a.voicePlugin != nil {
		a.voicePlugin.Stop()
	}
	if a.liveTranslate != nil {
		a.liveTranslate.Stop()
	}
	if store := db.GetStore(); store != nil {
		_ = store.Close()
	}
	if a.manager != nil {
		a.manager.Stop()
	}
}

func (a *App) GetConfig() config.Config {
	return config.Get()
}

func (a *App) SaveConfig(cfg config.Config) error {
	config.SetInMemory(cfg)
	normalized := config.Get()
	if store := db.GetStore(); store != nil {
		if data, err := json.Marshal(normalized); err == nil {
			return store.SaveSetting("app_config", string(data))
		}
	}
	return config.Update(normalized)
}

func (a *App) GetAppVersion() string {
	return updater.CurrentVersion
}

func (a *App) GetStatus() service.ServiceStatus {
	if a.manager == nil {
		return service.ServiceStatus{Connected: false, Phase: "None"}
	}
	return a.manager.GetStatus()
}

func (a *App) GetLogs() []service.LogEntry {
	if a.manager == nil {
		return nil
	}
	return a.manager.GetLogs()
}

func (a *App) ClearLogs() {
	if a.manager != nil {
		a.manager.ClearLogs()
	}
}

func (a *App) MinimizeWindow() {
	if a.ctx != nil {
		wailsRuntime.WindowMinimise(a.ctx)
	}
}

func (a *App) ToggleMaximizeWindow() {
	if a.ctx != nil {
		wailsRuntime.WindowToggleMaximise(a.ctx)
	}
}

func (a *App) IsWindowMaximized() bool {
	if a.ctx != nil {
		return wailsRuntime.WindowIsMaximised(a.ctx)
	}
	return false
}

func (a *App) HideWindow() {
	if a.ctx != nil {
		wailsRuntime.WindowHide(a.ctx)
	}
}

func (a *App) ShowWindow() {
	if a.ctx != nil {
		wailsRuntime.WindowShow(a.ctx)
	}
}

func (a *App) SetAlwaysOnTop(onTop bool) {
	if a.ctx != nil {
		wailsRuntime.WindowSetAlwaysOnTop(a.ctx, onTop)
	}
}

func (a *App) StartMatchmaking() error {
	if a.manager == nil {
		return nil
	}
	return a.manager.TriggerMatchmaking()
}

func (a *App) StopMatchmaking() error {
	if a.manager == nil {
		return nil
	}
	return a.manager.CancelMatchmaking()
}

func (a *App) AcceptMatch() error {
	if a.manager == nil {
		return nil
	}
	return a.manager.TriggerAccept()
}

func (a *App) GetMatchAnalysis() (*analysis.MatchAnalysisResult, error) {
	if a.manager == nil {
		return nil, nil
	}
	return a.manager.GetMatchAnalysis()
}

func (a *App) SendChatMessage(msg string) error {
	if a.manager == nil {
		return nil
	}
	return a.manager.SendChatMessage(msg)
}

func (a *App) GenerateHorseReport() string {
	if a.manager == nil {
		return ""
	}
	return a.manager.GenerateHorseReport()
}

func (a *App) GenerateHorseReportWithMode(mode string) string {
	if a.manager == nil {
		return ""
	}
	return a.manager.GenerateHorseReportWithMode(mode)
}

func (a *App) GetPlayerNotes() ([]db.PlayerNote, error) {
	store := db.GetStore()
	if store == nil {
		return []db.PlayerNote{}, nil
	}
	return store.GetPlayerNotes()
}

func (a *App) UpsertPlayerNote(puuid, summonerName, tag, note string) error {
	store := db.GetStore()
	if store == nil {
		return fmt.Errorf("数据库未初始化")
	}
	return store.UpsertPlayerNote(puuid, summonerName, tag, note)
}

func (a *App) DeletePlayerNote(puuid string) error {
	store := db.GetStore()
	if store == nil {
		return fmt.Errorf("数据库未初始化")
	}
	return store.DeletePlayerNote(puuid)
}

func (a *App) GetTodayStats() (*analysis.TodayStats, error) {
	if a.manager == nil {
		return &analysis.TodayStats{Date: time.Now().Format("2006-01-02")}, nil
	}
	return a.manager.GetTodayStats()
}

func (a *App) GetChampionOptions() []analysis.ChampionOption {
	if a.manager == nil {
		return analysis.DefaultAramChampions
	}
	return a.manager.GetChampionOptions()
}

func (a *App) TriggerTestGameEvent(eventType string) {
	if a.ctx == nil {
		return
	}
	if eventType == "" {
		eventType = "penta_kill"
	}
	count := 1
	if eventType == "triple_kill" {
		count = 3
	} else if eventType == "quadra_kill" {
		count = 4
	} else if eventType == "penta_kill" {
		count = 5
	} else if eventType == "death_streak" {
		count = 3
	}
	wailsRuntime.EventsEmit(a.ctx, "live:game_event", livegame.GameEvent{
		Type:  eventType,
		Count: count,
		Actor: "TestPlayer",
	})
}

func (a *App) GetSystemHealth() sysmon.SystemHealth {
	return sysmon.CheckHealth()
}

func (a *App) CancelScheduledShutdown() error {
	return sysmon.CancelShutdown()
}

// GetAutoStart returns whether the elevated Windows logon scheduled task is enabled.
func (a *App) GetAutoStart() bool {
	return sysmon.IsAutoStartEnabled()
}

// SetAutoStart enables or disables auto-start via Windows Task Scheduler (schtasks /RL HIGHEST).
func (a *App) SetAutoStart(enabled bool) error {
	return sysmon.SetAutoStart(enabled)
}

func (a *App) GetFriends() ([]lcu.FriendInfo, error) {
	if a.manager == nil {
		return []lcu.FriendInfo{}, nil
	}
	return a.manager.GetFriends()
}

func (a *App) GetFriendMessages(friendPID string) ([]lcu.ChatMessage, error) {
	if a.manager == nil {
		return []lcu.ChatMessage{}, nil
	}
	return a.manager.GetFriendMessages(friendPID)
}

func (a *App) SendFriendMessage(friendPID, body string) (*lcu.ChatMessage, error) {
	if a.manager == nil {
		return nil, fmt.Errorf("服务未初始化")
	}
	return a.manager.SendFriendMessage(friendPID, body)
}

func (a *App) InviteFriendToLobby(summonerID int64) error {
	if a.manager == nil {
		return fmt.Errorf("服务未初始化")
	}
	return a.manager.InviteFriendToLobby(summonerID)
}

func (a *App) ListRemoteArticles(forceRefresh bool) ([]articles.ArticleMeta, error) {
	return articles.ListArticles(forceRefresh)
}

func (a *App) GetRemoteArticle(idOrNum string, forceRefresh bool) (*articles.ArticleDetail, error) {
	return articles.GetArticle(idOrNum, forceRefresh)
}

func (a *App) SearchPlayerAnalysis(query string) (*analysis.PlayerAnalysis, error) {
	if a.manager == nil {
		return nil, nil
	}
	return a.manager.SearchPlayerAnalysis(query)
}

func (a *App) GetMatchDetail(gameID int64) (*analysis.MatchDetail, error) {
	if a.manager == nil {
		return nil, nil
	}
	return a.manager.GetMatchDetail(gameID)
}

func (a *App) CloseApp() {
	if a.ctx != nil {
		wailsRuntime.Quit(a.ctx)
	}
}

func (a *App) CheckForUpdate() (*updater.UpdateInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return updater.CheckUpdate(ctx)
}

func (a *App) DownloadAndApplyUpdate(downloadUrl string) error {
	ctx := context.Background()
	return updater.DownloadAndApplyUpdate(ctx, downloadUrl, func(percent int, downloadedBytes int64, totalBytes int64) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "update:progress", map[string]interface{}{
				"percent":    percent,
				"downloaded": downloadedBytes,
				"total":      totalBytes,
			})
		}
	})
}

func (a *App) OpenBrowser(url string) {
	if a.ctx != nil {
		wailsRuntime.BrowserOpenURL(a.ctx, url)
	}
}

func (a *App) SelectDirectory() (string, error) {
	if a.ctx == nil {
		return "", nil
	}
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择本地自定义视频文件夹 (存放 .mp4 / .webm)",
	})
}

// SoundboardClip represents a locally imported audio clip stored in %APPDATA%\lol-helper\soundboard
type SoundboardClip struct {
	Name      string `json:"name"`
	FileName  string `json:"fileName"`
	SizeBytes int64  `json:"sizeBytes"`
}

func getSoundboardDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "lol-helper", "soundboard")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

func isAllowedAudioExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".mp3", ".wav", ".ogg", ".m4a", ".flac", ".aac", ".webm":
		return true
	default:
		return false
	}
}

func mimeForAudioExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".mp3":
		return "audio/mpeg"
	case ".wav":
		return "audio/wav"
	case ".ogg":
		return "audio/ogg"
	case ".m4a", ".aac":
		return "audio/mp4"
	case ".flac":
		return "audio/flac"
	case ".webm":
		return "audio/webm"
	default:
		return "application/octet-stream"
	}
}

func (a *App) ListSoundboardClips() ([]SoundboardClip, error) {
	dir, err := getSoundboardDir()
	if err != nil {
		return []SoundboardClip{}, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []SoundboardClip{}, err
	}
	clips := make([]SoundboardClip, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := filepath.Ext(e.Name())
		if !isAllowedAudioExt(ext) {
			continue
		}
		info, _ := e.Info()
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		clips = append(clips, SoundboardClip{
			Name:      strings.TrimSuffix(e.Name(), ext),
			FileName:  e.Name(),
			SizeBytes: sz,
		})
	}
	return clips, nil
}

func (a *App) ImportSoundboardClips() ([]SoundboardClip, error) {
	if a.ctx == nil {
		return a.ListSoundboardClips()
	}
	paths, err := wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要导入的整活语音切片 (.mp3 / .wav / .ogg / .m4a)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "音频切片 (*.mp3;*.wav;*.ogg;*.m4a;*.flac)", Pattern: "*.mp3;*.wav;*.ogg;*.m4a;*.flac;*.webm"},
		},
	})
	if err != nil || len(paths) == 0 {
		return a.ListSoundboardClips()
	}
	dir, err := getSoundboardDir()
	if err != nil {
		return nil, err
	}
	for _, srcPath := range paths {
		ext := filepath.Ext(srcPath)
		if !isAllowedAudioExt(ext) {
			continue
		}
		dstPath := filepath.Join(dir, filepath.Base(srcPath))
		in, err := os.Open(srcPath)
		if err != nil {
			continue
		}
		out, err := os.Create(dstPath)
		if err != nil {
			in.Close()
			continue
		}
		_, _ = io.Copy(out, io.LimitReader(in, 25*1024*1024)) // cap 25MB per clip
		out.Close()
		in.Close()
	}
	return a.ListSoundboardClips()
}

func (a *App) ReadSoundboardClipDataURL(fileName string) (string, error) {
	safeName := filepath.Base(strings.TrimSpace(fileName))
	if safeName == "" || safeName == "." || safeName == ".." {
		return "", fmt.Errorf("无效的音频文件名")
	}
	dir, err := getSoundboardDir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(dir, safeName))
	if err != nil {
		return "", err
	}
	mime := mimeForAudioExt(filepath.Ext(safeName))
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (a *App) DeleteSoundboardClip(fileName string) error {
	safeName := filepath.Base(strings.TrimSpace(fileName))
	if safeName == "" || safeName == "." || safeName == ".." {
		return fmt.Errorf("无效的音频文件名")
	}
	dir, err := getSoundboardDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(dir, safeName))
}

func (a *App) InstallVBCable() error {
	return vbcable.InstallBundledVBCable()
}

func (a *App) GetVBCableStatus() map[string]interface{} {
	id, name := vbcable.FindVBCableDeviceID()
	return map[string]interface{}{
		"installed":  id >= 0,
		"deviceId":   id,
		"deviceName": name,
	}
}

func (a *App) StartVBCablePCMBridge() (string, error) {
	return vbcable.StartPCMBridge()
}

func (a *App) GetVBCableStats() vbcable.BridgeStats {
	return vbcable.GetBridgeStats()
}

func (a *App) PlayVBCableTestTone() error {
	return vbcable.PlayTestTone()
}

func (a *App) GetRandomVideoURL(folder string) (string, error) {
	path, err := livegame.GetRandomVideoFromFolder(folder)
	if err != nil {
		return "", err
	}
	return livegame.GetMediaStreamURL(path), nil
}

func (a *App) SetMiniMode(enable bool) {
	if a.ctx == nil {
		return
	}
	if enable {
		wailsRuntime.WindowSetSize(a.ctx, 420, 56)
		wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
	} else {
		wailsRuntime.WindowSetSize(a.ctx, 620, 720)
		cfg := config.Get()
		wailsRuntime.WindowSetAlwaysOnTop(a.ctx, cfg.AlwaysOnTop)
	}
}

// TriggerTestDeath 供用户本地测试死亡弹窗效果
func (a *App) TriggerTestDeath(durationSec int) {
	if a.ctx != nil {
		if durationSec <= 0 {
			durationSec = 20
		}
		wailsRuntime.EventsEmit(a.ctx, "live:player_died", map[string]interface{}{
			"isDead":       true,
			"respawnTimer": float64(durationSec),
			"championName": "Aatrox",
			"summonerName": "测试玩家",
			"isTest":       true,
		})
	}
}

// TriggerTestRespawn 供用户本地测试复活关闭效果
func (a *App) TriggerTestRespawn() {
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "live:player_respawned", true)
	}
}

var (
	modUser32                   = syscall.NewLazyDLL("user32.dll")
	modKernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procEnumWindows             = modUser32.NewProc("EnumWindows")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procSetWindowPos            = modUser32.NewProc("SetWindowPos")
	procIsWindowVisible         = modUser32.NewProc("IsWindowVisible")
	procGetWindowTextLengthW    = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW          = modUser32.NewProc("GetWindowTextW")
	procPostMessageW            = modUser32.NewProc("PostMessageW")
	procGetSystemMetrics        = modUser32.NewProc("GetSystemMetrics")
	procBringWindowToTop        = modUser32.NewProc("BringWindowToTop")
	procSetForegroundWindow     = modUser32.NewProc("SetForegroundWindow")
	procGetForegroundWindow     = modUser32.NewProc("GetForegroundWindow")
	procAttachThreadInput       = modUser32.NewProc("AttachThreadInput")
	procGetClassNameW           = modUser32.NewProc("GetClassNameW")
	procGetCurrentThreadId      = modKernel32.NewProc("GetCurrentThreadId")
)

const (
	hwndTopmost   = ^uintptr(0) // -1: HWND_TOPMOST (全局最上层置顶)
	swpNoMove     = 0x0002
	swpNoSize     = 0x0001
	swpShowWindow = 0x0040
	swpNoActivate = 0x0010
	wmClose       = 0x0010      // WM_CLOSE 消息
)

var (
	centeredWindows = make(map[uintptr]bool)
	centeredMu      sync.Mutex
)

func getScreenResolution() (int, int) {
	w, _, _ := procGetSystemMetrics.Call(0) // SM_CXSCREEN (主屏幕宽度)
	h, _, _ := procGetSystemMetrics.Call(1) // SM_CYSCREEN (主屏幕高度)
	if w == 0 || h == 0 {
		return 1920, 1080
	}
	return int(w), int(h)
}

// getProcessTreePIDs 使用 Win32 Toolhelp 快照枚举 rootPID 及其所有派生的子进程 PID
func getProcessTreePIDs(rootPID uint32) []uint32 {
	if rootPID == 0 {
		return nil
	}
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return []uint32{rootPID}
	}
	defer syscall.CloseHandle(snapshot)

	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	parentMap := make(map[uint32][]uint32)
	if err := syscall.Process32First(snapshot, &entry); err == nil {
		for {
			parentMap[entry.ParentProcessID] = append(parentMap[entry.ParentProcessID], entry.ProcessID)
			if err := syscall.Process32Next(snapshot, &entry); err != nil {
				break
			}
		}
	}

	pids := []uint32{rootPID}
	queue := []uint32{rootPID}
	visited := map[uint32]bool{rootPID: true}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, child := range parentMap[curr] {
			if !visited[child] {
				visited[child] = true
				pids = append(pids, child)
				queue = append(queue, child)
			}
		}
	}
	return pids
}

// killProcessTreePIDs 使用纯 Win32 API 静默结束进程，绝不调用 taskkill 或 powershell，0ms 响应且绝无控制台黑框弹出
func killProcessTreePIDs(pids []uint32) {
	const PROCESS_TERMINATE = 0x0001
	for _, pid := range pids {
		if pid <= 4 { // 保护系统关键进程
			continue
		}
		h, err := syscall.OpenProcess(PROCESS_TERMINATE, false, pid)
		if err == nil && h != 0 {
			_ = syscall.TerminateProcess(h, 0)
			_ = syscall.CloseHandle(h)
		}
	}
}

// forceForegroundWindow 强制突破 Windows 焦点限制，将指定窗口无视前台独占置于最顶层
func forceForegroundWindow(hwnd uintptr) {
	fgHwnd, _, _ := procGetForegroundWindow.Call()
	if fgHwnd != 0 && fgHwnd != hwnd {
		var fgPid uint32
		fgThreadId, _, _ := procGetWindowThreadProcessId.Call(fgHwnd, uintptr(unsafe.Pointer(&fgPid)))
		curThreadId, _, _ := procGetCurrentThreadId.Call()
		if fgThreadId != 0 && curThreadId != 0 && fgThreadId != curThreadId {
			procAttachThreadInput.Call(curThreadId, fgThreadId, 1)
			procBringWindowToTop.Call(hwnd)
			procSetForegroundWindow.Call(hwnd)
			procAttachThreadInput.Call(curThreadId, fgThreadId, 0)
		} else {
			procBringWindowToTop.Call(hwnd)
			procSetForegroundWindow.Call(hwnd)
		}
	} else {
		procBringWindowToTop.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)
	}
}

// pinProcessWindowsTopmost 寻找属于该目标进程或其子进程的可见窗口并强行居中且置顶 (浮现在英雄联盟等所有窗口最上层)
func pinProcessWindowsTopmost(targetPID int, targetX, targetY, targetWidth, targetHeight int) {
	if targetPID <= 0 {
		return
	}
	targetPIDs := getProcessTreePIDs(uint32(targetPID))
	if len(targetPIDs) == 0 {
		return
	}
	pidSet := make(map[uint32]bool)
	for _, p := range targetPIDs {
		pidSet[p] = true
	}

	cb := syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))

		// 严格限定只处理属于 targetPID 自身进程树的窗口，严禁全局搜索标题，防止误干扰用户个人的浏览器
		if !pidSet[pid] {
			return 1
		}

		isVisible, _, _ := procIsWindowVisible.Call(hwnd)
		if isVisible != 0 {
			var clsBuf [256]uint16
			procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&clsBuf[0])), 256)
			cls := syscall.UTF16ToString(clsBuf[:])

			// 过滤 Edge 附属辅助窗口，精准锁定主网页窗口或有效独立窗口
			if cls == "UAC_InputIndicatorOverlayWnd" || cls == "UAC Input Indicator" || cls == "Touch Tooltip Window" {
				return 1
			}

			centeredMu.Lock()
			alreadyCentered := centeredWindows[hwnd]
			if !alreadyCentered {
				centeredWindows[hwnd] = true
			}
			centeredMu.Unlock()

			if !alreadyCentered && targetWidth > 0 && targetHeight > 0 {
				// 首次捕获该窗口：突破 Windows 焦点限制强制提升前台，定位到屏幕正中央并强行 HWND_TOPMOST 置顶
				forceForegroundWindow(hwnd)
				procSetWindowPos.Call(
					hwnd,
					hwndTopmost,
					uintptr(targetX),
					uintptr(targetY),
					uintptr(targetWidth),
					uintptr(targetHeight),
					swpShowWindow,
				)
			} else {
				// 后续维持置顶：BringWindowToTop 并在 Topmost Z-order 中维护，swpNoActivate 避免夺走玩家游戏键鼠焦点
				procBringWindowToTop.Call(hwnd)
				procSetWindowPos.Call(
					hwnd,
					hwndTopmost,
					0, 0, 0, 0,
					swpNoMove|swpNoSize|swpShowWindow|swpNoActivate,
				)
			}
		}
		return 1 // 继续遍历
	})
	procEnumWindows.Call(cb, 0)
}

// GetVideoPlatforms 从 SQLite 查询所有预置及自定义视频平台配置
func (a *App) GetVideoPlatforms() ([]db.VideoPlatform, error) {
	store := db.GetStore()
	if store == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	return store.GetPlatforms()
}

// SetActiveVideoPlatform 设置当前死亡播放的激活视频源
func (a *App) SetActiveVideoPlatform(key string) error {
	store := db.GetStore()
	if store == nil {
		return fmt.Errorf("database not initialized")
	}
	return store.SetActivePlatform(key)
}

// UpdateVideoPlatformConfig 更新自定义视频平台的名称、URL、窗口大小
func (a *App) UpdateVideoPlatformConfig(key, name, url string, width, height int) error {
	store := db.GetStore()
	if store == nil {
		return fmt.Errorf("database not initialized")
	}
	return store.UpdatePlatformConfig(key, name, url, width, height)
}

// GetVideoHistory 查询播放历史日志
func (a *App) GetVideoHistory() ([]db.VideoHistory, error) {
	store := db.GetStore()
	if store == nil {
		return nil, fmt.Errorf("database not initialized")
	}
	return store.GetHistory(20)
}

// OpenWebVideoWindow 使用日常 Chrome（未安装则自动回退到日常 Edge）直接打开 --app 独立小窗
// 直接复用日常浏览器登录态，通过窗口差集精准锁定新小窗 HWND，绝不干扰日常其他网页
func (a *App) OpenWebVideoWindow(platformKey string) error {
	a.douyinMutex.Lock()
	defer a.douyinMutex.Unlock()

	store := db.GetStore()
	var platform *db.VideoPlatform
	var err error
	if store != nil {
		if platformKey != "" {
			platform, err = store.GetPlatformByKey(platformKey)
		} else {
			platform, err = store.GetActivePlatform()
		}
	}
	if err != nil || platform == nil {
		platform = &db.VideoPlatform{
			Key:          "douyin",
			Name:         "抖音推荐流",
			URL:          "https://www.douyin.com/?recommend=1",
			WindowWidth:  1080,
			WindowHeight: 820,
			ProfileDir:   "douyin_profile",
		}
	}

	// 计算屏幕居中坐标
	scrWidth, scrHeight := getScreenResolution()
	posX := (scrWidth - platform.WindowWidth) / 2
	posY := (scrHeight - platform.WindowHeight) / 2
	if posX < 0 {
		posX = 0
	}
	if posY < 0 {
		posY = 0
	}

	// 若当前小窗已打开且平台一致，直接将其拉回前台置顶即可
	if isWindowValid(a.webVideoHWND) && a.webVideoPlatformKey == platform.Key {
		pinSingleWindowTopmost(a.webVideoHWND, posX, posY, platform.WindowWidth, platform.WindowHeight, true)
		return nil
	}
	// 若切了平台，先关掉旧小窗（只发 WM_CLOSE 给旧小窗，不动日常浏览器）
	if isWindowValid(a.webVideoHWND) {
		procPostMessageW.Call(a.webVideoHWND, wmClose, 0, 0)
		a.webVideoHWND = 0
	}

	// 优先使用日常 Google Chrome，未安装时自动回退到日常 Microsoft Edge
	localAppData := os.Getenv("LOCALAPPDATA")
	browserCandidates := []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		filepath.Join(localAppData, `Google\Chrome\Application\chrome.exe`),
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}
	browserPath := browserCandidates[len(browserCandidates)-1]
	for _, cand := range browserCandidates {
		if cand != "" {
			if _, err := os.Stat(cand); err == nil {
				browserPath = cand
				break
			}
		}
	}

	// 启动前先快照桌面现有的 Chrome/Edge 主窗，用于精准识别新弹出的小窗 HWND
	beforeWins := snapshotChromiumTopWindows()

	// 不传 --user-data-dir，直接复用日常 Chrome/Edge 的默认配置登录态与进程，省内存且免扫码
	cmd := exec.Command(browserPath,
		"--profile-directory=Default",
		fmt.Sprintf("--app=%s", platform.URL),
		fmt.Sprintf("--window-size=%d,%d", platform.WindowWidth, platform.WindowHeight),
		fmt.Sprintf("--window-position=%d,%d", posX, posY),
		"--no-first-run",
		"--no-default-browser-check",
	)
	if err := cmd.Start(); err != nil {
		return err
	}

	a.douyinCmd = cmd
	a.webVideoVisible = true
	a.webVideoPlatformKey = platform.Key
	a.webVideoHWND = 0
	a.webVideoPID = uint32(cmd.Process.Pid)
	sessionID := a.webVideoPID

	if store != nil {
		_ = store.RecordHistory(platform.Key, "launch", "Champion", 0)
	}

	// 异步通过差集捕获新弹出的 --app 小窗，并仅对该单个窗口维持居中置顶
	go func(before map[uintptr]bool, sid uint32, pKey string, x, y, w, h int) {
		var hwnd uintptr
		deadline := time.Now().Add(6 * time.Second)
		for time.Now().Before(deadline) {
			a.douyinMutex.Lock()
			stillSame := (a.webVideoPID == sid)
			a.douyinMutex.Unlock()
			if !stillSame {
				return
			}
			if found := findNewChromiumWindow(before); found != 0 {
				hwnd = found
				a.douyinMutex.Lock()
				if a.webVideoPID == sid {
					a.webVideoHWND = hwnd
				}
				a.douyinMutex.Unlock()
				pinSingleWindowTopmost(hwnd, x, y, w, h, true)
				// 若是抖音平台：等待首屏导航栏渲染后，后台自动模拟点击左侧「推荐」（不移动真实鼠标）
				if pKey == "douyin" {
					go func(hWin uintptr, sID uint32) {
						time.Sleep(2200 * time.Millisecond)
						a.douyinMutex.Lock()
						ok := (a.webVideoPID == sID && a.webVideoHWND == hWin && a.webVideoVisible)
						a.douyinMutex.Unlock()
						if ok {
							clickDouyinRecommendTab(hWin, w)
						}
					}(hwnd, sid)
				}
				break
			}
			time.Sleep(120 * time.Millisecond)
		}
		if hwnd == 0 {
			return
		}

		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			a.douyinMutex.Lock()
			stillSame := (a.webVideoPID == sid && a.webVideoHWND == hwnd && a.webVideoVisible)
			a.douyinMutex.Unlock()
			if !stillSame || !isWindowValid(hwnd) {
				if !isWindowValid(hwnd) {
					a.douyinMutex.Lock()
					if a.webVideoHWND == hwnd {
						a.webVideoHWND = 0
						a.webVideoVisible = false
						a.webVideoPlatformKey = ""
					}
					a.douyinMutex.Unlock()
				}
				break
			}
			pinSingleWindowTopmost(hwnd, x, y, w, h, false)
		}
	}(beforeWins, sessionID, platform.Key, posX, posY, platform.WindowWidth, platform.WindowHeight)

	return nil
}

// OpenDouyinWindow 兼容旧前端调用
func (a *App) OpenDouyinWindow() error {
	return a.OpenWebVideoWindow("douyin")
}

// CloseWebVideoWindow 仅向本助手打开的单个视频小窗发送 WM_CLOSE，绝不影响用户日常 Chrome/Edge 其他窗口
func (a *App) CloseWebVideoWindow() error {
	a.douyinMutex.Lock()
	defer a.douyinMutex.Unlock()

	hwnd := a.webVideoHWND
	a.webVideoHWND = 0
	a.webVideoVisible = false
	a.webVideoPID = 0
	a.webVideoPlatformKey = ""
	a.douyinCmd = nil

	if isWindowValid(hwnd) {
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	return nil
}

// DestroyWebVideoWindow 应用退出时只关闭本助手打开的视频小窗，绝不杀用户日常浏览器进程
func (a *App) DestroyWebVideoWindow() error {
	return a.CloseWebVideoWindow()
}

// CloseDouyinWindow 兼容旧前端调用
func (a *App) CloseDouyinWindow() error {
	return a.CloseWebVideoWindow()
}

// --- Dev & Utility Toolbox (v2.2.0) ---

func (a *App) ToolboxComputeHashes(input, hmacKey string) toolbox.HashResult {
	return toolbox.ComputeHashes(input, hmacKey)
}

func (a *App) ToolboxAESEncrypt(plaintext, passphrase string) (string, error) {
	return toolbox.AESEncrypt(plaintext, passphrase)
}

func (a *App) ToolboxAESDecrypt(ciphertextB64, passphrase string) (string, error) {
	return toolbox.AESDecrypt(ciphertextB64, passphrase)
}

func (a *App) ToolboxQueryIPLocation(query, ip138Token string) (*toolbox.IPLocationResult, error) {
	return toolbox.QueryIPLocation(query, ip138Token)
}

func (a *App) QueryOW2CNPlayer(battleTag, apiBase, token string) (*games.OW2PlayerSummary, error) {
	return games.QueryOW2CNPlayer(battleTag, apiBase, token)
}

// OpenOW2CNStatsWindow 以独立持久化 Cookie 小窗打开守望先锋国服战绩工具（网易大神 / 网易DD / 国服官网）
func (a *App) OpenOW2CNStatsWindow(site string) error {
	targetURL := "https://ds.163.com/feed/ow/"
	switch strings.ToLower(strings.TrimSpace(site)) {
	case "blizzard", "ow":
		targetURL = "https://ow.blizzard.cn/"
	case "dd":
		targetURL = "https://dd.163.com/"
	}

	localAppData := os.Getenv("LOCALAPPDATA")
	browserCandidates := []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		filepath.Join(localAppData, `Google\Chrome\Application\chrome.exe`),
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	}
	browserExe := ""
	for _, cand := range browserCandidates {
		if cand != "" {
			if _, err := os.Stat(cand); err == nil {
				browserExe = cand
				break
			}
		}
	}
	if browserExe == "" {
		if a.ctx != nil {
			wailsRuntime.BrowserOpenURL(a.ctx, targetURL)
			return nil
		}
		return fmt.Errorf("未检测到 Edge/Chrome 浏览器")
	}

	baseDir, err := os.UserConfigDir()
	if err != nil {
		baseDir = os.TempDir()
	}
	profileDir := filepath.Join(baseDir, "lol-helper", "ow2_cn_profile")
	_ = os.MkdirAll(profileDir, 0755)

	cmd := exec.Command(
		browserExe,
		fmt.Sprintf("--app=%s", targetURL),
		fmt.Sprintf("--user-data-dir=%s", profileDir),
		"--window-size=1180,820",
		"--no-first-run",
		"--no-default-browser-check",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}

// --- Optional AI Voice Plugin (Papagei-style Zero-Shot Seed-VC) ---

// PreviewAramHUDToast previews the compact click-through HUD pill centered above the LOL client window.
func (a *App) PreviewAramHUDToast() {
	hudtoast.ShowOverLOL("秒抢成功", "已为你换到【卡莎】", hudtoast.KindSuccess, 2600*time.Millisecond)
}

func (a *App) ensureVoicePlugin() *voiceplugin.Manager {
	if a.voicePlugin == nil {
		a.voicePlugin = voiceplugin.NewManager(func(p voiceplugin.InstallProgress) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "voiceplugin:progress", p)
			}
		})
	}
	return a.voicePlugin
}

func (a *App) GetVoicePluginStatus() voiceplugin.PluginStatus {
	return a.ensureVoicePlugin().GetStatus()
}

func (a *App) InstallVoicePlugin(zipSourceURL string, installSeedVC bool) error {
	return a.ensureVoicePlugin().InstallPlugin(zipSourceURL, installSeedVC)
}

func (a *App) StartVoicePlugin() error {
	return a.ensureVoicePlugin().Start()
}

func (a *App) StopVoicePlugin() {
	a.ensureVoicePlugin().Stop()
}

func (a *App) UninstallVoicePlugin() error {
	return a.ensureVoicePlugin().Uninstall()
}

func (a *App) ImportVoiceRefClips() ([]voiceplugin.RefVoiceClip, error) {
	mgr := a.ensureVoicePlugin()
	if a.ctx == nil {
		return mgr.ListRefVoices()
	}
	paths, err := wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "导入 3~10 秒参考音色音频 (.wav / .mp3 / .flac)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "参考音频 (*.wav;*.mp3;*.flac;*.ogg;*.m4a)", Pattern: "*.wav;*.mp3;*.flac;*.ogg;*.m4a"},
		},
	})
	if err != nil || len(paths) == 0 {
		return mgr.ListRefVoices()
	}
	for _, p := range paths {
		_ = mgr.ImportRefVoiceFile(p)
	}
	return mgr.ListRefVoices()
}

func (a *App) DeleteVoiceRefClip(fileName string) ([]voiceplugin.RefVoiceClip, error) {
	mgr := a.ensureVoicePlugin()
	if err := mgr.DeleteRefVoice(fileName); err != nil {
		return nil, err
	}
	return mgr.ListRefVoices()
}

func (a *App) OpenVoicePluginDir() error {
	dir, err := voiceplugin.PluginDir()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(dir, 0755)
	return exec.Command("explorer.exe", dir).Start()
}

func (a *App) ListVoiceModels(manifestURL string) ([]voiceplugin.VoiceModelInfo, error) {
	return a.ensureVoicePlugin().ListVoiceModels(manifestURL)
}

func (a *App) DownloadVoiceModel(modelID, downloadURL, fileName string) error {
	return a.ensureVoicePlugin().DownloadVoiceModel(modelID, downloadURL, fileName, func(p voiceplugin.ModelDownloadProgress) {
		if a.ctx != nil {
			wailsRuntime.EventsEmit(a.ctx, "voiceplugin:model_progress", p)
		}
	})
}

func (a *App) ImportLocalVoiceModels(manifestURL string) ([]voiceplugin.VoiceModelInfo, error) {
	mgr := a.ensureVoicePlugin()
	if a.ctx == nil {
		return mgr.ListVoiceModels(manifestURL)
	}
	paths, err := wailsRuntime.OpenMultipleFilesDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "导入本地 RVC 音色模型 (.pth / .index)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "RVC 音色模型 (*.pth;*.index)", Pattern: "*.pth;*.index"},
		},
	})
	if err != nil || len(paths) == 0 {
		return mgr.ListVoiceModels(manifestURL)
	}
	for _, p := range paths {
		_ = mgr.ImportLocalModelFile(p)
	}
	return mgr.ListVoiceModels(manifestURL)
}

func (a *App) DeleteVoiceModel(fileName, manifestURL string) ([]voiceplugin.VoiceModelInfo, error) {
	mgr := a.ensureVoicePlugin()
	if err := mgr.DeleteVoiceModel(fileName); err != nil {
		return nil, err
	}
	return mgr.ListVoiceModels(manifestURL)
}


