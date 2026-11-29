package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
)

type memoryImageStore struct {
	mu             sync.Mutex
	objects        map[string][]byte
	removeAttempts map[string]int
	removeFailures map[string]int
}

func newMemoryImageStore() *memoryImageStore {
	return &memoryImageStore{
		objects:        make(map[string][]byte),
		removeAttempts: make(map[string]int),
		removeFailures: make(map[string]int),
	}
}

func (s *memoryImageStore) PutBytes(_ context.Context, key string, data []byte, _, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = append([]byte(nil), data...)
	return nil
}

func (s *memoryImageStore) Remove(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removeAttempts[key]++
	if s.removeAttempts[key] <= s.removeFailures[key] {
		return fmt.Errorf("injected remove failure")
	}
	delete(s.objects, key)
	return nil
}

func (s *memoryImageStore) MediaURL(_ context.Context, key string) (string, error) {
	return "memory://" + key, nil
}

func (s *memoryImageStore) has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.objects[key]
	return ok
}

func (s *memoryImageStore) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.objects)
}

func (s *memoryImageStore) attempts(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.removeAttempts[key]
}

func newImageTestHandler(t *testing.T) (*pgxpool.Pool, *Handler, *memoryImageStore, int64) {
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
	var userID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','图片上传测试') RETURNING id`,
		fmt.Sprintf("imgtest%06d", suffix%1_000_000), fmt.Sprintf("imgtest%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	store := newMemoryImageStore()
	handler := NewHandler(NewRepository(db), nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	handler.SetImageStore(store)
	return db, handler, store, userID
}

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func imageUploadRequest(t *testing.T, userID int64, path string, data []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "image.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, path, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	return request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))
}

func profilePatchRequest(t *testing.T, userID int64, body string) *http.Request {
	t.Helper()
	request := httptest.NewRequest(http.MethodPatch, "/api/v1/me/profile", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	return request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))
}

func seedImageKey(t *testing.T, db *pgxpool.Pool, userID int64, column, key string) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE event_key=$1`, "image-delete:"+key)
	})
	var query string
	switch column {
	case "avatar_key":
		query = `UPDATE users SET avatar_key=$2 WHERE id=$1`
	case "background_key":
		query = `UPDATE users SET background_key=$2 WHERE id=$1`
	default:
		t.Fatalf("unsupported image key column %q", column)
	}
	if _, err := db.Exec(context.Background(), query, userID, key); err != nil {
		t.Fatal(err)
	}
}

func currentImageKey(t *testing.T, db *pgxpool.Pool, userID int64, column string) string {
	t.Helper()
	var query string
	switch column {
	case "avatar_key":
		query = `SELECT COALESCE(avatar_key,'') FROM users WHERE id=$1`
	case "background_key":
		query = `SELECT COALESCE(background_key,'') FROM users WHERE id=$1`
	default:
		t.Fatalf("unsupported image key column %q", column)
	}
	var key string
	if err := db.QueryRow(context.Background(), query, userID).Scan(&key); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestImageAvatarUploadReplacesOldObject(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := "avatars/old.webp"
	seedImageKey(t, db, userID, "avatar_key", oldKey)
	store.objects[oldKey] = []byte("old")

	recorder := httptest.NewRecorder()
	handler.uploadAvatar(recorder, imageUploadRequest(t, userID, "/api/v1/me/avatar", tinyPNG(t)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	current := currentImageKey(t, db, userID, "avatar_key")
	if current == "" || current == oldKey {
		t.Fatalf("current avatar key=%q", current)
	}
	if !store.has(current) || store.has(oldKey) {
		t.Fatalf("objects=%v current=%q old=%q", store.objects, current, oldKey)
	}
}

func TestImageBackgroundUploadReplacesOldObject(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := "backgrounds/old.webp"
	seedImageKey(t, db, userID, "background_key", oldKey)
	store.objects[oldKey] = []byte("old")

	recorder := httptest.NewRecorder()
	handler.uploadBackground(recorder, imageUploadRequest(t, userID, "/api/v1/me/background", tinyPNG(t)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	current := currentImageKey(t, db, userID, "background_key")
	if current == "" || current == oldKey {
		t.Fatalf("current background key=%q", current)
	}
	if !store.has(current) || store.has(oldKey) {
		t.Fatalf("objects=%v current=%q old=%q", store.objects, current, oldKey)
	}
}

func TestImageBackgroundPresetRemovesOldObject(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := "backgrounds/old.webp"
	seedImageKey(t, db, userID, "background_key", oldKey)
	store.objects[oldKey] = []byte("old")

	recorder := httptest.NewRecorder()
	handler.patchProfile(recorder, profilePatchRequest(t, userID, `{"background_preset":2}`))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if key := currentImageKey(t, db, userID, "background_key"); key != "" {
		t.Fatalf("background key=%q", key)
	}
	var preset int
	if err := db.QueryRow(context.Background(), `SELECT background_preset FROM users WHERE id=$1`, userID).Scan(&preset); err != nil {
		t.Fatal(err)
	}
	if preset != 2 || store.has(oldKey) {
		t.Fatalf("preset=%d old_exists=%v", preset, store.has(oldKey))
	}
}

func TestImageProfileAndBackgroundPresetRollbackTogether(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := fmt.Sprintf("backgrounds/profile-%d.webp", time.Now().UnixNano())
	seedImageKey(t, db, userID, "background_key", oldKey)
	if _, err := db.Exec(context.Background(), `
		UPDATE users SET display_name='旧昵称', bio='旧简介', background_preset=1 WHERE id=$1`, userID); err != nil {
		t.Fatal(err)
	}
	store.objects[oldKey] = []byte("old")
	triggerName := fmt.Sprintf("fail_profile_background_%d", userID)
	functionName := fmt.Sprintf("fail_profile_background_%d", userID)
	if _, err := db.Exec(context.Background(), fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger AS $$
		BEGIN
			IF NEW.id = '%d' AND NEW.background_preset = 2 AND NEW.display_name = '新昵称' THEN
				RAISE EXCEPTION 'forced background preset failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`, functionName, userID)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON users`, triggerName))
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, functionName))
	})
	if _, err := db.Exec(context.Background(), fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE UPDATE ON users
		FOR EACH ROW EXECUTE FUNCTION %s()`, triggerName, functionName)); err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	handler.patchProfile(recorder, profilePatchRequest(t, userID, `{"display_name":"新昵称","bio":"新简介","background_preset":2}`))
	if recorder.Code < 400 {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var displayName, bio, backgroundKey string
	var preset int
	if err := db.QueryRow(context.Background(), `
		SELECT display_name, bio, COALESCE(background_key,''), background_preset FROM users WHERE id=$1`, userID).
		Scan(&displayName, &bio, &backgroundKey, &preset); err != nil {
		t.Fatal(err)
	}
	if displayName != "旧昵称" || bio != "旧简介" || backgroundKey != oldKey || preset != 1 {
		t.Fatalf("partial commit: name=%q bio=%q background=%q preset=%d", displayName, bio, backgroundKey, preset)
	}
}

