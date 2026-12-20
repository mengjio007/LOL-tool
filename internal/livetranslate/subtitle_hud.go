package livetranslate

import (
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32  = syscall.NewLazyDLL("user32.dll")
	gdi32   = syscall.NewLazyDLL("gdi32.dll")
	gdiplus = syscall.NewLazyDLL("gdiplus.dll")
	kern32  = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassExW      = user32.NewProc("RegisterClassExW")
	pCreateWindowExW       = user32.NewProc("CreateWindowExW")
	pShowWindow            = user32.NewProc("ShowWindow")
	pUpdateLayeredWindow   = user32.NewProc("UpdateLayeredWindow")
	pDefWindowProcW        = user32.NewProc("DefWindowProcW")
	pPeekMessageW          = user32.NewProc("PeekMessageW")
	pTranslateMessage      = user32.NewProc("TranslateMessage")
	pDispatchMessageW      = user32.NewProc("DispatchMessageW")
	pGetWindowRect         = user32.NewProc("GetWindowRect")
	pGetWindowLongPtrW     = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLongPtrW     = user32.NewProc("SetWindowLongPtrW")
	pGetSystemMetrics      = user32.NewProc("GetSystemMetrics")
	pGetDC                 = user32.NewProc("GetDC")
	pReleaseDC             = user32.NewProc("ReleaseDC")
	pGetDpiForSystem       = user32.NewProc("GetDpiForSystem")
	pGetModuleHandleW      = kern32.NewProc("GetModuleHandleW")
	pCreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	pDeleteDC              = gdi32.NewProc("DeleteDC")
	pSelectObject          = gdi32.NewProc("SelectObject")
	pDeleteObject          = gdi32.NewProc("DeleteObject")
	pCreateDIBSection      = gdi32.NewProc("CreateDIBSection")
	pGdiplusStartup        = gdiplus.NewProc("GdiplusStartup")
	pGdipCreateFromHDC     = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics    = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode  = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipSetTextHint       = gdiplus.NewProc("GdipSetTextRenderingHint")
	pGdipCreatePath        = gdiplus.NewProc("GdipCreatePath")
	pGdipDeletePath        = gdiplus.NewProc("GdipDeletePath")
	pGdipAddPathArc        = gdiplus.NewProc("GdipAddPathArc")
	pGdipClosePathFigure   = gdiplus.NewProc("GdipClosePathFigure")
	pGdipCreateSolidFill   = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush       = gdiplus.NewProc("GdipDeleteBrush")
	pGdipFillPath          = gdiplus.NewProc("GdipFillPath")
	pGdipCreatePen1        = gdiplus.NewProc("GdipCreatePen1")
	pGdipDeletePen         = gdiplus.NewProc("GdipDeletePen")
	pGdipDrawPath          = gdiplus.NewProc("GdipDrawPath")
	pGdipCreateFontFamily  = gdiplus.NewProc("GdipCreateFontFamilyFromName")
	pGdipDeleteFontFamily  = gdiplus.NewProc("GdipDeleteFontFamily")
	pGdipCreateFont        = gdiplus.NewProc("GdipCreateFont")
	pGdipDeleteFont        = gdiplus.NewProc("GdipDeleteFont")
	pGdipCreateStrFmt      = gdiplus.NewProc("GdipCreateStringFormat")
	pGdipDeleteStrFmt      = gdiplus.NewProc("GdipDeleteStringFormat")
	pGdipSetStrFmtAlign    = gdiplus.NewProc("GdipSetStringFormatAlign")
	pGdipSetStrFmtLineAln  = gdiplus.NewProc("GdipSetStringFormatLineAlign")
	pGdipDrawString        = gdiplus.NewProc("GdipDrawString")
	pGdipMeasureString     = gdiplus.NewProc("GdipMeasureString")
)

const (
	wsPopup         = 0x80000000
	wsExTopmost     = 0x00000008
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExLayered     = 0x00080000
	wsExNoActivate  = 0x08000000
	gwlExStyle      = -20
	wmNcHitTest     = 0x0084
	htCaption       = 2
	swHide          = 0
	swShowNA        = 8
	ulwAlpha        = 0x00000002
	acSrcOver       = 0
	acSrcAlpha      = 1
	pmRemove        = 1
	smCxScreen      = 0
	smCyScreen      = 1
	smoothingModeAA = 4
	textRenderAA    = 3
	unitPixel       = 2
	fontStyleReg    = 0
	fontStyleBold   = 1
	strAlignCenter  = 1
)

