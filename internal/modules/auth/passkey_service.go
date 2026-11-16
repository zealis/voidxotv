package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/yejie/voidxotv/internal/platform/captcha"
	"github.com/yejie/voidxotv/internal/platform/config"
)

var (
	ErrPasskeyNotFound = errors.New("通行密钥不存在")
	ErrPasskeyDisabled = errors.New("通行密钥暂不可用")
	ErrPasskeyInvalid  = errors.New("通行密钥验证失败")
	// ErrPasskeyNotRegistered 站点上还没有任何前台凭证：给可操作提示，
	// 而不是发一个空的 allowCredentials 让用户对着系统选择器发呆。
	ErrPasskeyNotRegistered = errors.New("还没有绑定通行密钥")
)

const (
	ceremonyRegister = "register"
	ceremonyLogin    = "login"
	ceremonyStepUp   = "stepup"
	// passkeyAllowListMax 是允许列进 allowCredentials 的凭证上限，
	// 超过就回退可发现登录，保证任何已绑定用户都不会被列表漏掉。
	passkeyAllowListMax = 200
)

// NewPasskeyWebAuthn 用站点公开地址推导 RPID / Origin：
// dev 是 127.0.0.1:3000，生产是正式域名，不需要额外配置项。
// NewPasskeyWebAuthn 构造 WebAuthn 依赖；后台账号复用同一套 RPID / Origin 规则。
func NewPasskeyWebAuthn(cfg config.Config) (*webauthn.WebAuthn, error) {
	parsed, err := url.Parse(cfg.SiteURL)
	if err != nil || parsed.Hostname() == "" {
		return nil, fmt.Errorf("passkey: invalid site url %q", cfg.SiteURL)
	}
	host := parsed.Hostname()
	origins := []string{cfg.SiteURL}
	if net.ParseIP(host) != nil {
		// WebAuthn 规范不允许 IP 作 RPID，本地开发用 localhost 顶上；
		// 浏览器也必须从 http://localhost:<port> 打开，否则 origin 校验不过。
		host = "localhost"
		origins = append(origins, "http://localhost:"+parsed.Port())
	}
	for _, origin := range cfg.AllowedOrigins {
		if origin != cfg.SiteURL {
			origins = append(origins, origin)
		}
	}
	return webauthn.New(&webauthn.Config{
		RPID:                  host,
		RPDisplayName:         "夜街",
		RPOrigins:             origins,
		AttestationPreference: protocol.PreferNoAttestation,
	})
}

func (s *Service) requirePasskey() error {
	if s == nil || s.passkey == nil {
		return ErrPasskeyDisabled
	}
	return nil
}

func (s *Service) saveCeremony(ctx context.Context, kind string, session *webauthn.SessionData) (string, error) {
	token, err := newToken(24)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	if err := s.sessions.SaveCeremony(ctx, kind, token, payload); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) takeCeremony(ctx context.Context, kind, token string) (webauthn.SessionData, error) {
	var session webauthn.SessionData
	payload, err := s.sessions.TakeCeremony(ctx, kind, token)
	if err != nil || len(payload) == 0 {
		return session, ErrPasskeyInvalid
	}
	if err := json.Unmarshal(payload, &session); err != nil {
		return session, ErrPasskeyInvalid
	}
	return session, nil
}

// BeginPasskeyRegister 生成注册选项。要求平台验证器 + 可发现凭证 + 用户验证，
// 这样登录时无需用户输入邮箱，指纹 / 面容 / PIN 即可确定账号。
func (s *Service) BeginPasskeyRegister(ctx context.Context, userID int64) (*protocol.CredentialCreation, string, error) {
	if err := s.requirePasskey(); err != nil {
		return nil, "", err
	}
	user, err := s.repo.PasskeyUserByID(ctx, userID)
	if err != nil {
		return nil, "", err
	}
	creation, session, err := s.passkey.BeginRegistration(user,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			AuthenticatorAttachment: protocol.Platform,
			RequireResidentKey:      protocol.ResidentKeyRequired(),
			ResidentKey:             protocol.ResidentKeyRequirementRequired,
			UserVerification:        protocol.VerificationRequired,
		}),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
	)
	if err != nil {
		return nil, "", err
	}
	token, err := s.saveCeremony(ctx, ceremonyRegister, session)
	return creation, token, err
}

