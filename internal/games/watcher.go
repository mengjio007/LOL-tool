package games

import (
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// RunningGameInfo 描述一个正在运行中的游戏模块状态
type RunningGameInfo struct {
	ModuleID    string `json:"moduleId"`    // lol / pubg / cs2 / ow2 / singleplayer
	DisplayName string `json:"displayName"` // 游戏名
	ProcessName string `json:"processName"` // 命中的进程名
	GameID      int64  `json:"gameId"`      // 单机游戏 ID（非单机为 0）
	StartedAt   string `json:"startedAt"`
}

// CustomProcessTarget 允许单机游戏库动态注册要监听的 exe
type CustomProcessTarget struct {
	GameID      int64
	DisplayName string
	ExeName     string
}

type Watcher struct {
	mu            sync.RWMutex
	running       map[string]RunningGameInfo // key: moduleId 或 sp:<id>
	customTargets []CustomProcessTarget
	stopCh        chan struct{}
	onChange      func(list []RunningGameInfo, newlyLaunched *RunningGameInfo)
}

func NewWatcher(onChange func(list []RunningGameInfo, newlyLaunched *RunningGameInfo)) *Watcher {
	return &Watcher{
		running:  make(map[string]RunningGameInfo),
		stopCh:   make(chan struct{}),
		onChange: onChange,
	}
}

func (w *Watcher) SetCustomTargets(targets []CustomProcessTarget) {
	w.mu.Lock()
	w.customTargets = append([]CustomProcessTarget{}, targets...)
	w.mu.Unlock()
}

func (w *Watcher) Start() {
	go func() {
		w.scanOnce()
		ticker := time.NewTicker(4 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-w.stopCh:
				return
			case <-ticker.C:
				w.scanOnce()
			}
		}
	}()
}

func (w *Watcher) Stop() {
	select {
	case <-w.stopCh:
	default:
		close(w.stopCh)
	}
}

func (w *Watcher) GetRunningGames() []RunningGameInfo {
	w.mu.RLock()
	defer w.mu.RUnlock()
	res := make([]RunningGameInfo, 0, len(w.running))
	for _, info := range w.running {
		res = append(res, info)
	}
	return res
}

func (w *Watcher) scanOnce() {
	procs := listRunningProcesses()
	if len(procs) == 0 {
		return
	}

	next := make(map[string]RunningGameInfo)
	nowStr := time.Now().Format("15:04:05")

	builtinRules := []struct {
		moduleID string
		name     string
		exes     []string
	}{
		{moduleID: "lol", name: "英雄联盟", exes: []string{"league of legends.exe", "leagueclientux.exe"}},
		{moduleID: "pubg", name: "PUBG", exes: []string{"tslgame.exe"}},
		{moduleID: "cs2", name: "CS2", exes: []string{"cs2.exe"}},
		{moduleID: "ow2", name: "守望先锋 2", exes: []string{"overwatch.exe"}},
	}

	for _, rule := range builtinRules {
		for _, exe := range rule.exes {
			if procs[exe] {
				next[rule.moduleID] = RunningGameInfo{
					ModuleID:    rule.moduleID,
					DisplayName: rule.name,
					ProcessName: exe,
					StartedAt:   nowStr,
				}
				break
			}
		}
	}

	w.mu.RLock()
	customs := append([]CustomProcessTarget{}, w.customTargets...)
	w.mu.RUnlock()

	for _, c := range customs {
		exe := strings.ToLower(strings.TrimSpace(c.ExeName))
		if exe == "" {
			continue
		}
		if !strings.HasSuffix(exe, ".exe") {
			exe += ".exe"
		}
		if procs[exe] {
			key := "singleplayer:" + exe
			next[key] = RunningGameInfo{
				ModuleID:    "singleplayer",
				DisplayName: c.DisplayName,
				ProcessName: exe,
				GameID:      c.GameID,
				StartedAt:   nowStr,
			}
		}
	}

	w.mu.Lock()
	changed := len(next) != len(w.running)
	var newlyLaunched *RunningGameInfo
	for k, v := range next {
		if old, exists := w.running[k]; exists {
			v.StartedAt = old.StartedAt
			next[k] = v
		} else {
			changed = true
			if newlyLaunched == nil {
				cp := v
				newlyLaunched = &cp
			}
		}
	}
	w.running = next
	snapshot := make([]RunningGameInfo, 0, len(next))
	for _, v := range next {
		snapshot = append(snapshot, v)
	}
	w.mu.Unlock()

	if changed && w.onChange != nil {
		w.onChange(snapshot, newlyLaunched)
	}
}

// --- Windows Toolhelp32 Snapshot 零黑框快速进程枚举 ---

var (
	modKernel32                  = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snapshot = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = modKernel32.NewProc("Process32FirstW")
	procProcess32NextW           = modKernel32.NewProc("Process32NextW")
)

const th32csSnapProcess = 0x00000002

type processEntry32W struct {
	Size              uint32
	Usage             uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	Threads           uint32
	ParentProcessID   uint32
	PriClassBase      int32
	Flags             uint32
	ExeFile           [260]uint16
}

func listRunningProcesses() map[string]bool {
	result := make(map[string]bool, 128)
	handle, _, _ := procCreateToolhelp32Snapshot.Call(th32csSnapProcess, 0)
	if handle == 0 || handle == ^uintptr(0) {
		return result
	}
	defer syscall.CloseHandle(syscall.Handle(handle))

	var entry processEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))

	ret, _, _ := procProcess32FirstW.Call(handle, uintptr(unsafe.Pointer(&entry)))
	for ret != 0 {
		name := strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:]))
		if name != "" {
			result[name] = true
		}
		ret, _, _ = procProcess32NextW.Call(handle, uintptr(unsafe.Pointer(&entry)))
	}
	return result
}
