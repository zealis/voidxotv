package feed

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http/httptest"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/content"
	"github.com/yejie/voidxotv/internal/modules/playback"
)

func TestCreatorPagination(t *testing.T) {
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
	handle := fmt.Sprintf("9%06d", suffix%1_000_000)
	var userID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','分页测试') RETURNING id`, handle, fmt.Sprintf("creatorpage%d@example.com", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE author_id=$1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	}()
	for i := 0; i < 26; i++ {
		if _, err := db.Exec(ctx, `
			INSERT INTO contents (slug,author_id,type,title,description,origin,source_url,visibility,publish_state,review_status,feed_eligible,recommend_eligible,published_at)
			VALUES ($1,$2,'video',$3,'说明','external_direct','https://example.com/video.mp4','public','published','approved',true,true,now())`,
			fmt.Sprintf("creator-page-%d-%d", suffix, i), userID, fmt.Sprintf("作品%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	var badID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO contents (slug,author_id,type,title,description,origin,visibility,publish_state,review_status,feed_eligible,recommend_eligible,published_at)
		VALUES ($1,$2,'video','坏条目','无播放产物','uploaded','public','published','approved',true,true,now())
		RETURNING id`,
		fmt.Sprintf("creator-page-%d-bad", suffix), userID).Scan(&badID); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(ctx, `
		SELECT id FROM contents
		WHERE author_id=$1 AND origin='external_direct'
		ORDER BY id DESC`, userID)
	if err != nil {
		t.Fatal(err)
	}
	expectedIDs := make([]int64, 0, 26)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		expectedIDs = append(expectedIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatal(err)
	}
	rows.Close()

	contentService := content.NewService(content.NewRepository(db))
	playbackHandler := playback.NewHandler(playback.NewRepository(db), nil, contentService, nil, true, slog.Default())
	handler := &Handler{repo: NewRepository(db), content: contentService, playback: playbackHandler, log: slog.Default()}
	request := httptest.NewRequest("GET", "/api/v1/creators/"+handle+"?limit=24", nil)
	request.SetPathValue("handle", handle)
	recorder := httptest.NewRecorder()
	handler.creator(recorder, request)
	if recorder.Code != 200 {
		t.Fatalf("first page status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var first struct {
		Data struct {
			Items      []Item `json:"items"`
			NextCursor any    `json:"next_cursor"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Data.Items) != 24 || first.Data.NextCursor == nil {
		t.Fatalf("first page items=%d next=%v", len(first.Data.Items), first.Data.NextCursor)
	}
	cursor := fmt.Sprint(first.Data.NextCursor)
	request = httptest.NewRequest("GET", "/api/v1/creators/"+handle+"?limit=24&cursor="+cursor, nil)
	request.SetPathValue("handle", handle)
	recorder = httptest.NewRecorder()
	handler.creator(recorder, request)
	if recorder.Code != 200 {
		t.Fatalf("second page status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var second struct {
		Data struct {
			Items      []Item `json:"items"`
			NextCursor any    `json:"next_cursor"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Data.Items) != 2 || second.Data.NextCursor != nil {
		t.Fatalf("second page items=%d next=%v", len(second.Data.Items), second.Data.NextCursor)
	}
	actualIDs := make([]int64, 0, len(first.Data.Items)+len(second.Data.Items))
	for _, item := range first.Data.Items {
		actualIDs = append(actualIDs, item.ID)
	}
	for _, item := range second.Data.Items {
		actualIDs = append(actualIDs, item.ID)
	}
	if len(expectedIDs) != 26 {
		t.Fatalf("expected valid contents=%d", len(expectedIDs))
	}
	if !slices.Equal(actualIDs, expectedIDs) {
		t.Fatalf("paginated ids=%v expected=%v", actualIDs, expectedIDs)
	}
	seen := make(map[int64]struct{}, len(actualIDs))
	for _, id := range actualIDs {
		if id == badID {
			t.Fatalf("unplayable content %d returned", badID)
		}
		if _, exists := seen[id]; exists {
			t.Fatalf("duplicate content id %d across pages", id)
		}
		seen[id] = struct{}{}
	}
}
