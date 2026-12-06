package main

import (
	"fmt"
	"os"
	"time"

	"lol/internal/config"
	"lol/internal/screenshot"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type preCaptureWindowState struct {
	x           int
	y           int
	w           int
	h           int
	hidden      bool
	minimized   bool
	maximized   bool
	alwaysOnTop bool
}

func (a *App) startScreenshotService() {
	cfg := config.Get().Screenshot
	a.screenshotHotkey = screenshot.NewHotkeyManager(func() {
		_, _ = a.StartScreenshotCapture()
	})
	st := a.screenshotHotkey.Apply(cfg.Enabled, cfg.Hotkey)
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "screenshot:hotkey_status", st)
	}
}

func (a *App) stopScreenshotService() {
	if a.screenshotHotkey != nil {
		a.screenshotHotkey.Stop()
	}
	screenshot.CloseAllPinnedWindows()
}

func (a *App) GetScreenshotHotkeyStatus() screenshot.HotkeyStatus {
	if a.screenshotHotkey == nil {
		cfg := config.Get().Screenshot
		return screenshot.HotkeyStatus{
			Enabled: cfg.Enabled,
			Hotkey:  cfg.Hotkey,
		}
	}
	return a.screenshotHotkey.GetStatus()
}

func (a *App) UpdateScreenshotHotkey(enabled bool, hotkey string) screenshot.HotkeyStatus {
	cfg := config.Get()
	cfg.Screenshot.Enabled = enabled
	if hotkey != "" {
		cfg.Screenshot.Hotkey = hotkey
	}
	_ = a.SaveConfig(cfg)

	if a.screenshotHotkey == nil {
		a.screenshotHotkey = screenshot.NewHotkeyManager(func() {
			_, _ = a.StartScreenshotCapture()
		})
	}
	st := a.screenshotHotkey.Apply(cfg.Screenshot.Enabled, cfg.Screenshot.Hotkey)
	if a.ctx != nil {
		wailsRuntime.EventsEmit(a.ctx, "screenshot:hotkey_status", st)
	}
	return st
}

// StartScreenshotCapture 直接启动纯 Win32 原生独立全屏截图器，完全不唤起、不修改主窗口状态
func (a *App) StartScreenshotCapture() (*screenshot.CaptureResult, error) {
	err := screenshot.LaunchNativeScreenshotOverlay(
		func(dataURL string) {
			_, _ = a.SaveScreenshotToFile(dataURL)
		},
		nil,
	)
	return nil, err
}

// FinishScreenshotSession 保留兼容接口（原生独立截图器关闭时无需操作主窗口）
func (a *App) FinishScreenshotSession() {}

func (a *App) CopyScreenshotToClipboard(dataURL string) error {
	return screenshot.CopyPNGDataURLToClipboard(dataURL)
}

func (a *App) SaveScreenshotToFile(dataURL string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("app context not ready")
	}
	raw, _, err := screenshot.DecodePNGDataURL(dataURL)
	if err != nil {
		return "", err
	}
	defaultName := fmt.Sprintf("GameHub_%s.png", time.Now().Format("20060102_150405"))
	path, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "保存截图",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "PNG Image (*.png)", Pattern: "*.png"},
		},
	})
	if err != nil || path == "" {
		return "", err
	}
	if err := os.WriteFile(path, raw, 0644); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) PinScreenshotToScreen(dataURL string, x, y int) error {
	return screenshot.PinImageToScreen(dataURL, x, y)
}

func (a *App) GetPinnedScreenshotCount() int {
	return screenshot.GetPinnedCount()
}

func (a *App) CloseAllPinnedScreenshots() {
	screenshot.CloseAllPinnedWindows()
}
