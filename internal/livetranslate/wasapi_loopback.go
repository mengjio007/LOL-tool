package livetranslate

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/go-ole/go-ole"
	"github.com/moutend/go-wca/pkg/wca"
)

const (
	waveFormatPCM        = 0x0001
	waveFormatIEEEFloat  = 0x0003
	waveFormatExtensible = 0xFFFE
	targetSampleRate     = 16000
)

// subFormatTail is bytes 2..15 of KSDATAFORMAT_SUBTYPE_{PCM,IEEE_FLOAT}:
// {0000000x-0000-0010-8000-00aa00389b71}
var subFormatTail = [14]byte{0x00, 0x00, 0x00, 0x00, 0x10, 0x00, 0x80, 0x00, 0x00, 0xaa, 0x00, 0x38, 0x9b, 0x71}

// detectWaveIsFloat parses a Windows packed WAVEFORMATEX / WAVEFORMATEXTENSIBLE buffer.
// Note: Go pads wca.WAVEFORMATEX to 20 bytes, whereas Windows packs it to 18 bytes, so
// SubFormat sits strictly at raw byte offset 24..40 (never read via Go struct embedding!).
func detectWaveIsFloat(raw []byte, formatTag uint16, bitsPerSample uint16, cbSize uint16) bool {
	if formatTag == waveFormatIEEEFloat {
		return true
	}
	if formatTag == waveFormatPCM {
		return false
	}
	if formatTag == waveFormatExtensible && cbSize >= 22 && len(raw) >= 40 {
		subTag := binary.LittleEndian.Uint16(raw[24:26])
		var tail [14]byte
		copy(tail[:], raw[26:40])
		if tail == subFormatTail {
			if subTag == waveFormatIEEEFloat {
				return true
			}
			if subTag == waveFormatPCM {
				return false
			}
		}
		// Fallback safeguard: Windows WASAPI shared-mode mix format for 32-bit is IEEE float
		if bitsPerSample == 32 {
			return true
		}
	}
	return formatTag == waveFormatExtensible && bitsPerSample == 32
}

// LoopbackCapture captures system playback audio via Windows WASAPI Loopback
// and emits 16 kHz mono Int16 PCM chunks with zero driver installation.
type LoopbackCapture struct {
	mu      sync.Mutex
	running bool
	stopCh  chan struct{}
	doneCh  chan struct{}
}

func NewLoopbackCapture() *LoopbackCapture {
	return &LoopbackCapture{}
}

