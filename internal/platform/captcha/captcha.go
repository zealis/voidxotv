// Package captcha 是登录 / 注册 / 找回密码等未认证入口的人机验证。
//
// 判定只在服务端：前端拿到的是各服务商下发的 token，能不能用由这里的
// siteverify 决定。配置放 system_settings，后台「功能开关」读写；
// 请求出错一律按「不通过」处理，绝不因为上游超时就放行。
package captcha

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Provider 是后台可选的验证服务商；off 表示关闭。
type Provider string

const (
	ProviderOff       Provider = "off"
	ProviderTurnstile Provider = "turnstile"
	ProviderGeetest   Provider = "geetest"
	ProviderRecaptcha Provider = "recaptcha"
	ProviderHCaptcha  Provider = "hcaptcha"
)

const settingPrefix = "captcha."

// ErrRequired 表示「人机验证已开启但这次请求没带 token」，前端据此弹窗。
var ErrRequired = errors.New("请先完成安全验证")

// ErrInvalid 表示 token 无效 / 校验未通过 / 上游不可用。
var ErrInvalid = errors.New("安全验证未通过，请重试")

// Payload 是前端提交的验证结果。除极验 v4 外都只用 Token。
type Payload struct {
	Token     string `json:"token"`
	LotNumber string `json:"lot_number,omitempty"`
	Output    string `json:"captcha_output,omitempty"`
	PassToken string `json:"pass_token,omitempty"`
	GenTime   string `json:"gen_time,omitempty"`
}

func (p Payload) empty() bool {
	return strings.TrimSpace(p.Token) == "" && strings.TrimSpace(p.LotNumber) == ""
}

// Config 是一组服务商配置。SecretKey 只留在服务端。
type Config struct {
	Provider  Provider `json:"provider"`
	SiteKey   string   `json:"site_key"`
	SecretKey string   `json:"-"`
}

// Enabled 只在「选了服务商 + 两个密钥都在」时成立；半配置状态按关闭处理，
// 否则前台会一直弹一个永远过不去的验证框。
func (c Config) Enabled() bool {
	return c.Provider != ProviderOff && c.Provider != "" &&
		strings.TrimSpace(c.SiteKey) != "" && strings.TrimSpace(c.SecretKey) != ""
}

// Public 是下发给前端的部分：不含 secret。
type Public struct {
	Enabled  bool     `json:"enabled"`
	Provider Provider `json:"provider"`
	SiteKey  string   `json:"site_key"`
}

// Public 给匿名请求的视图。未启用时把 provider 与 site_key 一并清空：
// 关着的时候前端既不需要、也不该拿到上一家用过的站点密钥（换服务商后这里常留着旧值）。
func (c Config) Public() Public {
	if !c.Enabled() {
		return Public{Enabled: false, Provider: ProviderOff, SiteKey: ""}
	}
	return Public{Enabled: true, Provider: c.Provider, SiteKey: c.SiteKey}
}

// AdminView 是后台读接口的视图：secret 只回「是否已配置」。
type AdminView struct {
	Provider         Provider `json:"provider"`
	SiteKey          string   `json:"site_key"`
	SecretConfigured bool     `json:"secret_configured"`
	Enabled          bool     `json:"enabled"`
}

func (c Config) AdminView() AdminView {
	return AdminView{
		Provider: c.Provider, SiteKey: c.SiteKey,
		SecretConfigured: strings.TrimSpace(c.SecretKey) != "", Enabled: c.Enabled(),
	}
}

// validProvider 防止后台把任意字符串写进配置。
func validProvider(p Provider) bool {
	switch p {
	case ProviderOff, ProviderTurnstile, ProviderGeetest, ProviderRecaptcha, ProviderHCaptcha:
		return true
	}
	return false
}

// LoadConfig 读 system_settings 的 captcha.*；缺键回落「关闭」。
func LoadConfig(ctx context.Context, db *pgxpool.Pool) (Config, error) {
	cfg := Config{Provider: ProviderOff}
	rows, err := db.Query(ctx, `SELECT key, value FROM system_settings WHERE key LIKE 'captcha.%'`)
	if err != nil {
		return cfg, fmt.Errorf("captcha: load config: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return cfg, err
		}
		switch key {
		case "captcha.provider":
			if validProvider(Provider(value)) {
				cfg.Provider = Provider(value)
			}
		case "captcha.site_key":
			cfg.SiteKey = value
		case "captcha.secret_key":
			cfg.SecretKey = value
		}
	}
	return cfg, rows.Err()
}

