package screenshot

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

var (
	procCreateSolidBrush   = modGdi32.NewProc("CreateSolidBrush")
	procFillRect           = modUser32.NewProc("FillRect")
	procFrameRect          = modUser32.NewProc("FrameRect")
	procMoveToEx           = modGdi32.NewProc("MoveToEx")
	procLineTo             = modGdi32.NewProc("LineTo")
	procEllipse            = modGdi32.NewProc("Ellipse")
	procPolygon            = modGdi32.NewProc("Polygon")
	procSetBkMode          = modGdi32.NewProc("SetBkMode")
	procSetTextColor       = modGdi32.NewProc("SetTextColor")
	procDrawTextW          = modUser32.NewProc("DrawTextW")
	procCreateFontW        = modGdi32.NewProc("CreateFontW")
	procSetForegroundWindow = modUser32.NewProc("SetForegroundWindow")
	procSetFocus           = modUser32.NewProc("SetFocus")
	procGetKeyState        = modUser32.NewProc("GetKeyState")
	procRoundRect          = modGdi32.NewProc("RoundRect")
)

const (
	wmLButtonDown = 0x0201
	wmLButtonUp   = 0x0202
	wmMouseMove   = 0x0200
	wmEraseBkgnd  = 0x0014
	idcCross      = 32515
	transparentBk = 1
	dtCenter      = 0x0001
	dtVCenter     = 0x0004
	dtSingleLine  = 0x0020
	vkReturn      = 0x0D
	vkControl     = 0x11
	vkZ           = 0x5A
	vkC           = 0x43
)

type pointI32 struct {
	X, Y int32
}

type nativeTool int

const (
	toolNone nativeTool = iota
	toolRect
	toolEllipse
	toolArrow
	toolLine
	toolPen
	toolMosaic
)

type nativeAnnotation struct {
	tool      nativeTool
	col       color.RGBA
	lineWidth int
	points    []pointI32
}

type toolbarButton struct {
	id    string
	label string
	rect  rect
}

type nativeOverlaySession struct {
	hwnd      uintptr
	w         int
	h         int
	rawBGRA   []byte // 原图 top-down BGRA
	dimBGRA   []byte // 柔和微暗背景（约 28% 暗化，自然不刺眼）
	bi        bitmapInfo
	rawImg    *image.RGBA

	hasSel    bool
	sel       rect // normalized (Left < Right, Top < Bottom)
	dragMode  int  // 0=none, 1=select, 2=move, 3=draw
	startX    int
	startY    int
	origSel   rect

	tool      nativeTool
	colorIdx  int
	lineWidth int
	anns      []nativeAnnotation
	draft     *nativeAnnotation

	buttons     []toolbarButton
	subButtons  []toolbarButton // 二级颜色/线宽浮条按钮
	hoverBtnID  string
	onSave      func(dataURL string)
	onDone      func(action string)
}

var (
	overlayClassOnce sync.Once
	overlayClassName *uint16
	overlayMu        sync.Mutex
	activeOverlay    *nativeOverlaySession

	paletteColors = []color.RGBA{
		{R: 255, G: 59, B: 48, A: 255},   // 红
		{R: 255, G: 204, B: 0, A: 255},   // 黄
		{R: 48, G: 209, B: 88, A: 255},   // 绿
		{R: 10, G: 132, B: 255, A: 255},  // 蓝
		{R: 255, G: 255, B: 255, A: 255}, // 白
		{R: 20, G: 24, B: 32, A: 255},    // 黑
	}
)

// LaunchNativeScreenshotOverlay 启动完全独立于 Wails 主窗口的纯 Win32 原生全屏截图与标注器
// 不唤起、不隐藏、不改变主窗口任何状态！
func LaunchNativeScreenshotOverlay(onSave func(dataURL string), onDone func(action string)) error {
	overlayMu.Lock()
	if activeOverlay != nil {
		overlayMu.Unlock()
		return nil
	}
	overlayMu.Unlock()

	rawImg, rawBGRA, w, h, err := capturePrimaryRawBGRA()
	if err != nil {
		return err
	}

	// 预先计算柔和微暗背景（保留 72% 亮度，自然不发灰不闪烁）
	dimBGRA := make([]byte, len(rawBGRA))
	for i := 0; i < len(rawBGRA); i += 4 {
		dimBGRA[i] = byte(int(rawBGRA[i]) * 72 / 100)
		dimBGRA[i+1] = byte(int(rawBGRA[i+1]) * 72 / 100)
		dimBGRA[i+2] = byte(int(rawBGRA[i+2]) * 72 / 100)
		dimBGRA[i+3] = 255
	}

	errCh := make(chan error, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		overlayClassOnce.Do(func() {
			overlayClassName, _ = syscall.UTF16PtrFromString("GameHubNativeScreenshotOverlay")
			cursor, _, _ := procLoadCursorW.Call(0, idcCross)
			wc := wndClassExW{
				CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
				Style:         csDblClks,
				LpfnWndProc:   syscall.NewCallback(overlayWndProc),
				HInstance:     hInst,
				HCursor:       cursor,
				LpszClassName: overlayClassName,
			}
			procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		})

		title, _ := syscall.UTF16PtrFromString("GameHub Screenshot")
		hwnd, _, callErr := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow,
			uintptr(unsafe.Pointer(overlayClassName)),
			uintptr(unsafe.Pointer(title)),
			wsPopup|wsVisible,
			0, 0, uintptr(w), uintptr(h),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			errCh <- fmt.Errorf("CreateWindowExW overlay failed: %v", callErr)
			return
		}

		sess := &nativeOverlaySession{
			hwnd:      hwnd,
			w:         w,
			h:         h,
			rawBGRA:   rawBGRA,
			dimBGRA:   dimBGRA,
			rawImg:    rawImg,
			tool:      toolNone,
			colorIdx:  0,
			lineWidth: 3,
			onSave:    onSave,
			onDone:    onDone,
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

		overlayMu.Lock()
		activeOverlay = sess
		overlayMu.Unlock()

		procShowWindow.Call(hwnd, swShow)
		procSetForegroundWindow.Call(hwnd)
		procSetFocus.Call(hwnd)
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

func capturePrimaryRawBGRA() (*image.RGBA, []byte, int, int, error) {
	wRet, _, _ := procGetSystemMetrics.Call(smCxScreen)
	hRet, _, _ := procGetSystemMetrics.Call(smCyScreen)
	width := int(wRet)
	height := int(hRet)
	if width <= 0 || height <= 0 {
		return nil, nil, 0, 0, fmt.Errorf("invalid screen dimensions")
	}

	hdcScreen, _, _ := procGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, nil, 0, 0, fmt.Errorf("GetDC failed")
	}
	defer procReleaseDC.Call(0, hdcScreen)

	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, nil, 0, 0, fmt.Errorf("CreateCompatibleDC failed")
	}
	defer procDeleteDC.Call(hdcMem)

	hBitmap, _, _ := procCreateCompatibleBitmap.Call(hdcScreen, uintptr(width), uintptr(height))
	if hBitmap == 0 {
		return nil, nil, 0, 0, fmt.Errorf("CreateCompatibleBitmap failed")
	}
	defer procDeleteObject.Call(hBitmap)

	oldObj, _, _ := procSelectObject.Call(hdcMem, hBitmap)
	defer procSelectObject.Call(hdcMem, oldObj)

	ok, _, _ := procBitBlt.Call(hdcMem, 0, 0, uintptr(width), uintptr(height), hdcScreen, 0, 0, srccopy)
	if ok == 0 {
		return nil, nil, 0, 0, fmt.Errorf("BitBlt failed")
	}

	bi := bitmapInfo{
		BmiHeader: bitmapInfoHeader{
			BiSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:       int32(width),
			BiHeight:      -int32(height),
			BiPlanes:      1,
			BiBitCount:    32,
			BiCompression: biRGB,
		},
	}

	buf := make([]byte, width*height*4)
	lines, _, _ := procGetDIBits.Call(
		hdcMem, hBitmap, 0, uintptr(height),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bi)),
		dibRGB,
	)
	if lines == 0 {
		return nil, nil, 0, 0, fmt.Errorf("GetDIBits failed")
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(buf); i += 4 {
		img.Pix[i] = buf[i+2]
		img.Pix[i+1] = buf[i+1]
		img.Pix[i+2] = buf[i]
		img.Pix[i+3] = 255
	}
	return img, buf, width, height, nil
}

func overlayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	overlayMu.Lock()
	sess := activeOverlay
	overlayMu.Unlock()

	if sess == nil || sess.hwnd != hwnd {
		ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return ret
	}

	switch msg {
	case wmEraseBkgnd:
		return 1

	case wmKeyDown:
		ctrlDown := (getAsyncKeyDown(vkControl))
		switch wParam {
		case vkEscape:
			procDestroyWindow.Call(hwnd)
			return 0
		case vkReturn:
			if sess.hasSel && sess.selWidth() > 4 && sess.selHeight() > 4 {
				sess.doCopyAndClose()
			}
			return 0
		case vkZ:
			if ctrlDown && len(sess.anns) > 0 {
				sess.anns = sess.anns[:len(sess.anns)-1]
				procInvalidateRect.Call(hwnd, 0, 0)
			}
			return 0
		case vkC:
			if ctrlDown && sess.hasSel && sess.selWidth() > 4 && sess.selHeight() > 4 {
				sess.doCopyAndClose()
			}
			return 0
		}

	case wmRButtonUp:
		if sess.hasSel {
			sess.hasSel = false
			sess.anns = nil
			sess.draft = nil
			sess.tool = toolNone
			procInvalidateRect.Call(hwnd, 0, 0)
		} else {
			procDestroyWindow.Call(hwnd)
		}
		return 0

	case wmLButtonDblClk:
		x := int(int16(lParam & 0xFFFF))
		y := int(int16((lParam >> 16) & 0xFFFF))
		if sess.hasSel && sess.tool == toolNone && ptInRect(x, y, sess.sel) {
			sess.doCopyAndClose()
			return 0
		}

	case wmLButtonDown:
		x := int(int16(lParam & 0xFFFF))
		y := int(int16((lParam >> 16) & 0xFFFF))

		// 1. 先判断是否点中了浮动工具栏按钮
		if sess.hasSel && sess.handleToolbarClick(x, y) {
			procInvalidateRect.Call(hwnd, 0, 0)
			return 0
		}

		// 2. 在选区内：如果选了画图工具则开始画标注，否则拖动选区
		if sess.hasSel && ptInRect(x, y, sess.sel) {
			if sess.tool != toolNone {
				sess.dragMode = 3
				sess.draft = &nativeAnnotation{
					tool:      sess.tool,
					col:       paletteColors[sess.colorIdx],
					lineWidth: sess.lineWidth,
					points:    []pointI32{{X: int32(x), Y: int32(y)}},
				}
				return 0
			}
			sess.dragMode = 2
			sess.startX = x
			sess.startY = y
			sess.origSel = sess.sel
			return 0
		}

		// 3. 重新开始框选
		sess.dragMode = 1
		sess.hasSel = true
		sess.anns = nil
		sess.draft = nil
		sess.tool = toolNone
		sess.startX = x
		sess.startY = y
		sess.sel = rect{Left: int32(x), Top: int32(y), Right: int32(x), Bottom: int32(y)}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmMouseMove:
		x := int(int16(lParam & 0xFFFF))
		y := int(int16((lParam >> 16) & 0xFFFF))
		if sess.dragMode == 0 {
			// 更新工具栏按钮悬停高亮与 Tooltip
			if sess.hasSel {
				nextHover := sess.hitTestToolbar(x, y)
				if nextHover != sess.hoverBtnID {
					sess.hoverBtnID = nextHover
					procInvalidateRect.Call(hwnd, 0, 0)
				}
			}
			return 0
		}

		switch sess.dragMode {
		case 1: // 框选
			sess.sel = normalizeRect(sess.startX, sess.startY, x, y)
		case 2: // 移动选区
			dx := x - sess.startX
			dy := y - sess.startY
			sw := int(sess.origSel.Right - sess.origSel.Left)
			sh := int(sess.origSel.Bottom - sess.origSel.Top)
			nx := clampInt(int(sess.origSel.Left)+dx, 0, sess.w-sw)
			ny := clampInt(int(sess.origSel.Top)+dy, 0, sess.h-sh)
			sess.sel = rect{Left: int32(nx), Top: int32(ny), Right: int32(nx + sw), Bottom: int32(ny + sh)}
		case 3: // 绘制标注
			if sess.draft != nil {
				pt := pointI32{X: int32(x), Y: int32(y)}
				if sess.draft.tool == toolPen || sess.draft.tool == toolMosaic {
					sess.draft.points = append(sess.draft.points, pt)
				} else {
					if len(sess.draft.points) == 1 {
						sess.draft.points = append(sess.draft.points, pt)
					} else {
						sess.draft.points[1] = pt
					}
				}
			}
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmLButtonUp:
		if sess.dragMode == 3 && sess.draft != nil {
			sess.anns = append(sess.anns, *sess.draft)
			sess.draft = nil
		}
		sess.dragMode = 0
		if sess.hasSel && (sess.selWidth() < 4 || sess.selHeight() < 4) {
			sess.hasSel = false
		}
		procInvalidateRect.Call(hwnd, 0, 0)
		return 0

	case wmPaint:
		sess.paint(hwnd)
		return 0

	case wmDestroy:
		overlayMu.Lock()
		if activeOverlay == sess {
			activeOverlay = nil
		}
		overlayMu.Unlock()
		procPostQuitMessage.Call(0)
		return 0
	}

	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func (s *nativeOverlaySession) selWidth() int  { return int(s.sel.Right - s.sel.Left) }
func (s *nativeOverlaySession) selHeight() int { return int(s.sel.Bottom - s.sel.Top) }

func (s *nativeOverlaySession) paint(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	defer procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))

	// 双缓冲防闪烁
	memDC, _, _ := procCreateCompatibleDC.Call(hdc)
	memBmp, _, _ := procCreateCompatibleBitmap.Call(hdc, uintptr(s.w), uintptr(s.h))
	oldBmp, _, _ := procSelectObject.Call(memDC, memBmp)
	defer func() {
		procSelectObject.Call(memDC, oldBmp)
		procDeleteObject.Call(memBmp)
		procDeleteDC.Call(memDC)
	}()

	// 1. 铺柔和暗色背景图
	procStretchDIBits.Call(
		memDC,
		0, 0, uintptr(s.w), uintptr(s.h),
		0, 0, uintptr(s.w), uintptr(s.h),
		uintptr(unsafe.Pointer(&s.dimBGRA[0])),
		uintptr(unsafe.Pointer(&s.bi)),
		dibRGB, srccopy,
	)

	// 2. 选区内 1:1 还原清晰原图
	if s.hasSel && s.selWidth() > 2 && s.selHeight() > 2 {
		sw := s.selWidth()
		sh := s.selHeight()
		// StretchDIBits 的 srcY 在 top-down DIB 中从底部算：h - sel.Bottom
		srcY := s.h - int(s.sel.Bottom)
		procStretchDIBits.Call(
			memDC,
			uintptr(s.sel.Left), uintptr(s.sel.Top), uintptr(sw), uintptr(sh),
			uintptr(s.sel.Left), uintptr(srcY), uintptr(sw), uintptr(sh),
			uintptr(unsafe.Pointer(&s.rawBGRA[0])),
			uintptr(unsafe.Pointer(&s.bi)),
			dibRGB, srccopy,
		)

		// 绘制所有标注
		for _, a := range s.anns {
			s.drawAnnotationGDI(memDC, a)
		}
		if s.draft != nil {
			s.drawAnnotationGDI(memDC, *s.draft)
		}

		// 青蓝色清晰选区边框
		borderBrush, _, _ := procCreateSolidBrush.Call(0x00F8BD38) // BGR: #38bdf8
		if borderBrush != 0 {
			procFrameRect.Call(memDC, uintptr(unsafe.Pointer(&s.sel)), borderBrush)
			// 4 角点
			corners := [4]rect{
				{s.sel.Left - 3, s.sel.Top - 3, s.sel.Left + 4, s.sel.Top + 4},
				{s.sel.Right - 4, s.sel.Top - 3, s.sel.Right + 3, s.sel.Top + 4},
				{s.sel.Left - 3, s.sel.Bottom - 4, s.sel.Left + 4, s.sel.Bottom + 3},
				{s.sel.Right - 4, s.sel.Bottom - 4, s.sel.Right + 3, s.sel.Bottom + 3},
			}
			for _, cr := range corners {
				procFillRect.Call(memDC, uintptr(unsafe.Pointer(&cr)), borderBrush)
			}
			procDeleteObject.Call(borderBrush)
		}

		// 尺寸标签
		sizeText := fmt.Sprintf("%d × %d", sw, sh)
		ty := int(s.sel.Top) - 26
		if ty < 6 {
			ty = int(s.sel.Top) + 6
		}
		s.drawBadge(memDC, int(s.sel.Left), ty, 96, 22, sizeText, 0x00221B16, 0x00F8BD38)

		// 浮动工具栏
		s.drawToolbar(memDC)
	} else {
		// 顶部极简提示胶囊
		s.drawBadge(memDC, (s.w-320)/2, 24, 320, 32, "拖拽框选截图 · 右键或 Esc 退出", 0x00241D18, 0x00F0F4F8)
	}

	procBitBlt.Call(hdc, 0, 0, uintptr(s.w), uintptr(s.h), memDC, 0, 0, srccopy)
}

