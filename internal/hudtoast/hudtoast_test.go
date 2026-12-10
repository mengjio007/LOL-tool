package hudtoast

import (
	"testing"
	"time"
)

func TestShowOverLOL(t *testing.T) {
	rc, found := FindLOLAnchorRect()
	t.Logf("FindLOLAnchorRect: found=%v rect=%+v", found, rc)
	// Smoke-test creating, rendering with GDI+, fading in/out, and destroying the native Win32 pill window
	ShowOverLOL("秒抢成功", "已为你换到【卡莎】", KindSuccess, 350*time.Millisecond)
	time.Sleep(950 * time.Millisecond)
}
