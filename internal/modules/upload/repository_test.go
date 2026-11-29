package upload

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRepositoryRecordsAndFindsDeduplicatedSource(t *testing.T) {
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
		VALUES ($1,$2,'x','视频去重测试') RETURNING id`,
		fmt.Sprintf("vdedup%06d", suffix%1_000_000), fmt.Sprintf("vdedup%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description)
		VALUES ($1,$2,'video','视频去重','') RETURNING id`, fmt.Sprintf("video-dedup-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	repo := NewRepository(db)
	checksum := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	uploadJobID, _, _, err := repo.CreateTicket(ctx, userID, contentID, fmt.Sprintf("dedup-%d", suffix),
		"source/original.mp4", "multipart-1", "video/mp4", 1234, 1, checksum)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := repo.Complete(ctx, uploadJobID, userID, 1234); err != nil {
		t.Fatal(err)
	}
	objectKey, byteSize, contentType, err := repo.FindSource(ctx, userID, checksum)
	if err != nil {
		t.Fatal(err)
	}
	if objectKey != "source/original.mp4" || byteSize != 1234 || contentType != "video/mp4" {
		t.Fatalf("unexpected source: key=%q size=%d type=%q", objectKey, byteSize, contentType)
	}
	secondJobID, _, _, err := repo.CreateTicket(ctx, userID, contentID, fmt.Sprintf("dedup-second-%d", suffix),
		objectKey, "", "video/mp4", 1234, 0, checksum)
	if err != nil {
		t.Fatal(err)
	}
	_, _, multipartID, declaredSize, partCount, status, err := repo.Load(ctx, secondJobID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if multipartID != "" || declaredSize != 1234 || partCount != 0 || status != "uploaded" {
		t.Fatalf("unexpected dedup ticket: multipart=%q size=%d parts=%d status=%q", multipartID, declaredSize, partCount, status)
	}
}

func TestValidChecksum(t *testing.T) {
	for _, value := range []string{"", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"} {
		if !validChecksum(value) {
			t.Fatalf("expected checksum %q to be valid", value)
		}
	}
	for _, value := range []string{"abc", "gggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggggg"} {
		if validChecksum(value) {
			t.Fatalf("expected checksum %q to be invalid", value)
		}
	}
}
