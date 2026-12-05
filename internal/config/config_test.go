package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultDeathVideoDisabled(t *testing.T) {
	if DefaultDeathVideo.Enabled {
		t.Fatalf("expected DefaultDeathVideo.Enabled to be false")
	}
	if defaultConfig.DeathVideo.Enabled {
		t.Fatalf("expected defaultConfig.DeathVideo.Enabled to be false")
	}
}

func TestLoadInitializesDisabledDeathVideoWhenMissing(t *testing.T) {
	origPath := configPath
	origCfg := currentCfg
	t.Cleanup(func() {
		configPath = origPath
		currentCfg = origCfg
	})

	tmpDir := t.TempDir()
	configPath = filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"autoAccept":true}`), 0644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	if err := Load(); err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if Get().DeathVideo.Enabled {
		t.Fatalf("expected DeathVideo.Enabled to default to false on legacy config")
	}
	if Get().Theme != "titanium" {
		t.Fatalf("expected empty Theme to default to titanium, got %q", Get().Theme)
	}
}

func TestDefaultThemeTitaniumAndPreservesUserChoice(t *testing.T) {
	if defaultConfig.Theme != "titanium" {
		t.Fatalf("expected defaultConfig.Theme to be titanium, got %q", defaultConfig.Theme)
	}

	origPath := configPath
	origCfg := currentCfg
	t.Cleanup(func() {
		configPath = origPath
		currentCfg = origCfg
	})

	tmpDir := t.TempDir()
	configPath = filepath.Join(tmpDir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"theme":"azure"}`), 0644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	if err := Load(); err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if Get().Theme != "azure" {
		t.Fatalf("expected user theme choice 'azure' to be preserved, got %q", Get().Theme)
	}
}
