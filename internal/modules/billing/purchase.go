package billing

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

type UnlockResult struct {
	ContentID   int64  `json:"content_id"`
	Unlocked    bool   `json:"unlocked"`
	AccessMode  string `json:"access_mode"`
	PriceAmount int64  `json:"price_amount"`
	Currency    string `json:"currency,omitempty"`
	OrderID     int64  `json:"order_id,omitempty"`
}

func (s *Service) Unlock(ctx context.Context, userID, contentID int64, idempotencyKey string) (UnlockResult, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" || len(idempotencyKey) > 128 {
		return UnlockResult{}, ErrInvalidIdempotency
	}
	tx, err := s.repo.db.Begin(ctx)
	if err != nil {
		return UnlockResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var authorID int64
	var state, review, visibility string
	if err := tx.QueryRow(ctx, `
		SELECT author_id, publish_state, review_status, visibility FROM contents WHERE id=$1 FOR UPDATE`, contentID).
		Scan(&authorID, &state, &review, &visibility); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UnlockResult{}, ErrContentNotFound
		}
		return UnlockResult{}, err
	}
	if state != "published" || review != "approved" || (visibility != "public" && userID != authorID) {
		return UnlockResult{}, ErrContentNotFound
	}
	pricing, err := pricingTx(ctx, tx, contentID)
	if err != nil {
		return UnlockResult{}, err
	}
	result := UnlockResult{ContentID: contentID, Unlocked: true, AccessMode: pricing.AccessMode, PriceAmount: pricing.PriceAmount}
	if pricing.AccessMode != "free" {
		result.Currency = pricing.AccessMode
	}
	if userID == authorID || pricing.AccessMode == "free" {
		return result, nil
	}

	var existingOrderID, existingUserID, existingContentID int64
	err = tx.QueryRow(ctx, `
		SELECT id, user_id, content_id FROM purchase_orders WHERE idempotency_key=$1`, idempotencyKey).
		Scan(&existingOrderID, &existingUserID, &existingContentID)
	if err == nil {
		if existingUserID != userID || existingContentID != contentID {
			return UnlockResult{}, ErrIdempotencyConflict
		}
		result.OrderID = existingOrderID
		return result, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return UnlockResult{}, err
	}

	rows, err := tx.Query(ctx, `
		SELECT user_id, cash_balance, coin_balance FROM wallets
		WHERE user_id IN ($1,$2) ORDER BY user_id FOR UPDATE`, userID, authorID)
	if err != nil {
		return UnlockResult{}, err
	}
	balances := map[int64]Wallet{}
	for rows.Next() {
		var wallet Wallet
		if err := rows.Scan(&wallet.UserID, &wallet.CashBalance, &wallet.CoinBalance); err != nil {
			rows.Close()
			return UnlockResult{}, err
		}
		balances[wallet.UserID] = wallet
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return UnlockResult{}, err
	}
	rows.Close()
	buyer, buyerOK := balances[userID]
	creator, creatorOK := balances[authorID]
	if !buyerOK || !creatorOK {
		return UnlockResult{}, ErrWalletNotFound
	}

	var entitled bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM content_entitlements WHERE user_id=$1 AND content_id=$2)`,
		userID, contentID).Scan(&entitled); err != nil {
		return UnlockResult{}, err
	}
	if entitled {
		return result, tx.Commit(ctx)
	}

	buyerBalance, creatorBalance := buyer.CoinBalance, creator.CoinBalance
	if pricing.AccessMode == CurrencyCash {
		buyerBalance, creatorBalance = buyer.CashBalance, creator.CashBalance
	}
	if buyerBalance < pricing.PriceAmount {
		return UnlockResult{}, ErrInsufficientFunds
	}
	buyerBalance -= pricing.PriceAmount
	creatorBalance += pricing.PriceAmount
	if _, err := tx.Exec(ctx, `
		UPDATE wallets
		SET cash_balance = CASE WHEN $2 = 'cash' THEN $3 ELSE cash_balance END,
		    coin_balance = CASE WHEN $2 = 'coins' THEN $3 ELSE coin_balance END,
		    updated_at = now()
		WHERE user_id=$1`, userID, pricing.AccessMode, buyerBalance); err != nil {
		return UnlockResult{}, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE wallets
		SET cash_balance = CASE WHEN $2 = 'cash' THEN $3 ELSE cash_balance END,
		    coin_balance = CASE WHEN $2 = 'coins' THEN $3 ELSE coin_balance END,
		    updated_at = now()
		WHERE user_id=$1`, authorID, pricing.AccessMode, creatorBalance); err != nil {
		return UnlockResult{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO wallet_transactions
		    (user_id,currency,amount,balance_after,kind,reference_type,reference_id,idempotency_key)
		VALUES ($1,$2,$3,$4,'purchase','content',$5,$6)`, userID, pricing.AccessMode,
		-pricing.PriceAmount, buyerBalance, fmt.Sprint(contentID), "purchase:"+idempotencyKey); err != nil {
		return UnlockResult{}, err
	}
	var orderID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO purchase_orders (user_id,content_id,currency,amount,idempotency_key)
		VALUES ($1,$2,$3,$4,$5) RETURNING id`, userID, contentID, pricing.AccessMode,
		pricing.PriceAmount, idempotencyKey).Scan(&orderID); err != nil {
		return UnlockResult{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO content_entitlements (user_id,content_id,order_id)
		VALUES ($1,$2,$3)`, userID, contentID, orderID); err != nil {
		return UnlockResult{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO wallet_transactions
		    (user_id,currency,amount,balance_after,kind,reference_type,reference_id,idempotency_key)
		VALUES ($1,$2,$3,$4,'creator_income','order',$5,$6)`, authorID, pricing.AccessMode,
		pricing.PriceAmount, creatorBalance, fmt.Sprint(orderID), fmt.Sprintf("creator-income:%d", orderID)); err != nil {
		return UnlockResult{}, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO creator_earnings (creator_id,order_id,currency,amount)
		VALUES ($1,$2,$3,$4)`, authorID, orderID, pricing.AccessMode, pricing.PriceAmount); err != nil {
		return UnlockResult{}, err
	}
	result.OrderID = orderID
	return result, tx.Commit(ctx)
}

func pricingTx(ctx context.Context, tx pgx.Tx, contentID int64) (Pricing, error) {
	var pricing Pricing
	err := tx.QueryRow(ctx, `
		SELECT content_id, access_mode, price_amount FROM content_pricing WHERE content_id=$1`, contentID).
		Scan(&pricing.ContentID, &pricing.AccessMode, &pricing.PriceAmount)
	if errors.Is(err, pgx.ErrNoRows) {
		return Pricing{ContentID: contentID, AccessMode: "free", PriceAmount: 0}, nil
	}
	return pricing, err
}