func TestImageBackgroundDeleteRemovesOldObject(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := "backgrounds/old.webp"
	seedImageKey(t, db, userID, "background_key", oldKey)
	store.objects[oldKey] = []byte("old")
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/me/background", nil)
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))

	recorder := httptest.NewRecorder()
	handler.deleteBackground(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if key := currentImageKey(t, db, userID, "background_key"); key != "" || store.has(oldKey) {
		t.Fatalf("key=%q old_exists=%v", key, store.has(oldKey))
	}
}

func TestImageDeleteRetriesOldObjectRemoval(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := "backgrounds/retry.webp"
	seedImageKey(t, db, userID, "background_key", oldKey)
	store.objects[oldKey] = []byte("old")
	store.removeFailures[oldKey] = 2
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/me/background", nil)
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))

	recorder := httptest.NewRecorder()
	handler.deleteBackground(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if attempts := store.attempts(oldKey); attempts != 3 || store.has(oldKey) {
		t.Fatalf("attempts=%d old_exists=%v", attempts, store.has(oldKey))
	}
}

func TestImageConcurrentAvatarUploadsLeaveOnlyCurrentObject(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := "avatars/old.webp"
	seedImageKey(t, db, userID, "avatar_key", oldKey)
	store.objects[oldKey] = []byte("old")
	ctx := context.Background()
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	var lockedID int64
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&lockedID); err != nil {
		t.Fatal(err)
	}

	startUpload := func(request *http.Request) <-chan error {
		result := make(chan error, 1)
		go func() {
			recorder := httptest.NewRecorder()
			handler.uploadAvatar(recorder, request)
			if recorder.Code != http.StatusOK {
				result <- fmt.Errorf("status=%d body=%s", recorder.Code, recorder.Body.String())
				return
			}
			result <- nil
		}()
		return result
	}
	waitForObjectCount := func(want int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if store.count() == want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("object count=%d want=%d", store.count(), want)
	}
	waitForLockedQueries := func(want int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			var count int
			if err := db.QueryRow(ctx, `
				SELECT count(*) FROM pg_stat_activity
				WHERE datname=current_database() AND state='active'
				  AND wait_event_type='Lock' AND query LIKE '%avatar_key%'`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count >= want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("locked avatar queries did not reach %d", want)
	}

	firstRequest := imageUploadRequest(t, userID, "/api/v1/me/avatar", tinyPNG(t))
	secondRequest := imageUploadRequest(t, userID, "/api/v1/me/avatar", tinyPNG(t))
	first := startUpload(firstRequest)
	waitForObjectCount(2)
	waitForLockedQueries(1)
	second := startUpload(secondRequest)
	waitForObjectCount(3)
	waitForLockedQueries(2)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-first; err != nil {
		t.Fatal(err)
	}
	if err := <-second; err != nil {
		t.Fatal(err)
	}

	current := currentImageKey(t, db, userID, "avatar_key")
	if current == "" || current == oldKey || store.count() != 1 || !store.has(current) {
		t.Fatalf("current=%q objects=%v", current, store.objects)
	}
}

