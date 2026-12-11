// Package config reads the server's settings from the environment and .env, and
// refuses ones that cannot work.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
	"golang.org/x/net/publicsuffix"

	"github.com/a1i6ek/id/internal/brand"
)

type Config struct {
	// Mode is prod or dev (MODE). Development signs in with fixed codes and
	// sends none; it is refused unless every address is on this machine, so
	// it never reaches a server.
	Mode Mode

	// Addr is the server's one listener, for the provider, the account API
	// and the admin API. Only the apps' servers should reach it: keep it on an
	// internal interface (ADR 0016).
	Addr string

	// MetricsAddr serves Prometheus's /metrics, apart from the API; empty
	// serves none. Only the scraper should reach it.
	MetricsAddr string

	Issuer string

	AccountURL string

	// PasskeyRPID is the WebAuthn relying party ID users' passkeys are bound
	// to (ID_PASSKEY_RP_ID): the sign-in pages' host, or a parent domain of
	// it so other sites on that domain may use the same passkeys. It can
	// never change once anybody has a passkey (ADR 0010).
	PasskeyRPID string

	AdminURL string

	SecureUserCookies  bool
	SecureAdminCookies bool

	KeyRotation time.Duration

	AuditRetention time.Duration

	AdminMFARequired bool

	RateLimit int

	// RequirePushedRequests refuses, for every application, an
	// authorization request not pushed first (RFC 9126 §5).
	RequirePushedRequests bool

	// LogLevel is the least severe line the server writes: debug, info, warn
	// or error.
	LogLevel slog.Level

	// TrustedProxies are the proxies whose X-Forwarded-For is believed. Empty
	// believes no one. Behind a proxy it must be set, or every request (and the
	// rate limit) counts as the proxy's.
	TrustedProxies []string

	// Ignored are the settings that are set but no longer do anything, each
	// with why, for the server to warn of.
	Ignored []string

	// SecretKey seals stored private keys and secrets. Losing it signs everyone
	// out; leaking it with the database lets anyone sign tokens.
	SecretKey string
	// OldSecretKeys are the keys before SecretKey (ID_OLD_SECRET_KEYS): what
	// they sealed still opens until `keys reseal` seals it again under
	// SecretKey, after which they can be dropped.
	OldSecretKeys []string
	// PwnedPasswordsURL is the breached-password range API new passwords are
	// checked against, "" for no check.
	PwnedPasswordsURL string

	// Organization, Mail and Phone seed the organisation's, the mail
	// server's and the phone channels' settings, until an administrator saves
	// those in the admin panel.
	Organization Organization
	Mail         Mail
	Phone        Phone

	DB DB

	Redis Redis

	// Insecure names each plain http URL ID_ALLOW_INSECURE_HTTP let
	// through that would otherwise have stopped the server; the server warns
	// of each as it starts. Empty without it.
	Insecure []string
}

// Mode is how the server treats sign-in codes: for real, or with a fixed one
// while developing. It is read from MODE, the one setting without the ID_
// prefix, so the line in .env reads MODE=dev or MODE=prod.
type Mode string

const (
	Production  Mode = "prod"
	Development Mode = "dev"
)

// modeSetting names the mode's setting.
const modeSetting = "MODE"

// Development says the server runs on a developer's machine: every emailed
// and phone sign-in code is DevelopmentCode's digits, nothing is sent, and
// a new code may be asked for at once.
func (c Config) Development() bool {
	return c.Mode == Development
}

func Origin(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}

	return parsed.Scheme + "://" + parsed.Host
}

const minSecretKeyLength = 32

// loopback says whether a host is this machine: localhost, a name under
// .localhost, 127.0.0.0/8 or ::1. Plain http is safe only there, where no
// network sits between the browser and the server.
func loopback(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// SecretKeyLooksWeak says whether a key falls short of 32 random bytes: 64
// characters of hex (and not one digit repeated), or else 43 characters with
// 16 distinct ones, which rules out a typed phrase.
func SecretKeyLooksWeak(key string) bool {
	distinct := map[rune]struct{}{}
	hex := true
	for _, r := range key {
		distinct[r] = struct{}{}
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			hex = false
		}
	}

	if hex {
		return len(key) < minHexSecretKeyLength || len(distinct) < minHexSecretKeyDigits
	}
	return len(key) < minSecretKeyCharacters || len(distinct) < minSecretKeyDistinct
}

const (
	minHexSecretKeyLength  = 64
	minHexSecretKeyDigits  = 8
	minSecretKeyCharacters = 43
	minSecretKeyDistinct   = 16
)

