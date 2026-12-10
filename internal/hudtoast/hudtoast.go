package hudtoast

import (
	"math"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// Kind controls the accent color of the compact floating HUD pill.
type Kind string

const (
	KindSuccess Kind = "success" // Emerald accent (ARAM auto-swap succeeded)
	KindWarn    Kind = "warn"    // Amber/Gold accent (favorite champion appeared on bench)
	KindInfo    Kind = "info"    // Studio Blue accent (general game HUD notice)
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	gdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procShowWindow          = user32.NewProc("ShowWindow")
	procUpdateLayeredWindow = user32.NewProc("UpdateLayeredWindow")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procPeekMessageW        = user32.NewProc("PeekMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procFindWindowW         = user32.NewProc("FindWindowW")
	procGetWindowRect       = user32.NewProc("GetWindowRect")
	procIsIconic            = user32.NewProc("IsIconic")
	procIsWindowVisible     = user32.NewProc("IsWindowVisible")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procGetDC               = user32.NewProc("GetDC")
	procReleaseDC           = user32.NewProc("ReleaseDC")
	procGetDpiForSystem     = user32.NewProc("GetDpiForSystem")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")

	// GDI+ flat API for Apple Dynamic Island style anti-aliased glass pill + gradient + soft shadow
	procGdiplusStartup               = gdiplus.NewProc("GdiplusStartup")
	procGdipCreateFromHDC            = gdiplus.NewProc("GdipCreateFromHDC")
	procGdipDeleteGraphics           = gdiplus.NewProc("GdipDeleteGraphics")
	procGdipSetSmoothingMode         = gdiplus.NewProc("GdipSetSmoothingMode")
	procGdipSetTextRenderingHint     = gdiplus.NewProc("GdipSetTextRenderingHint")
	procGdipCreatePath               = gdiplus.NewProc("GdipCreatePath")
	procGdipDeletePath               = gdiplus.NewProc("GdipDeletePath")
	procGdipAddPathArc               = gdiplus.NewProc("GdipAddPathArc")
	procGdipClosePathFigure          = gdiplus.NewProc("GdipClosePathFigure")
	procGdipCreateSolidFill          = gdiplus.NewProc("GdipCreateSolidFill")
	procGdipCreateLineBrush          = gdiplus.NewProc("GdipCreateLineBrush")
	procGdipDeleteBrush              = gdiplus.NewProc("GdipDeleteBrush")
	procGdipFillPath                 = gdiplus.NewProc("GdipFillPath")
	procGdipFillEllipse              = gdiplus.NewProc("GdipFillEllipse")
	procGdipCreatePen1               = gdiplus.NewProc("GdipCreatePen1")
	procGdipDeletePen                = gdiplus.NewProc("GdipDeletePen")
	procGdipDrawPath                 = gdiplus.NewProc("GdipDrawPath")
	procGdipCreateFontFamilyFromName = gdiplus.NewProc("GdipCreateFontFamilyFromName")
	procGdipDeleteFontFamily         = gdiplus.NewProc("GdipDeleteFontFamily")
	procGdipCreateFont               = gdiplus.NewProc("GdipCreateFont")
	procGdipDeleteFont               = gdiplus.NewProc("GdipDeleteFont")
	procGdipCreateStringFormat       = gdiplus.NewProc("GdipCreateStringFormat")
	procGdipDeleteStringFormat       = gdiplus.NewProc("GdipDeleteStringFormat")
	procGdipSetStringFormatAlign     = gdiplus.NewProc("GdipSetStringFormatAlign")
	procGdipSetStringFormatLineAlign = gdiplus.NewProc("GdipSetStringFormatLineAlign")
	procGdipDrawString               = gdiplus.NewProc("GdipDrawString")
	procGdipMeasureString            = gdiplus.NewProc("GdipMeasureString")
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
	smoothingModeAA  = 4 // SmoothingModeAntiAlias
	textRenderAA     = 3 // TextRenderingHintAntiAlias (smooth grayscale AA matching WebView2 -webkit-font-smoothing)
	unitPixel        = 2
	fontStyleRegular = 0
	fontStyleBold    = 1
	wrapModeTileFlip = 3
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type pointF struct {
	X, Y float32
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

// ShowOverLOL displays a sleek Apple Dynamic Island style click-through glass pill centered
// at the top of the LOL client window (or primary monitor top-center if LOL is not open).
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

// splitHighlight extracts an optional 【highlighted】 segment (e.g. "已为你换到【卡莎】" -> "已为你换到 ", "卡莎", "")
func splitHighlight(msg string) (prefix, highlight, suffix string) {
	sIdx := strings.Index(msg, "【")
	eIdx := strings.Index(msg, "】")
	if sIdx >= 0 && eIdx > sIdx {
		prefix = strings.TrimSpace(msg[:sIdx])
		highlight = strings.TrimSpace(msg[sIdx+len("【") : eIdx])
		suffix = strings.TrimSpace(msg[eIdx+len("】"):])
		return
	}
	return msg, "", ""
}

func getSystemDPIScale() float32 {
	if procGetDpiForSystem.Find() == nil {
		dpi, _, _ := procGetDpiForSystem.Call()
		if dpi >= 96 && dpi <= 288 {
			return float32(dpi) / 96.0
		}
	}
	return 1.25
}

func runToastWindow(badge, message string, kind Kind, hold time.Duration, mySeq uint64) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	ensureInit()

	scale := getSystemDPIScale()
	s := func(v float32) float32 { return v * scale }
	si := func(v float32) int32 { return int32(math.Round(float64(v * scale))) }

	shadowPad := si(12)
	pillH := si(44)
	canvasH := pillH + shadowPad*2

	// Measure exact pill width first so left & right padding are 100% symmetrical (zero trailing blank space!)
	prefix, highlight, suffix := splitHighlight(message)
	screenDC, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, screenDC)
	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	defer procDeleteDC.Call(memDC)

	measuredPillW := measureDynamicIslandWidth(memDC, scale, badge, prefix, highlight, suffix)
	pillW := int32(math.Ceil(float64(measuredPillW)))
	if pillW < si(180) {
		pillW = si(180)
	}
	if pillW > si(460) {
		pillW = si(460)
	}
	canvasW := pillW + shadowPad*2

	var x, y int32
	if lolRc, ok := FindLOLAnchorRect(); ok {
		x = lolRc.Left + ((lolRc.Right-lolRc.Left)-canvasW)/2
		y = lolRc.Top + si(14) - shadowPad
	} else {
		sw, _, _ := procGetSystemMetrics.Call(smCxScreen)
		x = (int32(sw) - canvasW) / 2
		y = si(32) - shadowPad
	}

	hInst, _, _ := procGetModuleHandleW.Call(0)
	exStyle := uintptr(wsExTopmost | wsExToolWindow | wsExNoActivate | wsExTransparent | wsExLayered)
	hwnd, _, _ := procCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(classNamePtr)),
		0,
		wsPopup,
		uintptr(x), uintptr(y), uintptr(canvasW), uintptr(canvasH),
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return
	}
	defer procDestroyWindow.Call(hwnd)

	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bitmapInfoHeader{}))
	bi.BmiHeader.BiWidth = canvasW
	bi.BmiHeader.BiHeight = -canvasH // top-down ARGB DIB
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

	renderDynamicIslandPill(memDC, float32(shadowPad), float32(shadowPad), float32(pillW), float32(pillH), scale, badge, prefix, highlight, suffix, kind)
	_ = s

	ptSrc := point{0, 0}
	sz := size{canvasW, canvasH}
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

	applyAlpha(0, y-10)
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

	// Buttery 200ms cubic ease-out slide-down + fade-in
	const inSteps = 12
	for step := 1; step <= inSteps; step++ {
		if isSuperseded() {
			return
		}
		t := float64(step) / float64(inSteps)
		eased := 1.0 - math.Pow(1.0-t, 3.0)
		a := byte(math.Round(eased * 255.0))
		off := int32(math.Round((1.0 - eased) * 10.0))
		applyAlpha(a, y-off)
		pumpMessages()
		time.Sleep(16 * time.Millisecond)
	}

	deadline := time.Now().Add(hold)
	for time.Now().Before(deadline) {
		if isSuperseded() {
			return
		}
		pumpMessages()
		time.Sleep(35 * time.Millisecond)
	}

	// Gentle 280ms ease-in upward fade-out
	const outSteps = 12
	for step := 1; step <= outSteps; step++ {
		t := float64(step) / float64(outSteps)
		eased := t * t
		a := byte(math.Round((1.0 - eased) * 255.0))
		off := int32(math.Round(eased * 6.0))
		applyAlpha(a, y-off)
		pumpMessages()
		time.Sleep(22 * time.Millisecond)
	}
}

