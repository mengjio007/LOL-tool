package voiceplugin

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DefaultModelManifestURL points to the user's GitCode models/models.json (editable anytime without rebuilding!)
const DefaultModelManifestURL = "https://api.gitcode.com/api/v5/repos/mengjio007/lol-tool/contents/models/models.json?ref=main"

// VoiceModelInfo describes a pretrained RVC .pth voice model (either from cloud catalog or locally imported).
type VoiceModelInfo struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Emoji         string  `json:"emoji"`
	Category      string  `json:"category"` // female / male / anime / custom
	Description   string  `json:"description"`
	DefaultPitch  int     `json:"defaultPitch"` // recommended semitone shift (e.g. +12 male->female)
	FileName      string  `json:"fileName"`     // .pth file name in models/
	IndexFileName string  `json:"indexFileName"`
	DownloadURL   string  `json:"downloadUrl"`
	SizeMB        float64 `json:"sizeMb"`
	Installed     bool    `json:"installed"`
	IsCustom      bool    `json:"isCustom"`
}

// ModelDownloadProgress is emitted during .pth model downloads.
type ModelDownloadProgress struct {
	ModelID string `json:"modelId"`
	Percent int    `json:"percent"`
	Detail  string `json:"detail"`
}

// BuiltInModelCatalog provides default curated voice slots with verified hf-mirror direct .pth URLs
// (also dynamically overridden by GitCode models/models.json when reachable).
var BuiltInModelCatalog = []VoiceModelInfo{
	{
		ID:           "lanyangyang",
		Name:         "懒羊羊",
		Emoji:        "🐏",
		Category:     "anime",
		Description:  "经典软萌懒羊羊童声，开黑整活首选，推荐 +12 半音",
		DefaultPitch: 12,
		FileName:     "lanyangyang.pth",
		DownloadURL:  "https://hf-mirror.com/chaye741/RVC-Voice-Models/resolve/main/weights/%E5%8D%A1%E9%80%9A-%E6%87%92%E7%BE%8A%E7%BE%8A.pth",
		SizeMB:       54.9,
	},
	{
		ID:           "manbo",
		Name:         "卡通曼波",
		Emoji:        "🎵",
		Category:     "anime",
		Description:  "魔性可爱曼波卡通音色，开黑整活自带笑点",
		DefaultPitch: 12,
		FileName:     "manbo.pth",
		DownloadURL:  "https://hf-mirror.com/chaye741/RVC-Voice-Models/resolve/main/weights/%E5%8D%A1%E9%80%9A-%E6%9B%BC%E6%B3%A2.pth",
		SizeMB:       52.7,
	},
	{
		ID:           "sweet-girl",
		Name:         "清甜少女",
		Emoji:        "🌸",
		Category:     "female",
		Description:  "云儿青春自然甜美少女声线，男变女推荐 +12 半音",
		DefaultPitch: 12,
		FileName:     "sweet_girl.pth",
		DownloadURL:  "https://hf-mirror.com/chaye741/RVC-Voice-Models/resolve/main/weights/%E5%A5%B3%E5%A3%B0-%E4%BA%91%E5%84%BF%E9%9D%92%E6%98%A5.pth",
		SizeMB:       54.9,
	},
	{
		ID:           "gentle-lady",
		Name:         "温柔御姐",
		Emoji:        "👩",
		Category:     "female",
		Description:  "雅琳御姐成熟知性女声，男变女推荐 +10 半音",
		DefaultPitch: 10,
		FileName:     "gentle_lady.pth",
		DownloadURL:  "https://hf-mirror.com/chaye741/RVC-Voice-Models/resolve/main/weights/%E5%A5%B3%E5%A3%B0-%E9%9B%85%E7%90%B3%E5%BE%A1%E5%A7%90.pth",
		SizeMB:       54.9,
	},
	{
		ID:           "anime-cute",
		Name:         "元气学姐",
		Emoji:        "🎀",
		Category:     "female",
		Description:  "清亮自然校园学姐声线，男变女推荐 +12 半音",
		DefaultPitch: 12,
		FileName:     "xuejie.pth",
		DownloadURL:  "https://hf-mirror.com/chaye741/RVC-Voice-Models/resolve/main/weights/%E5%A5%B3%E5%A3%B0-%E5%AD%A6%E5%A7%90.pth",
		SizeMB:       52.7,
	},
	{
		ID:           "deep-uncle",
		Name:         "磁性烟嗓",
		Emoji:        "🧔",
		Category:     "male",
		Description:  "低沉浑厚烟嗓男声，推荐 -6 半音",
		DefaultPitch: -6,
		FileName:     "yansang.pth",
		DownloadURL:  "https://hf-mirror.com/chaye741/RVC-Voice-Models/resolve/main/weights/%E7%94%B7%E5%A3%B0-%E7%83%9F%E5%97%93.pth",
		SizeMB:       52.5,
	},
}

