package db

import (
	"path/filepath"
	"testing"
)

func TestStoreSettingsAndPlayerNotes(t *testing.T) {
	store, err := InitDBAt(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("InitDBAt failed: %v", err)
	}
	defer store.Close()

	if err := store.SaveSetting("app_config", `{"theme":"titanium"}`); err != nil {
		t.Fatalf("SaveSetting failed: %v", err)
	}
	got, err := store.GetSetting("app_config")
	if err != nil || got != `{"theme":"titanium"}` {
		t.Fatalf("GetSetting unexpected: val=%q err=%v", got, err)
	}

	if err := store.UpsertPlayerNote("puuid-1", "TeammateA#001", "troll", "挂机摆烂"); err != nil {
		t.Fatalf("UpsertPlayerNote failed: %v", err)
	}
	if err := store.UpsertPlayerNote("puuid-1", "TeammateA#001", "carry", "其实是大腿"); err != nil {
		t.Fatalf("UpsertPlayerNote update failed: %v", err)
	}

	notes, err := store.GetPlayerNotes()
	if err != nil || len(notes) != 1 {
		t.Fatalf("GetPlayerNotes unexpected: len=%d err=%v", len(notes), err)
	}
	if notes[0].Tag != "carry" || notes[0].Note != "其实是大腿" {
		t.Fatalf("unexpected note content: %+v", notes[0])
	}

	if err := store.DeletePlayerNote("puuid-1"); err != nil {
		t.Fatalf("DeletePlayerNote failed: %v", err)
	}
	notes, err = store.GetPlayerNotes()
	if err != nil || len(notes) != 0 {
		t.Fatalf("expected 0 notes after delete, got %d err=%v", len(notes), err)
	}
}
