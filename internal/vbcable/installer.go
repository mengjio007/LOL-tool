package vbcable

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const mirrorConfigURL = "https://api.gitcode.com/api/v5/repos/mengjio007/lol-tool/contents/config/mirrors.json?ref=main"

var vbCableDownloadURLs = []string{
	// 1. GitCode domestic China mirror (base64 OpenAPI v5)
	"https://api.gitcode.com/api/v5/repos/mengjio007/lol-tool/contents/drivers/VBCABLE_Driver_Pack46.zip?ref=main",
	// 2. Domestic GitHub raw mirror (direct application/zip)
	"https://gh-proxy.com/https://raw.githubusercontent.com/mengjio007/LOL-tool/release/2.0-games/internal/vbcable/VBCABLE_Driver_Pack46.zip",
	// 3. Official VB-Audio fallback
	"https://download.vb-audio.com/Download_CABLE/VBCABLE_Driver_Pack45.zip",
	"https://download.vb-audio.com/Download_CABLE/VBCABLE_Driver_Pack43.zip",
}

func loadVBCableDownloadURLs() []string {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, mirrorConfigURL, nil)
	if err != nil {
		return vbCableDownloadURLs
	}
	req.Header.Set("User-Agent", "LOL-Helper/2.3")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return vbCableDownloadURLs
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return vbCableDownloadURLs
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return vbCableDownloadURLs
	}
	raw := decodeMaybeGitCodeBase64(body)
	var cfg struct {
		VBCableURLs []string `json:"vbcable_urls"`
	}
	if err := json.Unmarshal(raw, &cfg); err == nil && len(cfg.VBCableURLs) > 0 {
		return cfg.VBCableURLs
	}
	return vbCableDownloadURLs
}

func isValidZipBytes(b []byte) bool {
	return len(b) > 100*1024 && b[0] == 'P' && b[1] == 'K' && b[2] == 0x03 && b[3] == 0x04
}

func decodeMaybeGitCodeBase64(b []byte) []byte {
	trimmed := bytes.TrimSpace(b)
	if len(trimmed) > 0 && trimmed[0] == '{' {
		var payload struct {
			Content  string `json:"content"`
			Encoding string `json:"encoding"`
		}
		if err := json.Unmarshal(trimmed, &payload); err == nil && strings.EqualFold(payload.Encoding, "base64") && payload.Content != "" {
			clean := strings.ReplaceAll(strings.ReplaceAll(payload.Content, "\n", ""), "\r", "")
			if decoded, err := base64.StdEncoding.DecodeString(clean); err == nil {
				return decoded
			}
		}
	}
	return b
}

// InstallBundledVBCable downloads the official VB-Cable driver pack on demand (zero main-binary bloat),
// extracts it to a temp directory, and launches VBCABLE_Setup_x64.exe.
func InstallBundledVBCable() error {
	cacheDir, err := os.UserConfigDir()
	if err != nil {
		cacheDir = os.TempDir()
	}
	zipCachePath := filepath.Join(cacheDir, "lol-helper", "plugins", "ai-voice", "VBCABLE_Driver_Pack.zip")

	var zipBytes []byte
	if cached, err := os.ReadFile(zipCachePath); err == nil && isValidZipBytes(cached) {
		zipBytes = cached
	} else {
		client := &http.Client{Timeout: 45 * time.Second}
		var lastErr error
		for _, u := range loadVBCableDownloadURLs() {
			req, err := http.NewRequest(http.MethodGet, u, nil)
			if err != nil {
				lastErr = err
				continue
			}
			req.Header.Set("User-Agent", "Mozilla/5.0")
			resp, err := client.Do(req)
			if err != nil {
				lastErr = err
				continue
			}
			b, readErr := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
			resp.Body.Close()
			if readErr == nil && resp.StatusCode == http.StatusOK {
				decoded := decodeMaybeGitCodeBase64(b)
				if isValidZipBytes(decoded) {
					zipBytes = decoded
					_ = os.MkdirAll(filepath.Dir(zipCachePath), 0755)
					_ = os.WriteFile(zipCachePath, decoded, 0644)
					lastErr = nil
					break
				}
				lastErr = fmt.Errorf("返回内容非有效 ZIP 压缩包")
				continue
			}
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		if len(zipBytes) == 0 {
			return fmt.Errorf("按需下载 VB-Cable 虚拟声卡驱动失败 (%v)，请检查网络或手动访问 vb-audio.com 下载", lastErr)
		}
	}

	extractDir := filepath.Join(os.TempDir(), "lol-helper-vbcable")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return fmt.Errorf("创建临时解压目录失败: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return fmt.Errorf("读取驱动压缩包失败: %w", err)
	}

	cleanRoot := filepath.Clean(extractDir) + string(os.PathSeparator)
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		targetPath := filepath.Join(extractDir, filepath.FromSlash(f.Name))
		if !strings.HasPrefix(filepath.Clean(targetPath), cleanRoot) {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(targetPath)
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

	setupExe := filepath.Join(extractDir, "VBCABLE_Setup_x64.exe")
	if _, err := os.Stat(setupExe); err != nil {
		return fmt.Errorf("未找到安装程序 VBCABLE_Setup_x64.exe: %w", err)
	}

	cmd := exec.Command(setupExe)
	cmd.Dir = extractDir
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动虚拟声卡安装程序失败: %w", err)
	}
	_ = cmd.Wait()
	return nil
}
