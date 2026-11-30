package billing

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

type AuthDeps struct {
	RequireAuth    func(http.Handler) http.Handler
	RequireCSRF    func(http.Handler) http.Handler
	UserID         func(*http.Request) (int64, bool)
	OptionalUserID func(*http.Request) int64
}

type Handler struct {
	svc         *Service
	auth        AuthDeps
	mockEnabled bool
}

func NewHandler(svc *Service, authDeps AuthDeps) *Handler {
	return &Handler{svc: svc, auth: authDeps}
}

func (h *Handler) SetMockPaymentsEnabled(enabled bool) { h.mockEnabled = enabled }

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /api/v1/wallet", h.auth.RequireAuth(http.HandlerFunc(h.wallet)))
	mux.Handle("POST /api/v1/wallet/mock-topup", h.guarded(h.mockTopup))
	mux.Handle("GET /api/v1/contents/{id}/pricing", h.auth.RequireAuth(http.HandlerFunc(h.getPricing)))
	mux.Handle("PUT /api/v1/contents/{id}/pricing", h.guarded(h.setPricing))
	mux.Handle("POST /api/v1/contents/{id}/unlock", h.guarded(h.unlock))
	mux.HandleFunc("GET /api/v1/contents/{id}/access", h.access)
}

func (h *Handler) guarded(next http.HandlerFunc) http.Handler {
	return h.auth.RequireAuth(h.auth.RequireCSRF(next))
}

func pathContentID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpserver.Error(w, http.StatusBadRequest, "invalid_input", "作品 ID 无效", httpserver.RequestIDFromContext(r.Context()))
		return 0, false
	}
	return id, true
}

func (h *Handler) wallet(w http.ResponseWriter, r *http.Request) {
	userID, _ := h.auth.UserID(r)
	wallet, transactions, err := h.svc.Wallet(r.Context(), userID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"wallet": wallet, "transactions": transactions, "mock_topup_enabled": h.mockEnabled,
	})
}

func (h *Handler) mockTopup(w http.ResponseWriter, r *http.Request) {
	if !h.mockEnabled {
		h.fail(w, r, ErrMockDisabled)
		return
	}
	var input struct {
		Currency string `json:"currency"`
		Amount   int64  `json:"amount"`
	}
	if err := httpserver.DecodeJSON(r, &input); err != nil {
		h.fail(w, r, err)
		return
	}
	userID, _ := h.auth.UserID(r)
	wallet, applied, err := h.svc.MockTopup(r.Context(), userID, input.Currency, input.Amount,
		r.Header.Get("Idempotency-Key"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"wallet": wallet, "applied": applied})
}

func (h *Handler) getPricing(w http.ResponseWriter, r *http.Request) {
	id, ok := pathContentID(w, r)
	if !ok {
		return
	}
	userID, _ := h.auth.UserID(r)
	pricing, err := h.svc.Pricing(r.Context(), id, userID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, pricing)
}

func (h *Handler) setPricing(w http.ResponseWriter, r *http.Request) {
	id, ok := pathContentID(w, r)
	if !ok {
		return
	}
	var input struct {
		AccessMode string `json:"access_mode"`
		Amount     int64  `json:"amount"`
	}
	if err := httpserver.DecodeJSON(r, &input); err != nil {
		h.fail(w, r, err)
		return
	}
	userID, _ := h.auth.UserID(r)
	pricing, err := h.svc.SetPricing(r.Context(), id, userID, input.AccessMode, input.Amount)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, pricing)
}

func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) {
	id, ok := pathContentID(w, r)
	if !ok {
		return
	}
	userID, _ := h.auth.UserID(r)
	result, err := h.svc.Unlock(r.Context(), userID, id, r.Header.Get("Idempotency-Key"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, result)
}

func (h *Handler) access(w http.ResponseWriter, r *http.Request) {
	id, ok := pathContentID(w, r)
	if !ok {
		return
	}
	viewerID := h.auth.OptionalUserID(r)
	result, err := h.svc.Access(r.Context(), id, viewerID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, result)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	requestID := httpserver.RequestIDFromContext(r.Context())
	switch {
	case errors.Is(err, ErrInvalidPricing), errors.Is(err, ErrInvalidCurrency), errors.Is(err, ErrInvalidAmount),
		errors.Is(err, ErrInvalidIdempotency), errors.Is(err, ErrPaidExternalUnsupported):
		httpserver.Error(w, http.StatusBadRequest, "invalid_input", err.Error(), requestID)
	case errors.Is(err, ErrNotAuthor):
		httpserver.Error(w, http.StatusForbidden, "forbidden", err.Error(), requestID)
	case errors.Is(err, ErrMockDisabled):
		httpserver.Error(w, http.StatusForbidden, "mock_disabled", "当前环境未开放 Mock 充值", requestID)
	case errors.Is(err, ErrContentNotFound), errors.Is(err, ErrWalletNotFound):
		httpserver.Error(w, http.StatusNotFound, "not_found", "内容或钱包不存在", requestID)
	case errors.Is(err, ErrInsufficientFunds):
		httpserver.Error(w, http.StatusConflict, "insufficient_funds", "余额不足", requestID)
	case errors.Is(err, ErrIdempotencyConflict):
		httpserver.Error(w, http.StatusConflict, "idempotency_conflict", err.Error(), requestID)
	case errors.Is(err, httpserver.ErrInvalidJSON):
		httpserver.Error(w, http.StatusBadRequest, "invalid_input", "请求参数无效", requestID)
	default:
		httpserver.Error(w, http.StatusInternalServerError, "internal_error", "操作失败", requestID)
	}
}
