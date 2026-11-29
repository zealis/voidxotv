package content

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yejie/voidxotv/internal/modules/notifications"
)

type TakedownScheduler struct {
	db  *pgxpool.Pool
	log *slog.Logger
}

func NewTakedownScheduler(db *pgxpool.Pool, log *slog.Logger) *TakedownScheduler {
	return &TakedownScheduler{db: db, log: log}
}

func (s *TakedownScheduler) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			count, err := s.RunOnce(ctx)
			if err != nil {
				s.log.Error("scheduled takedown round failed", "error", err)
				continue
			}
			if count > 0 {
				s.log.Info("scheduler took down due contents", "count", count)
			}
		}
	}
}

func (s *TakedownScheduler) RunOnce(ctx context.Context) (int, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `
		UPDATE contents c
		SET publish_state = 'deleted', review_status = 'taken_down',
		    feed_eligible = false, recommend_eligible = false, updated_at = now()
		WHERE c.publish_state = 'published'
		  AND c.unpublish_at IS NOT NULL AND c.unpublish_at <= now()
		  AND c.unpublish_admin_id IS NOT NULL
		RETURNING c.id, c.slug, c.author_id, c.unpublish_reason, c.unpublish_admin_id`)
	if err != nil {
		return 0, err
	}
	type due struct {
		id       int64
		slug     string
		authorID int64
		reason   string
		adminID  int64
	}
	var dueList []due
	for rows.Next() {
		var item due
		if err := rows.Scan(&item.id, &item.slug, &item.authorID, &item.reason, &item.adminID); err != nil {
			rows.Close()
			return 0, err
		}
		dueList = append(dueList, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(dueList) == 0 {
		return 0, nil
	}
	for _, item := range dueList {
		var decisionID int64
		if err := tx.QueryRow(ctx, `
			INSERT INTO content_review_decisions (content_id, admin_id, action, reason, risk_score)
			VALUES ($1, $2, 'take_down', $3, 0) RETURNING id`,
			item.id, item.adminID, item.reason).Scan(&decisionID); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outbox_events (event_key, event_type, payload)
			VALUES ($1, 'content.review_changed',
			  jsonb_build_object('content_id', $2::bigint, 'slug', $3::text, 'action', 'take_down'))
			ON CONFLICT (event_key) DO NOTHING`,
			fmt.Sprintf("content.review_changed:%d:%d", item.id, decisionID), item.id, item.slug); err != nil {
			return 0, err
		}
		if _, err := notifications.Dispatch(ctx, tx, notifications.Message{
			UserID:   item.authorID,
			Kind:     "moderation",
			Category: notifications.KindSystem,
			Title:    "作品已按时下架",
			Body:     fmt.Sprintf("《%s》已按计划下架：%s。如有异议可申诉。", item.slug, item.reason),
		}); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	for _, item := range dueList {
		s.log.Info("scheduled content taken down", "content_id", item.id, "slug", item.slug)
	}
	return len(dueList), nil
}
