package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/yejie/voidxotv/internal/platform/database"
)

const minTakedownLead = 10 * time.Minute

func (r *Repository) ScheduleTakedown(ctx context.Context, contentID, adminID int64,
	at time.Time, reason string, audit AuditContext) (time.Time, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > 200 {
		return time.Time{}, fmt.Errorf("%w: 下架理由需 1–200 字", ErrInvalidInput)
	}
	at = at.UTC()
	if time.Until(at) < minTakedownLead {
		return time.Time{}, fmt.Errorf("%w: 定时下架至少提前 10 分钟", ErrInvalidInput)
	}
	err := database.WithTx(ctx, r.db, func(tx pgx.Tx) error {
		var state, slug string
		err := tx.QueryRow(ctx, `
			SELECT publish_state, slug FROM contents WHERE id=$1 FOR UPDATE`, contentID).
			Scan(&state, &slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if state != "published" {
			return fmt.Errorf("%w: 仅已发布内容可安排下架", ErrConflict)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE contents SET unpublish_at=$2, unpublish_reason=$3, unpublish_admin_id=$4, updated_at=now()
			WHERE id=$1`, contentID, at, reason, adminID); err != nil {
			return err
		}
		return writeAudit(ctx, tx, adminID, audit.Role, audit.Action, "content", fmt.Sprint(contentID), nil,
			map[string]any{"slug": slug, "unpublish_at": at, "reason": reason}, audit.IP, audit.UserAgent)
	})
	return at, err
}

func (r *Repository) CancelTakedown(ctx context.Context, contentID, adminID int64, audit AuditContext) error {
	return database.WithTx(ctx, r.db, func(tx pgx.Tx) error {
		var slug string
		var scheduledAt *time.Time
		err := tx.QueryRow(ctx, `
			SELECT slug, unpublish_at FROM contents WHERE id=$1 FOR UPDATE`, contentID).
			Scan(&slug, &scheduledAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if scheduledAt == nil {
			return fmt.Errorf("%w: 该内容没有待执行的下架计划", ErrConflict)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE contents SET unpublish_at=NULL, unpublish_reason='', unpublish_admin_id=NULL, updated_at=now()
			WHERE id=$1`, contentID); err != nil {
			return err
		}
		return writeAudit(ctx, tx, adminID, audit.Role, audit.Action, "content", fmt.Sprint(contentID),
			map[string]any{"slug": slug, "unpublish_at": scheduledAt}, nil, audit.IP, audit.UserAgent)
	})
}