// Start begins capturing default playback audio on a dedicated COM/OS thread.
func (c *LoopbackCapture) Start(onPCM func(samples []int16), onLevel func(int)) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return nil
	}
	stopCh := make(chan struct{})
	doneCh := make(chan struct{})
	c.stopCh = stopCh
	c.doneCh = doneCh
	c.running = true
	c.mu.Unlock()

	errCh := make(chan error, 1)
	go func() {
		defer close(doneCh)
		defer func() {
			c.mu.Lock()
			c.running = false
			c.mu.Unlock()
		}()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil {
			// S_FALSE (1) or RPC_E_CHANGED_MODE is tolerable only if already initialized
			if oleErr, ok := err.(*ole.OleError); !ok || (oleErr.Code() != 1 && oleErr.Code() != 0x80010106) {
				errCh <- fmt.Errorf("WASAPI CoInitializeEx 失败: %w", err)
				return
			}
		} else {
			defer ole.CoUninitialize()
		}

		var mmde *wca.IMMDeviceEnumerator
		if err := wca.CoCreateInstance(wca.CLSID_MMDeviceEnumerator, 0, wca.CLSCTX_ALL, wca.IID_IMMDeviceEnumerator, &mmde); err != nil {
			errCh <- fmt.Errorf("初始化音频枚举器失败: %w", err)
			return
		}
		defer mmde.Release()

		var mmd *wca.IMMDevice
		if err := mmde.GetDefaultAudioEndpoint(wca.ERender, wca.EConsole, &mmd); err != nil {
			errCh <- fmt.Errorf("未找到系统默认播放设备: %w", err)
			return
		}
		defer mmd.Release()

		var ac *wca.IAudioClient
		if err := mmd.Activate(wca.IID_IAudioClient, wca.CLSCTX_ALL, nil, &ac); err != nil {
			errCh <- fmt.Errorf("激活系统回环音频客户端失败: %w", err)
			return
		}
		defer ac.Release()

		var wfx *wca.WAVEFORMATEX
		if err := ac.GetMixFormat(&wfx); err != nil {
			errCh <- fmt.Errorf("读取系统音频格式失败: %w", err)
			return
		}
		defer ole.CoTaskMemFree(uintptr(unsafe.Pointer(wfx)))

		var rawHdr []byte
		if wfx.WFormatTag == waveFormatExtensible && wfx.CbSize >= 22 {
			rawHdr = unsafe.Slice((*byte)(unsafe.Pointer(wfx)), 40)
		}
		isFloat := detectWaveIsFloat(rawHdr, wfx.WFormatTag, wfx.WBitsPerSample, wfx.CbSize)
		channels := int(wfx.NChannels)
		inRate := int(wfx.NSamplesPerSec)
		bitsPerSample := int(wfx.WBitsPerSample)
		blockAlign := int(wfx.NBlockAlign)
		if channels <= 0 || inRate <= 0 || blockAlign <= 0 {
			errCh <- fmt.Errorf("不支持的系统音频格式: ch=%d rate=%d bits=%d", channels, inRate, bitsPerSample)
			return
		}

		// 100ms shared-mode loopback buffer
		var bufferDuration wca.REFERENCE_TIME = 100 * 10000
		if err := ac.Initialize(wca.AUDCLNT_SHAREMODE_SHARED, wca.AUDCLNT_STREAMFLAGS_LOOPBACK, bufferDuration, 0, wfx, nil); err != nil {
			errCh <- fmt.Errorf("初始化 WASAPI 回环抓音失败: %w", err)
			return
		}

		var acc *wca.IAudioCaptureClient
		if err := ac.GetService(wca.IID_IAudioCaptureClient, &acc); err != nil {
			errCh <- fmt.Errorf("获取音频采集服务失败: %w", err)
			return
		}
		defer acc.Release()

		if err := ac.Start(); err != nil {
			errCh <- fmt.Errorf("启动系统抓音失败: %w", err)
			return
		}
		defer ac.Stop()

		errCh <- nil

		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()

		ratio := float64(inRate) / float64(targetSampleRate)
		var resamplePos float64
		var monoBuf []float32
		var lastLevelAt time.Time
		lastLevel := -1
		silentFrames := make([]int16, targetSampleRate/50) // 20ms zero chunk keeps VAD ticking during silence

		for {
			select {
			case <-stopCh:
				if onLevel != nil {
					onLevel(0)
				}
				return
			case <-ticker.C:
				var pktLen uint32
				if err := acc.GetNextPacketSize(&pktLen); err != nil {
					continue
				}
				gotAny := false
				for pktLen > 0 {
					var data *byte
					var framesToRead uint32
					var flags uint32
					if err := acc.GetBuffer(&data, &framesToRead, &flags, nil, nil); err != nil {
						break
					}
					if framesToRead > 0 {
						gotAny = true
						monoBuf = monoBuf[:0]
						if (flags&wca.AUDCLNT_BUFFERFLAGS_SILENT) != 0 || data == nil {
							for i := uint32(0); i < framesToRead; i++ {
								monoBuf = append(monoBuf, 0)
							}
						} else {
							raw := unsafe.Slice(data, int(framesToRead)*blockAlign)
							for i := uint32(0); i < framesToRead; i++ {
								base := int(i) * blockAlign
								var sum float32
								for ch := 0; ch < channels; ch++ {
									off := base + ch*(bitsPerSample/8)
									if isFloat && bitsPerSample == 32 && off+4 <= len(raw) {
										sum += math.Float32frombits(binary.LittleEndian.Uint32(raw[off : off+4]))
									} else if !isFloat && bitsPerSample == 16 && off+2 <= len(raw) {
										sum += float32(int16(binary.LittleEndian.Uint16(raw[off:off+2]))) / 32768.0
									} else if !isFloat && bitsPerSample == 32 && off+4 <= len(raw) {
										sum += float32(int32(binary.LittleEndian.Uint32(raw[off:off+4]))) / 2147483648.0
									}
								}
								monoBuf = append(monoBuf, sum/float32(channels))
							}
						}

						// Linear downsample -> 16kHz Int16 PCM
						out := make([]int16, 0, int(float64(len(monoBuf))/ratio)+2)
						var sqSum float64
						for resamplePos < float64(len(monoBuf)) {
							idx := int(resamplePos)
							frac := float32(resamplePos - float64(idx))
							s0 := monoBuf[idx]
							s1 := s0
							if idx+1 < len(monoBuf) {
								s1 = monoBuf[idx+1]
							}
							v := s0 + (s1-s0)*frac
							if v > 1.0 {
								v = 1.0
							} else if v < -1.0 {
								v = -1.0
							}
							sqSum += float64(v * v)
							out = append(out, int16(v*32767.0))
							resamplePos += ratio
						}
						resamplePos -= float64(len(monoBuf))
						if resamplePos < 0 {
							resamplePos = 0
						}

						if len(out) > 0 {
							if onLevel != nil && time.Since(lastLevelAt) >= 120*time.Millisecond {
								rms := math.Sqrt(sqSum / float64(len(out)))
								lvl := int(math.Min(100, math.Round(rms*280.0)))
								if lvl != lastLevel {
									lastLevel = lvl
									onLevel(lvl)
								}
								lastLevelAt = time.Now()
							}
							if onPCM != nil {
								onPCM(out)
							}
						}
					}
					_ = acc.ReleaseBuffer(framesToRead)
					if err := acc.GetNextPacketSize(&pktLen); err != nil {
						break
					}
				}
				// WASAPI loopback yields no packets when nothing is playing; emit silence ticks so VAD flushes trailing speech
				if !gotAny {
					if onLevel != nil && lastLevel != 0 && time.Since(lastLevelAt) >= 200*time.Millisecond {
						lastLevel = 0
						onLevel(0)
						lastLevelAt = time.Now()
					}
					if onPCM != nil {
						onPCM(silentFrames)
					}
				}
			}
		}
	}()

	return <-errCh
}

