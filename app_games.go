package main

import (
	"fmt"
	"os/exec"
	"syscall"

	"lol/internal/config"
	"lol/internal/db"
	"lol/internal/games"
	"lol/internal/livegame"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) startGamesHub() {
	cfg := config.Get()

	// 1. 跨游戏进程监听器
	a.gameWatcher = games.NewWatcher(func(list []games.RunningGameInfo, newlyLaunched *games.RunningGameInfo) {
		if a.ctx == nil {
			return
		}
		wailsRuntime.EventsEmit(a.ctx, "games:running_change", list)
		if newlyLaunched != nil {
			wailsRuntime.EventsEmit(a.ctx, "games:launched", newlyLaunched)
		}
	})
	a.syncWatcherCustomTargets()
	a.gameWatcher.Start()

	// 2. CS2 GSI 本地 HTTP 服务
	a.cs2GSI = games.NewCS2GSIServer(
		cfg.GamesHub.Cs2GsiPort,
		cfg.GamesHub.Cs2DeathVideoBridge,
		func(state games.CS2LiveState) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "cs2:gsi_update", state)
			}
		},
		func(playerName string) {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "live:player_died", livegame.DeathInfo{
					IsDead:       true,
					RespawnTimer: 45,
					ChampionName: "CS2 · " + playerName,
				})
			}
		},
		func() {
			if a.ctx != nil {
				wailsRuntime.EventsEmit(a.ctx, "live:player_respawned")
			}
		},
	)
	if cfg.GamesHub.Cs2GsiEnabled {
		_ = a.cs2GSI.Start()
	}
}

func (a *App) stopGamesHub() {
	if a.gameWatcher != nil {
		a.gameWatcher.Stop()
	}
	if a.cs2GSI != nil {
		a.cs2GSI.Stop()
	}
}

func (a *App) syncWatcherCustomTargets() {
	if a.gameWatcher == nil {
		return
	}
	store := db.GetStore()
	if store == nil {
		return
	}
	list, err := store.GetSingleplayerGames()
	if err != nil {
		return
	}
	targets := make([]games.CustomProcessTarget, 0, len(list))
	for _, g := range list {
		if g.ExeName != "" {
			targets = append(targets, games.CustomProcessTarget{
				GameID:      g.ID,
				DisplayName: g.Name,
				ExeName:     g.ExeName,
			})
		}
	}
	a.gameWatcher.SetCustomTargets(targets)
}

// --- 跨游戏进程监听 & 目录选择辅助 ---

func (a *App) GetRunningGames() []games.RunningGameInfo {
	if a.gameWatcher == nil {
		return []games.RunningGameInfo{}
	}
	return a.gameWatcher.GetRunningGames()
}

func (a *App) SelectGameDirectory(title string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("app context not ready")
	}
	if title == "" {
		title = "选择目录"
	}
	return wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: title,
	})
}

