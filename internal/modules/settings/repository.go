package settings

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/platform/database"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// Load 返回用户设置；没有记录时回落到默认值（迁移的列默认值与此一致）。
func (r *Repository) Load(ctx context.Context, userID int64) (Settings, error) {
	var value Settings
	err := r.db.QueryRow(ctx, `
		SELECT notify_interaction, notify_follow, notify_system,
		       quiet_start, quiet_end, default_visibility, autoplay, reduce_motion, theme, updated_at
		FROM user_settings WHERE user_id = $1`, userID).Scan(
		&value.NotifyInteraction, &value.NotifyFollow, &value.NotifySystem,
		&value.QuietStart, &value.QuietEnd, &value.DefaultVisibility,
		&value.Autoplay, &value.ReduceMotion, &value.Theme, &value.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Default(), nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("settings: load: %w", err)
	}
	return value, nil
}

// Update 做「缺省即不改」的部分更新。COALESCE 需要显式类型，
// 否则 pgx 以 unknown 传参时 Postgres 无法推断列类型。
func (r *Repository) Update(ctx context.Context, userID int64, patch Patch) (Settings, error) {
	var value Settings
	err := r.db.QueryRow(ctx, `
		INSERT INTO user_settings (
		  user_id, notify_interaction, notify_follow, notify_system,
		  quiet_start, quiet_end, default_visibility, autoplay, reduce_motion, theme, updated_at)
		VALUES ($1,
		  COALESCE($2::boolean, TRUE), COALESCE($3::boolean, TRUE), COALESCE($4::boolean, TRUE),
		  COALESCE($5::smallint, 0), COALESCE($6::smallint, 0), COALESCE($7::text, 'public'),
		  COALESCE($8::boolean, TRUE), COALESCE($9::boolean, FALSE), COALESCE($10::text, 'system'), now())
		ON CONFLICT (user_id) DO UPDATE SET
		  notify_interaction = COALESCE($2::boolean, user_settings.notify_interaction),
		  notify_follow      = COALESCE($3::boolean, user_settings.notify_follow),
		  notify_system      = COALESCE($4::boolean, user_settings.notify_system),
		  quiet_start        = COALESCE($5::smallint, user_settings.quiet_start),
		  quiet_end          = COALESCE($6::smallint, user_settings.quiet_end),
		  default_visibility = COALESCE($7::text, user_settings.default_visibility),
		  autoplay           = COALESCE($8::boolean, user_settings.autoplay),
		  reduce_motion      = COALESCE($9::boolean, user_settings.reduce_motion),
		  theme              = COALESCE($10::text, user_settings.theme),
		  updated_at         = now()
		RETURNING notify_interaction, notify_follow, notify_system,
		          quiet_start, quiet_end, default_visibility, autoplay, reduce_motion, theme, updated_at`,
		userID, patch.NotifyInteraction, patch.NotifyFollow, patch.NotifySystem,
		patch.QuietStart, patch.QuietEnd, patch.DefaultVisibility,
		patch.Autoplay, patch.ReduceMotion, patch.Theme).Scan(
		&value.NotifyInteraction, &value.NotifyFollow, &value.NotifySystem,
		&value.QuietStart, &value.QuietEnd, &value.DefaultVisibility,
		&value.Autoplay, &value.ReduceMotion, &value.Theme, &value.UpdatedAt)
	if err != nil {
		return Settings{}, fmt.Errorf("settings: update: %w", err)
	}
	return value, nil
}

func (r *Repository) Profile(ctx context.Context, userID int64) (Profile, error) {
	var profile Profile
	err := r.db.QueryRow(ctx, `
		SELECT handle, display_name, bio, email, COALESCE(avatar_key, ''), role = 'creator', created_at,
		       background_preset, COALESCE(background_key, '')
		FROM users WHERE id = $1`,
		userID).Scan(&profile.Handle, &profile.DisplayName, &profile.Bio,
		&profile.Email, &profile.AvatarKey, &profile.VerifiedCreator, &profile.CreatedAt,
		&profile.BackgroundPreset, &profile.BackgroundKey)
	if err != nil {
		return Profile{}, fmt.Errorf("settings: profile: %w", err)
	}
	return profile, nil
}

func (r *Repository) UpdateProfile(ctx context.Context, userID int64, displayName, bio *string) (Profile, error) {
	var profile Profile
	err := r.db.QueryRow(ctx, `
		UPDATE users
		SET display_name = COALESCE($2::text, display_name),
		    bio = COALESCE($3::text, bio),
		    updated_at = now()
		WHERE id = $1
		RETURNING handle, display_name, bio, email, COALESCE(avatar_key, ''), created_at,
		          background_preset, COALESCE(background_key, '')`,
		userID, displayName, bio).Scan(&profile.Handle, &profile.DisplayName,
		&profile.Bio, &profile.Email, &profile.AvatarKey, &profile.CreatedAt,
		&profile.BackgroundPreset, &profile.BackgroundKey)
	if err != nil {
		return Profile{}, fmt.Errorf("settings: update profile: %w", err)
	}
	return profile, nil
}

