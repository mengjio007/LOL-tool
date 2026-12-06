package screenshot

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	procEnumWindows              = modUser32.NewProc("EnumWindows")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible          = modUser32.NewProc("IsWindowVisible")
	procIsIconic                 = modUser32.NewProc("IsIconic")
	procGetClassNameW            = modUser32.NewProc("GetClassNameW")
	procGetWindow                = modUser32.NewProc("GetWindow")
)

const gwOwner = 4

// GetCurrentProcessMainWindowState 查询当前进程主窗口的真实可见与最小化状态（排除贴图浮窗）
func GetCurrentProcessMainWindowState() (visible bool, minimized bool) {
	myPID := uint32(os.Getpid())
	found := false

	cb := syscall.NewCallback(func(hwnd uintptr, lParam uintptr) uintptr {
		var pid uint32
		procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != myPID {
			return 1
		}
		// 跳过子/被拥有窗口（如弹窗）
		owner, _, _ := procGetWindow.Call(hwnd, gwOwner)
		if owner != 0 {
			return 1
		}
		var classBuf [128]uint16
		n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&classBuf[0])), uintptr(len(classBuf)))
		cls := syscall.UTF16ToString(classBuf[:n])
		if cls == "GameHubPinWindowClass" || cls == "" {
			return 1
		}
		// 过滤纯消息窗口/极小隐藏系统窗：只看真正的应用主窗口类（Wails 为 wailsWindow）
		if cls == "wailsWindow" {
			vis, _, _ := procIsWindowVisible.Call(hwnd)
			ico, _, _ := procIsIconic.Call(hwnd)
			visible = vis != 0
			minimized = ico != 0
			found = true
			return 0
		}
		return 1
	})

	procEnumWindows.Call(cb, 0)
	if !found {
		return true, false
	}
	return visible, minimized
}