func (a *App) OpenDirectoryInExplorer(dirPath string) error {
	if dirPath == "" {
		return fmt.Errorf("路径为空")
	}
	cmd := exec.Command("explorer.exe", dirPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}

// --- 单机游戏 & Mod / 存档空间 ---

func (a *App) GetSingleplayerGames() ([]db.SingleplayerGame, error) {
	store := db.GetStore()
	if store == nil {
		return []db.SingleplayerGame{}, nil
	}
	return store.GetSingleplayerGames()
}

func (a *App) SaveSingleplayerGame(g db.SingleplayerGame) (db.SingleplayerGame, error) {
	store := db.GetStore()
	if store == nil {
		return g, fmt.Errorf("database not ready")
	}
	res, err := store.SaveSingleplayerGame(g)
	if err == nil {
		a.syncWatcherCustomTargets()
	}
	return res, err
}

func (a *App) DeleteSingleplayerGame(id int64) error {
	store := db.GetStore()
	if store == nil {
		return fmt.Errorf("database not ready")
	}
	err := store.DeleteSingleplayerGame(id)
	if err == nil {
		a.syncWatcherCustomTargets()
	}
	return err
}

func (a *App) GetGameMods(gameID int64) ([]db.GameMod, error) {
	store := db.GetStore()
	if store == nil {
		return []db.GameMod{}, nil
	}
	return store.GetGameMods(gameID)
}

func (a *App) SaveGameMod(m db.GameMod) (db.GameMod, error) {
	store := db.GetStore()
	if store == nil {
		return m, fmt.Errorf("database not ready")
	}
	return store.SaveGameMod(m)
}

func (a *App) ToggleGameMod(modID int64, enable bool) (*db.GameMod, error) {
	return games.ToggleGameMod(db.GetStore(), modID, enable)
}

func (a *App) DeleteGameMod(modID int64) error {
	store := db.GetStore()
	if store == nil {
		return fmt.Errorf("database not ready")
	}
	return store.DeleteGameMod(modID)
}

func (a *App) ScanGameModsFromDir(gameID int64) (int, error) {
	return games.ScanModsFromDir(db.GetStore(), gameID)
}

func (a *App) GetGameSaves(gameID int64) ([]db.GameSaveSnapshot, error) {
	store := db.GetStore()
	if store == nil {
		return []db.GameSaveSnapshot{}, nil
	}
	return store.GetGameSaves(gameID)
}

func (a *App) CreateGameSaveSnapshot(gameID int64, name, note string) (*db.GameSaveSnapshot, error) {
	return games.CreateSaveSnapshot(db.GetStore(), gameID, name, note)
}

func (a *App) RestoreGameSaveSnapshot(saveID int64) error {
	return games.RestoreSaveSnapshot(db.GetStore(), saveID)
}

func (a *App) DeleteGameSaveSnapshot(saveID int64) error {
	return games.DeleteSaveSnapshotWithFile(db.GetStore(), saveID)
}

// --- PUBG 模块 ---

func (a *App) QueryPubgPlayer(apiKey, platform, playerName string) (*games.PubgPlayerSummary, error) {
	return games.QueryPubgPlayer(apiKey, platform, playerName)
}

func (a *App) DetectPubgConfigPath() string {
	return games.DetectPubgConfigPath(config.Get().GamesHub.PubgConfigPath)
}

func (a *App) GetPubgProfiles() ([]db.PubgConfigProfile, error) {
	store := db.GetStore()
	if store == nil {
		return []db.PubgConfigProfile{}, nil
	}
	return store.GetPubgProfiles()
}

func (a *App) BackupPubgConfig(customPath, name, note string) (*db.PubgConfigProfile, error) {
	return games.BackupPubgConfig(db.GetStore(), customPath, name, note)
}

func (a *App) RestorePubgConfig(profileID int64, customPath string) error {
	return games.RestorePubgConfig(db.GetStore(), profileID, customPath)
}

func (a *App) DeletePubgProfile(profileID int64) error {
	return games.DeletePubgProfileWithFile(db.GetStore(), profileID)
}

// --- CS2 模块 ---

func (a *App) GetCS2LiveState() games.CS2LiveState {
	if a.cs2GSI == nil {
		return games.CS2LiveState{}
	}
	return a.cs2GSI.GetState()
}

func (a *App) SetCS2DeathVideoBridge(enabled bool) {
	if a.cs2GSI != nil {
		a.cs2GSI.SetDeathBridge(enabled)
	}
}

func (a *App) DetectCS2CfgDir() string {
	return games.DetectCS2CfgDir(config.Get().GamesHub.Cs2CfgDir)
}

func (a *App) InstallCS2GSIConfig(cfgDir string, port int) (string, error) {
	return games.InstallCS2GSIConfig(cfgDir, port)
}

func (a *App) GetCS2Crosshairs() ([]db.CS2Crosshair, error) {
	store := db.GetStore()
	if store == nil {
		return []db.CS2Crosshair{}, nil
	}
	return store.GetCS2Crosshairs()
}

func (a *App) SaveCS2Crosshair(c db.CS2Crosshair) (db.CS2Crosshair, error) {
	store := db.GetStore()
	if store == nil {
		return c, fmt.Errorf("database not ready")
	}
	return store.SaveCS2Crosshair(c)
}

func (a *App) DeleteCS2Crosshair(id int64) error {
	store := db.GetStore()
	if store == nil {
		return fmt.Errorf("database not ready")
	}
	return store.DeleteCS2Crosshair(id)
}

// --- Overwatch 2 模块 ---

func (a *App) QueryOW2Player(battleTag string) (*games.OW2PlayerSummary, error) {
	return games.QueryOW2Player(battleTag)
}
