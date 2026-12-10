package novel

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// DefaultGitCodeSourcesURL points to the user's GitCode novel/sources.json (for hidden console sync).
const DefaultGitCodeSourcesURL = "https://api.gitcode.com/api/v5/repos/mengjio007/lol-tool/contents/novel/sources.json?ref=main"

type persistedState struct {
	Sources []BookSource `json:"sources"`
	Shelf   []ShelfBook  `json:"shelf"`
}

// Manager handles book sources, bookshelf persistence, local TXT books, and Legado search/reading.
type Manager struct {
	mu      sync.RWMutex
	dataDir string
	state   persistedState
}

// NewManager initializes the novel reader manager using %APPDATA%\lol-helper\novel.
func NewManager() *Manager {
	base, err := os.UserConfigDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "lol-helper", "novel")
	_ = os.MkdirAll(filepath.Join(dir, "local_books"), 0755)

	m := &Manager{
		dataDir: dir,
	}
	m.load()
	m.ensureBuiltInSources()
	return m
}

func (m *Manager) statePath() string {
	return filepath.Join(m.dataDir, "state.json")
}

func (m *Manager) load() {
	b, err := os.ReadFile(m.statePath())
	if err != nil {
		return
	}
	var st persistedState
	if err := json.Unmarshal(b, &st); err == nil {
		m.state = st
	}
}

func (m *Manager) saveLocked() error {
	b, err := json.MarshalIndent(m.state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.statePath(), b, 0644)
}

func makeSourceID(urlStr, name string) string {
	h := sha1.Sum([]byte(strings.TrimSpace(strings.ToLower(urlStr)) + "|" + strings.TrimSpace(name)))
	return hex.EncodeToString(h[:6])
}

// BuiltInDemoSources provides 100% legal public-domain sources so first-time users can test search & Qidian-style reading immediately.
func BuiltInDemoSources() []BookSource {
	return []BookSource{
		{
			ID:              "builtin-wikisource-zh",
			BookSourceName:  "维基文库（中文公版名著）",
			BookSourceURL:   "builtin://wikisource-zh",
			BookSourceGroup: "官方演示·公版书",
			Enabled:         true,
			IsBuiltIn:       true,
			LastStatus:      "ok",
		},
	}
}

func (m *Manager) ensureBuiltInSources() {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing := make(map[string]bool)
	for _, s := range m.state.Sources {
		existing[s.ID] = true
	}
	changed := false
	for _, b := range BuiltInDemoSources() {
		if !existing[b.ID] {
			m.state.Sources = append(m.state.Sources, b)
			changed = true
		}
	}
	if changed {
		_ = m.saveLocked()
	}
}

// ListSources returns all configured book sources.
func (m *Manager) ListSources() []BookSource {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]BookSource, len(m.state.Sources))
	copy(out, m.state.Sources)
	return out
}

