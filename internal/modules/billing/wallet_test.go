package billing

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestWalletGrantAndLedger(t *testing.T) {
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
	var userID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','钱包测试') RETURNING id`,
		fmt.Sprintf("wallet%06d", suffix%1_000_000), fmt.Sprintf("wallet%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID) })

	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := GrantSignupTx(ctx, tx, userID); err != nil {
		t.Fatal(err)
	}
	if err := GrantSignupTx(ctx, tx, userID); err != nil {
		t.Fatalf("duplicate signup grant: %v", err)
	}
	if err := AdjustTx(ctx, tx, userID, CurrencyCoins, -30, "test_debit", "test", "1", "wallet-test-debit"); err != nil {
		t.Fatal(err)
	}
	if err := AdjustTx(ctx, tx, userID, CurrencyCoins, -100, "test_debit", "test", "2", "wallet-test-overdraw"); err == nil {
		t.Fatal("expected insufficient balance error")
	}
	if err := AdjustTx(ctx, tx, userID, CurrencyCoins, -30, "test_debit", "test", "1", "wallet-test-debit"); err != nil {
		t.Fatalf("duplicate idempotency key: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	wallet, transactions, err := NewService(NewRepository(db)).Wallet(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if wallet.CoinBalance != 70 {
		t.Fatalf("coin balance=%d want 70", wallet.CoinBalance)
	}
	if len(transactions) != 2 {
		t.Fatalf("transactions=%+v want signup grant and one debit", transactions)
	}
	if transactions[0].Amount != -30 || transactions[0].BalanceAfter != 70 {
		t.Fatalf("latest transaction=%+v", transactions[0])
	}
}
