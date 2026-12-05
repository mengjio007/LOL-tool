package lcu

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	lolProcessName = "LeagueClientUx.exe"
	maxPath        = 260
)

var (
	modKernel32                  = syscall.NewLazyDLL("kernel32.dll")
	modNtdll                     = syscall.NewLazyDLL("ntdll.dll")
	procCreateToolhelp32Snapshot = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32First           = modKernel32.NewProc("Process32FirstW")
	procProcess32Next            = modKernel32.NewProc("Process32NextW")
	procOpenProcess              = modKernel32.NewProc("OpenProcess")
	procCloseHandle              = modKernel32.NewProc("CloseHandle")
	procReadProcessMemory         = modKernel32.NewProc("ReadProcessMemory")
	procQueryFullProcessImageName = modKernel32.NewProc("QueryFullProcessImageNameW")
	procNtQueryInfoProcess        = modNtdll.NewProc("NtQueryInformationProcess")

	portRegex  = regexp.MustCompile(`--app-port=(\d+)`)
	tokenRegex = regexp.MustCompile(`--remoting-auth-token=([\w-]+)`)
)

type PROCESSENTRY32W struct {
	Size              uint32
	CntUsage          uint32
	ProcessID         uint32
	DefaultHeapID     uintptr
	ModuleID          uint32
	CntThreads        uint32
	ParentProcessID   uint32
	PriorityClassBase int32
	Flags             uint32
	ExeFile           [maxPath]uint16
}

type unicodeString struct {
	Length        uint16
	MaximumLength uint16
	Buffer        uintptr
}

type processBasicInformation struct {
	ExitStatus                   uint32
	Reserved0                    uint32
	PebBaseAddress               uintptr
	AffinityMask                 uintptr
	BasePriority                 int32
	Reserved1                    uint32
	UniqueProcessId              uintptr
	InheritedFromUniqueProcessId uintptr
}

func findProcessID(targetName string) (uint32, error) {
	snapshot, _, _ := procCreateToolhelp32Snapshot.Call(0x00000002, 0)
	if int(snapshot) == -1 {
		return 0, errors.New("创建进程快照失败")
	}
	defer procCloseHandle.Call(snapshot)

	var entry PROCESSENTRY32W
	entry.Size = uint32(unsafe.Sizeof(entry))

	ret, _, _ := procProcess32First.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return 0, errors.New("遍历进程失败")
	}

	for {
		name := syscall.UTF16ToString(entry.ExeFile[:])
		if strings.EqualFold(name, targetName) {
			return entry.ProcessID, nil
		}
		ret, _, _ = procProcess32Next.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
		if ret == 0 {
			break
		}
	}
	return 0, fmt.Errorf("未检测到英雄联盟客户端 (%s)", targetName)
}