func (r *Repository) UpdateProfileAndBackgroundPreset(ctx context.Context, userID int64,
	displayName, bio *string, preset int) (string, Profile, error) {
	var oldKey string
	var profile Profile
	err := database.WithTx(ctx, r.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(background_key, '') FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&oldKey); err != nil {
			return fmt.Errorf("settings: lock profile background: %w", err)
		}
		if err := tx.QueryRow(ctx, `
			UPDATE users
			SET display_name = COALESCE($2::text, display_name),
			    bio = COALESCE($3::text, bio),
			    background_key = '',
			    background_preset = $4,
			    updated_at = now()
			WHERE id = $1
			RETURNING handle, display_name, bio, email, COALESCE(avatar_key, ''), role = 'creator', created_at,
			          background_preset, COALESCE(background_key, '')`,
			userID, displayName, bio, preset).Scan(
			&profile.Handle, &profile.DisplayName, &profile.Bio, &profile.Email,
			&profile.AvatarKey, &profile.VerifiedCreator, &profile.CreatedAt,
			&profile.BackgroundPreset, &profile.BackgroundKey); err != nil {
			return fmt.Errorf("settings: update profile and background: %w", err)
		}
		if oldKey != "" {
			return enqueueImageDelete(ctx, tx, oldKey)
		}
		return nil
	})
	if err != nil {
		return "", Profile{}, err
	}
	return oldKey, profile, nil
}

// SwapAvatarKey 原子替换头像键并返回旧键。行锁让并发上传串行化，
// 每个请求都能删除自己替换下来的对象，避免中间对象成为孤儿。
func (r *Repository) SwapAvatarKey(ctx context.Context, userID int64, newKey string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("settings: begin avatar swap: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldKey string
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(avatar_key, '') FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&oldKey); err != nil {
		return "", fmt.Errorf("settings: lock avatar: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE users SET avatar_key = NULLIF($2, ''), updated_at = now() WHERE id = $1`,
		userID, newKey); err != nil {
		return "", fmt.Errorf("settings: swap avatar: %w", err)
	}
	if oldKey != "" && oldKey != newKey {
		if err := enqueueImageDelete(ctx, tx, oldKey); err != nil {
			return "", err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("settings: commit avatar swap: %w", err)
	}
	return oldKey, nil
}

// SwapBackgroundKey 原子替换自定义背景键，并可同时更新预设背景。
// preset 为 nil 时保持当前预设；newKey 为空表示回落到预设或默认渐变。
func (r *Repository) SwapBackgroundKey(ctx context.Context, userID int64, newKey string, preset *int) (string, Profile, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", Profile{}, fmt.Errorf("settings: begin background swap: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldKey string
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(background_key, '') FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&oldKey); err != nil {
		return "", Profile{}, fmt.Errorf("settings: lock background: %w", err)
	}
	var profile Profile
	if err := tx.QueryRow(ctx, `
		UPDATE users
		SET background_key = $2,
		    background_preset = COALESCE($3::smallint, background_preset),
		    updated_at = now()
		WHERE id = $1
		RETURNING handle, display_name, bio, email, COALESCE(avatar_key, ''), role = 'creator', created_at,
		          background_preset, COALESCE(background_key, '')`,
		userID, newKey, preset).Scan(
		&profile.Handle, &profile.DisplayName, &profile.Bio, &profile.Email,
		&profile.AvatarKey, &profile.VerifiedCreator, &profile.CreatedAt,
		&profile.BackgroundPreset, &profile.BackgroundKey); err != nil {
		return "", Profile{}, fmt.Errorf("settings: swap background: %w", err)
	}
	if oldKey != "" && oldKey != newKey {
		if err := enqueueImageDelete(ctx, tx, oldKey); err != nil {
			return "", Profile{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", Profile{}, fmt.Errorf("settings: commit background swap: %w", err)
	}
	return oldKey, profile, nil
}

func enqueueImageDelete(ctx context.Context, tx pgx.Tx, key string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO outbox_events (event_key, event_type, payload)
		VALUES ($1, 'image.delete', jsonb_build_object('key', $2::text))
		ON CONFLICT (event_key) DO NOTHING`, "image-delete:"+key, key)
	if err != nil {
		return fmt.Errorf("settings: enqueue image delete: %w", err)
	}
	return nil
}

func (r *Repository) EnqueueImageDelete(ctx context.Context, key string) error {
	if key == "" {
		return nil
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO outbox_events (event_key, event_type, payload)
		VALUES ($1, 'image.delete', jsonb_build_object('key', $2::text))
		ON CONFLICT (event_key) DO NOTHING`, "image-delete:"+key, key)
	if err != nil {
		return fmt.Errorf("settings: enqueue image delete: %w", err)
	}
	return nil
}

func (r *Repository) MarkImageDeleteDone(ctx context.Context, key string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE outbox_events
		SET status = 'done', processed_at = now(), last_error = NULL
		WHERE event_key = $1 AND event_type = 'image.delete'`, "image-delete:"+key)
	if err != nil {
		return fmt.Errorf("settings: mark image delete done: %w", err)
	}
	return nil
}

func (r *Repository) PasswordHash(ctx context.Context, userID int64) (string, error) {
	var hash string
	if err := r.db.QueryRow(ctx,
		`SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash); err != nil {
		return "", fmt.Errorf("settings: password hash: %w", err)
	}
	return hash, nil
}

func (r *Repository) UpdatePassword(ctx context.Context, userID int64, hash string) error {
	if _, err := r.db.Exec(ctx,
		`UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1`,
		userID, hash); err != nil {
		return fmt.Errorf("settings: update password: %w", err)
	}
	return nil
}
