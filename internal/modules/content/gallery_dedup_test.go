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
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
)

func TestGalleryDuplicateImageReusesAsset(t *testing.T) {
	db, handler, store, userID, contentID := newGalleryDedupHandler(t)
	first := httptest.NewRecorder()
	handler.uploadImage(first, galleryDedupRequest(t, userID, contentID, galleryDedupPNG(t)))
	if first.Code != http.StatusCreated {
		t.Fatalf("first upload status=%d body=%s", first.Code, first.Body.String())
	}
	second := httptest.NewRecorder()
	handler.uploadImage(second, galleryDedupRequest(t, userID, contentID, galleryDedupPNG(t)))
	if second.Code != http.StatusOK {
		t.Fatalf("duplicate upload status=%d body=%s", second.Code, second.Body.String())
	}
	var firstPayload, secondPayload struct {
		Data struct {
			Item GalleryItem `json:"item"`
		} `json:"data"`
	}
	if err := json.Unmarshal(first.Body.Bytes(), &firstPayload); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(second.Body.Bytes(), &secondPayload); err != nil {
		t.Fatal(err)
	}
	if firstPayload.Data.Item.ID == 0 || secondPayload.Data.Item.ID != firstPayload.Data.Item.ID {
		t.Fatalf("duplicate did not reuse asset: first=%d second=%d", firstPayload.Data.Item.ID, secondPayload.Data.Item.ID)
	}
	var assets int
	if err := db.QueryRow(context.Background(), `SELECT count(*) FROM media_assets WHERE content_id=$1`, contentID).Scan(&assets); err != nil {
		t.Fatal(err)
	}
	if assets != 1 || store.count() != 2 {
		t.Fatalf("duplicate created extra resources: assets=%d objects=%d", assets, store.count())
	}
}

func newGalleryDedupHandler(t *testing.T) (*pgxpool.Pool, *Handler, *memoryContentStore, int64, int64) {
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
		VALUES ($1,$2,'x','图集去重测试') RETURNING id`,
		fmt.Sprintf("gdedup%06d", suffix%1_000_000), fmt.Sprintf("gdedup%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'image','图集去重','说明','public','draft','pending',false,false) RETURNING id`,
		fmt.Sprintf("gallery-dedup-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	store := newMemoryContentStore()
	handler := NewHandler(NewService(NewRepository(db)), nil, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	handler.SetImageStore(store, "test-bucket")
	return db, handler, store, userID, contentID
}

func galleryDedupRequest(t *testing.T, userID, contentID int64, data []byte) *http.Request {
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
	request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/contents/%d/images", contentID), &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.SetPathValue("id", fmt.Sprint(contentID))
	return request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: userID}))
}

func galleryDedupPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