func (c *LoopbackCapture) Stop() {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return
	}
	stopCh := c.stopCh
	doneCh := c.doneCh
	c.running = false
	c.mu.Unlock()

	close(stopCh)
	select {
	case <-doneCh:
	case <-time.After(1500 * time.Millisecond):
	}
}

// SpeechSegmenter is a lightweight pure-Go energy VAD for Mode 3 (zero-install cloud mode).
type SpeechSegmenter struct {
	mu           sync.Mutex
	filterLevel  string
	inSpeech     bool
	buf          []int16
	preRoll      []int16
	speechFrames int
	silenceCount int
}

func NewSpeechSegmenter(filterLevel string) *SpeechSegmenter {
	return &SpeechSegmenter{filterLevel: filterLevel}
}

func (s *SpeechSegmenter) SetFilterLevel(level string) {
	s.mu.Lock()
	s.filterLevel = level
	s.mu.Unlock()
}

// Push accepts 16kHz Int16 PCM samples and returns a complete speech segment if an utterance ended.
func (s *SpeechSegmenter) Push(samples []int16) []int16 {
	s.mu.Lock()
	defer s.mu.Unlock()

	var rmsThresh float64
	var minSpeechSamples int
	var hangoverSamples int
	maxSamples := targetSampleRate * 7 // 7s max per subtitle utterance

	switch s.filterLevel {
	case "loose":
		rmsThresh = 0.010
		minSpeechSamples = int(targetSampleRate * 0.28)
		hangoverSamples = int(targetSampleRate * 0.45)
	case "normal":
		rmsThresh = 0.016
		minSpeechSamples = int(targetSampleRate * 0.38)
		hangoverSamples = int(targetSampleRate * 0.48)
	default: // strict: rejects quiet breathing, sighs & short noise bursts
		rmsThresh = 0.024
		minSpeechSamples = int(targetSampleRate * 0.48)
		hangoverSamples = int(targetSampleRate * 0.50)
	}

	var sq float64
	for _, v := range samples {
		f := float64(v) / 32768.0
		sq += f * f
	}
	rms := 0.0
	if len(samples) > 0 {
		rms = math.Sqrt(sq / float64(len(samples)))
	}

	if rms >= rmsThresh {
		if !s.inSpeech {
			s.inSpeech = true
			s.buf = append(s.buf[:0], s.preRoll...)
			s.speechFrames = 0
			s.silenceCount = 0
		}
		s.buf = append(s.buf, samples...)
		s.speechFrames += len(samples)
		s.silenceCount = 0
		if len(s.buf) >= maxSamples {
			out := make([]int16, len(s.buf))
			copy(out, s.buf)
			s.buf = s.buf[:0]
			s.inSpeech = false
			s.speechFrames = 0
			s.silenceCount = 0
			return out
		}
		return nil
	}

	// Keep 200ms pre-roll so the first syllable isn't clipped
	maxPre := targetSampleRate / 5
	s.preRoll = append(s.preRoll, samples...)
	if len(s.preRoll) > maxPre {
		s.preRoll = append([]int16(nil), s.preRoll[len(s.preRoll)-maxPre:]...)
	}

	if s.inSpeech {
		s.buf = append(s.buf, samples...)
		s.silenceCount += len(samples)
		if s.silenceCount >= hangoverSamples {
			var out []int16
			if s.speechFrames >= minSpeechSamples {
				out = make([]int16, len(s.buf))
				copy(out, s.buf)
			}
			s.buf = s.buf[:0]
			s.inSpeech = false
			s.speechFrames = 0
			s.silenceCount = 0
			return out
		}
	}
	return nil
}

// EncodePCM16ToWAV encodes 16kHz mono Int16 PCM into a standard RIFF WAV byte slice.
func EncodePCM16ToWAV(samples []int16, sampleRate int) []byte {
	dataLen := len(samples) * 2
	var buf bytes.Buffer
	buf.Grow(44 + dataLen)
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+dataLen))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // Mono
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(dataLen))
	for _, s := range samples {
		_ = binary.Write(&buf, binary.LittleEndian, s)
	}
	return buf.Bytes()
}
