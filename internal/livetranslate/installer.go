package livetranslate

import (
	"archive/zip"
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

func (m *Manager) InstallASR() error {
	m.mu.Lock()
	if m.installing {
		m.mu.Unlock()
		return fmt.Errorf("正在安装中，请稍候")
	}
	m.installing = true
	m.lastError = ""
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.installing = false
		m.mu.Unlock()
		m.emitStatus()
	}()

	return m.installASRInner(0, 100)
}

func (m *Manager) InstallLocalLLM(modelKey string) error {
	m.mu.Lock()
	if m.installing {
		m.mu.Unlock()
		return fmt.Errorf("正在安装中，请稍候")
	}
	m.installing = true
	m.lastError = ""
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.installing = false
		m.mu.Unlock()
		m.emitStatus()
	}()

	return m.installLocalLLMInner(modelKey, 0, 100)
}

func (m *Manager) InstallFullLocal(modelKey string) error {
	m.mu.Lock()
	if m.installing {
		m.mu.Unlock()
		return fmt.Errorf("正在安装中，请稍候")
	}
	m.installing = true
	m.lastError = ""
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.installing = false
		m.mu.Unlock()
		m.emitStatus()
	}()

	if err := m.installASRInner(0, 40); err != nil {
		m.setErr(err)
		return err
	}
	if err := m.installLocalLLMInner(modelKey, 40, 100); err != nil {
		m.setErr(err)
		return err
	}
	m.report("安装完成", 100, "纯本地实时翻译引擎已全部就绪！点击「开始实时翻译」即可离线使用")
	return nil
}

func scalePct(start, end, frac int) int {
	return start + (end-start)*frac/100
}

func (m *Manager) installASRInner(pStart, pEnd int) error {
	dir, err := PluginDir()
	if err != nil {
		return err
	}
	engineDir := filepath.Join(dir, "engine")
	svDir := filepath.Join(dir, "models", "sensevoice")
	runtimeDir := filepath.Join(dir, "runtime")
	for _, d := range []string{engineDir, svDir, runtimeDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}

	mirrors := LoadMirrors()
	m.report("准备语音识别脚本", scalePct(pStart, pEnd, 3), "写入 SenseVoice + Silero-VAD 本地识别引擎...")
	if err := os.WriteFile(filepath.Join(engineDir, "asr_server.py"), []byte(asrServerPy), 0644); err != nil {
		return err
	}
	reqPath := filepath.Join(engineDir, "requirements.txt")
	if err := os.WriteFile(reqPath, []byte(asrRequirementsTxt), 0644); err != nil {
		return err
	}

	pyExe, err := m.bootstrapPortablePython(runtimeDir, mirrors, scalePct(pStart, pEnd, 6), scalePct(pStart, pEnd, 22))
	if err != nil {
		m.setErr(err)
		return err
	}

	m.report("安装语音识别依赖", scalePct(pStart, pEnd, 24), "通过国内镜像安装 sherpa-onnx / FastAPI / NumPy...")
	if err := m.runPipWithMirrors(pyExe, []string{"-m", "pip", "install", "-r", reqPath, "--no-warn-script-location", "--progress-bar", "off"}, mirrors.PyPIMirrors, "安装语音识别依赖", scalePct(pStart, pEnd, 24), scalePct(pStart, pEnd, 55)); err != nil {
		wrapped := fmt.Errorf("安装 ASR 依赖失败: %w", err)
		m.setErr(wrapped)
		return wrapped
	}

	// Download Silero VAD (629 KB)
	vadPath := filepath.Join(dir, "models", "silero_vad.onnx")
	if fi, err := os.Stat(vadPath); err != nil || fi.Size() < 100*1024 {
		m.report("下载人声检测模型 (Silero-VAD)", scalePct(pStart, pEnd, 58), "正在下载 629 KB 轻量人声检测模型...")
		if err := m.downloadFileSimple(mirrors.LiveTranslate.SileroVADURL, vadPath); err != nil {
			m.setErr(err)
			return fmt.Errorf("下载 Silero-VAD 失败: %w", err)
		}
	}

	// Download SenseVoiceSmall tokens.txt
	tokensPath := filepath.Join(svDir, "tokens.txt")
	if fi, err := os.Stat(tokensPath); err != nil || fi.Size() < 10*1024 {
		m.report("下载词表 (tokens.txt)", scalePct(pStart, pEnd, 62), "正在下载 SenseVoice 词表...")
		if err := m.downloadFileSimple(mirrors.LiveTranslate.SenseVoiceTokensURL, tokensPath); err != nil {
			m.setErr(err)
			return fmt.Errorf("下载 tokens.txt 失败: %w", err)
		}
	}

	// Download SenseVoiceSmall int8 ONNX (~228 MB) in parallel
	modelPath := filepath.Join(svDir, "model.int8.onnx")
	if fi, err := os.Stat(modelPath); err != nil || fi.Size() < 150*1024*1024 {
		if err := m.downloadFileParallel(mirrors.LiveTranslate.SenseVoiceModelURL, modelPath, "下载 SenseVoiceSmall 语音模型", scalePct(pStart, pEnd, 65), scalePct(pStart, pEnd, 99), 8); err != nil {
			m.setErr(err)
			return fmt.Errorf("下载 SenseVoiceSmall 模型失败: %w", err)
		}
	}

	_ = os.WriteFile(filepath.Join(dir, ".asr_installed"), []byte(time.Now().Format(time.RFC3339)), 0644)
	m.report("语音识别引擎已就绪", pEnd, "Silero-VAD + SenseVoiceSmall 安装完成")
	return nil
}

