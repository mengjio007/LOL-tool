package livetranslate

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

const (
	asrPort = 18995
	llmPort = 18996
)

type asrEvent struct {
	Type      string `json:"type"`
	Text      string `json:"text"`
	LatencyMs int    `json:"latencyMs"`
	Error     string `json:"error"`
}

type translateJob struct {
	text      string
	wav       []byte
	asrLatMs  int
	isAudio   bool
}

// Manager orchestrates capture, local ASR/LLM processes, cloud APIs, and the native subtitle HUD.
type Manager struct {
	mu            sync.Mutex
	cb            Callbacks
	cfg           Config
	running       bool
	installing    bool
	lastError     string
	lastLatencyMs int
	filteredCount int
	backendLabel  string
	nextID        atomic.Int64

	capture    *LoopbackCapture
	segmenter  *SpeechSegmenter
	translator *Translator
	hud        *SubtitleHUD

	asrCmd       *exec.Cmd
	llamaCmd     *exec.Cmd
	llamaGGUF    string
	llamaLogFile *os.File
	llamaMu      sync.Mutex
	asrWS        *websocket.Conn
	asrWSMu  sync.Mutex
	stopCh   chan struct{}
	jobCh    chan translateJob

	cachedSizeAt time.Time
	cachedSizeMB float64
}

func NewManager(cb Callbacks) *Manager {
	return &Manager{
		cb:         cb,
		capture:    NewLoopbackCapture(),
		segmenter:  NewSpeechSegmenter("strict"),
		translator: NewTranslator(),
		hud:        NewSubtitleHUD(),
	}
}

func (m *Manager) report(stage string, percent int, detail string) {
	if percent < 0 {
		percent = 0
	} else if percent > 100 {
		percent = 100
	}
	if m.cb.OnProgress != nil {
		m.cb.OnProgress(InstallProgress{Stage: stage, Percent: percent, Detail: detail})
	}
}

func (m *Manager) setErr(err error) {
	m.mu.Lock()
	if err != nil {
		m.lastError = err.Error()
	} else {
		m.lastError = ""
	}
	m.mu.Unlock()
	m.emitStatus()
}

func (m *Manager) emitStatus() {
	if m.cb.OnStatus != nil {
		m.cb.OnStatus(m.GetStatus())
	}
}

func (m *Manager) ListLocalModels() []LocalModelInfo {
	dir, err := PluginDir()
	if err != nil {
		return nil
	}
	modelsDir := filepath.Join(dir, "models")
	builtins := []LocalModelInfo{
		{
			Key:      "sakura",
			Name:     "Sakura-1.5B (日译中口语专精)",
			FileName: "sakura-1.5b-qwen2.5-v1.0-Q5KS.gguf",
		},
		{
			Key:      "sakura7b",
			Name:     "Sakura-7B (日译中高清·推荐8G+显存)",
			FileName: "sakura-7b-qwen2.5-v1.0-q6k.gguf",
		},
		{
			Key:      "qwen",
			Name:     "Qwen2.5-1.5B (多语通用)",
			FileName: "qwen2.5-1.5b-instruct-q4_k_m.gguf",
		},
	}
	known := map[string]bool{}
	for i := range builtins {
		known[strings.ToLower(builtins[i].FileName)] = true
		p := filepath.Join(modelsDir, builtins[i].FileName)
		if fi, err := os.Stat(p); err == nil && fi.Size() > 100*1024*1024 {
			builtins[i].Installed = true
			builtins[i].SizeMB = float64(fi.Size()) / (1024 * 1024)
		}
	}
	if entries, err := os.ReadDir(modelsDir); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".gguf") {
				continue
			}
			if known[strings.ToLower(e.Name())] {
				continue
			}
			if fi, err := e.Info(); err == nil {
				builtins = append(builtins, LocalModelInfo{
					Key:       e.Name(),
					Name:      strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())),
					FileName:  e.Name(),
					SizeMB:    float64(fi.Size()) / (1024 * 1024),
					Installed: true,
					IsCustom:  true,
				})
			}
		}
	}
	return builtins
}

