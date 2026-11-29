package content

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSuggestTopicsReturnsOnlyFeaturedAvailable(t *testing.T) {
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
	token := fmt.Sprintf("candidate-%d", suffix)
	var adminID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO admin_users (email,password_hash,role)
		VALUES ($1,'x','super_admin') RETURNING id`,
		fmt.Sprintf("candidate-admin-%d@example.test", suffix)).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM topics WHERE slug LIKE $1`, token+"%")
		_, _ = db.Exec(context.Background(), `DELETE FROM admin_users WHERE id = $1`, adminID)
	})

	cases := []struct {
		name      string
		status    string
		placement string
	}{
		{name: "featured-first", status: "available", placement: "featured"},
		{name: "featured-second", status: "available", placement: "featured"},
		{name: "unfeatured", status: "available"},
		{name: "pinned-only", status: "available", placement: "pinned"},
		{name: "offline-featured", status: "offline", placement: "featured"},
		{name: "pending-featured", status: "pending", placement: "featured"},
	}
	ids := make(map[string]int64, len(cases))
	for _, tc := range cases {
		var id int64
		if err := db.QueryRow(ctx, `
			INSERT INTO topics (slug,name,status) VALUES ($1,$2,$3) RETURNING id`,
			token+"-"+tc.name, token+"-"+tc.name, tc.status).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids[tc.name] = id
		if tc.placement != "" {
			if _, err := db.Exec(ctx, `
				INSERT INTO topic_placements (topic_id,placement,created_by)
				VALUES ($1,$2,$3)`, id, tc.placement, adminID); err != nil {
				t.Fatal(err)
			}
		}
	}

	repo := NewRepository(db)
	items, err := repo.SuggestTopics(ctx, token, 10)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]int64, 0, len(items))
	for _, item := range items {
		got = append(got, item.ID)
	}
	want := []int64{ids["featured-first"], ids["featured-second"]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("suggested topic ids=%v want only featured available topics %v", got, want)
	}

	limited, err := repo.SuggestTopics(ctx, token, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(limited) != 1 || limited[0].ID != ids["featured-first"] {
		t.Fatalf("limited suggestions=%+v want first featured topic", limited)
	}

	if _, err := db.Exec(ctx, `DELETE FROM topic_placements WHERE topic_id=$1 AND placement='featured'`, ids["featured-first"]); err != nil {
		t.Fatal(err)
	}
	items, err = repo.SuggestTopics(ctx, token, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != ids["featured-second"] {
		t.Fatalf("suggestions after cancel=%+v want remaining featured topic", items)
	}
}