func (m *Manager) installLocalLLMInner(modelKey string, pStart, pEnd int) error {
	dir, err := PluginDir()
	if err != nil {
		return err
	}
	llamaDir := filepath.Join(dir, "llama")
	modelsDir := filepath.Join(dir, "models")
	for _, d := range []string{llamaDir, modelsDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			return err
		}
	}

	mirrors := LoadMirrors()

	// 1. Download & extract llama.cpp Windows AVX2 CPU binary
	llamaExe := filepath.Join(llamaDir, "llama-server.exe")
	if fi, err := os.Stat(llamaExe); err != nil || fi.Size() < 100*1024 {
		zipTmp := filepath.Join(dir, "llama-cpu.zip")
		if err := m.downloadFileParallel(mirrors.LiveTranslate.LlamaServerZipURL, zipTmp, "下载 llama.cpp 推理引擎", scalePct(pStart, pEnd, 4), scalePct(pStart, pEnd, 22), 6); err != nil {
			return fmt.Errorf("下载 llama.cpp 失败: %w", err)
		}
		m.report("解压 llama.cpp 引擎", scalePct(pStart, pEnd, 23), "正在解压 llama-server.exe 与运行库...")
		if err := extractLlamaZip(zipTmp, llamaDir); err != nil {
			_ = os.Remove(zipTmp)
			return fmt.Errorf("解压 llama.cpp 失败: %w", err)
		}
		_ = os.Remove(zipTmp)
	}

	// 2. Download selected GGUF model
	var url, fileName, label string
	var minBytes int64 = 500 * 1024 * 1024
	if strings.EqualFold(modelKey, "qwen") {
		url = mirrors.LiveTranslate.Qwen15BGGUFURL
		fileName = "qwen2.5-1.5b-instruct-q4_k_m.gguf"
		label = "下载 Qwen2.5-1.5B 多语通用模型 (~1.0 GB)"
	} else if strings.EqualFold(modelKey, "sakura7b") {
		url = mirrors.LiveTranslate.Sakura7BGGUFURL
		fileName = "sakura-7b-qwen2.5-v1.0-q6k.gguf"
		label = "下载 Sakura-7B 日译中高清模型 (~5.8 GB)"
		minBytes = 2 * 1024 * 1024 * 1024
	} else {
		url = mirrors.LiveTranslate.SakuraGGUFURL
		fileName = "sakura-1.5b-qwen2.5-v1.0-Q5KS.gguf"
		label = "下载 Sakura-1.5B 日译中口语模型 (~1.2 GB)"
	}
	dst := filepath.Join(modelsDir, fileName)
	if fi, err := os.Stat(dst); err != nil || fi.Size() < minBytes {
		if err := m.downloadFileParallel(url, dst, label, scalePct(pStart, pEnd, 26), scalePct(pStart, pEnd, 99), 12); err != nil {
			return fmt.Errorf("下载本地翻译模型失败: %w", err)
		}
	}

	m.report("本地翻译模型已就绪", pEnd, fmt.Sprintf("%s 安装完成", fileName))
	return nil
}

func extractLlamaZip(zipPath, targetDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	extractedServer := false
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		base := filepath.Base(f.Name)
		low := strings.ToLower(base)
		// Keep llama-server.exe and runtime DLLs flat inside llamaDir so Windows loader resolves all deps
		if !strings.HasSuffix(low, ".dll") && low != "llama-server.exe" && low != "llama-cli.exe" {
			continue
		}
		if low == "llama-server.exe" {
			extractedServer = true
		}
		dst := filepath.Join(targetDir, base)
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
	if !extractedServer {
		return fmt.Errorf("压缩包中未找到 llama-server.exe")
	}
	return nil
}

