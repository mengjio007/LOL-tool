package novel

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

const defaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"

var (
	reTitleNoise  = regexp.MustCompile(`(?i)[《》【】\[\]]|\s*[（(]?(全本|完结|精校版|校对版|无错版|TXT|最新章节)[）)]?\s*$`)
	reAuthorNoise = regexp.MustCompile(`^(作者[：:\s]*|著[：:\s]*)|([：:\s]*著)$`)
	reChapterHead = regexp.MustCompile(`(?m)^\s*(第[零一二三四五六七八九十百千万两0-9]+[章回节卷集部篇][^\r\n]{0,40}|Chapter\s+\d+[^\r\n]{0,50}|序章[^\r\n]{0,30}|楔子[^\r\n]{0,30}|番外[^\r\n]{0,30})\s*$`)
	reMultiBlank  = regexp.MustCompile(`\n{2,}`)
)

// NormalizeTitle strips decorative brackets and common trailing noise for cross-source deduplication.
func NormalizeTitle(s string) string {
	s = strings.TrimSpace(s)
	s = reTitleNoise.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, " ", "")
	return strings.ToLower(strings.TrimSpace(s))
}

// NormalizeAuthor strips common author prefixes/suffixes for deduplication.
func NormalizeAuthor(s string) string {
	s = strings.TrimSpace(s)
	s = reAuthorNoise.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, " ", "")
	return strings.ToLower(strings.TrimSpace(s))
}

// ImportSourcesFromURL fetches Legado JSON book sources from a raw URL or GitCode/GitHub contents API.
func (m *Manager) ImportSourcesFromURL(rawURL string) (int, error) {
	u := strings.TrimSpace(rawURL)
	if u == "" {
		u = DefaultGitCodeSourcesURL
	}
	client := &http.Client{Timeout: 45 * time.Second}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("拉取书源失败（网络超时或无法连接）: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("书源地址返回 HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 50*1024*1024))
	if err != nil {
		return 0, fmt.Errorf("读取书源内容中断: %w", err)
	}
	if resp.ContentLength > 0 && int64(len(body)) < resp.ContentLength {
		return 0, fmt.Errorf("书源下载不完整（仅收到 %d / %d 字节），建议浏览器下载后点「导入 JSON 文件」", len(body), resp.ContentLength)
	}
	body = bytes.TrimPrefix(body, []byte{0xEF, 0xBB, 0xBF})
	content := strings.TrimSpace(string(body))
	if content == "" {
		return 0, fmt.Errorf("书源地址返回了空内容（可能已被拦截或失效）")
	}
	if strings.HasPrefix(content, "<") {
		return 0, fmt.Errorf("该链接返回的是网页 HTML 而非 JSON 书源（可能被防爬/Cloudflare 拦截），请浏览器下载为 .json 后使用「导入 JSON 文件」")
	}

	// Support GitCode / GitHub OpenAPI contents wrapper ({ "content": "<base64>", "encoding": "base64" })
	if strings.HasPrefix(content, "{") && strings.Contains(content, `"encoding"`) {
		var wrapper struct {
			Content  string `json:"content"`
			Encoding string `json:"encoding"`
		}
		if err := json.Unmarshal(body, &wrapper); err == nil && strings.EqualFold(wrapper.Encoding, "base64") && wrapper.Content != "" {
			cleanB64 := strings.ReplaceAll(strings.ReplaceAll(wrapper.Content, "\n", ""), "\r", "")
			if decoded, decErr := base64.StdEncoding.DecodeString(cleanB64); decErr == nil {
				content = string(bytes.TrimPrefix(decoded, []byte{0xEF, 0xBB, 0xBF}))
			}
		}
	}

	return m.ImportSourcesJSON(content)
}

