package feed

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/content"
	"github.com/yejie/voidxotv/internal/modules/playback"
)

func TestTagsForReturnsStoredTags(t *testing.T) {
	db, contentID, emptyID := newFeedLabelTestContent(t)
	repo := NewRepository(db)
	tagName := fmt.Sprintf("城市-%d", time.Now().UnixNano())
	if _, err := db.Exec(context.Background(), `
		INSERT INTO tags (slug, name) VALUES ($1, $2)
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`,
		fmt.Sprintf("feedlabeltest-city-%d", time.Now().UnixNano()), tagName); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), `
		INSERT INTO content_tags (content_id, tag_id)
		SELECT $1, id FROM tags WHERE name = $2`, contentID, tagName); err != nil {
		t.Fatal(err)
	}

	got, err := repo.TagsFor(context.Background(), []int64{contentID, emptyID})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{tagName}; !reflect.DeepEqual(got[contentID], want) {
		t.Fatalf("tags[%d] = %v, want %v", contentID, got[contentID], want)
	}
	if len(got[emptyID]) != 0 {
		t.Fatalf("content without tags should return empty, got %v", got[emptyID])
	}
}

func TestDetailDeclarationsComeFromContentLabels(t *testing.T) {
	db, contentID, _ := newFeedLabelTestContent(t)
	if _, err := db.Exec(context.Background(), `
		INSERT INTO content_labels (content_id, label_slug) VALUES ($1, 'ai_generated')`, contentID); err != nil {
		t.Fatal(err)
	}
	ordinaryName := fmt.Sprintf("普通标签-%d", time.Now().UnixNano())
	if _, err := db.Exec(context.Background(), `
		INSERT INTO tags (slug, name) VALUES ($1, $2)
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`,
		fmt.Sprintf("feedlabeltest-ordinary-%d", time.Now().UnixNano()), ordinaryName); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), `
		INSERT INTO content_tags (content_id, tag_id)
		SELECT $1, id FROM tags WHERE name = $2`, contentID, ordinaryName); err != nil {
		t.Fatal(err)
	}

	svc := content.NewService(content.NewRepository(db))
	got, err := svc.LabelsFor(context.Background(), []int64{contentID})
	if err != nil {
		t.Fatal(err)
	}
	want := []content.ContentLabel{
		{Slug: "ai_generated", Name: "内容由AI生成", Position: 10},
	}
	if !reflect.DeepEqual(got[contentID], want) {
		t.Fatalf("declarations = %#v, want %#v", got[contentID], want)
	}
}

func TestComposeDetailIncludesTagsAndDeclarations(t *testing.T) {
	db, contentID, _ := newFeedLabelTestContent(t)
	tagName := fmt.Sprintf("城市-%d", time.Now().UnixNano())
	if _, err := db.Exec(context.Background(), `
		INSERT INTO tags (slug, name) VALUES ($1, $2)`,
		fmt.Sprintf("feedlabeltest-city-%d", time.Now().UnixNano()), tagName); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), `
		INSERT INTO content_tags (content_id, tag_id)
		SELECT $1, id FROM tags WHERE name = $2`, contentID, tagName); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), `
		INSERT INTO content_labels (content_id, label_slug) VALUES ($1, 'ai_generated')`, contentID); err != nil {
		t.Fatal(err)
	}

	contentService := content.NewService(content.NewRepository(db))
	playbackHandler := playback.NewHandler(nil, nil, contentService, nil, true, nil)
	handler := NewHandler(NewRepository(db), playbackHandler, nil, contentService, nil, true, "newest", 30, nil)
	item, err := handler.compose(context.Background(), row{
		ID: contentID, Slug: "detail-label-test", Type: "video", Title: "标题",
		Description: "说明 #历史话题", AuthorID: 1, Handle: "000001",
		Origin: "external_direct", SourceURL: "https://example.com/video.mp4",
	}, true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{tagName}; !reflect.DeepEqual(item.Tags, want) {
		t.Fatalf("detail tags = %v, want %v", item.Tags, want)
	}
	wantDeclarations := []content.ContentLabel{
		{Slug: "ai_generated", Name: "内容由AI生成", Position: 10},
	}
	if !reflect.DeepEqual(item.Declarations, wantDeclarations) {
		t.Fatalf("detail declarations = %#v, want %#v", item.Declarations, wantDeclarations)
	}
	for _, declaration := range wantDeclarations {
		if reflect.DeepEqual(item.Tags, []string{declaration.Name}) {
			t.Fatalf("declaration %q leaked into ordinary tags", declaration.Name)
		}
	}
}

func newFeedLabelTestContent(t *testing.T) (*pgxpool.Pool, int64, int64) {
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
		fmt.Sprintf("feedlabel%d", suffix), fmt.Sprintf("feedlabel%d@example.com", suffix)).Scan(&authorID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	ids := make([]int64, 0, 2)
	for i := 0; i < 2; i++ {
		var id int64
		if err := db.QueryRow(ctx, `
			INSERT INTO contents (slug, author_id, type, title, description, origin, source_url)
			VALUES ($1, $2, 'video', '标题', '说明 #历史话题', 'external_direct', 'https://example.com/video.mp4') RETURNING id`,
			fmt.Sprintf("feed-label-%d-%d", suffix, i), authorID).Scan(&id); err != nil {
			db.Close()
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE author_id = $1`, authorID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, authorID)
		_, _ = db.Exec(context.Background(), `DELETE FROM tags WHERE slug LIKE 'feedlabeltest-%'`)
		db.Close()
	})
	return db, ids[0], ids[1]
}
