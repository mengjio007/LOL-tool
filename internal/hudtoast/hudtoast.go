package hudtoast

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Kind controls the accent color of the compact floating HUD pill.
type Kind string

const (
	KindSuccess Kind = "success" // Emerald glow (ARAM auto-swap succeeded)
	KindWarn    Kind = "warn"    // Amber/Gold glow (favorite champion appeared on bench)
	KindInfo    Kind = "info"    // Studio Blue glow (general game HUD notice)
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW      = user32.NewProc("RegisterClassExW")
	procCreateWindowExW       = user32.NewProc("CreateWindowExW")
	procDestroyWindow         = user32.NewProc("DestroyWindow")
	procShowWindow            = user32.NewProc("ShowWindow")
	procUpdateLayeredWindow   = user32.NewProc("UpdateLayeredWindow")
	procDefWindowProcW        = user32.NewProc("DefWindowProcW")
	procPeekMessageW          = user32.NewProc("PeekMessageW")
	procTranslateMessage      = user32.NewProc("TranslateMessage")
	procDispatchMessageW      = user32.NewProc("DispatchMessageW")
	procFindWindowW           = user32.NewProc("FindWindowW")
	procGetWindowRect         = user32.NewProc("GetWindowRect")
	procIsIconic              = user32.NewProc("IsIconic")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	procGetDC                 = user32.NewProc("GetDC")
	procReleaseDC             = user32.NewProc("ReleaseDC")
	procGetModuleHandleW      = kernel32.NewProc("GetModuleHandleW")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")

	// GDI+ flat API for crisp anti-aliased rounded pill + typography
	procGdiplusStartup              = gdiplus.NewProc("GdiplusStartup")
	procGdipCreateFromHDC           = gdiplus.NewProc("GdipCreateFromHDC")
	procGdipDeleteGraphics          = gdiplus.NewProc("GdipDeleteGraphics")
	procGdipSetSmoothingMode        = gdiplus.NewProc("GdipSetSmoothingMode")
	procGdipSetTextRenderingHint    = gdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipCreatePath              = gdiplus.NewProc("GdipCreatePath")
	procGdipDeletePath              = gdiplus.NewProc("GdipDeletePath")
	procGdipAddPathArc              = gdiplus.NewProc("GdipAddPathArc")
	procGdipClosePathFigure         = gdiplus.NewProc("GdipClosePathFigure")
	procGdipCreateSolidFill         = gdiplus.NewProc("GdipCreateSolidFill")
	procGdipDeleteBrush             = gdiplus.NewProc("GdipDeleteBrush")
	procGdipFillPath                = gdiplus.NewProc("GdipFillPath")
	procGdipFillEllipse             = gdiplus.NewProc("GdipFillEllipse")
	procGdipCreatePen1              = gdiplus.NewProc("GdipCreatePen1")
	procGdipDeletePen               = gdiplus.NewProc("GdipDeletePen")
	procGdipDrawPath                = gdiplus.NewProc("GdipDrawPath")
	procGdipCreateFontFamilyFromName = gdiplus.NewProc("GdipCreateFontFamilyFromName")
	procGdipDeleteFontFamily        = gdiplus.NewProc("GdipDeleteFontFamily")
	procGdipCreateFont              = gdiplus.NewProc("GdipCreateFont")
	procGdipDeleteFont              = gdiplus.NewProc("GdipDeleteFont")
	procGdipCreateStringFormat      = gdiplus.NewProc("GdipCreateStringFormat")
	procGdipDeleteStringFormat      = gdiplus.NewProc("GdipDeleteStringFormat")
	procGdipSetStringFormatAlign    = gdiplus.NewProc("GdipSetStringFormatAlign")
	procGdipSetStringFormatLineAlign = gdiplus.NewProc("GdipSetStringFormatLineAlign")
	procGdipDrawString              = gdiplus.NewProc("GdipDrawString")
)