func makePillPath(x, y, w, h float32) uintptr {
	var path uintptr
	_, _, _ = procGdipCreatePath.Call(0, uintptr(unsafe.Pointer(&path)))
	if path == 0 {
		return 0
	}
	d := h
	_, _, _ = procGdipAddPathArc.Call(path, f32bits(x), f32bits(y), f32bits(d), f32bits(d), f32bits(90), f32bits(180))
	_, _, _ = procGdipAddPathArc.Call(path, f32bits(x+w-d), f32bits(y), f32bits(d), f32bits(d), f32bits(270), f32bits(180))
	_, _, _ = procGdipClosePathFigure.Call(path)
	return path
}

func measureTextWidth(g, font, sf uintptr, text string) float32 {
	if text == "" {
		return 0
	}
	u16, _ := syscall.UTF16FromString(text)
	n := len(u16) - 1
	layout := rectF{X: 0, Y: 0, Width: 600, Height: 60}
	var out rectF
	_, _, _ = procGdipMeasureString.Call(
		g,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(n),
		font,
		uintptr(unsafe.Pointer(&layout)),
		sf,
		uintptr(unsafe.Pointer(&out)),
		0,
		0,
	)
	return out.Width
}

func drawTextAt(g, font, sf uintptr, argb uint32, x, y, w, h float32, text string) {
	if text == "" {
		return
	}
	u16, _ := syscall.UTF16FromString(text)
	n := len(u16) - 1
	var brush uintptr
	_, _, _ = procGdipCreateSolidFill.Call(uintptr(argb), uintptr(unsafe.Pointer(&brush)))
	if brush == 0 {
		return
	}
	defer procGdipDeleteBrush.Call(brush)
	layout := rectF{X: x, Y: y, Width: w, Height: h}
	_, _, _ = procGdipDrawString.Call(
		g,
		uintptr(unsafe.Pointer(&u16[0])),
		uintptr(n),
		font,
		uintptr(unsafe.Pointer(&layout)),
		sf,
		brush,
	)
}

