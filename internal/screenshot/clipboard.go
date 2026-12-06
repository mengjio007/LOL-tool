package screenshot

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"strings"
	"unsafe"
)

var (
	procOpenClipboard    = modUser32.NewProc("OpenClipboard")
	procCloseClipboard   = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard   = modUser32.NewProc("EmptyClipboard")
	procSetClipboardData = modUser32.NewProc("SetClipboardData")
	procGlobalAlloc      = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock       = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock     = modKernel32.NewProc("GlobalUnlock")
	procGlobalFree       = modKernel32.NewProc("GlobalFree")
)

const (
	cfDIB    = 8
	gmemMove = 0x0002
)

// DecodePNGDataURL 解码前端传来的 data:image/png;base64,... 为原始 PNG 字节和 image.Image
func DecodePNGDataURL(dataURL string) ([]byte, image.Image, error) {
	b64 := strings.TrimSpace(dataURL)
	if idx := strings.Index(b64, ","); idx >= 0 {
		b64 = b64[idx+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, nil, fmt.Errorf("base64 decode failed: %w", err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, nil, fmt.Errorf("png decode failed: %w", err)
	}
	return raw, img, nil
}

// CopyPNGDataURLToClipboard 将 PNG 图片写入 Windows 剪贴板 (CF_DIB)，可直接 Ctrl+V 到微信/QQ/Discord
func CopyPNGDataURLToClipboard(dataURL string) error {
	_, img, err := DecodePNGDataURL(dataURL)
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("empty image")
	}

	// 构造 32-bit bottom-up DIB (BITMAPINFOHEADER + BGRA 像素)
	headerSize := 40
	pixelBytes := w * h * 4
	totalSize := headerSize + pixelBytes
	dib := make([]byte, totalSize)

	binary.LittleEndian.PutUint32(dib[0:4], uint32(headerSize))
	binary.LittleEndian.PutUint32(dib[4:8], uint32(int32(w)))
	binary.LittleEndian.PutUint32(dib[8:12], uint32(int32(h))) // bottom-up
	binary.LittleEndian.PutUint16(dib[12:14], 1)               // planes
	binary.LittleEndian.PutUint16(dib[14:16], 32)              // bpp
	binary.LittleEndian.PutUint32(dib[16:20], biRGB)
	binary.LittleEndian.PutUint32(dib[20:24], uint32(pixelBytes))

	offset := headerSize
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			dib[offset] = byte(b >> 8)
			dib[offset+1] = byte(g >> 8)
			dib[offset+2] = byte(r >> 8)
			dib[offset+3] = byte(a >> 8)
			offset += 4
		}
	}

	hMem, _, _ := procGlobalAlloc.Call(gmemMove, uintptr(totalSize))
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed")
	}
	dst := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), totalSize)
	copy(dst, dib)
	procGlobalUnlock.Call(hMem)

	ok, _, _ := procOpenClipboard.Call(0)
	if ok == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("OpenClipboard failed")
	}
	defer procCloseClipboard.Call()

	procEmptyClipboard.Call()
	res, _, _ := procSetClipboardData.Call(cfDIB, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed")
	}
	return nil
}
