package livetranslate

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

const localLLMEndpoint = "http://127.0.0.1:18996"

var (
	noiseTagRe     = regexp.MustCompile(`<\|[^|>]*\|>`)
	fillerOnlyRe   = regexp.MustCompile(`^[\sぁあぃいぅうぇえぉおんっッァアィイゥウェエォオンはふひほへー〜~…・、。！？!?,.\-—_♪♡♥*＊"'()（）\[\]]+$`)
	meaningfulRe   = regexp.MustCompile(`[\p{Han}\p{Hiragana}\p{Katakana}\p{Hangul}A-Za-z0-9]`)
	quotedWrapRe   = regexp.MustCompile(`^["'「『“”]+|["'」』“”]+$`)
	noiseExactSet  = map[string]struct{}{
		"あ": {}, "ああ": {}, "あー": {}, "あっ": {}, "ん": {}, "んん": {}, "んっ": {}, "んー": {},
		"はあ": {}, "はぁ": {}, "はっ": {}, "ふう": {}, "ふぅ": {}, "えっ": {}, "うっ": {}, "いっ": {},
		"おっ": {}, "きゃあ": {}, "ひゃっ": {}, "嗯": {}, "啊": {}, "哦": {}, "呃": {}, "额": {}, "哈": {},
		"EMPTY": {}, "NONE": {}, "NULL": {}, "(无)": {}, "（无）": {}, "无": {},
	}
)

type historyPair struct {
	src string
	dst string
}

// Translator handles local llama.cpp (Sakura/Qwen), cloud OpenAI-compatible LLM,
// cloud Whisper/ASR, and cloud Audio-LLM translation with 3-sentence rolling context.
type Translator struct {
	mu      sync.Mutex
	history []historyPair
	client  *http.Client
}

func NewTranslator() *Translator {
	return &Translator{
		client: &http.Client{Timeout: 25 * time.Second},
	}
}

func (t *Translator) ResetContext() {
	t.mu.Lock()
	t.history = nil
	t.mu.Unlock()
}

func (t *Translator) getHistorySnapshot() []historyPair {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.history) == 0 {
		return nil
	}
	out := make([]historyPair, len(t.history))
	copy(out, t.history)
	return out
}

func (t *Translator) pushHistory(src, dst string) {
	if strings.TrimSpace(dst) == "" {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	// Keep a rolling sliding window of the last 4 pairs so pronouns and tone
	// never abruptly drop back to zero context mid-conversation.
	const maxHistoryPairs = 4
	if len(t.history) >= maxHistoryPairs {
		t.history = append([]historyPair(nil), t.history[len(t.history)-(maxHistoryPairs-1):]...)
	}
	t.history = append(t.history, historyPair{src: src, dst: dst})
}

// CleanAndFilterText removes ASR tags, quotes, and non-speech breath/filler bursts.
func CleanAndFilterText(text, filterLevel string) (string, bool) {
	s := strings.TrimSpace(noiseTagRe.ReplaceAllString(text, ""))
	s = strings.TrimSpace(quotedWrapRe.ReplaceAllString(s, ""))
	if s == "" {
		return "", true
	}
	if !meaningfulRe.MatchString(s) {
		return "", true
	}
	compact := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\n', '\r', '、', '。', '！', '？', '!', '?', ',', '.', '-', '—', '~', '～', '…', '・', '♪', '♡', '♥':
			return -1
		}
		return r
	}, s)
	if _, bad := noiseExactSet[compact]; bad {
		return "", true
	}
	if filterLevel == "strict" {
		if len([]rune(compact)) <= 1 {
			return "", true
		}
		if fillerOnlyRe.MatchString(s) {
			return "", true
		}
	}
	return s, false
}

func langName(code string) string {
	switch code {
	case "ja":
		return "日语"
	case "en":
		return "英语"
	case "ko":
		return "韩语"
	case "zh":
		return "简体中文"
	default:
		return "外语"
	}
}

