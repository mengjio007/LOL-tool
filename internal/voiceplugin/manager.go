package voiceplugin

import (
	"archive/zip"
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
		if p, err := exec.LookPath(c); err == nil {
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

// GetStatus returns full hardware, install, and runtime status of the optional AI Voice Plugin.
func (m *Manager) GetStatus() PluginStatus {
	dir, _ := PluginDir()
	gpu, hasNV, rec := DetectGPU()
	sysPy, pyFound := findSystemPython()
	voices, _ := m.ListRefVoices()

	installed := false
	if dir != "" {
		_, scriptErr := os.Stat(m.serverScriptPath(dir))
		pyExe := m.pluginPythonExe(dir)
		installed = scriptErr == nil && pyExe != ""
	}

	running, backend := m.probeHealth()

	m.mu.Lock()
	installing := m.installing
	lastErr := m.lastError
	m.mu.Unlock()

	sizeMB := 0.0
	if installed {
		sizeMB = dirSizeMB(dir)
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

	// Default: isolated local Python venv installation (zero impact on main binary!)
	sysPy, ok := findSystemPython()
	if !ok {
		err := fmt.Errorf("未检测到系统 Python 环境：请安装 Python 3.10+ 或填入便携插件包 (.zip) 下载地址")
		m.setErr(err)
		return err
	}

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

	m.report("安装核心音频推理依赖", 55, "通过国内清华镜像源安装 FastAPI / WebSockets / NumPy...")
	pipCmd := exec.Command(venvPy, "-m", "pip", "install", "-r", reqPath,
		"-i", "https://pypi.tuna.tsinghua.edu.cn/simple", "--quiet")
	pipCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := pipCmd.CombinedOutput(); err != nil {
		wrapped := fmt.Errorf("安装核心依赖失败: %v (%s)", err, strings.TrimSpace(string(out)))
		m.setErr(wrapped)
		return wrapped
	}

	if installSeedVC {
		m.report("安装 Seed-VC 零样本 AI 模型依赖", 80, "正在安装 PyTorch / Seed-VC 零样本组件（首次较大请耐心等待）...")
		_, hasNV, _ := DetectGPU()
		torchArgs := []string{"-m", "pip", "install", "torch", "torchaudio", "--quiet"}
		if hasNV {
			torchArgs = append(torchArgs, "--index-url", "https://download.pytorch.org/whl/cu121")
		} else {
			torchArgs = append(torchArgs, "-i", "https://pypi.tuna.tsinghua.edu.cn/simple")
		}
		tCmd := exec.Command(venvPy, torchArgs...)
		tCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		_ = tCmd.Run() // Non-fatal: plugin still works in lightweight mode even if PyTorch download is skipped/offline
	}

	m.report("安装完成", 100, "AI 变声插件安装成功！导入 3~10 秒参考音频即可免训练实时换声")
	return nil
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
	if _, err := os.Stat(script); err != nil {
		_ = os.MkdirAll(filepath.Dir(script), 0755)
		_ = os.WriteFile(script, []byte(sidecarServerPy), 0644)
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

	// Wait up to 8s for /health to become ready
	deadline := time.Now().Add(8 * time.Second)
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
