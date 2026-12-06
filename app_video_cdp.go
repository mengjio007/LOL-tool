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
	procGetClientRectWin32 = syscall.NewLazyDLL("user32.dll").NewProc("GetClientRect")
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
// 自动适配任意自定义窗口宽高（含窄/宽侧边栏响应式断点）与任意系统 DPI 缩放。
func clickDouyinRecommendTab(mainHWND uintptr, expectedWidth int) {
	if !isWindowValid(mainHWND) {
		return
	}
	clsPtr, _ := syscall.UTF16PtrFromString("Chrome_RenderWidgetHostHWND")
	targetHWND, _, _ := procFindWindowExW.Call(mainHWND, 0, uintptr(unsafe.Pointer(clsPtr)), 0)
	if targetHWND == 0 {
		targetHWND = mainHWND
	}

	if expectedWidth <= 0 {
		expectedWidth = 1080
	}

	// 用渲染窗口实际宽度与配置逻辑宽度之比反推当前坐标系缩放比（适配任意窗口尺寸与 DPI）
	scale := 1.0
	var cr winRect32
	if r, _, _ := procGetClientRectWin32.Call(targetHWND, uintptr(unsafe.Pointer(&cr))); r != 0 && cr.Right > 200 {
		logicalClientW := float64(expectedWidth - 14)
		if logicalClientW < 200 {
			logicalClientW = float64(expectedWidth)
		}
		computed := float64(cr.Right) / logicalClientW
		if computed >= 0.85 && computed <= 3.0 {
			scale = computed
		}
	}

	// 抖音网页版响应式侧边栏：宽度 < 1240px 为窄栏（图标+下文字），>= 1240px 展开为宽栏（左图标+右文字）
	cssX := 36.0
	cssY := 152.0
	if expectedWidth >= 1240 {
		cssX = 64.0
		cssY = 128.0
	}

	clickX := int(cssX * scale)
	clickY := int(cssY * scale)
	lParam := uintptr((clickY << 16) | (clickX & 0xFFFF))

	procPostMessageW.Call(targetHWND, wmMouseMoveWin32, 0, lParam)
	procPostMessageW.Call(targetHWND, wmLButtonDownWin32, mkLButtonWin32, lParam)
	procPostMessageW.Call(targetHWND, wmLButtonUpWin32, 0, lParam)
}
