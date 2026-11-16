package admin

// 后台账号的通行密钥：与前台用户库完全隔离（独立表、独立会话、独立 challenge 命名空间）。
// 注册 / 断言校验复用 go-webauthn，账号视图来自 admin_users。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"

	"github.com/yejie/voidxotv/internal/platform/httpserver"
	"github.com/yejie/voidxotv/internal/platform/nightid"
)

var (
	ErrAdminPasskeyNotFound = errors.New("通行密钥不存在")
	ErrAdminPasskeyInvalid  = errors.New("通行密钥验证失败")
	ErrAdminPasskeyDisabled = errors.New("后台通行密钥暂不可用")
	ErrAdminPasskeyEmpty    = errors.New("还没有添加后台通行密钥")
)

type adminPasskeyUser struct {
	ID          int64
	Email       string
	Role        string
	Credentials []webauthn.Credential
}

func (u adminPasskeyUser) WebAuthnID() []byte {
	return []byte(fmt.Sprintf("yejie-admin-%d", u.ID))
}
func (u adminPasskeyUser) WebAuthnName() string { return u.Email }
func (u adminPasskeyUser) WebAuthnDisplayName() string {
	return fmt.Sprintf("管理员%s", nightid.Format(u.ID))
}
func (u adminPasskeyUser) WebAuthnCredentials() []webauthn.Credential { return u.Credentials }

type adminPasskeyView struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

func (r *Repository) adminPasskeyUser(ctx context.Context, where string, args ...any) (adminPasskeyUser, error) {
	var user adminPasskeyUser
	err := r.db.QueryRow(ctx, `SELECT id, email, role FROM admin_users WHERE `+where, args...).
		Scan(&user.ID, &user.Email, &user.Role)
	if err != nil {
		if err == pgx.ErrNoRows {
			return user, ErrBadLogin
		}
		return user, err
	}
	rows, err := r.db.Query(ctx, `SELECT credential FROM admin_passkeys WHERE admin_id = $1 ORDER BY id`, user.ID)
	if err != nil {
		return user, err
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return user, err
		}
		var credential webauthn.Credential
		if err := json.Unmarshal(raw, &credential); err != nil {
			return user, err
		}
		user.Credentials = append(user.Credentials, credential)
	}
	return user, rows.Err()
}

func (r *Repository) adminPasskeyUserByID(ctx context.Context, id int64) (adminPasskeyUser, error) {
	return r.adminPasskeyUser(ctx, "id = $1", id)
}

func (r *Repository) adminPasskeyUserByCredential(ctx context.Context, rawID []byte) (adminPasskeyUser, error) {
	var id int64
	if err := r.db.QueryRow(ctx, `SELECT admin_id FROM admin_passkeys WHERE credential_id = $1`, rawID).
		Scan(&id); err != nil {
		if err == pgx.ErrNoRows {
			return adminPasskeyUser{}, ErrBadLogin
		}
		return adminPasskeyUser{}, err
	}
	return r.adminPasskeyUserByID(ctx, id)
}

func (r *Repository) saveAdminPasskey(ctx context.Context, adminID int64, credential webauthn.Credential, name string) (int64, error) {
	raw, err := json.Marshal(credential)
	if err != nil {
		return 0, err
	}
	var id int64
	err = r.db.QueryRow(ctx, `
		INSERT INTO admin_passkeys (admin_id, credential_id, credential, name)
		VALUES ($1, $2, $3::jsonb, $4) RETURNING id`,
		adminID, credential.ID, string(raw), name).Scan(&id)
	return id, err
}

func (r *Repository) listAdminPasskeys(ctx context.Context, adminID int64) ([]adminPasskeyView, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, created_at, last_used_at FROM admin_passkeys
		WHERE admin_id = $1 ORDER BY created_at DESC, id DESC`, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []adminPasskeyView
	for rows.Next() {
		var item adminPasskeyView
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.LastUsedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) deleteAdminPasskey(ctx context.Context, adminID, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM admin_passkeys WHERE id = $1 AND admin_id = $2`, id, adminID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAdminPasskeyNotFound
	}
	return nil
}

func (r *Repository) hasAdminPasskey(ctx context.Context, adminID int64) bool {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM admin_passkeys WHERE admin_id = $1)`, adminID).
		Scan(&exists); err != nil {
		return false
	}
	return exists
}

// AnyAdminPasskey 只回答「后台有没有登记过通行密钥」，
// 供登录页决定是否展示「使用通行密钥登录」入口。
func (r *Repository) AnyAdminPasskey(ctx context.Context) bool {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM admin_passkeys)`).Scan(&exists); err != nil {
		return false
	}
	return exists
}

