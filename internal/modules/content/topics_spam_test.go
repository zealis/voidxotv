package content

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/yejie/voidxotv/internal/modules/spam"
)

func TestCreateUserTopicRoutesBySpam(t *testing.T) {
	db, userID := newTopicTestUser(t)
	svc := NewService(NewRepository(db))
	svc.checkSpam = func(_ context.Context, fields ...spam.Field) error {
		for _, field := range fields {
			if strings.Contains(field.Value, "敏感测试词") {
				return &spam.BlockedError{Label: field.Label, Hits: []string{"敏感测试词"}}
			}
		}
		return nil
	}
	suffix := time.Now().Unix()

	clean, created, err := svc.CreateUserTopic(context.Background(), userID, fmt.Sprintf("普通测试话题%d", suffix))
	if err != nil {
		t.Fatal(err)
	}
	if !created || clean.Status != "available" {
		t.Fatalf("clean topic = %#v, created=%v; want available", clean, created)
	}

	blocked, created, err := svc.CreateUserTopic(context.Background(), userID, fmt.Sprintf("敏感测试词话题%d", suffix))
	if err != nil {
		t.Fatal(err)
	}
	if !created || blocked.Status != "pending" {
		t.Fatalf("sensitive topic = %#v, created=%v; want pending", blocked, created)
	}
}

func TestCreateUserTopicSpamErrorPending(t *testing.T) {
	db, userID := newTopicTestUser(t)
	svc := NewService(NewRepository(db))
	svc.checkSpam = func(context.Context, ...spam.Field) error { return errors.New("spam unavailable") }
	topic, created, err := svc.CreateUserTopic(context.Background(), userID, fmt.Sprintf("检测异常话题%d", time.Now().Unix()))
	if err != nil {
		t.Fatal(err)
	}
	if !created || topic.Status != "pending" {
		t.Fatalf("topic = %#v, created=%v; want pending on detection error", topic, created)
	}
}

func TestCreateUserTopicIdempotentKeepsStatus(t *testing.T) {
	db, userID := newTopicTestUser(t)
	svc := NewService(NewRepository(db))
	name := fmt.Sprintf("幂等测试话题%d", time.Now().Unix())
	svc.checkSpam = func(context.Context, ...spam.Field) error {
		return &spam.BlockedError{Label: "话题名称", Hits: []string{"测试词"}}
	}
	first, created, err := svc.CreateUserTopic(context.Background(), userID, name)
	if err != nil {
		t.Fatal(err)
	}
	svc.checkSpam = func(context.Context, ...spam.Field) error { return nil }
	second, createdAgain, err := svc.CreateUserTopic(context.Background(), userID, name)
	if err != nil {
		t.Fatal(err)
	}
	if !created || createdAgain || first.ID != second.ID || first.Status != "pending" || second.Status != "pending" {
		t.Fatalf("first=%#v/%v second=%#v/%v; want same pending topic and created=false", first, created, second, createdAgain)
	}
}

func TestCreateUserTopicConcurrentIdempotent(t *testing.T) {
	db, userID := newTopicTestUser(t)
	svc := NewService(NewRepository(db))
	svc.checkSpam = func(context.Context, ...spam.Field) error { return nil }
	name := fmt.Sprintf("并发测试话题%d", time.Now().Unix())
	type result struct {
		topic   Topic
		created bool
		err     error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			topic, created, err := svc.CreateUserTopic(context.Background(), userID, name)
			results <- result{topic: topic, created: created, err: err}
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	var first Topic
	createdCount := 0
	for item := range results {
		if item.err != nil {
			t.Fatal(item.err)
		}
		if createdCount == 0 {
			first = item.topic
		}
		if item.topic.ID != first.ID || item.topic.Status != "available" {
			t.Fatalf("concurrent result = %#v, want id %d available", item.topic, first.ID)
		}
		if item.created {
			createdCount++
		}
	}
	if createdCount != 1 {
		t.Fatalf("created count = %d, want 1", createdCount)
	}
}

func newTopicTestUser(t *testing.T) (*pgxpool.Pool, int64) {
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
	var userID int64
	if err := db.QueryRow(ctx, `
		INSERT INTO users (handle, email, password_hash, display_name)
		VALUES ($1, $2, 'x', '话题审核测试') RETURNING id`,
		fmt.Sprintf("topicspam%d", suffix), fmt.Sprintf("topicspam%d@example.com", suffix)).Scan(&userID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = db.Exec(context.Background(), `DELETE FROM topics WHERE creator_id = $1`, userID)
		_, _ = db.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, userID)
		db.Close()
	})
	return db, userID
}
