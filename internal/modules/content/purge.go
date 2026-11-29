package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PurgeStore interface {
	Remove(ctx context.Context, key string) error
}

type PurgeRunner struct {
	db            *pgxpool.Pool
	store         PurgeStore
	retentionDays int
	log           *slog.Logger
}

func NewPurgeRunner(db *pgxpool.Pool, store PurgeStore, retentionDays int, log *slog.Logger) *PurgeRunner {
	if retentionDays < 1 {
		retentionDays = 7
	}
	return &PurgeRunner{db: db, store: store, retentionDays: retentionDays, log: log}
}

func (r *PurgeRunner) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			count, err := r.RunOnce(ctx)
			if err != nil {
				r.log.Error("content purge round failed", "error", err)
				continue
			}
			if count > 0 {
				r.log.Info("content purge completed", "count", count)
			}
		}
	}
}

func (r *PurgeRunner) RunOnce(ctx context.Context) (int, error) {
	total := 0
	for total < 20 {
		count, err := r.purgeOne(ctx)
		if err != nil {
			return total, err
		}
		if count == 0 {
			return total, nil
		}
		total += count
	}
	return total, nil
}

func (r *PurgeRunner) purgeOne(ctx context.Context) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var contentID int64
	err = tx.QueryRow(ctx, `
		SELECT id FROM contents
		WHERE publish_state = 'deleted' AND deleted_at IS NOT NULL
		  AND deleted_at <= now() - ($1 * interval '1 day')
		ORDER BY deleted_at, id
		LIMIT 1
		FOR UPDATE SKIP LOCKED`, r.retentionDays).Scan(&contentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	keys, err := r.collectKeys(ctx, tx, contentID)
	if err != nil {
		return 0, err
	}
	for key := range keys {
		if err := r.store.Remove(ctx, key); err != nil {
			return 0, fmt.Errorf("purge content %d object %q: %w", contentID, key, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM contents WHERE id=$1`, contentID); err != nil {
		return 0, fmt.Errorf("purge content %d row: %w", contentID, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	r.log.Info("content physically purged", "content_id", contentID, "objects", len(keys))
	return 1, nil
}

func (r *PurgeRunner) collectKeys(ctx context.Context, tx pgx.Tx, contentID int64) (map[string]struct{}, error) {
	keys := make(map[string]struct{})
	add := func(key string) {
		if key != "" {
			keys[key] = struct{}{}
		}
	}

	rows, err := tx.Query(ctx, `
		SELECT DISTINCT object_key FROM upload_jobs
		WHERE content_id=$1 AND object_key<>''`, contentID)
	if err != nil {
		return nil, err
	}
	var sources []string
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return nil, err
		}
		sources = append(sources, key)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for _, key := range sources {
		var shared int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM upload_jobs WHERE object_key=$1 AND content_id<>$2`,
			key, contentID).Scan(&shared); err != nil {
			return nil, err
		}
		if shared == 0 {
			add(key)
		}
	}

	rows, err = tx.Query(ctx, `
		SELECT manifest::text FROM artifact_manifests WHERE content_id=$1`, contentID)
	if err != nil {
		return nil, err
	}
	var manifests []string
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			rows.Close()
			return nil, err
		}
		manifests = append(manifests, payload)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for _, payload := range manifests {
		var manifest struct {
			Files []struct {
				Key string `json:"key"`
			} `json:"files"`
		}
		if err := json.Unmarshal([]byte(payload), &manifest); err != nil {
			return nil, fmt.Errorf("parse manifest for content %d: %w", contentID, err)
		}
		for _, file := range manifest.Files {
			add(file.Key)
		}
	}

	rows, err = tx.Query(ctx, `
		SELECT s.object_key
		FROM media_assets m JOIN storage_objects s ON s.media_asset_id=m.id
		WHERE m.content_id=$1 AND s.driver='s3' AND s.object_key<>''`, contentID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return nil, err
		}
		add(key)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	rows, err = tx.Query(ctx, `
		SELECT object_key FROM playback_sources
		WHERE content_id=$1 AND object_key<>''`, contentID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return nil, err
		}
		add(key)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	return keys, nil
}
