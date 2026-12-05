package lcu

import "testing"

func TestParseLockfileContent(t *testing.T) {
	port, token, err := parseLockfileContent("LeagueClient:12345:54321:secret-token-xyz:https\n")
	if err != nil {
		t.Fatalf("parseLockfileContent unexpected error: %v", err)
	}
	if port != 54321 || token != "secret-token-xyz" {
		t.Fatalf("got port=%d token=%q", port, token)
	}

	if _, _, err := parseLockfileContent("invalid"); err == nil {
		t.Fatalf("expected error on invalid lockfile")
	}
}
