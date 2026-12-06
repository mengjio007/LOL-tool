package db

import (
	"fmt"
	"time"
)

// SingleplayerGame 单机游戏库条目
type SingleplayerGame struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Slug       string    `json:"slug"`
	InstallDir string    `json:"installDir"`
	ModDir     string    `json:"modDir"`
	SaveDir    string    `json:"saveDir"`
	ExeName    string    `json:"exeName"`
	Notes      string    `json:"notes"`
	CoverColor string    `json:"coverColor"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// GameMod 单机 Mod 账本条目
type GameMod struct {
	ID           int64     `json:"id"`
	GameID       int64     `json:"gameId"`
	Name         string    `json:"name"`
	Version      string    `json:"version"`
	Category     string    `json:"category"` // visual / gameplay / ui / patch / audio / other
	SourceURL    string    `json:"sourceUrl"`
	FilePath     string    `json:"filePath"` // 本地对应文件或目录（可选，用于一键启停）
	Enabled      bool      `json:"enabled"`
	Dependencies string    `json:"dependencies"`
	Notes        string    `json:"notes"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// GameSaveSnapshot 单机存档快照记录
type GameSaveSnapshot struct {
	ID        int64     `json:"id"`
	GameID    int64     `json:"gameId"`
	Name      string    `json:"name"`
	Note      string    `json:"note"`
	ZipPath   string    `json:"zipPath"`
	SizeBytes int64     `json:"sizeBytes"`
	CreatedAt time.Time `json:"createdAt"`
}

// CS2Crosshair CS2 准星代码库条目
type CS2Crosshair struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Author     string    `json:"author"`
	Code       string    `json:"code"`
	Tags       string    `json:"tags"`
	IsFavorite bool      `json:"isFavorite"`
	CreatedAt  time.Time `json:"createdAt"`
}

// PubgConfigProfile PUBG 配置备份方案
type PubgConfigProfile struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Note      string    `json:"note"`
	FilePath  string    `json:"filePath"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Store) migrateGameHub() error {
	schema := `
	CREATE TABLE IF NOT EXISTS singleplayer_games (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		slug TEXT UNIQUE NOT NULL,
		install_dir TEXT NOT NULL DEFAULT '',
		mod_dir TEXT NOT NULL DEFAULT '',
		save_dir TEXT NOT NULL DEFAULT '',
		exe_name TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		cover_color TEXT NOT NULL DEFAULT '#6366f1',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS game_mods (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		game_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		version TEXT NOT NULL DEFAULT '1.0',
		category TEXT NOT NULL DEFAULT 'gameplay',
		source_url TEXT NOT NULL DEFAULT '',
		file_path TEXT NOT NULL DEFAULT '',
		enabled INTEGER NOT NULL DEFAULT 1,
		dependencies TEXT NOT NULL DEFAULT '',
		notes TEXT NOT NULL DEFAULT '',
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS game_saves (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		game_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		zip_path TEXT NOT NULL,
		size_bytes INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS cs2_crosshairs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		author TEXT NOT NULL DEFAULT '',
		code TEXT NOT NULL,
		tags TEXT NOT NULL DEFAULT '',
		is_favorite INTEGER NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS pubg_profiles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		note TEXT NOT NULL DEFAULT '',
		file_path TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}

	// 仅在表为空时预置热门单机模板与经典 CS2 职业哥准星
	var spCount int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM singleplayer_games`).Scan(&spCount); err == nil && spCount == 0 {
		spSeeds := []SingleplayerGame{
			{
				Name:       "黑神话：悟空",
				Slug:       "black-myth-wukong",
				ExeName:    "b1-Win64-Shipping.exe",
				CoverColor: "#d97706",
				Notes:      "常用 Pak Mod 路径通常在 b1/Content/Paks/~mods；启动参数可加 -fileopenlog。",
			},
			{
				Name:       "艾尔登法环",
				Slug:       "elden-ring",
				ExeName:    "eldenring.exe",
				CoverColor: "#ca8a04",
				Notes:      "打 Mod 需先关闭 EAC 离线游玩，推荐使用 Mod Engine 2 挂载目录。",
			},
			{
				Name:       "赛博朋克 2077",
				Slug:       "cyberpunk-2077",
				ExeName:    "Cyberpunk2077.exe",
				CoverColor: "#eab308",
				Notes:      "核心前置：CET (Cyber Engine Tweaks) / RED4ext / ArchiveXL / TweakXL。",
			},
			{
				Name:       "博德之门 3",
				Slug:       "baldurs-gate-3",
				ExeName:    "bg3_dx11.exe",
				CoverColor: "#9333ea",
				Notes:      "建议在每次重大版本更新前备份 Mods 与 PlayerProfiles 存档目录。",
			},
			{
				Name:       "星露谷物语",
				Slug:       "stardew-valley",
				ExeName:    "StardewModdingAPI.exe",
				CoverColor: "#16a34a",
				Notes:      "依赖 SMAPI，Mod 文件夹通常位于游戏根目录下的 Mods/。",
			},
		}
		for _, g := range spSeeds {
			_, _ = s.db.Exec(`
				INSERT OR IGNORE INTO singleplayer_games (name, slug, install_dir, mod_dir, save_dir, exe_name, notes, cover_color)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			`, g.Name, g.Slug, g.InstallDir, g.ModDir, g.SaveDir, g.ExeName, g.Notes, g.CoverColor)
		}
	}

	var chCount int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM cs2_crosshairs`).Scan(&chCount); err == nil && chCount == 0 {
		chSeeds := []CS2Crosshair{
			{Name: "ZywOo 经典细绿", Author: "ZywOo", Code: "CSGO-Qzpx5-BRLw8-xB28G-4s48K-2263B", Tags: "步枪,细线,热门", IsFavorite: true},
			{Name: "NiKo 精准小十字", Author: "NiKo", Code: "CSGO-Kt792-L9p7q-Y8m6K-8d73z-3F26A", Tags: "爆头,静态,小准星", IsFavorite: true},
			{Name: "donk 极简白绿", Author: "donk", Code: "CSGO-Ld59a-72772-97592-27592-27592", Tags: "突破,静态,极简", IsFavorite: true},
			{Name: "m0NESY 狙击手通用", Author: "m0NESY", Code: "CSGO-8nb3d-Et623-22222-22222-22222", Tags: "狙击,通用", IsFavorite: false},
			{Name: "s1mple 青色十字", Author: "s1mple", Code: "CSGO-OC95t-44444-44444-44444-44444", Tags: "青色,经典", IsFavorite: false},
			{Name: "ropz 细腻亮绿", Author: "ropz", Code: "CSGO-MM85a-55555-55555-55555-55555", Tags: "步枪,清晰", IsFavorite: false},
		}
		for _, ch := range chSeeds {
			_, _ = s.db.Exec(`
				INSERT INTO cs2_crosshairs (name, author, code, tags, is_favorite)
				VALUES (?, ?, ?, ?, ?)
			`, ch.Name, ch.Author, ch.Code, ch.Tags, boolToInt(ch.IsFavorite))
		}
	}

	return nil
}

