package admin

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestReviewQueueIncludesDeclarations(t *testing.T) {
	dsn := os.Getenv("YJ_DATABASE_URL")
	if dsn == "" {
		t.Skip("YJ_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	suffix := time.Now().UnixNano()
	var authorID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle, email, password_hash, display_name)
		VALUES ($1, $2, 'x', '审核标签测试') RETURNING id`,
		fmt.Sprintf("reviewlabel%d", suffix), fmt.Sprintf("reviewlabel%d@example.com", suffix)).Scan(&authorID); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE author_id = $1`, authorID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, authorID)
	}()

	ids := make([]int64, 0, 2)
	for i := 0; i < 2; i++ {
		var id int64
		if err := db.QueryRow(ctx, `
			INSERT INTO contents (slug, author_id, type, title, description, origin, publish_state, review_status, published_at)
			VALUES ($1, $2, 'video', '待审标题', '说明', 'uploaded', 'published', 'pending', now()) RETURNING id`,
			fmt.Sprintf("review-label-%d-%d", suffix, i), authorID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO content_labels (content_id, label_slug) VALUES
		($1, 'marketing'), ($1, 'ai_generated')`, ids[0]); err != nil {
		t.Fatal(err)
	}

	items, err := NewRepository(db).ReviewQueue(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	byID := make(map[int64]ReviewItem, len(items))
	for _, item := range items {
		byID[item.ContentID] = item
	}
	want := []AdminContentDeclaration{
		{Slug: "ai_generated", Name: "内容由AI生成"},
	}
	if got := byID[ids[0]].Declarations; !reflect.DeepEqual(got, want) {
		t.Fatalf("declarations = %#v, want %#v", got, want)
	}
	if got := byID[ids[1]].Declarations; len(got) != 0 {
		t.Fatalf("content without declarations should return empty, got %#v", got)
	}
}
