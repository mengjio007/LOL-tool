package games

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lol/internal/db"
)

func TestSingleplayerModScanToggleAndSaveSnapshot(t *testing.T) {
	tmp := t.TempDir()
	store, err := db.InitDBAt(filepath.Join(tmp, "test.db"))
	if err != nil {
		t.Fatalf("InitDBAt failed: %v", err)
	}
	defer store.Close()

	modDir := filepath.Join(tmp, "mods")
	saveDir := filepath.Join(tmp, "saves")
	if err := os.MkdirAll(modDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		t.Fatal(err)
	}

	modFile := filepath.Join(modDir, "better_camera.pak")
	if err := os.WriteFile(modFile, []byte("pak-data"), 0644); err != nil {
		t.Fatal(err)
	}
	saveFile := filepath.Join(saveDir, "slot1.sav")
	if err := os.WriteFile(saveFile, []byte("original-save"), 0644); err != nil {
		t.Fatal(err)
	}

	game, err := store.SaveSingleplayerGame(db.SingleplayerGame{
		Name:    "Test RPG",
		Slug:    "test-rpg",
		ModDir:  modDir,
		SaveDir: saveDir,
		ExeName: "testrpg.exe",
	})
	if err != nil {
		t.Fatalf("SaveSingleplayerGame failed: %v", err)
	}

	// 1. Scan mods
	added, err := ScanModsFromDir(store, game.ID)
	if err != nil || added != 1 {
		t.Fatalf("expected 1 scanned mod, got %d (err=%v)", added, err)
	}
	mods, err := store.GetGameMods(game.ID)
	if err != nil || len(mods) != 1 || !mods[0].Enabled {
		t.Fatalf("unexpected mods: %+v, err=%v", mods, err)
	}

	// 2. Disable mod -> renames to .disabled
	updated, err := ToggleGameMod(store, mods[0].ID, false)
	if err != nil {
		t.Fatalf("ToggleGameMod disable failed: %v", err)
	}
	if updated.Enabled || !strings.HasSuffix(updated.FilePath, ".disabled") {
		t.Fatalf("expected disabled file path, got %+v", updated)
	}
	if _, err := os.Stat(modFile + ".disabled"); err != nil {
		t.Fatalf("expected disabled file on disk: %v", err)
	}

	// 3. Re-enable mod
	updated, err = ToggleGameMod(store, mods[0].ID, true)
	if err != nil || !updated.Enabled {
		t.Fatalf("ToggleGameMod enable failed: %v", err)
	}
	if _, err := os.Stat(modFile); err != nil {
		t.Fatalf("expected original mod file restored on disk: %v", err)
	}

	// 4. Create save snapshot & restore
	snap, err := CreateSaveSnapshot(store, game.ID, "Before Boss", "hp full")
	if err != nil {
		t.Fatalf("CreateSaveSnapshot failed: %v", err)
	}
	defer DeleteSaveSnapshotWithFile(store, snap.ID)

	// Corrupt/change save file, then restore
	if err := os.WriteFile(saveFile, []byte("modified-save"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := RestoreSaveSnapshot(store, snap.ID); err != nil {
		t.Fatalf("RestoreSaveSnapshot failed: %v", err)
	}
	restoredBytes, err := os.ReadFile(saveFile)
	if err != nil || string(restoredBytes) != "original-save" {
		t.Fatalf("expected restored save content 'original-save', got %q (err=%v)", string(restoredBytes), err)
	}
}

func TestInstallCS2GSIConfig(t *testing.T) {
	dir := t.TempDir()
	path, err := InstallCS2GSIConfig(dir, 59822)
	if err != nil {
		t.Fatalf("InstallCS2GSIConfig failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "http://127.0.0.1:59822/cs2/gsi") {
		t.Fatalf("unexpected GSI cfg content: %s", string(data))
	}
}
