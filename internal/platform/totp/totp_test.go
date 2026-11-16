package totp

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

func TestValidateAcceptsCurrentAndAdjacentSteps(t *testing.T) {
	secret, err := GenerateSecret()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	now := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	code := hotpMust(t, secret, now)
	if !Validate(secret, code, now) {
		t.Fatalf("current step code should validate")
	}
	if !Validate(secret, code, now.Add(30*time.Second)) {
		t.Fatalf("next step should still validate (clock window)")
	}
	if Validate(secret, code, now.Add(91*time.Second)) {
		t.Fatalf("code beyond window must not validate")
	}
}

func TestValidateRejectsMalformedInput(t *testing.T) {
	secret := "MFRGGZDFMZTWQ2LK"
	if Validate(secret, "abcdef", time.Now()) {
		t.Fatal("non-digits must be rejected")
	}
	if Validate(secret, "12345", time.Now()) {
		t.Fatal("short codes must be rejected")
	}
	if Validate("!!!not-base32!!!", "123456", time.Now()) {
		t.Fatal("invalid secret must be rejected")
	}
}

func TestOTPAuthURIContainsParams(t *testing.T) {
	secret := "MFRGGZDFMZTWQ2LK"
	uri := OTPAuthURI(secret, "夜街后台", "admin")
	for _, want := range []string{"otpauth://totp/", "secret=MFRGGZDFMZTWQ2LK", "issuer=", "digits=6", "period=30"} {
		if !contains(uri, want) {
			t.Fatalf("uri %q missing %q", uri, want)
		}
	}
}

func hotpMust(t *testing.T, secret string, now time.Time) string {
	t.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	return hotp(key, uint64(now.Unix())/30)
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (haystack == needle ||
		len(needle) == 0 ||
		indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}

func TestRecoveryCodesHashedAndSingleUse(t *testing.T) {
	plain, hashes, err := NewRecoveryCodes(8)
	if err != nil || len(plain) != 8 || len(hashes) != 8 {
		t.Fatalf("生成恢复码失败: plain=%d hashes=%d err=%v", len(plain), len(hashes), err)
	}
	for i := range plain {
		if plain[i] == hashes[i] {
			t.Fatal("恢复码明文与哈希不能相同")
		}
		if len(plain[i]) != 16 {
			t.Fatalf("恢复码长度 = %d，期望 16", len(plain[i]))
		}
	}
	remaining, ok := MatchRecoveryCode(hashes, plain[0])
	if !ok || len(remaining) != 7 {
		t.Fatalf("首次使用应成功且扣掉一个，remaining=%d ok=%v", len(remaining), ok)
	}
	remaining2, ok := MatchRecoveryCode(remaining, plain[0])
	if ok || len(remaining2) != 7 {
		t.Fatalf("同一个恢复码不能重复使用，remaining=%d ok=%v", len(remaining2), ok)
	}
	// 大小写与空格不影响输入，库里仍只存哈希。
	if _, ok := MatchRecoveryCode(remaining, " "+plain[1]+" "); !ok {
		t.Fatal("恢复码应容忍首尾空格")
	}
}

func TestOTPAuthURIEncodesAccount(t *testing.T) {
	uri := OTPAuthURI("ABC123", "夜街", "me@example.com")
	if !strings.Contains(uri, "secret=ABC123") || !strings.Contains(uri, "issuer=") {
		t.Fatalf("otpauth 参数缺失: %s", uri)
	}
	if !strings.Contains(uri, "me%40example.com") {
		t.Fatalf("@ 未转义: %s", uri)
	}
}
