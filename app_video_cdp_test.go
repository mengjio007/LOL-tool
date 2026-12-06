package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func evalCDPString(port int, expr string) string {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/json", port))
	if err != nil {
		return "ERR:" + err.Error()
	}
	defer resp.Body.Close()
	var targets []struct {
		Type                 string `json:"type"`
		WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&targets)
	for _, t := range targets {
		if t.Type != "page" || t.WebSocketDebuggerURL == "" {
			continue
		}
		conn, _, err := websocket.DefaultDialer.Dial(t.WebSocketDebuggerURL, nil)
		if err != nil {
			continue
		}
		defer conn.Close()
		_ = conn.WriteJSON(map[string]interface{}{
			"id": 1, "method": "Runtime.evaluate",
			"params": map[string]interface{}{"expression": expr, "returnByValue": true},
		})
		var res struct {
			Result struct {
				Result struct {
					Value interface{} `json:"value"`
				} `json:"result"`
			} `json:"result"`
		}
		_ = conn.ReadJSON(&res)
		return fmt.Sprintf("%v", res.Result.Result.Value)
	}
	return "NO_TARGET"
}

func TestDiagnoseDouyinRecommendClick(t *testing.T) {
	if os.Getenv("RUN_DOUYIN_DIAG") != "1" {
		t.Skip("diag only")
	}
	chromePath := `C:\Program Files\Google\Chrome\Application\chrome.exe`
	dir := t.TempDir()
	port := 59944
	before := snapshotChromiumTopWindows()
	// 先打开默认落精选的 douyin.com 首页，验证 clickDouyinRecommendTab 能自动把它切到 ?recommend=1
	cmd := exec.Command(chromePath,
		"--app=https://www.douyin.com/jingxuan",
		fmt.Sprintf("--user-data-dir=%s", dir),
		"--window-size=1080,820",
		"--window-position=120,120",
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--remote-allow-origins=*",
		"--no-first-run",
		"--no-default-browser-check",
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := uint32(cmd.Process.Pid)
	defer killProcessTreePIDs(getProcessTreePIDs(pid))

	var hwnd uintptr
	for i := 0; i < 40; i++ {
		if h := findNewChromiumWindow(before); h != 0 {
			hwnd = h
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	t.Logf("HWND=0x%x", hwnd)
	time.Sleep(4 * time.Second)

	info := evalCDPString(port, `(() => {
		const names = ['精选', '推荐', 'AI抖音'];
		const out = {url: location.href, dpr: window.devicePixelRatio};
		for (const n of names) {
			const el = [...document.querySelectorAll('a, div, span')].find(e => e.childElementCount === 0 && e.textContent && e.textContent.trim() === n);
			if (el) {
				const r = el.getBoundingClientRect();
				out[n] = {x: Math.round(r.left+r.width/2), top: Math.round(r.top), bot: Math.round(r.bottom)};
			}
		}
		return JSON.stringify(out);
	})()`)
	t.Logf("RECTS: %s", info)

	clickDouyinRecommendTab(hwnd, 1080)
	time.Sleep(1500 * time.Millisecond)
	after := evalCDPString(port, `location.href`)
	t.Logf("AFTER clickDouyinRecommendTab: %s", after)
	if after != "https://www.douyin.com/?recommend=1" {
		t.Fatalf("expected https://www.douyin.com/?recommend=1, got %s", after)
	}
}
