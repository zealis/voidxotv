package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/jackc/pgx/v5"

	"github.com/yejie/voidxotv/internal/platform/nightid"
)

// passkeyUser 是 WebAuthn 库要求的账号视图：ID 用夜街号稳定映射，
// 不用邮箱（邮箱可变且是 PII），认证决策只看这个 user handle。
type passkeyUser struct {
	ID          int64
	Email       string
	Handle      string
	Role        string
	Credentials []webauthn.Credential
}

func (u passkeyUser) WebAuthnID() []byte {
	return []byte(fmt.Sprintf("yejie-u-%d", u.ID))
}

func (u passkeyUser) WebAuthnName() string {
	if u.Email != "" {
		return u.Email
	}
	return fmt.Sprintf("u%d", u.ID)
}

func (u passkeyUser) WebAuthnDisplayName() string {
	return fmt.Sprintf("用户%s", nightid.Format(u.ID))
}

func (u passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.Credentials }

// PasskeyView 是设置页展示用的元信息，公钥与凭证原始字节不下发。
type PasskeyView struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

func scanCredential(raw []byte) (webauthn.Credential, error) {
	var credential webauthn.Credential
	if err := json.Unmarshal(raw, &credential); err != nil {
		return credential, fmt.Errorf("passkey credential decode: %w", err)
	}
	return credential, nil
}

func (r *Repository) passkeyUserBy(ctx context.Context, where string, args ...any) (passkeyUser, error) {
	var user passkeyUser
	err := r.db.QueryRow(ctx, `
		SELECT id, COALESCE(email, ''), handle, role FROM users WHERE `+where, args...).
		Scan(&user.ID, &user.Email, &user.Handle, &user.Role)
	if err != nil {
		if err == pgx.ErrNoRows {
			return user, ErrUserNotFound
		}
		return user, fmt.Errorf("passkey user: %w", err)
	}
	rows, err := r.db.Query(ctx, `
		SELECT credential FROM user_passkeys WHERE user_id = $1 ORDER BY id`, user.ID)
	if err != nil {
		return user, fmt.Errorf("passkey list: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return user, err
		}
		credential, err := scanCredential(raw)
		if err != nil {
			return user, err
		}
		user.Credentials = append(user.Credentials, credential)
	}
	return user, rows.Err()
}

func (r *Repository) PasskeyUserByID(ctx context.Context, userID int64) (passkeyUser, error) {
	return r.passkeyUserBy(ctx, "id = $1", userID)
}

// PasskeyUserByCredential 用于可发现登录（discoverable credential）：
// 浏览器只给 credential id，我们自己反查出账号与它的全部凭证。
func (r *Repository) PasskeyUserByCredential(ctx context.Context, rawID []byte) (passkeyUser, error) {
	var userID int64
	if err := r.db.QueryRow(ctx, `SELECT user_id FROM user_passkeys WHERE credential_id = $1`, rawID).
		Scan(&userID); err != nil {
		if err == pgx.ErrNoRows {
			return passkeyUser{}, ErrUserNotFound
		}
		return passkeyUser{}, fmt.Errorf("passkey credential lookup: %w", err)
	}
	return r.PasskeyUserByID(ctx, userID)
}

func (r *Repository) SavePasskey(ctx context.Context, userID int64, credential webauthn.Credential, name string) (int64, error) {
	raw, err := json.Marshal(credential)
	if err != nil {
		return 0, err
	}
	var id int64
	err = r.db.QueryRow(ctx, `
		INSERT INTO user_passkeys (user_id, credential_id, credential, name)
		VALUES ($1, $2, $3::jsonb, $4) RETURNING id`,
		userID, credential.ID, string(raw), name).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("passkey save: %w", err)
	}
	return id, nil
}

func (r *Repository) ListPasskeys(ctx context.Context, userID int64) ([]PasskeyView, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, created_at, last_used_at FROM user_passkeys
		WHERE user_id = $1 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []PasskeyView
	for rows.Next() {
		var item PasskeyView
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.LastUsedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) RenamePasskey(ctx context.Context, userID, id int64, name string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE user_passkeys SET name = $3 WHERE id = $1 AND user_id = $2`, id, userID, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrPasskeyNotFound
	}
	return nil
}

// AnyPasskey 只回答「站点上有没有任何前台凭证」，供登录页控制入口显示。
func (r *Repository) AnyPasskey(ctx context.Context) bool {
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_passkeys)`).Scan(&exists); err != nil {
		return false
	}
	return exists
}

// PasskeyDescriptors 返回最近使用的凭证 ID（最多 limit 条）与全表总数。
// 总数用来判断能否安全地只发这个列表；超出上限就回退可发现登录。
func (r *Repository) PasskeyDescriptors(ctx context.Context, limit int) ([]protocol.CredentialDescriptor, int, error) {
	rows, err := r.db.Query(ctx, `
		SELECT credential_id, count(*) OVER ()::int AS total
		FROM user_passkeys
		ORDER BY COALESCE(last_used_at, created_at) DESC, id DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var items []protocol.CredentialDescriptor
	total := 0
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw, &total); err != nil {
			return nil, 0, err
		}
		items = append(items, protocol.CredentialDescriptor{
			Type:         protocol.PublicKeyCredentialType,
			CredentialID: protocol.URLEncodedBase64(raw),
		})
	}
	return items, total, rows.Err()
}

func (r *Repository) DeletePasskey(ctx context.Context, userID, id int64) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM user_passkeys WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrPasskeyNotFound
	}
	return nil
}

// TouchPasskey 登录成功后更新签名计数与最后使用时间。
func (r *Repository) TouchPasskey(ctx context.Context, credentialID []byte, credential webauthn.Credential) error {
	raw, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, `
		UPDATE user_passkeys SET credential = $2::jsonb, last_used_at = now()
		WHERE credential_id = $1`, credentialID, string(raw))
	return err
}

func (r *Repository) HasPasskey(ctx context.Context, userID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_passkeys WHERE user_id = $1)`, userID).Scan(&exists)
	return exists, err
}