// TestSources concurrently checks reachability and latency of sources (48 workers, 2.5s timeout for mega bundles).
func (m *Manager) TestSources() []SourceTestResult {
	sources := m.ListSources()
	results := make([]SourceTestResult, len(sources))
	sem := make(chan struct{}, 48)
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 2500 * time.Millisecond}

	for i, src := range sources {
		wg.Add(1)
		go func(idx int, s BookSource) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			t0 := time.Now()
			if s.BookSourceURL == "builtin://wikisource-zh" {
				_, err := m.searchWikisource("三国演义")
				dt := time.Since(t0).Milliseconds()
				if err != nil {
					results[idx] = SourceTestResult{SourceID: s.ID, SourceName: s.BookSourceName, OK: false, LatencyMs: dt, Detail: err.Error()}
				} else {
					results[idx] = SourceTestResult{SourceID: s.ID, SourceName: s.BookSourceName, OK: true, LatencyMs: dt, Detail: "公版书源正常"}
				}
				return
			}

			// Skip pure @js: / <js> script sources that require a JS runtime
			if strings.Contains(s.SearchURL, "@js:") || strings.Contains(s.SearchURL, "<js>") {
				results[idx] = SourceTestResult{SourceID: s.ID, SourceName: s.BookSourceName, OK: false, LatencyMs: 0, Detail: "需 JS 脚本引擎"}
				return
			}

			req, err := http.NewRequest(http.MethodHead, s.BookSourceURL, nil)
			if err != nil {
				results[idx] = SourceTestResult{SourceID: s.ID, SourceName: s.BookSourceName, OK: false, LatencyMs: 0, Detail: "URL 无效"}
				return
			}
			req.Header.Set("User-Agent", defaultUserAgent)
			resp, err := client.Do(req)
			if err != nil || resp.StatusCode == http.StatusMethodNotAllowed {
				if resp != nil {
					resp.Body.Close()
				}
				req2, _ := http.NewRequest(http.MethodGet, s.BookSourceURL, nil)
				req2.Header.Set("User-Agent", defaultUserAgent)
				resp, err = client.Do(req2)
			}
			dt := time.Since(t0).Milliseconds()
			if err != nil {
				results[idx] = SourceTestResult{SourceID: s.ID, SourceName: s.BookSourceName, OK: false, LatencyMs: dt, Detail: "连接超时/失败"}
				return
			}
			resp.Body.Close()
			ok := resp.StatusCode >= 200 && resp.StatusCode < 400
			detail := fmt.Sprintf("HTTP %d", resp.StatusCode)
			if ok {
				detail = fmt.Sprintf("可用 (%dms)", dt)
			}
			results[idx] = SourceTestResult{SourceID: s.ID, SourceName: s.BookSourceName, OK: ok, LatencyMs: dt, Detail: detail}
		}(i, src)
	}
	wg.Wait()

	// Persist test results back into source list (auto-disable unreachable sources so future searches stay fast)
	m.mu.Lock()
	resMap := make(map[string]SourceTestResult)
	for _, r := range results {
		resMap[r.SourceID] = r
	}
	for i := range m.state.Sources {
		if r, ok := resMap[m.state.Sources[i].ID]; ok {
			m.state.Sources[i].LastLatencyMs = r.LatencyMs
			if r.OK {
				m.state.Sources[i].LastStatus = "ok"
			} else {
				m.state.Sources[i].LastStatus = "error"
				if !m.state.Sources[i].IsBuiltIn {
					m.state.Sources[i].Enabled = false
				}
			}
		}
	}
	_ = m.saveLocked()
	m.mu.Unlock()

	return results
}

type rawSearchHit struct {
	sourceID    string
	sourceName  string
	name        string
	author      string
	kind        string
	wordCount   string
	lastChapter string
	intro       string
	coverURL    string
	bookURL     string
	latencyMs   int64
}

// SearchAggregated concurrently queries up to 40 fastest enabled book sources (with a 7s overall deadline)
// and merges duplicate books into one entry with switchable sources.
func (m *Manager) SearchAggregated(keyword string) ([]AggregatedBook, error) {
	kw := strings.TrimSpace(keyword)
	if kw == "" {
		return []AggregatedBook{}, nil
	}

	sources := m.ListSources()
	enabled := make([]BookSource, 0, len(sources))
	for _, s := range sources {
		if !s.Enabled {
			continue
		}
		// Skip JS-only script sources during HTML search
		if strings.Contains(s.SearchURL, "@js:") || strings.Contains(s.SearchURL, "<js>") {
			continue
		}
		enabled = append(enabled, s)
	}
	if len(enabled) == 0 {
		return []AggregatedBook{}, nil
	}

	// Prioritize verified-ok & lowest-latency sources first so mega bundles (2000+ sources) return in ~3-5s!
	sort.SliceStable(enabled, func(i, j int) bool {
		score := func(s BookSource) int {
			if s.LastStatus == "ok" && !s.IsBuiltIn {
				return 0
			}
			if s.IsBuiltIn {
				return 1
			}
			if s.LastStatus == "untested" || s.LastStatus == "" {
				return 2
			}
			return 3
		}
		si, sj := score(enabled[i]), score(enabled[j])
		if si != sj {
			return si < sj
		}
		return enabled[i].LastLatencyMs < enabled[j].LastLatencyMs
	})
	const maxSourcesPerSearch = 40
	if len(enabled) > maxSourcesPerSearch {
		enabled = enabled[:maxSourcesPerSearch]
	}

	var hitsMu sync.Mutex
	var allHits []rawSearchHit
	sem := make(chan struct{}, 24)
	doneCh := make(chan struct{})

	go func() {
		var wg sync.WaitGroup
		for _, src := range enabled {
			wg.Add(1)
			go func(s BookSource) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				t0 := time.Now()
				var hits []rawSearchHit
				var err error
				if s.BookSourceURL == "builtin://wikisource-zh" {
					hits, err = m.searchWikisource(kw)
				} else {
					hits, err = m.searchLegadoSource(s, kw)
				}
				dt := time.Since(t0).Milliseconds()
				if err != nil || len(hits) == 0 {
					return
				}
				for i := range hits {
					hits[i].sourceID = s.ID
					hits[i].sourceName = s.BookSourceName
					hits[i].latencyMs = dt
				}
				hitsMu.Lock()
				allHits = append(allHits, hits...)
				hitsMu.Unlock()
			}(src)
		}
		wg.Wait()
		close(doneCh)
	}()

	// Hard 7s search deadline so slow/dead sites can NEVER hang the UI
	select {
	case <-doneCh:
	case <-time.After(7 * time.Second):
	}

	hitsMu.Lock()
	snapshot := make([]rawSearchHit, len(allHits))
	copy(snapshot, allHits)
	hitsMu.Unlock()

	return AggregateAndDeduplicate(snapshot, kw), nil
}