func (s *nativeOverlaySession) drawAnnotationGDI(hdc uintptr, a nativeAnnotation) {
	if len(a.points) == 0 {
		return
	}
	bgr := uint32(a.col.B)<<16 | uint32(a.col.G)<<8 | uint32(a.col.R)
	pen, _, _ := procCreatePen.Call(psSolid, uintptr(a.lineWidth), uintptr(bgr))
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	nullBr, _, _ := procGetStockObject.Call(nullBrush)
	oldBr, _, _ := procSelectObject.Call(hdc, nullBr)
	defer func() {
		procSelectObject.Call(hdc, oldBr)
		procSelectObject.Call(hdc, oldPen)
		procDeleteObject.Call(pen)
	}()

	p0 := a.points[0]
	p1 := a.points[len(a.points)-1]

	switch a.tool {
	case toolRect:
		r := normalizeRect(int(p0.X), int(p0.Y), int(p1.X), int(p1.Y))
		procRectangle.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom))
	case toolEllipse:
		r := normalizeRect(int(p0.X), int(p0.Y), int(p1.X), int(p1.Y))
		procEllipse.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom))
	case toolLine:
		procMoveToEx.Call(hdc, uintptr(p0.X), uintptr(p0.Y), 0)
		procLineTo.Call(hdc, uintptr(p1.X), uintptr(p1.Y))
	case toolArrow:
		procMoveToEx.Call(hdc, uintptr(p0.X), uintptr(p0.Y), 0)
		procLineTo.Call(hdc, uintptr(p1.X), uintptr(p1.Y))
		angle := math.Atan2(float64(p1.Y-p0.Y), float64(p1.X-p0.X))
		head := float64(a.lineWidth*4 + 8)
		pts := [3]pointI32{
			p1,
			{X: int32(float64(p1.X) - head*math.Cos(angle-math.Pi/6)), Y: int32(float64(p1.Y) - head*math.Sin(angle-math.Pi/6))},
			{X: int32(float64(p1.X) - head*math.Cos(angle+math.Pi/6)), Y: int32(float64(p1.Y) - head*math.Sin(angle+math.Pi/6))},
		}
		fillBr, _, _ := procCreateSolidBrush.Call(uintptr(bgr))
		prevBr, _, _ := procSelectObject.Call(hdc, fillBr)
		procPolygon.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), 3)
		procSelectObject.Call(hdc, prevBr)
		procDeleteObject.Call(fillBr)
	case toolPen:
		procMoveToEx.Call(hdc, uintptr(p0.X), uintptr(p0.Y), 0)
		for i := 1; i < len(a.points); i++ {
			procLineTo.Call(hdc, uintptr(a.points[i].X), uintptr(a.points[i].Y))
		}
	case toolMosaic:
		block := 12
		for _, pt := range a.points {
			bx := (int(pt.X) / block) * block
			by := (int(pt.Y) / block) * block
			c := s.sampleAvgColor(bx, by, block)
			cbgr := uint32(c.B)<<16 | uint32(c.G)<<8 | uint32(c.R)
			br, _, _ := procCreateSolidBrush.Call(uintptr(cbgr))
			rr := rect{Left: int32(bx), Top: int32(by), Right: int32(bx + block), Bottom: int32(by + block)}
			procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rr)), br)
			procDeleteObject.Call(br)
		}
	}
}

