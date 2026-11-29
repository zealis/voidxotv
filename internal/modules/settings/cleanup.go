package settings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CleanupRunner struct {
	db       *pgxpool.Pool
	store    ImageStore
	attempts int
	log      *slog.Logger
}

func NewCleanupRunner(db *pgxpool.Pool, store ImageStore, maxAttempts int, log *slog.Logger) *CleanupRunner {
	if maxAttempts <= 0 {
		maxAttempts = 8
	}
	return &CleanupRunner{db: db, store: store, attempts: maxAttempts, log: log}
}

func validImageCleanupKey(key string) bool {
	if key == "" || strings.Contains(key, "..") || strings.Contains(key, `\`) {
		return false
	}
	if strings.HasPrefix(key, "avatars/") || strings.HasPrefix(key, "backgrounds/") {
		return true
	}
	if !strings.HasPrefix(key, "media/") {
		return false
	}
	base := path.Base(key)
	return base == "poster.webp" || strings.HasPrefix(base, "poster-")
}

func (r *CleanupRunner) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := r.RunOnce(ctx); err != nil {
				r.log.Error("image cleanup round failed", "error", err)
			}
		}
	}
}

func (r *CleanupRunner) RunOnce(ctx context.Context) (bool, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var eventID int64
	var payload []byte
	var attempts int
	err = tx.QueryRow(ctx, `
		SELECT id, payload, attempts FROM outbox_events
		WHERE event_type = 'image.delete' AND status = 'pending'
		  AND next_attempt_at <= now()
		ORDER BY id
		LIMIT 1
		FOR UPDATE SKIP LOCKED`).Scan(&eventID, &payload, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("settings: claim image cleanup: %w", err)
	}

	var message struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(payload, &message); err != nil || !validImageCleanupKey(message.Key) {
		if _, err := tx.Exec(ctx, `
			UPDATE outbox_events
			SET status = 'failed', attempts = attempts + 1, last_error = 'invalid image cleanup payload', processed_at = now()
			WHERE id = $1`, eventID); err != nil {
			return false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		return true, nil
	}

	cleanupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	removeErr := r.store.Remove(cleanupCtx, message.Key)
	cancel()
	attempts++
	if removeErr != nil {
		status := "pending"
		var nextAttempt any
		if attempts >= r.attempts {
			status = "failed"
		} else {
			backoff := time.Duration(1<<min(attempts, 6)) * time.Minute
			nextAttempt = time.Now().Add(backoff)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE outbox_events
			SET status = $2, attempts = $3, last_error = $4,
			    next_attempt_at = COALESCE($5, next_attempt_at),
			    processed_at = CASE WHEN $2 = 'failed' THEN now() ELSE processed_at END
			WHERE id = $1`, eventID, status, attempts, removeErr.Error(), nextAttempt); err != nil {
			return false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		r.log.Warn("image cleanup deferred", "event_id", eventID, "key", message.Key, "error", removeErr)
		return true, nil
	}

	if _, err := tx.Exec(ctx, `
		UPDATE outbox_events
		SET status = 'done', attempts = $2, last_error = NULL, processed_at = now()
		WHERE id = $1`, eventID, attempts); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