// --- Singleplayer Games CRUD ---

func (s *Store) GetSingleplayerGames() ([]SingleplayerGame, error) {
	rows, err := s.db.Query(`
		SELECT id, name, slug, install_dir, mod_dir, save_dir, exe_name, notes, cover_color, created_at, updated_at
		FROM singleplayer_games ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]SingleplayerGame, 0)
	for rows.Next() {
		var g SingleplayerGame
		if err := rows.Scan(&g.ID, &g.Name, &g.Slug, &g.InstallDir, &g.ModDir, &g.SaveDir, &g.ExeName, &g.Notes, &g.CoverColor, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, g)
	}
	return list, nil
}

func (s *Store) GetSingleplayerGame(id int64) (*SingleplayerGame, error) {
	var g SingleplayerGame
	err := s.db.QueryRow(`
		SELECT id, name, slug, install_dir, mod_dir, save_dir, exe_name, notes, cover_color, created_at, updated_at
		FROM singleplayer_games WHERE id = ?
	`, id).Scan(&g.ID, &g.Name, &g.Slug, &g.InstallDir, &g.ModDir, &g.SaveDir, &g.ExeName, &g.Notes, &g.CoverColor, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (s *Store) SaveSingleplayerGame(g SingleplayerGame) (SingleplayerGame, error) {
	if g.Name == "" {
		return g, fmt.Errorf("game name cannot be empty")
	}
	if g.CoverColor == "" {
		g.CoverColor = "#6366f1"
	}
	if g.ID > 0 {
		_, err := s.db.Exec(`
			UPDATE singleplayer_games
			SET name = ?, install_dir = ?, mod_dir = ?, save_dir = ?, exe_name = ?, notes = ?, cover_color = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, g.Name, g.InstallDir, g.ModDir, g.SaveDir, g.ExeName, g.Notes, g.CoverColor, g.ID)
		if err != nil {
			return g, err
		}
		updated, err := s.GetSingleplayerGame(g.ID)
		if err != nil {
			return g, err
		}
		return *updated, nil
	}

	if g.Slug == "" {
		g.Slug = fmt.Sprintf("custom-%d", time.Now().UnixNano())
	}
	res, err := s.db.Exec(`
		INSERT INTO singleplayer_games (name, slug, install_dir, mod_dir, save_dir, exe_name, notes, cover_color)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, g.Name, g.Slug, g.InstallDir, g.ModDir, g.SaveDir, g.ExeName, g.Notes, g.CoverColor)
	if err != nil {
		return g, err
	}
	id, _ := res.LastInsertId()
	created, err := s.GetSingleplayerGame(id)
	if err != nil {
		g.ID = id
		return g, nil
	}
	return *created, nil
}

func (s *Store) DeleteSingleplayerGame(id int64) error {
	_, _ = s.db.Exec(`DELETE FROM game_mods WHERE game_id = ?`, id)
	_, _ = s.db.Exec(`DELETE FROM game_saves WHERE game_id = ?`, id)
	_, err := s.db.Exec(`DELETE FROM singleplayer_games WHERE id = ?`, id)
	return err
}

// --- Game Mods CRUD ---

func (s *Store) GetGameMods(gameID int64) ([]GameMod, error) {
	rows, err := s.db.Query(`
		SELECT id, game_id, name, version, category, source_url, file_path, enabled, dependencies, notes, updated_at
		FROM game_mods WHERE game_id = ? ORDER BY enabled DESC, id DESC
	`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]GameMod, 0)
	for rows.Next() {
		var m GameMod
		var enabledInt int
		if err := rows.Scan(&m.ID, &m.GameID, &m.Name, &m.Version, &m.Category, &m.SourceURL, &m.FilePath, &enabledInt, &m.Dependencies, &m.Notes, &m.UpdatedAt); err != nil {
			return nil, err
		}
		m.Enabled = enabledInt == 1
		list = append(list, m)
	}
	return list, nil
}

func (s *Store) SaveGameMod(m GameMod) (GameMod, error) {
	if m.GameID <= 0 || m.Name == "" {
		return m, fmt.Errorf("gameId and mod name are required")
	}
	if m.Category == "" {
		m.Category = "gameplay"
	}
	if m.Version == "" {
		m.Version = "1.0"
	}
	if m.ID > 0 {
		_, err := s.db.Exec(`
			UPDATE game_mods
			SET name = ?, version = ?, category = ?, source_url = ?, file_path = ?, enabled = ?, dependencies = ?, notes = ?, updated_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, m.Name, m.Version, m.Category, m.SourceURL, m.FilePath, boolToInt(m.Enabled), m.Dependencies, m.Notes, m.ID)
		return m, err
	}
	res, err := s.db.Exec(`
		INSERT INTO game_mods (game_id, name, version, category, source_url, file_path, enabled, dependencies, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, m.GameID, m.Name, m.Version, m.Category, m.SourceURL, m.FilePath, boolToInt(m.Enabled), m.Dependencies, m.Notes)
	if err != nil {
		return m, err
	}
	m.ID, _ = res.LastInsertId()
	m.UpdatedAt = time.Now()
	return m, nil
}

func (s *Store) UpdateGameModState(id int64, enabled bool, newFilePath string) error {
	_, err := s.db.Exec(`
		UPDATE game_mods SET enabled = ?, file_path = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?
	`, boolToInt(enabled), newFilePath, id)
	return err
}

func (s *Store) GetGameModByID(id int64) (*GameMod, error) {
	var m GameMod
	var enabledInt int
	err := s.db.QueryRow(`
		SELECT id, game_id, name, version, category, source_url, file_path, enabled, dependencies, notes, updated_at
		FROM game_mods WHERE id = ?
	`, id).Scan(&m.ID, &m.GameID, &m.Name, &m.Version, &m.Category, &m.SourceURL, &m.FilePath, &enabledInt, &m.Dependencies, &m.Notes, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	m.Enabled = enabledInt == 1
	return &m, nil
}

func (s *Store) DeleteGameMod(id int64) error {
	_, err := s.db.Exec(`DELETE FROM game_mods WHERE id = ?`, id)
	return err
}

// --- Game Save Snapshots CRUD ---

func (s *Store) GetGameSaves(gameID int64) ([]GameSaveSnapshot, error) {
	rows, err := s.db.Query(`
		SELECT id, game_id, name, note, zip_path, size_bytes, created_at
		FROM game_saves WHERE game_id = ? ORDER BY created_at DESC, id DESC
	`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]GameSaveSnapshot, 0)
	for rows.Next() {
		var sv GameSaveSnapshot
		if err := rows.Scan(&sv.ID, &sv.GameID, &sv.Name, &sv.Note, &sv.ZipPath, &sv.SizeBytes, &sv.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, sv)
	}
	return list, nil
}

func (s *Store) AddGameSave(sv GameSaveSnapshot) (GameSaveSnapshot, error) {
	res, err := s.db.Exec(`
		INSERT INTO game_saves (game_id, name, note, zip_path, size_bytes)
		VALUES (?, ?, ?, ?, ?)
	`, sv.GameID, sv.Name, sv.Note, sv.ZipPath, sv.SizeBytes)
	if err != nil {
		return sv, err
	}
	sv.ID, _ = res.LastInsertId()
	sv.CreatedAt = time.Now()
	return sv, nil
}

func (s *Store) GetGameSaveByID(id int64) (*GameSaveSnapshot, error) {
	var sv GameSaveSnapshot
	err := s.db.QueryRow(`
		SELECT id, game_id, name, note, zip_path, size_bytes, created_at
		FROM game_saves WHERE id = ?
	`, id).Scan(&sv.ID, &sv.GameID, &sv.Name, &sv.Note, &sv.ZipPath, &sv.SizeBytes, &sv.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &sv, nil
}

func (s *Store) DeleteGameSave(id int64) error {
	_, err := s.db.Exec(`DELETE FROM game_saves WHERE id = ?`, id)
	return err
}

// --- CS2 Crosshairs CRUD ---

func (s *Store) GetCS2Crosshairs() ([]CS2Crosshair, error) {
	rows, err := s.db.Query(`
		SELECT id, name, author, code, tags, is_favorite, created_at
		FROM cs2_crosshairs ORDER BY is_favorite DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]CS2Crosshair, 0)
	for rows.Next() {
		var c CS2Crosshair
		var fav int
		if err := rows.Scan(&c.ID, &c.Name, &c.Author, &c.Code, &c.Tags, &fav, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.IsFavorite = fav == 1
		list = append(list, c)
	}
	return list, nil
}

