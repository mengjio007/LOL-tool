//go:build windows

package tray

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

const (
	wmApp            = 0x8000
	wmTrayCallback   = wmApp + 1
	wmDestroy        = 0x0002
	wmClose          = 0x0010
	wmCommand        = 0x0111
	wmLButtonUp      = 0x0202
	wmLButtonDblClk  = 0x0203
	wmRButtonUp      = 0x0205
	wmNull           = 0x0000

	nimAdd    = 0x00000000
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString    = 0x00000000
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020
	tpmReturnCmd   = 0x0100

	idMenuShow = 1001
	idMenuQuit = 1002

	idiApplication = 32512
	imageIcon      = 1
	lrDefaultSize  = 0x0040
	hwndMessage    = ^uintptr(2) // (HWND)-3
)

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct {
	x int32
	y int32
}

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

type notifyIconDataW struct {
	cbSize           uint32
	hWnd             uintptr
	uID              uint32
	uFlags           uint32
	uCallbackMessage uint32
	hIcon            uintptr
	szTip            [128]uint16
	dwState          uint32
	dwStateMask      uint32
	szInfo           [256]uint16
	uVersion         uint32
	szInfoTitle      [64]uint16
	dwInfoFlags      uint32
	guidItem         [16]byte
	hBalloonIcon     uintptr
}

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	shell32              = syscall.NewLazyDLL("shell32.dll")
	procRegisterClassExW = user32.NewProc("RegisterClassExW")
	procCreateWindowExW  = user32.NewProc("CreateWindowExW")
	procDefWindowProcW   = user32.NewProc("DefWindowProcW")
	procGetMessageW      = user32.NewProc("GetMessageW")
	procTranslateMessage = user32.NewProc("TranslateMessage")
	procDispatchMessageW = user32.NewProc("DispatchMessageW")
	procPostQuitMessage  = user32.NewProc("PostQuitMessage")
	procPostMessageW     = user32.NewProc("PostMessageW")
	procDestroyWindow    = user32.NewProc("DestroyWindow")
	procCreatePopupMenu  = user32.NewProc("CreatePopupMenu")
	procAppendMenuW      = user32.NewProc("AppendMenuW")
	procTrackPopupMenu   = user32.NewProc("TrackPopupMenu")
	procDestroyMenu      = user32.NewProc("DestroyMenu")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	procSetForegroundWnd = user32.NewProc("SetForegroundWindow")
	procLoadIconW        = user32.NewProc("LoadIconW")
	procLoadImageW       = user32.NewProc("LoadImageW")
	procGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	procShellNotifyIconW = shell32.NewProc("Shell_NotifyIconW")
)

var (
	activeMu   sync.Mutex
	activeTray *Tray
	wndProcCB  uintptr
)

// Tray manages a native Win32 notification-area icon without external dependencies.
type Tray struct {
	tooltip string
	onShow  func()
	onQuit  func()

	mu      sync.Mutex
	hwnd    uintptr
	started bool
	stopped bool
	readyCh chan struct{}
	nid     notifyIconDataW
}

func New(tooltip string, onShow, onQuit func()) *Tray {
	return &Tray{
		tooltip: tooltip,
		onShow:  onShow,
		onQuit:  onQuit,
		readyCh: make(chan struct{}),
	}
}

func copyTip(dst *[128]uint16, s string) {
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return
	}
	n := len(u)
	if n > len(dst) {
		n = len(dst)
		u[n-1] = 0
	}
	copy(dst[:], u[:n])
}

func loadAppIcon(hInstance uintptr) uintptr {
	// Wails embeds the app icon with resource ID 3 (or 1 depending on toolchain); try 3, 1, then fallback.
	for _, id := range []uintptr{3, 1, 2} {
		h, _, _ := procLoadImageW.Call(hInstance, id, imageIcon, 0, 0, lrDefaultSize)
		if h != 0 {
			return h
		}
	}
	h, _, _ := procLoadIconW.Call(0, idiApplication)
	return h
}

