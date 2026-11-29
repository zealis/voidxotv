package seo

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestGetExternalDirectContentURL(t *testing.T) {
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
		VALUES ($1,$2,'x','外链 SEO 测试') RETURNING id`,
		fmt.Sprintf("seoext%06d", suffix%1_000_000), fmt.Sprintf("seoext%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	slug := fmt.Sprintf("external-seo-%d", suffix)
	sourceURL := "https://cdn.example.com/video.mp4"
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,origin,source_url,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','外链 SEO','说明','external_direct',$3,'public','published','approved',true,true) RETURNING id`,
		slug, userID, sourceURL).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	page, err := NewRepository(db, nil, "https://site.example").Get(ctx, slug)
	if err != nil {
		t.Fatal(err)
	}
	if page.ContentURL != sourceURL {
		t.Fatalf("content_url=%q want %q", page.ContentURL, sourceURL)
	}
}
