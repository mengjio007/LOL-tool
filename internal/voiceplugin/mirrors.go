package voiceplugin

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultMirrorConfigURL points to GitCode config/mirrors.json so PyPI / CUDA / Python / HF mirrors
// can be hot-swapped remotely at any time without recompiling or releasing a new binary.
const DefaultMirrorConfigURL = "https://api.gitcode.com/api/v5/repos/mengjio007/lol-tool/contents/config/mirrors.json?ref=main"

type PyPIMirror struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Host string `json:"host,omitempty"`
}

type CUDAMirror struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type MirrorConfig struct {
	PyPIMirrors         []PyPIMirror `json:"pypi_mirrors"`
	CUDAMirrors         []CUDAMirror `json:"cuda_mirrors"`
	PythonEmbedURLs     []string     `json:"python_embed_urls"`
	GetPipURLs          []string     `json:"get_pip_urls"`
	ContentVecConfigURL string       `json:"contentvec_config_url"`
	ContentVecModelURL  string       `json:"contentvec_model_url"`
}

// DefaultMirrorConfig returns the built-in fallback mirrors used when offline or GitCode is unreachable.
func DefaultMirrorConfig() MirrorConfig {
	return MirrorConfig{
		PyPIMirrors: []PyPIMirror{
			{Name: "阿里云国内镜像", URL: "https://mirrors.aliyun.com/pypi/simple/", Host: "mirrors.aliyun.com"},
			{Name: "腾讯云国内镜像", URL: "https://mirrors.cloud.tencent.com/pypi/simple/", Host: "mirrors.cloud.tencent.com"},
			{Name: "华为云国内镜像", URL: "https://mirrors.huaweicloud.com/repository/pypi/simple/", Host: "mirrors.huaweicloud.com"},
			{Name: "PyPI 官方源", URL: "https://pypi.org/simple", Host: "pypi.org"},
		},
		CUDAMirrors: []CUDAMirror{
			{Name: "南京大学国内镜像", URL: "https://mirror.nju.edu.cn/pytorch/whl/cu121"},
			{Name: "上海交大国内镜像", URL: "https://mirror.sjtu.edu.cn/pytorch-wheels/cu121"},
			{Name: "PyTorch 官方源", URL: "https://download.pytorch.org/whl/cu121"},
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
		ContentVecConfigURL: "https://hf-mirror.com/lengyue233/content-vec-best/resolve/main/config.json",
		ContentVecModelURL:  "https://hf-mirror.com/lengyue233/content-vec-best/resolve/main/pytorch_model.bin",
	}
}

// LoadMirrorConfig fetches the live mirror config from GitCode (5s timeout) and merges it
// over DefaultMirrorConfig so any remote updates take effect immediately.
func LoadMirrorConfig() MirrorConfig {
	cfg := DefaultMirrorConfig()
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, DefaultMirrorConfigURL, nil)
	if err != nil {
		return cfg
	}
	req.Header.Set("User-Agent", "LOL-Helper/2.3")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return cfg
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return cfg
	}

	var raw []byte
	var wrapper struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&wrapper); err != nil {
		return cfg
	}
	if strings.EqualFold(wrapper.Encoding, "base64") && wrapper.Content != "" {
		clean := strings.ReplaceAll(strings.ReplaceAll(wrapper.Content, "\n", ""), "\r", "")
		decoded, decErr := base64.StdEncoding.DecodeString(clean)
		if decErr != nil {
			return cfg
		}
		raw = decoded
	} else {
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
	if len(remote.CUDAMirrors) > 0 {
		cfg.CUDAMirrors = remote.CUDAMirrors
	}
	if len(remote.PythonEmbedURLs) > 0 {
		cfg.PythonEmbedURLs = remote.PythonEmbedURLs
	}
	if len(remote.GetPipURLs) > 0 {
		cfg.GetPipURLs = remote.GetPipURLs
	}
	if strings.TrimSpace(remote.ContentVecConfigURL) != "" {
		cfg.ContentVecConfigURL = strings.TrimSpace(remote.ContentVecConfigURL)
	}
	if strings.TrimSpace(remote.ContentVecModelURL) != "" {
		cfg.ContentVecModelURL = strings.TrimSpace(remote.ContentVecModelURL)
	}
	return cfg
}