// SaveConfig 写入配置；secret 传空表示「保持原值」（后台不回显密钥）。
func SaveConfig(ctx context.Context, db *pgxpool.Pool, adminID int64,
	provider Provider, siteKey, secretKey string) (Config, error) {
	if !validProvider(provider) {
		return Config{}, fmt.Errorf("captcha: unknown provider %q", provider)
	}
	current, err := LoadConfig(ctx, db)
	if err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(secretKey) == "" {
		secretKey = current.SecretKey
	}
	// 一次 upsert 三个键，不按项逐条发 SQL。
	if _, err := db.Exec(ctx, `
		INSERT INTO system_settings (key, value, updated_by, updated_at)
		SELECT t.k, t.v, $3, now()
		FROM unnest($1::text[], $2::text[]) AS t(k, v)
		ON CONFLICT (key) DO UPDATE SET
		  value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		[]string{"captcha.provider", "captcha.site_key", "captcha.secret_key"},
		[]string{string(provider), strings.TrimSpace(siteKey), strings.TrimSpace(secretKey)},
		adminID); err != nil {
		return Config{}, fmt.Errorf("captcha: save config: %w", err)
	}
	return Config{Provider: provider, SiteKey: strings.TrimSpace(siteKey), SecretKey: strings.TrimSpace(secretKey)}, nil
}

// Service 缓存配置 30 秒：登录接口每个请求都读一次 system_settings 太浪费，
// 后台保存后会主动 Invalidate，正常情况下立即生效。
// endpoints 允许测试与私有化部署替换上游地址。
type endpoints struct {
	turnstile string
	recaptcha string
	hcaptcha  string
	geetest   string
}

type Service struct {
	db     *pgxpool.Pool
	log    *slog.Logger
	client *http.Client
	ep     endpoints

	mu     sync.RWMutex
	cfg    Config
	loaded time.Time
}

func New(db *pgxpool.Pool, log *slog.Logger) *Service {
	return &Service{
		db: db, log: log,
		client: &http.Client{Timeout: 6 * time.Second},
		ep: endpoints{
			turnstile: "https://challenges.cloudflare.com/turnstile/v0/siteverify",
			recaptcha: "https://www.google.com/recaptcha/api/siteverify",
			hcaptcha:  "https://api.hcaptcha.com/siteverify",
			geetest:   "https://gcaptcha4.geetest.com/validate",
		},
	}
}

const cacheTTL = 30 * time.Second

// Current 返回当前配置；读库失败时回落到「关闭」，避免把所有人挡在门外。
func (s *Service) Current(ctx context.Context) Config {
	if s == nil {
		return Config{Provider: ProviderOff}
	}
	s.mu.RLock()
	if !s.loaded.IsZero() && time.Since(s.loaded) < cacheTTL {
		cfg := s.cfg
		s.mu.RUnlock()
		return cfg
	}
	s.mu.RUnlock()

	cfg, err := LoadConfig(ctx, s.db)
	if err != nil {
		if s.log != nil {
			s.log.Warn("captcha: load config failed, treating as disabled", "error", err)
		}
		return Config{Provider: ProviderOff}
	}
	s.mu.Lock()
	s.cfg, s.loaded = cfg, time.Now()
	s.mu.Unlock()
	return cfg
}

// Invalidate 让下一次请求重新读库（后台保存后调用）。
func (s *Service) Invalidate() {
	if s == nil {
		return
	}
	s.mu.Lock()
	s.loaded = time.Time{}
	s.mu.Unlock()
}

// Require 是接口层的统一闸门：未开启直接放行；开启但没带 token 返回 ErrRequired；
// token 无效返回 ErrInvalid。remoteIP 只用于服务商风控，不参与判定。
func (s *Service) Require(ctx context.Context, payload Payload, remoteIP string) error {
	cfg := s.Current(ctx)
	if !cfg.Enabled() {
		return nil
	}
	if payload.empty() {
		return ErrRequired
	}
	return s.verify(ctx, cfg, payload, remoteIP)
}

func (s *Service) verify(ctx context.Context, cfg Config, payload Payload, remoteIP string) error {
	switch cfg.Provider {
	case ProviderTurnstile:
		return s.verifyTurnstile(ctx, cfg, payload.Token, remoteIP)
	case ProviderRecaptcha:
		return s.verifyRecaptcha(ctx, cfg, payload.Token, remoteIP)
	case ProviderHCaptcha:
		return s.verifyHCaptcha(ctx, cfg, payload.Token, remoteIP)
	case ProviderGeetest:
		return s.verifyGeetest(ctx, cfg, payload)
	default:
		return ErrInvalid
	}
}

// postForm 统一发 x-www-form-urlencoded 请求并解 JSON。
func (s *Service) postForm(ctx context.Context, endpoint string, form url.Values) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var data map[string]any
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		return nil, err
	}
	return data, nil
}

func (s *Service) verifyTurnstile(ctx context.Context, cfg Config, token, remoteIP string) error {
	form := url.Values{"secret": {cfg.SecretKey}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	data, err := s.postForm(ctx, s.ep.turnstile, form)
	if err != nil {
		s.warn("turnstile", err)
		return ErrInvalid
	}
	if ok, _ := data["success"].(bool); ok {
		return nil
	}
	return ErrInvalid
}

func (s *Service) verifyRecaptcha(ctx context.Context, cfg Config, token, remoteIP string) error {
	form := url.Values{"secret": {cfg.SecretKey}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	data, err := s.postForm(ctx, s.ep.recaptcha, form)
	if err != nil {
		s.warn("recaptcha", err)
		return ErrInvalid
	}
	if ok, _ := data["success"].(bool); ok {
		return nil
	}
	return ErrInvalid
}

func (s *Service) verifyHCaptcha(ctx context.Context, cfg Config, token, remoteIP string) error {
	form := url.Values{"secret": {cfg.SecretKey}, "response": {token}, "sitekey": {cfg.SiteKey}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}
	data, err := s.postForm(ctx, s.ep.hcaptcha, form)
	if err != nil {
		s.warn("hcaptcha", err)
		return ErrInvalid
	}
	if ok, _ := data["success"].(bool); ok {
		return nil
	}
	return ErrInvalid
}

// verifyGeetest 走极验 v4：四个字段 + sign_token = HMAC-SHA256(lot_number, captcha_key)。
// 注意 status 与 result 是两个维度：status=success 只代表接口调通，判定看 result。
func (s *Service) verifyGeetest(ctx context.Context, cfg Config, payload Payload) error {
	if payload.LotNumber == "" || payload.Output == "" || payload.PassToken == "" || payload.GenTime == "" {
		return ErrRequired
	}
	mac := hmac.New(sha256.New, []byte(cfg.SecretKey))
	mac.Write([]byte(payload.LotNumber))
	sign := hex.EncodeToString(mac.Sum(nil))
	endpoint := s.ep.geetest + "?captcha_id=" + url.QueryEscape(cfg.SiteKey)
	form := url.Values{
		"lot_number":     {payload.LotNumber},
		"captcha_output": {payload.Output},
		"pass_token":     {payload.PassToken},
		"gen_time":       {payload.GenTime},
		"sign_token":     {sign},
	}
	data, err := s.postForm(ctx, endpoint, form)
	if err != nil {
		s.warn("geetest", err)
		return ErrInvalid
	}
	status, _ := data["status"].(string)
	result, _ := data["result"].(string)
	if status == "success" && result == "success" {
		return nil
	}
	return ErrInvalid
}

func (s *Service) warn(provider string, err error) {
	if s.log != nil {
		s.log.Warn("captcha: verify request failed", "provider", provider, "error", err)
	}
}

// ProviderLabel 给后台下拉与提示用。
func ProviderLabel(p Provider) string {
	switch p {
	case ProviderTurnstile:
		return "Cloudflare Turnstile"
	case ProviderGeetest:
		return "极验 Geetest v4"
	case ProviderRecaptcha:
		return "Google reCAPTCHA"
	case ProviderHCaptcha:
		return "hCaptcha"
	default:
		return "关闭"
	}
}
