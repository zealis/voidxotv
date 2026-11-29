package upload

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"github.com/yejie/voidxotv/internal/modules/auth"
	"github.com/yejie/voidxotv/internal/platform/config"
)

type fakeMultipartStore struct {
	newMultipartCalls int
	presignCalls      int
	parts             []minio.ObjectPart
}

func (s *fakeMultipartStore) NewMultipart(context.Context, string, string) (string, error) {
	s.newMultipartCalls++
	return "unexpected", nil
}

func (s *fakeMultipartStore) PresignPart(_ context.Context, _, _ string, part int) (string, error) {
	s.presignCalls++
	return fmt.Sprintf("https://presigned.example/%d", part), nil
}

func (s *fakeMultipartStore) ListParts(context.Context, string, string) ([]minio.ObjectPart, error) {
	return s.parts, nil
}

func (s *fakeMultipartStore) CompleteMultipart(context.Context, string, string, []minio.CompletePart) error {
	return nil
}

func (s *fakeMultipartStore) Stat(context.Context, string) (minio.ObjectInfo, error) {
	return minio.ObjectInfo{Size: 1234}, nil
}

func TestResumeTicketListsCompletedParts(t *testing.T) {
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
	var userID, contentID, uploadJobID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','续传测试') RETURNING id`,
		fmt.Sprintf("resume%06d", suffix%1_000_000), fmt.Sprintf("resume%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description)
		VALUES ($1,$2,'video','续传','') RETURNING id`, fmt.Sprintf("resume-content-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO upload_jobs (content_id,owner_id,idempotency_key,object_key,mime_type,byte_size,status,multipart_upload_id,part_count)
		VALUES ($1,$2,$3,'source/resume.mp4','video/mp4',20000000,'pending','multipart-resume',2) RETURNING id`,
		contentID, userID, fmt.Sprintf("resume-%d", suffix)).Scan(&uploadJobID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	store := &fakeMultipartStore{parts: []minio.ObjectPart{{PartNumber: 1, ETag: `"etag-1"`, Size: 8388608}}}
	handler := NewHandler(NewRepository(db), store, nil, nil, config.Config{MaxUploadBytes: 2048}, nil)
	request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/uploads/%d/resume", uploadJobID), nil)
	request.SetPathValue("id", fmt.Sprint(uploadJobID))
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))
	recorder := httptest.NewRecorder()
	handler.resume(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Data Ticket `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Data.Parts) != 2 || len(payload.Data.CompletedParts) != 1 || payload.Data.CompletedParts[0].PartNumber != 1 {
		t.Fatalf("unexpected resume ticket: %+v", payload.Data)
	}
	if store.presignCalls != 2 {
		t.Fatalf("presign calls=%d want 2", store.presignCalls)
	}
}

func TestCreateTicketUsesDeduplicatedSource(t *testing.T) {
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
		VALUES ($1,$2,'x','视频秒传测试') RETURNING id`,
		fmt.Sprintf("vsec%06d", suffix%1_000_000), fmt.Sprintf("vsec%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description)
		VALUES ($1,$2,'video','视频秒传','') RETURNING id`, fmt.Sprintf("video-seconds-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	checksum := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if _, err := db.Exec(ctx, `
		INSERT INTO upload_sources (owner_id,checksum,object_key,byte_size,content_type)
		VALUES ($1,$2,'source/existing.mp4',1234,'video/mp4')`, userID, checksum); err != nil {
		t.Fatal(err)
	}
	store := &fakeMultipartStore{}
	handler := NewHandler(NewRepository(db), store, nil, nil, config.Config{MaxUploadBytes: 2048}, nil)
	body, err := json.Marshal(map[string]any{
		"content_type": "video/mp4", "byte_size": 1234,
		"idempotency_key": fmt.Sprintf("seconds-%d", suffix), "checksum": checksum,
		"content_id": contentID,
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/uploads", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))
	recorder := httptest.NewRecorder()
	handler.create(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Data Ticket `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Data.Deduplicated || len(payload.Data.Parts) != 0 || payload.Data.UploadID != "" {
		t.Fatalf("unexpected ticket: %+v", payload.Data)
	}
	if store.newMultipartCalls != 0 {
		t.Fatalf("deduplicated request created %d multipart uploads", store.newMultipartCalls)
	}
}
