package vbcable

import (
	"encoding/binary"
	"fmt"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/gorilla/websocket"
)

type waveInCapsW struct {
	Mid           uint16
	Pid           uint16
	DriverVersion uint32
	Pname         [32]uint16
	Formats       uint32
	Channels      uint16
	Reserved1     uint16
}

func TestVBCableLoopback(t *testing.T) {
	devs := ListWaveOutDevices()
	t.Logf("Found %d waveOut devices:", len(devs))
	for _, d := range devs {
		t.Logf("  out[%d] %s", d.ID, d.Name)
	}
	outID, outName := FindVBCableDeviceID()
	t.Logf("VB-Cable out match: id=%d name=%q", outID, outName)
	if outID < 0 {
		t.Skip("VB-Cable not installed")
	}

	procWaveInGetNumDevs := winmm.NewProc("waveInGetNumDevs")
	procWaveInGetDevCaps := winmm.NewProc("waveInGetDevCapsW")
	procWaveInOpen := winmm.NewProc("waveInOpen")
	procWaveInPrepare := winmm.NewProc("waveInPrepareHeader")
	procWaveInUnprepare := winmm.NewProc("waveInUnprepareHeader")
	procWaveInAddBuffer := winmm.NewProc("waveInAddBuffer")
	procWaveInStart := winmm.NewProc("waveInStart")
	procWaveInStop := winmm.NewProc("waveInStop")
	procWaveInClose := winmm.NewProc("waveInClose")

	nIn, _, _ := procWaveInGetNumDevs.Call()
	inID := -1
	for i := 0; i < int(nIn); i++ {
		var caps waveInCapsW
		if r, _, _ := procWaveInGetDevCaps.Call(uintptr(i), uintptr(unsafe.Pointer(&caps)), unsafe.Sizeof(caps)); r == 0 {
			name := syscall.UTF16ToString(caps.Pname[:])
			t.Logf("  in[%d] %s", i, name)
			if strings.Contains(strings.ToLower(name), "cable output") {
				inID = i
			}
		}
	}
	if inID < 0 {
		t.Fatalf("CABLE Output waveIn device not found")
	}

	wf := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       1,
		SamplesPerSec:  48000,
		BitsPerSample:  16,
		BlockAlign:     2,
		AvgBytesPerSec: 48000 * 2,
	}
	var hIn uintptr
	if r, _, _ := procWaveInOpen.Call(uintptr(unsafe.Pointer(&hIn)), uintptr(inID), uintptr(unsafe.Pointer(&wf)), 0, 0, 0); r != 0 {
		t.Fatalf("waveInOpen failed: %d", r)
	}
	defer procWaveInClose.Call(hIn)

	recData := make([]byte, 48000*2) // 1 second
	recHdr := waveHdr{
		Data:         uintptr(unsafe.Pointer(&recData[0])),
		BufferLength: uint32(len(recData)),
	}
	if r, _, _ := procWaveInPrepare.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr)); r != 0 {
		t.Fatalf("waveInPrepareHeader failed: %d", r)
	}
	defer procWaveInUnprepare.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr))

	if r, _, _ := procWaveInAddBuffer.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr)); r != 0 {
		t.Fatalf("waveInAddBuffer failed: %d", r)
	}
	if r, _, _ := procWaveInStart.Call(hIn); r != 0 {
		t.Fatalf("waveInStart failed: %d", r)
	}
	defer procWaveInStop.Call(hIn)

	p, err := NewWaveOutPlayer(outID, 48000)
	if err != nil {
		t.Fatalf("NewWaveOutPlayer failed: %v", err)
	}
	defer p.Close()

	// Stream 600ms of 440Hz sine wave in 20ms chunks
	chunk := make([]byte, 960*2)
	for c := 0; c < 30; c++ {
		for i := 0; i < 960; i++ {
			sampleIdx := c*960 + i
			v := int16(math.Sin(2*math.Pi*440*float64(sampleIdx)/48000) * 16000)
			binary.LittleEndian.PutUint16(chunk[i*2:], uint16(v))
		}
		if err := p.WritePCM(chunk); err != nil {
			t.Fatalf("WritePCM failed at chunk %d: %v", c, err)
		}
		time.Sleep(18 * time.Millisecond)
	}

	time.Sleep(450 * time.Millisecond)
	procWaveInStop.Call(hIn)

	var maxAbs int16
	var sumSq float64
	nSamples := int(recHdr.BytesRecorded) / 2
	for i := 0; i < nSamples; i++ {
		s := int16(binary.LittleEndian.Uint16(recData[i*2:]))
		if s < 0 {
			if -s > maxAbs {
				maxAbs = -s
			}
		} else if s > maxAbs {
			maxAbs = s
		}
		sumSq += float64(s) * float64(s)
	}
	rms := 0.0
	if nSamples > 0 {
		rms = math.Sqrt(sumSq / float64(nSamples))
	}
	t.Logf("Loopback captured %d samples (%d bytes): maxAbs=%d rms=%.1f", nSamples, recHdr.BytesRecorded, maxAbs, rms)
	if maxAbs < 500 {
		t.Fatalf("VB-Cable loopback produced SILENCE (maxAbs=%d)! Either VB-Cable needs reboot, is muted, or waveOut is not reaching CABLE Output.", maxAbs)
	}
}

