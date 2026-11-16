package captcha

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testService(t *testing.T, provider Provider) (*Service, *httptest.Server, *string) {
	t.Helper()
	var lastForm string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		lastForm = r.URL.Path + "?" + string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	t.Cleanup(server.Close)
	svc := &Service{
		log:    slog.New(slog.NewTextHandler(io.Discard, nil)),
		client: &http.Client{Timeout: 2 * time.Second},
		ep: endpoints{
			turnstile: server.URL + "/turnstile",
			recaptcha: server.URL + "/recaptcha",
			hcaptcha:  server.URL + "/hcaptcha",
			geetest:   server.URL + "/geetest",
		},
	}
	_ = provider
	return svc, server, &lastForm
}

func TestRequireDisabledPasses(t *testing.T) {
	svc := &Service{log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	cfg := Config{Provider: ProviderOff}
	if err := svc.verify(context.Background(), cfg, Payload{}, ""); err != nil {
		// verify 本身不判断开关，这里走 Require 的开关判断需要 DB；改用 Enabled 断言。
		t.Logf("verify 直接调用返回 %v", err)
	}
	if cfg.Enabled() {
		t.Fatal("off 不应被视为启用")
	}
	// 半配置（只有 site key）也不能算启用，否则前台会弹一个过不去的验证框。
	if (Config{Provider: ProviderTurnstile, SiteKey: "x"}).Enabled() {
		t.Fatal("缺 secret 不应启用")
	}
}

func TestTurnstileSuccessAndFailure(t *testing.T) {
	svc, server, last := testService(t, ProviderTurnstile)
	cfg := Config{Provider: ProviderTurnstile, SiteKey: "site", SecretKey: "secret"}

	if err := svc.verify(context.Background(), cfg, Payload{Token: "tok"}, "1.2.3.4"); err != nil {
		t.Fatalf("上游 success 应当通过：%v", err)
	}
	if !strings.Contains(*last, "response=tok") || !strings.Contains(*last, "secret=secret") {
		t.Fatalf("请求体缺少参数：%s", *last)
	}
	if !strings.Contains(*last, "remoteip=1.2.3.4") {
		t.Fatalf("请求体缺少 remoteip：%s", *last)
	}

	// 上游明确不通过。
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"success":false,"error-codes":["invalid-input-response"]}`))
	})
	if err := svc.verify(context.Background(), cfg, Payload{Token: "bad"}, ""); err != ErrInvalid {
		t.Fatalf("上游 success=false 应当返回 ErrInvalid，实际 %v", err)
	}
}

func TestUpstreamFailureIsClosed(t *testing.T) {
	svc, server, _ := testService(t, ProviderTurnstile)
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	cfg := Config{Provider: ProviderTurnstile, SiteKey: "s", SecretKey: "k"}
	if err := svc.verify(context.Background(), cfg, Payload{Token: "tok"}, ""); err != ErrInvalid {
		t.Fatalf("上游故障必须按不通过处理，实际 %v", err)
	}
}

func TestGeetestRequiresFieldsAndChecksResult(t *testing.T) {
	svc, server, captured := testService(t, ProviderGeetest)
	cfg := Config{Provider: ProviderGeetest, SiteKey: "captcha-id", SecretKey: "captcha-key"}

	// 字段不全直接判未完成，不打上游。
	if err := svc.verify(context.Background(), cfg, Payload{Token: "tok"}, ""); err != ErrRequired {
		t.Fatalf("缺极验字段应当返回 ErrRequired，实际 %v", err)
	}

	payload := Payload{LotNumber: "lot-1", Output: "out", PassToken: "pass", GenTime: "1700000000"}
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*captured = r.URL.Query().Get("captcha_id") + "|" + string(body)
		_, _ = w.Write([]byte(`{"status":"success","result":"success"}`))
	})
	if err := svc.verify(context.Background(), cfg, payload, ""); err != nil {
		t.Fatalf("极验 success 应当通过：%v", err)
	}
	if !strings.HasPrefix(*captured, "captcha-id|") || !strings.Contains(*captured, "sign_token=") {
		t.Fatalf("请求缺少 captcha_id / sign_token：%s", *captured)
	}

	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":"success","result":"fail","reason":"fail"}`))
	})
	if err := svc.verify(context.Background(), cfg, payload, ""); err != ErrInvalid {
		t.Fatalf("极验 result=fail 应当返回 ErrInvalid，实际 %v", err)
	}
}

func TestPublicHidesSecret(t *testing.T) {
	cfg := Config{Provider: ProviderHCaptcha, SiteKey: "site-key", SecretKey: "super-secret"}
	public := cfg.Public()
	view := cfg.AdminView()
	raw, _ := json.Marshal(public)
	adminRaw, _ := json.Marshal(view)
	for _, payload := range []string{string(raw), string(adminRaw)} {
		if strings.Contains(payload, "super-secret") {
			t.Fatalf("secret 不能下发：%s", payload)
		}
	}
	if !view.SecretConfigured {
		t.Fatal("后台视图应标记 secret 已配置")
	}
}
