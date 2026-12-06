package vbcable

import (
	"math"
	"testing"
)

func TestListWaveOutDevices(t *testing.T) {
	devs := ListWaveOutDevices()
	t.Logf("Found %d waveOut devices:", len(devs))
	for _, d := range devs {
		t.Logf("  [%d] %s", d.ID, d.Name)
	}
	id, name := FindVBCableDeviceID()
	t.Logf("VB-Cable match: id=%d name=%q", id, name)
	if id >= 0 {
		p, err := NewWaveOutPlayer(id, 48000)
		if err != nil {
			t.Fatalf("failed to open VB-Cable waveOut: %v", err)
		}
		defer p.Close()
		// Write a tiny 20ms silent/soft test frame to verify waveOutWrite succeeds
		buf := make([]byte, 960*2)
		for i := 0; i < 960; i++ {
			v := int16(math.Sin(2*math.Pi*440*float64(i)/48000) * 1000)
			buf[i*2] = byte(v)
			buf[i*2+1] = byte(v >> 8)
		}
		if err := p.WritePCM(buf); err != nil {
			t.Fatalf("WritePCM to VB-Cable failed: %v", err)
		}
	}
}
