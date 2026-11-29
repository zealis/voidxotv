package settings

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/yejie/voidxotv/internal/modules/auth"
	"github.com/yejie/voidxotv/internal/modules/spam"
	"github.com/yejie/voidxotv/internal/platform/captcha"
	"github.com/yejie/voidxotv/internal/platform/httpserver"
	"github.com/yejie/voidxotv/internal/platform/httpx"
	"github.com/yejie/voidxotv/internal/platform/imageproc"
	"github.com/yejie/voidxotv/internal/platform/ratelimit"
)

// 头像限制 2 MiB：这是列表密度最高的图片，原图过大没有意义。
const maxAvatarBytes = 2 << 20

// 背景图上限 4 MiB：hero 是横向大图，给得比头像宽一点，但仍在转码后压到 1920 内。
const maxBackgroundBytes = 4 << 20

// backgroundPresets 是预设背景的张数，对应前端 /backgrounds/bj-1..5.webp。
const backgroundPresets = 5

var (
	ErrBadBackground = errors.New("背景仅支持 PNG / JPEG / WebP，且不超过 4 MiB")
	ErrBadAvatar     = errors.New("头像仅支持 PNG / JPEG / WebP，且不超过 2 MiB")
	ErrStorageDown   = errors.New("对象存储暂不可用，请稍后再试")
)

type ImageStore interface {
	PutBytes(ctx context.Context, key string, data []byte, contentType, cacheControl string) error
	Remove(ctx context.Context, key string) error
	MediaURL(ctx context.Context, key string) (string, error)
}

type Handler struct {
	repo *Repository
	auth *auth.Handler
	log  *slog.Logger
	// 头像走对象存储；S3 在 cmd/api 里是可选启动的，用 setter 注入。
	store ImageStore
	// 会话存储用于改密后吊销全部会话；用 setter 注入避免构造函数扩散。
	sessions *auth.SessionStore
	// rate 是写接口限流（头像 / 资料），未注入时不限制。
	rate *ratelimit.Limiter
	// human 是改密等未认证入口的人机验证；未注入时放行。
	human *captcha.Service
}

// SetCaptcha 注入人机验证服务。
func (h *Handler) SetCaptcha(service *captcha.Service) { h.human = service }

func NewHandler(repo *Repository, authHandler *auth.Handler, log *slog.Logger) *Handler {
	return &Handler{repo: repo, auth: authHandler, log: log}
}

// SetImageStore 注入对象存储；未注入时头像接口返回 503，其余资料功能不受影响。
func (h *Handler) SetImageStore(store ImageStore) { h.store = store }

// SetSessions 注入会话存储；未注入时改密仍生效，只是不吊销其他会话（仅测试环境）。
func (h *Handler) SetSessions(store *auth.SessionStore) { h.sessions = store }

// SetRateLimiter 注入写接口限流器。
func (h *Handler) SetRateLimiter(limiter *ratelimit.Limiter) { h.rate = limiter }

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/me/settings", h.auth.RequireAuth(http.HandlerFunc(h.getSettings)))
	// 顺序固定为「先鉴权再校验 CSRF」：RequireCSRF 依赖上下文里的 principal。
	mux.Handle("PATCH /api/v1/me/settings",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.patchSettings))))
	mux.Handle("GET /api/v1/me/profile", h.auth.RequireAuth(http.HandlerFunc(h.getProfile)))
	mux.Handle("PATCH /api/v1/me/profile",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.patchProfile))))
	mux.Handle("POST /api/v1/me/password",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.changePassword))))
	mux.Handle("POST /api/v1/me/avatar",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.uploadAvatar))))
	// 随机头像 6 选 1：预览走同源 /api/v1/avatar/preview，选中后在这里落库。
	mux.Handle("POST /api/v1/me/avatar/random",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.randomAvatar))))
	mux.Handle("DELETE /api/v1/me/avatar",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.deleteAvatar))))
	// 个人主页背景：上传自定义图 / 清除自定义（回落到预设）。
	mux.Handle("POST /api/v1/me/background",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.uploadBackground))))
	mux.Handle("DELETE /api/v1/me/background",
		h.auth.RequireAuth(h.auth.RequireCSRF(http.HandlerFunc(h.deleteBackground))))
}

