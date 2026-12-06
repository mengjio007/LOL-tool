package vbcable

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	winmm                 = syscall.NewLazyDLL("winmm.dll")
	procWaveOutGetNumDevs = winmm.NewProc("waveOutGetNumDevs")
	procWaveOutGetDevCaps = winmm.NewProc("waveOutGetDevCapsW")
	procWaveOutOpen       = winmm.NewProc("waveOutOpen")
	procWaveOutClose      = winmm.NewProc("waveOutClose")
	procWaveOutPrepare    = winmm.NewProc("waveOutPrepareHeader")
	procWaveOutUnprepare  = winmm.NewProc("waveOutUnprepareHeader")
	procWaveOutWrite      = winmm.NewProc("waveOutWrite")
	procWaveOutReset      = winmm.NewProc("waveOutReset")
)

const (
	waveFormatPCM  = 1
	whdrDone       = 0x00000001
	waveMapper     = ^uintptr(0) // (UINT)-1
)

type waveOutCapsW struct {
	Mid           uint16
	Pid           uint16
	DriverVersion uint32
	Pname         [32]uint16
	Formats       uint32
	Channels      uint16
	Reserved1     uint16
	Support       uint32
}

type waveFormatEx struct {
	FormatTag      uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	BitsPerSample  uint16
	Size           uint16
}

type waveHdr struct {
	Data          uintptr
	BufferLength  uint32
	BytesRecorded uint32
	User          uintptr
	Flags         uint32
	Loops         uint32
	Next          uintptr
	Reserved      uintptr
}

// OutputDevice represents a Windows waveOut audio output device
type OutputDevice struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ListWaveOutDevices enumerates all active Windows waveOut devices via winmm.dll
func ListWaveOutDevices() []OutputDevice {
	n, _, _ := procWaveOutGetNumDevs.Call()
	count := int(n)
	out := make([]OutputDevice, 0, count)
	for i := 0; i < count; i++ {
		var caps waveOutCapsW
		r, _, _ := procWaveOutGetDevCaps.Call(uintptr(i), uintptr(unsafe.Pointer(&caps)), unsafe.Sizeof(caps))
		if r == 0 {
			name := syscall.UTF16ToString(caps.Pname[:])
			out = append(out, OutputDevice{ID: i, Name: name})
		}
	}
	return out
}

// FindVBCableDeviceID returns the Windows waveOut device ID for "CABLE Input", or -1 if not found
func FindVBCableDeviceID() (int, string) {
	for _, d := range ListWaveOutDevices() {
		low := strings.ToLower(d.Name)
		if strings.Contains(low, "cable input") || (strings.Contains(low, "vb-audio") && !strings.Contains(low, "16ch")) {
			return d.ID, d.Name
		}
	}
	return -1, ""
}

// WaveOutPlayer streams real-time 16-bit mono PCM directly to a Windows waveOut device (e.g. VB-Cable CABLE Input)
type WaveOutPlayer struct {
	mu         sync.Mutex
	handle     uintptr
	sampleRate uint32
	deviceID   int
	ring       []*queuedBuf
	ringIdx    int
}

type queuedBuf struct {
	hdr  waveHdr
	data []byte
	used bool
}

// NewWaveOutPlayer opens a Windows waveOut device directly by ID (bypasses WebView2 setSinkId!)
func NewWaveOutPlayer(deviceID int, sampleRate uint32) (*WaveOutPlayer, error) {
	if sampleRate == 0 {
		sampleRate = 48000
	}
	wf := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       1,
		SamplesPerSec:  sampleRate,
		BitsPerSample:  16,
		BlockAlign:     2,
		AvgBytesPerSec: sampleRate * 2,
		Size:           0,
	}
	var devArg uintptr
	if deviceID < 0 {
		devArg = waveMapper
	} else {
		devArg = uintptr(deviceID)
	}
	var h uintptr
	r, _, _ := procWaveOutOpen.Call(
		uintptr(unsafe.Pointer(&h)),
		devArg,
		uintptr(unsafe.Pointer(&wf)),
		0, 0, 0,
	)
	if r != 0 {
		return nil, fmt.Errorf("waveOutOpen failed (code %d)", r)
	}
	const ringSize = 32
	ring := make([]*queuedBuf, ringSize)
	for i := range ring {
		ring[i] = &queuedBuf{}
	}
	return &WaveOutPlayer{
		handle:     h,
		sampleRate: sampleRate,
		deviceID:   deviceID,
		ring:       ring,
	}, nil
}

