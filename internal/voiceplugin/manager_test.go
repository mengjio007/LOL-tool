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

func TestVoiceModelStoreLifecycle(t *testing.T) {
	tmp := t.TempDir()
	src := filepath.Join(tmp, "lanyangyang.pth")
	if err := os.WriteFile(src, []byte("mock-pth-weights"), 0644); err != nil {
		t.Fatalf("write mock pth failed: %v", err)
	}
	mgr := NewManager(nil)
	if err := mgr.ImportLocalModelFile(src); err != nil {
		t.Fatalf("ImportLocalModelFile failed: %v", err)
	}
	defer mgr.DeleteVoiceModel("lanyangyang.pth")

	models, err := mgr.ListVoiceModels("")
	if err != nil {
		t.Fatalf("ListVoiceModels failed: %v", err)
	}
	found := false
	for _, m := range models {
		if m.FileName == "lanyangyang.pth" && m.Installed && m.Name == "懒羊羊" {
			t.Logf("Lanyangyang catalog entry: downloadUrl=%q sizeMb=%.1f", m.DownloadURL, m.SizeMB)
			if m.DownloadURL == "" {
				t.Fatalf("expected non-empty downloadUrl for lanyangyang from GitCode catalog")
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("imported lanyangyang.pth model not matched in catalog: %+v", models)
	}
}
