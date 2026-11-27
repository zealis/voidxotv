package email

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yejie/voidxotv/internal/platform/config"
)

// SMTPSettings 是一份 SMTP 参数（服务器 / 端口 / 凭据 / 发件人）。
type SMTPSettings struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// Configured 与 Sender 的口径一致：host 与 from 都有才算配置了 SMTP。
func (c SMTPSettings) Configured() bool { return c.Host != "" && c.From != "" }

const smtpSettingPrefix = "smtp."

// SettingsService 让 SMTP 参数可以从后台「功能开关」动态配置：
// system_settings 的 smtp.* 优先，缺项回落环境变量（YJ_SMTP_*）。
// 配置缓存 30 秒——保存发生在 API 进程，发送在 Worker 进程，
// 跨进程 Invalidate 不可达，靠缓存窗口传播（保存后最多 30 秒生效）。
type SettingsService struct {
	db  *pgxpool.Pool
	env config.Config
	log *slog.Logger

	mu     sync.RWMutex
	cached SMTPSettings
	loaded time.Time
}

func NewSettingsService(db *pgxpool.Pool, env config.Config, log *slog.Logger) *SettingsService {
	return &SettingsService{db: db, env: env, log: log}
}

const smtpCacheTTL = 30 * time.Second

// envFallback 是 env 变量构造的兜底配置。
func (s *SettingsService) envFallback() SMTPSettings {
	return SMTPSettings{
		Host:     s.env.SMTPHost,
		Port:     s.env.SMTPPort,
		Username: s.env.SMTPUsername,
		Password: s.env.SMTPPassword,
		From:     s.env.SMTPFrom,
	}
}

// Current 返回当前生效的 SMTP 参数：DB 有值逐字段覆盖 env，全空回落 env。
// 读库失败回落 env（邮件发送不因配置读取失败而中断）。
func (s *SettingsService) Current(ctx context.Context) SMTPSettings {
	s.mu.RLock()
	if !s.loaded.IsZero() && time.Since(s.loaded) < smtpCacheTTL {
		cfg := s.cached
		s.mu.RUnlock()
		return cfg
	}
	s.mu.RUnlock()

	cfg, err := LoadSMTPSettings(ctx, s.db, s.env)
	if err != nil {
		if s.log != nil {
			s.log.Warn("email: load smtp settings failed, falling back to env", "error", err)
		}
		return s.envFallback()
	}
	s.mu.Lock()
	s.cached, s.loaded = cfg, time.Now()
	s.mu.Unlock()
	return cfg
}

// Invalidate 让下一次 Current 重新读库（同进程保存后调用；跨进程靠缓存窗口）。
func (s *SettingsService) Invalidate() {
	s.mu.Lock()
	s.loaded = time.Time{}
	s.mu.Unlock()
}

// LoadSMTPSettings 读 system_settings 的 smtp.*，缺项逐字段回落环境变量。
func LoadSMTPSettings(ctx context.Context, db *pgxpool.Pool, env config.Config) (SMTPSettings, error) {
	cfg := SMTPSettings{
		Host: env.SMTPHost, Port: env.SMTPPort,
		Username: env.SMTPUsername, Password: env.SMTPPassword,
		From: env.SMTPFrom,
	}
	rows, err := db.Query(ctx, `SELECT key, value FROM system_settings WHERE key LIKE 'smtp.%'`)
	if err != nil {
		return cfg, fmt.Errorf("email: load smtp settings: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return cfg, err
		}
		switch key {
		case "smtp.host":
			cfg.Host = strings.TrimSpace(value)
		case "smtp.port":
			if port, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && port > 0 && port < 65536 {
				cfg.Port = port
			}
		case "smtp.username":
			cfg.Username = strings.TrimSpace(value)
		case "smtp.password":
			cfg.Password = value
		case "smtp.from":
			cfg.From = strings.TrimSpace(value)
		}
	}
	return cfg, rows.Err()
}

// SMTPSettingsExist 报告后台是否保存过 smtp.* 配置（用于回显来源 admin / env）。
func SMTPSettingsExist(ctx context.Context, db *pgxpool.Pool) (bool, error) {
	var exists bool
	err := db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM system_settings WHERE key LIKE 'smtp.%')`).Scan(&exists)
	return exists, err
}

// SaveSMTPSettings 写入配置；password 传空表示「保持原值」（后台不回显密码）。
func SaveSMTPSettings(ctx context.Context, db *pgxpool.Pool, adminID int64,
	host string, port int, username, password, from string) (SMTPSettings, error) {
	current, err := LoadSMTPSettings(ctx, db, config.Config{})
	if err != nil {
		return SMTPSettings{}, err
	}
	if strings.TrimSpace(password) == "" {
		password = current.Password
	}
	if port <= 0 || port >= 65536 {
		port = 587
	}
	keys := []string{"smtp.host", "smtp.port", "smtp.username", "smtp.password", "smtp.from"}
	values := []string{
		strings.TrimSpace(host), strconv.Itoa(port),
		strings.TrimSpace(username), password, strings.TrimSpace(from),
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO system_settings (key, value, updated_by, updated_at)
		SELECT t.k, t.v, $3, now()
		FROM unnest($1::text[], $2::text[]) AS t(k, v)
		ON CONFLICT (key) DO UPDATE SET
		  value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated_at = now()`,
		keys, values, adminID); err != nil {
		return SMTPSettings{}, fmt.Errorf("email: save smtp settings: %w", err)
	}
	return SMTPSettings{
		Host: strings.TrimSpace(host), Port: port,
		Username: strings.TrimSpace(username), Password: password,
		From: strings.TrimSpace(from),
	}, nil
}
