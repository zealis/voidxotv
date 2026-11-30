package billing

import (
	"context"
	"fmt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Wallet(ctx context.Context, userID int64) (Wallet, []WalletTransaction, error) {
	return s.repo.Wallet(ctx, userID)
}

func (s *Service) MockTopup(ctx context.Context, userID int64, currency string, amount int64, idempotencyKey string) (Wallet, bool, error) {
	if amount <= 0 {
		return Wallet{}, false, ErrInvalidAmount
	}
	tx, err := s.repo.db.Begin(ctx)
	if err != nil {
		return Wallet{}, false, err
	}
	defer tx.Rollback(ctx)
	wallet, applied, err := AdjustTxWithResult(ctx, tx, userID, currency, amount, "mock_topup",
		"user", fmt.Sprint(userID), idempotencyKey)
	if err != nil {
		return Wallet{}, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Wallet{}, false, err
	}
	return wallet, applied, nil
}
