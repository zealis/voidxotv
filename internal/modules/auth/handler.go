package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/yejie/voidxotv/internal/platform/avatar"
	"github.com/yejie/voidxotv/internal/platform/captcha"
	"github.com/yejie/voidxotv/internal/platform/config"
	"github.com/yejie/voidxotv/internal/platform/httpserver"
	"github.com/yejie/voidxotv/internal/platform/httpx"
)

const (
	sessionCookieDev  = "yj_session"
	sessionCookieProd = "__Host-session"
	csrfHeader        = "X-CSRF-Token"
)

// Handler exposes the auth endpoints and the two request middlewares.
type Handler struct {
	svc *Service
	cfg config.Config
	log *slog.Logger
	// verification 管找回密码的验证码 / 频控 / 图形验证码；用 setter 注入。
	verification *VerificationStore
	// defaultAvatar 给新用户异步分配一张随机头像；S3 不可用时为 nil，注册照常可用。
	defaultAvatar *DefaultAvatar
}

// SetVerificationStore 注入验证码存储；未注入时找回密码接口返回 503。
func (h *Handler) SetVerificationStore(store *VerificationStore) { h.verification = store }

// SetDefaultAvatar 注入默认头像分配器（需要对象存储，由组装层注入）。
func (h *Handler) SetDefaultAvatar(avatar *DefaultAvatar) { h.defaultAvatar = avatar }

func NewHandler(svc *Service, cfg config.Config, log *slog.Logger) *Handler {
	return &Handler{svc: svc, cfg: cfg, log: log}
}

func (h *Handler) cookieName() string {
	if h.cfg.CookieSecure {
		return sessionCookieProd
	}
	return sessionCookieDev
}

// RegisterRoutes wires all auth endpoints under /api/v1.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", h.register)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	// 登录页探针：站点还没有前台通行密钥时不展示入口。
	mux.HandleFunc("GET /api/v1/auth/passkey/available", h.passkeyAvailable)
	// 两步验证：密码正确先拿一次性挑战，动态码 / 恢复码通过后才发会话 Cookie。
	mux.HandleFunc("POST /api/v1/auth/totp/verify", h.verifyTOTPLogin)
	// 通行密钥：可发现凭证一键登录，也可在敏感操作中代替密码 step-up。
	mux.Handle("POST /api/v1/auth/passkey/register/begin",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.passkeyRegisterBegin))))
	mux.Handle("POST /api/v1/auth/passkey/register/finish",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.passkeyRegisterFinish))))
	mux.Handle("GET /api/v1/auth/passkey/list", h.RequireAuth(http.HandlerFunc(h.passkeyList)))
	mux.Handle("POST /api/v1/auth/passkey/{id}/rename",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.passkeyRename))))
	mux.Handle("DELETE /api/v1/auth/passkey/{id}",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.passkeyDelete))))
	mux.HandleFunc("POST /api/v1/auth/passkey/login/begin", h.passkeyLoginBegin)
	mux.HandleFunc("POST /api/v1/auth/passkey/login/finish", h.passkeyLoginFinish)
	mux.Handle("POST /api/v1/auth/passkey/step-up/begin",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.passkeyStepUpBegin))))
	mux.Handle("POST /api/v1/auth/passkey/step-up/finish",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.passkeyStepUpFinish))))
	mux.Handle("GET /api/v1/me/totp", h.RequireAuth(http.HandlerFunc(h.totpState)))
	mux.Handle("POST /api/v1/me/totp/setup",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.totpSetup))))
	mux.Handle("POST /api/v1/me/totp/enable",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.totpEnable))))
	mux.Handle("POST /api/v1/me/totp/disable",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.totpDisable))))
	mux.Handle("POST /api/v1/me/totp/recovery",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.totpRecovery))))
	mux.Handle("POST /api/v1/auth/logout", h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.logout))))
	// 登录设备管理：列出活跃会话；退出其他设备要求 step-up（通行密钥 / 两步验证 / 密码链）。
	mux.Handle("GET /api/v1/auth/sessions", h.RequireAuth(http.HandlerFunc(h.sessionList)))
	mux.Handle("DELETE /api/v1/auth/sessions/{hash}",
		h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.sessionRevoke))))
	mux.Handle("GET /api/v1/auth/me", h.RequireAuth(http.HandlerFunc(h.me)))
	mux.Handle("GET /api/v1/auth/csrf", h.RequireAuth(http.HandlerFunc(h.csrf)))
	// 敏感操作二次确认：重新输入密码换 5 分钟令牌，删除类接口要求带上。
	mux.Handle("POST /api/v1/auth/step-up", h.RequireAuth(h.RequireCSRF(http.HandlerFunc(h.stepUp))))
	// 找回密码（§11.7）：公开端点，频控在处理器内做。
	mux.HandleFunc("GET /api/v1/auth/captcha", h.captcha)
	// 人机验证的公开配置（provider + site key），登录页据此决定是否弹窗。
	mux.HandleFunc("GET /api/v1/auth/captcha/config", h.captchaConfig)
	mux.HandleFunc("POST /api/v1/auth/password/reset-request", h.resetRequestCode)
	mux.HandleFunc("POST /api/v1/auth/password/reset", h.resetConfirmHandler)
	// 随机头像预览代理：前端 CSP 只允许 'self' 与自有媒体源，不能直接 <img> 外链
	// dicebear.com；这里按 seed 同源回一张 PNG，选中后才由写入接口落库。
	mux.HandleFunc("GET /api/v1/avatar/preview", h.avatarPreview)
}