// Organization is the company the sign-in pages, mail and admin panel speak
// for. Each field set here fills the organisation's settings until an
// administrator first saves them in the admin panel.
type Organization struct {
	Name         string
	SupportEmail string
	SupportPhone string
	TermsURL     string
	PrivacyURL   string
	Timezone     string
}

// IsSet says some detail is configured.
func (o Organization) IsSet() bool {
	return o != Organization{}
}

type Mail struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

// Phone is how sign-in codes reach phone numbers: Telegram's verification
// gateway, WhatsApp's Cloud API, or both. A channel with what it needs is
// switched on.
type Phone struct {
	TelegramToken string

	WhatsAppPhoneNumberID string
	WhatsAppToken         string
	WhatsAppTemplate      string
	WhatsAppLanguage      string

	// TelegramURL and WhatsAppURL replace the services' own addresses, for
	// tests against stand-ins; "" is the real service.
	TelegramURL string
	WhatsAppURL string
}

// IsSet says a channel is configured.
func (p Phone) IsSet() bool {
	return p.TelegramToken != "" || p.WhatsAppPhoneNumberID != "" || p.WhatsAppToken != "" || p.WhatsAppTemplate != ""
}

type DB struct {
	Driver string
	DSN    string
	// MigrateDSN is the schema owner's, used only to migrate; the server then
	// runs as DSN's user, which may read and write rows and nothing more.
	// Empty migrates as DSN's user.
	MigrateDSN string
	TimeZone   string
	LogQueries bool
	Migrate    bool

	MaxConns int
	// StatementTimeout and IdleInTransactionTimeout are Postgres's own
	// limits on each connection: a query, or a transaction left open, past
	// them is ended by the database rather than held for ever.
	StatementTimeout         time.Duration
	IdleInTransactionTimeout time.Duration
}

type Redis struct {
	Host      string
	Port      int
	Username  string
	Password  string
	TLS       bool
	CacheDB   int
	SessionDB int
	Prefix    string
}

func (r Redis) Enabled() bool {
	return r.Host != ""
}

func (r Redis) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

func env(setting string) string {
	return brand.EnvPrefix + setting
}

// envFile is .env.local, this machine's, when there is one; else .env.prod,
// Docker's and the server's. scripts/lib.sh's env_file chooses alike.
func envFile() string {
	if _, err := os.Stat(".env.local"); err == nil {
		return ".env.local"
	}
	return ".env.prod"
}

func read() (*viper.Viper, error) {
	v := viper.New()
	v.SetConfigFile(envFile())
	v.SetConfigType("env")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	return v, nil
}

