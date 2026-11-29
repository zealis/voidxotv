package remoteurl

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestValidateRejectsUnsafeURLs(t *testing.T) {
	blocked := []string{
		"http://127.0.0.1/video.mp4",
		"http://localhost/video.mp4",
		"http://10.0.0.8/video.mp4",
		"http://192.168.1.10/video.mp4",
		"http://172.16.5.4/video.mp4",
		"http://169.254.169.254/latest/meta-data/",
		"http://100.100.100.200/latest/meta-data/",
		"http://[::1]/video.mp4",
		"ftp://1.1.1.1/video.mp4",
		"http://user:pass@1.1.1.1/video.mp4",
	}
	for _, raw := range blocked {
		t.Run(raw, func(t *testing.T) {
			if err := Validate(raw); err == nil {
				t.Fatalf("expected %q to be rejected", raw)
			}
		})
	}
}

func TestValidateAllowsPublicLiteralAddresses(t *testing.T) {
	for _, raw := range []string{"https://1.1.1.1/video.mp4", "http://8.8.8.8/video.mp4", ""} {
		if err := Validate(raw); err != nil {
			t.Fatalf("expected %q to be allowed, got %v", raw, err)
		}
	}
}

func TestNewClientRejectsUnsafeRedirect(t *testing.T) {
	client := NewClient(time.Second)
	if client.CheckRedirect == nil {
		t.Fatal("client must validate redirect targets")
	}
	request, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/private", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckRedirect(request, []*http.Request{{URL: request.URL}}); err == nil {
		t.Fatal("redirect to loopback must be rejected")
	}
}

func TestNewClientLimitsRedirects(t *testing.T) {
	client := NewClient(time.Second)
	request, err := http.NewRequest(http.MethodGet, "https://1.1.1.1/video.mp4", nil)
	if err != nil {
		t.Fatal(err)
	}
	via := []*http.Request{{URL: request.URL}, {URL: request.URL}, {URL: request.URL}}
	if err := client.CheckRedirect(request, via); err == nil {
		t.Fatal("redirect limit must be enforced")
	}
}

func TestValidatePublicIgnoresTrustedHosts(t *testing.T) {
	SetTrustedHosts([]string{"127.0.0.1"})
	defer SetTrustedHosts(nil)
	if err := Validate("http://127.0.0.1/connector"); err != nil {
		t.Fatalf("trusted connector host rejected: %v", err)
	}
	if err := ValidatePublic("http://127.0.0.1/video.mp4"); err == nil {
		t.Fatal("public validator must not trust connector allowlist")
	}
}

func TestNewClientDoesNotTrustConnectorAllowlist(t *testing.T) {
	SetTrustedHosts([]string{"127.0.0.1"})
	defer SetTrustedHosts(nil)
	client := NewClient(time.Second)
	request, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/private", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckRedirect(request, []*http.Request{{URL: request.URL}}); err == nil {
		t.Fatal("connector allowlist must not bypass public URL validation")
	}
}

func TestNewClientDisablesProxy(t *testing.T) {
	client := NewClient(time.Second)
	transport, ok := client.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("unexpected transport type %T", client.Transport)
	}
	if transport.Proxy != nil {
		t.Fatal("proxy must be disabled so it cannot bypass address validation")
	}
}

func TestSafeDialContextRejectsLoopback(t *testing.T) {
	connection, err := safeDialContext(context.Background(), "tcp", "127.0.0.1:80")
	if err == nil {
		_ = connection.Close()
		t.Fatal("loopback dial must be rejected")
	}
}