func (h *Handler) getSettings(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	value, err := h.repo.Load(r.Context(), principal.UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, value)
}

func (h *Handler) patchSettings(w http.ResponseWriter, r *http.Request) {
	var patch Patch
	if err := httpserver.DecodeJSON(r, &patch); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := validatePatch(patch); err != nil {
		h.fail(w, r, err)
		return
	}
	principal, _ := auth.PrincipalFromContext(r.Context())
	value, err := h.repo.Update(r.Context(), principal.UserID, patch)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, value)
}

func (h *Handler) getProfile(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	profile, err := h.repo.Profile(r.Context(), principal.UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	profile.AvatarURL = h.avatarURL(r.Context(), profile.AvatarKey)
	profile.BackgroundURL = h.backgroundURL(r.Context(), profile.BackgroundKey)
	httpserver.JSON(w, http.StatusOK, profile)
}

func (h *Handler) patchProfile(w http.ResponseWriter, r *http.Request) {
	if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
		if !h.rate.Guard(w, r, "profile", "资料修改", principal.UserID, 20, 10*time.Minute) {
			return
		}
	}
	var request struct {
		DisplayName *string `json:"display_name"`
		Bio         *string `json:"bio"`
		// BackgroundPreset：1–5 选预设，0 回到默认渐变。传了它就不再需要昵称/简介。
		BackgroundPreset *int `json:"background_preset"`
	}
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.fail(w, r, err)
		return
	}
	if request.DisplayName != nil {
		value, err := normalizeDisplayName(*request.DisplayName)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		request.DisplayName = &value
	}
	if request.Bio != nil {
		value, err := normalizeBio(*request.Bio)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		request.Bio = &value
	}
	if request.BackgroundPreset != nil &&
		(*request.BackgroundPreset < 0 || *request.BackgroundPreset > backgroundPresets) {
		h.fail(w, r, fmt.Errorf("%w：背景预设超出范围", ErrInvalidInput))
		return
	}
	if request.DisplayName == nil && request.Bio == nil && request.BackgroundPreset == nil {
		h.fail(w, r, fmt.Errorf("%w：没有需要更新的字段", ErrInvalidInput))
		return
	}
	fields := make([]spam.Field, 0, 2)
	if request.DisplayName != nil {
		fields = append(fields, spam.Field{Label: "昵称", Value: *request.DisplayName})
	}
	if request.Bio != nil {
		fields = append(fields, spam.Field{Label: "个人简介", Value: *request.Bio})
	}
	if spam.Guard(w, r, fields...) {
		return
	}
	principal, _ := auth.PrincipalFromContext(r.Context())
	ctx := r.Context()
	var profile Profile
	var err error
	if request.DisplayName == nil && request.Bio == nil {
		// 只改背景：这一步会把自定义图清掉（选预设即代表不用自定义）。
		var oldKey string
		oldKey, profile, err = h.repo.SwapBackgroundKey(ctx, principal.UserID, "", request.BackgroundPreset)
		if err == nil {
			h.removeImage(ctx, oldKey)
		}
	} else if request.BackgroundPreset != nil {
		var oldKey string
		var next Profile
		oldKey, next, err = h.repo.UpdateProfileAndBackgroundPreset(ctx, principal.UserID,
			request.DisplayName, request.Bio, *request.BackgroundPreset)
		if err == nil {
			profile = next
			h.removeImage(ctx, oldKey)
		}
	} else {
		profile, err = h.repo.UpdateProfile(ctx, principal.UserID, request.DisplayName, request.Bio)
	}
	if err != nil {
		h.fail(w, r, err)
		return
	}
	profile.AvatarURL = h.avatarURL(ctx, profile.AvatarKey)
	profile.BackgroundURL = h.backgroundURL(ctx, profile.BackgroundKey)
	httpserver.JSON(w, http.StatusOK, profile)
}

