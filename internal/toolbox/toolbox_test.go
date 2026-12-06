package toolbox

import (
	"strings"
	"testing"
)

func TestComputeHashes(t *testing.T) {
	h := ComputeHashes("hello", "secret")
	if h.MD5Lower32 != "5d41402abc4b2a76b9719d911017c592" {
		t.Fatalf("unexpected md5: %s", h.MD5Lower32)
	}
	if h.MD5Upper32 != "5D41402ABC4B2A76B9719D911017C592" {
		t.Fatalf("unexpected md5 upper: %s", h.MD5Upper32)
	}
	if h.MD5Lower16 != "bc4b2a76b9719d91" {
		t.Fatalf("unexpected md5 16: %s", h.MD5Lower16)
	}
	if h.SHA256 != "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" {
		t.Fatalf("unexpected sha256: %s", h.SHA256)
	}
	if h.HMACSHA256 == "" {
		t.Fatalf("expected non-empty hmac-sha256")
	}
}

func TestAESRoundTrip(t *testing.T) {
	cipher, err := AESEncrypt("英雄联盟 v2.2.0 实用小工具", "my-pass-123")
	if err != nil {
		t.Fatalf("AESEncrypt failed: %v", err)
	}
	plain, err := AESDecrypt(cipher, "my-pass-123")
	if err != nil {
		t.Fatalf("AESDecrypt failed: %v", err)
	}
	if plain != "英雄联盟 v2.2.0 实用小工具" {
		t.Fatalf("roundtrip mismatch: %q", plain)
	}
	if _, err := AESDecrypt(cipher, "wrong-pass"); err == nil {
		t.Fatalf("expected error with wrong passphrase")
	}
}

func TestQueryIPLocation(t *testing.T) {
	res, err := QueryIPLocation("114.114.114.114", "")
	if err != nil {
		t.Fatalf("QueryIPLocation(114.114.114.114) failed: %v", err)
	}
	t.Logf("114.114.114.114 -> %+v", res)
	if res.IP != "114.114.114.114" || !strings.Contains(res.FullAddr, "南京") {
		t.Fatalf("unexpected lookup result: %+v", res)
	}

	selfRes, err := QueryIPLocation("", "")
	if err != nil {
		t.Fatalf("QueryIPLocation(self) failed: %v", err)
	}
	t.Logf("Self IP -> %+v", selfRes)
	if selfRes.IP == "" || selfRes.FullAddr == "" {
		t.Fatalf("expected non-empty self IP result: %+v", selfRes)
	}
}