// AggregateAndDeduplicate merges search hits from multiple sources by normalized (title + author).
func AggregateAndDeduplicate(hits []rawSearchHit, keyword string) []AggregatedBook {
	byKey := make(map[string]*AggregatedBook)
	byTitleOnly := make(map[string]string)

	for _, h := range hits {
		normTitle := NormalizeTitle(h.name)
		if normTitle == "" || strings.TrimSpace(h.bookURL) == "" {
			continue
		}
		normAuthor := NormalizeAuthor(h.author)
		key := normTitle + "|" + normAuthor
		if normAuthor == "" {
			if existingKey, ok := byTitleOnly[normTitle]; ok {
				key = existingKey
			}
		} else if _, ok := byKey[key]; !ok {
			byTitleOnly[normTitle] = key
		}

		agg, exists := byKey[key]
		if !exists {
			agg = &AggregatedBook{
				Key:         key,
				Name:        strings.TrimSpace(h.name),
				Author:      strings.TrimSpace(h.author),
				Kind:        strings.TrimSpace(h.kind),
				WordCount:   strings.TrimSpace(h.wordCount),
				LastChapter: strings.TrimSpace(h.lastChapter),
				Intro:       strings.TrimSpace(h.intro),
				CoverURL:    strings.TrimSpace(h.coverURL),
			}
			byKey[key] = agg
		} else {
			// Pick richer metadata across sources
			if agg.CoverURL == "" && h.coverURL != "" {
				agg.CoverURL = strings.TrimSpace(h.coverURL)
			}
			if len(h.intro) > len(agg.Intro) {
				agg.Intro = strings.TrimSpace(h.intro)
			}
			if agg.Author == "" && h.author != "" {
				agg.Author = strings.TrimSpace(h.author)
			}
			if agg.Kind == "" && h.kind != "" {
				agg.Kind = strings.TrimSpace(h.kind)
			}
			if agg.WordCount == "" && h.wordCount != "" {
				agg.WordCount = strings.TrimSpace(h.wordCount)
			}
			if agg.LastChapter == "" && h.lastChapter != "" {
				agg.LastChapter = strings.TrimSpace(h.lastChapter)
			}
		}

		// Avoid duplicate sourceId inside same book
		dupSrc := false
		for _, s := range agg.Sources {
			if s.SourceID == h.sourceID {
				dupSrc = true
				break
			}
		}
		if !dupSrc {
			agg.Sources = append(agg.Sources, BookSourceHit{
				SourceID:    h.sourceID,
				SourceName:  h.sourceName,
				BookURL:     strings.TrimSpace(h.bookURL),
				LastChapter: strings.TrimSpace(h.lastChapter),
				LatencyMs:   h.latencyMs,
			})
			agg.SourceCount = len(agg.Sources)
		}
	}

	normKW := NormalizeTitle(keyword)
	out := make([]AggregatedBook, 0, len(byKey))
	for _, v := range byKey {
		sort.Slice(v.Sources, func(i, j int) bool {
			return v.Sources[i].LatencyMs < v.Sources[j].LatencyMs
		})
		out = append(out, *v)
	}

	// Smart ranking: exact title match > prefix match > more sources > alphabetical
	sort.Slice(out, func(i, j int) bool {
		ni := NormalizeTitle(out[i].Name)
		nj := NormalizeTitle(out[j].Name)
		ei := ni == normKW
		ej := nj == normKW
		if ei != ej {
			return ei
		}
		pi := strings.HasPrefix(ni, normKW)
		pj := strings.HasPrefix(nj, normKW)
		if pi != pj {
			return pi
		}
		if out[i].SourceCount != out[j].SourceCount {
			return out[i].SourceCount > out[j].SourceCount
		}
		return out[i].Name < out[j].Name
	})

	if len(out) > 60 {
		out = out[:60]
	}
	return out
}

func (m *Manager) findSourceByID(id string) (BookSource, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.state.Sources {
		if s.ID == id {
			return s, true
		}
	}
	return BookSource{}, false
}

// GetToc fetches the Table of Contents for a book (either local TXT, built-in Wikisource, or Legado source).
func (m *Manager) GetToc(sourceID, bookURL string) ([]ChapterItem, error) {
	if sourceID == "local-txt" {
		chapters, _, err := parseLocalTXTBook(bookURL)
		return chapters, err
	}
	src, ok := m.findSourceByID(sourceID)
	if !ok {
		return nil, fmt.Errorf("未找到书源 (%s)", sourceID)
	}
	if src.BookSourceURL == "builtin://wikisource-zh" {
		return m.getWikisourceToc(bookURL)
	}
	return m.getLegadoToc(src, bookURL)
}

// GetChapterContent fetches and cleans a single chapter's reading text.
func (m *Manager) GetChapterContent(sourceID, chapterURL, chapterTitle string) (ChapterContent, error) {
	if sourceID == "local-txt" {
		return getLocalTXTChapter(chapterURL, chapterTitle)
	}
	src, ok := m.findSourceByID(sourceID)
	if !ok {
		return ChapterContent{}, fmt.Errorf("未找到书源 (%s)", sourceID)
	}
	if src.BookSourceURL == "builtin://wikisource-zh" {
		return m.getWikisourceChapter(chapterURL, chapterTitle)
	}
	return m.getLegadoChapter(src, chapterURL, chapterTitle)
}

