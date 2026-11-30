package admin

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDecideAppealAuditFailureRollsBack(t *testing.T) {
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
	var adminID, userID, contentID, appealID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO admin_users (email,password_hash,role)
		VALUES ($1,'x','super_admin') RETURNING id`,
		fmt.Sprintf("appealadmin%d@example.test", suffix)).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','申诉测试') RETURNING id`,
		fmt.Sprintf("appealuser%06d", suffix%1_000_000), fmt.Sprintf("appealuser%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO wallets (user_id,coin_balance) VALUES ($1,0)`, userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','申诉作品','说明','public','published','rejected',false,false) RETURNING id`,
		fmt.Sprintf("appeal-content-%d", suffix), userID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO content_appeals (content_id,author_id,reason)
		VALUES ($1,$2,'测试申诉') RETURNING id`, contentID, userID).Scan(&appealID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_audit_logs WHERE admin_id=$1`, adminID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_users WHERE id=$1`, adminID)
	})

	repo := NewRepository(db)
	_, err = repo.DecideAppeal(ctx, appealID, adminID, true, "通过", AuditContext{
		Role: "super_admin", Action: "appeal.accept", IP: "not-an-ip", UserAgent: "test",
	})
	if err == nil {
		t.Fatal("expected audit insert to fail")
	}
	var reviewStatus, appealStatus string
	if err := db.QueryRow(ctx, `SELECT review_status FROM contents WHERE id=$1`, contentID).Scan(&reviewStatus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT status FROM content_appeals WHERE id=$1`, appealID).Scan(&appealStatus); err != nil {
		t.Fatal(err)
	}
	if reviewStatus != "rejected" || appealStatus != "pending" {
		t.Fatalf("partial commit: review=%q appeal=%q", reviewStatus, appealStatus)
	}
	var decisions, notifications, events int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM content_review_decisions WHERE content_id=$1`, contentID).Scan(&decisions); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM user_notifications WHERE user_id=$1`, userID).Scan(&notifications); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM outbox_events WHERE payload->>'content_id'=$1`, fmt.Sprint(contentID)).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if decisions != 0 || notifications != 0 || events != 0 {
		t.Fatalf("partial commit: decisions=%d notifications=%d events=%d", decisions, notifications, events)
	}

	if _, err := repo.DecideAppeal(ctx, appealID, adminID, true, "通过", AuditContext{
		Role: "super_admin", Action: "appeal.accept", IP: "127.0.0.1", UserAgent: "test",
	}); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT status FROM content_appeals WHERE id=$1`, appealID).Scan(&appealStatus); err != nil {
		t.Fatal(err)
	}
	var audits int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM admin_audit_logs WHERE object_type='content_appeal' AND object_id=$1`, fmt.Sprint(appealID)).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if appealStatus != "accepted" || audits != 1 {
		t.Fatalf("appeal=%q audits=%d", appealStatus, audits)
	}
}
