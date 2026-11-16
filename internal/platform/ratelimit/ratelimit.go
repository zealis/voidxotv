// Package ratelimit 给写接口做「用户 + 动作」的固定窗口限流。
//
// 只计数、不排队：超限直接让调用方回 429，前端把「XX速度太快啦」显示出来。
// Redis 不可用时一律放行——限流是体验保护，不该在依赖故障时把所有人的操作都挡掉。
package ratelimit

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/yejie/voidxotv/internal/platform/httpserver"
)

const keyPrefix = "yejie:rl:"

// Limiter 是所有写接口共享的限流器；零值（nil）视为不限制，
// 这样单元测试或未注入依赖的模块不会被意外拦住。
type Limiter struct {
	client *goredis.Client
	log    *slog.Logger
}

func New(client *goredis.Client, log *slog.Logger) *Limiter {
	if client == nil {
		return nil
	}
	return &Limiter{client: client, log: log}
}

// 固定窗口：第一次 INCR 时设过期，随后返回计数与剩余毫秒。
// 窗口从第一次操作开始算，不做滑动窗口——写接口只需要挡住「一直点」。
var incrScript = goredis.NewScript(`
local n = redis.call('INCR', KEYS[1])
if n == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
local ttl = redis.call('PTTL', KEYS[1])
return {n, ttl}
`)

// Allow 记一次操作，返回是否放行与建议等待时长（超限时 > 0）。
func (l *Limiter) Allow(ctx context.Context, scope string, subject int64, limit int, window time.Duration) (bool, time.Duration) {
	if l == nil || l.client == nil || limit <= 0 || window <= 0 {
		return true, 0
	}
	key := fmt.Sprintf("%s%s:%d", keyPrefix, scope, subject)
	values, err := incrScript.Run(ctx, l.client, []string{key}, window.Milliseconds()).Slice()
	if err != nil {
		if l.log != nil {
			l.log.Warn("ratelimit: redis unavailable, allowing", "scope", scope, "error", err)
		}
		return true, 0
	}
	if len(values) != 2 {
		return true, 0
	}
	count, ok := asInt64(values[0])
	if !ok {
		return true, 0
	}
	if count <= int64(limit) {
		return true, 0
	}
	ttl, _ := asInt64(values[1])
	if ttl <= 0 {
		ttl = window.Milliseconds()
	}
	return false, time.Duration(ttl) * time.Millisecond
}

// Guard 是写接口里的一行式用法：超限时自己写 429 并返回 false。
// label 是给用户看的动作名（「点赞」「评论」「上传」）。
func (l *Limiter) Guard(w http.ResponseWriter, r *http.Request, scope, label string,
	subject int64, limit int, window time.Duration) bool {
	allowed, retryAfter := l.Allow(r.Context(), scope, subject, limit, window)
	if allowed {
		return true
	}
	httpserver.TooManyRequests(w, r, label, retryAfter)
	return false
}

// asInt64 兼容 go-redis 把 Lua 数字解成 int64 或字符串两种情况。
func asInt64(value any) (int64, bool) {
	switch v := value.(type) {
	case int64:
		return v, true
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}
