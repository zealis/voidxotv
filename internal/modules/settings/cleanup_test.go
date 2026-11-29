package settings

import "testing"

func TestValidImageCleanupKey(t *testing.T) {
	allowed := []string{
		"avatars/1/old.webp",
		"backgrounds/1/old.webp",
		"media/7/v1/poster.webp",
		"media/7/v1/poster-123.png",
	}
	for _, key := range allowed {
		if !validImageCleanupKey(key) {
			t.Fatalf("expected cleanup key %q to be allowed", key)
		}
	}
	blocked := []string{
		"",
		"/tmp/poster.webp",
		"media/7/v1/master.m3u8",
		"media/../poster-123.webp",
		"https://example.com/poster.webp",
	}
	for _, key := range blocked {
		if validImageCleanupKey(key) {
			t.Fatalf("expected cleanup key %q to be rejected", key)
		}
	}
}
