package admin

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestScheduleTakedownAndCancel(t *testing.T) {
	db, adminID, contentID := newTakedownTestContent(t)
	repo := NewRepository(db)
	at := time.Now().UTC().Add(time.Hour).Truncate(time.Second)
	audit := AuditContext{Role: "super_admin", Action: "review.schedule_takedown", IP: "127.0.0.1", UserAgent: "test"}
	got, err := repo.ScheduleTakedown(context.Background(), contentID, adminID, at, "版权到期的临时下架", audit)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(at) {
		t.Fatalf("scheduled_at=%v want %v", got, at)
	}
	var reason string
	var scheduledAdmin int64
	if err := db.QueryRow(context.Background(), `
		SELECT unpublish_reason, unpublish_admin_id FROM contents WHERE id=$1`, contentID).
		Scan(&reason, &scheduledAdmin); err != nil {
		t.Fatal(err)
	}
	if reason != "版权到期的临时下架" || scheduledAdmin != adminID {
		t.Fatalf("unexpected schedule: reason=%q admin=%d", reason, scheduledAdmin)
	}
	var audits int
	if err := db.QueryRow(context.Background(), `
		SELECT count(*) FROM admin_audit_logs WHERE object_type='content' AND object_id=$1 AND action='review.schedule_takedown'`,
		fmt.Sprint(contentID)).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("schedule audits=%d", audits)
	}
	cancelAudit := AuditContext{Role: "super_admin", Action: "review.cancel_takedown", IP: "127.0.0.1", UserAgent: "test"}
	if err := repo.CancelTakedown(context.Background(), contentID, adminID, cancelAudit); err != nil {
		t.Fatal(err)
	}
	var unpublishAt *time.Time
	if err := db.QueryRow(context.Background(), `SELECT unpublish_at FROM contents WHERE id=$1`, contentID).Scan(&unpublishAt); err != nil {
		t.Fatal(err)
	}
	if unpublishAt != nil {
		t.Fatalf("unpublish_at not cleared: %v", unpublishAt)
	}
}

func TestScheduleTakedownAuditFailureRollsBack(t *testing.T) {
	db, adminID, contentID := newTakedownTestContent(t)
	repo := NewRepository(db)
	at := time.Now().UTC().Add(time.Hour)
	_, err := repo.ScheduleTakedown(context.Background(), contentID, adminID, at, "测试回滚", AuditContext{
		Role: "super_admin", Action: "review.schedule_takedown", IP: "not-an-ip", UserAgent: "test",
	})
	if err == nil {
		t.Fatal("expected audit insert to fail")
	}
	var unpublishAt *time.Time
	if err := db.QueryRow(context.Background(), `SELECT unpublish_at FROM contents WHERE id=$1`, contentID).Scan(&unpublishAt); err != nil {
		t.Fatal(err)
	}
	if unpublishAt != nil {
		t.Fatalf("schedule partially committed: %v", unpublishAt)
	}
}

func newTakedownTestContent(t *testing.T) (*pgxpool.Pool, int64, int64) {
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
	var adminID, userID, contentID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO admin_users (email,password_hash,role) VALUES ($1,'x','super_admin') RETURNING id`,
		fmt.Sprintf("takedownadmin%d@example.test", suffix)).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name) VALUES ($1,$2,'x','定时下架测试') RETURNING id`,
		fmt.Sprintf("takedown%06d", suffix%1_000_000), fmt.Sprintf("takedown%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','定时下架','说明','public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("takedown-content-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE payload->>'content_id'=$1`, fmt.Sprint(contentID))
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_audit_logs WHERE admin_id=$1`, adminID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_users WHERE id=$1`, adminID)
	})
	return db, adminID, contentID
}
