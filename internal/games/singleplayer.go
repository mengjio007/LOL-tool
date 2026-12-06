package games

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lol/internal/db"
)

const disabledSuffix = ".disabled"

// ScanModsFromDir 扫描单机游戏的 Mod 目录，把尚未登记的文件/目录自动导入 Mod 账本
func ScanModsFromDir(store *db.Store, gameID int64) (int, error) {
	if store == nil {
		return 0, fmt.Errorf("database store not initialized")
	}
	game, err := store.GetSingleplayerGame(gameID)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(game.ModDir) == "" {
		return 0, fmt.Errorf("请先为该游戏设置 Mod 目录路径")
	}
	entries, err := os.ReadDir(game.ModDir)
	if err != nil {
		return 0, fmt.Errorf("无法读取 Mod 目录: %w", err)
	}

	existing, err := store.GetGameMods(gameID)
	if err != nil {
		return 0, err
	}
	knownPaths := make(map[string]bool, len(existing))
	for _, m := range existing {
		if m.FilePath != "" {
			knownPaths[strings.ToLower(m.FilePath)] = true
			// 同时把去掉 .disabled 后的路径也视为已登记
			clean := strings.TrimSuffix(strings.ToLower(m.FilePath), disabledSuffix)
			knownPaths[clean] = true
			knownPaths[clean+disabledSuffix] = true
		}
	}

	added := 0
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		fullPath := filepath.Join(game.ModDir, name)
		if knownPaths[strings.ToLower(fullPath)] {
			continue
		}

		enabled := true
		displayName := name
		if strings.HasSuffix(strings.ToLower(name), disabledSuffix) {
			enabled = false
			displayName = name[:len(name)-len(disabledSuffix)]
		}
		// 去掉常见扩展名让显示名更清爽
		ext := filepath.Ext(displayName)
		if ext != "" && len(displayName) > len(ext) {
			displayName = strings.TrimSuffix(displayName, ext)
		}

		_, err := store.SaveGameMod(db.GameMod{
			GameID:   gameID,
			Name:     displayName,
			Version:  "local",
			Category: "gameplay",
			FilePath: fullPath,
			Enabled:  enabled,
			Notes:    "自动扫描自 Mod 目录",
		})
		if err == nil {
			added++
		}
	}
	return added, nil
}

// ToggleGameMod 切换 Mod 启用/禁用状态；若绑定了本地文件或文件夹，则通过 .disabled 后缀安全重命名
func ToggleGameMod(store *db.Store, modID int64, enable bool) (*db.GameMod, error) {
	if store == nil {
		return nil, fmt.Errorf("database store not initialized")
	}
	mod, err := store.GetGameModByID(modID)
	if err != nil {
		return nil, err
	}

	newPath := mod.FilePath
	if strings.TrimSpace(mod.FilePath) != "" {
		curPath := mod.FilePath
		hasDisabled := strings.HasSuffix(strings.ToLower(curPath), disabledSuffix)
		if enable && hasDisabled {
			target := curPath[:len(curPath)-len(disabledSuffix)]
			if _, statErr := os.Stat(curPath); statErr == nil {
				if err := os.Rename(curPath, target); err != nil {
					return nil, fmt.Errorf("启用重命名失败: %w", err)
				}
				newPath = target
			}
		} else if !enable && !hasDisabled {
			target := curPath + disabledSuffix
			if _, statErr := os.Stat(curPath); statErr == nil {
				if err := os.Rename(curPath, target); err != nil {
					return nil, fmt.Errorf("禁用重命名失败: %w", err)
				}
				newPath = target
			}
		}
	}

	if err := store.UpdateGameModState(mod.ID, enable, newPath); err != nil {
		return nil, err
	}
	mod.Enabled = enable
	mod.FilePath = newPath
	return mod, nil
}

