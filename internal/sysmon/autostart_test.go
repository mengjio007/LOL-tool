package sysmon

import "testing"

func TestBuildAutoStartCmd(t *testing.T) {
	got := buildAutoStartCmd(`C:\Program Files\LOL-Helper\lol-helper-v2.3.2.exe`)
	want := `"C:\Program Files\LOL-Helper\lol-helper-v2.3.2.exe" --minimized`
	if got != want {
		t.Fatalf("buildAutoStartCmd() = %q, want %q", got, want)
	}
}
