package articles

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	GitcodeOwner  = "mengjio007"
	GitcodeRepo   = "lol-tool"
	GitcodeBranch = "main"
	ArticlesDir   = "articles"
	CacheTTL      = 5 * time.Minute
)

// ArticleMeta describes an entry in articles/index.json on GitCode
type ArticleMeta struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Tag     string `json:"tag"`
	Date    string `json:"date"`
	Author  string `json:"author"`
	File    string `json:"file"`
}

// ArticleDetail holds both metadata and full Markdown content
type ArticleDetail struct {
	Meta    ArticleMeta `json:"meta"`
	Content string      `json:"content"`
}

type gitcodeContentResp struct {
	Encoding string `json:"encoding"`
	Content  string `json:"content"`
	Message  string `json:"message"`
}

var (
	cacheMu        sync.RWMutex
	cachedIndex    []ArticleMeta
	cachedIndexAt  time.Time
	cachedBodies   = make(map[string]cachedBody)
	httpClient     = &http.Client{Timeout: 12 * time.Second}
	apiBaseURL     = "https://api.gitcode.com/api/v5"
)

type cachedBody struct {
	content   string
	fetchedAt time.Time
}

func decodeGitcodeContent(raw []byte) ([]byte, error) {
	var resp gitcodeContentResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, fmt.Errorf("解析 GitCode 响应失败: %w", err)
	}
	if resp.Content == "" {
		if resp.Message != "" {
			return nil, fmt.Errorf("GitCode 返回错误: %s", resp.Message)
		}
		return nil, fmt.Errorf("文章内容为空")
	}
	if strings.EqualFold(resp.Encoding, "base64") || resp.Encoding == "" {
		cleaned := strings.NewReplacer("\n", "", "\r", "", " ", "").Replace(resp.Content)
		decoded, err := base64.StdEncoding.DecodeString(cleaned)
		if err != nil {
			return nil, fmt.Errorf("解码文章内容失败: %w", err)
		}
		return decoded, nil
	}
	return []byte(resp.Content), nil
}

func sanitizeArticleFile(file string) (string, error) {
	cleaned := path.Clean("/" + strings.TrimSpace(file))
	cleaned = strings.TrimPrefix(cleaned, "/")
	if cleaned == "" || cleaned == "." || strings.Contains(cleaned, "..") {
		return "", fmt.Errorf("无效的文章路径")
	}
	return cleaned, nil
}

func fetchRepoFile(repoRelPath string) ([]byte, error) {
	parts := strings.Split(repoRelPath, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	endpoint := fmt.Sprintf(
		"%s/repos/%s/%s/contents/%s?ref=%s",
		apiBaseURL,
		GitcodeOwner,
		GitcodeRepo,
		strings.Join(parts, "/"),
		url.QueryEscape(GitcodeBranch),
	)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "LOL-Helper/2.1.0")
	req.Header.Set("Accept", "application/json")

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接 GitCode 失败: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitCode 请求失败 (HTTP %d)", res.StatusCode)
	}
	return decodeGitcodeContent(body)
}

// ListArticles fetches articles/index.json from GitCode with a 5-minute cache
func ListArticles(forceRefresh bool) ([]ArticleMeta, error) {
	if !forceRefresh {
		cacheMu.RLock()
		if len(cachedIndex) > 0 && time.Since(cachedIndexAt) < CacheTTL {
			out := make([]ArticleMeta, len(cachedIndex))
			copy(out, cachedIndex)
			cacheMu.RUnlock()
			return out, nil
		}
		cacheMu.RUnlock()
	}

	raw, err := fetchRepoFile(ArticlesDir + "/index.json")
	if err != nil {
		return nil, err
	}
	var list []ArticleMeta
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("解析文章目录失败: %w", err)
	}

	cacheMu.Lock()
	cachedIndex = make([]ArticleMeta, len(list))
	copy(cachedIndex, list)
	cachedIndexAt = time.Now()
	if forceRefresh {
		cachedBodies = make(map[string]cachedBody)
	}
	cacheMu.Unlock()

	return list, nil
}

func resolveArticleMeta(list []ArticleMeta, idOrNum string) (*ArticleMeta, error) {
	q := strings.TrimSpace(idOrNum)
	if q == "" {
		return nil, fmt.Errorf("请指定文章编号或 ID")
	}
	if idx, err := strconv.Atoi(q); err == nil && idx >= 1 && idx <= len(list) {
		m := list[idx-1]
		return &m, nil
	}
	low := strings.ToLower(q)
	for _, m := range list {
		if strings.ToLower(m.ID) == low || strings.ToLower(m.File) == low || strings.ToLower(strings.TrimSuffix(m.File, ".md")) == low {
			matched := m
			return &matched, nil
		}
	}
	return nil, fmt.Errorf("未找到文章: %s", q)
}

// GetArticle fetches a specific Markdown article by 1-based index or ID
func GetArticle(idOrNum string, forceRefresh bool) (*ArticleDetail, error) {
	list, err := ListArticles(forceRefresh)
	if err != nil {
		return nil, err
	}
	meta, err := resolveArticleMeta(list, idOrNum)
	if err != nil {
		return nil, err
	}
	safeFile, err := sanitizeArticleFile(meta.File)
	if err != nil {
		return nil, err
	}

	if !forceRefresh {
		cacheMu.RLock()
		if cb, ok := cachedBodies[safeFile]; ok && time.Since(cb.fetchedAt) < CacheTTL {
			cacheMu.RUnlock()
			return &ArticleDetail{Meta: *meta, Content: cb.content}, nil
		}
		cacheMu.RUnlock()
	}

	raw, err := fetchRepoFile(ArticlesDir + "/" + safeFile)
	if err != nil {
		return nil, err
	}
	md := string(raw)

	cacheMu.Lock()
	cachedBodies[safeFile] = cachedBody{content: md, fetchedAt: time.Now()}
	cacheMu.Unlock()

	return &ArticleDetail{Meta: *meta, Content: md}, nil
}
