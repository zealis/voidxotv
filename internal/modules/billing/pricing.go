package billing

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

var (
	ErrContentNotFound         = errors.New("content not found")
	ErrNotAuthor               = errors.New("not content author")
	ErrInvalidPricing          = errors.New("invalid pricing")
	ErrPaidExternalUnsupported = errors.New("external direct content cannot be paid")
	ErrIdempotencyConflict     = errors.New("idempotency key already used for another purchase")
)

type Pricing struct {
	ContentID   int64  `json:"content_id"`
	AccessMode  string `json:"access_mode"`
	PriceAmount int64  `json:"price_amount"`
}

func (s *Service) Pricing(ctx context.Context, contentID, authorID int64) (Pricing, error) {
	var ownerID int64
	var result Pricing
	if err := s.repo.db.QueryRow(ctx, `
		SELECT c.author_id, COALESCE(p.access_mode,'free'), COALESCE(p.price_amount,0)
		FROM contents c LEFT JOIN content_pricing p ON p.content_id=c.id
		WHERE c.id=$1 AND c.publish_state <> 'deleted'`, contentID).
		Scan(&ownerID, &result.AccessMode, &result.PriceAmount); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Pricing{}, ErrContentNotFound
		}
		return Pricing{}, err
	}
	if ownerID != authorID {
		return Pricing{}, ErrNotAuthor
	}
	result.ContentID = contentID
	return result, nil
}

func (s *Service) SetPricing(ctx context.Context, contentID, authorID int64, mode string, amount int64) (Pricing, error) {
	if mode != "free" && mode != CurrencyCash && mode != CurrencyCoins {
		return Pricing{}, ErrInvalidPricing
	}
	if (mode == "free" && amount != 0) || (mode != "free" && amount <= 0) {
		return Pricing{}, ErrInvalidPricing
	}
	tx, err := s.repo.db.Begin(ctx)
	if err != nil {
		return Pricing{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var ownerID int64
	var state, origin string
	if err := tx.QueryRow(ctx, `
		SELECT author_id, publish_state, origin FROM contents WHERE id=$1 FOR UPDATE`, contentID).
		Scan(&ownerID, &state, &origin); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Pricing{}, ErrContentNotFound
		}
		return Pricing{}, err
	}
	if ownerID != authorID {
		return Pricing{}, ErrNotAuthor
	}
	if state == "deleted" {
		return Pricing{}, ErrContentNotFound
	}
	if mode != "free" && origin == "external_direct" {
		return Pricing{}, ErrPaidExternalUnsupported
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO content_pricing (content_id,access_mode,price_amount)
		VALUES ($1,$2,$3)
		ON CONFLICT (content_id) DO UPDATE
		  SET access_mode=EXCLUDED.access_mode, price_amount=EXCLUDED.price_amount, updated_at=now()`,
		contentID, mode, amount); err != nil {
		return Pricing{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Pricing{}, err
	}
	return Pricing{ContentID: contentID, AccessMode: mode, PriceAmount: amount}, nil
}
