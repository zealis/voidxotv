package interactions

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/auth"
)

func TestSuggestMentionUsers(t *testing.T) {
	fixture := newInteractionFixture(t)
	suffix := time.Now().UnixNano()
	targetHandle := fmt.Sprintf("09%04d", suffix%10000)
	bannedHandle := fmt.Sprintf("08%04d", suffix%10000)
	nicknameHandle := fmt.Sprintf("07%04d", suffix%10000)
	targetID := insertMentionUser(t, fixture.db, targetHandle, "提及目标", "active", "creator")
	insertMentionUser(t, fixture.db, bannedHandle, "封禁候选", "banned", "user")
	nicknameID := insertMentionUser(t, fixture.db, nicknameHandle, "昵称匹配用户", "active", "user")

	handler := NewHandler(fixture.db, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := func(rawQuery string, principal *auth.Principal) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/suggest?"+rawQuery, nil)
		if principal != nil {
			req = req.WithContext(auth.WithPrincipal(req.Context(), *principal))
		}
		recorder := httptest.NewRecorder()
		handler.suggestMentionUsers(recorder, req)
		return recorder
	}
	principal := &auth.Principal{UserID: fixture.actorID, Handle: fixture.handle}
	decode := func(recorder *httptest.ResponseRecorder) []mentionUser {
		t.Helper()
		if recorder.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
		}
		var payload struct {
			Data struct {
				Items []mentionUser `json:"items"`
			} `json:"data"`
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		return payload.Data.Items
	}

	t.Run("夜街号补零搜索", func(t *testing.T) {
		items := decode(request("q="+url.QueryEscape(strings.TrimLeft(targetHandle, "0")), principal))
		if len(items) != 1 || items[0].ID != targetID || items[0].Handle != targetHandle {
			t.Fatalf("items=%+v want target %d", items, targetID)
		}
		if items[0].DisplayName != "提及目标" || !items[0].VerifiedCreator {
			t.Fatalf("target profile=%+v", items[0])
		}
	})

	t.Run("昵称模糊搜索", func(t *testing.T) {
		items := decode(request("q="+url.QueryEscape("昵称匹配"), principal))
		if len(items) != 1 || items[0].ID != nicknameID {
			t.Fatalf("items=%+v want nickname user %d", items, nicknameID)
		}
	})

	t.Run("排除自己与封禁用户", func(t *testing.T) {
		self := decode(request("q="+url.QueryEscape("互动演员"), principal))
		for _, item := range self {
			if item.ID == fixture.actorID {
				t.Fatalf("current user appeared in suggestions: %+v", item)
			}
		}
		banned := decode(request("q="+url.QueryEscape("封禁候选"), principal))
		if len(banned) != 0 {
			t.Fatalf("banned user appeared: %+v", banned)
		}
	})

	t.Run("参数校验", func(t *testing.T) {
		for _, raw := range []string{"q=" + strings.Repeat("a", 33), "q=ok&limit=11"} {
			recorder := request(raw, principal)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("query %q status=%d want 400", raw, recorder.Code)
			}
		}
		if recorder := request("q=", principal); recorder.Code != http.StatusOK {
			t.Fatalf("empty query status=%d want 200", recorder.Code)
		}
	})

	t.Run("未登录", func(t *testing.T) {
		recorder := request("q="+url.QueryEscape("测试"), nil)
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("status=%d want 401", recorder.Code)
		}
	})
}