// ImportLocalTXT copies a user-selected .txt file into local_books, splits chapters, and adds it to the bookshelf.
func (m *Manager) ImportLocalTXT(srcPath string) (ShelfBook, error) {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return ShelfBook{}, fmt.Errorf("读取本地 TXT 失败: %w", err)
	}
	decoded := decodeAutoUTF8(raw)
	baseName := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	dstPath := filepath.Join(m.dataDir, "local_books", makeSourceID(srcPath, baseName)+".txt")
	if err := os.WriteFile(dstPath, []byte(decoded), 0644); err != nil {
		return ShelfBook{}, err
	}
	chapters, _, err := parseLocalTXTBook(dstPath)
	if err != nil {
		return ShelfBook{}, err
	}
	firstTitle := "正文"
	if len(chapters) > 0 {
		firstTitle = chapters[0].Title
	}
	book := ShelfBook{
		ID:            "local-" + makeSourceID(dstPath, baseName),
		Name:          baseName,
		Author:        "本地导入",
		Kind:          "本地 TXT",
		Intro:         fmt.Sprintf("本地导入小说，共智能识别 %d 章节", len(chapters)),
		LastChapter:   firstTitle,
		SourceID:      "local-txt",
		SourceName:    "本地文件",
		BookURL:       dstPath,
		IsLocal:       true,
		LocalFile:     dstPath,
		ChapterIndex:  0,
		ChapterTitle:  firstTitle,
		TotalChapters: len(chapters),
		UpdatedAt:     time.Now().UnixMilli(),
	}
	if len(chapters) > 0 {
		book.LastChapter = chapters[len(chapters)-1].Title
	}
	if err := m.SaveShelfBook(book); err != nil {
		return ShelfBook{}, err
	}
	return book, nil
}

func decodeAutoUTF8(raw []byte) string {
	// Strip UTF-8 BOM if present
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	if utf8.Valid(raw) {
		return string(raw)
	}
	reader := transform.NewReader(bytes.NewReader(raw), simplifiedchinese.GB18030.NewDecoder())
	out, err := io.ReadAll(reader)
	if err != nil {
		return string(raw)
	}
	return string(out)
}

func parseLocalTXTBook(filePath string) ([]ChapterItem, []string, error) {
	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, err
	}
	text := strings.ReplaceAll(decodeAutoUTF8(raw), "\r\n", "\n")
	locs := reChapterHead.FindAllStringIndex(text, -1)

	chapters := make([]ChapterItem, 0)
	bodies := make([]string, 0)

	if len(locs) >= 2 {
		// Optional prologue before first chapter heading
		if locs[0][0] > 80 {
			chapters = append(chapters, ChapterItem{
				Index: 0,
				Title: "简介 / 序言",
				URL:   fmt.Sprintf("%s#0", filePath),
			})
			bodies = append(bodies, strings.TrimSpace(text[:locs[0][0]]))
		}
		for i, loc := range locs {
			title := strings.TrimSpace(text[loc[0]:loc[1]])
			end := len(text)
			if i+1 < len(locs) {
				end = locs[i+1][0]
			}
			idx := len(chapters)
			chapters = append(chapters, ChapterItem{
				Index: idx,
				Title: title,
				URL:   fmt.Sprintf("%s#%d", filePath, idx),
			})
			bodies = append(bodies, strings.TrimSpace(text[loc[1]:end]))
		}
		return chapters, bodies, nil
	}

	// Fallback: split into ~3500-rune chunks so long TXT without chapter headings stays fast
	runes := []rune(text)
	const chunkLen = 3500
	for start, idx := 0, 0; start < len(runes); start, idx = start+chunkLen, idx+1 {
		end := start + chunkLen
		if end > len(runes) {
			end = len(runes)
		}
		chapters = append(chapters, ChapterItem{
			Index: idx,
			Title: fmt.Sprintf("第 %d 节", idx+1),
			URL:   fmt.Sprintf("%s#%d", filePath, idx),
		})
		bodies = append(bodies, strings.TrimSpace(string(runes[start:end])))
	}
	return chapters, bodies, nil
}

func getLocalTXTChapter(chapterURL, chapterTitle string) (ChapterContent, error) {
	parts := strings.Split(chapterURL, "#")
	if len(parts) < 2 {
		return ChapterContent{}, fmt.Errorf("无效本地章节地址")
	}
	idx, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return ChapterContent{}, err
	}
	filePath := strings.Join(parts[:len(parts)-1], "#")
	chapters, bodies, err := parseLocalTXTBook(filePath)
	if err != nil {
		return ChapterContent{}, err
	}
	if idx < 0 || idx >= len(bodies) {
		return ChapterContent{}, fmt.Errorf("章节索引越界")
	}
	title := chapterTitle
	if title == "" && idx < len(chapters) {
		title = chapters[idx].Title
	}
	paras := splitCleanParagraphs(bodies[idx])
	return ChapterContent{
		Title:      title,
		Paragraphs: paras,
		WordCount:  countRunes(paras),
		SourceName: "本地文件",
	}, nil
}

func splitCleanParagraphs(raw string) []string {
	text := strings.ReplaceAll(raw, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\u3000", " ")
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		out = append(out, t)
	}
	return out
}

func countRunes(paras []string) int {
	n := 0
	for _, p := range paras {
		n += utf8.RuneCountInString(p)
	}
	return n
}

// =========================================================================
// Built-in 100% Legal Public-Domain Demo Source: Chinese Wikisource API
// =========================================================================

