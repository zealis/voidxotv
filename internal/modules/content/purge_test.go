package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type purgeMemoryStore struct {
	removed   map[string]bool
	failKey   string
	failTimes int
}

func (s *purgeMemoryStore) Remove(_ context.Context, key string) error {
	if key == s.failKey && s.failTimes > 0 {
		s.failTimes--
		return errors.New("injected remove failure")
	}
	s.removed[key] = true
	return nil
}

func TestPurgeRunnerDeletesExpiredContentAndObjects(t *testing.T) {
	db, userID, contentID, keys := newPurgeTestContent(t, time.Now().Add(-8*24*time.Hour))
	store := &purgeMemoryStore{removed: make(map[string]bool)}
	runner := NewPurgeRunner(db, store, 7, slog.New(slog.NewTextHandler(io.Discard, nil)))
	count, err := runner.RunOnce(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("purge count=%d err=%v", count, err)
	}
	assertContentGone(t, db, contentID)
	for _, key := range keys {
		if !store.removed[key] {
			t.Fatalf("object %q was not removed", key)
		}
	}
	_ = userID
}

func TestPurgeRunnerKeepsSharedSource(t *testing.T) {
	db, userID, contentID, keys := newPurgeTestContent(t, time.Now().Add(-8*24*time.Hour))
	var otherID int64
	if err := db.QueryRow(context.Background(), `
		INSERT INTO contents (slug,author_id,type,title,description,origin,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','共享源','','uploaded','public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("purge-shared-%d", time.Now().UnixNano()), userID).Scan(&otherID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), `
		INSERT INTO upload_jobs (content_id,owner_id,idempotency_key,object_key,mime_type,byte_size,status)
		VALUES ($1,$2,$3,$4,'video/mp4',10,'uploaded')`, otherID, userID, fmt.Sprintf("shared-%d", time.Now().UnixNano()), keys[0]); err != nil {
		t.Fatal(err)
	}
	store := &purgeMemoryStore{removed: make(map[string]bool)}
	runner := NewPurgeRunner(db, store, 7, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := runner.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	assertContentGone(t, db, contentID)
	if store.removed[keys[0]] {
		t.Fatal("shared source object was deleted")
	}
	for _, key := range keys[1:] {
		if !store.removed[key] {
			t.Fatalf("private object %q was not removed", key)
		}
	}
	if err := db.QueryRow(context.Background(), `SELECT id FROM contents WHERE id=$1`, otherID).Scan(&otherID); err != nil {
		t.Fatalf("shared content missing: %v", err)
	}
}

func TestPurgeRunnerRetainsNotDueContent(t *testing.T) {
	db, _, contentID, _ := newPurgeTestContent(t, time.Now())
	store := &purgeMemoryStore{removed: make(map[string]bool)}
	runner := NewPurgeRunner(db, store, 7, slog.New(slog.NewTextHandler(io.Discard, nil)))
	count, err := runner.RunOnce(context.Background())
	if err != nil || count != 0 {
		t.Fatalf("purge count=%d err=%v", count, err)
	}
	if err := db.QueryRow(context.Background(), `SELECT id FROM contents WHERE id=$1`, contentID).Scan(&contentID); err != nil {
		t.Fatalf("not-due content missing: %v", err)
	}
}

func TestPurgeRunnerRetriesAfterStoreFailure(t *testing.T) {
	db, _, contentID, keys := newPurgeTestContent(t, time.Now().Add(-8*24*time.Hour))
	store := &purgeMemoryStore{removed: make(map[string]bool), failKey: keys[0], failTimes: 1}
	runner := NewPurgeRunner(db, store, 7, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := runner.RunOnce(context.Background()); err == nil {
		t.Fatal("expected store failure")
	}
	if err := db.QueryRow(context.Background(), `SELECT id FROM contents WHERE id=$1`, contentID).Scan(&contentID); err != nil {
		t.Fatalf("content removed after failed purge: %v", err)
	}
	if _, err := runner.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	assertContentGone(t, db, contentID)
}

func newPurgeTestContent(t *testing.T, deletedAt time.Time) (*pgxpool.Pool, int64, int64, []string) {
	t.Helper()
	dsn := os.Getenv("YJ_DATABASE_URL")
	if dsn == "" {
		t.Skip("YJ_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	suffix := time.Now().UnixNano()
	var userID, contentID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','清理测试') RETURNING id`,
		fmt.Sprintf("purge%06d", suffix%1_000_000), fmt.Sprintf("purge%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,origin,visibility,publish_state,review_status,feed_eligible,recommend_eligible,deleted_at)
		VALUES ($1,$2,'video','待清理','','uploaded','public','deleted','taken_down',false,false,$3) RETURNING id`,
		fmt.Sprintf("purge-content-%d", suffix), userID, deletedAt).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	keys := []string{
		fmt.Sprintf("uploads/%d/source", userID),
		fmt.Sprintf("media/%d/v1/master.m3u8", contentID),
		fmt.Sprintf("media/%d/v1/poster.webp", contentID),
		fmt.Sprintf("images/%d/original.png", contentID),
		fmt.Sprintf("images/%d/display.webp", contentID),
	}
	var uploadID, jobID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO upload_jobs (content_id,owner_id,idempotency_key,object_key,mime_type,byte_size,status)
		VALUES ($1,$2,$3,$4,'video/mp4',10,'uploaded') RETURNING id`,
		contentID, userID, fmt.Sprintf("purge-upload-%d", suffix), keys[0]).Scan(&uploadID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO transcode_jobs (upload_id,content_id,status) VALUES ($1,$2,'published') RETURNING id`,
		uploadID, contentID).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	manifest, _ := json.Marshal(map[string]any{"files": []any{
		map[string]any{"key": keys[1]}, map[string]any{"key": keys[2]},
	}})
	if _, err := db.Exec(ctx, `
		INSERT INTO artifact_manifests (job_id,content_id,profile_version,manifest)
		VALUES ($1,$2,'test',$3::jsonb)`, jobID, contentID, manifest); err != nil {
		t.Fatal(err)
	}
	var assetID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO media_assets (content_id,kind,position,mime_type,byte_size,processing_status)
		VALUES ($1,'image',0,'image/png',10,'ready') RETURNING id`, contentID).Scan(&assetID); err != nil {
		t.Fatal(err)
	}
	for i, key := range keys[3:] {
		if _, err := db.Exec(ctx, `
			INSERT INTO storage_objects (media_asset_id,driver,bucket,object_key,byte_size,role)
			VALUES ($1,'s3','test',$2,10,$3)`, assetID, key, []string{"original", "display"}[i]); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	return db, userID, contentID, keys
}

func assertContentGone(t *testing.T, db *pgxpool.Pool, contentID int64) {
	t.Helper()
	var count int
	if err := db.QueryRow(context.Background(), `SELECT count(*) FROM contents WHERE id=$1`, contentID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("content %d still exists", contentID)
	}
}