func (m *Manager) GetStatus() Status {
	dir, _ := PluginDir()
	asrOK := false
	whisperOK := false
	llamaOK := false
	if dir != "" {
		if _, err := os.Stat(filepath.Join(dir, "runtime", "python.exe")); err == nil {
			if _, err2 := os.Stat(filepath.Join(dir, "models", "sensevoice", "model.int8.onnx")); err2 == nil {
				if _, err3 := os.Stat(filepath.Join(dir, "models", "silero_vad.onnx")); err3 == nil {
					asrOK = true
				}
			}
			if fi, err2 := os.Stat(filepath.Join(dir, "models", "whisper-turbo", "model.bin")); err2 == nil && fi.Size() > 100*1024*1024 {
				whisperOK = true
			}
		}
		if _, err := os.Stat(filepath.Join(dir, "llama", "llama-server.exe")); err == nil {
			llamaOK = true
		}
	}
	models := m.ListLocalModels()
	hasGGUF := false
	for _, mod := range models {
		if mod.Installed {
			hasGGUF = true
			break
		}
	}

	m.mu.Lock()
	running := m.running
	installing := m.installing
	activeMode := m.cfg.Mode
	backend := m.backendLabel
	lat := m.lastLatencyMs
	filt := m.filteredCount
	lastErr := m.lastError
	needSize := time.Since(m.cachedSizeAt) > 15*time.Second
	sizeMB := m.cachedSizeMB
	m.mu.Unlock()

	if needSize && dir != "" {
		var total int64
		_ = filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
			if err == nil && !info.IsDir() {
				total += info.Size()
			}
			return nil
		})
		sizeMB = float64(total) / (1024 * 1024)
		m.mu.Lock()
		m.cachedSizeMB = sizeMB
		m.cachedSizeAt = time.Now()
		m.mu.Unlock()
	}

	return Status{
		ASRInstalled:     asrOK,
		WhisperInstalled: whisperOK,
		LlamaInstalled:   llamaOK,
		LLMInstalled:   llamaOK && hasGGUF,
		Running:        running,
		Installing:     installing,
		ActiveMode:     activeMode,
		BackendLabel:   backend,
		PluginDir:      dir,
		InstallSizeMB:  sizeMB,
		LastLatencyMs:  lat,
		FilteredCount:  filt,
		LastError:      lastErr,
		Models:         models,
	}
}

func (m *Manager) PreviewOverlay(cfg Config) {
	sampleOrig := "大丈夫、ゆっくりでいいよ。"
	sampleTrans := "没事，慢慢来就好啦。（可拖动此字幕条调整位置）"
	m.hud.ShowSubtitle(sampleOrig, sampleTrans, cfg)
}

func (m *Manager) UpdateConfig(cfg Config) {
	m.mu.Lock()
	m.cfg = cfg
	ws := m.asrWS
	running := m.running
	m.mu.Unlock()

	m.segmenter.SetFilterLevel(cfg.FilterLevel)
	m.hud.UpdateConfig(cfg)
	if !cfg.ShowOverlay {
		m.hud.Hide()
	}
	if running && ws != nil {
		m.asrWSMu.Lock()
		_ = ws.WriteJSON(map[string]string{
			"lang":   cfg.SourceLang,
			"filter": cfg.FilterLevel,
			"asr":    cfg.LocalASREngine,
		})
		m.asrWSMu.Unlock()
	}
}

func (m *Manager) resolveGGUFPath(modelKey string) string {
	models := m.ListLocalModels()
	dir, _ := PluginDir()
	modelsDir := filepath.Join(dir, "models")
	for _, mod := range models {
		if mod.Installed && (strings.EqualFold(mod.Key, modelKey) || strings.EqualFold(mod.FileName, modelKey)) {
			return filepath.Join(modelsDir, mod.FileName)
		}
	}
	for _, mod := range models {
		if mod.Installed {
			return filepath.Join(modelsDir, mod.FileName)
		}
	}
	return ""
}

