package vbcable

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	bridgeMu   sync.Mutex
	bridgeURL  string
	bridgeOnce bool
	wsUpgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

// StartPCMBridge starts a localhost-only WebSocket server that streams raw 16-bit mono PCM
// directly into Windows winmm.dll waveOut (CABLE Input), bypassing WebView2 setSinkId limitations.
func StartPCMBridge() (string, error) {
	bridgeMu.Lock()
	defer bridgeMu.Unlock()

	if bridgeOnce && bridgeURL != "" {
		return bridgeURL, nil
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", fmt.Errorf("启动本地音频桥接失败: %w", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/pcm", handlePCMWebSocket)

	go func() {
		_ = http.Serve(ln, mux)
	}()

	bridgeURL = fmt.Sprintf("ws://%s/pcm", ln.Addr().String())
	bridgeOnce = true
	return bridgeURL, nil
}

func handlePCMWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	q := r.URL.Query()
	rate := uint32(48000)
	if rs := q.Get("rate"); rs != "" {
		if v, err := strconv.Atoi(rs); err == nil && v >= 8000 && v <= 96000 {
			rate = uint32(v)
		}
	}

	devID := -1
	if ds := q.Get("dev"); ds != "" {
		if v, err := strconv.Atoi(ds); err == nil {
			devID = v
		}
	}
	if devID < 0 {
		devID, _ = FindVBCableDeviceID()
	}
	if devID < 0 {
		return
	}

	player, err := NewWaveOutPlayer(devID, rate)
	if err != nil {
		return
	}
	defer player.Close()

	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if msgType == websocket.BinaryMessage && len(data) > 0 {
			_ = player.WritePCM(data)
		}
	}
}
