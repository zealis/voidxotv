package admin

import (
	"net/http"

	"github.com/yejie/voidxotv/internal/platform/captcha"
	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

// 人机验证（功能开关页）：登录 / 注册 / 找回密码 / 改密 / 通行密钥登录前的验证。
// secret 只写不读，接口只回「是否已配置」。

func (h *Handler) captchaConfig(w http.ResponseWriter, r *http.Request) {
	// 配置页读库，不读 Service 的 30 秒缓存：这里要显示真正落库的值。
	cfg, err := captcha.LoadConfig(r.Context(), h.repo.db)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"config": cfg.AdminView()})
}

func (h *Handler) updateCaptchaConfig(w http.ResponseWriter, r *http.Request) {
	// 保存配置本身就是敏感操作：切错服务商会让全站登录失败。
	if !h.requireStepUp(w, r) {
		return
	}
	var request struct {
		Provider  string `json:"provider"`
		SiteKey   string `json:"site_key"`
		SecretKey string `json:"secret_key"`
	}
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	provider := captcha.Provider(request.Provider)
	principal, _ := principalFrom(r.Context())
	before, err := captcha.LoadConfig(r.Context(), h.repo.db)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	after, err := captcha.SaveConfig(r.Context(), h.repo.db, principal.AdminID,
		provider, request.SiteKey, request.SecretKey)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	if h.captcha != nil {
		h.captcha.Invalidate()
	}
	h.audit(r, "settings.captcha", "system_setting", "captcha",
		map[string]any{"provider": string(before.Provider), "enabled": before.Enabled()},
		map[string]any{"provider": string(after.Provider), "enabled": after.Enabled()})
	httpserver.JSON(w, http.StatusOK, map[string]any{"config": after.AdminView()})
}
