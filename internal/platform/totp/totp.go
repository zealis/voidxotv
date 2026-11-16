// Package totp implements RFC 6238 time-based one-time passwords
// (HMAC-SHA1, 30s step, 6 digits, ±1 step clock window) for admin 2FA (§11.6).
package totp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	step      = 30 * time.Second
	secretLen = 20 // 160-bit secret，Base32 后 32 字符
	digits    = 1000000
	// RecoveryCodeBytes 是一次性恢复码的随机字节数（Base32 后 16 字符）。
	RecoveryCodeBytes = 10
)

// GenerateSecret 返回 Base32（无填充）编码的随机密钥。
func GenerateSecret() (string, error) {
	buf := make([]byte, secretLen)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("totp: generate secret: %w", err)
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// Validate 校验验证码；允许前后各一个步长的时钟漂移。
func Validate(secret, code string, now time.Time) bool {
	if len(code) != 6 {
		return false
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			return false
		}
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(
		strings.ToUpper(strings.ReplaceAll(secret, " ", "")))
	if err != nil || len(key) == 0 {
		return false
	}
	counter := uint64(now.Unix()) / uint64(step.Seconds())
	for _, offset := range []uint64{0, 1, ^uint64(0)} {
		if hotp(key, counter+offset) == code {
			return true
		}
	}
	return false
}

// hotp 是 RFC 4226：HMAC-SHA1 截断为 6 位数字。
func hotp(key []byte, counter uint64) string {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := (binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff) % digits
	return fmt.Sprintf("%06d", value)
}

// OTPAuthURI 生成认证器 App 可扫描的 otpauth:// 链接。
// label 与 issuer 都做 URL 转义，邮箱账号里的 @ / 中文名不会把 URI 结构破坏。
func OTPAuthURI(secret, issuer, account string) string {
	// PathEscape 保留 @（路径段合法字符），邮箱账号显式转成 %40，
	// 避免认证器把 label 里的 @ 当成参数分隔符。
	escapedAccount := strings.ReplaceAll(url.PathEscape(account), "@", "%40")
	label := url.PathEscape(issuer) + ":" + escapedAccount
	query := url.Values{
		"secret":    {secret},
		"issuer":    {issuer},
		"algorithm": {"SHA1"},
		"digits":    {"6"},
		"period":    {"30"},
	}
	return "otpauth://totp/" + label + "?" + query.Encode()
}

// NewRecoveryCodes 生成一次性恢复码。明文只在启用 / 重置时展示一次，
// 库里只留 SHA-256 哈希（与口令哈希分开，恢复码本身是高熵随机串）。
func NewRecoveryCodes(count int) (plain, hashes []string, err error) {
	plain = make([]string, 0, count)
	hashes = make([]string, 0, count)
	for i := 0; i < count; i++ {
		buf := make([]byte, RecoveryCodeBytes)
		if _, err := rand.Read(buf); err != nil {
			return nil, nil, fmt.Errorf("totp: recovery code: %w", err)
		}
		code := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf)
		plain = append(plain, code)
		hashes = append(hashes, HashRecoveryCode(code))
	}
	return plain, hashes, nil
}

// HashRecoveryCode 返回恢复码的哈希，用于入库与比对。
func HashRecoveryCode(code string) string {
	sum := sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(code))))
	return hex.EncodeToString(sum[:])
}

// MatchRecoveryCode 在哈希列表里恒定时间查找恢复码，返回剩余哈希（扣掉已用的那一个）。
// 用过的恢复码立即作废，不能重复使用。
func MatchRecoveryCode(hashes []string, code string) ([]string, bool) {
	want := HashRecoveryCode(code)
	remaining := make([]string, 0, len(hashes))
	matched := false
	for _, hash := range hashes {
		equal := subtle.ConstantTimeCompare([]byte(hash), []byte(want)) == 1
		if equal && !matched {
			matched = true
			continue
		}
		remaining = append(remaining, hash)
	}
	return remaining, matched
}