func (m *Manager) Start(cfg Config) error {
	m.Stop()

	m.mu.Lock()
	m.cfg = cfg
	m.lastError = ""
	m.filteredCount = 0
	m.lastLatencyMs = 0
	m.mu.Unlock()

	m.translator.ResetContext()
	m.segmenter.SetFilterLevel(cfg.FilterLevel)

	stopCh := make(chan struct{})
	jobCh := make(chan translateJob, 4)
	m.mu.Lock()
	m.stopCh = stopCh
	m.jobCh = jobCh
	m.mu.Unlock()

	st := m.GetStatus()
	switch cfg.Mode {
	case "local":
		if !st.ASRInstalled {
			return fmt.Errorf("请先点击一键安装「纯本地引擎」（缺少 SenseVoice 语音识别）")
		}
		if !st.LLMInstalled {
			return fmt.Errorf("请先点击一键安装「纯本地引擎」（缺少 llama.cpp 或本地翻译模型）")
		}
		gguf := m.resolveGGUFPath(cfg.LocalLLMModel)
		if gguf == "" {
			return fmt.Errorf("未找到可用的本地 .gguf 翻译模型")
		}
		if err := m.startASRSidecar(); err != nil {
			m.setErr(err)
			return err
		}
		if err := m.startLlamaServer(gguf); err != nil {
			m.stopSubprocesses()
			m.setErr(err)
			return err
		}
		m.mu.Lock()
		m.backendLabel = "纯本地离线 · SenseVoice + " + filepath.Base(gguf)
		m.mu.Unlock()
	case "hybrid":
		if !st.ASRInstalled {
			return fmt.Errorf("请先点击一键安装「本地语音识别引擎」")
		}
		if strings.TrimSpace(cfg.CloudAPIBase) == "" || strings.TrimSpace(cfg.CloudModel) == "" {
			return fmt.Errorf("请填写云端翻译 API 地址和模型名称")
		}
		if err := m.startASRSidecar(); err != nil {
			m.setErr(err)
			return err
		}
		m.mu.Lock()
		m.backendLabel = "混合模式 · 本地识别 + " + cfg.CloudModel
		m.mu.Unlock()
	case "cloud":
		if strings.TrimSpace(cfg.CloudAPIBase) == "" || strings.TrimSpace(cfg.CloudModel) == "" {
			return fmt.Errorf("请填写云端 API 地址和模型名称")
		}
		label := "全云端 · " + cfg.CloudModel
		if cfg.CloudASRMode == "whisper_api" {
			label = "全云端 · " + cfg.CloudASRModel + " + " + cfg.CloudModel
		}
		m.mu.Lock()
		m.backendLabel = label
		m.mu.Unlock()
	default:
		return fmt.Errorf("未知翻译模式: %s", cfg.Mode)
	}

	// Start async translation worker (drops stale backlog if >2 queued so subtitles stay real-time!)
	go m.runTranslateWorker(stopCh, jobCh)

	if cfg.Mode == "local" || cfg.Mode == "hybrid" {
		if err := m.connectASRWebSocket(cfg, stopCh, jobCh); err != nil {
			m.stopSubprocesses()
			m.setErr(err)
			return err
		}
	}

	// Start Windows WASAPI Loopback capture
	err := m.capture.Start(func(samples []int16) {
		if cfg.Mode == "local" || cfg.Mode == "hybrid" {
			m.sendPCMToASR(samples)
		} else {
			if seg := m.segmenter.Push(samples); len(seg) > 0 {
				wav := EncodePCM16ToWAV(seg, targetSampleRate)
				m.enqueueJob(jobCh, translateJob{wav: wav, isAudio: true})
			}
		}
	}, func(lvl int) {
		if m.cb.OnLevel != nil {
			m.cb.OnLevel(lvl)
		}
	})
	if err != nil {
		m.Stop()
		m.setErr(err)
		return err
	}

	m.mu.Lock()
	m.running = true
	m.mu.Unlock()
	m.emitStatus()
	return nil
}