func (s *nativeOverlaySession) drawToolbar(hdc uintptr) {
	// 微信 / 飞书风格：洁净浅白底板 + 纯线性矢量图标 + 细分割线 + 悬停微灰高亮 + 仅完成按钮用微信绿
	type iconSpec struct {
		id      string
		tip     string
		divider bool
	}
	items := []iconSpec{
		{id: "rect", tip: "矩形"},
		{id: "ellipse", tip: "椭圆"},
		{id: "arrow", tip: "箭头"},
		{id: "line", tip: "直线"},
		{id: "pen", tip: "画笔"},
		{id: "mosaic", tip: "马赛克"},
		{id: "sep1", divider: true},
		{id: "undo", tip: "撤销 (Ctrl+Z)"},
		{id: "sep2", divider: true},
		{id: "pin", tip: "贴图固定到屏幕"},
		{id: "save", tip: "保存图片"},
		{id: "cancel", tip: "退出 (Esc)"},
		{id: "copy", tip: "完成并复制 (Enter)"},
	}

	const (
		btnSize = 30
		btnGap  = 4
		sepW    = 11
		padX    = 8
		barH    = 40
	)

	totalW := padX * 2
	for _, it := range items {
		if it.divider {
			totalW += sepW
		} else {
			totalW += btnSize + btnGap
		}
	}
	totalW -= btnGap

	bx := clampInt(int(s.sel.Right)-totalW, 10, s.w-totalW-10)
	by := int(s.sel.Bottom) + 8
	placeAbove := false
	if by+barH+46 > s.h {
		by = int(s.sel.Top) - barH - 8
		placeAbove = true
		if by < 10 {
			by = int(s.sel.Bottom) - barH - 8
			placeAbove = false
		}
	}

	// 外层微阴影（模拟自然悬浮层次）
	shadowBr, _, _ := procCreateSolidBrush.Call(0x00181818)
	shadowPen, _, _ := procCreatePen.Call(psSolid, 1, 0x00181818)
	oldBr, _, _ := procSelectObject.Call(hdc, shadowBr)
	oldPen, _, _ := procSelectObject.Call(hdc, shadowPen)
	procRoundRect.Call(hdc, uintptr(bx+1), uintptr(by+2), uintptr(bx+totalW+1), uintptr(by+barH+2), 10, 10)
	procSelectObject.Call(hdc, oldBr)
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(shadowBr)
	procDeleteObject.Call(shadowPen)

	// 洁净浅白底板 (#FCFCFD) + 细腻边框 (#DCDFE6)
	bgBr, _, _ := procCreateSolidBrush.Call(0x00FDFCFC)
	borderPen, _, _ := procCreatePen.Call(psSolid, 1, 0x00E6DFDC)
	oldBr, _, _ = procSelectObject.Call(hdc, bgBr)
	oldPen, _, _ = procSelectObject.Call(hdc, borderPen)
	procRoundRect.Call(hdc, uintptr(bx), uintptr(by), uintptr(bx+totalW), uintptr(by+barH), 10, 10)
	procSelectObject.Call(hdc, oldBr)
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(bgBr)
	procDeleteObject.Call(borderPen)

	s.buttons = s.buttons[:0]
	curX := bx + padX
	var hoveredBtn *toolbarButton

	for _, it := range items {
		if it.divider {
			sx := curX + sepW/2
			sepPen, _, _ := procCreatePen.Call(psSolid, 1, 0x00E8E6E2)
			op, _, _ := procSelectObject.Call(hdc, sepPen)
			procMoveToEx.Call(hdc, uintptr(sx), uintptr(by+11), 0)
			procLineTo.Call(hdc, uintptr(sx), uintptr(by+barH-11))
			procSelectObject.Call(hdc, op)
			procDeleteObject.Call(sepPen)
			curX += sepW
			continue
		}

		br := rect{
			Left:   int32(curX),
			Top:    int32(by + (barH-btnSize)/2),
			Right:  int32(curX + btnSize),
			Bottom: int32(by + (barH-btnSize)/2 + btnSize),
		}
		tb := toolbarButton{id: it.id, label: it.tip, rect: br}
		s.buttons = append(s.buttons, tb)

		isActive := (it.id == "rect" && s.tool == toolRect) ||
			(it.id == "ellipse" && s.tool == toolEllipse) ||
			(it.id == "arrow" && s.tool == toolArrow) ||
			(it.id == "line" && s.tool == toolLine) ||
			(it.id == "pen" && s.tool == toolPen) ||
			(it.id == "mosaic" && s.tool == toolMosaic)
		isHover := s.hoverBtnID == it.id
		if isHover {
			cp := tb
			hoveredBtn = &cp
		}

		// 按钮底色：平时完全透明，选中/悬停才有克制的极淡底色
		if isActive {
			s.fillRoundBox(hdc, br, 0x00F0F9EB, 6) // 极淡绿底
		} else if isHover {
			if it.id == "cancel" {
				s.fillRoundBox(hdc, br, 0x00EEEEFD, 6) // 悬停极淡红
			} else {
				s.fillRoundBox(hdc, br, 0x00F2F0EE, 6) // 悬停极淡灰
			}
		}

		// 图标色：默认沉稳炭灰 (#333740)，选中/完成为微信绿 (#07C160)，取消悬停微红
		var iconBGR uint32 = 0x00403733
		if isActive || it.id == "copy" {
			iconBGR = 0x0060C107 // BGR: #07C160 微信经典绿
		} else if it.id == "cancel" && isHover {
			iconBGR = 0x00453BF5
		} else if it.id == "undo" && len(s.anns) == 0 {
			iconBGR = 0x00C4C0BC // 无可撤销时淡灰
		}

		s.drawVectorIcon(hdc, it.id, int(br.Left), int(br.Top), btnSize, iconBGR)
		curX += btnSize + btnGap
	}

	// 二级属性浮条：仅当选中了画图工具（矩形/椭圆/箭头/直线/画笔）时自然展开
	s.subButtons = s.subButtons[:0]
	if s.tool != toolNone && s.tool != toolMosaic {
		subW := 232
		subH := 32
		sx := clampInt(bx, 10, s.w-subW-10)
		sy := by + barH + 6
		if placeAbove || sy+subH > s.h-8 {
			sy = by - subH - 6
		}

		// 白底小胶囊
		bgB, _, _ := procCreateSolidBrush.Call(0x00FDFCFC)
		bdP, _, _ := procCreatePen.Call(psSolid, 1, 0x00E6DFDC)
		ob, _, _ := procSelectObject.Call(hdc, bgB)
		op, _, _ := procSelectObject.Call(hdc, bdP)
		procRoundRect.Call(hdc, uintptr(sx), uintptr(sy), uintptr(sx+subW), uintptr(sy+subH), 8, 8)
		procSelectObject.Call(hdc, ob)
		procSelectObject.Call(hdc, op)
		procDeleteObject.Call(bgB)
		procDeleteObject.Call(bdP)

		// 3 档线宽圆点 (2 / 4 / 7)
		widths := []int{2, 4, 7}
		wx := sx + 10
		for i, wVal := range widths {
			wr := rect{Left: int32(wx), Top: int32(sy + 4), Right: int32(wx + 22), Bottom: int32(sy + 28)}
			s.subButtons = append(s.subButtons, toolbarButton{
				id:   fmt.Sprintf("w:%d", wVal),
				rect: wr,
			})
			dotR := 3 + i*2
			cx := wx + 11
			cy := sy + 16
			col := uint32(0x00908882)
			if s.lineWidth == wVal || (s.lineWidth == 3 && wVal == 4) {
				col = 0x0060C107 // 选中绿点
			}
			s.fillCircle(hdc, cx, cy, dotR, col)
			wx += 24
		}

		// 细分割线
		sepP, _, _ := procCreatePen.Call(psSolid, 1, 0x00E8E6E2)
		op2, _, _ := procSelectObject.Call(hdc, sepP)
		procMoveToEx.Call(hdc, uintptr(wx+4), uintptr(sy+8), 0)
		procLineTo.Call(hdc, uintptr(wx+4), uintptr(sy+subH-8))
		procSelectObject.Call(hdc, op2)
		procDeleteObject.Call(sepP)

		// 6 个色板圆点
		cx0 := wx + 14
		for i, c := range paletteColors {
			cr := rect{Left: int32(cx0), Top: int32(sy + 5), Right: int32(cx0 + 20), Bottom: int32(sy + 27)}
			s.subButtons = append(s.subButtons, toolbarButton{
				id:   fmt.Sprintf("c:%d", i),
				rect: cr,
			})
			bgr := uint32(c.B)<<16 | uint32(c.G)<<8 | uint32(c.R)
			if s.colorIdx == i {
				s.fillCircle(hdc, cx0+10, sy+16, 9, 0x0060C107)
				s.fillCircle(hdc, cx0+10, sy+16, 7, 0x00FFFFFF)
				s.fillCircle(hdc, cx0+10, sy+16, 6, bgr)
			} else {
				if c.R > 240 && c.G > 240 && c.B > 240 {
					s.fillCircle(hdc, cx0+10, sy+16, 7, 0x00CCCCCC)
					s.fillCircle(hdc, cx0+10, sy+16, 6, bgr)
				} else {
					s.fillCircle(hdc, cx0+10, sy+16, 7, bgr)
				}
			}
			cx0 += 23
		}
	}

	// 悬停自然 Tooltip
	if hoveredBtn != nil && hoveredBtn.label != "" {
		tipW := len([]rune(hoveredBtn.label))*13 + 18
		if tipW < 46 {
			tipW = 46
		}
		tx := clampInt(int(hoveredBtn.rect.Left)+btnSize/2-tipW/2, 8, s.w-tipW-8)
		ty := by - 28
		if placeAbove {
			ty = by + barH + 6
		}
		s.drawBadge(hdc, tx, ty, tipW, 22, hoveredBtn.label, 0x002B2724, 0x00F8FAFC)
	}
}

