package content

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestProbeDirectVideoRejectsInternalAddressBeforeRequest(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusPartialContent)
	}))
	defer server.Close()

	checker := NewSourceChecker(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if probeDirectVideo(context.Background(), checker.client, server.URL) {
		t.Fatal("loopback URL must not be probed")
	}
	if hits.Load() != 0 {
		t.Fatalf("internal endpoint received %d requests", hits.Load())
	}
}

func TestSourceCheckerClientRejectsUnsafeRedirect(t *testing.T) {
	checker := NewSourceChecker(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if checker.client.CheckRedirect == nil {
		t.Fatal("source checker must validate redirect targets")
	}
	request, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/private", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := checker.client.CheckRedirect(request, []*http.Request{{URL: request.URL}}); err == nil {
		t.Fatal("redirect to loopback must be rejected")
	}
}

func TestSourceCheckerClientAllowsPublicRedirect(t *testing.T) {
	checker := NewSourceChecker(nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if checker.client.CheckRedirect == nil {
		t.Fatal("source checker must validate redirect targets")
	}
	request, err := http.NewRequest(http.MethodGet, "https://1.1.1.1/video.mp4", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := checker.client.CheckRedirect(request, []*http.Request{{URL: request.URL}}); err != nil {
		t.Fatalf("public redirect rejected: %v", err)
	}
}
