package main

import (
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestLiveChromePauseHideAndResume(t *testing.T) {
	if os.Getenv("RUN_LIVE_CHROME_TEST") != "1" {
		t.Skip("set RUN_LIVE_CHROME_TEST=1 to run live Chrome window test")
	}
	chromePath := `C:\Program Files\Google\Chrome\Application\chrome.exe`
	if _, err := os.Stat(chromePath); err != nil {
		t.Skip("Chrome not installed at default path")
	}

	profileDir := t.TempDir()
	port := allocateFreeLocalPort()
	if port <= 0 {
		t.Fatal("failed to allocate free local port")
	}

	cmd := exec.Command(chromePath,
		"--app=https://example.com",
		fmt.Sprintf("--user-data-dir=%s", profileDir),
		"--window-size=640,480",
		"--window-position=120,120",
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--remote-allow-origins=*",
		"--no-first-run",
		"--no-default-browser-check",
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start chrome failed: %v", err)
	}
	pid := uint32(cmd.Process.Pid)
	defer func() {
		killProcessTreePIDs(getProcessTreePIDs(pid))
	}()

	// 1. 等待真正的 Chrome 主窗口出现
	var hwnd uintptr
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		wins := findChromeAppWindowsByPID(pid)
		if len(wins) > 0 && isWindowVisibleWin32(wins[0]) {
			hwnd = wins[0]
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if hwnd == 0 {
		t.Fatalf("failed to find visible Chrome_WidgetWin_1 main window for pid %d", pid)
	}
	t.Logf("Found main Chrome HWND=0x%x visible=%v", hwnd, isWindowVisibleWin32(hwnd))

	// 2. 测试隐藏 + CDP 暂停
	h2, ok := setVideoWindowVisibility(hwnd, pid, false, 0, 0, 0, 0)
	if !ok {
		t.Fatalf("setVideoWindowVisibility(hide) failed")
	}
	if isWindowVisibleWin32(h2) {
		t.Fatalf("expected window to be hidden after SW_HIDE, still visible!")
	}
	if !cdpEvalMedia(port, true) {
		t.Fatalf("expected cdpEvalMedia(pause=true) to succeed on port %d", port)
	}
	t.Logf("Hide + CDP pause verified! visible=%v", isWindowVisibleWin32(h2))

	// 3. 测试秒开恢复 + CDP 续播
	h3, ok := setVideoWindowVisibility(h2, pid, true, 120, 120, 640, 480)
	if !ok || h3 != hwnd {
		t.Fatalf("expected same HWND on resume, got 0x%x (ok=%v)", h3, ok)
	}
	if !isWindowVisibleWin32(h3) {
		t.Fatalf("expected window to be visible after SW_SHOW")
	}
	if !cdpEvalMedia(port, false) {
		t.Fatalf("expected cdpEvalMedia(pause=false) to succeed")
	}
	t.Logf("Resume + CDP play verified! visible=%v sameHWND=%v", isWindowVisibleWin32(h3), h3 == hwnd)
}