type winRect struct{ Left, Top, Right, Bottom int32 }
type winPoint struct{ X, Y int32 }
type winPointF struct{ X, Y float32 }
type winRectF struct{ X, Y, W, H float32 }
type winSize struct{ CX, CY int32 }
type winBlend struct{ BlendOp, BlendFlags, SourceConstantAlpha, AlphaFormat byte }
type winBitmapInfoHeader struct {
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
type winBitmapInfo struct {
	BmiHeader winBitmapInfoHeader
	BmiColors [1]uint32
}
type winWndClassExW struct {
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
type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      winPoint
}
type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

type hudCommand struct {
	kind       string // "show" | "hide" | "config"
	original   string
	translated string
	cfg        Config
}

// SubtitleHUD renders a native Win32 GDI+ translucent floating subtitle bar
// suitable for overlaying web videos with zero WebView2 overhead.
type SubtitleHUD struct {
	once   sync.Once
	cmdCh  chan hudCommand
	mu     sync.Mutex
	active bool
}

var (
	globalHUDMu      sync.Mutex
	globalHUDClickTh bool
	hudClassName     *uint16
)

func NewSubtitleHUD() *SubtitleHUD {
	return &SubtitleHUD{
		cmdCh: make(chan hudCommand, 16),
	}
}

func (h *SubtitleHUD) ensureStarted() {
	h.once.Do(func() {
		go h.runLoop()
	})
}

func (h *SubtitleHUD) ShowSubtitle(original, translated string, cfg Config) {
	h.ensureStarted()
	cmd := hudCommand{kind: "show", original: original, translated: translated, cfg: cfg}
	select {
	case h.cmdCh <- cmd:
	default:
		// Drop stale older subtitle if UI thread is busy
		select {
		case <-h.cmdCh:
		default:
		}
		h.cmdCh <- cmd
	}
}

func (h *SubtitleHUD) UpdateConfig(cfg Config) {
	h.ensureStarted()
	select {
	case h.cmdCh <- hudCommand{kind: "config", cfg: cfg}:
	default:
	}
}

func (h *SubtitleHUD) Hide() {
	if !h.isStarted() {
		return
	}
	select {
	case h.cmdCh <- hudCommand{kind: "hide"}:
	default:
	}
}

func (h *SubtitleHUD) isStarted() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.active
}

func hudWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if msg == wmNcHitTest {
		globalHUDMu.Lock()
		ct := globalHUDClickTh
		globalHUDMu.Unlock()
		if !ct {
			return htCaption // Allows dragging the subtitle bar directly with mouse!
		}
	}
	ret, _, _ := pDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func (h *SubtitleHUD) runLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var token uintptr
	si := gdiplusStartupInput{GdiplusVersion: 1}
	pGdiplusStartup.Call(uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&si)), 0)

	className, _ := syscall.UTF16PtrFromString("GameHubSubtitleHUD")
	hudClassName = className
	hInst, _, _ := pGetModuleHandleW.Call(0)
	wc := winWndClassExW{
		CbSize:        uint32(unsafe.Sizeof(winWndClassExW{})),
		LpfnWndProc:   syscall.NewCallback(hudWndProc),
		HInstance:     hInst,
		LpszClassName: hudClassName,
	}
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	exStyle := uintptr(wsExTopmost | wsExToolWindow | wsExLayered | wsExNoActivate)
	hwnd, _, _ := pCreateWindowExW.Call(
		exStyle,
		uintptr(unsafe.Pointer(hudClassName)),
		uintptr(unsafe.Pointer(hudClassName)),
		wsPopup,
		0, 0, 100, 50,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return
	}

	h.mu.Lock()
	h.active = true
	h.mu.Unlock()

	var (
		visible      bool
		curOrig      string
		curTrans     string
		curCfg       = Config{ShowOverlay: true, OverlayFontSize: 22, OverlayOpacity: 78, OverlayYPercent: 85}
		hideAt       time.Time
		userMoved    bool
		savedCenterX int32
		savedY       int32
		lastRenderX  int32
		lastRenderY  int32
		lastBoxW     int32
	)

	applyClickThrough := func(ct bool) {
		globalHUDMu.Lock()
		globalHUDClickTh = ct
		globalHUDMu.Unlock()
		gwl := int32(gwlExStyle)
		idx := uintptr(uint32(gwl))
		cur, _, _ := pGetWindowLongPtrW.Call(hwnd, idx)
		var next uintptr
		if ct {
			next = cur | wsExTransparent
		} else {
			next = cur &^ wsExTransparent
		}
		if next != cur {
			pSetWindowLongPtrW.Call(hwnd, idx, next)
		}
	}

	renderNow := func() {
		if !curCfg.ShowOverlay || strings.TrimSpace(curTrans) == "" {
			if visible {
				pShowWindow.Call(hwnd, swHide)
				visible = false
			}
			return
		}
		if visible && lastBoxW > 0 {
			var r winRect
			pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
			if r.Right > r.Left && r.Bottom > r.Top {
				if r.Left != lastRenderX || r.Top != lastRenderY {
					savedCenterX = r.Left + (r.Right-r.Left)/2
					savedY = r.Top
					userMoved = true
				}
			}
		}
		lastRenderX, lastRenderY, lastBoxW = renderSubtitleBitmap(hwnd, curOrig, curTrans, curCfg, userMoved, savedCenterX, savedY)
		pShowWindow.Call(hwnd, swShowNA)
		visible = true
	}

	var msg winMsg
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()

	for {
		for {
			r, _, _ := pPeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, pmRemove)
			if r == 0 {
				break
			}
			pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}

		for {
			select {
			case cmd := <-h.cmdCh:
				switch cmd.kind {
				case "show":
					curCfg = cmd.cfg
					curOrig = cmd.original
					curTrans = cmd.translated
					applyClickThrough(curCfg.OverlayClickThrough)
					hideAt = time.Now().Add(10 * time.Second)
					renderNow()
				case "config":
					curCfg = cmd.cfg
					applyClickThrough(curCfg.OverlayClickThrough)
					if visible {
						renderNow()
					}
				case "hide":
					curTrans = ""
					curOrig = ""
					if visible {
						pShowWindow.Call(hwnd, swHide)
						visible = false
					}
				}
			default:
				goto drained
			}
		}
	drained:
		if visible && !hideAt.IsZero() && time.Now().After(hideAt) {
			pShowWindow.Call(hwnd, swHide)
			visible = false
			curTrans = ""
		}
		<-ticker.C
	}
}