// changePassword 是用户自助改密（§11.4）：改密成功后撤销该用户全部活跃会话，
// 所有已登录设备（含当前设备）回到登录页重新认证。
func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var request struct {
		CurrentPassword string          `json:"current_password"`
		NewPassword     string          `json:"new_password"`
		Captcha         captcha.Payload `json:"captcha"`
	}
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.fail(w, r, err)
		return
	}
	if err := h.human.Require(r.Context(), request.Captcha, httpx.ClientIP(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	principal, _ := auth.PrincipalFromContext(r.Context())
	hash, err := h.repo.PasswordHash(r.Context(), principal.UserID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	ok, err := auth.VerifyPassword(hash, request.CurrentPassword)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if !ok {
		h.fail(w, r, fmt.Errorf("%w：当前密码不正确", ErrInvalidInput))
		return
	}
	if err := validateNewPassword(request.NewPassword, request.CurrentPassword); err != nil {
		h.fail(w, r, err)
		return
	}
	next, err := auth.HashPassword(request.NewPassword)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	if err := h.repo.UpdatePassword(r.Context(), principal.UserID, next); err != nil {
		h.fail(w, r, err)
		return
	}
	if h.sessions != nil {
		// Redis 会话是有效性的事实来源；审计记录保留在 user_sessions 表。
		if err := h.sessions.RevokeAll(r.Context(), principal.UserID); err != nil {
			// 吊销失败不能让改密白做：密码已更新，记录告警人工排查。
			h.log.Error("revoke sessions after password change failed",
				"error", err, "user_id", principal.UserID)
		}
	}
	h.log.Info("user password changed", "user_id", principal.UserID)
	httpserver.JSON(w, http.StatusOK, map[string]bool{"ok": true, "sessions_revoked": h.sessions != nil})
}

// ── 校验 ─────────────────────────────────────────────────────

func validatePatch(patch Patch) error {
	for name, value := range map[string]*int{
		"免打扰开始时间": patch.QuietStart,
		"免打扰结束时间": patch.QuietEnd,
	} {
		if value != nil && (*value < 0 || *value > 1439) {
			return fmt.Errorf("%w：%s必须在 0–1439 分钟之间", ErrInvalidInput, name)
		}
	}
	if patch.DefaultVisibility != nil && !ValidVisibility(*patch.DefaultVisibility) {
		return fmt.Errorf("%w：默认可见性只能是 public / friends / private", ErrInvalidInput)
	}
	if patch.Theme != nil && !ValidTheme(*patch.Theme) {
		return fmt.Errorf("%w：主题只能是 system / light / dark", ErrInvalidInput)
	}
	return nil
}

func normalizeDisplayName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if n := utf8.RuneCountInString(value); n == 0 || n > 24 {
		return "", fmt.Errorf("%w：昵称需为 1–24 个字符", ErrInvalidInput)
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%w：昵称不能包含控制字符", ErrInvalidInput)
		}
	}
	return value, nil
}

func normalizeBio(value string) (string, error) {
	value = strings.TrimSpace(value)
	if utf8.RuneCountInString(value) > 120 {
		return "", fmt.Errorf("%w：简介不能超过 120 个字符", ErrInvalidInput)
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' {
			return "", fmt.Errorf("%w：简介不能包含控制字符", ErrInvalidInput)
		}
	}
	return value, nil
}

func validateNewPassword(next, current string) error {
	if len(next) < 8 || len(next) > 72 {
		return fmt.Errorf("%w：新密码需为 8–72 个字符", ErrInvalidInput)
	}
	if strings.ContainsAny(next, " \t\r\n") {
		return fmt.Errorf("%w：新密码不能包含空白字符", ErrInvalidInput)
	}
	if next == current {
		return fmt.Errorf("%w：新密码不能与当前密码相同", ErrInvalidInput)
	}
	return nil
}

// avatarFormat 用魔数判定真实类型：客户端传的 Content-Type 不可信。
func avatarFormat(contentType string) (ext, mime string, ok bool) {
	switch contentType {
	case "image/png":
		return "png", "image/png", true
	case "image/jpeg":
		return "jpg", "image/jpeg", true
	case "image/webp":
		return "webp", "image/webp", true
	}
	return "", "", false
}

