package auth

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/yejie/voidxotv/internal/platform/captcha"
	"github.com/yejie/voidxotv/internal/platform/config"
)

var (
	// ErrCurrentSession：设备管理只能退出「其他」在线设备，当前设备走退出登录。
	ErrCurrentSession     = errors.New("cannot revoke the current session")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrWeakPassword       = errors.New("password too short")
	ErrInvalidEmail       = errors.New("invalid email")
	ErrRateLimited        = errors.New("too many login attempts")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrAccountDisabled    = errors.New("account disabled")
)

// 登录只认邮箱，格式校验放在服务层，避免 handler 与 service 两套规则。
var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// NormalizeEmail 统一邮箱形态（去空格、小写）：注册写入与登录查询必须用同一规则，
// 否则 `A@x.com` 注册、`a@x.com` 登录会查不到（唯一索引本身区分大小写）。
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidEmail 判断邮箱是否可用于登录标识（长度上限 254 + 基础格式）。
// 前台注册与后台建号共用一套规则，避免两边校验口径不一致。
func ValidEmail(email string) bool {
	return len(email) > 0 && len(email) <= 254 && emailPattern.MatchString(email)
}

// Service implements registration, login, authentication and logout.
type Service struct {
	repo      *Repository
	sessions  *SessionStore
	limiter   *LoginLimiter
	cfg       config.Config
	log       *slog.Logger
	dummyHash string
	// passkey 为 nil 表示站点 URL 配置无法构造 WebAuthn，通行密钥接口返回 503，
	// 其余登录方式不受影响。
	passkey *webauthn.WebAuthn
	// human 是登录 / 注册等未认证入口的人机验证；nil 表示未启用。
	human *captcha.Service
}

// SetCaptcha 注入人机验证（组装层调用；未注入时全部放行）。
func (s *Service) SetCaptcha(service *captcha.Service) { s.human = service }

func NewService(repo *Repository, sessions *SessionStore, limiter *LoginLimiter,
	cfg config.Config, log *slog.Logger) *Service {
	// One precomputed hash keeps the missing-user path timing-comparable to a real login.
	dummy, err := HashPassword("yejie-dummy-password")
	if err != nil {
		dummy = "$argon2id$v=19$m=65536,t=3,p=2$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	}
	wa, err := NewPasskeyWebAuthn(cfg)
	if err != nil {
		log.Warn("passkey disabled", "error", err)
	}
	return &Service{
		repo: repo, sessions: sessions, limiter: limiter, cfg: cfg,
		log: log, dummyHash: dummy, passkey: wa,
	}
}

// RegisterInput 只需要邮箱与密码：夜街号（= 用户 ID）与默认昵称由数据库生成。
type RegisterInput struct {
	Email     string
	Password  string
	IPAddress string
	// Captcha 是前端弹窗拿到的验证结果；服务端启用人机验证时必须携带。
	Captcha captcha.Payload
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (User, error) {
	if err := s.human.Require(ctx, input.Captcha, input.IPAddress); err != nil {
		return User{}, err
	}
	email := NormalizeEmail(input.Email)
	if !ValidEmail(email) {
		return User{}, ErrInvalidEmail
	}
	if utf8.RuneCountInString(input.Password) < 8 {
		return User{}, ErrWeakPassword
	}
	hash, err := HashPassword(input.Password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}
	return s.repo.CreateUser(ctx, email, hash)
}

type LoginInput struct {
	// Account 是登录标识：前台只提交邮箱；同时接受纯数字夜街号，
	// 让后台脚本与既有调用方（curl、e2e）不必立即跟着改。
	Account   string
	Password  string
	DeviceID  string
	IPAddress string
	UserAgent string
	// Captcha 只在「这次请求就要签发会话」时才被校验：开了两步验证的账号
	// 第一步不要求，等动态码那一步再要，避免一个登录流程弹两次。
	Captcha captcha.Payload
}

// LoginResult 分两种：普通账号直接拿到 Token；开启两步验证的账号先拿 Challenge，
// 用动态码 / 恢复码换 CompleteTOTPLogin 之后才签发会话。
type LoginResult struct {
	Token     string
	Challenge string
	User      User
}

func (s *Service) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	account := NormalizeEmail(input.Account)
	allowed, err := s.limiter.Allow(ctx, account+"|"+input.IPAddress)
	if err != nil {
		return LoginResult{}, ErrUnauthorized // Redis failure is fail-closed
	}
	if !allowed {
		return LoginResult{}, ErrRateLimited
	}
	user, err := s.repo.FindByAccount(ctx, account)
	if errors.Is(err, ErrUserNotFound) {
		_, _ = VerifyPassword(s.dummyHash, input.Password)
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}
	matched, verifyErr := VerifyPassword(user.PasswordHash, input.Password)
	if verifyErr != nil || !matched {
		return LoginResult{}, ErrInvalidCredentials
	}
	if user.Status != "active" {
		return LoginResult{}, ErrAccountDisabled
	}
	// 密码正确后再查两步验证状态：没开启的账号不受影响，开启的账号不发会话。
	_, secret, err := s.repo.TOTPByAccount(ctx, account)
	if err != nil {
		return LoginResult{}, err
	}
	if secret != "" {
		challenge, err := s.sessions.IssueTOTPChallenge(ctx, user.ID)
		if err != nil {
			return LoginResult{}, err
		}
		return LoginResult{Challenge: challenge, User: user}, nil
	}
	// 走到这里说明这次请求就要签发会话：未开两步验证的账号在这里过一次人机验证。
	if err := s.human.Require(ctx, input.Captcha, input.IPAddress); err != nil {
		return LoginResult{}, err
	}
	token, err := s.issueSession(ctx, user, input)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: token, User: user}, nil
}

