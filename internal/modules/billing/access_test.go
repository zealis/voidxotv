package billing_test

import (
	"context"
	"testing"

	"github.com/yejie/voidxotv/internal/modules/billing"
)

func TestAccessHidesNonPublicContent(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID := newPurchaseContent(t, db, "uploaded")
	if _, err := db.Exec(ctx, `UPDATE contents SET visibility='private' WHERE id=$1`, contentID); err != nil {
		t.Fatal(err)
	}
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.Access(ctx, contentID, buyerID); err == nil {
		t.Fatal("expected non-public content to be hidden from other users")
	}
	authorAccess, err := svc.Access(ctx, contentID, authorID)
	if err != nil || !authorAccess.Unlocked {
		t.Fatalf("author access=%+v err=%v", authorAccess, err)
	}
}

func TestMediaAccessAndBatch(t *testing.T) {
	db := newPurchaseDB(t)
	ctx := context.Background()
	authorID, buyerID, contentID := newPurchaseContent(t, db, "uploaded")
	svc := billing.NewService(billing.NewRepository(db))
	if _, err := svc.SetPricing(ctx, contentID, authorID, "coins", 25); err != nil {
		t.Fatal(err)
	}
	locked, err := svc.Access(ctx, contentID, buyerID)
	if err != nil || locked.Unlocked {
		t.Fatalf("buyer access=%+v err=%v", locked, err)
	}
	allowed, err := svc.CanAccessMedia(ctx, contentID, buyerID)
	if err != nil || allowed {
		t.Fatalf("buyer media allowed=%v err=%v", allowed, err)
	}
	authorAccess, _ := svc.Access(ctx, contentID, authorID)
	if !authorAccess.Unlocked {
		t.Fatal("author media access denied")
	}
	if _, err := svc.Unlock(ctx, buyerID, contentID, "access-unlock"); err != nil {
		t.Fatal(err)
	}
	batch, err := svc.AccessBatch(ctx, []int64{contentID}, buyerID)
	if err != nil || !batch[contentID].Unlocked {
		t.Fatalf("batch=%+v err=%v", batch, err)
	}
	anonymous, err := svc.AccessBatch(ctx, []int64{contentID}, 0)
	if err != nil || anonymous[contentID].Unlocked {
		t.Fatalf("anonymous batch=%+v err=%v", anonymous, err)
	}
}
