package content

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestTakedownSchedulerRunsDueContentOnce(t *testing.T) {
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
		fmt.Sprintf("tdownadmin%d@example.test", suffix)).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name) VALUES ($1,$2,'x','下架执行测试') RETURNING id`,
		fmt.Sprintf("tdown%06d", suffix%1_000_000), fmt.Sprintf("tdown%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible,unpublish_at,unpublish_reason,unpublish_admin_id)
		VALUES ($1,$2,'video','定时下架','说明','public','published','approved',true,true,now()-interval '1 minute','版权到期',$3) RETURNING id`,
		fmt.Sprintf("takedown-due-%d", suffix), userID, adminID).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE payload->>'content_id'=$1`, fmt.Sprint(contentID))
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_users WHERE id=$1`, adminID)
	})
	scheduler := NewTakedownScheduler(db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	count, err := scheduler.RunOnce(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("executed=%d want 1", count)
	}
	var state, review string
	var feedEligible, recommendEligible bool
	if err := db.QueryRow(ctx, `
		SELECT publish_state, review_status, feed_eligible, recommend_eligible FROM contents WHERE id=$1`, contentID).
		Scan(&state, &review, &feedEligible, &recommendEligible); err != nil {
		t.Fatal(err)
	}
	if state != "deleted" || review != "taken_down" || feedEligible || recommendEligible {
		t.Fatalf("unexpected state: %s %s feed=%v recommend=%v", state, review, feedEligible, recommendEligible)
	}
	var decisions, notifications, events int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM content_review_decisions WHERE content_id=$1 AND action='take_down'`, contentID).Scan(&decisions); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM user_notifications WHERE user_id=$1`, userID).Scan(&notifications); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM outbox_events WHERE payload->>'content_id'=$1 AND event_type='content.review_changed'`, fmt.Sprint(contentID)).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if decisions != 1 || notifications != 1 || events != 1 {
		t.Fatalf("side effects: decisions=%d notifications=%d events=%d", decisions, notifications, events)
	}
	count, err = scheduler.RunOnce(ctx)
	if err != nil || count != 0 {
		t.Fatalf("second run count=%d err=%v", count, err)
	}
}