func TestSuggestMentionUsersDefaultOrder(t *testing.T) {
	fixture := newInteractionFixture(t)
	suffix := time.Now().UnixNano()
	recentOld := insertMentionUser(t, fixture.db, fmt.Sprintf("05%04d", suffix%10000), "最近提及旧", "active", "user")
	recentNew := insertMentionUser(t, fixture.db, fmt.Sprintf("04%04d", suffix%10000), "最近提及新", "active", "user")
	mutual := insertMentionUser(t, fixture.db, fmt.Sprintf("03%04d", suffix%10000), "相互关注", "active", "user")
	following := insertMentionUser(t, fixture.db, fmt.Sprintf("02%04d", suffix%10000), "单向关注", "active", "user")
	insertMentionUser(t, fixture.db, fmt.Sprintf("01%04d", suffix%10000), "无关用户", "active", "user")
	ctx := context.Background()
	for _, item := range []struct {
		handle string
		at     time.Time
	}{
		{fmt.Sprintf("05%04d", suffix%10000), time.Now().Add(-2 * time.Minute)},
		{fmt.Sprintf("04%04d", suffix%10000), time.Now().Add(-time.Minute)},
	} {
		if _, err := fixture.db.Exec(ctx, `
			INSERT INTO comments (content_id,user_id,body,created_at)
			VALUES ($1,$2,$3,$4)`, fixture.contentID, fixture.actorID, "@"+item.handle, item.at); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]int64{{fixture.actorID, mutual}, {mutual, fixture.actorID}, {fixture.actorID, following}} {
		if _, err := fixture.db.Exec(ctx, `INSERT INTO follows (follower_id,followee_id) VALUES ($1,$2)`, pair[0], pair[1]); err != nil {
			t.Fatal(err)
		}
	}
	handler := NewHandler(fixture.db, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	request := httptest.NewRequest(http.MethodGet, "/api/v1/users/suggest?q=&limit=10", nil)
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: fixture.actorID, Handle: fixture.handle}))
	recorder := httptest.NewRecorder()
	handler.suggestMentionUsers(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var payload struct {
		Data struct {
			Items []mentionUser `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	got := make([]int64, 0, len(payload.Data.Items))
	for _, item := range payload.Data.Items {
		got = append(got, item.ID)
	}
	want := []int64{recentNew, recentOld, mutual, following}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("ids=%v want %v", got, want)
	}
}

func TestMentionedHandlesAcceptsShortNightID(t *testing.T) {
	got := mentionedHandles("手写 @34 与 @000034，邮箱 a@34.com")
	if len(got) != 2 || got[0] != "34" || got[1] != "000034" {
		t.Fatalf("handles=%v want [34 000034]", got)
	}
}

func TestMentionedHandlesRejectsEmail(t *testing.T) {
	if got := mentionedHandles("联系 a@34.com"); len(got) != 0 {
		t.Fatalf("handles=%v want none", got)
	}
}

func TestReplyMentionDoesNotDuplicateNotification(t *testing.T) {
	fixture := newInteractionFixture(t)
	suffix := time.Now().UnixNano()
	targetHandle := fmt.Sprintf("06%04d", suffix%10000)
	targetID := insertMentionUser(t, fixture.db, targetHandle, "回复目标", "active", "user")
	ctx := context.Background()
	var parentID int64
	if err := fixture.db.QueryRow(ctx, `
		INSERT INTO comments (content_id,user_id,body)
		VALUES ($1,$2,'原评论') RETURNING id`, fixture.contentID, targetID).Scan(&parentID); err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(fixture.db, nil, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	body := fmt.Sprintf(`{"body":"@%s 回复提及","parent_id":%d}`, targetHandle, parentID)
	request := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/api/v1/contents/%d/comments", fixture.contentID), strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.SetPathValue("id", fmt.Sprint(fixture.contentID))
	request = request.WithContext(auth.WithPrincipal(request.Context(), auth.Principal{UserID: fixture.actorID, Handle: fixture.handle}))
	recorder := httptest.NewRecorder()
	handler.addComment(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	var count int
	var title string
	if err := fixture.db.QueryRow(ctx, `
		SELECT count(*), COALESCE(max(title),'') FROM user_notifications
		WHERE user_id=$1 AND actor_id=$2`, targetID, fixture.actorID).Scan(&count, &title); err != nil {
		t.Fatal(err)
	}
	if count != 1 || !strings.Contains(title, "回复了你的评论") {
		t.Fatalf("notifications count=%d title=%q want one reply notification", count, title)
	}
}

func insertMentionUser(t *testing.T, db *pgxpool.Pool, handle, displayName, status, role string) int64 {
	t.Helper()
	var id int64
	row := db.QueryRow(context.Background(), `
		INSERT INTO users (handle,email,password_hash,display_name,status,role)
		VALUES ($1,$2,'x',$3,$4,$5) RETURNING id`,
		handle, fmt.Sprintf("%s@example.test", handle), displayName, status, role)
	if err := row.Scan(&id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, id) })
	return id
}
