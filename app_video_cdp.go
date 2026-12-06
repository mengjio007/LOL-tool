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
	hwndTopmost  = ^uintptr(0)     // -1
	hwndNoTop    = ^uintptr(0) - 1 // -2
	swpNoSize    = 0x0001
	swpNoMove    = 0x0002
	swpNoAct     = 0x0010
	swpShowWin   = 0x0040
)

var (
	procShowWindowWin32 = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow")
	procGetWindowLongW  = syscall.NewLazyDLL("user32.dll").NewProc("GetWindowLongW")
	procGetParentWin32  = syscall.NewLazyDLL("user32.dll").NewProc("GetParent")
)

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
func cdpEvalMedia(port int, pause bool) {
	if port <= 0 {
		return
	}
	client := &http.Client{Timeout: 600 * time.Millisecond}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/json", port))
	if err != nil {
		return
	}
	defer resp.Body.Close()

	var targets []struct {
		Type                 string `json:"type"`
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return
	}

	js := `document.querySelectorAll('video, audio').forEach(function(el){try{el.muted=false;if(el.paused){var p=el.play();if(p&&p.catch)p.catch(function(){});}}catch(e){}});`
	if pause {
		js = `document.querySelectorAll('video, audio').forEach(function(el){try{el.pause();el.muted=true;}catch(e){}});`
	}

	dialer := websocket.Dialer{HandshakeTimeout: 600 * time.Millisecond}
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
		_ = conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
		_ = conn.WriteJSON(payload)
		_ = conn.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
		_, _, _ = conn.ReadMessage()
		_ = conn.Close()
	}
}

// setProcessTreeWindowsVisibility 隐藏或秒开恢复视频进程树的顶级窗口
func setProcessTreeWindowsVisibility(rootPID uint32, show bool, x, y, w, h int) bool {
	targetPIDs := getProcessTreePIDs(rootPID)
	if len(targetPIDs) == 0 {
		return false
	}
	pidSet := make(map[uint32]bool, len(targetPIDs))
	for _, p := range targetPIDs {
		pidSet[p] = true
	}

	touched := false
	cb := syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if !pidSet[pid] {
			return 1
		}
		// 仅操作顶层主窗口（排除无标题系统消息窗与子窗）
		parent, _, _ := procGetParentWin32.Call(hwnd)
		if parent != 0 {
			return 1
		}
		style, _, _ := procGetWindowLongW.Call(hwnd, ^uintptr(15)) // GWL_STYLE = -16
		const wsCaption = 0x00C00000
		if (style & wsCaption) == 0 {
			return 1
		}

		touched = true
		if show {
			procShowWindowWin32.Call(hwnd, swShowWindow)
			procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpShowWin)
		} else {
			procSetWindowPos.Call(hwnd, hwndNoTop, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoAct)
			procShowWindowWin32.Call(hwnd, swHideWindow)
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return touched
}