func createPrimaryFontFamily() uintptr {
	for _, name := range []string{"Microsoft YaHei", "PingFang SC", "Microsoft YaHei UI", "Segoe UI"} {
		fn, _ := syscall.UTF16PtrFromString(name)
		var fam uintptr
		_, _, _ = procGdipCreateFontFamilyFromName.Call(uintptr(unsafe.Pointer(fn)), 0, uintptr(unsafe.Pointer(&fam)))
		if fam != 0 {
			return fam
		}
	}
	return 0
}

func measureDynamicIslandWidth(hdc uintptr, scale float32, badge, prefix, highlight, suffix string) float32 {
	var g uintptr
	if r, _, _ := procGdipCreateFromHDC.Call(hdc, uintptr(unsafe.Pointer(&g))); r != 0 || g == 0 {
		return 280 * scale
	}
	defer procGdipDeleteGraphics.Call(g)
	_, _, _ = procGdipSetTextRenderingHint.Call(g, textRenderAA)

	fam := createPrimaryFontFamily()
	if fam == 0 {
		return 280 * scale
	}
	defer procGdipDeleteFontFamily.Call(fam)

	sc := func(v float32) float32 { return v * scale }
	var fontBadge, fontRegular, fontHighlight uintptr
	_, _, _ = procGdipCreateFont.Call(fam, f32bits(sc(12.5)), fontStyleBold, unitPixel, uintptr(unsafe.Pointer(&fontBadge)))
	_, _, _ = procGdipCreateFont.Call(fam, f32bits(sc(14.0)), fontStyleRegular, unitPixel, uintptr(unsafe.Pointer(&fontRegular)))
	_, _, _ = procGdipCreateFont.Call(fam, f32bits(sc(14.5)), fontStyleBold, unitPixel, uintptr(unsafe.Pointer(&fontHighlight)))
	if fontBadge != 0 {
		defer procGdipDeleteFont.Call(fontBadge)
	}
	if fontRegular != 0 {
		defer procGdipDeleteFont.Call(fontRegular)
	}
	if fontHighlight != 0 {
		defer procGdipDeleteFont.Call(fontHighlight)
	}

	var sf uintptr
	_, _, _ = procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&sf)))
	if sf != 0 {
		defer procGdipDeleteStringFormat.Call(sf)
	}

	w := sc(10) // left pad
	if badge != "" && fontBadge != 0 {
		w += measureTextWidth(g, fontBadge, sf, badge) + sc(30) + sc(10)
	}
	if prefix != "" && fontRegular != 0 {
		w += measureTextWidth(g, fontRegular, sf, prefix) + sc(2)
	}
	if highlight != "" && fontHighlight != 0 {
		w += measureTextWidth(g, fontHighlight, sf, highlight) + sc(2)
	}
	if suffix != "" && fontRegular != 0 {
		w += measureTextWidth(g, fontRegular, sf, suffix)
	}
	w += sc(16) // symmetrical right pad
	return w
}