func (t *Translator) TranslateText(text string, cfg Config) (string, error) {
	hist := t.getHistorySnapshot()
	var dst string
	var err error
	if cfg.Mode == "local" {
		dst, err = t.callLocalLlama(text, cfg, hist)
	} else {
		dst, err = t.callCloudChat(text, cfg, hist)
	}
	if err != nil {
		return "", err
	}
	cleaned, filtered := CleanAndFilterText(dst, "normal")
	if filtered {
		return "", nil
	}
	// Strip accidental model explanations/prefixes
	cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, "译文："))
	cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, "翻译："))
	cleaned = strings.TrimSpace(strings.TrimPrefix(cleaned, "中文："))
	if idx := strings.IndexAny(cleaned, "\r\n"); idx > 0 {
		cleaned = strings.TrimSpace(cleaned[:idx])
	}
	t.pushHistory(text, cleaned)
	return cleaned, nil
}

func buildLocalLlamaPayload(text string, cfg Config, hist []historyPair) map[string]any {
	isSakura := strings.Contains(strings.ToLower(cfg.LocalLLMModel), "sakura")
	var msgs []map[string]string
	if isSakura {
		// Match SakuraLLM v1.0 official fine-tuning system prompt and user prefix.
		sysPrompt := "你是一个轻小说翻译模型，可以流畅通顺地以日本轻小说的风格将日文翻译成简体中文，并联系上下文正确使用人称代词，不擅自添加原文中没有的代词。"
		msgs = append(msgs, map[string]string{"role": "system", "content": sysPrompt})
		for _, h := range hist {
			msgs = append(msgs, map[string]string{"role": "user", "content": "将下面的日文文本翻译成中文：" + h.src})
			msgs = append(msgs, map[string]string{"role": "assistant", "content": h.dst})
		}
		msgs = append(msgs, map[string]string{"role": "user", "content": "将下面的日文文本翻译成中文：" + text})
		return map[string]any{
			"messages":          msgs,
			"cache_prompt":      true,
			"temperature":       0.1,
			"top_p":             0.3,
			"max_tokens":        128,
			"frequency_penalty": 0.0,
			"stream":            false,
		}
	}

	target := langName(cfg.TargetLang)
	if cfg.TargetLang == "en" {
		target = "English"
	}
	sysPrompt := fmt.Sprintf("实时视频字幕，口语精简译成%s，只输出译文，忽略喘息杂音。", target)
	msgs = append(msgs, map[string]string{"role": "system", "content": sysPrompt})
	for _, h := range hist {
		msgs = append(msgs, map[string]string{"role": "user", "content": h.src})
		msgs = append(msgs, map[string]string{"role": "assistant", "content": h.dst})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": text})
	return map[string]any{
		"messages":          msgs,
		"cache_prompt":      true,
		"temperature":       0.15,
		"top_p":             0.7,
		"max_tokens":        128,
		"frequency_penalty": 0.05,
		"stream":            false,
	}
}

func (t *Translator) callLocalLlama(text string, cfg Config, hist []historyPair) (string, error) {
	payload := buildLocalLlamaPayload(text, cfg, hist)
	return t.postChatCompletions(localLLMEndpoint+"/v1/chat/completions", "", payload)
}

func (t *Translator) callCloudChat(text string, cfg Config, hist []historyPair) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.CloudAPIBase), "/")
	if base == "" {
		return "", fmt.Errorf("未配置云端 API 地址")
	}
	endpoint := base + "/chat/completions"
	if strings.HasSuffix(base, "/chat/completions") {
		endpoint = base
	}
	target := langName(cfg.TargetLang)
	if cfg.TargetLang == "en" {
		target = "English"
	}
	sysPrompt := fmt.Sprintf(
		"你是专业影视字幕组翻译助手。请结合上下文，把语音识别出的%s台词翻译成极其口语化、精简利落、符合人类说话习惯且逻辑通顺的%s单行字幕。规则：1) 彻底忽略喘息、呻吟、口吃重复、背景杂音和误识别；2) 如果原句没有实际语义，直接返回空字符串；3) 只输出最终字幕，绝不解释或加引号。",
		langName(cfg.SourceLang), target,
	)
	var msgs []map[string]string
	msgs = append(msgs, map[string]string{"role": "system", "content": sysPrompt})
	for _, h := range hist {
		msgs = append(msgs, map[string]string{"role": "user", "content": h.src})
		msgs = append(msgs, map[string]string{"role": "assistant", "content": h.dst})
	}
	msgs = append(msgs, map[string]string{"role": "user", "content": text})

	payload := map[string]any{
		"model":       strings.TrimSpace(cfg.CloudModel),
		"messages":    msgs,
		"temperature": 0.25,
		"max_tokens":  96,
		"stream":      false,
	}
	return t.postChatCompletions(endpoint, strings.TrimSpace(cfg.CloudAPIKey), payload)
}