// FinishPasskeyRegister 校验并保存凭证，返回可直接展示的通行密钥名称。
func (s *Service) FinishPasskeyRegister(ctx context.Context, userID int64, token string, body []byte) (PasskeyView, error) {
	var view PasskeyView
	if err := s.requirePasskey(); err != nil {
		return view, err
	}
	session, err := s.takeCeremony(ctx, ceremonyRegister, token)
	if err != nil {
		return view, err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBody(bytes.NewReader(body))
	if err != nil {
		return view, ErrPasskeyInvalid
	}
	user, err := s.repo.PasskeyUserByID(ctx, userID)
	if err != nil {
		return view, err
	}
	credential, err := s.passkey.CreateCredential(user, session, parsed)
	if err != nil {
		return view, ErrPasskeyInvalid
	}
	count := len(user.Credentials) + 1
	name := fmt.Sprintf("通行密钥 %d", count)
	id, err := s.repo.SavePasskey(ctx, userID, *credential, name)
	if err != nil {
		return view, err
	}
	view.ID, view.Name, view.CreatedAt = id, name, time.Now().UTC()
	return view, nil
}

// BeginPasskeyLogin 是可发现登录：不给 allowCredentials，由验证器自己交出凭证。
// 确认用户只需验证通行密钥，不再输入密码或 TOTP。
func (s *Service) beginPasskeyLogin(ctx context.Context, kind string) (*protocol.CredentialAssertion, string, error) {
	if err := s.requirePasskey(); err != nil {
		return nil, "", err
	}
	// 同站点下后台账号的密钥也会出现在系统选择器里，选错只会得到「验证失败」。
	// 前台凭证总数在阈值内时用 allowCredentials 精确列出来；超出阈值则回退
	// 可发现登录（不填列表），避免把老用户的凭证漏在列表外导致无法登录。
	descriptors, total, err := s.repo.PasskeyDescriptors(ctx, passkeyAllowListMax)
	if err != nil {
		return nil, "", err
	}
	if total == 0 {
		return nil, "", ErrPasskeyNotRegistered
	}
	assertion, session, err := s.passkey.BeginDiscoverableLogin(
		webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, "", err
	}
	if total <= passkeyAllowListMax {
		assertion.Response.AllowedCredentials = descriptors
	}
	token, err := s.saveCeremony(ctx, kind, session)
	return assertion, token, err
}

func (s *Service) BeginPasskeyLogin(ctx context.Context, payload captcha.Payload, ip string) (*protocol.CredentialAssertion, string, error) {
	if err := s.human.Require(ctx, payload, ip); err != nil {
		return nil, "", err
	}
	return s.beginPasskeyLogin(ctx, ceremonyLogin)
}

// FinishPasskeyLogin 返回用户与会话令牌。TOTP 只在密码登录时加一道保险，
// 通行密钥本身已经是第二因子，这里不再要求动态码。
func (s *Service) FinishPasskeyLogin(ctx context.Context, token string, body []byte, input LoginInput) (string, passkeyUser, error) {
	var empty passkeyUser
	if err := s.requirePasskey(); err != nil {
		return "", empty, err
	}
	session, err := s.takeCeremony(ctx, ceremonyLogin, token)
	if err != nil {
		return "", empty, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(bytes.NewReader(body))
	if err != nil {
		return "", empty, ErrPasskeyInvalid
	}
	handler := func(rawID, _ []byte) (webauthn.User, error) {
		user, err := s.repo.PasskeyUserByCredential(ctx, rawID)
		return user, err
	}
	user, credential, err := s.passkey.ValidatePasskeyLogin(handler, session, parsed)
	if err != nil {
		return "", empty, ErrPasskeyInvalid
	}
	stored, ok := user.(passkeyUser)
	if !ok {
		return "", empty, ErrPasskeyInvalid
	}
	if err := s.repo.TouchPasskey(ctx, credential.ID, *credential); err != nil {
		s.log.Warn("passkey touch failed", "error", err)
	}
	account, err := s.repo.FindByID(ctx, stored.ID)
	if err != nil {
		return "", empty, err
	}
	sessionToken, err := s.issueSession(ctx, account, input)
	return sessionToken, stored, err
}

// BeginPasskeyStepUp 供敏感操作使用：通行密钥可以代替重新输入密码。
func (s *Service) BeginPasskeyStepUp(ctx context.Context) (*protocol.CredentialAssertion, string, error) {
	return s.beginPasskeyLogin(ctx, ceremonyStepUp)
}

// FinishPasskeyStepUp 校验通行密钥后发放 step-up 令牌，不签发新会话。
func (s *Service) FinishPasskeyStepUp(ctx context.Context, token string, body []byte) (int64, string, error) {
	if err := s.requirePasskey(); err != nil {
		return 0, "", err
	}
	session, err := s.takeCeremony(ctx, ceremonyStepUp, token)
	if err != nil {
		return 0, "", err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(bytes.NewReader(body))
	if err != nil {
		return 0, "", ErrPasskeyInvalid
	}
	handler := func(rawID, _ []byte) (webauthn.User, error) {
		return s.repo.PasskeyUserByCredential(ctx, rawID)
	}
	user, credential, err := s.passkey.ValidatePasskeyLogin(handler, session, parsed)
	if err != nil {
		return 0, "", ErrPasskeyInvalid
	}
	stored, ok := user.(passkeyUser)
	if !ok {
		return 0, "", ErrPasskeyInvalid
	}
	if err := s.repo.TouchPasskey(ctx, credential.ID, *credential); err != nil {
		s.log.Warn("passkey touch failed", "error", err)
	}
	stepToken, _, err := s.IssueStepUp(ctx, stored.ID)
	return stored.ID, stepToken, err
}