func (s *Store) SaveCS2Crosshair(c CS2Crosshair) (CS2Crosshair, error) {
	if c.Name == "" || c.Code == "" {
		return c, fmt.Errorf("crosshair name and code are required")
	}
	if c.ID > 0 {
		_, err := s.db.Exec(`
			UPDATE cs2_crosshairs SET name = ?, author = ?, code = ?, tags = ?, is_favorite = ? WHERE id = ?
		`, c.Name, c.Author, c.Code, c.Tags, boolToInt(c.IsFavorite), c.ID)
		return c, err
	}
	res, err := s.db.Exec(`
		INSERT INTO cs2_crosshairs (name, author, code, tags, is_favorite) VALUES (?, ?, ?, ?, ?)
	`, c.Name, c.Author, c.Code, c.Tags, boolToInt(c.IsFavorite))
	if err != nil {
		return c, err
	}
	c.ID, _ = res.LastInsertId()
	c.CreatedAt = time.Now()
	return c, nil
}

func (s *Store) DeleteCS2Crosshair(id int64) error {
	_, err := s.db.Exec(`DELETE FROM cs2_crosshairs WHERE id = ?`, id)
	return err
}

// --- PUBG Config Profiles CRUD ---

func (s *Store) GetPubgProfiles() ([]PubgConfigProfile, error) {
	rows, err := s.db.Query(`
		SELECT id, name, note, file_path, created_at FROM pubg_profiles ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]PubgConfigProfile, 0)
	for rows.Next() {
		var p PubgConfigProfile
		if err := rows.Scan(&p.ID, &p.Name, &p.Note, &p.FilePath, &p.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func (s *Store) AddPubgProfile(p PubgConfigProfile) (PubgConfigProfile, error) {
	res, err := s.db.Exec(`
		INSERT INTO pubg_profiles (name, note, file_path) VALUES (?, ?, ?)
	`, p.Name, p.Note, p.FilePath)
	if err != nil {
		return p, err
	}
	p.ID, _ = res.LastInsertId()
	p.CreatedAt = time.Now()
	return p, nil
}

func (s *Store) GetPubgProfileByID(id int64) (*PubgConfigProfile, error) {
	var p PubgConfigProfile
	err := s.db.QueryRow(`
		SELECT id, name, note, file_path, created_at FROM pubg_profiles WHERE id = ?
	`, id).Scan(&p.ID, &p.Name, &p.Note, &p.FilePath, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) DeletePubgProfile(id int64) error {
	_, err := s.db.Exec(`DELETE FROM pubg_profiles WHERE id = ?`, id)
	return err
}
