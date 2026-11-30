package billing_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yejie/voidxotv/internal/modules/admin"
	"github.com/yejie/voidxotv/internal/modules/auth"
	"github.com/yejie/voidxotv/internal/modules/billing"
	"github.com/yejie/voidxotv/internal/platform/config"
)

func TestMockTopupAndIdempotency(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	user, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("mock-topup-%d@example.test", time.Now().UnixNano()), "x")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(ctx, `DELETE FROM users WHERE id=$1`, user.ID) })
	svc := billing.NewService(billing.NewRepository(db))
	wallet, applied, err := svc.MockTopup(ctx, user.ID, billing.CurrencyCash, 5000, "mock-topup-1")
	if err != nil || !applied || wallet.CashBalance != 5000 {
		t.Fatalf("wallet=%+v applied=%v err=%v", wallet, applied, err)
	}
	wallet, applied, err = svc.MockTopup(ctx, user.ID, billing.CurrencyCash, 5000, "mock-topup-1")
	if err != nil || applied || wallet.CashBalance != 5000 {
		t.Fatalf("duplicate wallet=%+v applied=%v err=%v", wallet, applied, err)
	}
}

func TestMockTopupHandlerRejectsProduction(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	user, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("mock-prod-%d@example.test", time.Now().UnixNano()), "x")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(ctx, `DELETE FROM users WHERE id=$1`, user.ID) })
	handler := billing.NewHandler(billing.NewService(billing.NewRepository(db)), billing.AuthDeps{
		RequireAuth: func(next http.Handler) http.Handler { return next },
		RequireCSRF: func(next http.Handler) http.Handler { return next },
		UserID:      func(*http.Request) (int64, bool) { return user.ID, true },
		OptionalUserID: func(*http.Request) int64 {
			return user.ID
		},
	})
	handler.SetMockPaymentsEnabled(config.Config{Env: "production", PaymentMode: "mock"}.MockPaymentsEnabled())
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	body, _ := json.Marshal(map[string]any{"currency": "cash", "amount": 5000})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/wallet/mock-topup", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "mock-prod-1")
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestPricingReadRouteDoesNotRequireCSRF(t *testing.T) {
	db := newPurchaseDB(t)
	authorID, _, contentID := newPurchaseContent(t, db, "uploaded")
	handler := billing.NewHandler(billing.NewService(billing.NewRepository(db)), billing.AuthDeps{
		RequireAuth: func(next http.Handler) http.Handler { return next },
		RequireCSRF: func(http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "csrf required", http.StatusForbidden)
			})
		},
		UserID:         func(*http.Request) (int64, bool) { return authorID, true },
		OptionalUserID: func(*http.Request) int64 { return authorID },
	})
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/contents/%d/pricing", contentID), nil)
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestAdminWalletAdjustmentWritesAuditOnce(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	user, err := auth.NewRepository(db).CreateUser(ctx, fmt.Sprintf("wallet-admin-%d@example.test", suffix), "x")
	if err != nil {
		t.Fatal(err)
	}
	var adminID int64
	if err := db.QueryRow(ctx, `INSERT INTO admin_users (email,password_hash,role) VALUES ($1,'x','super_admin') RETURNING id`,
		fmt.Sprintf("wallet-admin-%d@example.test", suffix)).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(ctx, `DELETE FROM admin_audit_logs WHERE object_type='wallet' AND object_id=$1`, fmt.Sprint(user.ID))
		_, _ = db.Exec(ctx, `DELETE FROM admin_users WHERE id=$1`, adminID)
		_, _ = db.Exec(ctx, `DELETE FROM users WHERE id=$1`, user.ID)
	})
	repository := admin.NewRepository(db)
	wallet, applied, err := repository.AdjustWallet(ctx, user.ID, adminID, "super_admin", billing.CurrencyCoins, 40,
		"补偿测试", "admin-wallet-adjust-1", "127.0.0.1", "test")
	if err != nil || !applied || wallet.CoinBalance != 140 {
		t.Fatalf("wallet=%+v applied=%v err=%v", wallet, applied, err)
	}
	wallet, applied, err = repository.AdjustWallet(ctx, user.ID, adminID, "super_admin", billing.CurrencyCoins, 40,
		"补偿测试", "admin-wallet-adjust-1", "127.0.0.1", "test")
	if err != nil || applied || wallet.CoinBalance != 140 {
		t.Fatalf("duplicate wallet=%+v applied=%v err=%v", wallet, applied, err)
	}
	var audits int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM admin_audit_logs WHERE action='wallet.adjust' AND object_id=$1`, fmt.Sprint(user.ID)).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("audit rows=%d want 1", audits)
	}
}
