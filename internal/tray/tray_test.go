package tray

import (
	"syscall"
	"testing"
)

func TestCopyTipTruncatesCleanly(t *testing.T) {
	var buf [128]uint16
	copyTip(&buf, "LOL 智能助手 v2.3.2")
	got := syscall.UTF16ToString(buf[:])
	if got != "LOL 智能助手 v2.3.2" {
		t.Fatalf("got %q, want %q", got, "LOL 智能助手 v2.3.2")
	}

	// Ensure very long string is safely null-terminated within 128 UTF-16 code units.
	long := make([]byte, 300)
	for i := range long {
		long[i] = 'a'
	}
	copyTip(&buf, string(long))
	if buf[127] != 0 {
		t.Fatalf("expected final UTF-16 unit to be null terminator")
	}
}