func (h *Handler) backgroundURL(ctx context.Context, key string) string {
	if key == "" || h.store == nil {
		return ""
	}
	url, err := h.store.MediaURL(ctx, key)
	if err != nil {
		return ""
	}
	return url
}

func (h *Handler) avatarURL(ctx context.Context, key string) string {
	if key == "" || h.store == nil {
		return ""
	}
	url, err := h.store.MediaURL(ctx, key)
	if err != nil {
		return ""
	}
	return url
}

// POST /api/v1/me/avatar —— multipart/form-data，字段名 image。
func (h *Handler) uploadAvatar(w http.ResponseWriter, r *http.Request) {
	if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
		if !h.rate.Guard(w, r, "avatar", "头像上传", principal.UserID, 10, 10*time.Minute) {
			return
		}
	}
	if h.store == nil {
		h.fail(w, r, ErrStorageDown)
		return
	}
	principal, _ := auth.PrincipalFromContext(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, maxAvatarBytes+(1<<20))
	if err := r.ParseMultipartForm(maxAvatarBytes); err != nil {
		h.fail(w, r, ErrBadAvatar)
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		h.fail(w, r, ErrBadAvatar)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxAvatarBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxAvatarBytes {
		h.fail(w, r, ErrBadAvatar)
		return
	}
	// 魔数先挡一道：只收 png / jpeg / webp，text 等杂项直接拒，转码阶段再细化校验。
	if _, _, ok := avatarFormat(http.DetectContentType(data)); !ok {
		h.fail(w, r, ErrBadAvatar)
		return
	}
	// 头像一律转成长边 ≤512 的 WebP 且只存这一份（§11.2）：展示位最大 96px×2，
	// 原图直存浪费带宽；解码失败的文件直接拒收，不写对象存储。
	data, resized, err := toWebPAvatar(data)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	ctx := r.Context()
	// 版本化键：覆盖头像后旧图不会被 CDN 缓存命中。
	key := fmt.Sprintf("avatars/%d/%d.webp", principal.UserID, time.Now().UnixNano())
	if err := h.store.PutBytes(ctx, key, data, "image/webp", "public, max-age=31536000, immutable"); err != nil {
		h.log.Warn("settings: put avatar", "error", err)
		h.fail(w, r, ErrStorageDown)
		return
	}
	oldKey, err := h.repo.SwapAvatarKey(ctx, principal.UserID, key)
	if err != nil {
		h.removeImage(ctx, key)
		h.fail(w, r, err)
		return
	}
	h.removeImage(ctx, oldKey)
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"avatar_url": h.avatarURL(ctx, key), "resized": resized,
	})
}

// DELETE /api/v1/me/avatar —— 清空头像，前端回落到占位图。
func (h *Handler) deleteAvatar(w http.ResponseWriter, r *http.Request) {
	if !h.auth.RequireStepUp(w, r) {
		return
	}
	principal, _ := auth.PrincipalFromContext(r.Context())
	ctx := r.Context()
	oldKey, err := h.repo.SwapAvatarKey(ctx, principal.UserID, "")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.removeImage(ctx, oldKey)
	httpserver.JSON(w, http.StatusOK, map[string]any{"avatar_url": ""})
}

