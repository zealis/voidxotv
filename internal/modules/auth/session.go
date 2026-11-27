package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"github.com/yejie/voidxotv/internal/platform/cache"
	"github.com/yejie/voidxotv/internal/platform/config"
)

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrSessionExpired  = errors.New("session expired")
)

const (
	sessionKeyPrefix   = "yejie:session:"
	userSessionsPrefix = "yejie:user-sessions:"
	totpLoginPrefix    = "yejie:totp:login:"
	totpSetupPrefix    = "yejie:totp:setup:"
	// 登录挑战 / 待启用密钥都是短命的一次性值，不能当会话用。
	totpChallengeTTL = 5 * time.Minute
)

// TokenHash stores only a hash; the raw token lives in the cookie alone (开发技术规范 §11.4).
func TokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func newToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func sessionKey(token string) string {
	return sessionKeyPrefix + hex.EncodeToString(TokenHash(token))
}

// userSessionsKey 是「用户 → 活跃会话令牌」的集合索引，TTL 取绝对过期上限。
func userSessionsKey(userID int64) string {
	return fmt.Sprintf("%s%d", userSessionsPrefix, userID)
}

// SessionStore owns active sessions in Redis. Redis failure is fail-closed for authentication.
type SessionStore struct {
	client      *goredis.Client
	idleTTL     time.Duration
	absoluteTTL time.Duration
}

func NewSessionStore(store *cache.Store, cfg config.Config) *SessionStore {
	return &SessionStore{
		client:      store.Client(),
		idleTTL:     cfg.SessionIdleTTL,
		absoluteTTL: cfg.SessionAbsoluteTTL,
	}
}

// Create issues a random token and persists the active session with an idle TTL.
func (s *SessionStore) Create(ctx context.Context, record SessionRecord) (string, error) {
	token, err := newToken(32)
	if err != nil {
		return "", err
	}
	csrf, err := newToken(32)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	record.CSRF = csrf
	record.CreatedAt = now
	record.AbsoluteExpiresAt = now.Add(s.absoluteTTL)
	payload, err := json.Marshal(record)
	if err != nil {
		return "", err
	}
	if err := s.client.Set(ctx, sessionKey(token), payload, s.idleTTL).Err(); err != nil {
		return "", fmt.Errorf("session create: %w", err)
	}
	// 用户级会话索引：改密 / 封禁等需要一次吊销该用户全部会话。
	if err := s.client.SAdd(ctx, userSessionsKey(record.UserID), token, s.absoluteTTL).Err(); err != nil {
		return "", fmt.Errorf("session index: %w", err)
	}
	return token, nil
}

// RevokeAll 删除某用户的全部活跃会话（Redis 是会话有效性的事实来源；
// user_sessions 表的审计记录由调用方按需补写）。
func (s *SessionStore) RevokeAll(ctx context.Context, userID int64) error {
	index := userSessionsKey(userID)
	tokens, err := s.client.SMembers(ctx, index).Result()
	if err != nil {
		return fmt.Errorf("session index read: %w", err)
	}
	for _, token := range tokens {
		if err := s.client.Del(ctx, sessionKey(token)).Err(); err != nil {
			return fmt.Errorf("session revoke: %w", err)
		}
	}
	return s.client.Del(ctx, index).Err()
}

// Get validates both idle (Redis TTL) and absolute expiry, then slides the idle window.
func (s *SessionStore) Get(ctx context.Context, token string) (SessionRecord, Principal, error) {
	var record SessionRecord
	payload, err := s.client.Get(ctx, sessionKey(token)).Bytes()
	if errors.Is(err, goredis.Nil) {
		return record, Principal{}, ErrSessionNotFound
	}
	if err != nil {
		return record, Principal{}, fmt.Errorf("session read: %w", err)
	}
	if err := json.Unmarshal(payload, &record); err != nil {
		return record, Principal{}, fmt.Errorf("session decode: %w", err)
	}
	if now := time.Now().UTC(); !record.AbsoluteExpiresAt.After(now) {
		_ = s.Delete(ctx, token)
		return record, Principal{}, ErrSessionExpired
	}
	_ = s.client.Expire(ctx, sessionKey(token), s.idleTTL).Err()
	return record, Principal{
		UserID:       record.UserID,
		Handle:       record.Handle,
		Roles:        record.Roles,
		DeviceID:     record.DeviceID,
		SessionToken: token,
		CSRF:         record.CSRF,
	}, nil
}

func (s *SessionStore) Delete(ctx context.Context, token string) error {
	return s.client.Del(ctx, sessionKey(token)).Err()
}

// Tokens 返回某用户当前仍在活跃索引里的会话令牌（可能含已过期的残留成员）。
// 设备管理列表用：逐个 Get 过滤，配合 IdleRemaining 计算最近活跃时间。
func (s *SessionStore) Tokens(ctx context.Context, userID int64) ([]string, error) {
	return s.client.SMembers(ctx, userSessionsKey(userID)).Result()
}

