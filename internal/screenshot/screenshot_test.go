package screenshot

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestParseHotkey(t *testing.T) {
	mods, vk, err := ParseHotkey("Alt+A")
	if err != nil {
		t.Fatalf("ParseHotkey Alt+A failed: %v", err)
	}
	if mods != modAlt || vk != uint32('A') {
		t.Fatalf("unexpected Alt+A result: mods=%d vk=%d", mods, vk)
	}

	mods, vk, err = ParseHotkey("Ctrl+Shift+F2")
	if err != nil {
		t.Fatalf("ParseHotkey Ctrl+Shift+F2 failed: %v", err)
	}
	if mods != (modControl|modShift) || vk != 0x71 {
		t.Fatalf("unexpected Ctrl+Shift+F2 result: mods=%d vk=%x", mods, vk)
	}

	if _, _, err := ParseHotkey("InvalidKeyName"); err == nil {
		t.Fatalf("expected error for invalid key")
	}
}

func TestDecodePNGDataURL(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.RGBA{R: 255, G: 0, B: 0, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())

	raw, decoded, err := DecodePNGDataURL(dataURL)
	if err != nil {
		t.Fatalf("DecodePNGDataURL failed: %v", err)
	}
	if len(raw) == 0 || decoded.Bounds().Dx() != 4 || decoded.Bounds().Dy() != 4 {
		t.Fatalf("unexpected decoded image: %+v", decoded.Bounds())
	}
}
