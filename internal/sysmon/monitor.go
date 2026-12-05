package sysmon

import (
	"fmt"
	"math"
	"net"
	"os/exec"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

type SystemHealth struct {
	CPUPercent    float64 `json:"cpuPercent"`
	MemUsedGB     float64 `json:"memUsedGb"`
	MemTotalGB    float64 `json:"memTotalGb"`
	MemPercent    int     `json:"memPercent"`
	PingMs        int     `json:"pingMs"`
	JitterMs      int     `json:"jitterMs"`
	NetworkStatus string  `json:"networkStatus"` // "excellent", "good", "unstable", "offline"
	ProbeTarget   string  `json:"probeTarget"`
	CheckedAt     string  `json:"checkedAt"`
}

var (
	modKernel32              = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx = modKernel32.NewProc("GlobalMemoryStatusEx")
	procGetSystemTimes       = modKernel32.NewProc("GetSystemTimes")

	cpuMu        sync.Mutex
	prevIdle     uint64
	prevKernel   uint64
	prevUser     uint64
	hasPrevTimes bool
)

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

type fileTime struct {
	LowDateTime  uint32
	HighDateTime uint32
}

func (ft fileTime) uint64() uint64 {
	return (uint64(ft.HighDateTime) << 32) | uint64(ft.LowDateTime)
}

func readMemoryStats() (usedGB, totalGB float64, percent int) {
	var mem memoryStatusEx
	mem.Length = uint32(unsafe.Sizeof(mem))
	ret, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&mem)))
	if ret == 0 || mem.TotalPhys == 0 {
		return 0, 0, 0
	}
	const gb = 1024 * 1024 * 1024
	totalGB = math.Round((float64(mem.TotalPhys)/gb)*10) / 10
	usedGB = math.Round((float64(mem.TotalPhys-mem.AvailPhys)/gb)*10) / 10
	percent = int(mem.MemoryLoad)
	return usedGB, totalGB, percent
}

func readCPUPercent() float64 {
	var idle, kernel, user fileTime
	ret, _, _ := procGetSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle)),
		uintptr(unsafe.Pointer(&kernel)),
		uintptr(unsafe.Pointer(&user)),
	)
	if ret == 0 {
		return 0
	}

	curIdle := idle.uint64()
	curKernel := kernel.uint64()
	curUser := user.uint64()

	cpuMu.Lock()
	defer cpuMu.Unlock()

	if !hasPrevTimes {
		prevIdle, prevKernel, prevUser = curIdle, curKernel, curUser
		hasPrevTimes = true
		// Take a short 120ms delta sample on first call so first reading is real
		cpuMu.Unlock()
		time.Sleep(120 * time.Millisecond)
		var idle2, kernel2, user2 fileTime
		r2, _, _ := procGetSystemTimes.Call(
			uintptr(unsafe.Pointer(&idle2)),
			uintptr(unsafe.Pointer(&kernel2)),
			uintptr(unsafe.Pointer(&user2)),
		)
		cpuMu.Lock()
		if r2 == 0 {
			return 0
		}
		curIdle = idle2.uint64()
		curKernel = kernel2.uint64()
		curUser = user2.uint64()
	}

	dIdle := curIdle - prevIdle
	dKernel := curKernel - prevKernel
	dUser := curUser - prevUser
	prevIdle, prevKernel, prevUser = curIdle, curKernel, curUser

	total := dKernel + dUser
	if total == 0 {
		return 0
	}
	busy := float64(total-dIdle) * 100.0 / float64(total)
	if busy < 0 {
		busy = 0
	}
	if busy > 100 {
		busy = 100
	}
	return math.Round(busy*10) / 10
}

// ClassifyNetwork classifies average RTT & jitter into a clear quality tier
func ClassifyNetwork(avgPingMs, jitterMs int, okCount int) string {
	if okCount == 0 {
		return "offline"
	}
	if avgPingMs <= 45 && jitterMs <= 12 {
		return "excellent"
	}
	if avgPingMs <= 95 && jitterMs <= 30 {
		return "good"
	}
	return "unstable"
}

func probeNetwork() (avgMs int, jitterMs int, status string, target string) {
	targets := []struct {
		addr  string
		label string
	}{
		{"223.5.5.5:53", "AliDNS (223.5.5.5)"},
		{"119.29.29.29:53", "DNSPod (119.29.29.29)"},
		{"1.1.1.1:443", "Cloudflare (1.1.1.1)"},
	}

	for _, t := range targets {
		var samples []int
		for i := 0; i < 3; i++ {
			start := time.Now()
			conn, err := net.DialTimeout("tcp", t.addr, 900*time.Millisecond)
			if err == nil {
				elapsed := int(time.Since(start).Milliseconds())
				if elapsed < 1 {
					elapsed = 1
				}
				samples = append(samples, elapsed)
				_ = conn.Close()
			}
		}
		if len(samples) > 0 {
			sum := 0
			minV, maxV := samples[0], samples[0]
			for _, v := range samples {
				sum += v
				if v < minV {
					minV = v
				}
				if v > maxV {
					maxV = v
				}
			}
			avg := sum / len(samples)
			jit := maxV - minV
			return avg, jit, ClassifyNetwork(avg, jit, len(samples)), t.label
		}
	}
	return 0, 0, "offline", "N/A"
}

// CheckHealth collects CPU, RAM, and network RTT/jitter
func CheckHealth() SystemHealth {
	usedGB, totalGB, memPct := readMemoryStats()
	cpuPct := readCPUPercent()
	pingMs, jitterMs, netStatus, target := probeNetwork()

	return SystemHealth{
		CPUPercent:    cpuPct,
		MemUsedGB:     usedGB,
		MemTotalGB:    totalGB,
		MemPercent:    memPct,
		PingMs:        pingMs,
		JitterMs:      jitterMs,
		NetworkStatus: netStatus,
		ProbeTarget:   target,
		CheckedAt:     time.Now().Format("15:04:05"),
	}
}

// ScheduleShutdown schedules a Windows shutdown in delaySeconds (cancellable via CancelShutdown)
func ScheduleShutdown(delaySeconds int) error {
	if delaySeconds < 30 {
		delaySeconds = 60
	}
	cmd := exec.Command("shutdown", "/s", "/t", fmt.Sprintf("%d", delaySeconds), "/c", "LOL智能助手：本局已结束，将在倒计时后自动关机（可在助手中一键取消）")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

// CancelShutdown cancels any pending Windows scheduled shutdown
func CancelShutdown() error {
	cmd := exec.Command("shutdown", "/a")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}
