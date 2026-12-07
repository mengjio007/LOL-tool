package vbcable

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var vbCableDownloadURLs = []string{
	"https://download.vb-audio.com/Download_CABLE/VBCABLE_Driver_Pack45.zip",
	"https://download.vb-audio.com/Download_CABLE/VBCABLE_Driver_Pack43.zip",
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
	if cached, err := os.ReadFile(zipCachePath); err == nil && len(cached) > 100*1024 {
		zipBytes = cached
	} else {
		client := &http.Client{Timeout: 45 * time.Second}
		var lastErr error
		for _, u := range vbCableDownloadURLs {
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
			if readErr == nil && resp.StatusCode == http.StatusOK && len(b) > 100*1024 {
				zipBytes = b
				_ = os.MkdirAll(filepath.Dir(zipCachePath), 0755)
				_ = os.WriteFile(zipCachePath, b, 0644)
				lastErr = nil
				break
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