// ModelsDir returns %APPDATA%\lol-helper\plugins\ai-voice\models
func ModelsDir() (string, error) {
	dir, err := PluginDir()
	if err != nil {
		return "", err
	}
	mdir := filepath.Join(dir, "models")
	if err := os.MkdirAll(mdir, 0755); err != nil {
		return "", err
	}
	return mdir, nil
}

// ListVoiceModels merges built-in catalog, optional remote models.json manifest, and locally installed .pth files.
func (m *Manager) ListVoiceModels(manifestURL string) ([]VoiceModelInfo, error) {
	mdir, err := ModelsDir()
	if err != nil {
		return nil, err
	}

	// Scan local .pth files
	localFiles := make(map[string]int64)
	if entries, err := os.ReadDir(mdir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if strings.EqualFold(filepath.Ext(e.Name()), ".pth") {
				var sz int64
				if info, err := e.Info(); err == nil && info != nil {
					sz = info.Size()
				}
				localFiles[e.Name()] = sz
			}
		}
	}

	// Start with remote manifest (defaulting to GitCode models/models.json), falling back to built-in catalog
	catalog := make([]VoiceModelInfo, 0, len(BuiltInModelCatalog))
	u := strings.TrimSpace(manifestURL)
	if u == "" {
		u = DefaultModelManifestURL
	}
	if remote, err := fetchRemoteModelManifest(u); err == nil && len(remote) > 0 {
		catalog = append(catalog, remote...)
	}
	if len(catalog) == 0 {
		catalog = append(catalog, BuiltInModelCatalog...)
	}

	seenFile := make(map[string]bool)
	result := make([]VoiceModelInfo, 0, len(catalog)+len(localFiles))
	for _, item := range catalog {
		if sz, ok := localFiles[item.FileName]; ok {
			item.Installed = true
			if sz > 0 {
				item.SizeMB = float64(sz) / (1024.0 * 1024.0)
			}
		}
		seenFile[item.FileName] = true
		result = append(result, item)
	}

	// Append any user-imported custom .pth files not in catalog
	customNames := make([]string, 0)
	for fn := range localFiles {
		if !seenFile[fn] {
			customNames = append(customNames, fn)
		}
	}
	sort.Strings(customNames)
	for _, fn := range customNames {
		base := strings.TrimSuffix(fn, filepath.Ext(fn))
		result = append(result, VoiceModelInfo{
			ID:           "local-" + base,
			Name:         base,
			Emoji:        "🎙️",
			Category:     "custom",
			Description:  "本地导入的 RVC 模型 (.pth)",
			DefaultPitch: 0,
			FileName:     fn,
			SizeMB:       float64(localFiles[fn]) / (1024.0 * 1024.0),
			Installed:    true,
			IsCustom:     true,
		})
	}
	return result, nil
}

