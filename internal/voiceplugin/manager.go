package voiceplugin

import (
	"archive/zip"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

const DefaultSidecarPort = 18990

// RefVoiceClip represents a 3~10s reference audio clip for Papagei-style Zero-Shot voice conversion.
type RefVoiceClip struct {
	Name      string `json:"name"`
	FileName  string `json:"fileName"`
	SizeBytes int64  `json:"sizeBytes"`
}

// PluginStatus describes the installation, hardware, and runtime status of the optional AI Voice Plugin.
type PluginStatus struct {
	Installed         bool           `json:"installed"`
	Running           bool           `json:"running"`
	Installing        bool           `json:"installing"`
	PluginDir         string         `json:"pluginDir"`
	InstallSizeMB     float64        `json:"installSizeMb"`
	EndpointURL       string         `json:"endpointUrl"`
	Backend           string         `json:"backend"`
	GPUName           string         `json:"gpuName"`
	HasNvidia         bool           `json:"hasNvidia"`
	RecommendedDevice string         `json:"recommendedDevice"` // cuda / dml / cpu
	PythonFound       bool           `json:"pythonFound"`
	PythonPath        string         `json:"pythonPath"`
	RefVoices         []RefVoiceClip `json:"refVoices"`
	LastError         string         `json:"lastError"`
}

// InstallProgress is emitted to the frontend during on-demand plugin download/installation.
type InstallProgress struct {
	Stage   string `json:"stage"`
	Percent int    `json:"percent"`
	Detail  string `json:"detail"`
}

// Manager manages the optional AI Voice Plugin lifecycle without bloating the core executable.
type Manager struct {
	mu           sync.Mutex
	cmd          *exec.Cmd
	installing   bool
	lastError    string
	customURL    string
	port         int
	emitProgress func(InstallProgress)

	hwOnce         sync.Once
	cachedGPU      string
	cachedHasNV    bool
	cachedRecDev   string
	cachedSysPy    string
	cachedPyFound  bool
	cachedSizeMB   float64
	cachedSizeAt   time.Time
}

func NewManager(onProgress func(InstallProgress)) *Manager {
	return &Manager{
		port:         DefaultSidecarPort,
		emitProgress: onProgress,
	}
}

func (m *Manager) report(stage string, pct int, detail string) {
	if m.emitProgress != nil {
		m.emitProgress(InstallProgress{Stage: stage, Percent: pct, Detail: detail})
	}
}

// PluginDir returns %APPDATA%\lol-helper\plugins\ai-voice
func PluginDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "lol-helper", "plugins", "ai-voice"), nil
}

// VoicesDir returns %APPDATA%\lol-helper\plugins\ai-voice\voices
func VoicesDir() (string, error) {
	dir, err := PluginDir()
	if err != nil {
		return "", err
	}
	vdir := filepath.Join(dir, "voices")
	if err := os.MkdirAll(vdir, 0755); err != nil {
		return "", err
	}
	return vdir, nil
}

// DetectGPU probes Windows display adapters to determine if CUDA / DirectML acceleration is available.
func DetectGPU() (gpuName string, hasNvidia bool, recommended string) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`(Get-CimInstance Win32_VideoController | Select-Object -ExpandProperty Name) -join '; '`)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return "未知显卡", false, "cpu"
	}
	name := strings.TrimSpace(string(out))
	low := strings.ToLower(name)
	if strings.Contains(low, "nvidia") || strings.Contains(low, "geforce") || strings.Contains(low, "rtx") || strings.Contains(low, "gtx") {
		return name, true, "cuda"
	}
	if strings.Contains(low, "radeon") || strings.Contains(low, "amd") || strings.Contains(low, "arc") {
		return name, false, "dml"
	}
	return name, false, "cpu"
}

func findSystemPython() (string, bool) {
	candidates := []string{"python", "python3", "py"}
	for _, c := range candidates {
		p, err := exec.LookPath(c)
		if err != nil {
			continue
		}
		// Skip Windows 11 Microsoft Store fake stub (exits with 9009)
		if strings.Contains(strings.ToLower(p), "windowsapps") {
			continue
		}
		chk := exec.Command(p, "--version")
		chk.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if out, err := chk.CombinedOutput(); err == nil && strings.Contains(strings.ToLower(string(out)), "python 3.") {
			return p, true
		}
	}
	return "", false
}

