package content

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
)

func TestSetCoverEnqueuesOldPosterDelete(t *testing.T) {
	db, handler, store, userID, contentID, oldKey := newCoverTestHandler(t)
	recorder := httptest.NewRecorder()
	handler.setCover(recorder, coverUploadRequest(t, userID, contentID, coverTestPNG(t)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}

	var payload []byte
	if err := db.QueryRow(context.Background(), `
		SELECT manifest::text FROM artifact_manifests WHERE content_id=$1`, contentID).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Files []struct {
			Key string `json:"key"`
		} `json:"files"`
	}
	if err := json.Unmarshal(payload, &manifest); err != nil {
		t.Fatal(err)
	}
	var newKey string
	for _, file := range manifest.Files {
		if file.Key == oldKey {
			t.Fatal("old poster remained in manifest")
		}
		if strings.HasPrefix(file.Key, "media/") && strings.Contains(file.Key, "/poster-") {
			newKey = file.Key
		}
	}
	if newKey == "" || !store.has(newKey) {
		t.Fatalf("new poster missing: key=%q objects=%d", newKey, store.count())
	}
	var status string
	if err := db.QueryRow(context.Background(), `
		SELECT status FROM outbox_events WHERE event_key=$1`, "image-delete:"+oldKey).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("cleanup event status=%q", status)
	}
	if !store.has(oldKey) {
		t.Fatal("old poster must remain until the cleanup worker commits")
	}
}

func TestSetCoverCleanupOutboxFailureRollsBack(t *testing.T) {
	db, handler, store, userID, contentID, oldKey := newCoverTestHandler(t)
	triggerName := fmt.Sprintf("fail_cover_delete_%d", contentID)
	functionName := fmt.Sprintf("fail_cover_delete_%d", contentID)
	if _, err := db.Exec(context.Background(), fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger AS $$
		BEGIN
			IF NEW.event_type = 'image.delete' AND NEW.payload->>'key' = '%s' THEN
				RAISE EXCEPTION 'forced cover cleanup failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`, functionName, oldKey)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON outbox_events`, triggerName))
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, functionName))
	})
	if _, err := db.Exec(context.Background(), fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE INSERT ON outbox_events
		FOR EACH ROW EXECUTE FUNCTION %s()`, triggerName, functionName)); err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	handler.setCover(recorder, coverUploadRequest(t, userID, contentID, coverTestPNG(t)))
	if recorder.Code < http.StatusInternalServerError {
		t.Fatalf("expected cleanup outbox failure, status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload []byte
	if err := db.QueryRow(context.Background(), `
		SELECT manifest::text FROM artifact_manifests WHERE content_id=$1`, contentID).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), oldKey) {
		t.Fatal("manifest changed despite cleanup outbox failure")
	}
	if !store.has(oldKey) || store.count() != 1 {
		t.Fatalf("objects after rollback=%d old=%v", store.count(), store.has(oldKey))
	}
	var events int
	if err := db.QueryRow(context.Background(), `
		SELECT count(*) FROM outbox_events WHERE event_key=$1`, "image-delete:"+oldKey).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 0 {
		t.Fatalf("cleanup events after rollback=%d", events)
	}
}

func newCoverTestHandler(t *testing.T) (*pgxpool.Pool, *Handler, *memoryContentStore, int64, int64, string) {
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
		VALUES ($1,$2,'x','封面事务测试') RETURNING id`,
		fmt.Sprintf("covertx%06d", suffix%1_000_000), fmt.Sprintf("covertx%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','封面事务','说明','public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("cover-tx-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	oldKey := fmt.Sprintf("media/%d/v1/poster-old.webp", contentID)
	coverKey := fmt.Sprintf("media/%d/v1/cover-1280x720.webp", contentID)
	manifest, err := json.Marshal(map[string]any{
		"duration_ms": 1000,
		"files": []any{
			map[string]any{"key": coverKey, "content_type": "image/webp", "byte_size": 10},
			map[string]any{"key": oldKey, "content_type": "image/webp", "byte_size": 10},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var uploadID, jobID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO upload_jobs (content_id,owner_id,idempotency_key,object_key,mime_type,byte_size,status)
		VALUES ($1,$2,$3,$4,'video/mp4',10,'uploaded') RETURNING id`,
		contentID, userID, fmt.Sprintf("cover-upload-%d", suffix), fmt.Sprintf("media/%d/source.mp4", contentID)).Scan(&uploadID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO transcode_jobs (upload_id,content_id,status) VALUES ($1,$2,'published') RETURNING id`,
		uploadID, contentID).Scan(&jobID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO artifact_manifests (job_id,content_id,profile_version,manifest)
		VALUES ($1,$2,'test',$3::jsonb)`, jobID, contentID, manifest); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `
			DELETE FROM outbox_events WHERE payload->>'content_id'=$1 OR payload->>'key'=$2`,
			fmt.Sprint(contentID), oldKey)
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	store := newMemoryContentStore()
	store.objects[oldKey] = []byte("old cover")
	handler := NewHandler(NewService(NewRepository(db)), nil, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	handler.SetImageStore(store, "test-bucket")
	return db, handler, store, userID, contentID, oldKey
}

func coverUploadRequest(t *testing.T, userID, contentID int64, data []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "cover.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/contents/%d/cover", contentID), &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.SetPathValue("id", fmt.Sprint(contentID))
	return request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))
}

func coverTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