// adminPasskeyDescriptors 取出后台已登记的全部凭证 ID，作为断言的 allowCredentials。
// 未登录时不知道是哪位管理员，但同站点（同 RPID）下前台账号的密钥也会出现在系统选择器里，
// 用户选错就只会得到「验证失败」。只列后台凭证能让浏览器直接过滤掉前台密钥。
func (r *Repository) adminPasskeyDescriptors(ctx context.Context) ([]protocol.CredentialDescriptor, error) {
	rows, err := r.db.Query(ctx, `SELECT credential_id FROM admin_passkeys ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []protocol.CredentialDescriptor
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		items = append(items, protocol.CredentialDescriptor{
			Type:         protocol.PublicKeyCredentialType,
			CredentialID: protocol.URLEncodedBase64(raw),
		})
	}
	return items, rows.Err()
}

func (r *Repository) touchAdminPasskey(ctx context.Context, credentialID []byte, credential webauthn.Credential) {
	raw, err := json.Marshal(credential)
	if err != nil {
		return
	}
	_, _ = r.db.Exec(ctx, `
		UPDATE admin_passkeys SET credential = $2::jsonb, last_used_at = now()
		WHERE credential_id = $1`, credentialID, string(raw))
}

func (h *Handler) saveAdminCeremony(ctx context.Context, kind string, session *webauthn.SessionData) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	if err := h.sessions.SavePasskeyCeremony(ctx, kind, token, payload); err != nil {
		return "", err
	}
	return token, nil
}

func (h *Handler) takeAdminCeremony(ctx context.Context, kind, token string) (webauthn.SessionData, error) {
	var session webauthn.SessionData
	payload, err := h.sessions.TakePasskeyCeremony(ctx, kind, token)
	if err != nil || len(payload) == 0 {
		return session, ErrAdminPasskeyInvalid
	}
	if err := json.Unmarshal(payload, &session); err != nil {
		return session, ErrAdminPasskeyInvalid
	}
	return session, nil
}

func (h *Handler) requireAdminPasskey() error {
	if h == nil || h.passkey == nil {
		return ErrAdminPasskeyDisabled
	}
	return nil
}

func (h *Handler) adminRegisterBegin(ctx context.Context, adminID int64) (*protocol.CredentialCreation, string, error) {
	if err := h.requireAdminPasskey(); err != nil {
		return nil, "", err
	}
	user, err := h.repo.adminPasskeyUserByID(ctx, adminID)
	if err != nil {
		return nil, "", err
	}
	creation, session, err := h.passkey.BeginRegistration(user,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			AuthenticatorAttachment: protocol.Platform,
			RequireResidentKey:      protocol.ResidentKeyRequired(),
			ResidentKey:             protocol.ResidentKeyRequirementRequired,
			UserVerification:        protocol.VerificationRequired,
		}),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation))
	if err != nil {
		return nil, "", err
	}
	token, err := h.saveAdminCeremony(ctx, "register", session)
	return creation, token, err
}

func (h *Handler) adminRegisterFinish(ctx context.Context, adminID int64, token string, body []byte) (adminPasskeyView, error) {
	var view adminPasskeyView
	if err := h.requireAdminPasskey(); err != nil {
		return view, err
	}
	session, err := h.takeAdminCeremony(ctx, "register", token)
	if err != nil {
		return view, err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBody(bytes.NewReader(body))
	if err != nil {
		return view, ErrAdminPasskeyInvalid
	}
	user, err := h.repo.adminPasskeyUserByID(ctx, adminID)
	if err != nil {
		return view, err
	}
	credential, err := h.passkey.CreateCredential(user, session, parsed)
	if err != nil {
		return view, ErrAdminPasskeyInvalid
	}
	name := fmt.Sprintf("通行密钥 %d", len(user.Credentials)+1)
	id, err := h.repo.saveAdminPasskey(ctx, adminID, *credential, name)
	if err != nil {
		return view, err
	}
	view.ID, view.Name, view.CreatedAt = id, name, time.Now().UTC()
	return view, nil
}

func (h *Handler) adminBeginDiscoverable(ctx context.Context, kind string) (*protocol.CredentialAssertion, string, error) {
	if err := h.requireAdminPasskey(); err != nil {
		return nil, "", err
	}
	// 没有任何后台凭证时直接给出可操作提示，别发一个空 allowCredentials 让用户
	// 在系统选择器里挑到前台账号的密钥、最后只看到「验证失败」。
	descriptors, err := h.repo.adminPasskeyDescriptors(ctx)
	if err != nil {
		return nil, "", err
	}
	if len(descriptors) == 0 {
		return nil, "", ErrAdminPasskeyEmpty
	}
	assertion, session, err := h.passkey.BeginDiscoverableLogin(
		webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, "", err
	}
	assertion.Response.AllowedCredentials = descriptors
	token, err := h.saveAdminCeremony(ctx, kind, session)
	return assertion, token, err
}

func (h *Handler) adminLoginBegin(ctx context.Context) (*protocol.CredentialAssertion, string, error) {
	return h.adminBeginDiscoverable(ctx, "login")
}

// issueAdminSession 把后台通行密钥登录接到与密码登录完全相同的会话/Cookie 出口。
func (h *Handler) issueAdminSession(w http.ResponseWriter, r *http.Request, account AdminAccount) error {
	csrf, err := newToken()
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	token, err := h.sessions.Create(r.Context(), sessionRecord{
		AdminID: account.ID, Email: account.Email, Role: account.Role, CSRF: csrf,
		CreatedAt: now, AbsoluteExpiresAt: now.Add(h.cfg.SessionAbsoluteTTL),
	})
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: h.cookieName(), Value: token, Path: "/", HttpOnly: true,
		Secure: h.cfg.CookieSecure, SameSite: http.SameSiteStrictMode,
		Expires: now.Add(h.cfg.SessionAbsoluteTTL),
		MaxAge:  int(h.cfg.SessionAbsoluteTTL.Seconds()),
	})
	return nil
}

func (h *Handler) adminLoginFinish(w http.ResponseWriter, r *http.Request, token string, body []byte) error {
	if err := h.requireAdminPasskey(); err != nil {
		return err
	}
	session, err := h.takeAdminCeremony(r.Context(), "login", token)
	if err != nil {
		return err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(bytes.NewReader(body))
	if err != nil {
		return ErrAdminPasskeyInvalid
	}
	handler := func(rawID, _ []byte) (webauthn.User, error) {
		return h.repo.adminPasskeyUserByCredential(r.Context(), rawID)
	}
	user, credential, err := h.passkey.ValidatePasskeyLogin(handler, session, parsed)
	if err != nil {
		return ErrAdminPasskeyInvalid
	}
	stored, ok := user.(adminPasskeyUser)
	if !ok {
		return ErrAdminPasskeyInvalid
	}
	h.repo.touchAdminPasskey(r.Context(), credential.ID, *credential)
	account, err := h.repo.FindActiveAdmin(r.Context(), stored.Email)
	if err != nil {
		return err
	}
	return h.issueAdminSession(w, r, account)
}

// ── HTTP handlers ────────────────────────────────────────────────

type adminPasskeyRequest struct {
	Token    string          `json:"token"`
	Response json.RawMessage `json:"response"`
}

func (h *Handler) writeAdminPasskeyError(w http.ResponseWriter, r *http.Request, err error) {
	code, message, status := "invalid_input", "通行密钥验证失败", http.StatusBadRequest
	switch {
	case errors.Is(err, ErrAdminPasskeyDisabled):
		code, message, status = "passkey_unavailable", "后台通行密钥暂不可用", http.StatusServiceUnavailable
	case errors.Is(err, ErrAdminPasskeyEmpty):
		code, message, status = "passkey_not_registered",
			"还没有后台通行密钥，请先用密码登录，在系统设置的通行密钥区添加", http.StatusBadRequest
	case errors.Is(err, ErrAdminPasskeyNotFound):
		code, message, status = "not_found", "通行密钥不存在", http.StatusNotFound
	case errors.Is(err, ErrBadLogin):
		code, message, status = "unauthorized", "账号暂不可用", http.StatusUnauthorized
	case !errors.Is(err, ErrAdminPasskeyInvalid):
		h.writeError(w, r, err)
		return
	}
	httpserver.Error(w, status, code, message, httpserver.RequestIDFromContext(r.Context()))
}

// adminPasskeyAvailable 是公开探针：没有后台密钥时登录页不该显示通行密钥入口，
// 否则用户点下去只会看到「验证失败」。
func (h *Handler) adminPasskeyAvailable(w http.ResponseWriter, r *http.Request) {
	registered := false
	if h.passkey != nil {
		registered = h.repo.AnyAdminPasskey(r.Context())
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"registered": registered})
}

func (h *Handler) adminPasskeyBegin(w http.ResponseWriter, r *http.Request) {
	principal, ok := principalFrom(r.Context())
	if !ok {
		httpserver.Error(w, http.StatusUnauthorized, "unauthorized", "请先登录后台",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	creation, token, err := h.adminRegisterBegin(r.Context(), principal.AdminID)
	if err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"challenge_token": token, "public_key": creation.Response,
	})
}

func (h *Handler) adminPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	if !h.requireStepUp(w, r) {
		return
	}
	var request adminPasskeyRequest
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	principal, _ := principalFrom(r.Context())
	view, err := h.adminRegisterFinish(r.Context(), principal.AdminID, request.Token, request.Response)
	if err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusCreated, map[string]any{"passkey": view})
}

func (h *Handler) adminPasskeyList(w http.ResponseWriter, r *http.Request) {
	principal, _ := principalFrom(r.Context())
	items, err := h.repo.listAdminPasskeys(r.Context(), principal.AdminID)
	if err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) adminPasskeyDelete(w http.ResponseWriter, r *http.Request) {
	// 删除通行密钥是敏感操作，密码 / TOTP 或另一把通行密钥 step-up 后才能执行。
	if !h.requireStepUp(w, r) {
		return
	}
	principal, _ := principalFrom(r.Context())
	var id int64
	if _, err := fmt.Sscanf(r.PathValue("id"), "%d", &id); err != nil || id <= 0 {
		httpserver.Error(w, http.StatusBadRequest, "invalid_id", "通行密钥编号不合法",
			httpserver.RequestIDFromContext(r.Context()))
		return
	}
	if err := h.repo.deleteAdminPasskey(r.Context(), principal.AdminID, id); err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"status": "deleted"})
}

func (h *Handler) adminPasskeyLoginBegin(w http.ResponseWriter, r *http.Request) {
	assertion, token, err := h.adminLoginBegin(r.Context())
	if err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"challenge_token": token, "public_key": assertion.Response,
	})
}

func (h *Handler) adminPasskeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	var request adminPasskeyRequest
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.adminLoginFinish(w, r, request.Token, request.Response); err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *Handler) adminHasPasskey(w http.ResponseWriter, r *http.Request) {
	principal, _ := principalFrom(r.Context())
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"has_passkey": h.repo.hasAdminPasskey(r.Context(), principal.AdminID),
	})
}

// 后台通行密钥也可代替重新输密码完成 step-up（启用 TOTP 时不再重复要动态码）。
func (h *Handler) adminPasskeyStepUpBegin(w http.ResponseWriter, r *http.Request) {
	assertion, token, err := h.adminBeginDiscoverable(r.Context(), "stepup")
	if err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"challenge_token": token, "public_key": assertion.Response,
	})
}

func (h *Handler) adminPasskeyStepUpFinish(w http.ResponseWriter, r *http.Request) {
	var request adminPasskeyRequest
	if err := httpserver.DecodeJSON(r, &request); err != nil {
		h.writeError(w, r, err)
		return
	}
	if err := h.requireAdminPasskey(); err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	session, err := h.takeAdminCeremony(r.Context(), "stepup", request.Token)
	if err != nil {
		h.writeAdminPasskeyError(w, r, err)
		return
	}
	parsed, err := protocol.ParseCredentialRequestResponseBody(bytes.NewReader(request.Response))
	if err != nil {
		h.writeAdminPasskeyError(w, r, ErrAdminPasskeyInvalid)
		return
	}
	handler := func(rawID, _ []byte) (webauthn.User, error) {
		return h.repo.adminPasskeyUserByCredential(r.Context(), rawID)
	}
	user, credential, err := h.passkey.ValidatePasskeyLogin(handler, session, parsed)
	if err != nil {
		h.writeAdminPasskeyError(w, r, ErrAdminPasskeyInvalid)
		return
	}
	stored, ok := user.(adminPasskeyUser)
	if !ok {
		h.writeAdminPasskeyError(w, r, ErrAdminPasskeyInvalid)
		return
	}
	h.repo.touchAdminPasskey(r.Context(), credential.ID, *credential)
	token, ttl, err := h.issueStepUp(r.Context(), stored.ID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpserver.JSON(w, http.StatusOK, map[string]any{
		"token": token, "expires_in": int(ttl.Seconds()),
	})
}
