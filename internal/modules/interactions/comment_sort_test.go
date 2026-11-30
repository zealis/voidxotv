package interactions

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCommentPageHotOrderAndCursor(t *testing.T) {
	fixture := newInteractionFixture(t)
	ctx := context.Background()
	suffix := time.Now().UnixNano()
	otherA := insertMentionUser(t, fixture.db, fmt.Sprintf("11%04d", suffix%10000), "热度甲", "active", "user")
	otherB := insertMentionUser(t, fixture.db, fmt.Sprintf("12%04d", suffix%10000), "热度乙", "active", "user")
	ownID := insertCommentForSort(t, fixture.db, fixture.contentID, fixture.actorID, "本人评论", time.Now().Add(-4*time.Minute))
	authorID := insertCommentForSort(t, fixture.db, fixture.contentID, fixture.authorID, "作者评论", time.Now().Add(-3*time.Minute))
	hotID := insertCommentForSort(t, fixture.db, fixture.contentID, otherA, "高互动评论", time.Now().Add(-2*time.Minute))
	lowID := insertCommentForSort(t, fixture.db, fixture.contentID, otherB, "低互动评论", time.Now().Add(-time.Minute))
	for _, userID := range []int64{fixture.actorID, fixture.authorID, otherB} {
		if _, err := fixture.db.Exec(ctx, `INSERT INTO comment_likes (comment_id,user_id) VALUES ($1,$2)`, hotID, userID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := fixture.db.Exec(ctx, `INSERT INTO comment_likes (comment_id,user_id) VALUES ($1,$2)`, lowID, otherA); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := fixture.db.Exec(ctx, `
			INSERT INTO comments (content_id,user_id,body,parent_id)
			VALUES ($1,$2,'回复',$3)`, fixture.contentID, otherB, hotID); err != nil {
			t.Fatal(err)
		}
	}

	handler := NewHandler(fixture.db, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	first, cursor, err := handler.commentPage(ctx, fixture.contentID, fixture.actorID, "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if got := commentIDs(first); fmt.Sprint(got) != fmt.Sprint([]int64{ownID, authorID}) {
		t.Fatalf("first page ids=%v want [%d %d]", got, ownID, authorID)
	}
	if cursor == nil {
		t.Fatal("first page missing cursor")
	}
	second, next, err := handler.commentPage(ctx, fixture.contentID, fixture.actorID, fmt.Sprint(cursor), 2)
	if err != nil {
		t.Fatal(err)
	}
	if got := commentIDs(second); fmt.Sprint(got) != fmt.Sprint([]int64{hotID, lowID}) {
		t.Fatalf("second page ids=%v want [%d %d]", got, hotID, lowID)
	}
	if next != nil {
		t.Fatalf("second page cursor=%v want nil", next)
	}
}

func insertCommentForSort(t *testing.T, db *pgxpool.Pool, contentID, userID int64, body string, at time.Time) int64 {
	t.Helper()
	var id int64
	row := db.QueryRow(context.Background(), `
		INSERT INTO comments (content_id,user_id,body,created_at)
		VALUES ($1,$2,$3,$4) RETURNING id`, contentID, userID, body, at)
	if err := row.Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func commentIDs(items []Comment) []int64 {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}