func (m *Manager) enqueueJob(ch chan translateJob, job translateJob) {
	select {
	case ch <- job:
	default:
		// Drop oldest pending item to keep subtitle latency tight
		select {
		case <-ch:
		default:
		}
		select {
		case ch <- job:
		default:
		}
	}
}

func (m *Manager) runTranslateWorker(stopCh chan struct{}, jobCh chan translateJob) {
	for {
		select {
		case <-stopCh:
			return
		case job := <-jobCh:
			t0 := time.Now()
			m.mu.Lock()
			cfg := m.cfg
			m.mu.Unlock()

			var (
				orig  string
				trans string
				err   error
			)
			if job.isAudio {
				if cfg.CloudASRMode == "audio_llm" {
					trans, err = m.translator.TranslateAudioLLM(job.wav, cfg)
				} else {
					rawText, asrErr := m.translator.TranscribeCloudWhisper(job.wav, cfg)
					if asrErr != nil {
						err = asrErr
					} else {
						cleaned, filtered := CleanAndFilterText(rawText, cfg.FilterLevel)
						if filtered {
							m.mu.Lock()
							m.filteredCount++
							m.mu.Unlock()
							m.emitStatus()
							continue
						}
						orig = cleaned
						trans, err = m.translator.TranslateText(cleaned, cfg)
					}
				}
			} else {
				orig = job.text
				trans, err = m.translator.TranslateText(job.text, cfg)
				if err != nil && cfg.Mode == "local" && isConnRefusedErr(err) {
					m.mu.Lock()
					gguf := m.llamaGGUF
					m.mu.Unlock()
					if gguf != "" {
						if rerr := m.startLlamaServer(gguf); rerr == nil {
							trans, err = m.translator.TranslateText(job.text, cfg)
						} else {
							err = fmt.Errorf("本地翻译服务意外退出且自动重启失败: %v", rerr)
						}
					}
				}
			}

			if err != nil {
				m.setErr(err)
				continue
			}
			if strings.TrimSpace(trans) == "" {
				m.mu.Lock()
				m.filteredCount++
				m.mu.Unlock()
				m.emitStatus()
				continue
			}

			latMs := job.asrLatMs + int(time.Since(t0).Milliseconds())
			m.mu.Lock()
			m.lastLatencyMs = latMs
			m.lastError = ""
			m.mu.Unlock()

			entry := SubtitleEntry{
				ID:         m.nextID.Add(1),
				Timestamp:  time.Now().Format("15:04:05"),
				Original:   orig,
				Translated: trans,
				LatencyMs:  latMs,
				Mode:       cfg.Mode,
			}
			if m.cb.OnSubtitle != nil {
				m.cb.OnSubtitle(entry)
			}
			if cfg.ShowOverlay {
				m.hud.ShowSubtitle(orig, trans, cfg)
			}
			m.emitStatus()
		}
	}
}

func (m *Manager) sendPCMToASR(samples []int16) {
	m.asrWSMu.Lock()
	ws := m.asrWS
	if ws == nil {
		m.asrWSMu.Unlock()
		return
	}
	buf := make([]byte, len(samples)*2)
	for i, s := range samples {
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(s))
	}
	_ = ws.WriteMessage(websocket.BinaryMessage, buf)
	m.asrWSMu.Unlock()
}