func getProcessExePath(pid uint32) (string, error) {
	// PROCESS_QUERY_LIMITED_INFORMATION = 0x1000, works across elevation boundaries on Windows
	hProcess, _, _ := procOpenProcess.Call(0x1000, 0, uintptr(pid))
	if hProcess == 0 {
		return "", fmt.Errorf("无法查询进程路径 PID %d", pid)
	}
	defer procCloseHandle.Call(hProcess)

	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	ret, _, _ := procQueryFullProcessImageName.Call(
		hProcess,
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if ret == 0 || size == 0 {
		return "", errors.New("QueryFullProcessImageNameW 失败")
	}
	return syscall.UTF16ToString(buf[:size]), nil
}

func parseLockfileContent(content string) (int, string, error) {
	parts := strings.Split(strings.TrimSpace(content), ":")
	if len(parts) < 5 {
		return 0, "", errors.New("lockfile 格式无效")
	}
	port, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil || port <= 0 {
		return 0, "", errors.New("lockfile 端口无效")
	}
	token := strings.TrimSpace(parts[3])
	if token == "" {
		return 0, "", errors.New("lockfile Token 为空")
	}
	return port, token, nil
}

func getCredentialsFromLockfile(pid uint32) (int, string, error) {
	var candidates []string
	if exePath, err := getProcessExePath(pid); err == nil && exePath != "" {
		dir := filepath.Dir(exePath)
		candidates = append(candidates,
			filepath.Join(dir, "lockfile"),
			filepath.Join(filepath.Dir(dir), "lockfile"),
		)
	}
	candidates = append(candidates,
		`C:\Riot Games\League of Legends\lockfile`,
		`D:\WeGameApps\英雄联盟\LeagueClient\lockfile`,
		`C:\WeGameApps\英雄联盟\LeagueClient\lockfile`,
		`E:\WeGameApps\英雄联盟\LeagueClient\lockfile`,
		`D:\英雄联盟\LeagueClient\lockfile`,
		`D:\League of Legends\lockfile`,
	)

	seen := make(map[string]bool, len(candidates))
	for _, p := range candidates {
		if seen[p] {
			continue
		}
		seen[p] = true
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if port, token, err := parseLockfileContent(string(data)); err == nil {
			return port, token, nil
		}
	}
	return 0, "", errors.New("未找到可读的 lockfile")
}

// GetProcessCommandLine retrieves the full command line of the target executable by inspecting its PEB
func GetProcessCommandLine(targetName string) (result string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("读取进程内存发生异常: %v", r)
		}
	}()

	pid, err := findProcessID(targetName)
	if err != nil {
		return "", err
	}

	// 打开进程读取命令行 (PROCESS_QUERY_INFORMATION | PROCESS_VM_READ = 0x0410)
	hProcess, _, _ := procOpenProcess.Call(0x0410, 0, uintptr(pid))
	if hProcess == 0 {
		return "", fmt.Errorf("打开进程 PID %d 失败，可能需要管理员权限", pid)
	}
	defer procCloseHandle.Call(hProcess)

	var pbi processBasicInformation
	var returnLength uint32
	status, _, _ := procNtQueryInfoProcess.Call(
		hProcess,
		0, // ProcessBasicInformation
		uintptr(unsafe.Pointer(&pbi)),
		uintptr(unsafe.Sizeof(pbi)),
		uintptr(unsafe.Pointer(&returnLength)),
	)
	if status != 0 {
		return "", fmt.Errorf("NtQueryInformationProcess 失败，状态码: 0x%X", status)
	}

	var processParamsAddr uintptr
	var bytesRead uintptr
	ret, _, _ := procReadProcessMemory.Call(
		hProcess,
		pbi.PebBaseAddress+0x20,
		uintptr(unsafe.Pointer(&processParamsAddr)),
		unsafe.Sizeof(processParamsAddr),
		uintptr(unsafe.Pointer(&bytesRead)),
	)
	if ret == 0 || processParamsAddr == 0 {
		return "", errors.New("读取 ProcessParameters 失败")
	}

	var cmdLine unicodeString
	ret, _, _ = procReadProcessMemory.Call(
		hProcess,
		processParamsAddr+0x70,
		uintptr(unsafe.Pointer(&cmdLine)),
		unsafe.Sizeof(cmdLine),
		uintptr(unsafe.Pointer(&bytesRead)),
	)
	if ret == 0 || cmdLine.Length < 2 || cmdLine.Buffer == 0 || cmdLine.Length > 65535 {
		return "", errors.New("读取 CommandLine 结构体失败或格式无效")
	}

	bufLen := cmdLine.Length / 2
	if bufLen == 0 {
		return "", errors.New("CommandLine 长度为0")
	}

	cmdBuf := make([]uint16, bufLen)
	ret, _, _ = procReadProcessMemory.Call(
		hProcess,
		cmdLine.Buffer,
		uintptr(unsafe.Pointer(&cmdBuf[0])),
		uintptr(cmdLine.Length),
		uintptr(unsafe.Pointer(&bytesRead)),
	)
	if ret == 0 {
		return "", errors.New("读取 CommandLine 字符串内容失败")
	}

	return syscall.UTF16ToString(cmdBuf), nil
}

// GetCredentials extracts the port and token from LeagueClientUx.exe (PEB first, then lockfile fallback)
func GetCredentials() (port int, token string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("提取客户端凭证异常: %v", r)
		}
	}()

	pid, err := findProcessID(lolProcessName)
	if err != nil {
		return 0, "", err
	}

	cmdline, cmdErr := GetProcessCommandLine(lolProcessName)
	if cmdErr == nil {
		portMatches := portRegex.FindStringSubmatch(cmdline)
		tokenMatches := tokenRegex.FindStringSubmatch(cmdline)
		if len(portMatches) >= 2 && len(tokenMatches) >= 2 {
			if p, convErr := strconv.Atoi(portMatches[1]); convErr == nil && p > 0 {
				return p, tokenMatches[1], nil
			}
		}
	}

	// Fallback: read lockfile (works even when LeagueClientUx.exe is elevated)
	if lfPort, lfToken, lfErr := getCredentialsFromLockfile(pid); lfErr == nil {
		return lfPort, lfToken, nil
	}

	if cmdErr != nil {
		return 0, "", cmdErr
	}
	return 0, "", errors.New("解析客户端端口或 Token 失败")
}
