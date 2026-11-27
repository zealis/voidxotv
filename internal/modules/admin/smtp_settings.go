package admin

// SMTP 配置的后台读写入口（「功能开关」页）：DB 优先、env 兜底，
// 保存走 step-up 并写审计；发送侧在 Worker 进程，保存后靠 30 秒配置缓存生效。

import (
	"net/http"

	"github.com/yejie/voidxotv/internal/modules/email"
	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

// smtpConfigView 是后台回显的形状：密码不回显，只回是否已配置。
type smtpConfigView struct {
	Host        string `json:"host"`
	Port        int    `json:"port"`
	Username    string `json:"username"`
	PasswordSet bool   `json:"password_set"`
	From        string `json:"from"`
	Source      string `json:"source"`
	Configured  bool   `json:"configured"`
}

func (h *Handler) smtpConfig(w http.ResponseWriter, r *http.Request) {
	exists, err := email.SMTPSettingsExist(r.Context(), h.repo.DB())
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	cfg, err := email.LoadSMTPSettings(r.Context(), h.repo.DB(), h.cfg)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	source := "env"
	if exists {
		source = "admin"
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"config": smtpConfigView{
		Host: cfg.Host, Port: cfg.Port, Username: cfg.Username,
		PasswordSet: cfg.Password != "", From: cfg.From,
		Source: source, Configured: cfg.Configured(),
	}})
}

type smtpConfigRequest struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
}

func (h *Handler) updateSMTPConfig(w http.ResponseWriter, r *http.Request) {
	if !h.requireStepUp(w, r) {
		return
	}
	var request smtpConfigRequest
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		httpserver.Error(w, http.StatusBadRequest, "invalid_json", "请求体不合法",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	adminID := int64(0)
	if principal, ok := principalFrom(r.Context()); ok {
		adminID = principal.AdminID
	}
	cfg, err := email.SaveSMTPSettings(r.Context(), h.repo.DB(), adminID,
		request.Host, request.Port, request.Username, request.Password, request.From)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	h.audit(r, "settings.smtp", "system_setting", "smtp",
		map[string]any{"configured": false},
		map[string]any{"configured": cfg.Configured(), "host": cfg.Host, "port": cfg.Port})
	httpserver.JSON(w, http.StatusOK, map[string]any{"config": smtpConfigView{
		Host: cfg.Host, Port: cfg.Port, Username: cfg.Username,
		PasswordSet: cfg.Password != "", From: cfg.From,
		Source: "admin", Configured: cfg.Configured(),
	}})
}