func (m *Manager) connectASRWebSocket(cfg Config, stopCh chan struct{}, jobCh chan translateJob) error {
	asrEngine := cfg.LocalASREngine
	if asrEngine == "" {
		asrEngine = "sensevoice"
	}
	wsURL := fmt.Sprintf("ws://127.0.0.1:%d/ws/asr?lang=%s&filter=%s&asr=%s", asrPort, cfg.SourceLang, cfg.FilterLevel, asrEngine)
	var conn *websocket.Conn
	var err error
	for i := 0; i < 15; i++ {
		conn, _, err = websocket.DefaultDialer.Dial(wsURL, nil)
		if err == nil {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	if err != nil {
		return fmt.Errorf("连接本地语音识别服务失败: %w", err)
	}
	m.asrWSMu.Lock()
	m.asrWS = conn
	m.asrWSMu.Unlock()

	go func() {
		defer func() {
			m.asrWSMu.Lock()
			if m.asrWS == conn {
				m.asrWS = nil
			}
			m.asrWSMu.Unlock()
			_ = conn.Close()
		}()
		for {
			select {
			case <-stopCh:
				return
			default:
			}
			_, msg, rerr := conn.ReadMessage()
			if rerr != nil {
				return
			}
			var ev asrEvent
			if json.Unmarshal(msg, &ev) != nil {
				continue
			}
			switch ev.Type {
			case "filtered":
				m.mu.Lock()
				m.filteredCount++
				m.mu.Unlock()
				m.emitStatus()
			case "utterance":
				if strings.TrimSpace(ev.Text) != "" {
					m.enqueueJob(jobCh, translateJob{text: ev.Text, asrLatMs: ev.LatencyMs})
				}
			case "error":
				m.setErr(fmt.Errorf("%s", ev.Error))
			}
		}
	}()
	return nil
}

func (m *Manager) startASRSidecar() error {
	if m.probeHTTP(fmt.Sprintf("http://127.0.0.1:%d/health", asrPort)) {
		return nil
	}
	dir, err := PluginDir()
	if err != nil {
		return err
	}
	pyExe := filepath.Join(dir, "runtime", "python.exe")
	script := filepath.Join(dir, "engine", "asr_server.py")
	// Always sync embedded latest script
	_ = os.MkdirAll(filepath.Dir(script), 0755)
	_ = os.WriteFile(script, []byte(asrServerPy), 0644)

	cmd := exec.Command(pyExe, script, "--host", "127.0.0.1", "--port", strconv.Itoa(asrPort))
	cmd.Dir = filepath.Dir(script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动本地 ASR 服务失败: %w", err)
	}
	m.mu.Lock()
	m.asrCmd = cmd
	m.mu.Unlock()

	for i := 0; i < 60; i++ {
		if m.probeHTTP(fmt.Sprintf("http://127.0.0.1:%d/health", asrPort)) {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("本地 ASR 服务启动超时（请确认 SenseVoice 模型完整）")
}

func isConnRefusedErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "connectex") || strings.Contains(s, "connection refused") || strings.Contains(s, "actively refused")
}

func readLogTail(path string, maxBytes int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.Size() == 0 {
		return ""
	}
	start := fi.Size() - maxBytes
	if start < 0 {
		start = 0
	}
	buf := make([]byte, fi.Size()-start)
	n, _ := f.ReadAt(buf, start)
	s := strings.TrimSpace(string(buf[:n]))
	if len(s) > 400 {
		s = s[len(s)-400:]
	}
	return s
}

func (m *Manager) startLlamaServer(ggufPath string) error {
	m.llamaMu.Lock()
	defer m.llamaMu.Unlock()

	if m.probeHTTP(fmt.Sprintf("%s/health", localLLMEndpoint)) {
		return nil
	}

	m.mu.Lock()
	oldCmd := m.llamaCmd
	oldLog := m.llamaLogFile
	m.llamaCmd = nil
	m.llamaLogFile = nil
	m.llamaGGUF = ggufPath
	m.mu.Unlock()
	if oldCmd != nil && oldCmd.Process != nil {
		_ = oldCmd.Process.Kill()
	}
	if oldLog != nil {
		_ = oldLog.Close()
	}

	dir, err := PluginDir()
	if err != nil {
		return err
	}
	llamaDir := filepath.Join(dir, "llama")
	llamaExe := filepath.Join(llamaDir, "llama-server.exe")
	logPath := filepath.Join(llamaDir, "llama-server.log")
	logFile, logErr := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)

	threads := runtime.NumCPU() / 2
	if threads < 2 {
		threads = 2
	} else if threads > 4 {
		threads = 4
	}
	batchThreads := runtime.NumCPU()
	if batchThreads > 6 {
		batchThreads = 6
	} else if batchThreads < threads {
		batchThreads = threads
	}
	args := []string{
		"-m", ggufPath,
		"--host", "127.0.0.1",
		"--port", strconv.Itoa(llmPort),
		"-t", strconv.Itoa(threads),
		"-tb", strconv.Itoa(batchThreads),
		"--cache-reuse", "16",
		"-c", "2048",
		"-np", "1",
	}
	// Offload all layers to GPU automatically when CUDA backend DLL is present.
	if _, statErr := os.Stat(filepath.Join(llamaDir, "ggml-cuda.dll")); statErr == nil {
		args = append(args, "-ngl", "99")
	}

	cmd := exec.Command(llamaExe, args...)
	cmd.Dir = llamaDir
	if logErr == nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		if logFile != nil {
			_ = logFile.Close()
		}
		return fmt.Errorf("启动本地翻译模型失败: %w", err)
	}
	exitCh := make(chan error, 1)
	go func() {
		exitCh <- cmd.Wait()
	}()

	m.mu.Lock()
	m.llamaCmd = cmd
	m.llamaLogFile = logFile
	m.mu.Unlock()

	for i := 0; i < 80; i++ {
		if m.probeHTTP(fmt.Sprintf("%s/health", localLLMEndpoint)) {
			return nil
		}
		select {
		case waitErr := <-exitCh:
			tail := readLogTail(logPath, 2048)
			if tail != "" {
				return fmt.Errorf("llama-server 提前退出 (%v): %s", waitErr, tail)
			}
			return fmt.Errorf("llama-server 提前退出 (%v)", waitErr)
		case <-time.After(500 * time.Millisecond):
		}
	}
	tail := readLogTail(logPath, 2048)
	if tail != "" {
		return fmt.Errorf("本地翻译模型加载超时: %s", tail)
	}
	return fmt.Errorf("本地翻译模型加载超时（约需 10~30 秒，请重试）")
}

