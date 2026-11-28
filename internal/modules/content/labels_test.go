package content

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

func TestContentLabelMigration(t *testing.T) {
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

	rows, err := db.Query(ctx, `SELECT slug, name, position FROM content_label_definitions WHERE status = 'active' ORDER BY position`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []ContentLabel
	for rows.Next() {
		var label ContentLabel
		if err := rows.Scan(&label.Slug, &label.Name, &label.Position); err != nil {
			t.Fatal(err)
		}
		got = append(got, label)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []ContentLabel{
		{Slug: "ai_generated", Name: "内容由AI生成", Position: 10},
		{Slug: "personal_opinion", Name: "内容为个人观点或见解", Position: 20},
		{Slug: "repost", Name: "内容为转载信息", Position: 30},
		{Slug: "marketing", Name: "内容含营销推广信息", Position: 40},
		{Slug: "fictional", Name: "虚构演绎，仅供娱乐", Position: 50},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("content label definitions = %#v, want %#v", got, want)
	}
	if strings.TrimSpace(want[0].Name) == "" {
		t.Fatal("label names must not be blank")
	}
}

func TestUpdateDraftLabelSlug(t *testing.T) {
	db, authorID, contentID := newLabelTestContent(t)
	svc := &Service{repo: NewRepository(db)}

	label := "ai_generated"
	updated, err := svc.UpdateDraft(context.Background(), contentID, authorID, UpdateDraftInput{
		Title: "标题", Description: "说明", Visibility: "public", LabelSlug: &label,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []ContentLabel{{Slug: "ai_generated", Name: "内容由AI生成", Position: 10}}
	if !reflect.DeepEqual(updated.Declarations, want) {
		t.Fatalf("declarations = %#v, want %#v", updated.Declarations, want)
	}

	kept, err := svc.UpdateDraft(context.Background(), contentID, authorID, UpdateDraftInput{
		Title: "标题", Description: "说明", Visibility: "public",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(kept.Declarations, want) {
		t.Fatalf("omitted label_slug cleared declarations: %#v", kept.Declarations)
	}

	empty := ""
	cleared, err := svc.UpdateDraft(context.Background(), contentID, authorID, UpdateDraftInput{
		Title: "标题", Description: "说明", Visibility: "public", LabelSlug: &empty,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cleared.Declarations) != 0 {
		t.Fatalf("empty label_slug should clear declarations, got %#v", cleared.Declarations)
	}
}

func TestUpdateDraftRejectsInvalidLabelSlug(t *testing.T) {
	db, authorID, contentID := newLabelTestContent(t)
	svc := &Service{repo: NewRepository(db)}
	if _, err := db.Exec(context.Background(), `UPDATE content_label_definitions SET status = 'hidden' WHERE slug = 'repost'`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `UPDATE content_label_definitions SET status = 'active' WHERE slug = 'repost'`)
	})
	for _, slug := range []string{"not-allowed", "none", "repost"} {
		value := slug
		if _, err := svc.UpdateDraft(context.Background(), contentID, authorID, UpdateDraftInput{
			Title: "标题", Description: "说明", Visibility: "public", LabelSlug: &value,
		}); err == nil {
			t.Fatalf("invalid label_slug %q should fail", slug)
		}
	}
}

func TestUpdateDraftRejectsPublishedLabelSlug(t *testing.T) {
	db, authorID, contentID := newLabelTestContent(t)
	if _, err := db.Exec(context.Background(), `UPDATE contents SET publish_state = 'published' WHERE id = $1`, contentID); err != nil {
		t.Fatal(err)
	}
	svc := &Service{repo: NewRepository(db)}
	label := "ai_generated"
	if _, err := svc.UpdateDraft(context.Background(), contentID, authorID, UpdateDraftInput{
		Title: "标题", Description: "说明", Visibility: "public", LabelSlug: &label,
	}); !errors.Is(err, ErrNotDraft) {
		t.Fatalf("published content error = %v, want ErrNotDraft", err)
	}
}

func TestUpdateDraftRejectsNonAuthorLabelSlug(t *testing.T) {
	db, authorID, contentID := newLabelTestContent(t)
	svc := &Service{repo: NewRepository(db)}
	label := "ai_generated"
	if _, err := svc.UpdateDraft(context.Background(), contentID, authorID+1000000, UpdateDraftInput{
		Title: "标题", Description: "说明", Visibility: "public", LabelSlug: &label,
	}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("non-author error = %v, want ErrNotFound", err)
	}
}

func TestPublishPersistsLabelSlug(t *testing.T) {
	db, authorID, contentID := newLabelTestContent(t)
	svc := &Service{repo: NewRepository(db), now: time.Now}
	label := "marketing"
	published, err := svc.Publish(context.Background(), contentID, authorID, PublishInput{
		Visibility: "public", LabelSlug: &label,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []ContentLabel{{Slug: "marketing", Name: "内容含营销推广信息", Position: 40}}
	if !reflect.DeepEqual(published.Declarations, want) {
		t.Fatalf("published declarations = %#v, want %#v", published.Declarations, want)
	}
}

func TestLabelsForReturnsSingleDeclaration(t *testing.T) {
	db, _, contentID := newLabelTestContent(t)
	if _, err := db.Exec(context.Background(), `
		INSERT INTO content_labels (content_id, label_slug) VALUES
		($1, 'marketing'), ($1, 'ai_generated')`, contentID); err != nil {
		t.Fatal(err)
	}
	got, err := NewRepository(db).LabelsFor(context.Background(), []int64{contentID})
	if err != nil {
		t.Fatal(err)
	}
	want := []ContentLabel{{Slug: "ai_generated", Name: "内容由AI生成", Position: 10}}
	if !reflect.DeepEqual(got[contentID], want) {
		t.Fatalf("declarations = %#v, want only first %#v", got[contentID], want)
	}
}

func TestContentWriteRejectsLegacyLabelSlugs(t *testing.T) {
	request := httptest.NewRequest("PATCH", "/api/v1/contents/1", strings.NewReader(`{"title":"标题","label_slugs":["ai_generated"]}`))
	var payload updateRequest
	if err := httpserver.DecodeJSON(request, &payload); err == nil {
		t.Fatal("legacy label_slugs array should be rejected")
	}
}

func newLabelTestContent(t *testing.T) (*pgxpool.Pool, int64, int64) {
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
	var authorID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle, email, password_hash, display_name)
		VALUES ($1, $2, 'x', '标签测试') RETURNING id`,
		fmt.Sprintf("labeltest%d", suffix), fmt.Sprintf("labeltest%d@example.com", suffix)).Scan(&authorID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	repo := NewRepository(db)
	content, err := repo.Create(ctx, authorID, CreateDraftInput{Type: "video", Title: "标题", Description: "说明", Origin: "uploaded"})
	if err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM outbox_events WHERE event_type = 'content.published' AND (payload->>'content_id')::bigint = $1`, content.ID)
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE author_id = $1`, authorID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, authorID)
		db.Close()
	})
	return db, authorID, content.ID
}