func TestImageDeleteFailureLeavesPendingOutboxForWorker(t *testing.T) {
	db, handler, store, userID := newImageTestHandler(t)
	oldKey := fmt.Sprintf("backgrounds/outbox-%d.webp", time.Now().UnixNano())
	seedImageKey(t, db, userID, "background_key", oldKey)
	store.objects[oldKey] = []byte("old")
	store.removeFailures[oldKey] = 3
	requestCtx, cancel := context.WithCancel(context.Background())
	request := httptest.NewRequest(http.MethodDelete, "/api/v1/me/background", nil).WithContext(requestCtx)
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))

	recorder := httptest.NewRecorder()
	handler.deleteBackground(recorder, request)
	cancel()
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if !store.has(oldKey) {
		t.Fatal("old object should remain after injected delete failures")
	}
	var status string
	if err := db.QueryRow(context.Background(), `
		SELECT status FROM outbox_events WHERE event_key=$1`, "image-delete:"+oldKey).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("cleanup event status=%q", status)
	}

	store.removeFailures[oldKey] = 0
	runner := NewCleanupRunner(db, store, 3, slog.New(slog.NewTextHandler(io.Discard, nil)))
	worked, err := runner.RunOnce(context.Background())
	if err != nil || !worked {
		t.Fatalf("cleanup runner worked=%v err=%v", worked, err)
	}
	if store.has(oldKey) {
		t.Fatal("worker did not remove stale object")
	}
	if err := db.QueryRow(context.Background(), `
		SELECT status FROM outbox_events WHERE event_key=$1`, "image-delete:"+oldKey).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "done" {
		t.Fatalf("cleanup event status=%q", status)
	}
}

func TestImageCleanupRunnerDefersFailedDelete(t *testing.T) {
	db, _, store, _ := newImageTestHandler(t)
	key := fmt.Sprintf("backgrounds/retry-worker-%d.webp", time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE event_key=$1`, "image-delete:"+key)
	})
	store.objects[key] = []byte("old")
	store.removeFailures[key] = 1
	if _, err := db.Exec(context.Background(), `
		INSERT INTO outbox_events (event_key,event_type,payload)
		VALUES ($1,'image.delete',jsonb_build_object('key',$2::text))`, "image-delete:"+key, key); err != nil {
		t.Fatal(err)
	}
	runner := NewCleanupRunner(db, store, 3, slog.New(slog.NewTextHandler(io.Discard, nil)))
	worked, err := runner.RunOnce(context.Background())
	if err != nil || !worked {
		t.Fatalf("cleanup runner worked=%v err=%v", worked, err)
	}
	var status string
	var attempts int
	var nextAttempt time.Time
	if err := db.QueryRow(context.Background(), `
		SELECT status, attempts, next_attempt_at FROM outbox_events WHERE event_key=$1`, "image-delete:"+key).
		Scan(&status, &attempts, &nextAttempt); err != nil {
		t.Fatal(err)
	}
	if status != "pending" || attempts != 1 || !nextAttempt.After(time.Now()) {
		t.Fatalf("status=%q attempts=%d next=%v", status, attempts, nextAttempt)
	}
}

func TestImageCleanupRunnerDeletesMediaCover(t *testing.T) {
	db, _, store, _ := newImageTestHandler(t)
	key := fmt.Sprintf("media/%d/v1/poster-%d.webp", time.Now().UnixNano(), time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE event_key=$1`, "image-delete:"+key)
	})
	store.objects[key] = []byte("old cover")
	if _, err := db.Exec(context.Background(), `
		INSERT INTO outbox_events (event_key,event_type,payload)
		VALUES ($1,'image.delete',jsonb_build_object('key',$2::text))`, "image-delete:"+key, key); err != nil {
		t.Fatal(err)
	}
	runner := NewCleanupRunner(db, store, 3, slog.New(slog.NewTextHandler(io.Discard, nil)))
	worked, err := runner.RunOnce(context.Background())
	if err != nil || !worked {
		t.Fatalf("cleanup runner worked=%v err=%v", worked, err)
	}
	if store.has(key) {
		t.Fatal("worker did not remove stale media cover")
	}
	var status string
	if err := db.QueryRow(context.Background(), `
		SELECT status FROM outbox_events WHERE event_key=$1`, "image-delete:"+key).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "done" {
		t.Fatalf("cleanup event status=%q", status)
	}
}

func TestImageBadBackgroundReturnsBadRequest(t *testing.T) {
	_, handler, _, userID := newImageTestHandler(t)
	recorder := httptest.NewRecorder()
	handler.uploadBackground(recorder, imageUploadRequest(t, userID, "/api/v1/me/background", []byte("not an image")))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Error.Code != "invalid_input" {
		t.Fatalf("code=%q", payload.Error.Code)
	}
}