var classicPublicCatalog = []struct {
	Title   string
	Author  string
	WikiKey string
	Kind    string
	Intro   string
}{
	{Title: "三国演义", Author: "罗贯中", WikiKey: "三國演義", Kind: "古典名著·公版", Intro: "东汉末年至西晋初年百年风云，魏蜀吴三国争霸，中国古典四大名著之一。"},
	{Title: "西游记", Author: "吴承恩", WikiKey: "西遊記", Kind: "神魔名著·公版", Intro: "唐僧师徒四人历经九九八十一难西天取经，中国古典四大名著之一。"},
	{Title: "水浒传", Author: "施耐庵", WikiKey: "水滸傳", Kind: "武侠名著·公版", Intro: "北宋末年一百零八位好汉聚义梁山泊，中国古典四大名著之一。"},
	{Title: "红楼梦", Author: "曹雪芹", WikiKey: "紅樓夢", Kind: "世情名著·公版", Intro: "贾史王薛四大家族兴衰与宝黛爱情悲剧，中国古典四大名著之首。"},
	{Title: "封神演义", Author: "许仲琳", WikiKey: "封神演義", Kind: "神魔名著·公版", Intro: "商周易代之际姜子牙辅周伐纣、诸神封榜的宏大神话史诗。"},
	{Title: "聊斋志异", Author: "蒲松龄", WikiKey: "聊齋誌異", Kind: "志怪名著·公版", Intro: "清代文言短篇志怪小说巅峰之作，花妖狐魅皆具人情冷暖。"},
}

func (m *Manager) searchWikisource(keyword string) ([]rawSearchHit, error) {
	kw := strings.ToLower(strings.TrimSpace(keyword))
	hits := make([]rawSearchHit, 0)

	// 1. Fast match against curated Chinese public-domain classics
	for _, c := range classicPublicCatalog {
		if strings.Contains(strings.ToLower(c.Title), kw) || strings.Contains(strings.ToLower(c.Author), kw) || strings.Contains(strings.ToLower(c.Kind), kw) {
			hits = append(hits, rawSearchHit{
				name:        c.Title,
				author:      c.Author,
				kind:        c.Kind,
				intro:       c.Intro,
				lastChapter: "全本公版收录",
				bookURL:     "wikisource://" + c.WikiKey,
			})
		}
	}

	// 2. Also query zh.wikisource.org live API for broader public-domain search
	apiURL := "https://zh.wikisource.org/w/api.php?action=query&list=search&format=json&utf8=1&srlimit=6&srsearch=" + url.QueryEscape(keyword)
	client := &http.Client{Timeout: 6 * time.Second}
	req, _ := http.NewRequest(http.MethodGet, apiURL, nil)
	req.Header.Set("User-Agent", defaultUserAgent)
	if resp, err := client.Do(req); err == nil {
		defer resp.Body.Close()
		var payload struct {
			Query struct {
				Search []struct {
					Title   string `json:"title"`
					Snippet string `json:"snippet"`
				} `json:"search"`
			} `json:"query"`
		}
		if json.NewDecoder(resp.Body).Decode(&payload) == nil {
			for _, item := range payload.Query.Search {
				if strings.Contains(item.Title, "/") {
					continue
				}
				cleanSnippet := regexp.MustCompile(`<[^>]+>`).ReplaceAllString(item.Snippet, "")
				hits = append(hits, rawSearchHit{
					name:        item.Title,
					author:      "维基文库公版",
					kind:        "公版文献",
					intro:       cleanSnippet,
					lastChapter: "维基文库全文",
					bookURL:     "wikisource://" + item.Title,
				})
			}
		}
	}
	return hits, nil
}

func (m *Manager) getWikisourceToc(bookURL string) ([]ChapterItem, error) {
	title := strings.TrimPrefix(bookURL, "wikisource://")
	apiURL := "https://zh.wikisource.org/w/api.php?action=query&list=prefixsearch&format=json&utf8=1&pslimit=120&pssearch=" + url.QueryEscape(title+"/")
	client := &http.Client{Timeout: 10 * time.Second}
	req, _ := http.NewRequest(http.MethodGet, apiURL, nil)
	req.Header.Set("User-Agent", defaultUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连接维基文库失败: %w", err)
	}
	defer resp.Body.Close()

	var payload struct {
		Query struct {
			PrefixSearch []struct {
				Title string `json:"title"`
			} `json:"prefixsearch"`
		} `json:"query"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	chapters := make([]ChapterItem, 0, len(payload.Query.PrefixSearch))
	for _, p := range payload.Query.PrefixSearch {
		sub := strings.TrimPrefix(p.Title, title+"/")
		if sub == "" || strings.Contains(sub, "/") {
			continue
		}
		chapters = append(chapters, ChapterItem{
			Index: len(chapters),
			Title: sub,
			URL:   "wikisource://" + p.Title,
		})
	}
	if len(chapters) == 0 {
		// Single-page work
		chapters = append(chapters, ChapterItem{
			Index: 0,
			Title: title,
			URL:   "wikisource://" + title,
		})
	}
	return chapters, nil
}

func (m *Manager) getWikisourceChapter(chapterURL, chapterTitle string) (ChapterContent, error) {
	pageTitle := strings.TrimPrefix(chapterURL, "wikisource://")
	apiURL := "https://zh.wikisource.org/w/api.php?action=parse&format=json&utf8=1&prop=text&page=" + url.QueryEscape(pageTitle)
	client := &http.Client{Timeout: 12 * time.Second}
	req, _ := http.NewRequest(http.MethodGet, apiURL, nil)
	req.Header.Set("User-Agent", defaultUserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return ChapterContent{}, err
	}
	defer resp.Body.Close()

	var payload struct {
		Parse struct {
			Title string `json:"title"`
			Text  struct {
				HTML string `json:"*"`
			} `json:"text"`
		} `json:"parse"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return ChapterContent{}, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(payload.Parse.Text.HTML))
	if err != nil {
		return ChapterContent{}, err
	}
	doc.Find(".ws-noexport, .noprint, table, style, script, .mw-editsection").Remove()
	paras := make([]string, 0)
	doc.Find("p, dd").Each(func(_ int, s *goquery.Selection) {
		t := strings.TrimSpace(s.Text())
		if t != "" {
			paras = append(paras, t)
		}
	})
	if len(paras) == 0 {
		paras = splitCleanParagraphs(doc.Text())
	}
	title := chapterTitle
	if title == "" {
		title = payload.Parse.Title
	}
	return ChapterContent{
		Title:      title,
		Paragraphs: paras,
		WordCount:  countRunes(paras),
		SourceName: "维基文库（中文公版名著）",
	}, nil
}

