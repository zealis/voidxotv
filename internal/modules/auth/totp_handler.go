package auth

import (
	"errors"
	"net/http"

	"github.com/yejie/voidxotv/internal/platform/captcha"
	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

// verifyTOTPLogin 是登录第二步：一次性挑战 + 动态码 / 恢复码 → 正式会话。
func (h *Handler) verifyTOTPLogin(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Challenge string          `json:"challenge"`
		Code      string          `json:"code"`
		DeviceID  string          `json:"device_id"`
		Captcha   captcha.Payload `json:"captcha"`
	}
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	token, user, err := h.svc.CompleteTOTPLogin(r.Context(), request.Challenge, request.Code, LoginInput{
		DeviceID:  request.DeviceID,
		IPAddress: clientIP(r),
		UserAgent: r.UserAgent(),
		Captcha:   request.Captcha,
	})
	if err != nil {
		h.writeTOTPError(w, r, err)
		return
	}
	setSessionCookie(w, h, token)
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"id": user.ID, "handle": user.Handle, "role": user.Role,
	})
}

func (h *Handler) totpState(w http.ResponseWriter, r *http.Request) {
	principal, _ := PrincipalFromContext(r.Context())
	state, err := h.svc.TOTPStatus(r.Context(), principal.UserID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"enabled": state.Enabled, "recovery_remaining": state.RecoveryRemaining,
	})
}

func (h *Handler) totpSetup(w http.ResponseWriter, r *http.Request) {
	principal, _ := PrincipalFromContext(r.Context())
	secret, uri, err := h.svc.StartTOTP(r.Context(), principal.UserID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"secret": secret, "otpauth_url": uri})
}

func (h *Handler) totpEnable(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Code string `json:"code"`
	}
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	principal, _ := PrincipalFromContext(r.Context())
	codes, err := h.svc.EnableTOTP(r.Context(), principal.UserID, request.Code)
	if err != nil {
		h.writeTOTPError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

// 关闭两步验证属于敏感操作：必须重新输入登录密码换 step-up 令牌。
func (h *Handler) totpDisable(w http.ResponseWriter, r *http.Request) {
	if !h.RequireStepUp(w, r) {
		return
	}
	principal, _ := PrincipalFromContext(r.Context())
	if err := h.svc.DisableTOTP(r.Context(), principal.UserID); err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"enabled": false})
}

// 重置恢复码同样是敏感操作：旧码立即作废，明文只回一次。
func (h *Handler) totpRecovery(w http.ResponseWriter, r *http.Request) {
	if !h.RequireStepUp(w, r) {
		return
	}
	principal, _ := PrincipalFromContext(r.Context())
	codes, err := h.svc.ResetRecoveryCodes(r.Context(), principal.UserID)
	if err != nil {
		h.writeTOTPError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"recovery_codes": codes})
}

func (h *Handler) writeTOTPError(w http.ResponseWriter, r *http.Request, err error) {
	code, message := "invalid_input", "验证码不正确"
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, ErrTOTPNotReady):
		code, message, status = "totp_not_ready", "请先重新获取密钥", http.StatusConflict
	case errors.Is(err, ErrTOTPDisabled):
		code, message = "totp_disabled", "该账号未开启两步验证"
	case errors.Is(err, ErrUnauthorized):
		code, message, status = "unauthorized", "验证已过期，请重新登录", http.StatusUnauthorized
	case errors.Is(err, ErrRateLimited):
		code, message, status = "rate_limited", "尝试次数过多，请稍后再试", http.StatusTooManyRequests
	case !errors.Is(err, ErrTOTPInvalid):
		h.writeError(w, r, err)
		return
	}
	httpserver.Error(w, status, code, message, httpserver.RequestIDFromContext(r.Context()))
}