func (m *Manager) ImportLocalGGUF(srcPath string) (string, error) {
	dir, err := PluginDir()
	if err != nil {
		return "", err
	}
	modelsDir := filepath.Join(dir, "models")
	if err := os.MkdirAll(modelsDir, 0755); err != nil {
		return "", err
	}
	base := filepath.Base(srcPath)
	if !strings.HasSuffix(strings.ToLower(base), ".gguf") {
		return "", fmt.Errorf("请选择 .gguf 格式的本地模型文件")
	}
	dst := filepath.Join(modelsDir, base)
	in, err := os.Open(srcPath)
	if err != nil {
		return "", err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return "", err
	}
	m.emitStatus()
	return base, nil
}

func (m *Manager) bootstrapPortablePython(runtimeDir string, mirrors MirrorConfig, startPct, endPct int) (string, error) {
	pyExe := filepath.Join(runtimeDir, "python.exe")
	if _, err := os.Stat(pyExe); err == nil {
		chk := exec.Command(pyExe, "-m", "pip", "--version")
		chk.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if chk.Run() == nil {
			return pyExe, nil
		}
	}

	if err := os.MkdirAll(runtimeDir, 0755); err != nil {
		return "", err
	}

	m.report("下载独立便携 Python 3.11", startPct, "正在从国内高速镜像获取便携 Python 运行环境 (11 MB)...")
	client := &http.Client{Timeout: 90 * time.Second}
	var zipBytes []byte
	var lastErr error
	for _, u := range mirrors.PythonEmbedURLs {
		resp, err := client.Get(u)
		if err != nil {
			lastErr = err
			continue
		}
		b, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if rerr == nil && resp.StatusCode == http.StatusOK && len(b) > 5*1024*1024 {
			zipBytes = b
			lastErr = nil
			break
		}
		lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if len(zipBytes) == 0 {
		return "", fmt.Errorf("下载便携 Python 3.11 失败: %v", lastErr)
	}

	m.report("解压便携运行环境", (startPct+endPct)/2, "正在解压 Python 3.11 到独立插件目录...")
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return "", err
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

	pthPath := filepath.Join(runtimeDir, "python311._pth")
	if b, err := os.ReadFile(pthPath); err == nil {
		updated := strings.ReplaceAll(string(b), "#import site", "import site")
		_ = os.WriteFile(pthPath, []byte(updated), 0644)
	}

	var getPip []byte
	for _, u := range mirrors.GetPipURLs {
		resp, err := client.Get(u)
		if err != nil {
			lastErr = err
			continue
		}
		b, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if rerr == nil && resp.StatusCode == http.StatusOK && len(b) > 100*1024 {
			getPip = b
			lastErr = nil
			break
		}
	}
	if len(getPip) == 0 {
		return "", fmt.Errorf("下载 get-pip.py 失败: %v", lastErr)
	}
	getPipPath := filepath.Join(runtimeDir, "get-pip.py")
	if err := os.WriteFile(getPipPath, getPip, 0644); err != nil {
		return "", err
	}

	var pipErr error
	for _, mir := range mirrors.PyPIMirrors {
		m.report("初始化 pip 包管理器", endPct-2, fmt.Sprintf("通过 %s 初始化 pip...", mir.Name))
		args := []string{getPipPath, "-i", mir.URL}
		if mir.Host != "" {
			args = append(args, "--trusted-host", mir.Host)
		}
		args = append(args, "--no-warn-script-location", "--quiet")
		cmd := exec.Command(pyExe, args...)
		cmd.Dir = runtimeDir
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if out, err := cmd.CombinedOutput(); err == nil {
			pipErr = nil
			break
		} else {
			pipErr = fmt.Errorf("[%s] %v (%s)", mir.Name, err, strings.TrimSpace(string(out)))
		}
	}
	_ = os.Remove(getPipPath)
	if pipErr != nil {
		return "", fmt.Errorf("初始化 pip 失败: %v", pipErr)
	}
	return pyExe, nil
}

func (m *Manager) runPipWithMirrors(pyExe string, baseArgs []string, mirrors []PyPIMirror, stage string, startPct, endPct int) error {
	if len(mirrors) == 0 {
		mirrors = DefaultMirrorConfig().PyPIMirrors
	}
	var lastErr error
	for i, mir := range mirrors {
		if i > 0 {
			m.report(stage, startPct, fmt.Sprintf("切换至 %s 重试...", mir.Name))
		}
		args := append([]string{}, baseArgs...)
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
	steps := 0
	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 512*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			low := strings.ToLower(line)
			if strings.HasPrefix(line, "Downloading ") || strings.HasPrefix(line, "Collecting ") || strings.HasPrefix(line, "Installing collected packages") {
				steps++
				if strings.HasPrefix(line, "Installing collected packages") {
					curPct = endPct - 1
				} else {
					next := startPct + (steps*span)/(steps+5)
					if next > endPct-2 {
						next = endPct - 2
					}
					if next > curPct {
						curPct = next
					}
				}
				if len(line) > 90 {
					line = line[:90] + "..."
				}
				m.report(stage, curPct, line)
			} else if strings.Contains(low, "error:") {
				tailErr = line
			}
		}
	}()
	err := cmd.Wait()
	pw.Close()
	<-done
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

func (m *Manager) downloadFileSimple(url, dst string) error {
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, resp.Body)
	f.Close()
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func (m *Manager) downloadFileParallel(url, dst, stage string, startPct, endPct, workers int) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	headResp, err := client.Head(url)
	if err != nil {
		return err
	}
	total := headResp.ContentLength
	acceptRanges := strings.EqualFold(headResp.Header.Get("Accept-Ranges"), "bytes")
	headResp.Body.Close()

	if total <= 0 || !acceptRanges || workers <= 1 {
		m.report(stage, startPct, "正在下载文件...")
		return m.downloadFileSimple(url, dst)
	}

	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := f.Truncate(total); err != nil {
		f.Close()
		_ = os.Remove(tmp)
		return err
	}
	f.Close()

	partDone := make([]int64, workers)
	chunk := (total + int64(workers) - 1) / int64(workers)
	var lastReport atomic.Int64
	reportProgress := func() {
		now := time.Now().UnixMilli()
		prev := lastReport.Load()
		if now-prev < 180 {
			return
		}
		if !lastReport.CompareAndSwap(prev, now) {
			return
		}
		var sum int64
		for i := range partDone {
			sum += atomic.LoadInt64(&partDone[i])
		}
		if sum > total {
			sum = total
		}
		ratio := float64(sum) / float64(total)
		pct := startPct + int(ratio*float64(endPct-startPct))
		m.report(stage, pct, fmt.Sprintf("已下载 %.1f / %.1f MB (%.0f%%)", float64(sum)/(1024*1024), float64(total)/(1024*1024), ratio*100))
	}

	var wg sync.WaitGroup
	var errOnce sync.Once
	var firstErr error
	for i := 0; i < workers; i++ {
		s := int64(i) * chunk
		if s >= total {
			continue
		}
		e := s + chunk - 1
		if e >= total {
			e = total - 1
		}
		wg.Add(1)
		go func(idx int, start, end int64) {
			defer wg.Done()
			for attempt := 0; attempt < 3; attempt++ {
				// Reset per-worker counter on retry so progress never exceeds 100%
				atomic.StoreInt64(&partDone[idx], 0)
				req, reqErr := http.NewRequest(http.MethodGet, url, nil)
				if reqErr != nil {
					errOnce.Do(func() { firstErr = reqErr })
					return
				}
				req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
				resp, rErr := client.Do(req)
				if rErr != nil || (resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK) {
					if resp != nil {
						resp.Body.Close()
					}
					if attempt == 2 {
						errOnce.Do(func() { firstErr = fmt.Errorf("分片 %d-%d 下载失败", start, end) })
					}
					time.Sleep(time.Second)
					continue
				}
				pf, oErr := os.OpenFile(tmp, os.O_WRONLY, 0644)
				if oErr != nil {
					resp.Body.Close()
					errOnce.Do(func() { firstErr = oErr })
					return
				}
				buf := make([]byte, 128*1024)
				pos := start
				ok := true
				for {
					n, readErr := resp.Body.Read(buf)
					if n > 0 {
						if _, wErr := pf.WriteAt(buf[:n], pos); wErr != nil {
							ok = false
							break
						}
						pos += int64(n)
						atomic.StoreInt64(&partDone[idx], pos-start)
						reportProgress()
					}
					if readErr == io.EOF {
						break
					}
					if readErr != nil {
						ok = false
						break
					}
				}
				pf.Close()
				resp.Body.Close()
				if ok {
					return
				}
				if attempt == 2 {
					errOnce.Do(func() { firstErr = fmt.Errorf("分片 %d-%d 写入中断", start, end) })
				}
				time.Sleep(time.Second)
			}
		}(i, s, e)
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	return os.Rename(tmp, dst)
}
