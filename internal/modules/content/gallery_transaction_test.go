package content

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
	"github.com/yejie/voidxotv/internal/platform/database"
)

type memoryContentStore struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func newMemoryContentStore() *memoryContentStore {
	return &memoryContentStore{objects: make(map[string][]byte)}
}

func (s *memoryContentStore) PutBytes(_ context.Context, key string, data []byte, _, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), data...)
	return nil
}

func (s *memoryContentStore) Remove(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.objects, key)
	return nil
}

func (s *memoryContentStore) MediaURL(_ context.Context, key string) (string, error) {
	return "memory://" + key, nil
}

func (s *memoryContentStore) PresignDownload(_ context.Context, key, _ string, _ time.Duration) (string, error) {
	return "memory://" + key, nil
}

func (s *memoryContentStore) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.objects)
}

func (s *memoryContentStore) has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[key]
	return ok
}

func TestGalleryRemoveOutboxFailureRollsBack(t *testing.T) {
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
		VALUES ($1,$2,'x','图集删除事务') RETURNING id`,
		fmt.Sprintf("gallerydel%06d", suffix%1_000_000), fmt.Sprintf("gallerydel%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'image','图集删除事务','说明','public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("gallery-del-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	var assetID int64
	for i := 0; i < 3; i++ {
		if err := db.QueryRow(ctx, `
			INSERT INTO media_assets (content_id,kind,position,mime_type,byte_size,processing_status)
			VALUES ($1,'image',$2,'image/png',10,'ready') RETURNING id`, contentID, i).Scan(&assetID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO storage_objects (media_asset_id,driver,bucket,object_key,byte_size,role)
			VALUES ($1,'s3','test-bucket',$2,10,'original')`, assetID, fmt.Sprintf("gallery/%d/%d.png", contentID, i)); err != nil {
			t.Fatal(err)
		}
	}
	triggerName := fmt.Sprintf("fail_gallery_delete_outbox_%d", contentID)
	functionName := fmt.Sprintf("fail_gallery_delete_outbox_%d", contentID)
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger AS $$
		BEGIN
			IF NEW.event_type = 'content.updated' AND NEW.payload->>'content_id' = '%d' THEN
				RAISE EXCEPTION 'forced outbox failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`, functionName, contentID)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON outbox_events`, triggerName))
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, functionName))
	})
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE INSERT ON outbox_events
		FOR EACH ROW EXECUTE FUNCTION %s()`, triggerName, functionName)); err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(NewService(NewRepository(db)), nil, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	err = database.WithTx(ctx, db, func(tx pgx.Tx) error {
		_, _, _, _, err := handler.removeGalleryImageTx(ctx, tx, contentID, assetID, userID)
		return err
	})
	if err == nil {
		t.Fatal("expected outbox insert to fail")
	}
	var assets, objects int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM media_assets WHERE content_id=$1`, contentID).Scan(&assets); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM storage_objects WHERE media_asset_id=$1`, assetID).Scan(&objects); err != nil {
		t.Fatal(err)
	}
	if assets != 3 || objects != 1 {
		t.Fatalf("partial commit: assets=%d objects=%d", assets, objects)
	}
}

func TestGalleryUploadOutboxFailureRollsBack(t *testing.T) {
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
		VALUES ($1,$2,'x','图集事务测试') RETURNING id`,
		fmt.Sprintf("gallerytx%06d", suffix%1_000_000), fmt.Sprintf("gallerytx%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'image','图集事务','说明','public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("gallery-tx-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	triggerName := fmt.Sprintf("fail_gallery_outbox_%d", contentID)
	functionName := fmt.Sprintf("fail_gallery_outbox_%d", contentID)
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger AS $$
		BEGIN
			IF NEW.event_type = 'content.updated' AND NEW.payload->>'content_id' = '%d' THEN
				RAISE EXCEPTION 'forced outbox failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`, functionName, contentID)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON outbox_events`, triggerName))
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, functionName))
	})
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE INSERT ON outbox_events
		FOR EACH ROW EXECUTE FUNCTION %s()`, triggerName, functionName)); err != nil {
		t.Fatal(err)
	}

	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	var imageBytes bytes.Buffer
	if err := png.Encode(&imageBytes, img); err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "image.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(imageBytes.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/contents/%d/images", contentID), &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.SetPathValue("id", fmt.Sprint(contentID))
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))
	store := newMemoryContentStore()
	handler := NewHandler(NewService(NewRepository(db)), nil, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	handler.SetImageStore(store, "test-bucket")
	recorder := httptest.NewRecorder()
	handler.uploadImage(recorder, request)
	if recorder.Code < 400 {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var assets int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM media_assets WHERE content_id=$1`, contentID).Scan(&assets); err != nil {
		t.Fatal(err)
	}
	if assets != 0 || store.count() != 0 {
		t.Fatalf("partial commit: assets=%d objects=%d", assets, store.count())
	}
}