func renderDynamicIslandPill(hdc uintptr, px, py, pw, ph, scale float32, badge, prefix, highlight, suffix string, kind Kind) {
	var g uintptr
	if r, _, _ := procGdipCreateFromHDC.Call(hdc, uintptr(unsafe.Pointer(&g))); r != 0 || g == 0 {
		return
	}
	defer procGdipDeleteGraphics.Call(g)

	_, _, _ = procGdipSetSmoothingMode.Call(g, smoothingModeAA)
	_, _, _ = procGdipSetTextRenderingHint.Call(g, textRenderAA)

	sc := func(v float32) float32 { return v * scale }

	// Curated Apple × Hextech color tokens
	var accentDot uint32 = 0xFF34D399     // emerald-400
	var accentText uint32 = 0xFF6EE7B7    // emerald-300
	var badgeBg uint32 = 0x2E10B981       // emerald-500 @ 18%
	var accentBorder uint32 = 0x6634D399  // subtle emerald sheen
	var glowRing uint32 = 0x4510B981
	if kind == KindWarn {
		accentDot = 0xFFFBBF24    // amber-400
		accentText = 0xFFFDE68A   // amber-200
		badgeBg = 0x2EF59E0B      // amber-500 @ 18%
		accentBorder = 0x70FBBF24 // gold sheen
		glowRing = 0x45F59E0B
	} else if kind == KindInfo {
		accentDot = 0xFF60A5FA
		accentText = 0xFF93C5FD
		badgeBg = 0x2E3B82F6
		accentBorder = 0x6660A5FA
		glowRing = 0x453B82F6
	}

	// 1. Multi-layer soft floating drop shadow (real macOS/Dynamic Island depth)
	shadowLayers := []struct {
		dy     float32
		expand float32
		alpha  uint32
	}{
		{dy: 4.0, expand: 3.0, alpha: 0x16000000},
		{dy: 2.5, expand: 1.5, alpha: 0x24000000},
		{dy: 1.2, expand: 0.5, alpha: 0x30000000},
	}
	for _, sl := range shadowLayers {
		sp := makePillPath(px-sl.expand, py+sl.dy-sl.expand*0.5, pw+sl.expand*2, ph+sl.expand*1.4)
		if sp != 0 {
			var sb uintptr
			_, _, _ = procGdipCreateSolidFill.Call(uintptr(sl.alpha), uintptr(unsafe.Pointer(&sb)))
			if sb != 0 {
				_, _, _ = procGdipFillPath.Call(g, sb, sp)
				_, _, _ = procGdipDeleteBrush.Call(sb)
			}
			_, _, _ = procGdipDeletePath.Call(sp)
		}
	}

	// 2. Main obsidian frosted glass body (subtle vertical gradient #1f2430 -> #11141c)
	mainPath := makePillPath(px, py, pw, ph)
	if mainPath == 0 {
		return
	}
	defer procGdipDeletePath.Call(mainPath)

	pTop := pointF{X: px, Y: py}
	pBot := pointF{X: px, Y: py + ph}
	var gradBrush uintptr
	_, _, _ = procGdipCreateLineBrush.Call(
		uintptr(unsafe.Pointer(&pTop)),
		uintptr(unsafe.Pointer(&pBot)),
		0xF21E2330, // top
		0xF511141B, // bottom
		wrapModeTileFlip,
		uintptr(unsafe.Pointer(&gradBrush)),
	)
	if gradBrush != 0 {
		_, _, _ = procGdipFillPath.Call(g, gradBrush, mainPath)
		_, _, _ = procGdipDeleteBrush.Call(gradBrush)
	}

	// 3. Crisp inner specular rim + outer subtle accent border
	innerPath := makePillPath(px+1, py+1, pw-2, ph-2)
	if innerPath != 0 {
		var rimPen uintptr
		_, _, _ = procGdipCreatePen1.Call(0x22FFFFFF, f32bits(1.0), unitPixel, uintptr(unsafe.Pointer(&rimPen)))
		if rimPen != 0 {
			_, _, _ = procGdipDrawPath.Call(g, rimPen, innerPath)
			_, _, _ = procGdipDeletePen.Call(rimPen)
		}
		_, _, _ = procGdipDeletePath.Call(innerPath)
	}
	var outerPen uintptr
	_, _, _ = procGdipCreatePen1.Call(uintptr(accentBorder), f32bits(1.0), unitPixel, uintptr(unsafe.Pointer(&outerPen)))
	if outerPen != 0 {
		_, _, _ = procGdipDrawPath.Call(g, outerPen, mainPath)
		_, _, _ = procGdipDeletePen.Call(outerPen)
	}

	// 4. Typography setup (Microsoft YaHei — exact match with WebView2 UI font)
	family := createPrimaryFontFamily()
	if family == 0 {
		return
	}
	defer procGdipDeleteFontFamily.Call(family)

	var fontBadge, fontRegular, fontHighlight uintptr
	_, _, _ = procGdipCreateFont.Call(family, f32bits(sc(12.5)), fontStyleBold, unitPixel, uintptr(unsafe.Pointer(&fontBadge)))
	_, _, _ = procGdipCreateFont.Call(family, f32bits(sc(14.0)), fontStyleRegular, unitPixel, uintptr(unsafe.Pointer(&fontRegular)))
	_, _, _ = procGdipCreateFont.Call(family, f32bits(sc(14.5)), fontStyleBold, unitPixel, uintptr(unsafe.Pointer(&fontHighlight)))
	if fontBadge != 0 {
		defer procGdipDeleteFont.Call(fontBadge)
	}
	if fontRegular != 0 {
		defer procGdipDeleteFont.Call(fontRegular)
	}
	if fontHighlight != 0 {
		defer procGdipDeleteFont.Call(fontHighlight)
	}

	var sf uintptr
	_, _, _ = procGdipCreateStringFormat.Call(0, 0, uintptr(unsafe.Pointer(&sf)))
	if sf != 0 {
		defer procGdipDeleteStringFormat.Call(sf)
		_, _, _ = procGdipSetStringFormatAlign.Call(sf, 0)
		_, _, _ = procGdipSetStringFormatLineAlign.Call(sf, 1)
	}

	cursorX := px + sc(10)

	// 5. Left tinted badge capsule with glowing status dot
	if badge != "" && fontBadge != 0 {
		bw := measureTextWidth(g, fontBadge, sf, badge)
		capW := bw + sc(30)
		capH := sc(26)
		capY := py + (ph-capH)/2
		capPath := makePillPath(cursorX, capY, capW, capH)
		if capPath != 0 {
			var bBrush uintptr
			_, _, _ = procGdipCreateSolidFill.Call(uintptr(badgeBg), uintptr(unsafe.Pointer(&bBrush)))
			if bBrush != 0 {
				_, _, _ = procGdipFillPath.Call(g, bBrush, capPath)
				_, _, _ = procGdipDeleteBrush.Call(bBrush)
			}
			_, _, _ = procGdipDeletePath.Call(capPath)
		}
		// Soft glowing dot inside badge
		dotSz := sc(7)
		dotX := cursorX + sc(10)
		dotY := py + (ph-dotSz)/2
		var glowB, dotB uintptr
		_, _, _ = procGdipCreateSolidFill.Call(uintptr(glowRing), uintptr(unsafe.Pointer(&glowB)))
		if glowB != 0 {
			_, _, _ = procGdipFillEllipse.Call(g, glowB, f32bits(dotX-sc(3)), f32bits(dotY-sc(3)), f32bits(dotSz+sc(6)), f32bits(dotSz+sc(6)))
			_, _, _ = procGdipDeleteBrush.Call(glowB)
		}
		_, _, _ = procGdipCreateSolidFill.Call(uintptr(accentDot), uintptr(unsafe.Pointer(&dotB)))
		if dotB != 0 {
			_, _, _ = procGdipFillEllipse.Call(g, dotB, f32bits(dotX), f32bits(dotY), f32bits(dotSz), f32bits(dotSz))
			_, _, _ = procGdipDeleteBrush.Call(dotB)
		}
		drawTextAt(g, fontBadge, sf, accentText, cursorX+sc(21), capY, bw+sc(12), capH, badge)
		cursorX += capW + sc(10)
	}

	// 6. Clean crisp white main text matching app primary text (#f3f5f8) + pure white bold hero name
	if prefix != "" && fontRegular != 0 {
		wPref := measureTextWidth(g, fontRegular, sf, prefix)
		drawTextAt(g, fontRegular, sf, 0xFFF3F5F8, cursorX, py, wPref+sc(8), ph, prefix)
		cursorX += wPref + sc(4)
	}
	if highlight != "" && fontHighlight != 0 {
		wHi := measureTextWidth(g, fontHighlight, sf, highlight)
		drawTextAt(g, fontHighlight, sf, 0xFFFFFFFF, cursorX, py, wHi+sc(8), ph, highlight)
		cursorX += wHi + sc(4)
	}
	if suffix != "" && fontRegular != 0 {
		wSuf := measureTextWidth(g, fontRegular, sf, suffix)
		drawTextAt(g, fontRegular, sf, 0xFFF3F5F8, cursorX, py, wSuf+sc(8), ph, suffix)
	}
}
