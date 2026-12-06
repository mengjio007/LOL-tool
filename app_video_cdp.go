package main

import (
	"syscall"
	"unsafe"
)

var (
	procShowWindowWin32    = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow")
	procIsWindowWin32      = syscall.NewLazyDLL("user32.dll").NewProc("IsWindow")
	procGetParentWin32     = syscall.NewLazyDLL("user32.dll").NewProc("GetParent")
	procGetWindowRectWin32 = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowRect")
	procFindWindowExW      = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowExW")
	procGetDpiForWindow    = syscall.NewLazyDLL("user32.dll").NewProc("GetDpiForWindow")
)

const (
	wmMouseMoveWin32   = 0x0200
	wmLButtonDownWin32 = 0x0201
	wmLButtonUpWin32   = 0x0202
	mkLButtonWin32     = 0x0001
)

type winRect32 struct {
	Left, Top, Right, Bottom int32
}

func isWindowValid(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	r, _, _ := procIsWindowWin32.Call(hwnd)
	return r != 0
}

func isWindowVisibleWin32(hwnd uintptr) bool {
	if !isWindowValid(hwnd) {
		return false
	}
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r != 0
}

// snapshotChromiumTopWindows 记录当前桌面所有可见的 Chrome/Edge 主窗口 (Chrome_WidgetWin_1)
// 用于启动前后做差集，精准锁定新弹出的 --app 视频小窗，绝不误伤用户日常浏览器窗口
func snapshotChromiumTopWindows() map[uintptr]bool {
	res := make(map[uintptr]bool)
	cb := syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		parent, _, _ := procGetParentWin32.Call(hwnd)
		if parent != 0 {
			return 1
		}
		var clsBuf [128]uint16
		n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&clsBuf[0])), uintptr(len(clsBuf)))
		if syscall.UTF16ToString(clsBuf[:n]) != "Chrome_WidgetWin_1" {
			return 1
		}
		var r winRect32
		procGetWindowRectWin32.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		if (r.Right-r.Left) < 200 || (r.Bottom-r.Top) < 150 {
			return 1
		}
		res[hwnd] = true
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return res
}

// findNewChromiumWindow 返回不在 before 快照中新出现的 Chrome/Edge 主窗口 HWND
func findNewChromiumWindow(before map[uintptr]bool) uintptr {
	now := snapshotChromiumTopWindows()
	for hwnd := range now {
		if !before[hwnd] {
			return hwnd
		}
	}
	return 0
}

// pinSingleWindowTopmost 仅对指定的单个视频小窗执行居中与置顶，绝对不碰用户其他浏览器窗口
func pinSingleWindowTopmost(hwnd uintptr, x, y, w, h int, firstCenter bool) {
	if !isWindowValid(hwnd) {
		return
	}
	if firstCenter {
		procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpShowWindow)
		procBringWindowToTop.Call(hwnd)
		procSetForegroundWindow.Call(hwnd)
	} else {
		procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
	}
}

// clickDouyinRecommendTab 向抖音网页小窗的渲染子窗口后台投递一次点击（不移动真实鼠标），
// 自动点击左侧导航栏第二个按钮「推荐」，解决抖音网页版冷启动强行落到「精选」的问题。
func clickDouyinRecommendTab(mainHWND uintptr) {
	if !isWindowValid(mainHWND) {
		return
	}
	// 优先定位 Chromium 渲染子窗口 Chrome_RenderWidgetHostHWND，确保网页直接收到点击事件
	clsPtr, _ := syscall.UTF16PtrFromString("Chrome_RenderWidgetHostHWND")
	targetHWND, _, _ := procFindWindowExW.Call(mainHWND, 0, uintptr(unsafe.Pointer(clsPtr)), 0)
	if targetHWND == 0 {
		targetHWND = mainHWND
	}

	// 读取窗口真实 DPI（兼容 100% / 125% / 150% / 200% 系统缩放）
	scale := 1.0
	if procGetDpiForWindow.Find() == nil {
		if dpi, _, _ := procGetDpiForWindow.Call(mainHWND); dpi >= 96 && dpi <= 384 {
			scale = float64(dpi) / 96.0
		}
	}

	// 抖音网页版左侧导航栏第 2 项「推荐」在 100% DPI 客户区坐标约 (68, 130)
	clickX := int(68.0 * scale)
	clickY := int(130.0 * scale)
	lParam := uintptr((clickY << 16) | (clickX & 0xFFFF))

	procPostMessageW.Call(targetHWND, wmMouseMoveWin32, 0, lParam)
	procPostMessageW.Call(targetHWND, wmLButtonDownWin32, mkLButtonWin32, lParam)
	procPostMessageW.Call(targetHWND, wmLButtonUpWin32, 0, lParam)
}
