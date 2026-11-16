package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yejie/voidxotv/internal/platform/totp"
)

var (
	ErrTOTPInvalid  = errors.New("验证码不正确")
	ErrTOTPNotReady = errors.New("请先打开验证器获取新的密钥")
	ErrTOTPDisabled = errors.New("该账号未开启两步验证")
)

const (
	totpIssuer     = "夜街"
	recoveryCount  = 8
	recoveryMaxLen = 64
)

// TOTPStatus 返回设置页要显示的状态，不返回密钥与恢复码。
func (s *Service) TOTPStatus(ctx context.Context, userID int64) (TOTPState, error) {
	return s.repo.TOTPState(ctx, userID)
}

// StartTOTP 生成待启用密钥。必须先用动态码确认才落库，
// 否则用户开了页面没验证就把账号锁死了。
func (s *Service) StartTOTP(ctx context.Context, userID int64) (string, string, error) {
	secret, err := totp.GenerateSecret()
	if err != nil {
		return "", "", err
	}
	if err := s.sessions.SaveTOTPSetup(ctx, userID, secret); err != nil {
		return "", "", err
	}
	// 账号用数字夜街号而非邮箱：otpauth 串短、二维码密度低，扫码更稳。
	return secret, totp.OTPAuthURI(secret, totpIssuer, fmt.Sprintf("u%d", userID)), nil
}

// EnableTOTP 校验动态码后把密钥与恢复码落库，恢复码明文仅此一次返回。
func (s *Service) EnableTOTP(ctx context.Context, userID int64, code string) ([]string, error) {
	// 输错验证码不烧掉密钥：用户可以在对话框里重试；只有验证通过才消费。
	secret, err := s.sessions.GetTOTPSetup(ctx, userID)
	if err != nil || secret == "" {
		return nil, ErrTOTPNotReady
	}
	if !totp.Validate(secret, strings.TrimSpace(code), time.Now()) {
		return nil, ErrTOTPInvalid
	}
	plain, hashes, err := totp.NewRecoveryCodes(recoveryCount)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetTOTP(ctx, userID, secret, hashes); err != nil {
		return nil, err
	}
	_ = s.sessions.ClearTOTPSetup(ctx, userID)
	return plain, nil
}

// DisableTOTP 关闭两步验证，密钥与恢复码一起清空。
func (s *Service) DisableTOTP(ctx context.Context, userID int64) error {
	return s.repo.ClearTOTP(ctx, userID)
}

// ResetRecoveryCodes 重置恢复码（旧码立即作废），明文仅返回一次。
func (s *Service) ResetRecoveryCodes(ctx context.Context, userID int64) ([]string, error) {
	state, err := s.repo.TOTPState(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !state.Enabled {
		return nil, ErrTOTPDisabled
	}
	plain, hashes, err := totp.NewRecoveryCodes(recoveryCount)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetRecoveryCodes(ctx, userID, hashes); err != nil {
		return nil, err
	}
	return plain, nil
}

// CompleteTOTPLogin 用挑战令牌 + 动态码 / 恢复码换取正式会话。
// 挑战一次性消费：拿不到挑战就没有登录，避免绕过第二因子。
func (s *Service) CompleteTOTPLogin(ctx context.Context, challenge, code string, input LoginInput) (string, User, error) {
	// 密码那一步已经过了，这里是真正签发会话的一步：人机验证只在这里要一次。
	if err := s.human.Require(ctx, input.Captcha, input.IPAddress); err != nil {
		return "", User{}, err
	}
	userID, err := s.sessions.GetTOTPChallenge(ctx, challenge)
	if err != nil {
		return "", User{}, ErrUnauthorized
	}
	allowed, err := s.limiter.Allow(ctx, "totp:"+challenge+"|"+input.IPAddress)
	if err != nil {
		return "", User{}, ErrUnauthorized
	}
	if !allowed {
		return "", User{}, ErrRateLimited
	}
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return "", User{}, ErrUnauthorized
	}
	_, secret, err := s.repo.TOTPByAccount(ctx, user.Email)
	if err != nil || secret == "" {
		return "", User{}, ErrTOTPDisabled
	}
	// 验证码输错不消费挑战，允许原地重试；只有成功时才原子取出并作废。
	finish := func() (string, User, error) {
		consumed, err := s.sessions.ConsumeTOTPChallenge(ctx, challenge)
		if err != nil || consumed != userID {
			return "", User{}, ErrUnauthorized
		}
		token, err := s.issueSession(ctx, user, input)
		return token, user, err
	}
	code = strings.TrimSpace(code)
	if totp.Validate(secret, code, time.Now()) {
		return finish()
	}
	// 恢复码只接受 16 字符的 Base32 串，不与 6 位动态码混淆。
	if len(code) > 0 && len(code) <= recoveryMaxLen {
		hashes, err := s.repo.TOTPHashes(ctx, userID)
		if err == nil {
			remaining, matched := totp.MatchRecoveryCode(hashes, code)
			if matched {
				if err := s.repo.SetRecoveryCodes(ctx, userID, remaining); err != nil {
					return "", User{}, err
				}
				return finish()
			}
		}
	}
	return "", User{}, ErrTOTPInvalid
}
