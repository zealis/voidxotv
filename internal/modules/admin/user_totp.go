package admin

// 用户两步验证的重置入口：用户丢失验证器 / 恢复码时的最后手段。

import (
	"net/http"
	"strconv"

	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

// resetUserTOTP 给丢失验证器的用户重置两步验证。管理员必须重新验证身份，
// 动作写审计；用户会收到一条「两步验证已重置」的系统通知。
func (h *Handler) resetUserTOTP(w http.ResponseWriter, r *http.Request) {
	if !h.requireStepUp(w, r) {
		return
	}
	userID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || userID <= 0 {
		httpserver.Error(w, http.StatusBadRequest, "invalid_input", "用户编号不合法",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	if err := h.repo.ResetUserTOTP(r.Context(), userID); err != nil {
		h.writeError(w, r, err)
		return
	}
	h.audit(r, "user.reset_totp", "user", userID, nil, map[string]any{"reset": true})
	httpserver.JSON(w, http.StatusOK, map[string]any{"status": "reset"})
}