// ImportSourcesJSON parses a Legado 3.0 JSON array (or single JSON object) tolerantly and merges by BookSourceURL.
func (m *Manager) ImportSourcesJSON(raw string) (int, error) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(raw, "\uFEFF"))
	if trimmed == "" {
		return 0, nil
	}
	var rawItems []json.RawMessage
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &rawItems); err != nil {
			return 0, fmt.Errorf("JSON 不完整或格式有误 (%v)，如果是网络拉取被截断，建议先用浏览器下载为 .json 后点「导入 JSON 文件」", err)
		}
	} else if strings.HasPrefix(trimmed, "{") {
		rawItems = []json.RawMessage{json.RawMessage(trimmed)}
	} else {
		return 0, fmt.Errorf("内容不是有效的 Legado JSON 书源")
	}

	incoming := make([]BookSource, 0, len(rawItems))
	for _, item := range rawItems {
		var src BookSource
		if err := json.Unmarshal(item, &src); err != nil {
			// Skip individual malformed/incompatible entries instead of failing the whole bundle
			continue
		}
		incoming = append(incoming, src)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	idxByURL := make(map[string]int)
	for i, s := range m.state.Sources {
		idxByURL[strings.TrimRight(strings.ToLower(strings.TrimSpace(s.BookSourceURL)), "/")] = i
	}

	addedOrUpdated := 0
	for _, src := range incoming {
		if strings.TrimSpace(src.BookSourceName) == "" || strings.TrimSpace(src.BookSourceURL) == "" {
			continue
		}
		if src.ID == "" {
			src.ID = makeSourceID(src.BookSourceURL, src.BookSourceName)
		}
		// Default imported Legado sources to enabled if not explicitly disabled
		if src.LastStatus == "" {
			src.LastStatus = "untested"
		}
		// Legado JSON uses "enabled": true/false; if omitted in partial JSON, enable by default when searchUrl exists
		if !src.Enabled && src.SearchURL != "" && !strings.Contains(trimmed, `"enabled":false`) && !strings.Contains(trimmed, `"enabled": false`) {
			src.Enabled = true
		}

		key := strings.TrimRight(strings.ToLower(strings.TrimSpace(src.BookSourceURL)), "/")
		if pos, ok := idxByURL[key]; ok {
			src.ID = m.state.Sources[pos].ID
			m.state.Sources[pos] = src
		} else {
			idxByURL[key] = len(m.state.Sources)
			m.state.Sources = append(m.state.Sources, src)
		}
		addedOrUpdated++
	}
	if err := m.saveLocked(); err != nil {
		return addedOrUpdated, err
	}
	return addedOrUpdated, nil
}

// ToggleSource enables or disables a book source by ID.
func (m *Manager) ToggleSource(id string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.state.Sources {
		if m.state.Sources[i].ID == id {
			m.state.Sources[i].Enabled = enabled
			return m.saveLocked()
		}
	}
	return nil
}

// DeleteSource removes a non-builtin book source by ID.
func (m *Manager) DeleteSource(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := make([]BookSource, 0, len(m.state.Sources))
	for _, s := range m.state.Sources {
		if s.ID == id && !s.IsBuiltIn {
			continue
		}
		next = append(next, s)
	}
	m.state.Sources = next
	return m.saveLocked()
}

// ClearCustomSources removes all user-imported sources (keeping built-in demo source).
func (m *Manager) ClearCustomSources() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := make([]BookSource, 0, len(m.state.Sources))
	for _, s := range m.state.Sources {
		if s.IsBuiltIn {
			next = append(next, s)
		}
	}
	m.state.Sources = next
	return m.saveLocked()
}

// ListShelf returns the user's bookshelf sorted by most recently read.
func (m *Manager) ListShelf() []ShelfBook {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]ShelfBook, len(m.state.Shelf))
	copy(out, m.state.Shelf)
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt > out[j].UpdatedAt
	})
	return out
}

// SaveShelfBook adds or updates a book on the bookshelf.
func (m *Manager) SaveShelfBook(book ShelfBook) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if book.ID == "" {
		book.ID = makeSourceID(book.BookURL, book.Name)
	}
	book.UpdatedAt = time.Now().UnixMilli()
	found := false
	for i := range m.state.Shelf {
		if m.state.Shelf[i].ID == book.ID {
			m.state.Shelf[i] = book
			found = true
			break
		}
	}
	if !found {
		m.state.Shelf = append(m.state.Shelf, book)
	}
	return m.saveLocked()
}

// RemoveShelfBook deletes a book from the bookshelf (and removes its local file copy if local).
func (m *Manager) RemoveShelfBook(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	next := make([]ShelfBook, 0, len(m.state.Shelf))
	for _, b := range m.state.Shelf {
		if b.ID == id {
			if b.IsLocal && b.LocalFile != "" {
				_ = os.Remove(b.LocalFile)
			}
			continue
		}
		next = append(next, b)
	}
	m.state.Shelf = next
	return m.saveLocked()
}