// TranscribeCloudWhisper sends a WAV buffer to an OpenAI-compatible /audio/transcriptions endpoint.
func (t *Translator) TranscribeCloudWhisper(wavBytes []byte, cfg Config) (string, error) {
	endpoint := strings.TrimSpace(cfg.CloudASREndpoint)
	if endpoint == "" {
		return "", fmt.Errorf("未配置云端语音识别 (ASR) 接口地址")
	}
	key := strings.TrimSpace(cfg.CloudASRKey)
	if key == "" {
		key = strings.TrimSpace(cfg.CloudAPIKey)
	}

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, err := w.CreateFormFile("file", "speech.wav")
	if err != nil {
		return "", err
	}
	if _, err := fw.Write(wavBytes); err != nil {
		return "", err
	}
	model := strings.TrimSpace(cfg.CloudASRModel)
	if model == "" {
		model = "FunAudioLLM/SenseVoiceSmall"
	}
	_ = w.WriteField("model", model)
	if cfg.SourceLang != "" && cfg.SourceLang != "auto" {
		_ = w.WriteField("language", cfg.SourceLang)
	}
	_ = w.Close()

	req, err := http.NewRequest(http.MethodPost, endpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		msg := strings.TrimSpace(string(respBody))
		if len(msg) > 160 {
			msg = msg[:160]
		}
		return "", fmt.Errorf("云端 ASR 返回 HTTP %d: %s", resp.StatusCode, msg)
	}
	var parsed struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", err
	}
	return parsed.Text, nil
}

// TranslateAudioLLM sends a WAV clip directly to an OpenAI-compatible audio LLM (e.g. Qwen-Omni / Gemini).
func (t *Translator) TranslateAudioLLM(wavBytes []byte, cfg Config) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.CloudAPIBase), "/")
	if base == "" {
		return "", fmt.Errorf("未配置云端 API 地址")
	}
	endpoint := base + "/chat/completions"
	if strings.HasSuffix(base, "/chat/completions") {
		endpoint = base
	}
	target := langName(cfg.TargetLang)
	if cfg.TargetLang == "en" {
		target = "English"
	}
	hist := t.getHistorySnapshot()
	ctxHint := ""
	if len(hist) > 0 {
		var sb strings.Builder
		sb.WriteString("最近台词上下文（仅用于保持逻辑衔接）：\n")
		for _, h := range hist {
			sb.WriteString("- ")
			sb.WriteString(h.dst)
			sb.WriteByte('\n')
		}
		ctxHint = sb.String()
	}
	prompt := fmt.Sprintf(
		"%s请听这段音频，将其中的有效%s台词直接翻译成口语化、精简利落、逻辑通顺的%s单行字幕。规则：1) 彻底忽略喘息、叹气、背景音乐和环境杂音；2) 若没有清晰有意义的人声台词，直接返回空；3) 只输出译文，不要引号或解释。",
		ctxHint, langName(cfg.SourceLang), target,
	)

	b64 := base64.StdEncoding.EncodeToString(wavBytes)
	payload := map[string]any{
		"model": strings.TrimSpace(cfg.CloudModel),
		"messages": []map[string]any{
			{
				"role": "user",
				"content": []map[string]any{
					{"type": "text", "text": prompt},
					{
						"type": "input_audio",
						"input_audio": map[string]string{
							"data":   b64,
							"format": "wav",
						},
					},
				},
			},
		},
		"temperature": 0.2,
		"max_tokens":  96,
		"stream":      false,
	}
	dst, err := t.postChatCompletions(endpoint, strings.TrimSpace(cfg.CloudAPIKey), payload)
	if err != nil {
		return "", err
	}
	cleaned, filtered := CleanAndFilterText(dst, cfg.FilterLevel)
	if filtered {
		return "", nil
	}
	t.pushHistory("", cleaned)
	return cleaned, nil
}

func (t *Translator) postChatCompletions(endpoint, apiKey string, payload map[string]any) (string, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		msg := strings.TrimSpace(string(respBody))
		if len(msg) > 180 {
			msg = msg[:180]
		}
		return "", fmt.Errorf("翻译接口返回 HTTP %d: %s", resp.StatusCode, msg)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", nil
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}
