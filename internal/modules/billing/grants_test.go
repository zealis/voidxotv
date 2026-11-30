package billing_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/admin"
	"github.com/yejie/voidxotv/internal/modules/auth"
	"github.com/yejie/voidxotv/internal/modules/billing"
)

func TestRegistrationGrantsSignupCoins(t *testing.T) {
	db := newGrantDB(t)
	ctx := context.Background()
	user, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("grant-%d@example.test", time.Now().UnixNano()), "x")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, user.ID) })
	wallet, transactions, err := billing.NewService(billing.NewRepository(db)).Wallet(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if wallet.CoinBalance != 100 || len(transactions) != 1 || transactions[0].Kind != "signup_grant" {
		t.Fatalf("wallet=%+v transactions=%+v", wallet, transactions)
	}
}

func TestApprovalGrantsPublishRewardOnce(t *testing.T) {
	db := newGrantDB(t)
	ctx := context.Background()
	authorID, adminID, contentID := newGrantContent(t, db, "pending")
	repo := admin.NewRepository(db)
	if _, err := repo.ApplyDecision(ctx, contentID, adminID, "approve", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ApplyDecision(ctx, contentID, adminID, "approve", ""); err != nil {
		t.Fatal(err)
	}
	wallet, transactions, err := billing.NewService(billing.NewRepository(db)).Wallet(ctx, authorID)
	if err != nil {
		t.Fatal(err)
	}
	if wallet.CoinBalance != 120 {
		t.Fatalf("coin balance=%d want 120", wallet.CoinBalance)
	}
	if count := countGrantKind(transactions, "publish_reward"); count != 1 {
		t.Fatalf("publish rewards=%d want 1", count)
	}
}

func TestAppealApprovalGrantsPublishRewardOnce(t *testing.T) {
	db := newGrantDB(t)
	ctx := context.Background()
	authorID, adminID, contentID := newGrantContent(t, db, "rejected")
	var appealID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO content_appeals (content_id,author_id,reason)
		VALUES ($1,$2,'测试申诉') RETURNING id`, contentID, authorID).Scan(&appealID); err != nil {
		t.Fatal(err)
	}
	repo := admin.NewRepository(db)
	if _, err := repo.DecideAppeal(ctx, appealID, adminID, true, "", admin.AuditContext{Role: "super_admin", Action: "appeal.approve"}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.DecideAppeal(ctx, appealID, adminID, true, "", admin.AuditContext{Role: "super_admin", Action: "appeal.approve"}); err == nil {
		t.Fatal("expected repeated appeal decision conflict")
	}
	wallet, transactions, err := billing.NewService(billing.NewRepository(db)).Wallet(ctx, authorID)
	if err != nil {
		t.Fatal(err)
	}
	if wallet.CoinBalance != 120 {
		t.Fatalf("coin balance=%d want 120", wallet.CoinBalance)
	}
	if count := countGrantKind(transactions, "publish_reward"); count != 1 {
		t.Fatalf("publish rewards=%d want 1", count)
	}
}

func newGrantDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("YJ_DATABASE_URL")
	if dsn == "" {
		t.Skip("YJ_DATABASE_URL not set")
	}
	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

func newGrantContent(t *testing.T, db *pgxpool.Pool, reviewStatus string) (int64, int64, int64) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	author, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("grant-author-%d@example.test", suffix), "x")
	if err != nil {
		t.Fatal(err)
	}
	var adminID, contentID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO admin_users (email,password_hash,role)
		VALUES ($1,'x','super_admin') RETURNING id`, fmt.Sprintf("grant-admin-%d@example.test", suffix)).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','奖励测试','','public','published',$3,false,false) RETURNING id`,
		fmt.Sprintf("grant-content-%d", suffix), author.ID, reviewStatus).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE payload->>'content_id'=$1`, fmt.Sprint(contentID))
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_users WHERE id=$1`, adminID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, author.ID)
	})
	return author.ID, adminID, contentID
}

func countGrantKind(transactions []billing.WalletTransaction, kind string) int {
	count := 0
	for _, item := range transactions {
		if item.Kind == kind {
			count++
		}
	}
	return count
}
