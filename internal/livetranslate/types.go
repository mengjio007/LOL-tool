package livetranslate

import (
	"os"
	"path/filepath"

	"lol/internal/config"
)

// PluginDir returns %APPDATA%\lol-helper\plugins\live-translate.
func PluginDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "lol-helper", "plugins", "live-translate"), nil
}

// InstallProgress reports download/install progress to the frontend.
type InstallProgress struct {
	Stage   string `json:"stage"`
	Percent int    `json:"percent"`
	Detail  string `json:"detail"`
}

// SubtitleEntry represents one recognized/translated line of subtitle text.
type SubtitleEntry struct {
	ID         int64  `json:"id"`
	Timestamp  string `json:"timestamp"`
	Original   string `json:"original"`
	Translated string `json:"translated"`
	LatencyMs  int    `json:"latencyMs"`
	Mode       string `json:"mode"`
	Filtered   bool   `json:"filtered"`
}

// LocalModelInfo describes a local GGUF translation model in plugins\live-translate\models\.
type LocalModelInfo struct {
	Key       string  `json:"key"`      // "sakura" | "qwen" | custom filename
	Name      string  `json:"name"`
	FileName  string  `json:"fileName"`
	SizeMB    float64 `json:"sizeMb"`
	Installed bool    `json:"installed"`
	IsCustom  bool    `json:"isCustom"`
}

// Status is exposed to Wails frontend for live UI display.
type Status struct {
	ASRInstalled     bool             `json:"asrInstalled"`
	WhisperInstalled bool             `json:"whisperInstalled"`
	LlamaInstalled   bool             `json:"llamaInstalled"`
	LLMInstalled   bool             `json:"llmInstalled"`
	Running        bool             `json:"running"`
	Installing     bool             `json:"installing"`
	ActiveMode     string           `json:"activeMode"`
	BackendLabel   string           `json:"backendLabel"`
	PluginDir      string           `json:"pluginDir"`
	InstallSizeMB  float64          `json:"installSizeMb"`
	LastLatencyMs  int              `json:"lastLatencyMs"`
	FilteredCount  int              `json:"filteredCount"`
	LastError      string           `json:"lastError"`
	Models         []LocalModelInfo `json:"models"`
}

// Callbacks decouples internal/livetranslate from Wails runtime events.
type Callbacks struct {
	OnProgress func(InstallProgress)
	OnSubtitle func(SubtitleEntry)
	OnLevel    func(int)
	OnStatus   func(Status)
}

// Config alias for convenience inside this package.
type Config = config.LiveTranslateConfig
