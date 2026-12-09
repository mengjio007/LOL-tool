package novel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestAggregateAndDeduplicate(t *testing.T) {
	hits := []rawSearchHit{
		{sourceID: "s1", sourceName: "源A", name: "《诡秘之主》", author: "作者：爱潜水的乌贼", bookURL: "https://a.com/1", latencyMs: 120},
		{sourceID: "s2", sourceName: "源B", name: "诡秘之主（完结）", author: "爱潜水的乌贼", coverURL: "https://b.com/c.jpg", intro: "蒸汽与机械的浪潮中，谁能触及非凡？", bookURL: "https://b.com/1", latencyMs: 80},
		{sourceID: "s3", sourceName: "源C", name: "诡秘之主", author: "", bookURL: "https://c.com/1", latencyMs: 200},
		{sourceID: "s1", sourceName: "源A", name: "宿命之环", author: "爱潜水的乌贼", bookURL: "https://a.com/2", latencyMs: 120},
	}

	agg := AggregateAndDeduplicate(hits, "诡秘之主")
	if len(agg) != 2 {
		t.Fatalf("expected 2 deduplicated books, got %d: %+v", len(agg), agg)
	}
	if agg[0].Name != "《诡秘之主》" && agg[0].Name != "诡秘之主" {
		t.Fatalf("expected exact match first, got %q", agg[0].Name)
	}
	if agg[0].SourceCount != 3 {
		t.Fatalf("expected 3 merged sources for 诡秘之主, got %d", agg[0].SourceCount)
	}
	if agg[0].CoverURL != "https://b.com/c.jpg" {
		t.Fatalf("expected richer coverUrl merged from source B, got %q", agg[0].CoverURL)
	}
}

func TestLegadoRuleParser(t *testing.T) {
	sampleHTML := `
	<html><body>
	  <div class="result-list">
	    <div class="item">
	      <h3 class="title"><a href="/book/101.html">凡人修仙传</a></h3>
	      <span class="author">作者：忘语</span>
	      <div class="content"><p>韩立出生在一个偏僻的小山村。</p><p>广告词去掉请收藏本站</p></div>
	    </div>
	  </div>
	</body></html>`

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(sampleHTML))
	if err != nil {
		t.Fatal(err)
	}
	items := selectLegadoNodes(doc.Selection, "class.result-list@class.item")
	if items.Length() != 1 {
		t.Fatalf("expected 1 item, got %d", items.Length())
	}
	title := evalLegadoValue(items.First(), "class.title@tag.a@text")
	href := evalLegadoValue(items.First(), "class.title@tag.a@href")
	author := evalLegadoValue(items.First(), "class.author@text##作者：##")
	content := evalLegadoValue(items.First(), "class.content@html##广告词去掉.*##")

	if title != "凡人修仙传" || href != "/book/101.html" || author != "忘语" {
		t.Fatalf("unexpected parse result: title=%q href=%q author=%q", title, href, author)
	}
	if !strings.Contains(content, "韩立") || strings.Contains(content, "广告词") {
		t.Fatalf("regex clean failed: %q", content)
	}
}

func TestLocalTXTChapterSplitter(t *testing.T) {
	tmp := t.TempDir()
	txtPath := filepath.Join(tmp, "demo.txt")
	sample := "第一章 初入江湖\n少年背剑下山。\n风雨欲来。\n\n第二章 客栈奇遇\n一壶浊酒喜相逢。\n"
	if err := os.WriteFile(txtPath, []byte(sample), 0644); err != nil {
		t.Fatal(err)
	}
	chapters, bodies, err := parseLocalTXTBook(txtPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) != 2 || len(bodies) != 2 {
		t.Fatalf("expected 2 chapters, got %d", len(chapters))
	}
	if chapters[0].Title != "第一章 初入江湖" || chapters[1].Title != "第二章 客栈奇遇" {
		t.Fatalf("unexpected chapter titles: %+v", chapters)
	}
}
