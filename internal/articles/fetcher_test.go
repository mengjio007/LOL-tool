package articles

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestDecodeGitcodeContent(t *testing.T) {
	original := "# Hello 世界\n\n测试 Markdown"
	payload, _ := json.Marshal(gitcodeContentResp{
		Encoding: "base64",
		Content:  base64.StdEncoding.EncodeToString([]byte(original)),
	})
	got, err := decodeGitcodeContent(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != original {
		t.Fatalf("got %q, want %q", string(got), original)
	}
}

func TestResolveArticleMeta(t *testing.T) {
	list := []ArticleMeta{
		{ID: "welcome", Title: "Welcome", File: "welcome.md"},
		{ID: "aram-guide", Title: "ARAM", File: "aram-guide.md"},
	}
	m, err := resolveArticleMeta(list, "2")
	if err != nil || m.ID != "aram-guide" {
		t.Fatalf("expected aram-guide for index 2, got %+v err=%v", m, err)
	}
	m, err = resolveArticleMeta(list, "WELCOME")
	if err != nil || m.ID != "welcome" {
		t.Fatalf("expected welcome for id, got %+v err=%v", m, err)
	}
	if _, err := resolveArticleMeta(list, "nope"); err == nil {
		t.Fatalf("expected error for unknown article")
	}
}

func TestSanitizeArticleFile(t *testing.T) {
	if f, err := sanitizeArticleFile("welcome.md"); err != nil || f != "welcome.md" {
		t.Fatalf("expected welcome.md, got %q err=%v", f, err)
	}
	if f, err := sanitizeArticleFile("../../etc/passwd"); err != nil || f != "etc/passwd" {
		// path.Clean("/" + "../../etc/passwd") -> "/etc/passwd", never traverses above articles/
		t.Fatalf("unexpected sanitize result: %q err=%v", f, err)
	}
}