// avatarPreview 是只读的图片代理，只接受本系统生成的 12 字节 hex seed。
func (h *Handler) avatarPreview(w http.ResponseWriter, r *http.Request) {
	seed := r.URL.Query().Get("seed")
	if !avatar.ValidSeed(seed) {
		http.Error(w, "invalid seed", http.StatusBadRequest)
		return
	}
	data, err := avatar.FetchPNG(r.Context(), seed)
	if err != nil {
		h.log.Warn("avatar preview failed", "error", err)
		http.Error(w, "avatar unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", avatar.CacheHeader)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// requireCaptcha 给未认证入口统一过一次人机验证；未启用时直接放行。
func (h *Handler) requireCaptcha(w http.ResponseWriter, r *http.Request, payload captcha.Payload) bool {
	if err := h.svc.human.Require(r.Context(), payload, clientIP(r)); err != nil {
		h.writeError(w, r, err)
		return false
	}
	return true
}

// captchaConfig 是公开探针：前端据此决定点击按钮后要不要弹「安全验证」。
// 只下发 provider 与 site key，secret 永不出服务端。
func (h *Handler) captchaConfig(w http.ResponseWriter, r *http.Request) {
	cfg := h.svc.human.Current(r.Context())
	httpserver.JSON(w, http.StatusOK, cfg.Public())
}

// registerRequest 只收邮箱与密码：夜街号与默认昵称由服务端生成。
type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	// Captcha 是「安全验证」弹窗拿到的结果；未启用人机验证时可以为空。
	Captcha captcha.Payload `json:"captcha"`
}

func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	user, err := h.svc.Register(r.Context(), RegisterInput{
		Email: request.Email, Password: request.Password,
		IPAddress: clientIP(r), Captcha: request.Captcha,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	// 异步分配默认头像：不阻塞注册响应，也不把外部图片服务的可用性绑到注册链路上。
	// 用独立的 context + 超时，避免请求结束后 r.Context() 被取消导致任务半途而废。
	if h.defaultAvatar != nil {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), AssignTTL)
			defer cancel()
			h.defaultAvatar.Assign(ctx, user.ID, user.Handle)
		}()
	}
	httpserver.JSON(w, http.StatusCreated, map[string]any{
		"id": user.ID, "handle": user.Handle, "role": user.Role,
	})
}

type loginRequest struct {
	Email    string          `json:"email"`
	Account  string          `json:"account"`
	Handle   string          `json:"handle"` // 旧字段：前台已不再发送，保留给 curl / 既有脚本
	Password string          `json:"password"`
	DeviceID string          `json:"device_id"`
	Captcha  captcha.Payload `json:"captcha"`
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	account := request.Email
	if account == "" {
		account = request.Account
	}
	if account == "" {
		account = request.Handle
	}
	result, err := h.svc.Login(r.Context(), LoginInput{
		Account:   account,
		Password:  request.Password,
		DeviceID:  request.DeviceID,
		IPAddress: clientIP(r),
		UserAgent: r.UserAgent(),
		Captcha:   request.Captcha,
	})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	// 已开启两步验证：密码正确也只发一次性挑战，不发会话 Cookie。
	if result.Challenge != "" {
		httpserver.JSON(w, http.StatusOK, map[string]any{
			"totp_required": true, "challenge": result.Challenge,
		})
		return
	}
	user := result.User
	setSessionCookie(w, h, result.Token)
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"id": user.ID, "handle": user.Handle, "role": user.Role,
	})
}

// setSessionCookie 是普通登录与两步验证登录共用的 Cookie 出口，安全属性只有这一处。
func setSessionCookie(w http.ResponseWriter, h *Handler, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.cookieName(),
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
		Expires:  time.Now().UTC().Add(h.cfg.SessionAbsoluteTTL),
		MaxAge:   int(h.cfg.SessionAbsoluteTTL.Seconds()),
	})
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	principal, _ := PrincipalFromContext(r.Context())
	if err := h.svc.Logout(r.Context(), principal); err != nil {
		h.writeError(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: h.cookieName(), Value: "", Path: "/", HttpOnly: true,
		Secure: h.cfg.CookieSecure, SameSite: http.SameSiteStrictMode, MaxAge: -1,
	})
	httpserver.JSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

// sessionHashPattern 校验设备管理吊销句柄：必须是 64 位 hex（令牌哈希）。
var sessionHashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// sessionList 登录设备管理列表：活跃会话 + 审计补充（IP / UA 归纳为设备与浏览器）。
func (h *Handler) sessionList(w http.ResponseWriter, r *http.Request) {
	principal, _ := PrincipalFromContext(r.Context())
	sessions, err := h.svc.Sessions(r.Context(), principal)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, sessions)
}

