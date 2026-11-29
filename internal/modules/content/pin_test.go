package content

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPinAllowsMultipleOwnPublishedVideos(t *testing.T) {
	db, userID, firstID, secondID := newPinTestContent(t)
	svc := NewService(NewRepository(db))
	if _, err := svc.Pin(context.Background(), firstID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Pin(context.Background(), secondID, userID); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(context.Background(), `
		SELECT id FROM contents WHERE author_id=$1 AND pinned_at IS NOT NULL
		ORDER BY pinned_at DESC, id DESC`, userID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 || ids[0] != secondID || ids[1] != firstID {
		t.Fatalf("pinned order=%v want [%d %d]", ids, secondID, firstID)
	}
	var events int
	if err := db.QueryRow(context.Background(), `
		SELECT count(*) FROM outbox_events WHERE event_type='content.updated' AND payload->>'content_id'=$1`,
		fmt.Sprint(firstID)).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("pin outbox events=%d", events)
	}
	if err := svc.Delete(context.Background(), firstID, userID); err != nil {
		t.Fatal(err)
	}
	var pinnedAt *time.Time
	if err := db.QueryRow(context.Background(), `SELECT pinned_at FROM contents WHERE id=$1`, firstID).Scan(&pinnedAt); err != nil {
		t.Fatal(err)
	}
	if pinnedAt != nil {
		t.Fatal("deleted content kept pinned_at")
	}
	var deletedAt *time.Time
	if err := db.QueryRow(context.Background(), `SELECT deleted_at FROM contents WHERE id=$1`, firstID).Scan(&deletedAt); err != nil {
		t.Fatal(err)
	}
	if deletedAt == nil {
		t.Fatal("deleted content did not record deleted_at")
	}
}

func TestPinRejectsOtherOwnersAndUnpublishableContent(t *testing.T) {
	db, userID, videoID, _ := newPinTestContent(t)
	svc := NewService(NewRepository(db))
	var otherID int64
	if err := db.QueryRow(context.Background(), `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ('pinother','pinother@example.test','x','其他作者') RETURNING id`).Scan(&otherID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, otherID) })
	if _, err := svc.Pin(context.Background(), videoID, otherID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("other owner pin error=%v", err)
	}
	cases := []struct {
		name       string
		kind       string
		state      string
		visibility string
		origin     string
		sourceURL  string
	}{
		{name: "image", kind: "image", state: "published", visibility: "public", origin: "uploaded"},
		{name: "draft", kind: "video", state: "draft", visibility: "public", origin: "external_direct", sourceURL: "https://example.com/v.mp4"},
		{name: "private", kind: "video", state: "published", visibility: "private", origin: "external_direct", sourceURL: "https://example.com/v.mp4"},
		{name: "unplayable", kind: "video", state: "published", visibility: "public", origin: "uploaded"},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var id int64
			if err := db.QueryRow(context.Background(), `
				INSERT INTO contents (slug,author_id,type,title,description,origin,source_url,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
				VALUES ($1,$2,$3,'置顶边界','',$4,$5,$6,$7,'approved',true,true) RETURNING id`,
				fmt.Sprintf("pin-edge-%d-%d", time.Now().UnixNano(), i), userID, tc.kind, tc.origin, tc.sourceURL, tc.visibility, tc.state).Scan(&id); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.Pin(context.Background(), id, userID); !errors.Is(err, ErrNotPinnable) {
				t.Fatalf("pin error=%v want ErrNotPinnable", err)
			}
		})
	}
}

func TestListByAuthorPinnedFirst(t *testing.T) {
	db, userID, firstID, _ := newPinTestContent(t)
	svc := NewService(NewRepository(db))
	if _, err := svc.Pin(context.Background(), firstID, userID); err != nil {
		t.Fatal(err)
	}
	items, _, err := NewRepository(db).ListByAuthor(context.Background(), userID, 10, 0, "", "desc")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != firstID || items[0].PinnedAt == nil {
		t.Fatalf("unexpected own works order: %+v", items)
	}
}

func newPinTestContent(t *testing.T) (*pgxpool.Pool, int64, int64, int64) {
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
	var userID, firstID, secondID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','置顶测试') RETURNING id`,
		fmt.Sprintf("pinuser%06d", suffix%1_000_000), fmt.Sprintf("pinuser%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		var id int64
		if err := db.QueryRow(ctx, `
			INSERT INTO contents (slug,author_id,type,title,description,origin,source_url,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
			VALUES ($1,$2,'video',$3,'','external_direct','https://example.com/video.mp4','public','published','approved',true,true) RETURNING id`,
			fmt.Sprintf("pin-video-%d-%d", suffix, i), userID, fmt.Sprintf("置顶视频%d", i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			firstID = id
		} else {
			secondID = id
		}
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE payload->>'content_id' IN ($1,$2)`, fmt.Sprint(firstID), fmt.Sprint(secondID))
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE author_id=$1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	return db, userID, firstID, secondID
}
