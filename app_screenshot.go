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

// StartScreenshotCapture 触发一次全屏截图并进入全屏标注模式
func (a *App) StartScreenshotCapture() (*screenshot.CaptureResult, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("app context not ready")
	}

	a.screenshotMu.Lock()
	if a.screenshotActive {
		a.screenshotMu.Unlock()
		return nil, nil
	}
	a.screenshotActive = true
	a.screenshotMu.Unlock()

	cfg := config.Get()

	// 精确记录主窗口触发前的状态（隐藏在托盘 / 最小化 / 最大化 / 普通）
	winVisible, winMinimized := screenshot.GetCurrentProcessMainWindowState()
	isMinimized := winMinimized || wailsRuntime.WindowIsMinimised(a.ctx)
	isHidden := !winVisible
	maxed := !isHidden && !isMinimized && wailsRuntime.WindowIsMaximised(a.ctx)
	x, y := wailsRuntime.WindowGetPosition(a.ctx)
	w, h := wailsRuntime.WindowGetSize(a.ctx)
	a.screenshotMu.Lock()
	a.preCaptureState = preCaptureWindowState{
		x:           x,
		y:           y,
		w:           w,
		h:           h,
		hidden:      isHidden,
		minimized:   isMinimized,
		maximized:   maxed,
		alwaysOnTop: cfg.AlwaysOnTop,
	}
	a.screenshotMu.Unlock()

	// 仅当主窗口当前可见且未最小化时才需要先隐藏它避免入镜
	if cfg.Screenshot.HideWindowOnCapture && !isHidden && !isMinimized {
		wailsRuntime.WindowHide(a.ctx)
		time.Sleep(140 * time.Millisecond)
	}

	res, err := screenshot.CapturePrimaryScreen()
	if err != nil {
		a.FinishScreenshotSession()
		return nil, err
	}

	// 先通知前端切到纯全屏遮罩，再展示全屏窗口，避免闪现主界面
	wailsRuntime.EventsEmit(a.ctx, "screenshot:captured", res)
	time.Sleep(40 * time.Millisecond)
	if isMinimized {
		wailsRuntime.WindowUnminimise(a.ctx)
	}
	wailsRuntime.WindowShow(a.ctx)
	wailsRuntime.WindowFullscreen(a.ctx)
	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, true)
	return res, nil
}

// FinishScreenshotSession 结束全屏截图模式并无感还原主窗口原状（若之前缩小/隐藏，则继续保持静默不唤起）
func (a *App) FinishScreenshotSession() {
	a.screenshotMu.Lock()
	wasActive := a.screenshotActive
	st := a.preCaptureState
	a.screenshotActive = false
	a.screenshotMu.Unlock()

	if !wasActive || a.ctx == nil {
		return
	}

	wailsRuntime.WindowSetAlwaysOnTop(a.ctx, st.alwaysOnTop)

	// 情况 1：触发截图前主窗隐藏在托盘 -> 先隐藏再退全屏，完全静默不弹主窗
	if st.hidden {
		wailsRuntime.WindowHide(a.ctx)
		wailsRuntime.WindowUnfullscreen(a.ctx)
		return
	}

	// 情况 2：触发截图前主窗处于最小化 -> 退全屏并立即缩回任务栏，不留在桌面打扰
	if st.minimized {
		wailsRuntime.WindowHide(a.ctx)
		wailsRuntime.WindowUnfullscreen(a.ctx)
		wailsRuntime.WindowShow(a.ctx)
		wailsRuntime.WindowMinimise(a.ctx)
		return
	}

	// 情况 3：触发截图前主窗本身是打开可见的 -> 正常恢复原位置尺寸
	wailsRuntime.WindowUnfullscreen(a.ctx)
	if st.maximized {
		wailsRuntime.WindowMaximise(a.ctx)
	} else {
		if st.w > 200 && st.h > 200 {
			wailsRuntime.WindowSetSize(a.ctx, st.w, st.h)
			wailsRuntime.WindowSetPosition(a.ctx, st.x, st.y)
		}
	}
}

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