func fetchRemoteModelManifest(manifestURL string) ([]VoiceModelInfo, error) {
	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequest(http.MethodGet, manifestURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "GameHub-VoiceStore/2.2")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, err
	}
	// Support GitCode OpenAPI v5 contents response ({encoding:"base64", content:"..."})
	var gitcodeResp struct {
		Encoding string `json:"encoding"`
		Content  string `json:"content"`
	}
	if err := json.Unmarshal(body, &gitcodeResp); err == nil && gitcodeResp.Encoding == "base64" && gitcodeResp.Content != "" {
		clean := strings.ReplaceAll(strings.ReplaceAll(gitcodeResp.Content, "\n", ""), "\r", "")
		if decoded, err2 := base64.StdEncoding.DecodeString(clean); err2 == nil {
			body = decoded
		}
	}

	// Accept either a raw JSON array or {"models": [...]}
	var direct []VoiceModelInfo
	if err := json.Unmarshal(body, &direct); err == nil && len(direct) > 0 {
		return direct, nil
	}
	var wrapped struct {
		Models []VoiceModelInfo `json:"models"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, err
	}
	return wrapped.Models, nil
}

// DownloadVoiceModel downloads a remote .pth model into models/ with live progress callbacks.
func (m *Manager) DownloadVoiceModel(modelID, downloadURL, fileName string, onProgress func(ModelDownloadProgress)) error {
	u := strings.TrimSpace(downloadURL)
	if u == "" {
		return fmt.Errorf("该音色未配置云端下载地址，请配置云端清单 URL 或点击「导入本地 .pth」")
	}
	safeName := filepath.Base(strings.TrimSpace(fileName))
	if safeName == "" || !strings.EqualFold(filepath.Ext(safeName), ".pth") {
		safeName = modelID + ".pth"
	}
	mdir, err := ModelsDir()
	if err != nil {
		return err
	}

	if onProgress != nil {
		onProgress(ModelDownloadProgress{ModelID: modelID, Percent: 5, Detail: "正在连接云端模型源..."})
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "GameHub-VoiceStore/2.2")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("下载模型失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载模型返回 HTTP %d", resp.StatusCode)
	}

	tmpPath := filepath.Join(mdir, safeName+".part")
	out, err := os.Create(tmpPath)
	if err != nil {
		return err
	}

	total := resp.ContentLength
	buf := make([]byte, 64*1024)
	var written int64
	lastPct := 0
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := out.Write(buf[:n]); wErr != nil {
				out.Close()
				_ = os.Remove(tmpPath)
				return wErr
			}
			written += int64(n)
			if total > 0 && onProgress != nil {
				pct := int(written * 100 / total)
				if pct > 99 {
					pct = 99
				}
				if pct-lastPct >= 3 {
					lastPct = pct
					onProgress(ModelDownloadProgress{
						ModelID: modelID,
						Percent: pct,
						Detail:  fmt.Sprintf("已下载 %.1f / %.1f MB", float64(written)/(1024*1024), float64(total)/(1024*1024)),
					})
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			out.Close()
			_ = os.Remove(tmpPath)
			return readErr
		}
	}
	out.Close()

	dstPath := filepath.Join(mdir, safeName)
	if err := os.Rename(tmpPath, dstPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if onProgress != nil {
		onProgress(ModelDownloadProgress{ModelID: modelID, Percent: 100, Detail: "下载完成"})
	}
	return nil
}

// ImportLocalModelFile copies a user-selected .pth or .index file into models/.
func (m *Manager) ImportLocalModelFile(srcPath string) error {
	ext := strings.ToLower(filepath.Ext(srcPath))
	if ext != ".pth" && ext != ".index" {
		return fmt.Errorf("仅支持 .pth 模型文件或 .index 索引文件")
	}
	mdir, err := ModelsDir()
	if err != nil {
		return err
	}
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()
	dst := filepath.Join(mdir, filepath.Base(srcPath))
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, io.LimitReader(in, 512*1024*1024)) // cap 512MB
	return err
}

// DeleteVoiceModel deletes a .pth model file (and matching .index if present) from models/.
func (m *Manager) DeleteVoiceModel(fileName string) error {
	safe := filepath.Base(strings.TrimSpace(fileName))
	if safe == "" || safe == "." || safe == ".." {
		return fmt.Errorf("无效模型文件名")
	}
	mdir, err := ModelsDir()
	if err != nil {
		return err
	}
	return os.Remove(filepath.Join(mdir, safe))
}
