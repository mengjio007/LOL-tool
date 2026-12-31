package livetranslate

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultMirrorsURL = "https://api.gitcode.com/api/v5/repos/mengjio007/lol-tool/contents/config/mirrors.json?ref=main"

type PyPIMirror struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Host string `json:"host,omitempty"`
}

type LiveTranslateURLs struct {
	SenseVoiceModelURL  string `json:"sensevoice_model_url"`
	SenseVoiceTokensURL string `json:"sensevoice_tokens_url"`
	SileroVADURL        string `json:"silero_vad_url"`
	LlamaServerZipURL   string `json:"llama_server_zip_url"`
	SakuraGGUFURL       string `json:"sakura_gguf_url"`
	Sakura7BGGUFURL     string `json:"sakura_7b_gguf_url"`
	Qwen15BGGUFURL      string `json:"qwen15b_gguf_url"`
	WhisperTurboBaseURL string `json:"whisper_turbo_base_url"`
}

type MirrorConfig struct {
	PyPIMirrors     []PyPIMirror      `json:"pypi_mirrors"`
	PythonEmbedURLs []string          `json:"python_embed_urls"`
	GetPipURLs      []string          `json:"get_pip_urls"`
	LiveTranslate   LiveTranslateURLs `json:"live_translate"`
}

func DefaultMirrorConfig() MirrorConfig {
	return MirrorConfig{
		PyPIMirrors: []PyPIMirror{
			{Name: "阿里云国内镜像", URL: "https://mirrors.aliyun.com/pypi/simple/", Host: "mirrors.aliyun.com"},
			{Name: "腾讯云国内镜像", URL: "https://mirrors.cloud.tencent.com/pypi/simple/", Host: "mirrors.cloud.tencent.com"},
			{Name: "华为云国内镜像", URL: "https://mirrors.huaweicloud.com/repository/pypi/simple/", Host: "mirrors.huaweicloud.com"},
			{Name: "PyPI 官方源", URL: "https://pypi.org/simple", Host: "pypi.org"},
		},
		PythonEmbedURLs: []string{
			"https://mirrors.huaweicloud.com/python/3.11.9/python-3.11.9-embed-amd64.zip",
			"https://registry.npmmirror.com/-/binary/python/3.11.9/python-3.11.9-embed-amd64.zip",
			"https://www.python.org/ftp/python/3.11.9/python-3.11.9-embed-amd64.zip",
		},
		GetPipURLs: []string{
			"https://mirrors.aliyun.com/pypi/get-pip.py",
			"https://bootstrap.pypa.io/get-pip.py",
		},
		LiveTranslate: LiveTranslateURLs{
			SenseVoiceModelURL:  "https://hf-mirror.com/csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17/resolve/main/model.int8.onnx",
			SenseVoiceTokensURL: "https://hf-mirror.com/csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17/resolve/main/tokens.txt",
			SileroVADURL:        "https://gh-proxy.com/https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/silero_vad.onnx",
			LlamaServerZipURL:   "https://gh-proxy.com/https://github.com/ggml-org/llama.cpp/releases/download/b4900/llama-b4900-bin-win-avx2-x64.zip",
			SakuraGGUFURL:       "https://hf-mirror.com/shing3232/Sakura-1.5B-Qwen2.5-v1.0-GGUF-IMX/resolve/main/sakura-1.5b-qwen2.5-v1.0-Q5KS.gguf",
			Sakura7BGGUFURL:     "https://hf-mirror.com/SakuraLLM/Sakura-7B-Qwen2.5-v1.0-GGUF/resolve/main/sakura-7b-qwen2.5-v1.0-q6k.gguf",
			Qwen15BGGUFURL:      "https://hf-mirror.com/Qwen/Qwen2.5-1.5B-Instruct-GGUF/resolve/main/qwen2.5-1.5b-instruct-q4_k_m.gguf",
			WhisperTurboBaseURL: "https://hf-mirror.com/deepdml/faster-whisper-large-v3-turbo-ct2/resolve/main",
		},
	}
}

// LoadMirrors fetches the live config/mirrors.json from GitCode with a 5s timeout,
// falling back cleanly to verified built-in defaults.
func LoadMirrors() MirrorConfig {
	cfg := DefaultMirrorConfig()
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, defaultMirrorsURL, nil)
	if err != nil {
		return cfg
	}
	req.Header.Set("User-Agent", "LOL-Helper/2.4")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return cfg
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return cfg
	}

	var wrapper struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return cfg
	}
	if !strings.EqualFold(wrapper.Encoding, "base64") || wrapper.Content == "" {
		return cfg
	}
	clean := strings.ReplaceAll(strings.ReplaceAll(wrapper.Content, "\n", ""), "\r", "")
	raw, err := base64.StdEncoding.DecodeString(clean)
	if err != nil {
		return cfg
	}

	var remote MirrorConfig
	if err := json.Unmarshal(raw, &remote); err != nil {
		return cfg
	}
	if len(remote.PyPIMirrors) > 0 {
		for i := range remote.PyPIMirrors {
			if remote.PyPIMirrors[i].Host == "" {
				if u, perr := url.Parse(remote.PyPIMirrors[i].URL); perr == nil {
					remote.PyPIMirrors[i].Host = u.Hostname()
				}
			}
		}
		cfg.PyPIMirrors = remote.PyPIMirrors
	}
	if len(remote.PythonEmbedURLs) > 0 {
		cfg.PythonEmbedURLs = remote.PythonEmbedURLs
	}
	if len(remote.GetPipURLs) > 0 {
		cfg.GetPipURLs = remote.GetPipURLs
	}
	lt := remote.LiveTranslate
	if s := strings.TrimSpace(lt.SenseVoiceModelURL); s != "" {
		cfg.LiveTranslate.SenseVoiceModelURL = s
	}
	if s := strings.TrimSpace(lt.SenseVoiceTokensURL); s != "" {
		cfg.LiveTranslate.SenseVoiceTokensURL = s
	}
	if s := strings.TrimSpace(lt.SileroVADURL); s != "" {
		cfg.LiveTranslate.SileroVADURL = s
	}
	if s := strings.TrimSpace(lt.LlamaServerZipURL); s != "" {
		cfg.LiveTranslate.LlamaServerZipURL = s
	}
	if s := strings.TrimSpace(lt.SakuraGGUFURL); s != "" {
		cfg.LiveTranslate.SakuraGGUFURL = s
	}
	if s := strings.TrimSpace(lt.Sakura7BGGUFURL); s != "" {
		cfg.LiveTranslate.Sakura7BGGUFURL = s
	}
	if s := strings.TrimSpace(lt.Qwen15BGGUFURL); s != "" {
		cfg.LiveTranslate.Qwen15BGGUFURL = s
	}
	if s := strings.TrimSpace(lt.WhisperTurboBaseURL); s != "" {
		cfg.LiveTranslate.WhisperTurboBaseURL = strings.TrimRight(s, "/")
	}
	return cfg
}