// POST /api/v1/me/background —— multipart/form-data，字段名 image。
// 转成长边 ≤1920 的 WebP，只存这一份（和头像同口径：不留原图）。
func (h *Handler) uploadBackground(w http.ResponseWriter, r *http.Request) {
	if principal, ok := auth.PrincipalFromContext(r.Context()); ok {
		if !h.rate.Guard(w, r, "background", "背景上传", principal.UserID, 10, 10*time.Minute) {
			return
		}
	}
	if h.store == nil {
		h.fail(w, r, ErrStorageDown)
		return
	}
	principal, _ := auth.PrincipalFromContext(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, maxBackgroundBytes+(1<<20))
	if err := r.ParseMultipartForm(maxBackgroundBytes); err != nil {
		h.fail(w, r, ErrBadBackground)
		return
	}
	file, _, err := r.FormFile("image")
	if err != nil {
		h.fail(w, r, ErrBadBackground)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBackgroundBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxBackgroundBytes {
		h.fail(w, r, ErrBadBackground)
		return
	}
	if _, _, ok := avatarFormat(http.DetectContentType(data)); !ok {
		h.fail(w, r, ErrBadBackground)
		return
	}
	out, ok := imageproc.MakeBackground(data)
	if !ok {
		h.fail(w, r, ErrBadBackground)
		return
	}
	ctx := r.Context()
	key := fmt.Sprintf("backgrounds/%d/%d.webp", principal.UserID, time.Now().UnixNano())
	if err := h.store.PutBytes(ctx, key, out, "image/webp", "public, max-age=31536000, immutable"); err != nil {
		h.log.Warn("settings: put background", "error", err)
		h.fail(w, r, ErrStorageDown)
		return
	}
	oldKey, _, err := h.repo.SwapBackgroundKey(ctx, principal.UserID, key, nil)
	if err != nil {
		h.removeImage(ctx, key)
		h.fail(w, r, err)
		return
	}
	h.removeImage(ctx, oldKey)
	httpserver.JSON(w, http.StatusOK, map[string]any{"background_url": h.backgroundURL(ctx, key)})
}

// DELETE /api/v1/me/background —— 清掉自定义图，主页回落到预设背景。
func (h *Handler) deleteBackground(w http.ResponseWriter, r *http.Request) {
	principal, _ := auth.PrincipalFromContext(r.Context())
	ctx := r.Context()
	oldKey, _, err := h.repo.SwapBackgroundKey(ctx, principal.UserID, "", nil)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.removeImage(ctx, oldKey)
	httpserver.JSON(w, http.StatusOK, map[string]any{"background_url": ""})
}

func (h *Handler) removeImage(ctx context.Context, key string) {
	if key == "" {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err := h.repo.EnqueueImageDelete(cleanupCtx, key); err != nil {
		h.log.Warn("settings: enqueue stale image cleanup", "key", key, "error", err)
	}
	if h.store == nil {
		return
	}
	var removeErr error
	for attempt := 0; attempt < 3; attempt++ {
		if removeErr = h.store.Remove(cleanupCtx, key); removeErr == nil {
			break
		}
	}
	if removeErr == nil {
		if err := h.repo.MarkImageDeleteDone(cleanupCtx, key); err != nil {
			h.log.Warn("settings: mark image cleanup done", "key", key, "error", err)
		}
		return
	}
	h.log.Warn("settings: stale image cleanup deferred", "key", key, "error", removeErr)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	requestID := httpserver.RequestIDFromContext(r.Context())
	switch {
	case errors.Is(err, httpserver.ErrInvalidJSON):
		httpserver.Error(w, http.StatusBadRequest, "invalid_json", "请求体不合法", requestID)
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrBadAvatar), errors.Is(err, ErrBadBackground):
		httpserver.Error(w, http.StatusBadRequest, "invalid_input", err.Error(), requestID)
	case errors.Is(err, ErrStorageDown):
		httpserver.Error(w, http.StatusServiceUnavailable, "storage_unavailable", err.Error(), requestID)
	case errors.Is(err, pgx.ErrNoRows):
		httpserver.Error(w, http.StatusNotFound, "not_found", "账号不存在", requestID)
	case errors.Is(err, captcha.ErrRequired):
		httpserver.Error(w, http.StatusBadRequest, "captcha_required", "请先完成安全验证", requestID)
	case errors.Is(err, captcha.ErrInvalid):
		httpserver.Error(w, http.StatusBadRequest, "captcha_invalid", "安全验证未通过，请重试", requestID)
	default:
		h.log.Error("settings failed", "error", err, "path", r.URL.Path)
		httpserver.Error(w, http.StatusInternalServerError, "internal_error", "操作失败", requestID)
	}
}
