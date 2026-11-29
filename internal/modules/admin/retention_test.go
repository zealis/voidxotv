package admin

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestTakeDownRecordsDeletedAt(t *testing.T) {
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
	var adminID, userID, contentID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO admin_users (email,password_hash,role) VALUES ($1,'x','super_admin') RETURNING id`,
		fmt.Sprintf("retentionadmin%d@example.test", suffix)).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name) VALUES ($1,$2,'x','保留期测试') RETURNING id`,
		fmt.Sprintf("retention%06d", suffix%1_000_000), fmt.Sprintf("retention%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','保留期','说明','public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("retention-content-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE contents SET pinned_at=now() WHERE id=$1`, contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE payload->>'content_id'=$1`, fmt.Sprint(contentID))
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_audit_logs WHERE admin_id=$1`, adminID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_users WHERE id=$1`, adminID)
	})
	if _, err := NewRepository(db).ApplyDecision(ctx, contentID, adminID, "take_down", "测试下架"); err != nil {
		t.Fatal(err)
	}
	var deletedAt, pinnedAt *time.Time
	if err := db.QueryRow(ctx, `SELECT deleted_at, pinned_at FROM contents WHERE id=$1`, contentID).Scan(&deletedAt, &pinnedAt); err != nil {
		t.Fatal(err)
	}
	if deletedAt == nil {
		t.Fatal("take_down did not record deleted_at")
	}
	if pinnedAt != nil {
		t.Fatal("take_down did not clear pinned_at")
	}
}