// TestWebSocketBridgeToVBCableLoopback verifies the EXACT production path:
// WebSocket binary 1024-sample Int16 PCM -> StartPCMBridge() -> WaveOutPlayer -> CABLE Input -> CABLE Output (waveIn)
func TestWebSocketBridgeToVBCableLoopback(t *testing.T) {
	outID, _ := FindVBCableDeviceID()
	if outID < 0 {
		t.Skip("VB-Cable not installed")
	}

	wsURL, err := StartPCMBridge()
	if err != nil {
		t.Fatalf("StartPCMBridge failed: %v", err)
	}
	t.Logf("Bridge listening at %s", wsURL)

	procWaveInGetNumDevs := winmm.NewProc("waveInGetNumDevs")
	procWaveInGetDevCaps := winmm.NewProc("waveInGetDevCapsW")
	procWaveInOpen := winmm.NewProc("waveInOpen")
	procWaveInPrepare := winmm.NewProc("waveInPrepareHeader")
	procWaveInUnprepare := winmm.NewProc("waveInUnprepareHeader")
	procWaveInAddBuffer := winmm.NewProc("waveInAddBuffer")
	procWaveInStart := winmm.NewProc("waveInStart")
	procWaveInStop := winmm.NewProc("waveInStop")
	procWaveInClose := winmm.NewProc("waveInClose")

	nIn, _, _ := procWaveInGetNumDevs.Call()
	inID := -1
	for i := 0; i < int(nIn); i++ {
		var caps waveInCapsW
		if r, _, _ := procWaveInGetDevCaps.Call(uintptr(i), uintptr(unsafe.Pointer(&caps)), unsafe.Sizeof(caps)); r == 0 {
			if strings.Contains(strings.ToLower(syscall.UTF16ToString(caps.Pname[:])), "cable output") {
				inID = i
			}
		}
	}
	if inID < 0 {
		t.Fatalf("CABLE Output waveIn device not found")
	}

	wf := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       1,
		SamplesPerSec:  48000,
		BitsPerSample:  16,
		BlockAlign:     2,
		AvgBytesPerSec: 48000 * 2,
	}
	var hIn uintptr
	if r, _, _ := procWaveInOpen.Call(uintptr(unsafe.Pointer(&hIn)), uintptr(inID), uintptr(unsafe.Pointer(&wf)), 0, 0, 0); r != 0 {
		t.Fatalf("waveInOpen failed: %d", r)
	}
	defer procWaveInClose.Call(hIn)

	recData := make([]byte, 48000*2)
	recHdr := waveHdr{
		Data:         uintptr(unsafe.Pointer(&recData[0])),
		BufferLength: uint32(len(recData)),
	}
	if r, _, _ := procWaveInPrepare.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr)); r != 0 {
		t.Fatalf("waveInPrepareHeader failed: %d", r)
	}
	defer procWaveInUnprepare.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr))
	if r, _, _ := procWaveInAddBuffer.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr)); r != 0 {
		t.Fatalf("waveInAddBuffer failed: %d", r)
	}
	if r, _, _ := procWaveInStart.Call(hIn); r != 0 {
		t.Fatalf("waveInStart failed: %d", r)
	}
	defer procWaveInStop.Call(hIn)

	conn, _, err := websocket.DefaultDialer.Dial(fmt.Sprintf("%s?rate=48000", wsURL), nil)
	if err != nil {
		t.Fatalf("WebSocket dial failed: %v", err)
	}
	defer conn.Close()

	// Send 30 chunks of 1024-sample Int16 PCM (exact ScriptProcessorNode frame size = 21.3ms)
	chunk := make([]byte, 1024*2)
	for c := 0; c < 30; c++ {
		for i := 0; i < 1024; i++ {
			idx := c*1024 + i
			v := int16(math.Sin(2*math.Pi*520*float64(idx)/48000) * 18000)
			binary.LittleEndian.PutUint16(chunk[i*2:], uint16(v))
		}
		if err := conn.WriteMessage(websocket.BinaryMessage, chunk); err != nil {
			t.Fatalf("ws WriteMessage failed at chunk %d: %v", c, err)
		}
		time.Sleep(20 * time.Millisecond)
	}

	st := GetBridgeStats()
	t.Logf("BridgeStats: connected=%v packets=%d peak=%d%% err=%q", st.Connected, st.PacketsWritten, st.PeakPercent, st.LastError)
	if !st.Connected || st.PacketsWritten < 25 || st.PeakPercent < 30 || st.LastError != "" {
		t.Fatalf("unexpected BridgeStats: %+v", st)
	}

	time.Sleep(400 * time.Millisecond)
	procWaveInStop.Call(hIn)

	var maxAbs int16
	var sumSq float64
	nSamples := int(recHdr.BytesRecorded) / 2
	for i := 0; i < nSamples; i++ {
		s := int16(binary.LittleEndian.Uint16(recData[i*2:]))
		if s < 0 {
			if -s > maxAbs {
				maxAbs = -s
			}
		} else if s > maxAbs {
			maxAbs = s
		}
		sumSq += float64(s) * float64(s)
	}
	rms := 0.0
	if nSamples > 0 {
		rms = math.Sqrt(sumSq / float64(nSamples))
	}
	t.Logf("WS->VBCable loopback captured %d samples: maxAbs=%d rms=%.1f", nSamples, maxAbs, rms)
	if maxAbs < 2000 || rms < 500 {
		t.Fatalf("WS->VBCable loopback signal too weak: maxAbs=%d rms=%.1f", maxAbs, rms)
	}
}