// =========================================================================
// Legado 3.0 Core Rule Engine (GET/POST, CSS / Legado @ / Regex / Resolve)
// =========================================================================

func fetchURLWithSource(src BookSource, targetURL string, method string, postBody string, charset string) (string, string, error) {
	resolved := resolveURL(src.BookSourceURL, targetURL)
	var bodyReader io.Reader
	if strings.EqualFold(method, "POST") {
		bodyReader = strings.NewReader(postBody)
	} else {
		method = http.MethodGet
	}

	req, err := http.NewRequest(method, resolved, bodyReader)
	if err != nil {
		return "", resolved, err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	if strings.EqualFold(method, "POST") {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	// Apply custom source headers if valid JSON map
	if strings.TrimSpace(src.Header) != "" {
		var hdrs map[string]string
		if json.Unmarshal([]byte(src.Header), &hdrs) == nil {
			for k, v := range hdrs {
				req.Header.Set(k, v)
			}
		}
	}

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", resolved, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", resolved, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return "", resolved, err
	}

	finalURL := resp.Request.URL.String()
	if strings.Contains(strings.ToLower(charset), "gb") {
		reader := transform.NewReader(bytes.NewReader(raw), simplifiedchinese.GB18030.NewDecoder())
		if dec, decErr := io.ReadAll(reader); decErr == nil {
			return string(dec), finalURL, nil
		}
	}
	return decodeAutoUTF8(raw), finalURL, nil
}

func resolveURL(baseStr, refStr string) string {
	ref := strings.TrimSpace(refStr)
	if ref == "" {
		return ""
	}
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return ref
	}
	base, err := url.Parse(strings.TrimSpace(baseStr))
	if err != nil {
		return ref
	}
	rel, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return base.ResolveReference(rel).String()
}

func encodeKeyword(kw, charset string) string {
	if strings.Contains(strings.ToLower(charset), "gb") {
		var buf bytes.Buffer
		w := transform.NewWriter(&buf, simplifiedchinese.GBK.NewEncoder())
		_, _ = w.Write([]byte(kw))
		_ = w.Close()
		return url.QueryEscape(buf.String())
	}
	return url.QueryEscape(kw)
}

func (m *Manager) searchLegadoSource(src BookSource, keyword string) ([]rawSearchHit, error) {
	if src.SearchURL == "" || src.RuleSearch == nil || src.RuleSearch.BookList == "" {
		return nil, fmt.Errorf("书源未配置搜索规则")
	}

	rawSearch := strings.TrimSpace(src.SearchURL)
	method := "GET"
	postBody := ""
	charset := "utf-8"

	// Legado searchUrl may contain trailing ",{...}" options JSON (often with single quotes in community sources!)
	if idx := strings.Index(rawSearch, ",{"); idx > 0 {
		optStr := strings.TrimSpace(rawSearch[idx+1:])
		rawSearch = strings.TrimSpace(rawSearch[:idx])
		// Normalize single-quoted Legado JSON options to valid JSON
		normalizedOpt := strings.ReplaceAll(optStr, "'", `"`)
		var opts struct {
			Method  string `json:"method"`
			Body    string `json:"body"`
			Charset string `json:"charset"`
		}
		if json.Unmarshal([]byte(normalizedOpt), &opts) == nil {
			if opts.Method != "" {
				method = strings.ToUpper(opts.Method)
			}
			if opts.Charset != "" {
				charset = opts.Charset
			}
			postBody = opts.Body
		}
	}

	encKW := encodeKeyword(keyword, charset)
	searchURL := strings.ReplaceAll(rawSearch, "{{key}}", encKW)
	searchURL = strings.ReplaceAll(searchURL, "{{page}}", "1")
	postBody = strings.ReplaceAll(postBody, "{{key}}", encKW)
	postBody = strings.ReplaceAll(postBody, "{{page}}", "1")

	htmlText, finalURL, err := fetchURLWithSource(src, searchURL, method, postBody, charset)
	if err != nil {
		return nil, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlText))
	if err != nil {
		return nil, err
	}

	rs := src.RuleSearch
	listSel := selectLegadoNodes(doc.Selection, rs.BookList)
	hits := make([]rawSearchHit, 0)
	listSel.Each(func(i int, item *goquery.Selection) {
		if i >= 20 {
			return
		}
		name := evalLegadoValue(item, rs.Name)
		if name == "" {
			return
		}
		bookURL := resolveURL(finalURL, evalLegadoValue(item, rs.BookURL))
		if bookURL == "" {
			return
		}
		hits = append(hits, rawSearchHit{
			name:        name,
			author:      evalLegadoValue(item, rs.Author),
			kind:        evalLegadoValue(item, rs.Kind),
			wordCount:   evalLegadoValue(item, rs.WordCount),
			lastChapter: evalLegadoValue(item, rs.LastChapter),
			intro:       evalLegadoValue(item, rs.Intro),
			coverURL:    resolveURL(finalURL, evalLegadoValue(item, rs.CoverURL)),
			bookURL:     bookURL,
		})
	})
	return hits, nil
}

