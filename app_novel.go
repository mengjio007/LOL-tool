package main

import (
	"os"

	"lol/internal/novel"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) ensureNovelMgr() *novel.Manager {
	if a.novelMgr == nil {
		a.novelMgr = novel.NewManager()
	}
	return a.novelMgr
}

func (a *App) NovelListSources() []novel.BookSource {
	return a.ensureNovelMgr().ListSources()
}

func (a *App) NovelImportSourcesJSON(raw string) (int, error) {
	return a.ensureNovelMgr().ImportSourcesJSON(raw)
}

func (a *App) NovelImportSourcesURL(rawURL string) (int, error) {
	return a.ensureNovelMgr().ImportSourcesFromURL(rawURL)
}

func (a *App) NovelImportLocalSourcesFile() (int, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择 Legado 3.0 书源 JSON 文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Legado 书源 JSON (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || path == "" {
		return 0, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return a.ensureNovelMgr().ImportSourcesJSON(string(b))
}

func (a *App) NovelToggleSource(id string, enabled bool) error {
	return a.ensureNovelMgr().ToggleSource(id, enabled)
}

func (a *App) NovelDeleteSource(id string) error {
	return a.ensureNovelMgr().DeleteSource(id)
}

func (a *App) NovelClearCustomSources() error {
	return a.ensureNovelMgr().ClearCustomSources()
}

func (a *App) NovelTestSources() []novel.SourceTestResult {
	return a.ensureNovelMgr().TestSources()
}

func (a *App) NovelSearch(keyword string) ([]novel.AggregatedBook, error) {
	return a.ensureNovelMgr().SearchAggregated(keyword)
}

func (a *App) NovelGetToc(sourceID, bookURL string) ([]novel.ChapterItem, error) {
	return a.ensureNovelMgr().GetToc(sourceID, bookURL)
}

func (a *App) NovelGetChapterContent(sourceID, chapterURL, chapterTitle string) (novel.ChapterContent, error) {
	return a.ensureNovelMgr().GetChapterContent(sourceID, chapterURL, chapterTitle)
}

func (a *App) NovelListShelf() []novel.ShelfBook {
	return a.ensureNovelMgr().ListShelf()
}

func (a *App) NovelSaveShelfBook(book novel.ShelfBook) error {
	return a.ensureNovelMgr().SaveShelfBook(book)
}

func (a *App) NovelRemoveShelfBook(id string) error {
	return a.ensureNovelMgr().RemoveShelfBook(id)
}

func (a *App) NovelImportLocalTXT() (novel.ShelfBook, error) {
	path, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择本地小说文件 (.txt)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "文本小说 (*.txt)", Pattern: "*.txt"},
		},
	})
	if err != nil || path == "" {
		return novel.ShelfBook{}, err
	}
	return a.ensureNovelMgr().ImportLocalTXT(path)
}