// sessionRevoke 退出其他登录设备：要求 step-up 确认（通行密钥 / 两步验证 / 密码链），
// 且拒绝吊销当前会话——当前设备走「退出登录」。
func (h *Handler) sessionRevoke(w http.ResponseWriter, r *http.Request) {
	if !h.RequireStepUp(w, r) {
		return
	}
	hash := r.PathValue("hash")
	if !sessionHashPattern.MatchString(hash) {
		httpserver.Error(w, http.StatusBadRequest, "invalid_id", "会话标识不合法",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	principal, _ := PrincipalFromContext(r.Context())
	if err := h.svc.RevokeSession(r.Context(), principal, hash); err != nil {
		switch {
		case errors.Is(err, ErrCurrentSession):
			httpserver.Error(w, http.StatusBadRequest, "current_session", "当前设备请在「退出登录」里操作",
				httpserver.RequestIDFromContext(r.Context()))
		case errors.Is(err, ErrSessionNotFound):
			httpserver.Error(w, http.StatusNotFound, "not_found", "会话不存在或已退出",
				httpserver.RequestIDFromContext(r.Context()))
		default:
			h.writeError(w, r, err)
		}
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	principal, _ := PrincipalFromContext(r.Context())
	// 前端据此在二次确认弹窗里提供「用通行密钥代替密码」入口。
	hasPasskey, err := h.svc.repo.HasPasskey(r.Context(), principal.UserID)
	if err != nil {
		hasPasskey = false
	}
	state, err := h.svc.repo.TOTPState(r.Context(), principal.UserID)
	if err != nil {
		state.Enabled = false
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"user_id": principal.UserID, "handle": principal.Handle,
		"roles": principal.Roles, "has_passkey": hasPasskey, "has_totp": state.Enabled,
	})
}

func (h *Handler) csrf(w http.ResponseWriter, r *http.Request) {
	principal, _ := PrincipalFromContext(r.Context())
	httpserver.JSON(w, http.StatusOK, map[string]string{"csrf_token": principal.CSRF})
}

// RequireAuth reads the session cookie, validates it in Redis and injects the principal.
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(h.cookieName())
		if err != nil || cookie.Value == "" {
			h.writeError(w, r, ErrUnauthorized)
			return
		}
		principal, err := h.svc.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			h.writeError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
	})
}

// OptionalPrincipal is used by public endpoints that personalize only for logged-in users.
func (h *Handler) OptionalPrincipal(r *http.Request) (Principal, bool) {
	cookie, err := r.Cookie(h.cookieName())
	if err != nil || cookie.Value == "" {
		return Principal{}, false
	}
	principal, err := h.svc.Authenticate(r.Context(), cookie.Value)
	if err != nil {
		return Principal{}, false
	}
	return principal, true
}

// RequireCSRF compares the header with the token stored in the active session.
func (h *Handler) RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, ok := PrincipalFromContext(r.Context())
		if !ok || principal.CSRF == "" {
			h.writeError(w, r, ErrUnauthorized)
			return
		}
		provided := r.Header.Get(csrfHeader)
		if subtle.ConstantTimeCompare([]byte(provided), []byte(principal.CSRF)) != 1 {
			httpserver.Error(w, http.StatusForbidden, "csrf_failed", "invalid csrf token",
				httpserver.RequestIDFromContext(r.Context()))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	code, message := "internal_error", "unexpected server error"
	switch {
	case errors.Is(err, ErrWeakPassword),
		errors.Is(err, ErrInvalidEmail), errors.Is(err, httpserver.ErrInvalidJSON):
		status, code, message = http.StatusBadRequest, "invalid_input", err.Error()
	case errors.Is(err, ErrUserExists):
		status, code, message = http.StatusConflict, "user_exists", "email already registered"
	case errors.Is(err, ErrInvalidCredentials):
		status, code, message = http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect"
	case errors.Is(err, ErrAccountDisabled):
		status, code, message = http.StatusForbidden, "account_disabled", "account is not active"
	case errors.Is(err, ErrRateLimited):
		status, code, message = http.StatusTooManyRequests, "rate_limited", "too many login attempts"
		w.Header().Set("Retry-After", "60")
	case errors.Is(err, ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "unauthorized", "authentication required"
	case errors.Is(err, captcha.ErrRequired):
		// 前端据此弹「安全验证」弹窗，通过后带 token 重试同一次提交。
		status, code, message = http.StatusBadRequest, "captcha_required", "请先完成安全验证"
	case errors.Is(err, captcha.ErrInvalid):
		status, code, message = http.StatusBadRequest, "captcha_invalid", "安全验证未通过，请重试"
	}
	if status == http.StatusInternalServerError {
		h.log.Error("auth error", "error", err, "path", r.URL.Path)
	}
	httpserver.Error(w, status, code, message, httpserver.RequestIDFromContext(r.Context()))
}

// clientIP 交给统一的 httpx.ClientIP：默认只认 TCP 对端，只有直连来自受信
// 代理网段时才采信 X-Forwarded-For 的最右一跳（§11.6）。
func clientIP(r *http.Request) string {
	return httpx.ClientIP(r)
}