func Load() (Config, error) {
	v, err := read()
	if err != nil {
		return Config{}, err
	}

	// The listener serves the admin API too, so it stays on loopback unless
	// an installation says otherwise; the container image overrides it.
	v.SetDefault(modeSetting, string(Production))
	v.SetDefault(env("ADDR"), "127.0.0.1:8080")
	v.SetDefault(env("TRUSTED_PROXIES"), "")
	v.SetDefault(env("RATE_LIMIT"), 20)
	v.SetDefault(env("LOG_LEVEL"), "info")
	v.SetDefault(env("ADMIN_MFA"), "optional")
	v.SetDefault(env("KEY_ROTATION_DAYS"), 90)
	v.SetDefault(env("AUDIT_RETENTION_DAYS"), 365)
	v.SetDefault(env("ISSUER"), "http://localhost:8080")
	v.SetDefault(env("ADMIN_URL"), "http://localhost:8081")
	v.SetDefault(env("SMTP_PORT"), 587)
	v.SetDefault(env("SMTP_FROM"), "no-reply@localhost")
	v.SetDefault(env("WHATSAPP_TEMPLATE_LANGUAGE"), "en")
	v.SetDefault(env("DB_DRIVER"), "postgres")
	v.SetDefault(env("DB_TIMEZONE"), "UTC")
	v.SetDefault(env("DB_LOG_QUERIES"), false)
	v.SetDefault(env("DB_MIGRATE"), true)
	v.SetDefault(env("DB_MAX_CONNS"), 25)
	v.SetDefault(env("DB_STATEMENT_TIMEOUT"), "15s")
	v.SetDefault(env("DB_IDLE_IN_TRANSACTION_TIMEOUT"), "60s")
	v.SetDefault(env("REDIS_PORT"), 6379)
	v.SetDefault(env("REDIS_CACHE_DB"), 0)
	v.SetDefault(env("REDIS_SESSION_DB"), 1)
	v.SetDefault(env("REDIS_PREFIX"), brand.RedisPrefix)

	issuer := strings.TrimRight(v.GetString(env("ISSUER")), "/")
	accountURL := strings.TrimRight(v.GetString(env("ACCOUNT_URL")), "/")
	if accountURL == "" {
		accountURL = issuer
	}
	adminURL := strings.TrimRight(v.GetString(env("ADMIN_URL")), "/")

	cfg := Config{
		Mode:                  Mode(strings.ToLower(strings.TrimSpace(v.GetString(modeSetting)))),
		Addr:                  v.GetString(env("ADDR")),
		MetricsAddr:           strings.TrimSpace(v.GetString(env("METRICS_ADDR"))),
		Issuer:                issuer,
		AccountURL:            accountURL,
		PasskeyRPID:           strings.ToLower(strings.TrimSpace(v.GetString(env("PASSKEY_RP_ID")))),
		AdminURL:              adminURL,
		SecureUserCookies:     strings.HasPrefix(accountURL, "https://"),
		SecureAdminCookies:    strings.HasPrefix(adminURL, "https://"),
		AdminMFARequired:      v.GetString(env("ADMIN_MFA")) == "required",
		KeyRotation:           time.Duration(v.GetInt(env("KEY_ROTATION_DAYS"))) * 24 * time.Hour,
		AuditRetention:        time.Duration(v.GetInt(env("AUDIT_RETENTION_DAYS"))) * 24 * time.Hour,
		RateLimit:             v.GetInt(env("RATE_LIMIT")),
		RequirePushedRequests: v.GetBool(env("REQUIRE_PAR")),
		TrustedProxies:        splitList(v.GetString(env("TRUSTED_PROXIES"))),
		SecretKey:             v.GetString(env("SECRET_KEY")),
		OldSecretKeys:         splitList(v.GetString(env("OLD_SECRET_KEYS"))),
		PwnedPasswordsURL:     strings.TrimSpace(v.GetString(env("PWNED_PASSWORDS_URL"))),
		Organization: Organization{
			Name:         strings.TrimSpace(v.GetString(env("ORGANIZATION_NAME"))),
			SupportEmail: strings.TrimSpace(v.GetString(env("ORGANIZATION_SUPPORT_EMAIL"))),
			SupportPhone: strings.TrimSpace(v.GetString(env("ORGANIZATION_SUPPORT_PHONE"))),
			TermsURL:     strings.TrimSpace(v.GetString(env("ORGANIZATION_TERMS_URL"))),
			PrivacyURL:   strings.TrimSpace(v.GetString(env("ORGANIZATION_PRIVACY_URL"))),
			Timezone:     strings.TrimSpace(v.GetString(env("ORGANIZATION_TIMEZONE"))),
		},
		Mail: Mail{
			Host:     v.GetString(env("SMTP_HOST")),
			Port:     v.GetInt(env("SMTP_PORT")),
			Username: v.GetString(env("SMTP_USERNAME")),
			Password: v.GetString(env("SMTP_PASSWORD")),
			From:     v.GetString(env("SMTP_FROM")),
		},
		Phone: Phone{
			TelegramToken:         strings.TrimSpace(v.GetString(env("TELEGRAM_GATEWAY_TOKEN"))),
			TelegramURL:           strings.TrimRight(strings.TrimSpace(v.GetString(env("TELEGRAM_GATEWAY_URL"))), "/"),
			WhatsAppPhoneNumberID: strings.TrimSpace(v.GetString(env("WHATSAPP_PHONE_NUMBER_ID"))),
			WhatsAppToken:         strings.TrimSpace(v.GetString(env("WHATSAPP_ACCESS_TOKEN"))),
			WhatsAppTemplate:      strings.TrimSpace(v.GetString(env("WHATSAPP_TEMPLATE"))),
			WhatsAppLanguage:      strings.TrimSpace(v.GetString(env("WHATSAPP_TEMPLATE_LANGUAGE"))),
			WhatsAppURL:           strings.TrimRight(strings.TrimSpace(v.GetString(env("WHATSAPP_API_URL"))), "/"),
		},
		DB: DB{
			Driver:     v.GetString(env("DB_DRIVER")),
			DSN:        v.GetString(env("DB_DSN")),
			MigrateDSN: v.GetString(env("DB_MIGRATE_DSN")),
			TimeZone:   v.GetString(env("DB_TIMEZONE")),
			LogQueries: v.GetBool(env("DB_LOG_QUERIES")),
			Migrate:    v.GetBool(env("DB_MIGRATE")),
			MaxConns:   v.GetInt(env("DB_MAX_CONNS")),

			StatementTimeout:         v.GetDuration(env("DB_STATEMENT_TIMEOUT")),
			IdleInTransactionTimeout: v.GetDuration(env("DB_IDLE_IN_TRANSACTION_TIMEOUT")),
		},
		Redis: Redis{
			Host:      strings.TrimSpace(v.GetString(env("REDIS_HOST"))),
			Port:      v.GetInt(env("REDIS_PORT")),
			Username:  v.GetString(env("REDIS_USERNAME")),
			Password:  v.GetString(env("REDIS_PASSWORD")),
			TLS:       v.GetBool(env("REDIS_TLS")),
			CacheDB:   v.GetInt(env("REDIS_CACHE_DB")),
			SessionDB: v.GetInt(env("REDIS_SESSION_DB")),
			Prefix:    v.GetString(env("REDIS_PREFIX")),
		},
	}

	if v.IsSet(env("SECURE_COOKIES")) && v.GetString(env("SECURE_COOKIES")) != "" {
		secure := v.GetBool(env("SECURE_COOKIES"))
		// It may only turn Secure on: a session cookie sent over plain http
		// from an https site is one anybody on the path can read.
		if !secure && (cfg.SecureUserCookies || cfg.SecureAdminCookies) {
			return Config{}, fmt.Errorf("%s=false cannot be used while %s or %s is https: it only turns Secure on, never off",
				env("SECURE_COOKIES"), env("ACCOUNT_URL"), env("ADMIN_URL"))
		}
		cfg.SecureUserCookies = secure
		cfg.SecureAdminCookies = secure
	}

	allowInsecure := v.GetBool(env("ALLOW_INSECURE_HTTP"))

	if cfg.Mode != Production && cfg.Mode != Development {
		return Config{}, fmt.Errorf("%s must be %s or %s, got %q", modeSetting, Production, Development, cfg.Mode)
	}

	// No default for the DSN: it names the database and carries the password,
	// so a missing one should stop the server, not quietly connect somewhere.
	if cfg.DB.DSN == "" {
		return Config{}, errors.New(env("DB_DSN") + " is not set")
	}

	// No default for the secret key either: a default would be the same key
	// on every installation, which is no secret at all.
	if len(cfg.SecretKey) < minSecretKeyLength {
		return Config{}, fmt.Errorf("%s must be at least %d characters; make one with: openssl rand -base64 32", env("SECRET_KEY"), minSecretKeyLength)
	}

	// In this order, so the account URL, which is the issuer's unless set,
	// is not blamed for the issuer.
	urls := []struct{ name, value string }{
		{env("ISSUER"), cfg.Issuer},
		{env("ACCOUNT_URL"), cfg.AccountURL},
		{env("ADMIN_URL"), cfg.AdminURL},
	}
	for _, setting := range urls {
		name, value := setting.name, setting.value
		parsed, err := url.Parse(value)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return Config{}, fmt.Errorf("%s must be an http or https URL, got %q", name, value)
		}
		// Over http beyond this machine every password, code and session
		// crosses the network in the clear.
		if parsed.Scheme == "http" && !loopback(parsed.Hostname()) {
			if !allowInsecure {
				return Config{}, fmt.Errorf("%s is %q: plain http is only for localhost; use https, or set %s=true for a test setup",
					name, value, env("ALLOW_INSECURE_HTTP"))
			}
			cfg.Insecure = append(cfg.Insecure, name+" is plain http on "+parsed.Hostname())
		}
	}

	// Fixed codes let anybody in who knows the address: only where the
	// person signing in is the one at the keyboard.
	if cfg.Development() {
		for _, setting := range urls {
			parsed, _ := url.Parse(setting.value)
			if !loopback(parsed.Hostname()) {
				return Config{}, fmt.Errorf("%s=%s signs in with fixed codes, so it runs only on this machine, but %s is %q",
					modeSetting, Development, setting.name, setting.value)
			}
		}
	}

	if err := cfg.checkPasskeyRPID(); err != nil {
		return Config{}, err
	}

	// The stand-ins tests send codes to carry the channels' tokens, so plain
	// http goes no further than this machine.
	for _, setting := range []struct{ name, value string }{
		{env("TELEGRAM_GATEWAY_URL"), cfg.Phone.TelegramURL},
		{env("WHATSAPP_API_URL"), cfg.Phone.WhatsAppURL},
	} {
		if setting.value == "" {
			continue
		}
		parsed, err := url.Parse(setting.value)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return Config{}, fmt.Errorf("%s must be an http or https URL, got %q", setting.name, setting.value)
		}
		if parsed.Scheme == "http" && !loopback(parsed.Hostname()) && !allowInsecure {
			return Config{}, fmt.Errorf("%s is %q: plain http is only for localhost", setting.name, setting.value)
		}
	}

	// A key a person typed can be guessed against a database dump, which
	// then opens every sealed secret in it: refused always, test setup or
	// not.
	if SecretKeyLooksWeak(cfg.SecretKey) {
		return Config{}, fmt.Errorf("%s does not look like 32 random bytes: make one with `openssl rand -base64 32`",
			env("SECRET_KEY"))
	}
	for _, old := range cfg.OldSecretKeys {
		if old == cfg.SecretKey {
			return Config{}, fmt.Errorf("%s holds %s itself: list only the keys before it", env("OLD_SECRET_KEYS"), env("SECRET_KEY"))
		}
	}

	if cfg.Addr == "" {
		return Config{}, errors.New(env("ADDR") + " must not be empty")
	}

	// Someone who still sets it may think the admin API is kept apart by it.
	if v.GetString(env("ADMIN_ADDR")) != "" {
		cfg.Ignored = append(cfg.Ignored, env("ADMIN_ADDR")+": the admin API is served on "+env("ADDR"))
	}

	if mode := v.GetString(env("ADMIN_MFA")); mode != "required" && mode != "optional" {
		return Config{}, fmt.Errorf("%s must be required or optional, got %q", env("ADMIN_MFA"), mode)
	}

	if cfg.KeyRotation < 0 {
		return Config{}, errors.New(env("KEY_ROTATION_DAYS") + " must be zero or more")
	}

	if err := cfg.LogLevel.UnmarshalText([]byte(v.GetString(env("LOG_LEVEL")))); err != nil {
		return Config{}, fmt.Errorf("%s must be debug, info, warn or error, got %q", env("LOG_LEVEL"), v.GetString(env("LOG_LEVEL")))
	}

	if cfg.RateLimit < 0 {
		return Config{}, errors.New(env("RATE_LIMIT") + " must be zero or more")
	}

	if cfg.AuditRetention < 0 {
		return Config{}, errors.New(env("AUDIT_RETENTION_DAYS") + " must be zero or more")
	}

	if cfg.DB.MaxConns < 1 {
		return Config{}, errors.New(env("DB_MAX_CONNS") + " must be one or more")
	}
	if cfg.DB.StatementTimeout < 0 || cfg.DB.IdleInTransactionTimeout < 0 {
		return Config{}, fmt.Errorf("%s and %s must be zero (no limit) or more",
			env("DB_STATEMENT_TIMEOUT"), env("DB_IDLE_IN_TRANSACTION_TIMEOUT"))
	}

	if cfg.Redis.Enabled() {
		if cfg.Redis.Port < 1 || cfg.Redis.Port > 65535 {
			return Config{}, fmt.Errorf("%s must be a port number, got %d", env("REDIS_PORT"), cfg.Redis.Port)
		}
		if cfg.Redis.CacheDB < 0 || cfg.Redis.SessionDB < 0 {
			return Config{}, fmt.Errorf("%s and %s must be zero or more", env("REDIS_CACHE_DB"), env("REDIS_SESSION_DB"))
		}
		// One database for both would let flushing the cache sign everybody
		// out, which is what keeping them apart is for.
		if cfg.Redis.CacheDB == cfg.Redis.SessionDB {
			return Config{}, fmt.Errorf("%s and %s must be different databases, both are %d",
				env("REDIS_CACHE_DB"), env("REDIS_SESSION_DB"), cfg.Redis.CacheDB)
		}
	}

	return cfg, nil
}

func splitList(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// checkPasskeyRPID settles the passkey relying party ID: the sign-in pages'
// host unless set, and otherwise that host or a domain above it, never a
// public suffix (a browser refuses those, and every site under one would
// share the passkeys).
func (c *Config) checkPasskeyRPID() error {
	account, _ := url.Parse(c.AccountURL)
	host := strings.ToLower(account.Hostname())
	if c.PasskeyRPID == "" {
		c.PasskeyRPID = host
		return nil
	}

	id := c.PasskeyRPID
	if id != host && !strings.HasSuffix(host, "."+id) {
		return fmt.Errorf("%s is %q: it must be %s's host (%s) or a domain above it", env("PASSKEY_RP_ID"), id, env("ACCOUNT_URL"), host)
	}
	if id != host {
		if registrable, err := publicsuffix.EffectiveTLDPlusOne(id); err != nil || !strings.HasSuffix(id, registrable) {
			return fmt.Errorf("%s is %q, a public suffix: name a domain of your own", env("PASSKEY_RP_ID"), id)
		}
	}
	return nil
}
