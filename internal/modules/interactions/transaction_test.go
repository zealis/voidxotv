package interactions

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
)

type interactionFixture struct {
	db        *pgxpool.Pool
	actorID   int64
	authorID  int64
	contentID int64
	handle    string
}

func newInteractionFixture(t *testing.T) interactionFixture {
	t.Helper()
	dsn := os.Getenv("YJ_DATABASE_URL")
	if dsn == "" {
		t.Skip("YJ_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	suffix := time.Now().UnixNano()
	fixture := interactionFixture{db: db, handle: fmt.Sprintf("actor%06d", suffix%1_000_000)}
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','互动演员') RETURNING id`,
		fixture.handle, fmt.Sprintf("actor%d@example.test", suffix)).Scan(&fixture.actorID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','互动作者') RETURNING id`,
		fmt.Sprintf("author%06d", suffix%1_000_000), fmt.Sprintf("author%d@example.test", suffix)).Scan(&fixture.authorID); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
		VALUES ($1,$2,'video','互动作品','说明','public','published','approved',true,true) RETURNING id`,
		fmt.Sprintf("interaction-%d", suffix), fixture.authorID).Scan(&fixture.contentID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE id=$1`, fixture.contentID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, fixture.actorID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, fixture.authorID)
		db.Close()
	})
	return fixture
}

func failNotificationsFor(t *testing.T, db *pgxpool.Pool, userID int64) {
	t.Helper()
	ctx := context.Background()
	name := fmt.Sprintf("fail_notifications_%d_%d", userID, time.Now().UnixNano())
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger AS $$
		BEGIN
			IF NEW.user_id = '%d' THEN
				RAISE EXCEPTION 'forced notification failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`, name, userID)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON user_notifications`, name))
		_, _ = db.Exec(context.Background(), fmt.Sprintf(`DROP FUNCTION IF EXISTS %s()`, name))
	})
	if _, err := db.Exec(ctx, fmt.Sprintf(`
		CREATE TRIGGER %s BEFORE INSERT ON user_notifications
		FOR EACH ROW EXECUTE FUNCTION %s()`, name, name)); err != nil {
		t.Fatal(err)
	}
}

func TestReactionNotificationFailureRollsBack(t *testing.T) {
	fixture := newInteractionFixture(t)
	failNotificationsFor(t, fixture.db, fixture.authorID)
	handler := NewHandler(fixture.db, nil, nil, nil, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/contents/%d/reactions", fixture.contentID), bytes.NewBufferString(`{"kind":"like","value":true}`))
	request.Header.Set("Content-Type", "application/json")
	request.SetPathValue("id", fmt.Sprint(fixture.contentID))
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: fixture.actorID, Handle: fixture.handle}))
	recorder := httptest.NewRecorder()
	handler.setReaction(recorder, request)
	if recorder.Code < 400 {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var reactions int
	if err := fixture.db.QueryRow(context.Background(), `SELECT count(*) FROM reactions WHERE user_id=$1 AND content_id=$2`, fixture.actorID, fixture.contentID).Scan(&reactions); err != nil {
		t.Fatal(err)
	}
	if reactions != 0 {
		t.Fatalf("reaction rows after rollback=%d", reactions)
	}
}

func TestCommentNotificationFailureRollsBack(t *testing.T) {
	fixture := newInteractionFixture(t)
	failNotificationsFor(t, fixture.db, fixture.authorID)
	handler := NewHandler(fixture.db, nil, nil, nil, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/contents/%d/comments", fixture.contentID), bytes.NewBufferString(`{"body":"事务测试评论"}`))
	request.Header.Set("Content-Type", "application/json")
	request.SetPathValue("id", fmt.Sprint(fixture.contentID))
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: fixture.actorID, Handle: fixture.handle}))
	recorder := httptest.NewRecorder()
	handler.addComment(recorder, request)
	if recorder.Code < 400 {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var comments int
	if err := fixture.db.QueryRow(context.Background(), `SELECT count(*) FROM comments WHERE user_id=$1 AND content_id=$2`, fixture.actorID, fixture.contentID).Scan(&comments); err != nil {
		t.Fatal(err)
	}
	if comments != 0 {
		t.Fatalf("comment rows after rollback=%d", comments)
	}
}
