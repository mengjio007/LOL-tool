package screenshot

import (
	"fmt"
	"image"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	procRegisterClassExW = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW  = modUser32.NewProc("CreateWindowExW")
	procDefWindowProcW   = modUser32.NewProc("DefWindowProcW")
	procShowWindow       = modUser32.NewProc("ShowWindow")
	procUpdateWindow     = modUser32.NewProc("UpdateWindow")
	procDestroyWindow    = modUser32.NewProc("DestroyWindow")
	procPostMessageW     = modUser32.NewProc("PostMessageW")
	procPostQuitMessage  = modUser32.NewProc("PostQuitMessage")
	procDispatchMessageW = modUser32.NewProc("DispatchMessageW")
	procTranslateMessage = modUser32.NewProc("TranslateMessage")
	procBeginPaint       = modUser32.NewProc("BeginPaint")
	procEndPaint         = modUser32.NewProc("EndPaint")
	procGetClientRect    = modUser32.NewProc("GetClientRect")
	procGetWindowRect    = modUser32.NewProc("GetWindowRect")
	procSetWindowPos     = modUser32.NewProc("SetWindowPos")
	procInvalidateRect   = modUser32.NewProc("InvalidateRect")
	procLoadCursorW      = modUser32.NewProc("LoadCursorW")
	procGetModuleHandleW = modKernel32.NewProc("GetModuleHandleW")
	procCreatePen        = modGdi32.NewProc("CreatePen")
	procGetStockObject   = modGdi32.NewProc("GetStockObject")
	procRectangle        = modGdi32.NewProc("Rectangle")
)

const (
	wsPopup         = 0x80000000
	wsVisible       = 0x10000000
	wsExTopmost     = 0x00000008
	wsExToolWindow  = 0x00000080
	csDblClks       = 0x0008
	swShow          = 5
	idcSizeAll      = 32646
	wmPaint         = 0x000F
	wmDestroy       = 0x0002
	wmClose         = 0x0010
	wmNcHitTest     = 0x0084
	wmNcLButtonDbl  = 0x00A3
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205
	wmNcRButtonUp   = 0x00A5
	wmKeyDown       = 0x0100
	wmMouseWheel    = 0x020A
	htCaption       = 2
	vkEscape        = 0x1B
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	psSolid         = 0
	nullBrush       = 5
)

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

type rect struct {
	Left, Top, Right, Bottom int32
}

type paintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     rect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type pinWindowData struct {
	hwnd     uintptr
	imgW     int
	imgH     int
	bgra     []byte
	bi       bitmapInfo
	onClosed func()
}

var (
	pinClassOnce sync.Once
	pinClassName *uint16
	pinMu        sync.RWMutex
	pinWindows   = make(map[uintptr]*pinWindowData)
)

// PinImageToScreen 在屏幕上创建一个轻量级 Win32 原生置顶贴图窗口
// 支持：左键拖动、滚轮自由缩放、双击/右键/Esc 关闭，可同时钉多张图
func PinImageToScreen(dataURL string, x, y int) error {
	_, img, err := DecodePNGDataURL(dataURL)
	if err != nil {
		return err
	}
	return pinDecodedImage(img, x, y)
}

func pinDecodedImage(img image.Image, x, y int) error {
	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("empty image")
	}

	// top-down 32-bit BGRA 像素缓冲，便于 StretchDIBits 高质量缩放绘制
	bgra := make([]byte, w*h*4)
	off := 0
	for py := 0; py < h; py++ {
		for px := 0; px < w; px++ {
			r, g, b, a := img.At(bounds.Min.X+px, bounds.Min.Y+py).RGBA()
			bgra[off] = byte(b >> 8)
			bgra[off+1] = byte(g >> 8)
			bgra[off+2] = byte(r >> 8)
			bgra[off+3] = byte(a >> 8)
			off += 4
		}
	}

	if x < 0 {
		x = 120
	}
	if y < 0 {
		y = 120
	}

	errCh := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		pinClassOnce.Do(func() {
			pinClassName, _ = syscall.UTF16PtrFromString("GameHubPinWindowClass")
			cursor, _, _ := procLoadCursorW.Call(0, idcSizeAll)
			wc := wndClassExW{
				CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
				Style:         csDblClks,
				LpfnWndProc:   syscall.NewCallback(pinWndProc),
				HInstance:     hInst,
				HCursor:       cursor,
				LpszClassName: pinClassName,
			}
			procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		})

		title, _ := syscall.UTF16PtrFromString("GameHub Pin")
		hwnd, _, callErr := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow,
			uintptr(unsafe.Pointer(pinClassName)),
			uintptr(unsafe.Pointer(title)),
			wsPopup|wsVisible,
			uintptr(x),
			uintptr(y),
			uintptr(w),
			uintptr(h),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			errCh <- fmt.Errorf("CreateWindowExW failed: %v", callErr)
			return
		}

		data := &pinWindowData{
			hwnd: hwnd,
			imgW: w,
			imgH: h,
			bgra: bgra,
			bi: bitmapInfo{
				BmiHeader: bitmapInfoHeader{
					BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
					BiWidth:       int32(w),
					BiHeight:      -int32(h),
					BiPlanes:      1,
					BiBitCount:    32,
					BiCompression: biRGB,
				},
			},
		}

		pinMu.Lock()
		pinWindows[hwnd] = data
		pinMu.Unlock()

		procShowWindow.Call(hwnd, swShow)
		procUpdateWindow.Call(hwnd)
		errCh <- nil

		var msg winMsg
		for {
			r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(r) <= 0 {
				break
			}
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()

	return <-errCh
}