// WritePCM queues a chunk of 16-bit little-endian mono PCM bytes directly to the Windows audio driver
func (p *WaveOutPlayer) WritePCM(pcm []byte) error {
	if len(pcm) == 0 {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle == 0 {
		return fmt.Errorf("waveOut closed")
	}

	slot := p.ring[p.ringIdx]
	p.ringIdx = (p.ringIdx + 1) % len(p.ring)

	if slot.used {
		// Unprepare previous completed header (if still playing, drop gently to avoid blocking audio)
		if slot.hdr.Flags&whdrDone == 0 {
			return nil
		}
		_, _, _ = procWaveOutUnprepare.Call(p.handle, uintptr(unsafe.Pointer(&slot.hdr)), unsafe.Sizeof(slot.hdr))
		slot.used = false
	}

	slot.data = make([]byte, len(pcm))
	copy(slot.data, pcm)
	slot.hdr = waveHdr{
		Data:         uintptr(unsafe.Pointer(&slot.data[0])),
		BufferLength: uint32(len(slot.data)),
	}
	r, _, _ := procWaveOutPrepare.Call(p.handle, uintptr(unsafe.Pointer(&slot.hdr)), unsafe.Sizeof(slot.hdr))
	if r != 0 {
		return fmt.Errorf("waveOutPrepareHeader failed (%d)", r)
	}
	r, _, _ = procWaveOutWrite.Call(p.handle, uintptr(unsafe.Pointer(&slot.hdr)), unsafe.Sizeof(slot.hdr))
	if r != 0 {
		_, _, _ = procWaveOutUnprepare.Call(p.handle, uintptr(unsafe.Pointer(&slot.hdr)), unsafe.Sizeof(slot.hdr))
		return fmt.Errorf("waveOutWrite failed (%d)", r)
	}
	slot.used = true
	return nil
}

// Close resets and closes the Windows waveOut device cleanly
func (p *WaveOutPlayer) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.handle == 0 {
		return
	}
	_, _, _ = procWaveOutReset.Call(p.handle)
	for _, slot := range p.ring {
		if slot.used {
			_, _, _ = procWaveOutUnprepare.Call(p.handle, uintptr(unsafe.Pointer(&slot.hdr)), unsafe.Sizeof(slot.hdr))
			slot.used = false
		}
	}
	_, _, _ = procWaveOutClose.Call(p.handle)
	p.handle = 0
}

// PlayTestTone plays a clean 1.2-second 440Hz test tone directly into VB-Cable CABLE Input
// so the user can immediately verify that League of Legends / KOOK / Discord receives CABLE Output.
func PlayTestTone() error {
	id, _ := FindVBCableDeviceID()
	if id < 0 {
		return fmt.Errorf("未检测到 VB-Cable 虚拟声卡设备")
	}
	p, err := NewWaveOutPlayer(id, 48000)
	if err != nil {
		return err
	}
	defer p.Close()

	chunk := make([]byte, 960*2)
	var phase float64
	for c := 0; c < 60; c++ { // 60 * 20ms = 1.2s modulated speech-band sweep (bypasses WebRTC noise suppression)
		for i := 0; i < 960; i++ {
			t := float64(c*960+i) / 48000.0
			freq := 520.0 + 260.0*math.Sin(2*math.Pi*4.0*t)
			phase += 2 * math.Pi * freq / 48000.0
			v := int16(math.Sin(phase) * 26000)
			binary.LittleEndian.PutUint16(chunk[i*2:], uint16(v))
		}
		if err := p.WritePCM(chunk); err != nil {
			return err
		}
		time.Sleep(18 * time.Millisecond)
	}
	time.Sleep(120 * time.Millisecond)
	return nil
}