// CreateSaveSnapshot 将单机游戏的存档目录打包成 ZIP 快照保存
func CreateSaveSnapshot(store *db.Store, gameID int64, name, note string) (*db.GameSaveSnapshot, error) {
	if store == nil {
		return nil, fmt.Errorf("database store not initialized")
	}
	game, err := store.GetSingleplayerGame(gameID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(game.SaveDir) == "" {
		return nil, fmt.Errorf("请先为该游戏设置存档目录路径")
	}
	if info, err := os.Stat(game.SaveDir); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("存档目录不存在或不是文件夹: %s", game.SaveDir)
	}

	if strings.TrimSpace(name) == "" {
		name = "存档快照 " + time.Now().Format("01-02 15:04")
	}

	appData := os.Getenv("APPDATA")
	if appData == "" {
		appData = os.TempDir()
	}
	backupDir := filepath.Join(appData, "lol-helper", "saves", sanitizeFilename(game.Slug))
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return nil, err
	}

	zipName := fmt.Sprintf("save_%s_%d.zip", time.Now().Format("20060102_150405"), time.Now().UnixNano()%1000)
	zipPath := filepath.Join(backupDir, zipName)

	size, err := zipDirectory(game.SaveDir, zipPath)
	if err != nil {
		return nil, fmt.Errorf("打包存档失败: %w", err)
	}

	saved, err := store.AddGameSave(db.GameSaveSnapshot{
		GameID:    gameID,
		Name:      name,
		Note:      note,
		ZipPath:   zipPath,
		SizeBytes: size,
	})
	if err != nil {
		return nil, err
	}
	return &saved, nil
}

// RestoreSaveSnapshot 将指定 ZIP 存档快照还原回游戏存档目录（还原前自动创建安全备份）
func RestoreSaveSnapshot(store *db.Store, saveID int64) error {
	if store == nil {
		return fmt.Errorf("database store not initialized")
	}
	snap, err := store.GetGameSaveByID(saveID)
	if err != nil {
		return err
	}
	game, err := store.GetSingleplayerGame(snap.GameID)
	if err != nil {
		return err
	}
	if strings.TrimSpace(game.SaveDir) == "" {
		return fmt.Errorf("未配置存档目录")
	}
	if _, err := os.Stat(snap.ZipPath); err != nil {
		return fmt.Errorf("快照文件已丢失: %s", snap.ZipPath)
	}

	// 还原前先自动创建一份防误操作备份
	_, _ = CreateSaveSnapshot(store, game.ID, "回档前自动保护", "还原 ["+snap.Name+"] 前自动生成")

	return unzipToDirectory(snap.ZipPath, game.SaveDir)
}

func DeleteSaveSnapshotWithFile(store *db.Store, saveID int64) error {
	if store == nil {
		return fmt.Errorf("database store not initialized")
	}
	if snap, err := store.GetGameSaveByID(saveID); err == nil && snap.ZipPath != "" {
		_ = os.Remove(snap.ZipPath)
	}
	return store.DeleteGameSave(saveID)
}

func zipDirectory(srcDir, destZip string) (int64, error) {
	out, err := os.Create(destZip)
	if err != nil {
		return 0, err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	err = filepath.Walk(srcDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		header.Method = zip.Deflate

		w, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	})
	if err != nil {
		_ = zw.Close()
		_ = os.Remove(destZip)
		return 0, err
	}
	if err := zw.Close(); err != nil {
		return 0, err
	}
	fi, err := os.Stat(destZip)
	if err != nil {
		return 0, nil
	}
	return fi.Size(), nil
}

func unzipToDirectory(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	cleanDest := filepath.Clean(destDir) + string(os.PathSeparator)

	for _, f := range r.File {
		targetPath := filepath.Join(destDir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(filepath.Clean(targetPath), cleanDest) {
			continue
		}
		if f.FileInfo().IsDir() {
			_ = os.MkdirAll(targetPath, 0755)
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(targetPath)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		_ = out.Close()
		_ = rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func sanitizeFilename(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "game"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return b.String()
}