func (m *Manager) probeHTTP(url string) bool {
	c := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := c.Get(url)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (m *Manager) stopSubprocesses() {
	m.asrWSMu.Lock()
	if m.asrWS != nil {
		_ = m.asrWS.Close()
		m.asrWS = nil
	}
	m.asrWSMu.Unlock()

	m.mu.Lock()
	asrCmd := m.asrCmd
	llamaCmd := m.llamaCmd
	llamaLog := m.llamaLogFile
	m.asrCmd = nil
	m.llamaCmd = nil
	m.llamaLogFile = nil
	m.mu.Unlock()

	if asrCmd != nil && asrCmd.Process != nil {
		_ = asrCmd.Process.Kill()
	}
	if llamaCmd != nil && llamaCmd.Process != nil {
		_ = llamaCmd.Process.Kill()
	}
	if llamaLog != nil {
		_ = llamaLog.Close()
	}
}

func (m *Manager) Stop() {
	m.capture.Stop()

	m.mu.Lock()
	stopCh := m.stopCh
	m.stopCh = nil
	m.running = false
	m.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	m.stopSubprocesses()
	m.hud.Hide()
	m.emitStatus()
}

func (m *Manager) Uninstall() error {
	m.Stop()
	dir, err := PluginDir()
	if err != nil {
		return err
	}
	_ = os.RemoveAll(dir)
	m.mu.Lock()
	m.cachedSizeAt = time.Time{}
	m.cachedSizeMB = 0
	m.mu.Unlock()
	m.emitStatus()
	return nil
}