func (s *nativeOverlaySession) fillRoundBox(hdc uintptr, r rect, bgr uint32, radius int) {
	br, _, _ := procCreateSolidBrush.Call(uintptr(bgr))
	pen, _, _ := procCreatePen.Call(psSolid, 1, uintptr(bgr))
	ob, _, _ := procSelectObject.Call(hdc, br)
	op, _, _ := procSelectObject.Call(hdc, pen)
	procRoundRect.Call(hdc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom), uintptr(radius), uintptr(radius))
	procSelectObject.Call(hdc, ob)
	procSelectObject.Call(hdc, op)
	procDeleteObject.Call(br)
	procDeleteObject.Call(pen)
}

func (s *nativeOverlaySession) fillCircle(hdc uintptr, cx, cy, r int, bgr uint32) {
	br, _, _ := procCreateSolidBrush.Call(uintptr(bgr))
	pen, _, _ := procCreatePen.Call(psSolid, 1, uintptr(bgr))
	ob, _, _ := procSelectObject.Call(hdc, br)
	op, _, _ := procSelectObject.Call(hdc, pen)
	procEllipse.Call(hdc, uintptr(cx-r), uintptr(cy-r), uintptr(cx+r+1), uintptr(cy+r+1))
	procSelectObject.Call(hdc, ob)
	procSelectObject.Call(hdc, op)
	procDeleteObject.Call(br)
	procDeleteObject.Call(pen)
}

