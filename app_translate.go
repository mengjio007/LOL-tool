package main

import (
	"os"
	"os/exec"

	"lol/internal/config"
	"lol/internal/livetranslate"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) ensureLiveTranslate() *livetranslate.Manager {
	if a.liveTranslate == nil {
		a.liveTranslate = livetranslate.NewManager(livetranslate.Callbacks{
			OnProgress: func(p livetranslate.InstallProgress) {
				if a.ctx != nil {
					wailsRuntime.EventsEmit(a.ctx, "livetranslate:progress", p)
				}
			},
			OnSubtitle: func(sub livetranslate.SubtitleEntry) {
				if a.ctx != nil {
					wailsRuntime.EventsEmit(a.ctx, "livetranslate:subtitle", sub)
				}
			},
			OnLevel: func(lvl int) {
				if a.ctx != nil {
					wailsRuntime.EventsEmit(a.ctx, "livetranslate:level", lvl)
				}
			},
			OnStatus: func(st livetranslate.Status) {
				if a.ctx != nil {
					wailsRuntime.EventsEmit(a.ctx, "livetranslate:status", st)
				}
			},
		})
	}
	return a.liveTranslate
}

func (a *App) GetLiveTranslateStatus() livetranslate.Status {
	return a.ensureLiveTranslate().GetStatus()
}

func (a *App) ListLiveTranslateModels() []livetranslate.LocalModelInfo {
	return a.ensureLiveTranslate().ListLocalModels()
}

func (a *App) InstallLiveTranslateASR() error {
	return a.ensureLiveTranslate().InstallASR()
}

func (a *App) InstallLiveTranslateLocalLLM(modelKey string) error {
	return a.ensureLiveTranslate().InstallLocalLLM(modelKey)
}

func (a *App) InstallLiveTranslateFullLocal(modelKey string) error {
	return a.ensureLiveTranslate().InstallFullLocal(modelKey)
}

func (a *App) ImportLocalTranslateGGUF() (string, error) {
	mgr := a.ensureLiveTranslate()
	if a.ctx == nil {
		return "", nil
	}
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择本地 GGUF 翻译模型文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "GGUF 模型 (*.gguf)", Pattern: "*.gguf"},
		},
	})
	if err != nil || path == "" {
		return "", err
	}
	return mgr.ImportLocalGGUF(path)
}

func (a *App) StartLiveTranslate(cfg config.LiveTranslateConfig) error {
	cur := config.Get()
	cur.LiveTranslate = cfg
	config.Normalize(&cur)
	_ = a.SaveConfig(cur)
	return a.ensureLiveTranslate().Start(cur.LiveTranslate)
}

func (a *App) StopLiveTranslate() {
	a.ensureLiveTranslate().Stop()
}

func (a *App) UpdateLiveTranslateConfig(cfg config.LiveTranslateConfig) {
	cur := config.Get()
	cur.LiveTranslate = cfg
	config.Normalize(&cur)
	a.ensureLiveTranslate().UpdateConfig(cur.LiveTranslate)
}

func (a *App) PreviewLiveTranslateOverlay(cfg config.LiveTranslateConfig) {
	cur := config.Get()
	cur.LiveTranslate = cfg
	config.Normalize(&cur)
	cur.LiveTranslate.ShowOverlay = true
	a.ensureLiveTranslate().PreviewOverlay(cur.LiveTranslate)
}

func (a *App) UninstallLiveTranslate() error {
	return a.ensureLiveTranslate().Uninstall()
}

func (a *App) OpenLiveTranslateDir() error {
	dir, err := livetranslate.PluginDir()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(dir, 0755)
	return exec.Command("explorer.exe", dir).Start()
}