const (
	wsPopup          = 0x80000000
	wsExTopmost      = 0x00000008
	wsExTransparent  = 0x00000020
	wsExToolWindow   = 0x00000080
	wsExLayered      = 0x00080000
	wsExNoActivate   = 0x08000000
	swShowNA         = 8
	ulwAlpha         = 0x00000002
	acSrcOver        = 0x00
	acSrcAlpha       = 0x01
	pmRemove         = 0x0001
	smCxScreen       = 0
	smCyScreen       = 1
	smoothingModeAA  = 4 // SmoothingModeAntiAlias
	textRenderAA     = 4 // TextRenderingHintAntiAliasGridFit
	unitPixel        = 2
	fontStyleRegular = 0
	fontStyleBold    = 1
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type size struct {
	CX, CY int32
}

type blendFunction struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type rectF struct {
	X, Y, Width, Height float32
}

var (
	initOnce     sync.Once
	gdiplusToken uintptr
	classNamePtr *uint16
	showMu       sync.Mutex
	activeSeq    uint64
)

func ensureInit() {
	initOnce.Do(func() {
		var in gdiplusStartupInput
		in.GdiplusVersion = 1
		_, _, _ = procGdiplusStartup.Call(
			uintptr(unsafe.Pointer(&gdiplusToken)),
			uintptr(unsafe.Pointer(&in)),
			0,
		)

		cls, _ := syscall.UTF16PtrFromString("GameHubHUDToastOverlay")
		classNamePtr = cls
		hInst, _, _ := procGetModuleHandleW.Call(0)
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			LpfnWndProc:   syscall.NewCallback(wndProc),
			HInstance:     hInst,
			LpszClassName: cls,
		}
		_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
}

func wndProc(hwnd uintptr, umsg uint32, wparam, lparam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(umsg), wparam, lparam)
	return r
}

func f32bits(v float32) uintptr {
	return uintptr(*(*uint32)(unsafe.Pointer(&v)))
}

// FindLOLAnchorRect locates the visible League of Legends client (champ select) or in-game window.
// Returns (rect, true) if a visible non-minimized LOL window is found.
func FindLOLAnchorRect() (rect, bool) {
	candidates := []struct {
		className string
		title     string
	}{
		{"RCLIENT", "League of Legends"},
		{"RCLIENT", ""},
		{"RiotWindowClass", ""},
	}
	for _, c := range candidates {
		var clsPtr, titlePtr uintptr
		if c.className != "" {
			p, _ := syscall.UTF16PtrFromString(c.className)
			clsPtr = uintptr(unsafe.Pointer(p))
		}
		if c.title != "" {
			p, _ := syscall.UTF16PtrFromString(c.title)
			titlePtr = uintptr(unsafe.Pointer(p))
		}
		hwnd, _, _ := procFindWindowW.Call(clsPtr, titlePtr)
		if hwnd == 0 {
			continue
		}
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		min, _, _ := procIsIconic.Call(hwnd)
		if vis == 0 || min != 0 {
			continue
		}
		var rc rect
		ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		if ok != 0 && (rc.Right-rc.Left) > 300 && (rc.Bottom-rc.Top) > 200 {
			return rc, true
		}
	}
	return rect{}, false
}

// ShowOverLOL displays a sleek, compact, click-through floating pill centered at the top of
// the League of Legends client window (or primary monitor top-center if LOL is not open).
// Non-blocking: runs on its own locked Win32 UI goroutine and smoothly fades in/out.
func ShowOverLOL(badge, message string, kind Kind, hold time.Duration) {
	if hold <= 0 {
		hold = 2600 * time.Millisecond
	}
	showMu.Lock()
	activeSeq++
	mySeq := activeSeq
	showMu.Unlock()

	go runToastWindow(badge, message, kind, hold, mySeq)
}

func runToastWindow(badge, message string, kind Kind, hold time.Duration, mySeq uint64) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ensureInit()

	// Compact pill dimensions auto-sized to content (slim 38px tall so it never blocks champ select!)
	runeCount := len([]rune(badge)) + len([]rune(message))
	width := int32(118 + runeCount*13)
	if width < 210 {
		width = 210
	}
	if width > 420 {
		width = 420
	}
	const height int32 = 38

	// Compute target position: horizontally centered at the top of LOL client window (just inside title band)
	var x, y int32
	if lolRc, ok := FindLOLAnchorRect(); ok {
		x = lolRc.Left + ((lolRc.Right-lolRc.Left)-width)/2
		y = lolRc.Top + 12
	} else {
		sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
		x = (int32(sw) - width) / 2
		y = 32
	}

	hInst, _, _ := procGetModuleHandleW.Call(0)
	exStyle := uintptr(wsExTopmost | wsExToolWindow | wsExNoActivate | wsExTransparent | wsExLayered)
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(classNamePtr)),
		0,
		wsPopup,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return
	}
	defer procDestroyWindow.Call(hwnd)

	// Create 32-bit premultiplied ARGB offscreen DIB and render anti-aliased pill via GDI+
	screenDC, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screenDC)
	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	defer procDeleteDC.Call(memDC)

	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bitmapInfoHeader{}))
	bi.BmiHeader.BiWidth = width
	bi.BmiHeader.BiHeight = -height // top-down DIB
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32

	var bits unsafe.Pointer
	hBmp, _, _ := procCreateDIBSection.Call(memDC, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hBmp == 0 {
		return
	}
	defer procDeleteObject.Call(hBmp)
	oldBmp, _, _ := procSelectObject.Call(memDC, hBmp)
	defer procSelectObject.Call(memDC, oldBmp)

	renderPillGDIPlus(memDC, float32(width), float32(height), badge, message, kind)

	ptSrc := point{0, 0}
	sz := size{width, height}
	applyAlpha := func(alpha byte, curY int32) {
		ptDst := point{x, curY}
		bf := blendFunction{
			BlendOp:             acSrcOver,
			SourceConstantAlpha: alpha,
			AlphaFormat:         acSrcAlpha,
		}
		_, _, _ = procUpdateLayeredWindow.Call(
			hwnd,
			screenDC,
			uintptr(unsafe.Pointer(&ptDst)),
			uintptr(unsafe.Pointer(&sz)),
			memDC,
			uintptr(unsafe.Pointer(&ptSrc)),
			0,
			uintptr(unsafe.Pointer(&bf)),
			ulwAlpha,
		)
	}

	applyAlpha(0, y-6)
	_, _, _ = procShowWindow.Call(hwnd, swShowNA)

	pumpMessages := func() {
		var m msg
		for {
			has, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), hwnd, 0, 0, pmRemove)
			if has == 0 {
				break
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
		}
	}

	isSuperseded := func() bool {
		showMu.Lock()
		defer showMu.Unlock()
		return activeSeq != mySeq
	}

	// Smooth 160ms slide+fade in
	for step := 1; step <= 8; step++ {
		if isSuperseded() {
			return
		}
		a := byte(step * 255 / 8)
		off := int32((8 - step) * 6 / 8)
		applyAlpha(a, y-off)
		pumpMessages()
		time.Sleep(20 * time.Millisecond)
	}

	// Hold visible while checking if superseded by a newer swap
	deadline := time.Now().Add(hold)
	for time.Now().Before(deadline) {
		if isSuperseded() {
			return
		}
		pumpMessages()
		time.Sleep(40 * time.Millisecond)
	}

	// Smooth 280ms fade out
	for step := 9; step >= 0; step-- {
		a := byte(step * 255 / 10)
		applyAlpha(a, y)
		pumpMessages()
		time.Sleep(28 * time.Millisecond)
	}
}

