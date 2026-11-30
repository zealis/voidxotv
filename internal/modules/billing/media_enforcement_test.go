package billing_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
	"github.com/yejie/voidxotv/internal/modules/billing"
	"github.com/yejie/voidxotv/internal/modules/content"
	"github.com/yejie/voidxotv/internal/modules/feed"
	"github.com/yejie/voidxotv/internal/modules/playback"
	"github.com/yejie/voidxotv/internal/modules/seo"
	"github.com/yejie/voidxotv/internal/platform/config"
)

func TestPlaybackRejectsLockedPaidContent(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, _, contentID := newPurchaseContent(t, db, "uploaded")
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 25); err != nil {
		t.Fatal(err)
	}
	var slug string
	if err := db.QueryRow(ctx, `SELECT slug FROM contents WHERE id=$1`, contentID).Scan(&slug); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	contentService := content.NewService(content.NewRepository(db))
	authHandler := auth.NewHandler(nil, config.Config{}, log)
	handler := playback.NewHandler(playback.NewRepository(db), nil, contentService, authHandler, true, log)
	handler.SetAccessChecker(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/c/"+slug+"/playback", nil)
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestFeedPaidGalleryOnlyExposesCoverUntilPurchased(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID, slug := newPaidImageContent(t, db)
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 25); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	contentService := content.NewService(content.NewRepository(db))
	authHandler := auth.NewHandler(nil, config.Config{}, log)
	playbackHandler := playback.NewHandler(nil, nil, contentService, authHandler, true, log)
	handler := feed.NewHandler(feed.NewRepository(db), playbackHandler, nil, contentService, authHandler, true, "newest", 30, log)
	handler.SetAccessChecker(svc)
	entry := feed.Entry{ID: contentID, Slug: slug, Type: "image", Title: "付费图集", AuthorID: authorID, Handle: "000001"}

	locked, err := handler.ComposeForViewer(ctx, entry, true, buyerID)
	if err != nil {
		t.Fatal(err)
	}
	if locked.Unlocked || locked.AccessMode != "coins" || locked.Media.Status != "locked" || len(locked.Images) != 1 {
		t.Fatalf("locked item=%+v", locked)
	}
	if _, err := svc.Unlock(ctx, buyerID, contentID, "feed-gallery-unlock"); err != nil {
		t.Fatal(err)
	}
	unlocked, err := handler.ComposeForViewer(ctx, entry, true, buyerID)
	if err != nil {
		t.Fatal(err)
	}
	if !unlocked.Unlocked || len(unlocked.Images) != 2 || unlocked.Media.Status != "ready" {
		t.Fatalf("unlocked item=%+v", unlocked)
	}
	authorView, err := handler.ComposeForViewer(ctx, entry, true, authorID)
	if err != nil || !authorView.Unlocked || len(authorView.Images) != 2 {
		t.Fatalf("author item=%+v err=%v", authorView, err)
	}
}

func TestFeedLockedPaidVideoHidesPlaybackURL(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, _, contentID := newPurchaseContent(t, db, "external_direct")
	if _, err := db.Exec(ctx, `INSERT INTO content_pricing (content_id, access_mode, price_amount) VALUES ($1, 'coins', 25)`, contentID); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	contentService := content.NewService(content.NewRepository(db))
	authHandler := auth.NewHandler(nil, config.Config{}, log)
	playbackHandler := playback.NewHandler(nil, nil, contentService, authHandler, true, log)
	handler := feed.NewHandler(feed.NewRepository(db), playbackHandler, nil, contentService, authHandler, true, "newest", 30, log)
	handler.SetAccessChecker(billing.NewService(billing.NewRepository(db)))
	item, err := handler.Compose(ctx, feed.Entry{
		ID: contentID, Slug: "locked-video", Type: "video", Title: "付费视频",
		AuthorID: authorID, Handle: "000001", Origin: "external_direct", SourceURL: "https://example.com/video.mp4",
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if item.Unlocked || item.Media.Status != "locked" || item.Media.MediaURL != "" || item.Media.MasterPlaylist != "" || item.SourceURL != "" {
		t.Fatalf("locked video leaked media: %+v", item)
	}
}

func TestPaidGalleryDownloadRequiresEntitlement(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, _, contentID, _ := newPaidImageContent(t, db)
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 25); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	contentService := content.NewService(content.NewRepository(db))
	authHandler := auth.NewHandler(nil, config.Config{}, log)
	handler := content.NewHandler(contentService, authHandler, log)
	store := &enforcementImageStore{}
	handler.SetImageStore(store, "bucket")
	handler.SetAccessChecker(svc)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/contents/%d/images/0/download?format=json", contentID), nil)
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if store.presigns != 0 {
		t.Fatalf("locked download was signed %d times", store.presigns)
	}
}

func TestSEOPaidGalleryOmitsFullMedia(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, _, contentID, slug := newPaidImageContent(t, db)
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 25); err != nil {
		t.Fatal(err)
	}
	repository := seo.NewRepository(db, nil, "https://site.test")
	page, err := repository.Get(ctx, slug)
	if err != nil {
		t.Fatal(err)
	}
	if page.ContentURL != "" || len(page.Images) != 1 || page.ThumbnailURL == "" {
		t.Fatalf("paid SEO page leaked media: %+v", page)
	}
}

func newPaidImageContent(t *testing.T, db *pgxpool.Pool) (int64, int64, int64, string) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	author, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("media-author-%d@example.test", suffix), "x")
	if err != nil {
		t.Fatal(err)
	}
	buyer, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("media-buyer-%d@example.test", suffix), "x")
	if err != nil {
		t.Fatal(err)
	}
	slug := fmt.Sprintf("paid-gallery-%d", suffix)
	var contentID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,origin,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'image','付费图集','','uploaded','public','published','approved',true,true) RETURNING id`,
		slug, author.ID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id IN ($1,$2)`, author.ID, buyer.ID)
	})
	for i := 0; i < 2; i++ {
		var assetID int64
		if err := db.QueryRow(ctx, `
			INSERT INTO media_assets (content_id,kind,position,mime_type,byte_size,processing_status)
			VALUES ($1,'image',$2,'image/jpeg',100,'ready') RETURNING id`, contentID, i).Scan(&assetID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO storage_objects (media_asset_id,driver,bucket,object_key,role)
			VALUES ($1,'local_temp','',$2,'original')`, assetID, fmt.Sprintf("/demo/%s-%d.jpg", slug, i)); err != nil {
			t.Fatal(err)
		}
	}
	return author.ID, buyer.ID, contentID, slug
}

type enforcementImageStore struct {
	presigns int
}

func (*enforcementImageStore) PutBytes(context.Context, string, []byte, string, string) error {
	return nil
}

func (*enforcementImageStore) Remove(context.Context, string) error { return nil }

func (*enforcementImageStore) MediaURL(_ context.Context, key string) (string, error) {
	return key, nil
}

func (s *enforcementImageStore) PresignDownload(context.Context, string, string, time.Duration) (string, error) {
	s.presigns++
	return "https://signed.test/download", nil
}
