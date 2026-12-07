package voiceplugin

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectGPUAndStatus(t *testing.T) {
	gpu, hasNV, rec := DetectGPU()
	t.Logf("GPU=%q hasNvidia=%v recommended=%s", gpu, hasNV, rec)
	mgr := NewManager(nil)
	st := mgr.GetStatus()
	t.Logf("PluginStatus: installed=%v running=%v pythonFound=%v dir=%s", st.Installed, st.Running, st.PythonFound, st.PluginDir)
	if st.PluginDir == "" {
		t.Fatalf("expected non-empty plugin dir")
	}
}

func TestRefVoiceLifecycle(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "sweet_girl_sample.wav")
	if err := os.WriteFile(src, []byte("RIFF0000WAVEfmt "), 0644); err != nil {
		t.Fatalf("write temp sample failed: %v", err)
	}
	mgr := NewManager(nil)
	if err := mgr.ImportRefVoiceFile(src); err != nil {
		t.Fatalf("ImportRefVoiceFile failed: %v", err)
	}
	defer mgr.DeleteRefVoice("sweet_girl_sample.wav")

	list, err := mgr.ListRefVoices()
	if err != nil {
		t.Fatalf("ListRefVoices failed: %v", err)
	}
	found := false
	for _, v := range list {
		if v.FileName == "sweet_girl_sample.wav" {
			found = true
		}
	}
	if !found {
		t.Fatalf("imported reference voice not found in list: %+v", list)
	}
}
