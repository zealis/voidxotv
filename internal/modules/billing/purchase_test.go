package billing_test

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
	"github.com/yejie/voidxotv/internal/modules/billing"
)

func TestPricingReadbackForAuthor(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID := newPurchaseContent(t, db, "uploaded")
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 25); err != nil {
		t.Fatal(err)
	}
	pricing, err := svc.Pricing(ctx, contentID, authorID)
	if err != nil || pricing.AccessMode != "coins" || pricing.PriceAmount != 25 {
		t.Fatalf("pricing=%+v err=%v", pricing, err)
	}
	if _, err := svc.Pricing(ctx, contentID, buyerID); err == nil {
		t.Fatal("expected non-author pricing read failure")
	}
}

func TestPricingValidation(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID := newPurchaseContent(t, db, "uploaded")
	svc := billing.NewService(billing.NewRepository(db))
	for _, tc := range []struct {
		mode   string
		amount int64
	}{{"free", 0}, {"cash", 100}, {"coins", 30}} {
		if _, err := svc.SetPricing(ctx, contentID, authorID, tc.mode, tc.amount); err != nil {
			t.Fatalf("set %s/%d: %v", tc.mode, tc.amount, err)
		}
	}
	for _, tc := range []struct {
		mode   string
		amount int64
	}{{"bad", 1}, {"free", 1}, {"cash", 0}, {"coins", -1}} {
		if _, err := svc.SetPricing(ctx, contentID, authorID, tc.mode, tc.amount); err == nil {
			t.Fatalf("expected invalid pricing %s/%d", tc.mode, tc.amount)
		}
	}
	if _, err := svc.SetPricing(ctx, contentID, buyerID, "coins", 10); err == nil {
		t.Fatal("expected non-author pricing failure")
	}
	_, _, externalID := newPurchaseContent(t, db, "external_direct")
	if _, err := svc.SetPricing(ctx, externalID, authorID, "coins", 10); err == nil {
		t.Fatal("expected external direct paid pricing failure")
	}
}

func TestPurchaseCoinsAndIdempotency(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID := newPurchaseContent(t, db, "uploaded")
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 30); err != nil {
		t.Fatal(err)
	}
	result, err := svc.Unlock(ctx, buyerID, contentID, "buy-coins-1")
	if err != nil || !result.Unlocked {
		t.Fatalf("unlock=%+v err=%v", result, err)
	}
	if _, err := svc.Unlock(ctx, buyerID, contentID, "buy-coins-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Unlock(ctx, buyerID, contentID, "buy-coins-2"); err != nil {
		t.Fatal(err)
	}
	buyer, _, _ := svc.Wallet(ctx, buyerID)
	author, _, _ := svc.Wallet(ctx, authorID)
	if buyer.CoinBalance != 70 || author.CoinBalance != 130 {
		t.Fatalf("buyer=%+v author=%+v", buyer, author)
	}
	access, err := svc.Access(ctx, contentID, buyerID)
	if err != nil || !access.Unlocked || access.Currency != billing.CurrencyCoins || access.PriceAmount != 30 {
		t.Fatalf("access=%+v err=%v", access, err)
	}
	authorAccess, _ := svc.Access(ctx, contentID, authorID)
	if !authorAccess.Unlocked {
		t.Fatal("author should always access own content")
	}
	var orders, earnings int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM purchase_orders WHERE content_id=$1`, contentID).Scan(&orders); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM creator_earnings WHERE order_id IN (SELECT id FROM purchase_orders WHERE content_id=$1)`, contentID).Scan(&earnings); err != nil {
		t.Fatal(err)
	}
	if orders != 1 || earnings != 1 {
		t.Fatalf("orders=%d earnings=%d want 1/1", orders, earnings)
	}
}

func TestPurchaseIdempotencyKeyIsBoundToBuyer(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, firstBuyerID, contentID := newPurchaseContent(t, db, "uploaded")
	secondBuyer, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("second-buyer-%d@example.test", time.Now().UnixNano()), "x")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(ctx, `DELETE FROM users WHERE id=$1`, secondBuyer.ID) })
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 10); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Unlock(ctx, firstBuyerID, contentID, "shared-purchase-key"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Unlock(ctx, secondBuyer.ID, contentID, "shared-purchase-key"); err == nil {
		t.Fatal("expected idempotency conflict for another buyer")
	}
	access, err := svc.Access(ctx, contentID, secondBuyer.ID)
	if err != nil || access.Unlocked {
		t.Fatalf("second buyer access=%+v err=%v", access, err)
	}
	wallet, _, _ := svc.Wallet(ctx, secondBuyer.ID)
	if wallet.CoinBalance != 100 {
		t.Fatalf("second buyer balance=%d want 100", wallet.CoinBalance)
	}
}

func TestPurchaseInsufficientFunds(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID := newPurchaseContent(t, db, "uploaded")
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "cash", 20000); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Unlock(ctx, buyerID, contentID, "buy-cash-poor"); err == nil {
		t.Fatal("expected insufficient funds")
	}
	wallet, _, _ := svc.Wallet(ctx, buyerID)
	if wallet.CashBalance != 10000 {
		t.Fatalf("cash balance=%d want 10000", wallet.CashBalance)
	}
}

func TestPurchaseConcurrentSameContent(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID := newPurchaseContent(t, db, "uploaded")
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 10); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, key := range []string{"concurrent-a", "concurrent-b"} {
		wg.Add(1)
		go func(idempotencyKey string) {
			defer wg.Done()
			_, err := svc.Unlock(ctx, buyerID, contentID, idempotencyKey)
			errs <- err
		}(key)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	buyer, _, _ := svc.Wallet(ctx, buyerID)
	author, _, _ := svc.Wallet(ctx, authorID)
	if buyer.CoinBalance != 90 || author.CoinBalance != 110 {
		t.Fatalf("buyer=%+v author=%+v", buyer, author)
	}
}

func newPurchaseDB(t *testing.T) *pgxpool.Pool {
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

func newPurchaseContent(t *testing.T, db *pgxpool.Pool, origin string) (int64, int64, int64) {
	t.Helper()
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	author, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("purchase-author-%d@example.test", suffix), "x")
	if err != nil {
		t.Fatal(err)
	}
	buyer, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("purchase-buyer-%d@example.test", suffix), "x")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := billing.AdjustTx(ctx, tx, buyer.ID, billing.CurrencyCash, 10000, "test_topup", "test", "1", fmt.Sprintf("purchase-topup:%d", suffix)); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	sourceURL := ""
	if origin == "external_direct" {
		sourceURL = "https://example.com/video.mp4"
	}
	var contentID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,origin,source_url,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','购买测试','',$3,$4,'public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("purchase-content-%d", suffix), author.ID, origin, sourceURL).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id IN ($1,$2)`, author.ID, buyer.ID)
	})
	return author.ID, buyer.ID, contentID
}