func renderPillGDIPlus(hdc uintptr, w, h float32, badge, message string, kind Kind) {
	var g uintptr
	if r, _, _ := procGdipCreateFromHDC.Call(hdc, uintptr(unsafe.Pointer(&g))); r != 0 || g == 0 {
		return
	}
	defer procGdipDeleteGraphics.Call(g)

	_, _, _ = procGdipSetSmoothingMode.Call(g, smoothingModeAA)
	_, _, _ = procGdipSetTextRenderingHint.Call(g, textRenderAA)

	// Accent color palette matching Apple/Hextech aesthetic
	var accentARGB uint32 = 0xFF10B981 // emerald-500
	var borderARGB uint32 = 0xCC10B981
	var glowARGB uint32 = 0x4410B981
	if kind == KindWarn {
		accentARGB = 0xFFF59E0B // amber-500
		borderARGB = 0xCCF59E0B
		glowARGB = 0x44F59E0B
	} else if kind == KindInfo {
		accentARGB = 0xFF3B82F6 // blue-500
		borderARGB = 0xCC3B82F6
		glowARGB = 0x443B82F6
	}

	// Build full rounded pill path (radius = (h-2)/2)
	var path uintptr
	_, _, _ = procGdipCreatePath.Call(0, uintptr(unsafe.Pointer(&path)))
	defer procGdipDeletePath.Call(path)

	pad := float32(1.5)
	diam := h - pad*2
	_, _, _ = procGdipAddPathArc.Call(path, f32bits(pad), f32bits(pad), f32bits(diam), f32bits(diam), f32bits(90), f32bits(180))
	_, _, _ = procGdipAddPathArc.Call(path, f32bits(w-pad-diam), f32bits(pad), f32bits(diam), f32bits(diam), f32bits(270), f32bits(180))
	_, _, _ = procGdipClosePathFigure.Call(path)

	// Frosted dark obsidian background (92% opacity)
	var bgBrush uintptr
	_, _, _ = procGdipCreateSolidFill.Call(0xEB12151C, uintptr(unsafe.Pointer(&bgBrush)))
	if bgBrush != 0 {
		_, _, _ = procGdipFillPath.Call(g, bgBrush, path)
		_, _, _ = procGdipDeleteBrush.Call(bgBrush)
	}

	// Subtle crisp 1.2px accent border
	var borderPen uintptr
	_, _, _ = procGdipCreatePen1.Call(uintptr(borderARGB), f32bits(1.2), unitPixel, uintptr(unsafe.Pointer(&borderPen)))
	if borderPen != 0 {
		_, _, _ = procGdipDrawPath.Call(g, borderPen, path)
		_, _, _ = procGdipDeletePen.Call(borderPen)
	}

	// Left glowing status dot
	dotX := float32(14)
	dotY := (h - 8) / 2
	var glowBrush, dotBrush uintptr
	_, _, _ = procGdipCreateSolidFill.Call(uintptr(glowARGB), uintptr(unsafe.Pointer(&glowBrush)))
	if glowBrush != 0 {
		_, _, _ = procGdipFillEllipse.Call(g, glowBrush, f32bits(dotX-3), f32bits(dotY-3), f32bits(14), f32bits(14))
		_, _, _ = procGdipDeleteBrush.Call(glowBrush)
	}
	_, _, _ = procGdipCreateSolidFill.Call(uintptr(accentARGB), uintptr(unsafe.Pointer(&dotBrush)))
	if dotBrush != 0 {
		_, _, _ = procGdipFillEllipse.Call(g, dotBrush, f32bits(dotX), f32bits(dotY), f32bits(8), f32bits(8))
		_, _, _ = procGdipDeleteBrush.Call(dotBrush)
	}

	// Draw crisp text ("Microsoft YaHei UI")
	fontName, _ := syscall.UTF16PtrFromString("Microsoft YaHei UI")
	var family uintptr
	_, _, _ = procGdipCreateFontFamilyFromName.Call(uintptr(unsafe.Pointer(fontName)), 0, uintptr(unsafe.Pointer(&family)))
	if family == 0 {
		fallback, _ := syscall.UTF16PtrFromString("Segoe UI")
		_, _, _ = procGdipCreateFontFamilyFromName.Call(uintptr(unsafe.Pointer(fallback)), 0, uintptr(unsafe.Pointer(&family)))
	}
	if family == 0 {
		return
	}
	defer procGdipDeleteFontFamily.Call(family)

	var fontBold uintptr
	_, _, _ = procGdipCreateFont.Call(family, f32bits(13.0), fontStyleBold, unitPixel, uintptr(unsafe.Pointer(&fontBold)))
	if fontBold == 0 {
		return
	}
	defer procGdipDeleteFont.Call(fontBold)

	var sf uintptr
	_, _, _ = procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&sf)))
	if sf != 0 {
		defer procGdipDeleteStringFormat.Call(sf)
		_, _, _ = procGdipSetStringFormatAlign.Call(sf, 0)     // Left
		_, _, _ = procGdipSetStringFormatLineAlign.Call(sf, 1) // Vertical Center
	}

	fullText := message
	if badge != "" {
		fullText = fmt.Sprintf("%s · %s", badge, message)
	}
	u16, _ := syscall.UTF16FromString(fullText)
	strLen := len(u16) - 1
	if strLen <= 0 {
		return
	}

	var textBrush uintptr
	_, _, _ = procGdipCreateSolidFill.Call(0xFFF8FAFC, uintptr(unsafe.Pointer(&textBrush)))
	if textBrush != 0 {
		layout := rectF{X: 30, Y: 0, Width: w - 42, Height: h}
		_, _, _ = procGdipDrawString.Call(
			g,
			uintptr(unsafe.Pointer(&u16[0])),
			uintptr(strLen),
			fontBold,
			uintptr(unsafe.Pointer(&layout)),
			sf,
			textBrush,
		)
		_, _, _ = procGdipDeleteBrush.Call(textBrush)
	}
}
