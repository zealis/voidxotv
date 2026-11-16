package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/yejie/voidxotv/internal/platform/captcha"
	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

func (h *Handler) writePasskeyError(w http.ResponseWriter, r *http.Request, err error) {
	code, message, status := "invalid_input", "通行密钥验证失败", http.StatusBadRequest
	switch {
	case errors.Is(err, ErrPasskeyDisabled):
		code, message, status = "passkey_unavailable", "通行密钥暂不可用", http.StatusServiceUnavailable
	case errors.Is(err, ErrPasskeyNotRegistered):
		code, message, status = "passkey_not_registered",
			"还没有绑定通行密钥，请用密码登录后在设置里添加", http.StatusBadRequest
	case errors.Is(err, ErrPasskeyNotFound):
		code, message, status = "not_found", "通行密钥不存在", http.StatusNotFound
	case errors.Is(err, ErrUserNotFound):
		code, message, status = "not_found", "账号不存在", http.StatusNotFound
	case errors.Is(err, ErrUnauthorized):
		code, message, status = "unauthorized", "验证已过期，请重试", http.StatusUnauthorized
	case errors.Is(err, ErrRateLimited):
		code, message, status = "rate_limited", "尝试次数过多，请稍后再试", http.StatusTooManyRequests
	case !errors.Is(err, ErrPasskeyInvalid):
		h.writeError(w, r, err)
		return
	}
	httpserver.Error(w, status, code, message, httpserver.RequestIDFromContext(r.Context()))
}

// passkeyResponse 只把浏览器返回的凭证对象原样交给 WebAuthn 库校验。
type passkeyResponse struct {
	Token    string          `json:"token"`
	Response json.RawMessage `json:"response"`
}

// passkeyAvailable 公开探针：站点还没有任何前台凭证时，登录页不显示通行密钥入口。
func (h *Handler) passkeyAvailable(w http.ResponseWriter, r *http.Request) {
	registered := false
	if h.svc.passkey != nil {
		registered = h.svc.repo.AnyPasskey(r.Context())
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"registered": registered})
}

func (h *Handler) passkeyRegisterBegin(w http.ResponseWriter, r *http.Request) {
	// begin 不校验 step-up：create() 必须在点击手势里调用，先弹确认框会让
	// Safari 拒绝验证器。真正落库的 finish 要求 step-up，没有令牌存不进去。
	principal, _ := PrincipalFromContext(r.Context())
	creation, token, err := h.svc.BeginPasskeyRegister(r.Context(), principal.UserID)
	if err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"challenge_token": token, "public_key": creation.Response,
	})
}

func (h *Handler) passkeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	if !h.RequireStepUp(w, r) {
		return
	}
	var request passkeyResponse
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	principal, _ := PrincipalFromContext(r.Context())
	view, err := h.svc.FinishPasskeyRegister(r.Context(), principal.UserID,
		request.Token, request.Response)
	if err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusCreated, map[string]any{"passkey": view})
}

func (h *Handler) passkeyList(w http.ResponseWriter, r *http.Request) {
	principal, _ := PrincipalFromContext(r.Context())
	items, err := h.svc.repo.ListPasskeys(r.Context(), principal.UserID)
	if err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) passkeyRename(w http.ResponseWriter, r *http.Request) {
	if !h.RequireStepUp(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpserver.Error(w, http.StatusBadRequest, "invalid_id", "通行密钥编号不合法",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	var request struct {
		Name string `json:"name"`
	}
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	name := strings.TrimSpace(request.Name)
	if name == "" || len(name) > 40 {
		httpserver.Error(w, http.StatusBadRequest, "invalid_input", "名称需为 1–40 个字符",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	principal, _ := PrincipalFromContext(r.Context())
	if err := h.svc.repo.RenamePasskey(r.Context(), principal.UserID, id, name); err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"id": id, "name": name})
}

func (h *Handler) passkeyDelete(w http.ResponseWriter, r *http.Request) {
	if !h.RequireStepUp(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpserver.Error(w, http.StatusBadRequest, "invalid_id", "通行密钥编号不合法",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	principal, _ := PrincipalFromContext(r.Context())
	if err := h.svc.repo.DeletePasskey(r.Context(), principal.UserID, id); err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"status": "deleted"})
}

func (h *Handler) passkeyLoginBegin(w http.ResponseWriter, r *http.Request) {
	// 这个接口原来是无 body 的 POST；启用人机验证后前端会补一个 {captcha:{...}}。
	var request struct {
		Captcha captcha.Payload `json:"captcha"`
	}
	if r.ContentLength > 0 {
		if err := httpserver.DecodeJSON(r, &request); err != nil {
			h.writeError(w, r, err)
			return
		}
	}
	assertion, token, err := h.svc.BeginPasskeyLogin(r.Context(), request.Captcha, clientIP(r))
	if err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"challenge_token": token, "public_key": assertion.Response,
	})
}

func (h *Handler) passkeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	var request passkeyResponse
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	token, user, err := h.svc.FinishPasskeyLogin(r.Context(), request.Token, request.Response, LoginInput{
		DeviceID:  "web-passkey",
		IPAddress: clientIP(r),
		UserAgent: r.UserAgent(),
	})
	if err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	setSessionCookie(w, h, token)
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"id": user.ID, "handle": user.Handle, "role": user.Role,
	})
}

func (h *Handler) passkeyStepUpBegin(w http.ResponseWriter, r *http.Request) {
	assertion, token, err := h.svc.BeginPasskeyStepUp(r.Context())
	if err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"challenge_token": token, "public_key": assertion.Response,
	})
}

func (h *Handler) passkeyStepUpFinish(w http.ResponseWriter, r *http.Request) {
	var request passkeyResponse
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	_, token, err := h.svc.FinishPasskeyStepUp(r.Context(), request.Token, request.Response)
	if err != nil {
		h.writePasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"token": token, "expires_in": int((5 * time.Minute).Seconds()),
	})
}