// GetPinnedCount 返回当前钉在屏幕上的贴图数量
func GetPinnedCount() int {
	pinMu.RLock()
	defer pinMu.RUnlock()
	return len(pinWindows)
}

// CloseAllPinnedWindows 一键关闭所有屏幕贴图
func CloseAllPinnedWindows() {
	pinMu.RLock()
	hwnds := make([]uintptr, 0, len(pinWindows))
	for h := range pinWindows {
		hwnds = append(hwnds, h)
	}
	pinMu.RUnlock()

	for _, h := range hwnds {
		procPostMessageW.Call(h, wmClose, 0, 0)
	}
}

func pinWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmNcHitTest:
		// 整个窗口都支持左键直接拖动
		return htCaption

	case wmNcLButtonDbl, wmLButtonDblClk, wmRButtonUp, wmNcRButtonUp:
		// 双击或右键直接关闭贴图
		procDestroyWindow.Call(hwnd)
		return 0

	case wmKeyDown:
		if wParam == vkEscape {
			procDestroyWindow.Call(hwnd)
			return 0
		}

	case wmMouseWheel:
		delta := int16(wParam >> 16)
		pinMu.RLock()
		data := pinWindows[hwnd]
		pinMu.RUnlock()
		if data != nil {
			var r rect
			procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
			curW := int(r.Right - r.Left)
			factor := 1.1
			if delta < 0 {
				factor = 0.9
			}
			newW := int(float64(curW) * factor)
			if newW < 80 {
				newW = 80
			}
			if newW > 2400 {
				newW = 2400
			}
			newH := int(float64(newW) * float64(data.imgH) / float64(data.imgW))
			if newH < 50 {
				newH = 50
			}
			procSetWindowPos.Call(
				hwnd, 0,
				uintptr(r.Left), uintptr(r.Top),
				uintptr(newW), uintptr(newH),
				swpNoZOrder|swpNoActivate,
			)
			procInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0

	case wmPaint:
		pinMu.RLock()
		data := pinWindows[hwnd]
		pinMu.RUnlock()
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if data != nil && hdc != 0 {
			var cr rect
			procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
			cw := int(cr.Right - cr.Left)
			ch := int(cr.Bottom - cr.Top)
			procSetStretchBltMode.Call(hdc, halftone)
			procStretchDIBits.Call(
				hdc,
				0, 0, uintptr(cw), uintptr(ch),
				0, 0, uintptr(data.imgW), uintptr(data.imgH),
				uintptr(unsafe.Pointer(&data.bgra[0])),
				uintptr(unsafe.Pointer(&data.bi)),
				dibRGB,
				srccopy,
			)
			// 绘制 1px 青蓝色高亮边框，区分贴图与普通窗口
			pen, _, _ := procCreatePen.Call(psSolid, 2, 0x00FFAA00) // BGR: #00AAFF
			if pen != 0 {
				oldPen, _, _ := procSelectObject.Call(hdc, pen)
				nullBr, _, _ := procGetStockObject.Call(nullBrush)
				oldBr, _, _ := procSelectObject.Call(hdc, nullBr)
				procRectangle.Call(hdc, 0, 0, uintptr(cw), uintptr(ch))
				procSelectObject.Call(hdc, oldBr)
				procSelectObject.Call(hdc, oldPen)
				procDeleteObject.Call(pen)
			}
		}
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0

	case wmDestroy:
		pinMu.Lock()
		delete(pinWindows, hwnd)
		pinMu.Unlock()
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}
