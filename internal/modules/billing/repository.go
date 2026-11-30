package billing

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

func (r *Repository) Wallet(ctx context.Context, userID int64) (Wallet, []WalletTransaction, error) {
	var wallet Wallet
	if err := r.db.QueryRow(ctx, `
		SELECT user_id, cash_balance, coin_balance FROM wallets WHERE user_id=$1`, userID).
		Scan(&wallet.UserID, &wallet.CashBalance, &wallet.CoinBalance); err != nil {
		return Wallet{}, nil, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, currency, amount, balance_after, kind,
		       reference_type, reference_id, idempotency_key, created_at
		FROM wallet_transactions WHERE user_id=$1 ORDER BY id DESC LIMIT 20`, userID)
	if err != nil {
		return Wallet{}, nil, err
	}
	defer rows.Close()
	items := []WalletTransaction{}
	for rows.Next() {
		var item WalletTransaction
		if err := rows.Scan(&item.ID, &item.UserID, &item.Currency, &item.Amount, &item.BalanceAfter,
			&item.Kind, &item.ReferenceType, &item.ReferenceID, &item.IdempotencyKey, &item.CreatedAt); err != nil {
			return Wallet{}, nil, err
		}
		items = append(items, item)
	}
	return wallet, items, rows.Err()
}

func AdjustTx(ctx context.Context, tx pgx.Tx, userID int64, currency string, amount int64,
	kind, referenceType, referenceID, idempotencyKey string) error {
	_, _, err := AdjustTxWithResult(ctx, tx, userID, currency, amount,
		kind, referenceType, referenceID, idempotencyKey)
	return err
}

func AdjustTxWithResult(ctx context.Context, tx pgx.Tx, userID int64, currency string, amount int64,
	kind, referenceType, referenceID, idempotencyKey string) (Wallet, bool, error) {
	if currency != CurrencyCash && currency != CurrencyCoins {
		return Wallet{}, false, ErrInvalidCurrency
	}
	if amount == 0 || amount == -1<<63 {
		return Wallet{}, false, ErrInvalidAmount
	}
	if idempotencyKey == "" {
		return Wallet{}, false, ErrInvalidIdempotency
	}
	var cashBalance, coinBalance int64
	if err := tx.QueryRow(ctx, `
		SELECT cash_balance, coin_balance FROM wallets WHERE user_id=$1 FOR UPDATE`, userID).
		Scan(&cashBalance, &coinBalance); err != nil {
		if err == pgx.ErrNoRows {
			return Wallet{}, false, ErrWalletNotFound
		}
		return Wallet{}, false, err
	}
	wallet := Wallet{UserID: userID, CashBalance: cashBalance, CoinBalance: coinBalance}
	var exists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM wallet_transactions WHERE idempotency_key=$1)`,
		idempotencyKey).Scan(&exists); err != nil {
		return Wallet{}, false, err
	}
	if exists {
		return wallet, false, nil
	}
	balance := cashBalance
	if currency == CurrencyCoins {
		balance = coinBalance
	}
	if amount > 0 && balance > int64(^uint64(0)>>1)-amount {
		return Wallet{}, false, ErrInvalidAmount
	}
	if amount < 0 && balance < -amount {
		return Wallet{}, false, ErrInsufficientFunds
	}
	balance += amount
	if currency == CurrencyCash {
		cashBalance = balance
	} else {
		coinBalance = balance
	}
	if _, err := tx.Exec(ctx, `
		UPDATE wallets
		SET cash_balance=$2, coin_balance=$3, updated_at=now()
		WHERE user_id=$1`, userID, cashBalance, coinBalance); err != nil {
		return Wallet{}, false, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO wallet_transactions
		    (user_id,currency,amount,balance_after,kind,reference_type,reference_id,idempotency_key)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, userID, currency, amount, balance, kind,
		referenceType, referenceID, idempotencyKey); err != nil {
		return Wallet{}, false, fmt.Errorf("record wallet transaction: %w", err)
	}
	return Wallet{UserID: userID, CashBalance: cashBalance, CoinBalance: coinBalance}, true, nil
}

func GrantSignupTx(ctx context.Context, tx pgx.Tx, userID int64) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO wallets (user_id,coin_balance) VALUES ($1,0)
		ON CONFLICT (user_id) DO NOTHING`, userID); err != nil {
		return err
	}
	return AdjustTx(ctx, tx, userID, CurrencyCoins, 100, "signup_grant", "user", fmt.Sprint(userID),
		fmt.Sprintf("signup-grant:%d", userID))
}

func GrantPublishRewardTx(ctx context.Context, tx pgx.Tx, contentID, authorID int64) error {
	return AdjustTx(ctx, tx, authorID, CurrencyCoins, 20, "publish_reward", "content", fmt.Sprint(contentID),
		fmt.Sprintf("publish-reward:%d", contentID))
}
