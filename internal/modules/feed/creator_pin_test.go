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

func TestCreatorPinnedVideosOrderAndPagination(t *testing.T) {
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
	handle := fmt.Sprintf("8%06d", suffix%1_000_000)
	var userID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle,email,password_hash,display_name)
		VALUES ($1,$2,'x','置顶分页测试') RETURNING id`, handle, fmt.Sprintf("creatorpin%d@example.test", suffix)).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM contents WHERE author_id=$1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, userID)
	})
	ids := make([]int64, 0, 5)
	for i := 0; i < 5; i++ {
		var id int64
		if err := db.QueryRow(ctx, `
			INSERT INTO contents (slug,author_id,type,title,description,origin,source_url,visibility,publish_state,review_status,feed_eligible,recommend_eligible)
			VALUES ($1,$2,'video',$3,'','external_direct','https://example.com/video.mp4','public','published','approved',true,true) RETURNING id`,
			fmt.Sprintf("creator-pin-%d-%d", suffix, i), userID, fmt.Sprintf("作品%d", i)).Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if _, err := db.Exec(ctx, `UPDATE contents SET pinned_at=now()-interval '2 minutes' WHERE id=$1`, ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE contents SET pinned_at=now()-interval '1 minute' WHERE id=$1`, ids[2]); err != nil {
		t.Fatal(err)
	}
	contentService := content.NewService(content.NewRepository(db))
	playbackHandler := playback.NewHandler(playback.NewRepository(db), nil, contentService, nil, true, slog.Default())
	handler := &Handler{repo: NewRepository(db), content: contentService, playback: playbackHandler, log: slog.Default()}
	fetch := func(cursor string) ([]int64, any) {
		t.Helper()
		url := "/api/v1/creators/" + handle + "?limit=2"
		if cursor != "" {
			url += "&cursor=" + cursor
		}
		request := httptest.NewRequest("GET", url, nil)
		request.SetPathValue("handle", handle)
		recorder := httptest.NewRecorder()
		handler.creator(recorder, request)
		if recorder.Code != 200 {
			t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
		}
		var payload struct {
			Data struct {
				Items      []Item `json:"items"`
				NextCursor any    `json:"next_cursor"`
			} `json:"data"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		result := make([]int64, 0, len(payload.Data.Items))
		for _, item := range payload.Data.Items {
			result = append(result, item.ID)
		}
		return result, payload.Data.NextCursor
	}
	first, cursor := fetch("")
	second, cursor2 := fetch(fmt.Sprint(cursor))
	third, cursor3 := fetch(fmt.Sprint(cursor2))
	actual := append(append(first, second...), third...)
	expected := []int64{ids[2], ids[0], ids[4], ids[3], ids[1]}
	if !slices.Equal(actual, expected) {
		t.Fatalf("ids=%v want %v", actual, expected)
	}
	if cursor == nil || cursor2 == nil || cursor3 != nil {
		t.Fatalf("cursors: %v %v %v", cursor, cursor2, cursor3)
	}
}
