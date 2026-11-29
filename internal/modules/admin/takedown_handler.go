package admin

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

type scheduleTakedownRequest struct {
	UnpublishAt time.Time `json:"unpublish_at"`
	Reason      string    `json:"reason"`
}

func (h *Handler) scheduleTakedown(w http.ResponseWriter, r *http.Request) {
	if !h.requireStepUp(w, r) {
		return
	}
	contentID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || contentID <= 0 {
		h.writeError(w, r, ErrInvalidInput)
		return
	}
	var request scheduleTakedownRequest
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, ErrInvalidInput)
		return
	}
	principal, _ := principalFrom(r.Context())
	at, err := h.repo.ScheduleTakedown(r.Context(), contentID, principal.AdminID, request.UnpublishAt, request.Reason,
		AuditContext{Role: principal.Role, Action: "review.schedule_takedown", IP: auditIP(r), UserAgent: r.UserAgent()})
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"content_id": contentID, "unpublish_at": at})
}

func (h *Handler) cancelTakedown(w http.ResponseWriter, r *http.Request) {
	if !h.requireStepUp(w, r) {
		return
	}
	contentID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || contentID <= 0 {
		h.writeError(w, r, ErrInvalidInput)
		return
	}
	principal, _ := principalFrom(r.Context())
	if err := h.repo.CancelTakedown(r.Context(), contentID, principal.AdminID, AuditContext{
		Role: principal.Role, Action: "review.cancel_takedown", IP: auditIP(r), UserAgent: r.UserAgent(),
	}); err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"content_id": contentID, "unpublish_at": nil})
}

func auditIP(r *http.Request) any {
	if value := clientIP(r); value != "" {
		if parsed := net.ParseIP(value); parsed != nil {
			return parsed.String()
		}
	}
	return nil
}
