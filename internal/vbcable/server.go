package vbcable

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/gorilla/websocket"
)

type BridgeStats struct {
	Connected      bool   `json:"connected"`
	PacketsWritten uint64 `json:"packetsWritten"`
	PeakPercent    int    `json:"peakPercent"`
	LastError      string `json:"lastError"`
}

var (
	bridgeMu   sync.Mutex
	bridgeURL  string
	bridgeOnce bool
	wsUpgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	activeConns    int32
	packetsWritten uint64
	lastPeakPct    int32
	lastErrMu      sync.Mutex
	lastErrMsg     string
)

func setLastErr(err error) {
	lastErrMu.Lock()
	defer lastErrMu.Unlock()
	if err == nil {
		lastErrMsg = ""
	} else {
		lastErrMsg = err.Error()
	}
}

func GetBridgeStats() BridgeStats {
	lastErrMu.Lock()
	errStr := lastErrMsg
	lastErrMu.Unlock()
	return BridgeStats{
		Connected:      atomic.LoadInt32(&activeConns) > 0,
		PacketsWritten: atomic.LoadUint64(&packetsWritten),
		PeakPercent:    int(atomic.LoadInt32(&lastPeakPct)),
		LastError:      errStr,
	}
}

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
		setLastErr(err)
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
		setLastErr(fmt.Errorf("未找到 CABLE Input 设备"))
		return
	}

	player, err := NewWaveOutPlayer(devID, rate)
	if err != nil {
		setLastErr(err)
		return
	}
	defer player.Close()

	setLastErr(nil)
	atomic.AddInt32(&activeConns, 1)
	defer func() {
		atomic.AddInt32(&activeConns, -1)
		atomic.StoreInt32(&lastPeakPct, 0)
	}()

	for {
		msgType, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if msgType == websocket.BinaryMessage && len(data) >= 2 {
			var maxAbs int32
			for i := 0; i+1 < len(data); i += 2 {
				s := int32(int16(binary.LittleEndian.Uint16(data[i:])))
				if s < 0 {
					s = -s
				}
				if s > maxAbs {
					maxAbs = s
				}
			}
			pct := int32(maxAbs * 100 / 32767)
			if pct > 100 {
				pct = 100
			}
			atomic.StoreInt32(&lastPeakPct, pct)
			if err := player.WritePCM(data); err != nil {
				setLastErr(err)
			} else {
				atomic.AddUint64(&packetsWritten, 1)
			}
		}
	}
}
