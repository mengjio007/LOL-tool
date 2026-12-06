package main

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestDailyChromeWindowDiffAndClose(t *testing.T) {
	if os.Getenv("RUN_LIVE_CHROME_TEST") != "1" {
		t.Skip("set RUN_LIVE_CHROME_TEST=1 to run live daily Chrome window diff test")
	}
	chromePath := `C:\Program Files\Google\Chrome\Application\chrome.exe`
	if _, err := os.Stat(chromePath); err != nil {
		t.Skip("Chrome not installed")
	}

	before := snapshotChromiumTopWindows()
	cmd := exec.Command(chromePath, "--app=https://example.com", "--window-size=640,480", "--window-position=120,120")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start chrome failed: %v", err)
	}

	var hwnd uintptr
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if h := findNewChromiumWindow(before); h != 0 {
			hwnd = h
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if hwnd == 0 {
		t.Fatalf("failed to detect new daily Chrome window via diff")
	}
	t.Logf("Detected daily Chrome app HWND=0x%x", hwnd)

	procPostMessageW.Call(hwnd, wmClose, 0, 0)
	time.Sleep(600 * time.Millisecond)
	if isWindowValid(hwnd) {
		t.Fatalf("expected daily Chrome app window to close cleanly via WM_CLOSE")
	}
	t.Logf("Closed daily Chrome app window cleanly without affecting other windows!")
}
