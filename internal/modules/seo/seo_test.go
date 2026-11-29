package seo

import "testing"

func TestExternalContentURL(t *testing.T) {
	if got := externalContentURL("external_direct", "https://cdn.example.com/video.mp4"); got != "https://cdn.example.com/video.mp4" {
		t.Fatalf("public external URL = %q", got)
	}
	for _, raw := range []string{
		"http://127.0.0.1/video.mp4",
		"http://169.254.169.254/latest/meta-data/",
		"http://user:pass@1.1.1.1/video.mp4",
		"ftp://1.1.1.1/video.mp4",
	} {
		if got := externalContentURL("external_direct", raw); got != "" {
			t.Fatalf("unsafe external URL %q returned %q", raw, got)
		}
	}
	if got := externalContentURL("uploaded", "https://cdn.example.com/video.mp4"); got != "" {
		t.Fatalf("uploaded content returned external URL %q", got)
	}
}

func TestManifestThumbnailPrefersCustomPoster(t *testing.T) {
	files := []manifestFile{
		{Key: "media/7/v1/cover-1280x720.webp"},
		{Key: "media/7/v1/poster-123.webp"},
	}
	if got := manifestThumbnail(files); got != "media/7/v1/poster-123.webp" {
		t.Fatalf("thumbnail = %q, want custom poster", got)
	}
}

func TestManifestThumbnailFallsBackToAutomaticCover(t *testing.T) {
	files := []manifestFile{{Key: "media/7/v1/cover-1280x720.webp"}}
	if got := manifestThumbnail(files); got != "media/7/v1/cover-1280x720.webp" {
		t.Fatalf("thumbnail = %q, want automatic cover", got)
	}
}

func TestManifestThumbnailPrefersVersionedPosterOverLegacy(t *testing.T) {
	files := []manifestFile{
		{Key: "media/7/v1/poster.webp"},
		{Key: "media/7/v1/poster-456.png"},
	}
	if got := manifestThumbnail(files); got != "media/7/v1/poster-456.png" {
		t.Fatalf("thumbnail = %q, want versioned poster", got)
	}
}