// Revoke 单独吊销一个会话：删除会话本体并从用户索引里摘除。
// 用于「退出其他登录设备」；全量吊销走 RevokeAll。
func (s *SessionStore) Revoke(ctx context.Context, userID int64, token string) error {
	if err := s.client.Del(ctx, sessionKey(token)).Err(); err != nil {
		return fmt.Errorf("session revoke: %w", err)
	}
	return s.client.SRem(ctx, userSessionsKey(userID), token).Err()
}

// IdleRemaining 返回空闲窗口的剩余时间（Get 每次滑动空闲 TTL）。
// 最近活跃时间 ≈ now - (空闲 TTL - 剩余)。
func (s *SessionStore) IdleRemaining(ctx context.Context, token string) (time.Duration, error) {
	d, err := s.client.TTL(ctx, sessionKey(token)).Result()
	if err != nil {
		return 0, err
	}
	if d < 0 {
		return 0, ErrSessionNotFound
	}
	return d, nil
}

// IssueTOTPChallenge 密码校验通过后、二次验证码未通过前的一次性挑战令牌。
// 只存 userID，不放权限信息；TTL 到或被消费即失效，不能拿来访问接口。
func (s *SessionStore) IssueTOTPChallenge(ctx context.Context, userID int64) (string, error) {
	token, err := newToken(24)
	if err != nil {
		return "", err
	}
	if err := s.client.Set(ctx, totpLoginPrefix+token, userID, totpChallengeTTL).Err(); err != nil {
		return "", fmt.Errorf("totp challenge: %w", err)
	}
	return token, nil
}

// ConsumeTOTPChallenge 原子取出并删除挑战（GETDEL），防止同一挑战被并发重放两次。
func (s *SessionStore) ConsumeTOTPChallenge(ctx context.Context, token string) (int64, error) {
	if token == "" {
		return 0, goredis.Nil
	}
	return s.client.GetDel(ctx, totpLoginPrefix+token).Int64()
}

// SaveTOTPSetup 暂存「待启用」密钥：只有验证过一次动态码才落库。
func (s *SessionStore) SaveTOTPSetup(ctx context.Context, userID int64, secret string) error {
	return s.client.Set(ctx, fmt.Sprintf("%s%d", totpSetupPrefix, userID), secret, totpChallengeTTL).Err()
}

// TakeTOTPSetup 取出并删除待启用密钥，成功一次后不能再复用。
func (s *SessionStore) TakeTOTPSetup(ctx context.Context, userID int64) (string, error) {
	secret, err := s.client.GetDel(ctx, fmt.Sprintf("%s%d", totpSetupPrefix, userID)).Result()
	if errors.Is(err, goredis.Nil) {
		return "", nil
	}
	return secret, err
}

// GetTOTPSetup 只读待启用密钥：输错一次验证码不应把密钥烧掉，用户还能重试。
func (s *SessionStore) GetTOTPSetup(ctx context.Context, userID int64) (string, error) {
	secret, err := s.client.Get(ctx, fmt.Sprintf("%s%d", totpSetupPrefix, userID)).Result()
	if errors.Is(err, goredis.Nil) {
		return "", nil
	}
	return secret, err
}

// ClearTOTPSetup 只在启用成功后调用，待启用密钥不能留在 Redis 里复用。
func (s *SessionStore) ClearTOTPSetup(ctx context.Context, userID int64) error {
	return s.client.Del(ctx, fmt.Sprintf("%s%d", totpSetupPrefix, userID)).Err()
}

// GetTOTPChallenge 只读挑战：验证码输错时不消费，用户可以在同一步重试；
// 防暴力破解交给登录频控，且成功时才原子删除挑战。
func (s *SessionStore) GetTOTPChallenge(ctx context.Context, token string) (int64, error) {
	if token == "" {
		return 0, goredis.Nil
	}
	return s.client.Get(ctx, totpLoginPrefix+token).Int64()
}

const (
	passkeyCeremonyPrefix = "yejie:passkey:"
	passkeyCeremonyTTL    = 5 * time.Minute
)

// SaveCeremony 暂存 WebAuthn 注册的 challenge / 用户 ID 等一次性数据。
func (s *SessionStore) SaveCeremony(ctx context.Context, kind, token string, payload []byte) error {
	return s.client.Set(ctx, passkeyCeremonyPrefix+kind+":"+token, payload, passkeyCeremonyTTL).Err()
}

// TakeCeremony 原子取出 ceremony 数据；一个 challenge 只能用一次。
func (s *SessionStore) TakeCeremony(ctx context.Context, kind, token string) ([]byte, error) {
	if token == "" {
		return nil, goredis.Nil
	}
	return s.client.GetDel(ctx, passkeyCeremonyPrefix+kind+":"+token).Bytes()
}