func dirSizeMB(root string) float64 {
	var total int64
	_ = filepath.Walk(root, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info != nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return float64(total) / (1024.0 * 1024.0)
}

func (m *Manager) pluginPythonExe(pluginDir string) string {
	candidates := []string{
		filepath.Join(pluginDir, "venv", "Scripts", "python.exe"),
		filepath.Join(pluginDir, "runtime", "python.exe"),
		filepath.Join(pluginDir, "python", "python.exe"),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

func (m *Manager) serverScriptPath(pluginDir string) string {
	return filepath.Join(pluginDir, "engine", "ai_voice_server.py")
}

func (m *Manager) endpointBase() string {
	m.mu.Lock()
	custom := strings.TrimRight(strings.TrimSpace(m.customURL), "/")
	port := m.port
	m.mu.Unlock()
	if custom != "" {
		return custom
	}
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

func (m *Manager) probeHealth() (bool, string) {
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(m.endpointBase() + "/health")
	if err != nil {
		return false, ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, ""
	}
	var payload struct {
		OK      bool   `json:"ok"`
		Backend string `json:"backend"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, ""
	}
	return payload.OK, payload.Backend
}

func (m *Manager) isInstalling() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.installing
}

// GetStatus returns full hardware, install, and runtime status of the optional AI Voice Plugin.
func (m *Manager) GetStatus() PluginStatus {
	dir, _ := PluginDir()
	m.hwOnce.Do(func() {
		m.cachedGPU, m.cachedHasNV, m.cachedRecDev = DetectGPU()
		m.cachedSysPy, m.cachedPyFound = findSystemPython()
	})
	gpu, hasNV, rec := m.cachedGPU, m.cachedHasNV, m.cachedRecDev
	sysPy, pyFound := m.cachedSysPy, m.cachedPyFound
	voices, _ := m.ListRefVoices()

	installed := false
	if dir != "" && !m.isInstalling() {
		_, scriptErr := os.Stat(m.serverScriptPath(dir))
		_, markerErr := os.Stat(filepath.Join(dir, ".installed"))
		pyExe := m.pluginPythonExe(dir)
		installed = scriptErr == nil && markerErr == nil && pyExe != ""
	}

	running, backend := m.probeHealth()

	m.mu.Lock()
	installing := m.installing
	lastErr := m.lastError
	sizeMB := m.cachedSizeMB
	needSizeRefresh := installed && (sizeMB <= 0 || time.Since(m.cachedSizeAt) > 60*time.Second)
	m.mu.Unlock()

	if needSizeRefresh {
		computed := dirSizeMB(dir)
		m.mu.Lock()
		m.cachedSizeMB = computed
		m.cachedSizeAt = time.Now()
		sizeMB = computed
		m.mu.Unlock()
	} else if !installed {
		sizeMB = 0
	}

	return PluginStatus{
		Installed:         installed,
		Running:           running,
		Installing:        installing,
		PluginDir:         dir,
		InstallSizeMB:     sizeMB,
		EndpointURL:       m.endpointBase(),
		Backend:           backend,
		GPUName:           gpu,
		HasNvidia:         hasNV,
		RecommendedDevice: rec,
		PythonFound:       pyFound,
		PythonPath:        sysPy,
		RefVoices:         voices,
		LastError:         lastErr,
	}
}

// InstallPlugin installs the optional AI Voice Plugin on demand into %APPDATA%\lol-helper\plugins\ai-voice\.
// If zipSourceURL is non-empty (http/https URL or local .zip path), it downloads/extracts the portable bundle;
// otherwise it bootstraps an isolated Python venv with Tsinghua PyPI mirror.
func (m *Manager) InstallPlugin(zipSourceURL string, installSeedVC bool) error {
	m.mu.Lock()
	if m.installing {
		m.mu.Unlock()
		return fmt.Errorf("插件正在安装中，请稍候")
	}
	m.installing = true
	m.lastError = ""
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		m.installing = false
		m.mu.Unlock()
	}()

	dir, err := PluginDir()
	if err != nil {
		return err
	}
	engineDir := filepath.Join(dir, "engine")
	voicesDir := filepath.Join(dir, "voices")
	if err := os.MkdirAll(engineDir, 0755); err != nil {
		return err
	}
	if err := os.MkdirAll(voicesDir, 0755); err != nil {
		return err
	}

	// Always write the latest sidecar script + requirements
	m.report("准备引擎脚本", 10, "写入本地 AI 语音服务脚本...")
	if err := os.WriteFile(filepath.Join(engineDir, "ai_voice_server.py"), []byte(sidecarServerPy), 0644); err != nil {
		return err
	}
	reqPath := filepath.Join(engineDir, "requirements.txt")
	if err := os.WriteFile(reqPath, []byte(sidecarRequirementsTxt), 0644); err != nil {
		return err
	}

	src := strings.TrimSpace(zipSourceURL)
	if src != "" {
		if err := m.installFromZip(src, dir); err != nil {
			m.setErr(err)
			return err
		}
		m.report("安装完成", 100, "便携版 AI 变声插件已就绪")
		return nil
	}

	// Fetch live mirror list from GitCode config/mirrors.json (auto-fallback to built-in defaults)
	mirrors := LoadMirrorConfig()

	// Choose runtime Python: use verified real system Python venv, OR auto-download 11MB official portable Python 3.11!
	var runtimePy string
	if sysPy, ok := findSystemPython(); ok {
		venvDir := filepath.Join(dir, "venv")
		venvPy := filepath.Join(venvDir, "Scripts", "python.exe")
		if _, err := os.Stat(venvPy); err != nil {
			m.report("创建隔离运行环境", 25, "正在创建独立 Python 虚拟环境...")
			cmd := exec.Command(sysPy, "-m", "venv", venvDir)
			cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
			if out, err := cmd.CombinedOutput(); err != nil {
				wrapped := fmt.Errorf("创建虚拟环境失败: %v (%s)", err, strings.TrimSpace(string(out)))
				m.setErr(wrapped)
				return wrapped
			}
		}
		runtimePy = venvPy
	} else {
		var err error
		runtimePy, err = m.bootstrapPortablePython(filepath.Join(dir, "runtime"), mirrors)
		if err != nil {
			m.setErr(err)
			return err
		}
	}

	if installSeedVC {
		_, hasNV, _ := DetectGPU()
		if hasNV {
			for _, mir := range mirrors.CUDAMirrors {
				m.report("安装 PyTorch CUDA 显卡加速版", 14, fmt.Sprintf("正在通过 %s 下载 PyTorch CUDA（约 2.4 GB）...", mir.Name))
				torchArgs := []string{"-m", "pip", "install", "torch", "torchaudio", "--no-warn-script-location", "--progress-bar", "off", "--index-url", mir.URL}
				if err := m.runPipWithProgress(runtimePy, torchArgs, "安装 PyTorch CUDA 显卡加速版", 15, 55); err == nil {
					break
				}
			}
		} else {
			m.report("安装 PyTorch 神经网络运行库", 14, "正在通过国内高速镜像下载 PyTorch / TorchAudio（CPU 兼容版）...")
			torchArgs := []string{"-m", "pip", "install", "torch", "torchaudio", "--no-warn-script-location", "--progress-bar", "off"}
			_ = m.runPipWithMirrors(runtimePy, torchArgs, mirrors.PyPIMirrors, "安装 PyTorch 神经网络运行库", 15, 55)
		}
	}

	m.report("安装 RVC 实时推理核心依赖", 56, "通过国内高速镜像源安装 FastAPI / Transformers / TorchFCPE / SciPy...")
	pipArgs := []string{"-m", "pip", "install", "-r", reqPath, "--no-warn-script-location", "--progress-bar", "off"}
	if err := m.runPipWithMirrors(runtimePy, pipArgs, mirrors.PyPIMirrors, "安装 RVC 实时推理核心依赖", 56, 73); err != nil {
		wrapped := fmt.Errorf("安装核心依赖失败: %v", err)
		m.setErr(wrapped)
		return wrapped
	}

	m.report("安装 RVC 模型合成器", 74, "安装纯 Python 版 RVC 合成器 (inferrvc --no-deps)...")
	rvcArgs := []string{"-m", "pip", "install", "inferrvc", "--no-deps", "--no-warn-script-location", "--progress-bar", "off"}
	_ = m.runPipWithMirrors(runtimePy, rvcArgs, mirrors.PyPIMirrors, "安装 RVC 模型合成器", 74, 77)

	// Pre-download ContentVec base weights (361 MB) in parallel during install so first mic start is instant!
	if err := m.ensureContentVecAssets(dir, mirrors); err != nil {
		// Non-fatal: sidecar also has built-in auto-download fallback on startup
		m.report("底座稍后自动补齐", 97, fmt.Sprintf("ContentVec 底座将在首次开启变声时自动补齐 (%v)", err))
	}

	_ = os.WriteFile(filepath.Join(dir, ".installed"), []byte(time.Now().Format(time.RFC3339)), 0644)
	m.report("安装完成", 100, "AI 变声插件安装成功！一键下载预设 .pth 音色后即可开麦变声")
	return nil
}

// runPipWithMirrors automatically falls back across PyPI mirrors loaded from GitCode config/mirrors.json
// so mirror 403/rate-limit errors never break installation.
func (m *Manager) runPipWithMirrors(pyExe string, baseArgs []string, mirrors []PyPIMirror, stage string, startPct, endPct int) error {
	if len(mirrors) == 0 {
		mirrors = DefaultMirrorConfig().PyPIMirrors
	}
	var lastErr error
	for i, mir := range mirrors {
		if i > 0 {
			m.report(stage, startPct, fmt.Sprintf("切换至 %s 重试...", mir.Name))
		}
		args := make([]string, 0, len(baseArgs)+4)
		args = append(args, baseArgs...)
		args = append(args, "-i", mir.URL)
		if mir.Host != "" {
			args = append(args, "--trusted-host", mir.Host)
		}
		if err := m.runPipWithProgress(pyExe, args, stage, startPct, endPct); err == nil {
			return nil
		} else {
			lastErr = fmt.Errorf("[%s] %v", mir.Name, err)
		}
	}
	return lastErr
}

// runPipWithProgress executes pip and streams real package download/install status into the UI progress bar.
func (m *Manager) runPipWithProgress(pyExe string, args []string, stage string, startPct, endPct int) error {
	cmd := exec.Command(pyExe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		pw.Close()
		pr.Close()
		return err
	}

	var tailErr string
	curPct := startPct
	span := endPct - startPct
	if span < 1 {
		span = 1
	}
	stepCount := 0
	doneScan := make(chan struct{})
	go func() {
		defer close(doneScan)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 512*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			low := strings.ToLower(line)
			if strings.HasPrefix(line, "Downloading ") || strings.HasPrefix(line, "Collecting ") || strings.HasPrefix(line, "Installing collected packages") {
				stepCount++
				if strings.HasPrefix(line, "Installing collected packages") {
					curPct = endPct - 1
				} else {
					next := startPct + (stepCount*span)/(stepCount+6)
					if next > endPct-2 {
						next = endPct - 2
					}
					if next > curPct {
						curPct = next
					}
				}
				detail := line
				if len(detail) > 95 {
					detail = detail[:95] + "..."
				}
				m.report(stage, curPct, detail)
			} else if strings.Contains(low, "error:") {
				tailErr = line
			}
		}
	}()

	err := cmd.Wait()
	pw.Close()
	<-doneScan
	pr.Close()
	if err != nil {
		if tailErr != "" {
			return fmt.Errorf("%v (%s)", err, tailErr)
		}
		return err
	}
	m.report(stage, endPct, stage+"完成")
	return nil
}

// ensureContentVecAssets downloads lengyue233/content-vec-best (config.json + pytorch_model.bin)
// from hf-mirror using parallel HTTP Range requests so end users get true one-click readiness.
func (m *Manager) ensureContentVecAssets(pluginDir string, mirrors MirrorConfig) error {
	hubertDir := filepath.Join(pluginDir, "assets", "content-vec-best")
	if err := os.MkdirAll(hubertDir, 0755); err != nil {
		return err
	}
	cfgDst := filepath.Join(hubertDir, "config.json")
	binDst := filepath.Join(hubertDir, "pytorch_model.bin")

	cfgURL := mirrors.ContentVecConfigURL
	binURL := mirrors.ContentVecModelURL

	client := &http.Client{Timeout: 60 * time.Second}
	if fi, err := os.Stat(cfgDst); err != nil || fi.Size() < 100 {
		m.report("拉取 ContentVec 配置文件", 86, "正在从国内 hf-mirror 下载声学底座配置...")
		resp, err := client.Get(cfgURL)
		if err != nil {
			return err
		}
		b, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil || resp.StatusCode != http.StatusOK {
			return fmt.Errorf("下载 config.json 失败 (HTTP %d)", resp.StatusCode)
		}
		if err := os.WriteFile(cfgDst, b, 0644); err != nil {
			return err
		}
	}

	if fi, err := os.Stat(binDst); err == nil && fi.Size() > 300*1024*1024 {
		m.report("ContentVec 底座已就绪", 98, "已检测到本地 ContentVec 声学底座缓存")
		return nil
	}

	m.report("并行下载 ContentVec 声学底座 (361 MB)", 88, "正在从国内 hf-mirror 12 线程并发拉取 RVC 声学底座...")
	headReq, _ := http.NewRequest(http.MethodHead, binURL, nil)
	headResp, err := client.Do(headReq)
	if err != nil {
		return err
	}
	finalURL := headResp.Request.URL.String()
	total := headResp.ContentLength
	acceptRanges := strings.Contains(strings.ToLower(headResp.Header.Get("Accept-Ranges")), "bytes")
	headResp.Body.Close()

	partPath := binDst + ".part"
	if total <= 0 || !acceptRanges {
		dlClient := &http.Client{Timeout: 20 * time.Minute}
		resp, err := dlClient.Get(finalURL)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		out, err := os.Create(partPath)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, resp.Body)
		out.Close()
		if copyErr != nil {
			return copyErr
		}
		return os.Rename(partPath, binDst)
	}

	outFile, err := os.OpenFile(partPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	if err := outFile.Truncate(total); err != nil {
		outFile.Close()
		return err
	}
	outFile.Close()

	const workers = 12
	chunkSize := (total + workers - 1) / workers
	partDone := make([]int64, workers)
	startTime := time.Now()
	var reportMu sync.Mutex
	lastReport := time.Time{}
	var wg sync.WaitGroup
	var firstErr error
	var errOnce sync.Once
	dlClient := &http.Client{Timeout: 10 * time.Minute}

	reportParallel := func() {
		reportMu.Lock()
		if time.Since(lastReport) < 200*time.Millisecond {
			reportMu.Unlock()
			return
		}
		lastReport = time.Now()
		reportMu.Unlock()

		var cur int64
		for k := 0; k < workers; k++ {
			cur += atomic.LoadInt64(&partDone[k])
		}
		if cur > total {
			cur = total
		}
		dlPct := float64(cur) * 100.0 / float64(total)
		if dlPct > 100.0 {
			dlPct = 100.0
		}
		overallPct := 78 + int(dlPct*0.21)
		if overallPct > 99 {
			overallPct = 99
		}
		elapsed := time.Since(startTime).Seconds()
		speedMBs := 0.0
		if elapsed > 0.2 {
			speedMBs = float64(cur) / (1024 * 1024) / elapsed
		}
		m.report("并行下载 ContentVec 声学底座 (361 MB)", overallPct,
			fmt.Sprintf("已下载 %.1f / %.1f MB (%.0f%% · %.2f MB/s)", float64(cur)/(1024*1024), float64(total)/(1024*1024), dlPct, speedMBs))
	}

	for i := 0; i < workers; i++ {
		start := int64(i) * chunkSize
		end := start + chunkSize - 1
		if start >= total {
			break
		}
		if end >= total {
			end = total - 1
		}
		wg.Add(1)
		go func(idx int, s, e int64) {
			defer wg.Done()
			for attempt := 0; attempt < 4; attempt++ {
				// Reset this worker's byte counter on retry so progress can NEVER exceed 100%
				atomic.StoreInt64(&partDone[idx], 0)
				req, _ := http.NewRequest(http.MethodGet, finalURL, nil)
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", s, e))
				resp, err := dlClient.Do(req)
				if err != nil {
					if attempt == 3 {
						errOnce.Do(func() { firstErr = err })
					}
					time.Sleep(time.Second)
					continue
				}
				f, err := os.OpenFile(partPath, os.O_RDWR, 0644)
				if err != nil {
					resp.Body.Close()
					errOnce.Do(func() { firstErr = err })
					return
				}
				buf := make([]byte, 128*1024)
				pos := s
				ok := true
				for {
					n, rerr := resp.Body.Read(buf)
					if n > 0 {
						if _, werr := f.WriteAt(buf[:n], pos); werr != nil {
							ok = false
							break
						}
						pos += int64(n)
						atomic.StoreInt64(&partDone[idx], pos-s)
						reportParallel()
					}
					if rerr == io.EOF {
						break
					}
					if rerr != nil {
						ok = false
						break
					}
				}
				f.Close()
				resp.Body.Close()
				if ok {
					return
				}
				if attempt == 3 {
					errOnce.Do(func() { firstErr = fmt.Errorf("分片 %d-%d 下载失败", s, e) })
				}
				time.Sleep(time.Second)
			}
		}(i, start, end)
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	return os.Rename(partPath, binDst)
}

func (m *Manager) bootstrapPortablePython(runtimeDir string, mirrorsCfg MirrorConfig) (string, error) {
	pyExe := filepath.Join(runtimeDir, "python.exe")
	pipCheck := exec.Command(pyExe, "-m", "pip", "--version")
	pipCheck.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if _, err := os.Stat(pyExe); err == nil {
		if err2 := pipCheck.Run(); err2 == nil {
			return pyExe, nil
		}
	}

	if err := os.MkdirAll(runtimeDir, 0755); err != nil {
		return "", err
	}

	mirrors := mirrorsCfg.PythonEmbedURLs

	m.report("下载独立便携运行环境 (11 MB)", 22, "本机未安装 Python，正在从国内高速镜像拉取独立便携 Python 3.11...")
	client := &http.Client{Timeout: 90 * time.Second}
	var zipBytes []byte
	var lastErr error
	for _, u := range mirrors {
		resp, err := client.Get(u)
		if err != nil {
			lastErr = err
			continue
		}
		b, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr == nil && resp.StatusCode == http.StatusOK && len(b) > 5*1024*1024 {
			zipBytes = b
			lastErr = nil
			break
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if len(zipBytes) == 0 {
		return "", fmt.Errorf("下载便携 Python 3.11 失败: %v", lastErr)
	}

	m.report("解压便携运行环境", 35, "正在解压到独立插件目录...")
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return "", fmt.Errorf("便携 Python 压缩包损坏: %w", err)
	}
	cleanRoot := filepath.Clean(runtimeDir) + string(os.PathSeparator)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		dst := filepath.Join(runtimeDir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(filepath.Clean(dst), cleanRoot) {
			continue
		}
		_ = os.MkdirAll(filepath.Dir(dst), 0755)
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		out, err := os.Create(dst)
		if err != nil {
			rc.Close()
			return "", err
		}
		_, copyErr := io.Copy(out, rc)
		out.Close()
		rc.Close()
		if copyErr != nil {
			return "", copyErr
		}
	}

	// Enable site-packages in python311._pth
	pthPath := filepath.Join(runtimeDir, "python311._pth")
	if pthBytes, err := os.ReadFile(pthPath); err == nil {
		updated := strings.ReplaceAll(string(pthBytes), "#import site", "import site")
		_ = os.WriteFile(pthPath, []byte(updated), 0644)
	}

	// Download and run get-pip.py
	m.report("初始化 pip 包管理器", 45, "正在初始化便携环境包管理器...")
	pipUrls := mirrorsCfg.GetPipURLs
	var getPipBytes []byte
	for _, u := range pipUrls {
		resp, err := client.Get(u)
		if err != nil {
			lastErr = err
			continue
		}
		b, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr == nil && resp.StatusCode == http.StatusOK && len(b) > 100*1024 {
			getPipBytes = b
			lastErr = nil
			break
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if len(getPipBytes) == 0 {
		return "", fmt.Errorf("下载 get-pip.py 失败: %v", lastErr)
	}
	getPipPath := filepath.Join(runtimeDir, "get-pip.py")
	if err := os.WriteFile(getPipPath, getPipBytes, 0644); err != nil {
		return "", err
	}
	var pipInitErr error
	for _, mir := range mirrorsCfg.PyPIMirrors {
		m.report("初始化 pip 包管理器", 45, fmt.Sprintf("正在通过 %s 初始化 pip...", mir.Name))
		args := []string{getPipPath, "-i", mir.URL}
		if mir.Host != "" {
			args = append(args, "--trusted-host", mir.Host)
		}
		args = append(args, "--no-warn-script-location", "--quiet")
		cmd := exec.Command(pyExe, args...)
		cmd.Dir = runtimeDir
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if out, err := cmd.CombinedOutput(); err == nil {
			pipInitErr = nil
			break
		} else {
			pipInitErr = fmt.Errorf("[%s] %v (%s)", mir.Name, err, strings.TrimSpace(string(out)))
		}
	}
	if pipInitErr != nil {
		return "", fmt.Errorf("初始化 pip 失败: %v", pipInitErr)
	}
	_ = os.Remove(getPipPath)
	return pyExe, nil
}

func (m *Manager) installFromZip(src, targetDir string) error {
	var data []byte
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		m.report("下载便携 AI 插件包", 25, "正在下载 "+src)
		client := &http.Client{Timeout: 10 * time.Minute}
		resp, err := client.Get(src)
		if err != nil {
			return fmt.Errorf("下载插件包失败: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("下载插件包返回 HTTP %d", resp.StatusCode)
		}
		var errRead error
		data, errRead = io.ReadAll(resp.Body)
		if errRead != nil {
			return errRead
		}
	} else {
		m.report("读取本地插件包", 30, "正在读取 "+src)
		var errRead error
		data, errRead = os.ReadFile(src)
		if errRead != nil {
			return fmt.Errorf("读取本地插件包失败: %w", errRead)
		}
	}

	m.report("解压插件包", 70, "正在解压到独立插件目录...")
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("插件压缩包损坏: %w", err)
	}
	cleanRoot := filepath.Clean(targetDir) + string(os.PathSeparator)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		dst := filepath.Join(targetDir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(filepath.Clean(dst), cleanRoot) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(dst)
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		out.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func (m *Manager) setErr(err error) {
	m.mu.Lock()
	if err == nil {
		m.lastError = ""
	} else {
		m.lastError = err.Error()
	}
	m.mu.Unlock()
}

// Start launches the installed local AI Voice sidecar process if not already running.
func (m *Manager) Start() error {
	if ok, _ := m.probeHealth(); ok {
		return nil
	}
	dir, err := PluginDir()
	if err != nil {
		return err
	}
	pyExe := m.pluginPythonExe(dir)
	script := m.serverScriptPath(dir)
	if pyExe == "" {
		return fmt.Errorf("AI 变声插件尚未安装，请先点击一键安装")
	}
	// Always sync the latest sidecar script onto disk so existing plugin installs get RVC upgrades automatically
	_ = os.MkdirAll(filepath.Dir(script), 0755)
	_ = os.WriteFile(script, []byte(sidecarServerPy), 0644)

	// Auto-ensure RVC pure-wheel deps are present if upgrading from an earlier plugin installation
	chkRVC := exec.Command(pyExe, "-c", "import scipy, transformers, torchfcpe, importlib.util; assert importlib.util.find_spec('inferrvc')")
	chkRVC.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := chkRVC.Run(); err != nil {
		reqPath := filepath.Join(filepath.Dir(script), "requirements.txt")
		_ = os.WriteFile(reqPath, []byte(sidecarRequirementsTxt), 0644)
		upCmd := exec.Command(pyExe, "-m", "pip", "install", "-r", reqPath,
			"-i", "https://pypi.tuna.tsinghua.edu.cn/simple", "--no-warn-script-location", "--quiet")
		upCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = upCmd.Run()
		rvcCmd := exec.Command(pyExe, "-m", "pip", "install", "inferrvc", "--no-deps",
			"-i", "https://pypi.tuna.tsinghua.edu.cn/simple", "--no-warn-script-location", "--quiet")
		rvcCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = rvcCmd.Run()
	}

	m.mu.Lock()
	if m.cmd != nil && m.cmd.Process != nil {
		_ = m.cmd.Process.Kill()
		m.cmd = nil
	}
	cmd := exec.Command(pyExe, script, "--host", "127.0.0.1", "--port", fmt.Sprintf("%d", m.port))
	cmd.Dir = filepath.Dir(script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		m.mu.Unlock()
		m.setErr(err)
		return fmt.Errorf("启动 AI 变声引擎失败: %w", err)
	}
	m.cmd = cmd
	m.lastError = ""
	m.mu.Unlock()

	// Wait up to 25s for /health to become ready (cold PyTorch import on CPU can take ~10s)
	deadline := time.Now().Add(25 * time.Second)
	for time.Now().Before(deadline) {
		if ok, _ := m.probeHealth(); ok {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return fmt.Errorf("AI 变声引擎启动超时，请检查插件运行环境")
}

// Stop stops the local AI Voice sidecar process cleanly.
func (m *Manager) Stop() {
	m.mu.Lock()
	cmd := m.cmd
	m.cmd = nil
	m.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}
}

// Uninstall stops the sidecar and removes the entire %APPDATA%\lol-helper\plugins\ai-voice directory.
func (m *Manager) Uninstall() error {
	m.Stop()
	dir, err := PluginDir()
	if err != nil {
		return err
	}
	m.setErr(nil)
	return os.RemoveAll(dir)
}

// ListRefVoices lists all imported 3~10s reference audio files for zero-shot conversion.
func (m *Manager) ListRefVoices() ([]RefVoiceClip, error) {
	vdir, err := VoicesDir()
	if err != nil {
		return []RefVoiceClip{}, err
	}
	entries, err := os.ReadDir(vdir)
	if err != nil {
		return []RefVoiceClip{}, err
	}
	out := make([]RefVoiceClip, 0)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != ".wav" && ext != ".mp3" && ext != ".flac" && ext != ".ogg" && ext != ".m4a" {
			continue
		}
		info, _ := e.Info()
		var sz int64
		if info != nil {
			sz = info.Size()
		}
		out = append(out, RefVoiceClip{
			Name:      strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())),
			FileName:  e.Name(),
			SizeBytes: sz,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ImportRefVoiceFile copies a user-selected audio file into the plugin voices directory.
func (m *Manager) ImportRefVoiceFile(srcPath string) error {
	ext := strings.ToLower(filepath.Ext(srcPath))
	if ext != ".wav" && ext != ".mp3" && ext != ".flac" && ext != ".ogg" && ext != ".m4a" {
		return fmt.Errorf("仅支持 .wav / .mp3 / .flac / .ogg / .m4a 参考音频")
	}
	vdir, err := VoicesDir()
	if err != nil {
		return err
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()
	dst := filepath.Join(vdir, filepath.Base(srcPath))
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, io.LimitReader(in, 30*1024*1024))
	return err
}

// DeleteRefVoice removes a reference audio clip by filename.
func (m *Manager) DeleteRefVoice(fileName string) error {
	safe := filepath.Base(strings.TrimSpace(fileName))
	if safe == "" || safe == "." || safe == ".." {
		return fmt.Errorf("无效文件名")
	}
	vdir, err := VoicesDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(vdir, safe))
}