// issueSession 是登录与两步验证完成后共用的会话签发路径。
func (s *Service) issueSession(ctx context.Context, user User, input LoginInput) (string, error) {
	if input.DeviceID == "" {
		input.DeviceID = "web"
	}
	token, err := s.sessions.Create(ctx, SessionRecord{
		UserID:   user.ID,
		Handle:   user.Handle,
		Roles:    []string{user.Role},
		DeviceID: input.DeviceID,
	})
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	// Long-term session record is audit-only; a DB hiccup must not break an active session.
	if err := s.repo.RecordSession(ctx, user.ID, TokenHash(token), input.DeviceID,
		input.IPAddress, input.UserAgent, time.Now().UTC().Add(s.cfg.SessionAbsoluteTTL)); err != nil {
		s.log.Warn("long-term session record failed", "error", err, "user_id", user.ID)
	}
	return token, nil
}

// Authenticate is fail-closed: any Redis or validation problem becomes unauthorized.
func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	if token == "" {
		return Principal{}, ErrUnauthorized
	}
	_, principal, err := s.sessions.Get(ctx, token)
	if err != nil {
		if !errors.Is(err, ErrSessionNotFound) && !errors.Is(err, ErrSessionExpired) {
			s.log.Warn("session lookup failed", "error", err)
		}
		return Principal{}, ErrUnauthorized
	}
	return principal, nil
}

func (s *Service) Logout(ctx context.Context, principal Principal) error {
	if err := s.sessions.Delete(ctx, principal.SessionToken); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	if err := s.repo.RevokeSession(ctx, TokenHash(principal.SessionToken)); err != nil {
		s.log.Warn("session revoke record failed", "error", err)
	}
	return nil
}

// SessionView 是设备管理列表的一行：令牌只出现为不可逆哈希（作为吊销句柄），
// IP 与 User-Agent 来自 user_sessions 审计表，并归纳成设备 / 浏览器文案。
type SessionView struct {
	Hash      string    `json:"hash"`
	Device    string    `json:"device"`
	Browser   string    `json:"browser"`
	IP        string    `json:"ip,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Current   bool      `json:"current"`
}

// Sessions 列出当前用户的活跃会话（设备管理）。
// 顺手把索引里的残留成员（空闲过期 / 已吊销）清出集合。
func (s *Service) Sessions(ctx context.Context, principal Principal) ([]SessionView, error) {
	tokens, err := s.sessions.Tokens(ctx, principal.UserID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	audits, err := s.repo.SessionAudits(ctx, principal.UserID)
	if err != nil {
		return nil, fmt.Errorf("session audits: %w", err)
	}
	currentHash := hex.EncodeToString(TokenHash(principal.SessionToken))
	views := make([]SessionView, 0, len(tokens))
	for _, token := range tokens {
		record, _, err := s.sessions.Get(ctx, token)
		if err != nil {
			// 空闲过期 / 已吊销的残留成员：摘出索引，列表只展示活跃会话。
			_ = s.sessions.Revoke(ctx, principal.UserID, token)
			continue
		}
		hashHex := hex.EncodeToString(TokenHash(token))
		device, browser := describeDevice(audits[hashHex].UserAgent)
		views = append(views, SessionView{
			Hash:      hashHex,
			Device:    device,
			Browser:   browser,
			IP:        audits[hashHex].IP,
			CreatedAt: record.CreatedAt,
			ExpiresAt: record.AbsoluteExpiresAt,
			Current:   hashHex == currentHash,
		})
	}
	// 当前设备排最前，其余按登录时间倒序。
	sort.Slice(views, func(i, j int) bool {
		if views[i].Current != views[j].Current {
			return views[i].Current
		}
		return views[i].CreatedAt.After(views[j].CreatedAt)
	})
	return views, nil
}

// RevokeSession 退出其他登录设备：按哈希指名吊销。
// 当前会话不能用这个接口退出——当前设备走「退出登录」。
func (s *Service) RevokeSession(ctx context.Context, principal Principal, hashHex string) error {
	if hashHex == hex.EncodeToString(TokenHash(principal.SessionToken)) {
		return ErrCurrentSession
	}
	tokens, err := s.sessions.Tokens(ctx, principal.UserID)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	for _, token := range tokens {
		if hex.EncodeToString(TokenHash(token)) != hashHex {
			continue
		}
		if err := s.sessions.Revoke(ctx, principal.UserID, token); err != nil {
			return fmt.Errorf("revoke session: %w", err)
		}
		return s.repo.RevokeSessionByHash(ctx, hashHex)
	}
	return ErrSessionNotFound
}