func wndProc(hwnd uintptr, uMsg uint32, wParam, lParam uintptr) uintptr {
	activeMu.Lock()
	tr := activeTray
	activeMu.Unlock()

	if tr == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
		return r
	}

	switch uMsg {
	case wmTrayCallback:
		switch lParam {
		case wmLButtonUp, wmLButtonDblClk:
			if tr.onShow != nil {
				go tr.onShow()
			}
		case wmRButtonUp:
			tr.showContextMenu()
		}
		return 0
	case wmCommand:
		switch int(wParam & 0xFFFF) {
		case idMenuShow:
			if tr.onShow != nil {
				go tr.onShow()
			}
		case idMenuQuit:
			if tr.onQuit != nil {
				go tr.onQuit()
			}
		}
		return 0
	case wmClose:
		tr.removeIcon()
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		tr.removeIcon()
		procPostQuitMessage.Call(0)
		return 0
	}

	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(uMsg), wParam, lParam)
	return r
}

func (t *Tray) showContextMenu() {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	showTxt, _ := syscall.UTF16PtrFromString("显示主窗口")
	quitTxt, _ := syscall.UTF16PtrFromString("退出 LOL 智能助手")
	procAppendMenuW.Call(hMenu, mfString, idMenuShow, uintptr(unsafe.Pointer(showTxt)))
	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	procAppendMenuW.Call(hMenu, mfString, idMenuQuit, uintptr(unsafe.Pointer(quitTxt)))

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWnd.Call(t.hwnd)
	cmd, _, _ := procTrackPopupMenu.Call(
		hMenu,
		tpmRightButton|tpmBottomAlign|tpmReturnCmd,
		uintptr(pt.x),
		uintptr(pt.y),
		0,
		t.hwnd,
		0,
	)
	procPostMessageW.Call(t.hwnd, wmNull, 0, 0)

	switch int(cmd) {
	case idMenuShow:
		if t.onShow != nil {
			go t.onShow()
		}
	case idMenuQuit:
		if t.onQuit != nil {
			go t.onQuit()
		}
	}
}

func (t *Tray) removeIcon() {
	t.mu.Lock()
	nid := t.nid
	if nid.hWnd == 0 {
		t.mu.Unlock()
		return
	}
	t.nid.hWnd = 0
	t.mu.Unlock()
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

// Start launches the hidden message window and registers the tray icon.
func (t *Tray) Start() {
	t.mu.Lock()
	if t.started {
		t.mu.Unlock()
		return
	}
	t.started = true
	t.mu.Unlock()

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		activeMu.Lock()
		activeTray = t
		if wndProcCB == 0 {
			wndProcCB = syscall.NewCallback(wndProc)
		}
		cb := wndProcCB
		activeMu.Unlock()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		clsName, _ := syscall.UTF16PtrFromString("LOLHelperTrayWndClass")
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   cb,
			hInstance:     hInst,
			lpszClassName: clsName,
		}
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

		wndName, _ := syscall.UTF16PtrFromString("LOLHelperTrayWnd")
		hwnd, _, _ := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(clsName)),
			uintptr(unsafe.Pointer(wndName)),
			0,
			0, 0, 0, 0,
			hwndMessage,
			0,
			hInst,
			0,
		)
		if hwnd == 0 {
			close(t.readyCh)
			return
		}

		nid := notifyIconDataW{
			cbSize:           uint32(unsafe.Sizeof(notifyIconDataW{})),
			hWnd:             hwnd,
			uID:              1,
			uFlags:           nifMessage | nifIcon | nifTip,
			uCallbackMessage: wmTrayCallback,
			hIcon:            loadAppIcon(hInst),
		}
		copyTip(&nid.szTip, t.tooltip)
		procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))

		t.mu.Lock()
		t.hwnd = hwnd
		t.nid = nid
		t.mu.Unlock()
		close(t.readyCh)

		var m msg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
		t.removeIcon()
	}()
}

// Stop removes the tray icon and terminates the tray message loop.
func (t *Tray) Stop() {
	t.mu.Lock()
	if t.stopped || !t.started {
		t.mu.Unlock()
		return
	}
	t.stopped = true
	hwnd := t.hwnd
	t.mu.Unlock()

	t.removeIcon()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	activeMu.Lock()
	if activeTray == t {
		activeTray = nil
	}
	activeMu.Unlock()
}
