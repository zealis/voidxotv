package billing

import (
	"errors"
	"time"
)

const (
	CurrencyCash  = "cash"
	CurrencyCoins = "coins"
)

var (
	ErrWalletNotFound     = errors.New("wallet not found")
	ErrInsufficientFunds  = errors.New("insufficient balance")
	ErrInvalidCurrency    = errors.New("invalid currency")
	ErrInvalidAmount      = errors.New("invalid amount")
	ErrInvalidIdempotency = errors.New("idempotency key is required")
	ErrMockDisabled       = errors.New("mock payments are disabled")
)

type Wallet struct {
	UserID      int64 `json:"user_id"`
	CashBalance int64 `json:"cash_balance"`
	CoinBalance int64 `json:"coin_balance"`
}

type WalletTransaction struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	Currency       string    `json:"currency"`
	Amount         int64     `json:"amount"`
	BalanceAfter   int64     `json:"balance_after"`
	Kind           string    `json:"kind"`
	ReferenceType  string    `json:"reference_type"`
	ReferenceID    string    `json:"reference_id"`
	IdempotencyKey string    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
}
