package spam

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yejie/voidxotv/internal/platform/textfilter"
)

func TestCheckStrictRequiresInitializedService(t *testing.T) {
	previous := global
	global = nil
	t.Cleanup(func() { global = previous })
	if err := CheckStrict(context.Background(), Field{Label: "话题名称", Value: "普通话题"}); err == nil {
		t.Fatal("strict check should fail when spam service is not initialized")
	}
}

func TestCheckStrictAllowsCleanAndBlocksHit(t *testing.T) {
	previous := global
	global = &Service{
		enabled:  true,
		matcher:  textfilter.Compile([]string{"敏感词"}),
		ready:    true,
		lastPoll: time.Now(),
	}
	t.Cleanup(func() { global = previous })
	if err := CheckStrict(context.Background(), Field{Label: "话题名称", Value: "普通话题"}); err != nil {
		t.Fatalf("clean topic should pass: %v", err)
	}
	err := CheckStrict(context.Background(), Field{Label: "话题名称", Value: "包含敏感词的话题"})
	var blocked *BlockedError
	if !errors.As(err, &blocked) {
		t.Fatalf("sensitive topic error = %v, want BlockedError", err)
	}
}