// TestChromiumWebAudioToVBCableE2E launches real Edge/Chromium headless with the EXACT
// Web Audio graph used in VoiceChangerEngine (masterGain -> analyser -> ScriptProcessorNode(1024,1,1) -> silentSink(0) -> destination)
// streaming over WebSocket into StartPCMBridge -> WaveOutPlayer -> CABLE Input -> CABLE Output (waveIn).
func TestChromiumWebAudioToVBCableE2E(t *testing.T) {
	edgePath := `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`
	if _, err := os.Stat(edgePath); err != nil {
		t.Skip("msedge.exe not available")
	}
	outID, _ := FindVBCableDeviceID()
	if outID < 0 {
		t.Skip("VB-Cable not installed")
	}

	wsURL, err := StartPCMBridge()
	if err != nil {
		t.Fatalf("StartPCMBridge failed: %v", err)
	}

	// Serve a minimal test page running the exact ScriptProcessorNode + WebSocket PCM pipeline
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen html server failed: %v", err)
	}
	defer ln.Close()

	html := fmt.Sprintf(`<!doctype html><html><body><script>
(async () => {
  const ctx = new AudioContext({ latencyHint: 'interactive' });
  await ctx.resume();
  const osc = ctx.createOscillator();
  osc.type = 'sine';
  osc.frequency.value = 660;
  const masterGain = ctx.createGain();
  masterGain.gain.value = 0.6;
  const analyser = ctx.createAnalyser();
  const pcmScriptNode = ctx.createScriptProcessor(1024, 1, 1);
  const silentSink = ctx.createGain();
  silentSink.gain.value = 0;

  const ws = new WebSocket('%s?rate=' + Math.round(ctx.sampleRate || 48000));
  ws.binaryType = 'arraybuffer';

  pcmScriptNode.onaudioprocess = (ev) => {
    const out = ev.outputBuffer.getChannelData(0);
    out.fill(0);
    if (ws.readyState !== WebSocket.OPEN) return;
    const input = ev.inputBuffer.getChannelData(0);
    const pcm = new Int16Array(input.length);
    for (let i = 0; i < input.length; i++) {
      let s = input[i];
      if (s > 1) s = 1;
      else if (s < -1) s = -1;
      pcm[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
    }
    ws.send(pcm.buffer);
  };

  osc.connect(masterGain);
  masterGain.connect(analyser);
  analyser.connect(pcmScriptNode);
  pcmScriptNode.connect(silentSink);
  silentSink.connect(ctx.destination);
  osc.start();
})();
</script></body></html>`, wsURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(html))
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	// Start waveIn capture on CABLE Output
	procWaveInGetNumDevs := winmm.NewProc("waveInGetNumDevs")
	procWaveInGetDevCaps := winmm.NewProc("waveInGetDevCapsW")
	procWaveInOpen := winmm.NewProc("waveInOpen")
	procWaveInPrepare := winmm.NewProc("waveInPrepareHeader")
	procWaveInUnprepare := winmm.NewProc("waveInUnprepareHeader")
	procWaveInAddBuffer := winmm.NewProc("waveInAddBuffer")
	procWaveInStart := winmm.NewProc("waveInStart")
	procWaveInStop := winmm.NewProc("waveInStop")
	procWaveInClose := winmm.NewProc("waveInClose")

	nIn, _, _ := procWaveInGetNumDevs.Call()
	inID := -1
	for i := 0; i < int(nIn); i++ {
		var caps waveInCapsW
		if r, _, _ := procWaveInGetDevCaps.Call(uintptr(i), uintptr(unsafe.Pointer(&caps)), unsafe.Sizeof(caps)); r == 0 {
			if strings.Contains(strings.ToLower(syscall.UTF16ToString(caps.Pname[:])), "cable output") {
				inID = i
			}
		}
	}
	if inID < 0 {
		t.Fatalf("CABLE Output waveIn device not found")
	}

	wf := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       1,
		SamplesPerSec:  48000,
		BitsPerSample:  16,
		BlockAlign:     2,
		AvgBytesPerSec: 48000 * 2,
	}
	var hIn uintptr
	if r, _, _ := procWaveInOpen.Call(uintptr(unsafe.Pointer(&hIn)), uintptr(inID), uintptr(unsafe.Pointer(&wf)), 0, 0, 0); r != 0 {
		t.Fatalf("waveInOpen failed: %d", r)
	}
	defer procWaveInClose.Call(hIn)

	recData := make([]byte, 48000*2*3) // 3 seconds
	recHdr := waveHdr{
		Data:         uintptr(unsafe.Pointer(&recData[0])),
		BufferLength: uint32(len(recData)),
	}
	if r, _, _ := procWaveInPrepare.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr)); r != 0 {
		t.Fatalf("waveInPrepareHeader failed: %d", r)
	}
	defer procWaveInUnprepare.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr))
	if r, _, _ := procWaveInAddBuffer.Call(hIn, uintptr(unsafe.Pointer(&recHdr)), unsafe.Sizeof(recHdr)); r != 0 {
		t.Fatalf("waveInAddBuffer failed: %d", r)
	}
	if r, _, _ := procWaveInStart.Call(hIn); r != 0 {
		t.Fatalf("waveInStart failed: %d", r)
	}
	defer procWaveInStop.Call(hIn)

	startPkts := GetBridgeStats().PacketsWritten
	pageURL := fmt.Sprintf("http://%s/", ln.Addr().String())
	cmd := exec.Command(edgePath,
		"--headless=new",
		"--autoplay-policy=no-user-gesture-required",
		"--disable-gpu",
		"--no-first-run",
		pageURL,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start headless edge: %v", err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()

	time.Sleep(2500 * time.Millisecond)
	procWaveInStop.Call(hIn)

	st := GetBridgeStats()
	deltaPkts := st.PacketsWritten - startPkts
	t.Logf("Chromium E2E BridgeStats: connected=%v deltaPackets=%d peak=%d%% err=%q", st.Connected, deltaPkts, st.PeakPercent, st.LastError)

	var maxAbs int16
	var sumSq float64
	nSamples := int(recHdr.BytesRecorded) / 2
	for i := 0; i < nSamples; i++ {
		s := int16(binary.LittleEndian.Uint16(recData[i*2:]))
		if s < 0 {
			if -s > maxAbs {
				maxAbs = -s
			}
		} else if s > maxAbs {
			maxAbs = s
		}
		sumSq += float64(s) * float64(s)
	}
	rms := 0.0
	if nSamples > 0 {
		rms = math.Sqrt(sumSq / float64(nSamples))
	}
	t.Logf("Chromium E2E CABLE Output captured %d samples: maxAbs=%d rms=%.1f", nSamples, maxAbs, rms)
	if deltaPkts < 15 {
		t.Fatalf("Chromium Web Audio did not stream enough PCM packets: deltaPkts=%d", deltaPkts)
	}
	if maxAbs < 2000 || rms < 500 {
		t.Fatalf("Chromium E2E CABLE Output signal too weak: maxAbs=%d rms=%.1f", maxAbs, rms)
	}
}
