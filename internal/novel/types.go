package novel

// BookSource represents a Legado 3.0 compatible book source definition.
// Standard Legado JSON arrays can be imported directly without modification.
type BookSource struct {
	ID              string        `json:"id"`
	BookSourceName  string        `json:"bookSourceName"`
	BookSourceURL   string        `json:"bookSourceUrl"`
	BookSourceGroup string        `json:"bookSourceGroup,omitempty"`
	BookSourceType  int           `json:"bookSourceType,omitempty"`
	Enabled         bool          `json:"enabled"`
	Header          string        `json:"header,omitempty"`
	SearchURL       string        `json:"searchUrl,omitempty"`
	RuleSearch      *RuleSearch   `json:"ruleSearch,omitempty"`
	RuleBookInfo    *RuleBookInfo `json:"ruleBookInfo,omitempty"`
	RuleToc         *RuleToc      `json:"ruleToc,omitempty"`
	RuleContent     *RuleContent  `json:"ruleContent,omitempty"`
	IsBuiltIn       bool          `json:"isBuiltIn,omitempty"`
	LastLatencyMs   int64         `json:"lastLatencyMs,omitempty"`
	LastStatus      string        `json:"lastStatus,omitempty"` // ok / error / untested
}

type RuleSearch struct {
	BookList    string `json:"bookList,omitempty"`
	Name        string `json:"name,omitempty"`
	Author      string `json:"author,omitempty"`
	Kind        string `json:"kind,omitempty"`
	WordCount   string `json:"wordCount,omitempty"`
	LastChapter string `json:"lastChapter,omitempty"`
	Intro       string `json:"intro,omitempty"`
	CoverURL    string `json:"coverUrl,omitempty"`
	BookURL     string `json:"bookUrl,omitempty"`
}

type RuleBookInfo struct {
	Name        string `json:"name,omitempty"`
	Author      string `json:"author,omitempty"`
	Intro       string `json:"intro,omitempty"`
	CoverURL    string `json:"coverUrl,omitempty"`
	LastChapter string `json:"lastChapter,omitempty"`
	TocURL      string `json:"tocUrl,omitempty"`
}

type RuleToc struct {
	ChapterList string `json:"chapterList,omitempty"`
	ChapterName string `json:"chapterName,omitempty"`
	ChapterURL  string `json:"chapterUrl,omitempty"`
	NextTocURL  string `json:"nextTocUrl,omitempty"`
}

type RuleContent struct {
	Content        string `json:"content,omitempty"`
	NextContentURL string `json:"nextContentUrl,omitempty"`
	ReplaceRegex   string `json:"replaceRegex,omitempty"`
}

// BookSourceHit represents one matching source entry inside an aggregated search result.
type BookSourceHit struct {
	SourceID    string `json:"sourceId"`
	SourceName  string `json:"sourceName"`
	BookURL     string `json:"bookUrl"`
	LastChapter string `json:"lastChapter"`
	LatencyMs   int64  `json:"latencyMs"`
}

// AggregatedBook represents a deduplicated search result merged across multiple book sources.
type AggregatedBook struct {
	Key         string          `json:"key"`
	Name        string          `json:"name"`
	Author      string          `json:"author"`
	Kind        string          `json:"kind"`
	WordCount   string          `json:"wordCount"`
	LastChapter string          `json:"lastChapter"`
	Intro       string          `json:"intro"`
	CoverURL    string          `json:"coverUrl"`
	SourceCount int             `json:"sourceCount"`
	Sources     []BookSourceHit `json:"sources"`
}

// ChapterItem is a single chapter in a book's Table of Contents.
type ChapterItem struct {
	Index int    `json:"index"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// ChapterContent holds the cleaned reading text for a chapter.
type ChapterContent struct {
	Title      string   `json:"title"`
	Paragraphs []string `json:"paragraphs"`
	WordCount  int      `json:"wordCount"`
	SourceName string   `json:"sourceName"`
}

// ShelfBook represents a book saved on the user's bookshelf with persistent reading progress.
type ShelfBook struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Author        string          `json:"author"`
	CoverURL      string          `json:"coverUrl"`
	Intro         string          `json:"intro"`
	Kind          string          `json:"kind"`
	LastChapter   string          `json:"lastChapter"`
	SourceID      string          `json:"sourceId"`
	SourceName    string          `json:"sourceName"`
	BookURL       string          `json:"bookUrl"`
	Sources       []BookSourceHit `json:"sources,omitempty"`
	IsLocal       bool            `json:"isLocal"`
	LocalFile     string          `json:"localFile,omitempty"`
	ChapterIndex  int             `json:"chapterIndex"`
	ChapterTitle  string          `json:"chapterTitle"`
	TotalChapters int             `json:"totalChapters"`
	ScrollPercent float64         `json:"scrollPercent"`
	UpdatedAt     int64           `json:"updatedAt"`
}

// SourceTestResult reports live connectivity and latency for a book source.
type SourceTestResult struct {
	SourceID   string `json:"sourceId"`
	SourceName string `json:"sourceName"`
	OK         bool   `json:"ok"`
	LatencyMs  int64  `json:"latencyMs"`
	Detail     string `json:"detail"`
}