// drawVectorIcon 使用 GDI 精细绘制微信/飞书风格线性矢量图标
func (s *nativeOverlaySession) drawVectorIcon(hdc uintptr, id string, x, y, size int, bgr uint32) {
	cx := x + size/2
	cy := y + size/2
	pen, _, _ := procCreatePen.Call(psSolid, 2, uintptr(bgr))
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	nullBr, _, _ := procGetStockObject.Call(nullBrush)
	oldBr, _, _ := procSelectObject.Call(hdc, nullBr)
	defer func() {
		procSelectObject.Call(hdc, oldBr)
		procSelectObject.Call(hdc, oldPen)
		procDeleteObject.Call(pen)
	}()

	switch id {
	case "rect":
		procRoundRect.Call(hdc, uintptr(cx-7), uintptr(cy-6), uintptr(cx+7), uintptr(cy+6), 2, 2)
	case "ellipse":
		procEllipse.Call(hdc, uintptr(cx-7), uintptr(cy-6), uintptr(cx+7), uintptr(cy+6))
	case "line":
		procMoveToEx.Call(hdc, uintptr(cx-6), uintptr(cy+6), 0)
		procLineTo.Call(hdc, uintptr(cx+6), uintptr(cy-6))
	case "arrow":
		procMoveToEx.Call(hdc, uintptr(cx-6), uintptr(cy+6), 0)
		procLineTo.Call(hdc, uintptr(cx+5), uintptr(cy-5))
		procMoveToEx.Call(hdc, uintptr(cx+6), uintptr(cy-6), 0)
		procLineTo.Call(hdc, uintptr(cx+0), uintptr(cy-6))
		procMoveToEx.Call(hdc, uintptr(cx+6), uintptr(cy-6), 0)
		procLineTo.Call(hdc, uintptr(cx+6), uintptr(cy+0))
	case "pen":
		// 自由曲线 + 笔尖
		procMoveToEx.Call(hdc, uintptr(cx-6), uintptr(cy+5), 0)
		procLineTo.Call(hdc, uintptr(cx-1), uintptr(cy-2))
		procLineTo.Call(hdc, uintptr(cx+2), uintptr(cy+2))
		procLineTo.Call(hdc, uintptr(cx+6), uintptr(cy-5))
	case "mosaic":
		// 3x3 棋盘格马赛克图标
		br, _, _ := procCreateSolidBrush.Call(uintptr(bgr))
		cell := 4
		ox, oy := cx-6, cy-6
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				if (r+c)%2 == 0 {
					rr := rect{
						Left:   int32(ox + c*cell),
						Top:    int32(oy + r*cell),
						Right:  int32(ox + (c+1)*cell),
						Bottom: int32(oy + (r+1)*cell),
					}
					procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rr)), br)
				}
			}
		}
		procDeleteObject.Call(br)
	case "undo":
		// 回弯撤销箭头
		procMoveToEx.Call(hdc, uintptr(cx-6), uintptr(cy-2), 0)
		procLineTo.Call(hdc, uintptr(cx-2), uintptr(cy-6))
		procMoveToEx.Call(hdc, uintptr(cx-6), uintptr(cy-2), 0)
		procLineTo.Call(hdc, uintptr(cx-2), uintptr(cy+2))
		procMoveToEx.Call(hdc, uintptr(cx-5), uintptr(cy-2), 0)
		procLineTo.Call(hdc, uintptr(cx+3), uintptr(cy-2))
		procLineTo.Call(hdc, uintptr(cx+6), uintptr(cy+1))
		procLineTo.Call(hdc, uintptr(cx+6), uintptr(cy+4))
		procLineTo.Call(hdc, uintptr(cx+3), uintptr(cy+6))
		procLineTo.Call(hdc, uintptr(cx-2), uintptr(cy+6))
	case "pin":
		// 精致图钉
		procMoveToEx.Call(hdc, uintptr(cx-4), uintptr(cy-6), 0)
		procLineTo.Call(hdc, uintptr(cx+4), uintptr(cy-6))
		procMoveToEx.Call(hdc, uintptr(cx-3), uintptr(cy-6), 0)
		procLineTo.Call(hdc, uintptr(cx-3), uintptr(cy+0))
		procLineTo.Call(hdc, uintptr(cx-5), uintptr(cy+2))
		procLineTo.Call(hdc, uintptr(cx+5), uintptr(cy+2))
		procLineTo.Call(hdc, uintptr(cx+3), uintptr(cy+0))
		procLineTo.Call(hdc, uintptr(cx+3), uintptr(cy-6))
		procMoveToEx.Call(hdc, uintptr(cx), uintptr(cy+2), 0)
		procLineTo.Call(hdc, uintptr(cx), uintptr(cy+7))
	case "save":
		// 向下箭头 + 托盘
		procMoveToEx.Call(hdc, uintptr(cx), uintptr(cy-6), 0)
		procLineTo.Call(hdc, uintptr(cx), uintptr(cy+3))
		procMoveToEx.Call(hdc, uintptr(cx-3), uintptr(cy+0), 0)
		procLineTo.Call(hdc, uintptr(cx), uintptr(cy+3))
		procLineTo.Call(hdc, uintptr(cx+3), uintptr(cy+0))
		procMoveToEx.Call(hdc, uintptr(cx-6), uintptr(cy+3), 0)
		procLineTo.Call(hdc, uintptr(cx-6), uintptr(cy+6))
		procLineTo.Call(hdc, uintptr(cx+6), uintptr(cy+6))
		procLineTo.Call(hdc, uintptr(cx+6), uintptr(cy+3))
	case "cancel":
		procMoveToEx.Call(hdc, uintptr(cx-5), uintptr(cy-5), 0)
		procLineTo.Call(hdc, uintptr(cx+5), uintptr(cy+5))
		procMoveToEx.Call(hdc, uintptr(cx+5), uintptr(cy-5), 0)
		procLineTo.Call(hdc, uintptr(cx-5), uintptr(cy+5))
	case "copy":
		// 经典对勾
		procMoveToEx.Call(hdc, uintptr(cx-6), uintptr(cy+0), 0)
		procLineTo.Call(hdc, uintptr(cx-1), uintptr(cy+5))
		procLineTo.Call(hdc, uintptr(cx+7), uintptr(cy-5))
	}
}

