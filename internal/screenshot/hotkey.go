package screenshot

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"
)

var (
	procRegisterHotKey     = modUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey   = modUser32.NewProc("UnregisterHotKey")
	procGetMessageW        = modUser32.NewProc("GetMessageW")
	procPostThreadMessageW = modUser32.NewProc("PostThreadMessageW")
	procGetCurrentThreadId = modKernel32.NewProc("GetCurrentThreadId")
)

const (
	modAlt      = 0x0001
	modControl  = 0x0002
	modShift    = 0x0004
	modWin      = 0x0008
	modNoRepeat = 0x4000

	wmHotkey = 0x0312
	wmQuit   = 0x0012
	wmUser   = 0x0400

	hotkeyID = 0x4748 // 'GH'
)

type winMsg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
}

// HotkeyStatus 描述当前全局截图热键注册状态
type HotkeyStatus struct {
	Enabled    bool   `json:"enabled"`
	Hotkey     string `json:"hotkey"`
	Registered bool   `json:"registered"`
	Conflict   bool   `json:"conflict"`
	Message    string `json:"message"`
}

// HotkeyManager 管理 Windows 全局热键，冲突时静默失效不抢占其他软件
type HotkeyManager struct {
	mu       sync.RWMutex
	status   HotkeyStatus
	threadID uint32
	stopOnce sync.Once
	onPress  func()
}

func NewHotkeyManager(onPress func()) *HotkeyManager {
	return &HotkeyManager{
		onPress: onPress,
		status: HotkeyStatus{
			Hotkey: "Alt+A",
		},
	}
}

func (m *HotkeyManager) GetStatus() HotkeyStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.status
}

// Apply 启动或重新应用全局热键配置；如果与其他应用冲突则静默失效
func (m *HotkeyManager) Apply(enabled bool, hotkeyStr string) HotkeyStatus {
	if strings.TrimSpace(hotkeyStr) == "" {
		hotkeyStr = "Alt+A"
	}
	m.Stop()

	if !enabled {
		st := HotkeyStatus{
			Enabled:    false,
			Hotkey:     hotkeyStr,
			Registered: false,
			Conflict:   false,
			Message:    "全局截图快捷键已关闭",
		}
		m.mu.Lock()
		m.status = st
		m.mu.Unlock()
		return st
	}

	mods, vk, err := ParseHotkey(hotkeyStr)
	if err != nil {
		st := HotkeyStatus{
			Enabled:    true,
			Hotkey:     hotkeyStr,
			Registered: false,
			Conflict:   false,
			Message:    err.Error(),
		}
		m.mu.Lock()
		m.status = st
		m.mu.Unlock()
		return st
	}

	readyCh := make(chan HotkeyStatus, 1)
	m.stopOnce = sync.Once{}

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid, _, _ := procGetCurrentThreadId.Call()
		m.mu.Lock()
		m.threadID = uint32(tid)
		m.mu.Unlock()

		ret, _, _ := procRegisterHotKey.Call(0, hotkeyID, uintptr(mods|modNoRepeat), uintptr(vk))
		if ret == 0 {
			// 冲突时静默失效，绝不抢占其他程序
			st := HotkeyStatus{
				Enabled:    true,
				Hotkey:     hotkeyStr,
				Registered: false,
				Conflict:   true,
				Message:    fmt.Sprintf("快捷键 %s 已被其他应用占用，已自动静默失效（可改绑其他快捷键）", hotkeyStr),
			}
			m.mu.Lock()
			m.status = st
			m.threadID = 0
			m.mu.Unlock()
			readyCh <- st
			return
		}

		st := HotkeyStatus{
			Enabled:    true,
			Hotkey:     hotkeyStr,
			Registered: true,
			Conflict:   false,
			Message:    fmt.Sprintf("全局快捷键 %s 已生效", hotkeyStr),
		}
		m.mu.Lock()
		m.status = st
		m.mu.Unlock()
		readyCh <- st

		defer procUnregisterHotKey.Call(0, hotkeyID)

		var msg winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			if msg.Message == wmHotkey && msg.WParam == hotkeyID {
				if m.onPress != nil {
					go m.onPress()
				}
			}
		}

		m.mu.Lock()
		m.threadID = 0
		m.mu.Unlock()
	}()

	return <-readyCh
}

func (m *HotkeyManager) Stop() {
	m.mu.RLock()
	tid := m.threadID
	m.mu.RUnlock()
	if tid != 0 {
		procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
	}
}

// ParseHotkey 解析如 "Alt+A", "Ctrl+Shift+A", "F1" 为 Windows 修饰键与虚拟键码
func ParseHotkey(combo string) (uint32, uint32, error) {
	parts := strings.Split(strings.ToUpper(strings.TrimSpace(combo)), "+")
	var mods uint32
	var keyToken string

	for _, raw := range parts {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		switch p {
		case "ALT":
			mods |= modAlt
		case "CTRL", "CONTROL":
			mods |= modControl
		case "SHIFT":
			mods |= modShift
		case "WIN", "META", "SUPER":
			mods |= modWin
		default:
			keyToken = p
		}
	}

	if keyToken == "" {
		return 0, 0, fmt.Errorf("无效快捷键：%s", combo)
	}

	var vk uint32
	if len(keyToken) == 1 {
		ch := keyToken[0]
		if (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			vk = uint32(ch)
		}
	} else if strings.HasPrefix(keyToken, "F") {
		var num int
		if _, err := fmt.Sscanf(keyToken, "F%d", &num); err == nil && num >= 1 && num <= 12 {
			vk = uint32(0x70 + num - 1) // VK_F1..VK_F12
		}
	} else {
		switch keyToken {
		case "PRINTSCREEN", "PRTSC":
			vk = 0x2C
		case "SPACE":
			vk = 0x20
		}
	}

	if vk == 0 {
		return 0, 0, fmt.Errorf("不支持的按键：%s", keyToken)
	}
	return mods, vk, nil
}
