package livetranslate

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"time"
)

func TestDetectWaveIsFloatPacked(t *testing.T) {
	makeExt := func(subTag uint16) []byte {
		b := make([]byte, 40)
		binary.LittleEndian.PutUint16(b[0:2], waveFormatExtensible)
		binary.LittleEndian.PutUint16(b[14:16], 32)
		binary.LittleEndian.PutUint16(b[16:18], 22)
		binary.LittleEndian.PutUint16(b[24:26], subTag)
		copy(b[26:40], subFormatTail[:])
		return b
	}
	if !detectWaveIsFloat(makeExt(waveFormatIEEEFloat), waveFormatExtensible, 32, 22) {
		t.Fatalf("expected IEEE float SubFormat at offset 24 to return true")
	}
	if detectWaveIsFloat(makeExt(waveFormatPCM), waveFormatExtensible, 32, 22) {
		t.Fatalf("expected PCM SubFormat at offset 24 to return false")
	}
	if !detectWaveIsFloat(nil, waveFormatIEEEFloat, 32, 0) {
		t.Fatalf("expected plain WAVE_FORMAT_IEEE_FLOAT to return true")
	}
	if detectWaveIsFloat(nil, waveFormatPCM, 16, 0) {
		t.Fatalf("expected plain WAVE_FORMAT_PCM to return false")
	}
}

func TestCleanAndFilterText(t *testing.T) {
	cases := []struct {
		in     string
		level  string
		wantOK bool
		want   string
	}{
		{"<|ja|><|NEUTRAL|><|Speech|>大丈夫だよ", "strict", true, "大丈夫だよ"},
		{"<|BGM|>あぁ…あっ", "strict", false, ""},
		{"はぁはぁ", "strict", false, ""},
		{"んっ", "strict", false, ""},
		{"もうちょっと待ってね", "strict", true, "もうちょっと待ってね"},
		{"「こんにちは」", "strict", true, "こんにちは"},
		{"", "loose", false, ""},
		{"……♪", "loose", false, ""},
	}
	for _, tc := range cases {
		got, filtered := CleanAndFilterText(tc.in, tc.level)
		if (!filtered) != tc.wantOK || (tc.wantOK && got != tc.want) {
			t.Errorf("CleanAndFilterText(%q, %q) = (%q, filtered=%v), want (%q, ok=%v)", tc.in, tc.level, got, filtered, tc.want, tc.wantOK)
		}
	}
}

func TestSpeechSegmenterAndWAV(t *testing.T) {
	seg := NewSpeechSegmenter("strict")
	// Feed quiet breath noise -> should NOT trigger
	quiet := make([]int16, 1600)
	for i := range quiet {
		quiet[i] = int16(150 * math.Sin(float64(i)*0.1))
	}
	for i := 0; i < 10; i++ {
		if out := seg.Push(quiet); out != nil {
			t.Fatalf("unexpected utterance on quiet noise")
		}
	}
	// Feed 0.6s loud speech-like wave
	loud := make([]int16, 1600)
	for i := range loud {
		loud[i] = int16(6000 * math.Sin(float64(i)*0.15))
	}
	for i := 0; i < 6; i++ {
		_ = seg.Push(loud)
	}
	// Feed 0.6s silence to flush utterance
	silent := make([]int16, 1600)
	var captured []int16
	for i := 0; i < 6; i++ {
		if out := seg.Push(silent); len(out) > 0 {
			captured = out
		}
	}
	if len(captured) == 0 {
		t.Fatalf("expected captured speech utterance after loud+silence")
	}
	wav := EncodePCM16ToWAV(captured, 16000)
	if !bytes.HasPrefix(wav, []byte("RIFF")) || len(wav) <= 44 {
		t.Fatalf("invalid WAV header/size: %d", len(wav))
	}
}

func TestWASAPILoopbackSmoke(t *testing.T) {
	cap := NewLoopbackCapture()
	gotPCM := false
	maxLvl := 0
	err := cap.Start(func(samples []int16) {
		if len(samples) > 0 {
			gotPCM = true
		}
	}, func(lvl int) {
		if lvl > maxLvl {
			maxLvl = lvl
		}
	})
	if err != nil {
		t.Skipf("WASAPI loopback unavailable in this session: %v", err)
	}
	time.Sleep(250 * time.Millisecond)
	cap.Stop()
	if !gotPCM {
		t.Errorf("expected at least one PCM or silence tick during 250ms loopback capture")
	}
	t.Logf("WASAPI loopback smoke maxLvl=%d%%", maxLvl)
}

func TestTranslatorSlidingHistoryAndSakuraPayload(t *testing.T) {
	tr := NewTranslator()
	for i := 1; i <= 6; i++ {
		tr.pushHistory("src"+string(rune('0'+i)), "dst"+string(rune('0'+i)))
	}
	hist := tr.getHistorySnapshot()
	if len(hist) != 4 {
		t.Fatalf("expected sliding window length 4, got %d", len(hist))
	}
	if hist[0].src != "src3" || hist[3].src != "src6" {
		t.Fatalf("unexpected sliding window contents: %+v", hist)
	}

	payload := buildLocalLlamaPayload("ありがとう", Config{LocalLLMModel: "sakura7b", TargetLang: "zh"}, hist)
	if payload["temperature"] != 0.1 {
		t.Errorf("expected Sakura temperature 0.1, got %v", payload["temperature"])
	}
	if payload["top_p"] != 0.3 {
		t.Errorf("expected Sakura top_p 0.3, got %v", payload["top_p"])
	}
	if payload["frequency_penalty"] != 0.0 {
		t.Errorf("expected Sakura frequency_penalty 0.0, got %v", payload["frequency_penalty"])
	}
	if payload["max_tokens"] != 128 {
		t.Errorf("expected Sakura max_tokens 128, got %v", payload["max_tokens"])
	}
	msgs, ok := payload["messages"].([]map[string]string)
	if !ok || len(msgs) != 1+4*2+1 {
		t.Fatalf("unexpected messages count: %d", len(msgs))
	}
	const wantSys = "你是一个轻小说翻译模型，可以流畅通顺地以日本轻小说的风格将日文翻译成简体中文，并联系上下文正确使用人称代词，不擅自添加原文中没有的代词。"
	if msgs[0]["content"] != wantSys {
		t.Errorf("unexpected Sakura system prompt: %q", msgs[0]["content"])
	}
}