func (s *nativeOverlaySession) hitTestToolbar(x, y int) string {
	for _, btn := range s.buttons {
		if ptInRect(x, y, btn.rect) {
			return btn.id
		}
	}
	for _, btn := range s.subButtons {
		if ptInRect(x, y, btn.rect) {
			return btn.id
		}
	}
	return ""
}

func (s *nativeOverlaySession) handleToolbarClick(x, y int) bool {
	// 先检查二级颜色/线宽浮条
	for _, btn := range s.subButtons {
		if ptInRect(x, y, btn.rect) {
			var v int
			if _, err := fmt.Sscanf(btn.id, "w:%d", &v); err == nil {
				s.lineWidth = v
				return true
			}
			if _, err := fmt.Sscanf(btn.id, "c:%d", &v); err == nil && v >= 0 && v < len(paletteColors) {
				s.colorIdx = v
				return true
			}
		}
	}

	for _, btn := range s.buttons {
		if ptInRect(x, y, btn.rect) {
			switch btn.id {
			case "rect":
				s.toggleTool(toolRect)
			case "ellipse":
				s.toggleTool(toolEllipse)
			case "arrow":
				s.toggleTool(toolArrow)
			case "line":
				s.toggleTool(toolLine)
			case "pen":
				s.toggleTool(toolPen)
			case "mosaic":
				s.toggleTool(toolMosaic)
			case "undo":
				if len(s.anns) > 0 {
					s.anns = s.anns[:len(s.anns)-1]
				}
			case "pin":
				s.doPinAndClose()
			case "save":
				s.doSaveAndClose()
			case "copy":
				s.doCopyAndClose()
			case "cancel":
				procDestroyWindow.Call(s.hwnd)
			}
			return true
		}
	}
	return false
}

func (s *nativeOverlaySession) toggleTool(t nativeTool) {
	if s.tool == t {
		s.tool = toolNone
	} else {
		s.tool = t
	}
}

// composeSelectionImage 将选区原图 + 所有标注合成为最终 RGBA 图像（用于复制 / 贴图 / 保存）
func (s *nativeOverlaySession) composeSelectionImage() *image.RGBA {
	sw := s.selWidth()
	sh := s.selHeight()
	out := image.NewRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(out, out.Bounds(), s.rawImg, image.Pt(int(s.sel.Left), int(s.sel.Top)), draw.Src)

	ox := int(s.sel.Left)
	oy := int(s.sel.Top)
	for _, a := range s.anns {
		s.rasterizeAnnotation(out, a, ox, oy)
	}
	return out
}

func (s *nativeOverlaySession) rasterizeAnnotation(img *image.RGBA, a nativeAnnotation, ox, oy int) {
	if len(a.points) == 0 {
		return
	}
	p0 := image.Pt(int(a.points[0].X)-ox, int(a.points[0].Y)-oy)
	p1 := image.Pt(int(a.points[len(a.points)-1].X)-ox, int(a.points[len(a.points)-1].Y)-oy)

	switch a.tool {
	case toolRect:
		x0, x1 := minInt(p0.X, p1.X), maxInt(p0.X, p1.X)
		y0, y1 := minInt(p0.Y, p1.Y), maxInt(p0.Y, p1.Y)
		drawThickLine(img, x0, y0, x1, y0, a.lineWidth, a.col)
		drawThickLine(img, x1, y0, x1, y1, a.lineWidth, a.col)
		drawThickLine(img, x1, y1, x0, y1, a.lineWidth, a.col)
		drawThickLine(img, x0, y1, x0, y0, a.lineWidth, a.col)
	case toolEllipse:
		cx := float64(p0.X+p1.X) / 2
		cy := float64(p0.Y+p1.Y) / 2
		rx := math.Abs(float64(p1.X-p0.X)) / 2
		ry := math.Abs(float64(p1.Y-p0.Y)) / 2
		steps := int(math.Max(64, (rx+ry)*2))
		for i := 0; i < steps; i++ {
			t := float64(i) * 2 * math.Pi / float64(steps)
			px := int(cx + rx*math.Cos(t))
			py := int(cy + ry*math.Sin(t))
			drawDisc(img, px, py, a.lineWidth/2+1, a.col)
		}
	case toolLine:
		drawThickLine(img, p0.X, p0.Y, p1.X, p1.Y, a.lineWidth, a.col)
	case toolArrow:
		drawThickLine(img, p0.X, p0.Y, p1.X, p1.Y, a.lineWidth, a.col)
		angle := math.Atan2(float64(p1.Y-p0.Y), float64(p1.X-p0.X))
		head := float64(a.lineWidth*4 + 8)
		ax := int(float64(p1.X) - head*math.Cos(angle-math.Pi/6))
		ay := int(float64(p1.Y) - head*math.Sin(angle-math.Pi/6))
		bx := int(float64(p1.X) - head*math.Cos(angle+math.Pi/6))
		by := int(float64(p1.Y) - head*math.Sin(angle+math.Pi/6))
		drawThickLine(img, p1.X, p1.Y, ax, ay, a.lineWidth, a.col)
		drawThickLine(img, p1.X, p1.Y, bx, by, a.lineWidth, a.col)
	case toolPen:
		for i := 1; i < len(a.points); i++ {
			drawThickLine(
				img,
				int(a.points[i-1].X)-ox, int(a.points[i-1].Y)-oy,
				int(a.points[i].X)-ox, int(a.points[i].Y)-oy,
				a.lineWidth, a.col,
			)
		}
	case toolMosaic:
		block := 12
		for _, pt := range a.points {
			bx := (int(pt.X) / block) * block
			by := (int(pt.Y) / block) * block
			c := s.sampleAvgColor(bx, by, block)
			for dy := 0; dy < block; dy++ {
				for dx := 0; dx < block; dx++ {
					px := bx + dx - ox
					py := by + dy - oy
					if px >= 0 && py >= 0 && px < img.Bounds().Dx() && py < img.Bounds().Dy() {
						img.SetRGBA(px, py, c)
					}
				}
			}
		}
	}
}