func (m *Manager) getLegadoToc(src BookSource, bookURL string) ([]ChapterItem, error) {
	if src.RuleToc == nil || src.RuleToc.ChapterList == "" {
		return nil, fmt.Errorf("书源未配置目录规则")
	}

	tocURL := bookURL
	htmlText, finalURL, err := fetchURLWithSource(src, tocURL, "GET", "", "utf-8")
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlText))
	if err != nil {
		return nil, err
	}

	// Follow ruleBookInfo.tocUrl if present
	if src.RuleBookInfo != nil && strings.TrimSpace(src.RuleBookInfo.TocURL) != "" {
		nextToc := resolveURL(finalURL, evalLegadoValue(doc.Selection, src.RuleBookInfo.TocURL))
		if nextToc != "" && nextToc != finalURL {
			if html2, final2, err2 := fetchURLWithSource(src, nextToc, "GET", "", "utf-8"); err2 == nil {
				if doc2, derr := goquery.NewDocumentFromReader(strings.NewReader(html2)); derr == nil {
					doc = doc2
					finalURL = final2
				}
			}
		}
	}

	listRule := strings.TrimSpace(src.RuleToc.ChapterList)
	reverse := false
	if strings.HasPrefix(listRule, "-") {
		reverse = true
		listRule = strings.TrimPrefix(listRule, "-")
	}

	nodes := selectLegadoNodes(doc.Selection, listRule)
	chapters := make([]ChapterItem, 0, nodes.Length())
	nodes.Each(func(_ int, item *goquery.Selection) {
		title := evalLegadoValue(item, src.RuleToc.ChapterName)
		chURL := resolveURL(finalURL, evalLegadoValue(item, src.RuleToc.ChapterURL))
		if title == "" || chURL == "" {
			return
		}
		chapters = append(chapters, ChapterItem{
			Index: len(chapters),
			Title: title,
			URL:   chURL,
		})
	})

	if reverse {
		for i, j := 0, len(chapters)-1; i < j; i, j = i+1, j-1 {
			chapters[i], chapters[j] = chapters[j], chapters[i]
		}
		for i := range chapters {
			chapters[i].Index = i
		}
	}
	return chapters, nil
}

func (m *Manager) getLegadoChapter(src BookSource, chapterURL, chapterTitle string) (ChapterContent, error) {
	if src.RuleContent == nil || src.RuleContent.Content == "" {
		return ChapterContent{}, fmt.Errorf("书源未配置正文规则")
	}

	var allParas []string
	curURL := chapterURL
	visited := make(map[string]bool)

	// Support up to 5 paginated sub-pages per chapter (nextContentUrl)
	for page := 0; page < 5 && curURL != "" && !visited[curURL]; page++ {
		visited[curURL] = true
		htmlText, finalURL, err := fetchURLWithSource(src, curURL, "GET", "", "utf-8")
		if err != nil {
			if page == 0 {
				return ChapterContent{}, err
			}
			break
		}
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlText))
		if err != nil {
			break
		}
		doc.Find("script, style, ins, iframe").Remove()

		rawText := evalLegadoValue(doc.Selection, src.RuleContent.Content)
		if src.RuleContent.ReplaceRegex != "" {
			rawText = applyLegadoRegex(rawText, src.RuleContent.ReplaceRegex)
		}
		rawText = reMultiBlank.ReplaceAllString(rawText, "\n")
		allParas = append(allParas, splitCleanParagraphs(rawText)...)

		if strings.TrimSpace(src.RuleContent.NextContentURL) == "" {
			break
		}
		nextU := resolveURL(finalURL, evalLegadoValue(doc.Selection, src.RuleContent.NextContentURL))
		if nextU == "" || nextU == finalURL || !strings.Contains(nextU, "_") {
			break
		}
		curURL = nextU
	}

	return ChapterContent{
		Title:      chapterTitle,
		Paragraphs: allParas,
		WordCount:  countRunes(allParas),
		SourceName: src.BookSourceName,
	}, nil
}