func renderSubtitleBitmap(hwnd uintptr, orig, trans string, cfg Config, userMoved bool, savedCenterX, savedY int32) (int32, int32, int32) {
	dpiRaw, _, _ := pGetDpiForSystem.Call()
	scale := float32(1.0)
	if dpiRaw >= 96 {
		scale = float32(dpiRaw) / 96.0
	}
	screenW, _, _ := pGetSystemMetrics.Call(smCxScreen)
	screenH, _, _ := pGetSystemMetrics.Call(smCyScreen)
	sw := int32(screenW)
	sh := int32(screenH)
	if sw <= 0 {
		sw = 1920
	}
	if sh <= 0 {
		sh = 1080
	}

	fontPx := float32(cfg.OverlayFontSize) * scale
	if fontPx < 16 {
		fontPx = 22
	}
	origFontPx := fontPx * 0.64
	padX := float32(28) * scale
	padY := float32(14) * scale
	maxBoxW := float32(sw) * 0.78
	if maxBoxW < 420*scale {
		maxBoxW = 420 * scale
	}

	// Create temporary GDI+ context to measure text cleanly
	screenDC, _, _ := pGetDC.Call(0)
	memDC, _, _ := pCreateCompatibleDC.Call(screenDC)

	fontName, _ := syscall.UTF16PtrFromString("Microsoft YaHei")
	var fam uintptr
	pGdipCreateFontFamily.Call(uintptr(unsafe.Pointer(fontName)), 0, uintptr(unsafe.Pointer(&fam)))
	var fontMain, fontOrig uintptr
	pGdipCreateFont.Call(fam, uintptr(mathFloat32(fontPx)), fontStyleBold, unitPixel, uintptr(unsafe.Pointer(&fontMain)))
	pGdipCreateFont.Call(fam, uintptr(mathFloat32(origFontPx)), fontStyleReg, unitPixel, uintptr(unsafe.Pointer(&fontOrig)))

	var fmtCenter uintptr
	pGdipCreateStrFmt.Call(0, 0, uintptr(unsafe.Pointer(&fmtCenter)))
	pGdipSetStrFmtAlign.Call(fmtCenter, strAlignCenter)
	pGdipSetStrFmtLineAln.Call(fmtCenter, strAlignCenter)

	measureBox := func(g uintptr, text string, f uintptr, maxW float32) (float32, float32) {
		if strings.TrimSpace(text) == "" {
			return 0, 0
		}
		u16, _ := syscall.UTF16FromString(text)
		layout := winRectF{X: 0, Y: 0, W: maxW, H: 400 * scale}
		var bound winRectF
		pGdipMeasureString.Call(g, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), f, uintptr(unsafe.Pointer(&layout)), fmtCenter, uintptr(unsafe.Pointer(&bound)), 0, 0)
		return bound.W, bound.H
	}

	// Initial tiny DIB for measuring
	var mg uintptr
	pGdipCreateFromHDC.Call(memDC, uintptr(unsafe.Pointer(&mg)))
	maxTextW := maxBoxW - padX*2
	tw, th := measureBox(mg, trans, fontMain, maxTextW)
	var ow, oh float32
	showOrig := cfg.Bilingual && strings.TrimSpace(orig) != ""
	if showOrig {
		ow, oh = measureBox(mg, orig, fontOrig, maxTextW)
	}
	pGdipDeleteGraphics.Call(mg)

	contentW := tw
	if ow > contentW {
		contentW = ow
	}
	boxW := int32(contentW + padX*2 + 8*scale)
	minW := int32(240 * scale)
	if boxW < minW {
		boxW = minW
	}
	if boxW > int32(maxBoxW) {
		boxW = int32(maxBoxW)
	}
	gap := float32(0)
	if showOrig {
		gap = 4 * scale
	}
	boxH := int32(th + oh + gap + padY*2)
	if boxH < int32(52*scale) {
		boxH = int32(52 * scale)
	}

	// Create 32bpp premultiplied ARGB DIB
	bi := winBitmapInfo{
		BmiHeader: winBitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(winBitmapInfoHeader{})),
			BiWidth:       boxW,
			BiHeight:      -boxH, // top-down
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: 0,
		},
	}
	var bits uintptr
	hbm, _, _ := pCreateDIBSection.Call(memDC, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	oldBM, _, _ := pSelectObject.Call(memDC, hbm)

	var g uintptr
	pGdipCreateFromHDC.Call(memDC, uintptr(unsafe.Pointer(&g)))
	pGdipSetSmoothingMode.Call(g, smoothingModeAA)
	pGdipSetTextHint.Call(g, textRenderAA)

	// Rounded translucent background pill
	opacity := cfg.OverlayOpacity
	if opacity < 35 {
		opacity = 35
	} else if opacity > 95 {
		opacity = 95
	}
	alpha := uint32(opacity * 255 / 100)
	bgColor := (alpha << 24) | 0x0B0E14
	borderColor := (uint32(60) << 24) | 0xFFFFFF
	radius := float32(14) * scale
	var path uintptr
	pGdipCreatePath.Call(0, uintptr(unsafe.Pointer(&path)))
	addRoundRect(path, 1, 1, float32(boxW-2), float32(boxH-2), radius)
	var bgBrush uintptr
	pGdipCreateSolidFill.Call(uintptr(bgColor), uintptr(unsafe.Pointer(&bgBrush)))
	pGdipFillPath.Call(g, bgBrush, path)
	var borderPen uintptr
	pGdipCreatePen1.Call(uintptr(borderColor), uintptr(mathFloat32(1.0*scale)), unitPixel, uintptr(unsafe.Pointer(&borderPen)))
	pGdipDrawPath.Call(g, borderPen, path)

	drawStr := func(text string, f uintptr, rect winRectF, color uint32) {
		u16, _ := syscall.UTF16FromString(text)
		var b uintptr
		pGdipCreateSolidFill.Call(uintptr(color), uintptr(unsafe.Pointer(&b)))
		pGdipDrawString.Call(g, uintptr(unsafe.Pointer(&u16[0])), uintptr(len(u16)-1), f, uintptr(unsafe.Pointer(&rect)), fmtCenter, b)
		pGdipDeleteBrush.Call(b)
	}

	// Draw bilingual original line above translated line
	yCursor := padY
	if showOrig {
		rOrig := winRectF{X: padX, Y: yCursor, W: float32(boxW) - padX*2, H: oh + 2*scale}
		drawStr(orig, fontOrig, rOrig, 0xD0CBD5E1)
		yCursor += oh + gap
	}
	// Soft dark text shadow for high legibility over bright video scenes
	rShadow := winRectF{X: padX + 1.2*scale, Y: yCursor + 1.4*scale, W: float32(boxW) - padX*2, H: th + 4*scale}
	drawStr(trans, fontMain, rShadow, 0xC8000000)
	rMain := winRectF{X: padX, Y: yCursor, W: float32(boxW) - padX*2, H: th + 4*scale}
	drawStr(trans, fontMain, rMain, 0xFFFFFFFF)

	// Position window (preserve horizontal center when user dragged the bar)
	var x, y int32
	if userMoved {
		x = savedCenterX - boxW/2
		y = savedY
		if x+boxW > sw-12 {
			x = sw - boxW - 12
		}
		if x < 12 {
			x = 12
		}
		if y+boxH > sh-12 {
			y = sh - boxH - 12
		}
		if y < 12 {
			y = 12
		}
	} else {
		x = (sw - boxW) / 2
		yPct := cfg.OverlayYPercent
		if yPct < 10 {
			yPct = 10
		} else if yPct > 95 {
			yPct = 95
		}
		y = int32(float32(sh)*float32(yPct)/100.0) - boxH/2
		if y+boxH > sh-16 {
			y = sh - boxH - 16
		}
	}

	dstPt := winPoint{X: x, Y: y}
	sz := winSize{CX: boxW, CY: boxH}
	srcPt := winPoint{X: 0, Y: 0}
	blend := winBlend{BlendOp: acSrcOver, BlendFlags: 0, SourceConstantAlpha: 255, AlphaFormat: acSrcAlpha}
	pUpdateLayeredWindow.Call(
		hwnd,
		screenDC,
		uintptr(unsafe.Pointer(&dstPt)),
		uintptr(unsafe.Pointer(&sz)),
		memDC,
		uintptr(unsafe.Pointer(&srcPt)),
		0,
		uintptr(unsafe.Pointer(&blend)),
		ulwAlpha,
	)

	// Cleanup GDI+ & GDI resources
	pGdipDeletePen.Call(borderPen)
	pGdipDeleteBrush.Call(bgBrush)
	pGdipDeletePath.Call(path)
	pGdipDeleteStrFmt.Call(fmtCenter)
	pGdipDeleteFont.Call(fontOrig)
	pGdipDeleteFont.Call(fontMain)
	pGdipDeleteFontFamily.Call(fam)
	pGdipDeleteGraphics.Call(g)
	pSelectObject.Call(memDC, oldBM)
	pDeleteObject.Call(hbm)
	pDeleteDC.Call(memDC)
	pReleaseDC.Call(0, screenDC)
	return x, y, boxW
}

