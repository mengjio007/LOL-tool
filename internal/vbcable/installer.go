package vbcable

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed VBCABLE_Driver_Pack46.zip
var driverPackZip []byte

// InstallBundledVBCable extracts the embedded VB-Cable driver pack to a temp directory
// and launches the official VBCABLE_Setup_x64.exe installer.
func InstallBundledVBCable() error {
	if len(driverPackZip) == 0 {
		return fmt.Errorf("内置虚拟声卡驱动包为空")
	}

	extractDir := filepath.Join(os.TempDir(), "lol-helper-vbcable")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return fmt.Errorf("创建临时解压目录失败: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(driverPackZip), int64(len(driverPackZip)))
	if err != nil {
		return fmt.Errorf("读取内置驱动压缩包失败: %w", err)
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
	// Wait for installer window to close so the caller can immediately refresh audio devices
	_ = cmd.Wait()
	return nil
}