func (s *nativeOverlaySession) doCopyAndClose() {
	img := s.composeSelectionImage()
	dataURL := encodeImageDataURL(img)
	_ = CopyPNGDataURLToClipboard(dataURL)
	cb := s.onDone
	procDestroyWindow.Call(s.hwnd)
	if cb != nil {
		go cb("copied")
	}
}

func (s *nativeOverlaySession) doPinAndClose() {
	img := s.composeSelectionImage()
	px, py := int(s.sel.Left), int(s.sel.Top)
	cb := s.onDone
	procDestroyWindow.Call(s.hwnd)
	go func() {
		_ = pinDecodedImage(img, px, py)
		if cb != nil {
			cb("pinned")
		}
	}()
}

func (s *nativeOverlaySession) doSaveAndClose() {
	img := s.composeSelectionImage()
	dataURL := encodeImageDataURL(img)
	saveFn := s.onSave
	procDestroyWindow.Call(s.hwnd)
	if saveFn != nil {
		go saveFn(dataURL)
	}
}

func (s *nativeOverlaySession) sampleAvgColor(bx, by, block int) color.RGBA {
	var rSum, gSum, bSum, cnt int
	for dy := 0; dy < block; dy += 2 {
		for dx := 0; dx < block; dx += 2 {
			px := clampInt(bx+dx, 0, s.w-1)
			py := clampInt(by+dy, 0, s.h-1)
			c := s.rawImg.RGBAAt(px, py)
			rSum += int(c.R)
			gSum += int(c.G)
			bSum += int(c.B)
			cnt++
		}
	}
	if cnt == 0 {
		return color.RGBA{R: 64, G: 64, B: 64, A: 255}
	}
	return color.RGBA{R: byte(rSum / cnt), G: byte(gSum / cnt), B: byte(bSum / cnt), A: 255}
}

func (s *nativeOverlaySession) drawBadge(hdc uintptr, x, y, w, h int, text string, bgBGR, textBGR uint32) {
	br, _, _ := procCreateSolidBrush.Call(uintptr(bgBGR))
	pen, _, _ := procCreatePen.Call(psSolid, 1, uintptr(bgBGR))
	oldBr, _, _ := procSelectObject.Call(hdc, br)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procRoundRect.Call(hdc, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y+h), 8, 8)
	procSelectObject.Call(hdc, oldBr)
	procSelectObject.Call(hdc, oldPen)
	procDeleteObject.Call(br)
	procDeleteObject.Call(pen)

	fontFace, _ := syscall.UTF16PtrFromString("Microsoft YaHei UI")
	hFont, _, _ := procCreateFontW.Call(
		uintptr(uint32(^uint32(13-1))), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(fontFace)),
	)
	oldFont, _, _ := procSelectObject.Call(hdc, hFont)
	procSetBkMode.Call(hdc, transparentBk)
	procSetTextColor.Call(hdc, uintptr(textBGR))
	txtPtr, _ := syscall.UTF16PtrFromString(text)
	tr := rect{Left: int32(x), Top: int32(y), Right: int32(x + w), Bottom: int32(y + h)}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(txtPtr)), ^uintptr(0), uintptr(unsafe.Pointer(&tr)), dtCenter|dtVCenter|dtSingleLine)
	procSelectObject.Call(hdc, oldFont)
	procDeleteObject.Call(hFont)
}

func encodeImageDataURL(img image.Image) string {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	_ = enc.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func drawDisc(img *image.RGBA, cx, cy, r int, col color.RGBA) {
	b := img.Bounds()
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			if dx*dx+dy*dy <= r*r {
				px, py := cx+dx, cy+dy
				if px >= b.Min.X && px < b.Max.X && py >= b.Min.Y && py < b.Max.Y {
					img.SetRGBA(px, py, col)
				}
			}
		}
	}
}

func drawThickLine(img *image.RGBA, x0, y0, x1, y1, width int, col color.RGBA) {
	dx := float64(x1 - x0)
	dy := float64(y1 - y0)
	steps := int(math.Max(math.Abs(dx), math.Abs(dy)))
	if steps == 0 {
		drawDisc(img, x0, y0, width/2+1, col)
		return
	}
	r := width / 2
	if r < 1 {
		r = 1
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		drawDisc(img, int(float64(x0)+dx*t), int(float64(y0)+dy*t), r, col)
	}
}

func getAsyncKeyDown(vk int) bool {
	ret, _, _ := procGetKeyState.Call(uintptr(vk))
	return (uint16(ret) & 0x8000) != 0
}

func normalizeRect(x0, y0, x1, y1 int) rect {
	return rect{
		Left:   int32(minInt(x0, x1)),
		Top:    int32(minInt(y0, y1)),
		Right:  int32(maxInt(x0, x1)),
		Bottom: int32(maxInt(y0, y1)),
	}
}

func ptInRect(x, y int, r rect) bool {
	return x >= int(r.Left) && x <= int(r.Right) && y >= int(r.Top) && y <= int(r.Bottom)
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