// selectLegadoNodes evaluates Legado element-selection rules (supports CSS selectors & class.xxx@tag.a.0 chains).
func selectLegadoNodes(root *goquery.Selection, rule string) *goquery.Selection {
	r := strings.TrimSpace(rule)
	if r == "" {
		return root
	}
	// Strip regex suffix if any
	if idx := strings.Index(r, "##"); idx >= 0 {
		r = strings.TrimSpace(r[:idx])
	}
	r = strings.TrimPrefix(r, "@css:")
	r = strings.TrimPrefix(r, "css:")

	// Handle fallback alternatives "||"
	if strings.Contains(r, "||") {
		for _, alt := range strings.Split(r, "||") {
			sel := selectLegadoNodes(root, alt)
			if sel.Length() > 0 {
				return sel
			}
		}
		return root.Filter("__none__")
	}

	cur := root
	parts := strings.Split(r, "@")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		// Skip attribute/text terminal tokens during node selection
		if p == "text" || p == "textNodes" || p == "html" || p == "ownText" || p == "href" || p == "src" || p == "alt" || p == "title" {
			break
		}
		cur = applySingleLegadoStep(cur, p)
	}
	return cur
}

func applySingleLegadoStep(sel *goquery.Selection, step string) *goquery.Selection {
	// Parse Legado shorthand: class.foo.0 / tag.a.1 / id.bar / children
	if step == "children" {
		return sel.Children()
	}
	idx := -1
	css := step

	if strings.HasPrefix(step, "class.") {
		rest := strings.TrimPrefix(step, "class.")
		css, idx = splitLegadoIndex(rest)
		parts := strings.Fields(css)
		css = "." + strings.Join(parts, ".")
	} else if strings.HasPrefix(step, "id.") {
		rest := strings.TrimPrefix(step, "id.")
		css, idx = splitLegadoIndex(rest)
		css = "#" + css
	} else if strings.HasPrefix(step, "tag.") {
		rest := strings.TrimPrefix(step, "tag.")
		css, idx = splitLegadoIndex(rest)
	}

	found := sel.Find(css)
	if idx >= 0 {
		return found.Eq(idx)
	}
	if idx < -1 {
		// Negative index from end (e.g. .-1 -> last)
		pos := found.Length() + idx
		if pos >= 0 && pos < found.Length() {
			return found.Eq(pos)
		}
	}
	return found
}

func splitLegadoIndex(s string) (string, int) {
	if dot := strings.LastIndex(s, "."); dot > 0 {
		tail := s[dot+1:]
		if n, err := strconv.Atoi(tail); err == nil {
			return s[:dot], n
		}
	}
	return s, -1
}

// evalLegadoValue extracts text/attribute from a selection using a Legado rule (with optional ##regex##repl).
func evalLegadoValue(root *goquery.Selection, rule string) string {
	r := strings.TrimSpace(rule)
	if r == "" {
		return ""
	}
	if strings.Contains(r, "||") {
		for _, alt := range strings.Split(r, "||") {
			if v := evalLegadoValue(root, alt); v != "" {
				return v
			}
		}
		return ""
	}

	regexPart := ""
	if idx := strings.Index(r, "##"); idx >= 0 {
		regexPart = r[idx:]
		r = strings.TrimSpace(r[:idx])
	}
	r = strings.TrimPrefix(r, "@css:")
	r = strings.TrimPrefix(r, "css:")

	parts := strings.Split(r, "@")
	attr := "text"
	nodeParts := parts
	if len(parts) > 0 {
		last := strings.TrimSpace(parts[len(parts)-1])
		switch last {
		case "text", "textNodes", "html", "ownText", "href", "src", "alt", "title", "data-src", "data-original":
			attr = last
			nodeParts = parts[:len(parts)-1]
		}
	}

	cur := root
	for _, p := range nodeParts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		cur = applySingleLegadoStep(cur, p)
	}

	var out string
	switch attr {
	case "text", "ownText":
		out = strings.TrimSpace(cur.Text())
	case "textNodes":
		var lines []string
		cur.Contents().Each(func(_ int, n *goquery.Selection) {
			if goquery.NodeName(n) == "#text" {
				if t := strings.TrimSpace(n.Text()); t != "" {
					lines = append(lines, t)
				}
			} else if goquery.NodeName(n) == "p" || goquery.NodeName(n) == "div" {
				if t := strings.TrimSpace(n.Text()); t != "" {
					lines = append(lines, t)
				}
			}
		})
		if len(lines) > 0 {
			out = strings.Join(lines, "\n")
		} else {
			out = strings.TrimSpace(cur.Text())
		}
	case "html":
		h, _ := cur.Html()
		// Replace <br> and </p> with newlines, then strip HTML tags
		h = regexp.MustCompile(`(?i)<br\s*/?>|</p>|</div>`).ReplaceAllString(h, "\n")
		h = regexp.MustCompile(`<[^>]+>`).ReplaceAllString(h, "")
		out = strings.TrimSpace(h)
	default:
		out, _ = cur.First().Attr(attr)
		out = strings.TrimSpace(out)
	}

	if regexPart != "" {
		out = applyLegadoRegex(out, regexPart)
	}
	return strings.TrimSpace(out)
}

func applyLegadoRegex(input, regexSpec string) string {
	// Format: ##pattern##replacement (or multiple separated by \n)
	out := input
	for _, line := range strings.Split(regexSpec, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "##") {
			continue
		}
		parts := strings.Split(line[2:], "##")
		pat := parts[0]
		repl := ""
		if len(parts) > 1 {
			repl = parts[1]
		}
		if re, err := regexp.Compile(pat); err == nil {
			out = re.ReplaceAllString(out, repl)
		}
	}
	return out
}
