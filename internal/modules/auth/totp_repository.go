package auth

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/yejie/voidxotv/internal/platform/nightid"
)

// TOTPState 是设置页展示的账号两步验证状态。
type TOTPState struct {
	Enabled           bool
	RecoveryRemaining int
}

// TOTPByAccount 与 FindByAccount 同一套账号规则（邮箱优先，夜街号兜底），
// 只取 id 与密钥，避免为了登录挑战把整行用户记录改出第二个扫描函数。
func (r *Repository) TOTPByAccount(ctx context.Context, account string) (int64, string, error) {
	handles := []string{account}
	if padded := nightid.Normalize(account); padded != account {
		handles = append(handles, padded)
	}
	var userID int64
	var secret string
	err := r.db.QueryRow(ctx, `
		SELECT id, totp_secret FROM users
		WHERE email = $1 OR handle = ANY($2)
		ORDER BY (email = $1) DESC
		LIMIT 1`, account, handles).Scan(&userID, &secret)
	if err != nil {
		if isNoRows(err) {
			return 0, "", ErrUserNotFound
		}
		return 0, "", fmt.Errorf("totp lookup: %w", err)
	}
	return userID, secret, nil
}

// TOTPSecret 供登录 / step-up 判断账号是否开启了两步验证。
func (r *Repository) TOTPSecret(ctx context.Context, userID int64) (string, error) {
	var secret string
	if err := r.db.QueryRow(ctx, `SELECT totp_secret FROM users WHERE id = $1`, userID).Scan(&secret); err != nil {
		return "", err
	}
	return secret, nil
}

func (r *Repository) TOTPState(ctx context.Context, userID int64) (TOTPState, error) {
	var state TOTPState
	err := r.db.QueryRow(ctx, `
		SELECT totp_secret <> '', jsonb_array_length(totp_recovery)
		FROM users WHERE id = $1`, userID).Scan(&state.Enabled, &state.RecoveryRemaining)
	if err != nil {
		if isNoRows(err) {
			return state, ErrUserNotFound
		}
		return state, fmt.Errorf("totp state: %w", err)
	}
	return state, nil
}

// TOTPHashes 读取恢复码哈希；登录时用一次性恢复码要走这里。
func (r *Repository) TOTPHashes(ctx context.Context, userID int64) ([]string, error) {
	var raw []byte
	if err := r.db.QueryRow(ctx, `SELECT totp_recovery FROM users WHERE id = $1`, userID).Scan(&raw); err != nil {
		return nil, fmt.Errorf("totp recovery read: %w", err)
	}
	var hashes []string
	if err := json.Unmarshal(raw, &hashes); err != nil {
		return nil, fmt.Errorf("totp recovery decode: %w", err)
	}
	return hashes, nil
}

// SetTOTP 写入已确认启用的密钥与恢复码哈希，并清掉旧恢复码。
func (r *Repository) SetTOTP(ctx context.Context, userID int64, secret string, hashes []string) error {
	payload, err := json.Marshal(hashes)
	if err != nil {
		return err
	}
	if _, err := r.db.Exec(ctx, `
		UPDATE users SET totp_secret = $2, totp_recovery = $3::jsonb, updated_at = now()
		WHERE id = $1`, userID, secret, string(payload)); err != nil {
		return fmt.Errorf("totp enable: %w", err)
	}
	return nil
}

// SetRecoveryCodes 只换恢复码，不动已启用的密钥。
func (r *Repository) SetRecoveryCodes(ctx context.Context, userID int64, hashes []string) error {
	payload, err := json.Marshal(hashes)
	if err != nil {
		return err
	}
	if _, err := r.db.Exec(ctx, `
		UPDATE users SET totp_recovery = $2::jsonb, updated_at = now()
		WHERE id = $1`, userID, string(payload)); err != nil {
		return fmt.Errorf("totp recovery update: %w", err)
	}
	return nil
}

// ClearTOTP 关闭两步验证：密钥与恢复码一起清掉，避免「关了还能用旧码登录」。
func (r *Repository) ClearTOTP(ctx context.Context, userID int64) error {
	if _, err := r.db.Exec(ctx, `
		UPDATE users SET totp_secret = '', totp_recovery = '[]'::jsonb, updated_at = now()
		WHERE id = $1`, userID); err != nil {
		return fmt.Errorf("totp disable: %w", err)
	}
	return nil
}

func isNoRows(err error) bool { return err == pgx.ErrNoRows }
