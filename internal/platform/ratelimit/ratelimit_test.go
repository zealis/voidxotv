package ratelimit

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// testLimiter 连本机开发 Redis（6380）；连不上就跳过，不让单测依赖外部服务。
func testLimiter(t *testing.T) *Limiter {
	t.Helper()
	addr := os.Getenv("YJ_TEST_REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6380"
	}
	client := goredis.NewClient(&goredis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		t.Skipf("本机 Redis 不可用（%s），跳过限流集成测试", addr)
	}
	t.Cleanup(func() { _ = client.Close() })
	return New(client, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestAllowStopsAtLimit(t *testing.T) {
	limiter := testLimiter(t)
	ctx := context.Background()
	subject := time.Now().UnixNano() // 每次用新 subject，避免测试互相污染

	for i := 0; i < 3; i++ {
		allowed, retry := limiter.Allow(ctx, "test", subject, 3, time.Minute)
		if !allowed || retry != 0 {
			t.Fatalf("第 %d 次应当放行，allowed=%v retry=%v", i+1, allowed, retry)
		}
	}
	allowed, retry := limiter.Allow(ctx, "test", subject, 3, time.Minute)
	if allowed {
		t.Fatal("超过上限后应当拒绝")
	}
	if retry <= 0 || retry > time.Minute {
		t.Fatalf("等待时长应在 (0, 1m] 之间，实际 %v", retry)
	}
}

func TestAllowWindowExpires(t *testing.T) {
	limiter := testLimiter(t)
	ctx := context.Background()
	subject := time.Now().UnixNano()

	if allowed, _ := limiter.Allow(ctx, "test", subject, 1, 300*time.Millisecond); !allowed {
		t.Fatal("首次应当放行")
	}
	if allowed, _ := limiter.Allow(ctx, "test", subject, 1, 300*time.Millisecond); allowed {
		t.Fatal("窗口内第二次应当拒绝")
	}
	time.Sleep(400 * time.Millisecond)
	if allowed, _ := limiter.Allow(ctx, "test", subject, 1, 300*time.Millisecond); !allowed {
		t.Fatal("窗口过期后应当重新放行")
	}
}

func TestNilLimiterAlwaysAllows(t *testing.T) {
	var limiter *Limiter
	if allowed, _ := limiter.Allow(context.Background(), "test", 1, 1, time.Minute); !allowed {
		t.Fatal("未注入限流器时应当放行")
	}
}

func TestScopesCountIndependently(t *testing.T) {
	limiter := testLimiter(t)
	ctx := context.Background()
	subject := time.Now().UnixNano()

	if allowed, _ := limiter.Allow(ctx, "like", subject, 1, time.Minute); !allowed {
		t.Fatal("like 首次应当放行")
	}
	if allowed, _ := limiter.Allow(ctx, "like", subject, 1, time.Minute); allowed {
		t.Fatal("like 第二次应当拒绝")
	}
	// 同一个人点收藏不该被点赞的计数连带。
	if allowed, _ := limiter.Allow(ctx, "favorite", subject, 1, time.Minute); !allowed {
		t.Fatal("favorite 应当独立计数")
	}
}
