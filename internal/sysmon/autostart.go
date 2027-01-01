package sysmon

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

const autoStartTaskName = "LOL-Helper"

func buildAutoStartCmd(exePath string) string {
	return fmt.Sprintf(`"%s" --minimized`, exePath)
}

func runSchtasks(args ...string) ([]byte, error) {
	cmd := exec.Command("schtasks", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.CombinedOutput()
}

// IsAutoStartEnabled returns true if the logon scheduled task exists.
func IsAutoStartEnabled() bool {
	_, err := runSchtasks("/Query", "/TN", autoStartTaskName)
	return err == nil
}

// SetAutoStart creates or removes the elevated logon scheduled task using schtasks.
func SetAutoStart(enabled bool) error {
	if !enabled {
		out, err := runSchtasks("/Delete", "/F", "/TN", autoStartTaskName)
		if err != nil {
			// Treat "task not found" as already disabled.
			if strings.Contains(strings.ToLower(string(out)), "cannot find") ||
				strings.Contains(string(out), "找不到") {
				return nil
			}
			return fmt.Errorf("移除开机自启失败: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}

	exe, err := os.Executable()
	if err != nil || exe == "" {
		return fmt.Errorf("获取程序路径失败: %w", err)
	}
	out, err := runSchtasks(
		"/Create",
		"/F",
		"/SC", "ONLOGON",
		"/RL", "HIGHEST",
		"/TN", autoStartTaskName,
		"/TR", buildAutoStartCmd(exe),
	)
	if err != nil {
		return fmt.Errorf("设置开机自启失败: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// SyncAutoStartPath refreshes the task command if auto-start is enabled and the executable moved.
func SyncAutoStartPath() {
	if !IsAutoStartEnabled() {
		return
	}
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return
	}
	out, err := runSchtasks("/Query", "/TN", autoStartTaskName, "/FO", "LIST", "/V")
	if err != nil {
		return
	}
	if !strings.Contains(strings.ToLower(string(out)), strings.ToLower(exe)) {
		_ = SetAutoStart(true)
	}
}
