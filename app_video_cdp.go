package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"syscall"
	"time"
	"unsafe"

	"github.com/gorilla/websocket"
)

const (
	swHideWindow = 0
	swShowWindow = 5
	hwndNoTop    = ^uintptr(0) - 1 // -2
	swpNoAct     = 0x0010
	swpShowWin   = 0x0040
)

var (
	procShowWindowWin32    = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow")
	procIsWindowWin32      = syscall.NewLazyDLL("user32.dll").NewProc("IsWindow")
	procGetParentWin32     = syscall.NewLazyDLL("user32.dll").NewProc("GetParent")
	procGetWindowRectWin32 = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowRect")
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

// allocateFreeLocalPort 向操作系统动态申请一个空闲的 127.0.0.1 本地端口供 Chrome/Edge CDP 使用
func allocateFreeLocalPort() int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0
	}
	addr := ln.Addr().(*net.TCPAddr)
	_ = ln.Close()
	return addr.Port
}

// cdpEvalMedia 通过本地 CDP WebSocket 向视频页面精准下发暂停+静音 / 取消静音+续播指令
func cdpEvalMedia(port int, pause bool) bool {
	if port <= 0 {
		return false
	}
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/json", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	var targets []struct {
		Type                 string `json:"type"`
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return false
	}

	js := `document.querySelectorAll('video, audio').forEach(function(el){try{el.muted=false;if(el.paused){var p=el.play();if(p&&p.catch)p.catch(function(){});}}catch(e){}});`
	if pause {
		js = `document.querySelectorAll('video, audio').forEach(function(el){try{el.pause();el.muted=true;}catch(e){}});`
	}

	dialer := websocket.Dialer{HandshakeTimeout: 800 * time.Millisecond}
	sent := false
	for _, t := range targets {
		if t.Type != "page" || t.WebSocketDebuggerURL == "" {
			continue
		}
		conn, _, err := dialer.Dial(t.WebSocketDebuggerURL, nil)
		if err != nil {
			continue
		}
		payload := map[string]interface{}{
			"id":     1,
			"method": "Runtime.evaluate",
			"params": map[string]interface{}{
				"expression": js,
			},
		}
		_ = conn.SetWriteDeadline(time.Now().Add(600 * time.Millisecond))
		if err := conn.WriteJSON(payload); err == nil {
			sent = true
		}
		_ = conn.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
		_, _, _ = conn.ReadMessage()
		_ = conn.Close()
	}
	return sent
}

// findChromeAppWindowsByPID 查找指定进程树下真正的 Chrome/Edge 主网页窗口
// 过滤掉 0x0 不可见辅助 Chrome_WidgetWin_1，只返回实际宽高 >= 200x150 的主窗口
func findChromeAppWindowsByPID(rootPID uint32) []uintptr {
	if rootPID == 0 {
		return nil
	}
	targetPIDs := getProcessTreePIDs(rootPID)
	if len(targetPIDs) == 0 {
		return nil
	}
	pidSet := make(map[uint32]bool, len(targetPIDs))
	for _, p := range targetPIDs {
		pidSet[p] = true
	}

	var found []uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if !pidSet[pid] {
			return 1
		}
		parent, _, _ := procGetParentWin32.Call(hwnd)
		if parent != 0 {
			return 1
		}
		var clsBuf [128]uint16
		n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&clsBuf[0])), uintptr(len(clsBuf)))
		cls := syscall.UTF16ToString(clsBuf[:n])
		if cls != "Chrome_WidgetWin_1" {
			return 1
		}
		// 关键过滤：排除 Chrome 创建的 0x0 / 1x1 隐藏辅助 Chrome_WidgetWin_1 窗口
		var r winRect32
		procGetWindowRectWin32.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		if (r.Right-r.Left) < 200 || (r.Bottom-r.Top) < 150 {
			return 1
		}
		found = append(found, hwnd)
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}

// setVideoWindowVisibility 精准隐藏或恢复视频小窗（优先使用缓存的 HWND，同时兜底扫描进程树）
func setVideoWindowVisibility(cachedHWND uintptr, rootPID uint32, show bool, x, y, w, h int) (uintptr, bool) {
	hwnds := make([]uintptr, 0, 2)
	if isWindowValid(cachedHWND) {
		hwnds = append(hwnds, cachedHWND)
	}
	for _, hWin := range findChromeAppWindowsByPID(rootPID) {
		if hWin != cachedHWND {
			hwnds = append(hwnds, hWin)
		}
	}
	if len(hwnds) == 0 {
		return 0, false
	}

	for _, hwnd := range hwnds {
		if show {
			procShowWindowWin32.Call(hwnd, swShowWindow)
			procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpShowWin)
			procBringWindowToTop.Call(hwnd)
			procSetForegroundWindow.Call(hwnd)
		} else {
			procSetWindowPos.Call(hwnd, hwndNoTop, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoAct)
			procShowWindowWin32.Call(hwnd, swHideWindow)
		}
	}
	return hwnds[0], true
}