func addRoundRect(path uintptr, x, y, w, h, r float32) {
	d := r * 2
	pGdipAddPathArc.Call(path, uintptr(mathFloat32(x)), uintptr(mathFloat32(y)), uintptr(mathFloat32(d)), uintptr(mathFloat32(d)), uintptr(mathFloat32(180)), uintptr(mathFloat32(90)))
	pGdipAddPathArc.Call(path, uintptr(mathFloat32(x+w-d)), uintptr(mathFloat32(y)), uintptr(mathFloat32(d)), uintptr(mathFloat32(d)), uintptr(mathFloat32(270)), uintptr(mathFloat32(90)))
	pGdipAddPathArc.Call(path, uintptr(mathFloat32(x+w-d)), uintptr(mathFloat32(y+h-d)), uintptr(mathFloat32(d)), uintptr(mathFloat32(d)), uintptr(mathFloat32(0)), uintptr(mathFloat32(90)))
	pGdipAddPathArc.Call(path, uintptr(mathFloat32(x)), uintptr(mathFloat32(y+h-d)), uintptr(mathFloat32(d)), uintptr(mathFloat32(d)), uintptr(mathFloat32(90)), uintptr(mathFloat32(90)))
	pGdipClosePathFigure.Call(path)
}

func mathFloat32(f float32) uint32 {
	return *(*uint32)(unsafe.Pointer(&f))
}
