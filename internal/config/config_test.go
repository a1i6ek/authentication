package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/a1i6ek/id/internal/brand"
)

// clearEnv unsets every ID_ variable for the duration of the test, so a
// developer's own environment cannot change the result. Viper treats an empty
// variable as unset.
func clearEnv(t *testing.T) {
	t.Helper()

	for _, entry := range os.Environ() {
		if name, _, found := strings.Cut(entry, "="); found && strings.HasPrefix(name, "ID_") {
			t.Setenv(name, "")
		}
	}
	t.Setenv(modeSetting, "")
}

// writeEnv puts a .env.local in a temporary directory and makes it the working
// directory, because Load reads ./.env.local first.
func writeEnv(t *testing.T, contents string) {
	t.Helper()

	clearEnv(t)

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".env.local"), []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
}

func TestLoadReadsEnvFile(t *testing.T) {
	writeEnv(t, `
ID_ADDR=:9000
ID_DB_DSN=postgres://user:pw@localhost:5432/mydb
ID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=
ID_ISSUER=https://auth.example.com/
ID_DB_LOG_QUERIES=true
ID_DB_MIGRATE=false
ID_SECURE_COOKIES=true
ID_TRUSTED_PROXIES=10.0.0.1, 192.168.0.0/16
`)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	if !cfg.SecureUserCookies || !cfg.SecureAdminCookies {
		t.Error("ID_SECURE_COOKIES=true did not turn both cookies secure")
	}
	if len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[1] != "192.168.0.0/16" {
		t.Errorf("TrustedProxies = %v, want both, trimmed", cfg.TrustedProxies)
	}

	if cfg.Issuer != "https://auth.example.com" {
		t.Errorf("Issuer = %q, want it without the trailing slash", cfg.Issuer)
	}

	if cfg.Addr != ":9000" {
		t.Errorf("Addr = %q, want :9000", cfg.Addr)
	}
	if cfg.DB.DSN != "postgres://user:pw@localhost:5432/mydb" {
		t.Errorf("DSN = %q", cfg.DB.DSN)
	}
	if !cfg.DB.LogQueries {
		t.Error("LogQueries = false, want true")
	}
	if cfg.DB.Migrate {
		t.Error("Migrate = true, want false")
	}
}

func TestLoadUsesDefaults(t *testing.T) {
	writeEnv(t, "ID_DB_DSN=postgres://u:p@localhost:5432/db\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	// The listener serves the admin API, so nothing beyond this machine
	// reaches it by default.
	if cfg.Addr != "127.0.0.1:8080" {
		t.Errorf("Addr = %q, want the default 127.0.0.1:8080", cfg.Addr)
	}
	if cfg.DB.Driver != "postgres" {
		t.Errorf("Driver = %q, want the default postgres", cfg.DB.Driver)
	}
	if cfg.DB.TimeZone != "UTC" {
		t.Errorf("TimeZone = %q, want the default UTC", cfg.DB.TimeZone)
	}
	if cfg.DB.StatementTimeout != 15*time.Second || cfg.DB.IdleInTransactionTimeout != time.Minute {
		t.Errorf("limits = %v and %v, want the defaults 15s and 1m", cfg.DB.StatementTimeout, cfg.DB.IdleInTransactionTimeout)
	}
	if !cfg.DB.Migrate {
		t.Error("Migrate = false, want the default true")
	}
	if cfg.Issuer != "http://localhost:8080" || cfg.AccountURL != cfg.Issuer || cfg.AdminURL != "http://localhost:8081" {
		t.Errorf("Issuer, AccountURL, AdminURL = %q, %q, %q, want the local defaults", cfg.Issuer, cfg.AccountURL, cfg.AdminURL)
	}
	if cfg.RateLimit != 20 {
		t.Errorf("RateLimit = %d, want 20", cfg.RateLimit)
	}
	if cfg.SecureUserCookies || cfg.SecureAdminCookies {
		t.Error("cookies are secure on the http defaults, which a browser would not send back")
	}
	// A fresh installation leaves the second factor to each administrator;
	// ID_ADMIN_MFA=required makes every one set it up.
	if cfg.AdminMFARequired {
		t.Error("AdminMFARequired = true, want two-factor sign-in optional by default")
	}
	if cfg.Mail.Host != "" {
		t.Errorf("Mail.Host = %q, want none: email is logged by default", cfg.Mail.Host)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want the default info", cfg.LogLevel)
	}
	if cfg.AuditRetention != 365*24*time.Hour || cfg.DB.MaxConns != 25 {
		t.Errorf("AuditRetention, MaxConns = %v, %d, want a year and 25", cfg.AuditRetention, cfg.DB.MaxConns)
	}
}

// The company and its mail server come from ID_ORGANIZATION_* and
// ID_SMTP_*, trimmed; unset, nothing is said of the company and mail is from
// no-reply@localhost under the organisation's own name.
func TestLoadReadsTheCompanyAndItsMail(t *testing.T) {
	const base = "ID_DB_DSN=postgres://u:p@localhost:5432/db\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n"

	tests := []struct {
		name         string
		env          string
		organization Organization
		mail         Mail
	}{
		{
			name: "nothing set",
			env:  base,
			mail: Mail{Port: 587, From: "no-reply@localhost"},
		},
		{
			name: "everything set",
			env: base + `ID_ORGANIZATION_NAME= Acme Inc
ID_ORGANIZATION_SUPPORT_EMAIL=help@acme.example
ID_ORGANIZATION_SUPPORT_PHONE=+996 555 123456
ID_ORGANIZATION_TERMS_URL=https://acme.example/terms
ID_ORGANIZATION_PRIVACY_URL=https://acme.example/privacy
ID_ORGANIZATION_TIMEZONE=Asia/Bishkek
ID_SMTP_HOST=smtp.acme.example
ID_SMTP_PORT=465
ID_SMTP_USERNAME=mailer
ID_SMTP_PASSWORD=hunter22
ID_SMTP_FROM=Acme <no-reply@acme.example>
`,
			organization: Organization{
				Name: "Acme Inc", SupportEmail: "help@acme.example", SupportPhone: "+996 555 123456",
				TermsURL: "https://acme.example/terms", PrivacyURL: "https://acme.example/privacy", Timezone: "Asia/Bishkek",
			},
			mail: Mail{Host: "smtp.acme.example", Port: 465, Username: "mailer", Password: "hunter22", From: "Acme <no-reply@acme.example>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writeEnv(t, tt.env)

			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}

			if cfg.Organization != tt.organization {
				t.Errorf("Organization = %+v, want %+v", cfg.Organization, tt.organization)
			}
			if cfg.Organization.IsSet() != (tt.organization != Organization{}) {
				t.Errorf("Organization.IsSet() = %v", cfg.Organization.IsSet())
			}
			if cfg.Mail != tt.mail {
				t.Errorf("Mail = %+v, want %+v", cfg.Mail, tt.mail)
			}
		})
	}
}

// The phone channels come from ID_TELEGRAM_* and ID_WHATSAPP_*, trimmed;
// a stand-in's address is refused where it would carry a token in the clear.
func TestLoadReadsThePhoneChannels(t *testing.T) {
	const base = "ID_DB_DSN=postgres://u:p@localhost:5432/db\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n"

	tests := []struct {
		name  string
		env   string
		phone Phone
		err   string
	}{
		{name: "nothing set", env: base, phone: Phone{WhatsAppLanguage: "en"}},
		{
			name: "both channels",
			env: base + `ID_TELEGRAM_GATEWAY_TOKEN= AAEAAAAA-gateway
ID_WHATSAPP_PHONE_NUMBER_ID=106540352242922
ID_WHATSAPP_ACCESS_TOKEN=EAAG-cloud
ID_WHATSAPP_TEMPLATE=sign_in_code
ID_WHATSAPP_TEMPLATE_LANGUAGE=ru
`,
			phone: Phone{
				TelegramToken: "AAEAAAAA-gateway", WhatsAppPhoneNumberID: "106540352242922", WhatsAppToken: "EAAG-cloud",
				WhatsAppTemplate: "sign_in_code", WhatsAppLanguage: "ru",
			},
		},
		{
			name:  "stand-ins on this machine",
			env:   base + "ID_TELEGRAM_GATEWAY_URL=http://127.0.0.1:9911/\nID_WHATSAPP_API_URL=http://localhost:9912\n",
			phone: Phone{WhatsAppLanguage: "en", TelegramURL: "http://127.0.0.1:9911", WhatsAppURL: "http://localhost:9912"},
		},
		{
			name: "a stand-in elsewhere over plain http",
			env:  base + "ID_TELEGRAM_GATEWAY_URL=http://gateway.example.com\n",
			err:  "ID_TELEGRAM_GATEWAY_URL",
		},
		{
			name: "a stand-in that is no URL",
			env:  base + "ID_WHATSAPP_API_URL=graph.facebook.com\n",
			err:  "ID_WHATSAPP_API_URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writeEnv(t, tt.env)

			cfg, err := Load()
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("Load() = %v, want it refused naming %s", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Phone != tt.phone {
				t.Errorf("Phone = %+v, want %+v", cfg.Phone, tt.phone)
			}
			if cfg.Phone.IsSet() != (tt.phone.TelegramToken != "") {
				t.Errorf("Phone.IsSet() = %v", cfg.Phone.IsSet())
			}
		})
	}
}

// What would leave the server unable to reach its database, or sweeping the
// activity log backwards, stops it at startup.
func TestLoadRefusesLimitsThatCannotWork(t *testing.T) {
	const base = "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n"

	tests := []struct {
		name    string
		env     string
		wantErr bool
	}{
		{name: "an activity log kept forever", env: base + "ID_AUDIT_RETENTION_DAYS=0\n"},
		{name: "a retention that is negative", env: base + "ID_AUDIT_RETENTION_DAYS=-1\n", wantErr: true},
		{name: "one connection", env: base + "ID_DB_MAX_CONNS=1\n"},
		{name: "no connections at all", env: base + "ID_DB_MAX_CONNS=0\n", wantErr: true},
		{name: "a log level in any case", env: base + "ID_LOG_LEVEL=Debug\n"},
		{name: "a log level slog does not have", env: base + "ID_LOG_LEVEL=verbose\n", wantErr: true},
		// The keys before the current one still open what they sealed, weak or
		// not: a weak old key is exactly what an installation moves away from.
		{name: "older secret keys", env: base + "ID_OLD_SECRET_KEYS=old-key-one, a-weak-one\n"},
		{name: "the current key among the older ones", env: base + "ID_OLD_SECRET_KEYS=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n", wantErr: true},
		// Passkeys are bound to the sign-in pages' host or a domain above it.
		{name: "passkeys on the sign-in host", env: base + "ID_ISSUER=https://id.example.com\nID_PASSKEY_RP_ID=id.example.com\n"},
		{name: "passkeys on the domain above it", env: base + "ID_ISSUER=https://id.example.com\nID_PASSKEY_RP_ID=Example.com\n"},
		{name: "passkeys on an unrelated domain", env: base + "ID_ISSUER=https://id.example.com\nID_PASSKEY_RP_ID=example.org\n", wantErr: true},
		{name: "passkeys on a sibling host", env: base + "ID_ISSUER=https://id.example.com\nID_PASSKEY_RP_ID=app.example.com\n", wantErr: true},
		{name: "passkeys on a public suffix", env: base + "ID_ISSUER=https://id.example.co.uk\nID_PASSKEY_RP_ID=co.uk\n", wantErr: true},
		{name: "passkeys on a top-level domain", env: base + "ID_ISSUER=https://id.example.com\nID_PASSKEY_RP_ID=com\n", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writeEnv(t, tt.env)

			if _, err := Load(); (err != nil) != tt.wantErr {
				t.Errorf("Load() error = %v, want an error: %v", err, tt.wantErr)
			}
		})
	}
}

// The environment has to win over .env, or a container could not change a
// single setting without rewriting the file.
func TestEnvironmentOverridesEnvFile(t *testing.T) {
	writeEnv(t, "ID_ADDR=:8080\nID_DB_DSN=postgres://u:p@localhost:5432/from_file\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n")
	t.Setenv("ID_ADDR", ":7777")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.Addr != ":7777" {
		t.Errorf("Addr = %q, want :7777 from the environment", cfg.Addr)
	}
}

// The secret key encrypts the signing keys, so a missing or short one has to
// stop the server rather than fall back to something guessable.
func TestLoadFailsWithoutSecretKey(t *testing.T) {
	writeEnv(t, "ID_DB_DSN=postgres://u:p@localhost:5432/db\n")
	if _, err := Load(); err == nil {
		t.Fatal("want an error when ID_SECRET_KEY is missing, got none")
	}

	writeEnv(t, "ID_DB_DSN=postgres://u:p@localhost:5432/db\nID_SECRET_KEY=short\n")
	if _, err := Load(); err == nil {
		t.Fatal("want an error when ID_SECRET_KEY is too short, got none")
	}
}

// Deployed on https, the session cookies are Secure without being told, and
// the account app defaults to the issuer's origin.
func TestLoadDerivesFromPublicURLs(t *testing.T) {
	writeEnv(t, `
ID_DB_DSN=postgres://u:p@localhost:5432/db
ID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=
ID_ISSUER=https://id.mywebsite.com
ID_ADMIN_URL=https://admin-id.mywebsite.com
`)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.AccountURL != "https://id.mywebsite.com" {
		t.Errorf("AccountURL = %q, want the issuer", cfg.AccountURL)
	}
	if !cfg.SecureUserCookies || !cfg.SecureAdminCookies {
		t.Error("cookies are not secure on https")
	}
	if Origin("https://id.mywebsite.com/login?x=1") != "https://id.mywebsite.com" {
		t.Error("Origin did not keep only the scheme and host")
	}
}

// Served over plain http, a Secure cookie would never be sent back, so the
// sessions are not marked Secure.
func TestLoadKeepsCookiesPlainOnHTTP(t *testing.T) {
	writeEnv(t, `
ID_DB_DSN=postgres://u:p@localhost:5432/db
ID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=
ID_ISSUER=http://localhost:5173
ID_ADMIN_URL=http://localhost:5174
`)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.SecureUserCookies || cfg.SecureAdminCookies {
		t.Error("cookies are secure on plain http")
	}
}

// An installation that still sets the admin API's old address starts, and is
// told that the address does nothing.
func TestLoadSaysTheAdminAddressIsIgnored(t *testing.T) {
	for _, tt := range []struct {
		name, env string
		want      int
	}{
		{"set", "ID_ADMIN_ADDR=:8081\n", 1},
		{"empty", "ID_ADMIN_ADDR=\n", 0},
		{"not set", "", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			writeEnv(t, "ID_DB_DSN=postgres://u:p@localhost:5432/db\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n"+tt.env)

			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Ignored) != tt.want {
				t.Errorf("Ignored = %q, want %d warnings", cfg.Ignored, tt.want)
			}
		})
	}
}

func TestLoadFailsWithoutDSN(t *testing.T) {
	writeEnv(t, "ID_ADDR=:8080\n")

	if _, err := Load(); err == nil {
		t.Fatal("want an error when ID_DB_DSN is missing, got none")
	}
}

// A missing .env is normal in a container, where only real environment
// variables are set.
func TestLoadWithoutEnvFile(t *testing.T) {
	clearEnv(t)
	t.Chdir(t.TempDir())
	t.Setenv("ID_DB_DSN", "postgres://u:p@localhost:5432/db")
	t.Setenv("ID_SECRET_KEY", "xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != "127.0.0.1:8080" {
		t.Errorf("Addr = %q, want the default 127.0.0.1:8080", cfg.Addr)
	}
}

// Redis is optional: without a host every read goes to the database, which
// is how the integration tests and a bare checkout run.
func TestLoadRedis(t *testing.T) {
	const base = "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n"

	tests := []struct {
		name    string
		env     string
		want    Redis
		wantErr bool
	}{
		{
			name: "no host is no Redis",
			env:  base,
			want: Redis{Port: 6379, SessionDB: 1, Prefix: brand.RedisPrefix},
		},
		{
			name: "everything named",
			env: base + "ID_REDIS_HOST=localhost\nID_REDIS_PORT=6380\nID_REDIS_USERNAME=app\n" +
				"ID_REDIS_PASSWORD=pw\nID_REDIS_TLS=true\nID_REDIS_CACHE_DB=3\nID_REDIS_SESSION_DB=4\nID_REDIS_PREFIX=staging:\n",
			want: Redis{Host: "localhost", Port: 6380, Username: "app", Password: "pw", TLS: true, CacheDB: 3, SessionDB: 4, Prefix: "staging:"},
		},
		{
			name:    "a port that is not one",
			env:     base + "ID_REDIS_HOST=localhost\nID_REDIS_PORT=70000\n",
			wantErr: true,
		},
		{
			name:    "a database before the first",
			env:     base + "ID_REDIS_HOST=localhost\nID_REDIS_CACHE_DB=-1\n",
			wantErr: true,
		},
		{
			name:    "one database for the cache and the sessions",
			env:     base + "ID_REDIS_HOST=localhost\nID_REDIS_CACHE_DB=2\nID_REDIS_SESSION_DB=2\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writeEnv(t, tt.env)

			cfg, err := Load()
			switch {
			case tt.wantErr && err == nil:
				t.Fatalf("Load() = nothing, want an error")
			case tt.wantErr:
				return
			case err != nil:
				t.Fatal(err)
			}

			if cfg.Redis != tt.want {
				t.Errorf("Redis = %+v, want %+v", cfg.Redis, tt.want)
			}
			if cfg.Redis.Enabled() != (tt.want.Host != "") {
				t.Errorf("Enabled() = %v", cfg.Redis.Enabled())
			}
		})
	}
}

// What would put a production server on plain http, send its session
// cookies without Secure, or seal its secrets under a guessable key stops it
// at startup. ID_ALLOW_INSECURE_HTTP lets a test setup's plain http through,
// said out loud, and nothing else.
func TestLoadRefusesInsecureProductionSettings(t *testing.T) {
	const base = "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=\n"
	const escape = "ID_ALLOW_INSECURE_HTTP=true\n"
	const httpsSite = "ID_ISSUER=https://id.example.com\nID_ADMIN_URL=https://admin.example.com\n"

	tests := []struct {
		name         string
		env          string
		wantErr      string
		wantInsecure int
	}{
		{name: "https everywhere", env: base + httpsSite},
		{name: "an http issuer on a public host", env: base + "ID_ISSUER=http://id.example.com\n", wantErr: "ID_ISSUER"},
		{name: "an http account URL on a public host", env: base + httpsSite + "ID_ACCOUNT_URL=http://account.example.com\n", wantErr: "ID_ACCOUNT_URL"},
		{name: "an http admin URL on a private address", env: base + "ID_ADMIN_URL=http://10.0.0.5:8081\n", wantErr: "ID_ADMIN_URL"},
		{name: "localhost", env: base + "ID_ISSUER=http://localhost:5173\nID_ADMIN_URL=http://localhost:5174\n"},
		{name: "a name under .localhost", env: base + "ID_ISSUER=http://id.example.localhost\nID_ADMIN_URL=http://admin.example.localhost\n"},
		{name: "localhost in capitals", env: base + "ID_ISSUER=http://LOCALHOST:5173\n"},
		{name: "127.0.0.1", env: base + "ID_ISSUER=http://127.0.0.1:5173\n"},
		{name: "anywhere in 127.0.0.0/8", env: base + "ID_ISSUER=http://127.8.9.10\n"},
		{name: "::1", env: base + "ID_ISSUER=http://[::1]:5173\nID_ADMIN_URL=http://[::1]:5174\n"},
		{name: "a name that only starts like localhost", env: base + "ID_ISSUER=http://localhost.example.com\n", wantErr: "ID_ISSUER"},
		{
			name:         "the escape, for a test setup on a public host",
			env:          base + escape + "ID_ISSUER=http://id.test\nID_ADMIN_URL=http://admin.test\n",
			wantInsecure: 3,
		},
		{name: "secure cookies turned on over http", env: base + "ID_SECURE_COOKIES=true\n"},
		{name: "secure cookies turned off over https", env: base + httpsSite + "ID_SECURE_COOKIES=false\n", wantErr: "ID_SECURE_COOKIES"},
		{
			name:    "secure cookies turned off with only the admin URL https",
			env:     base + "ID_ADMIN_URL=https://admin.example.com\nID_SECURE_COOKIES=false\n",
			wantErr: "ID_SECURE_COOKIES",
		},
		{
			name:    "secure cookies turned off over https even with the escape",
			env:     base + escape + httpsSite + "ID_SECURE_COOKIES=false\n",
			wantErr: "ID_SECURE_COOKIES",
		},
		{
			name:    "a weak key",
			env:     "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=0123456789abcdef0123456789abcdef\n",
			wantErr: "ID_SECRET_KEY",
		},
		{
			name:    "a weak key with the escape, which is for http alone",
			env:     "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=0123456789abcdef0123456789abcdef\n" + escape,
			wantErr: "ID_SECRET_KEY",
		},
		{
			name: "a 64-digit hex key missing one digit",
			env:  "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=" + strings.Repeat("0123456789abcde", 5)[:64] + "\n",
		},
		{
			name:    "a 32-digit hex key",
			env:     "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=0123456789abcdef0123456789abcdef\n",
			wantErr: "ID_SECRET_KEY",
		},
		{
			name:    "a long key with too few distinct characters",
			env:     "ID_DB_DSN=postgres://localhost/x\nID_SECRET_KEY=xyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxyxy\n",
			wantErr: "ID_SECRET_KEY",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			writeEnv(t, tt.env)

			cfg, err := Load()
			switch {
			case tt.wantErr != "":
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Load() error = %v, want one naming %s", err, tt.wantErr)
				}
				return
			case err != nil:
				t.Fatalf("Load() error = %v, want none", err)
			}
			if len(cfg.Insecure) != tt.wantInsecure {
				t.Errorf("Insecure = %q, want %d warnings", cfg.Insecure, tt.wantInsecure)
			}
		})
	}
}

// A key is judged by what it is written in: hex digits carry 4 bits each, so
// a hex key needs 64 of them whatever digits it happens to use; any other
// needs 43 characters and 16 distinct ones.
func TestSecretKeyLooksWeak(t *testing.T) {
	tests := []struct {
		name string
		key  string
		weak bool
	}{
		{"64 hex digits missing one of the 16, as random ones often are", strings.Repeat("0123456789abcde", 5)[:64], false},
		{"64 hex digits in capitals", strings.ToUpper(strings.Repeat("0123456789abcdef", 4)), false},
		{"32 hex digits, 16 random bytes", "0123456789abcdef0123456789abcdef", true},
		{"63 hex digits", strings.Repeat("0123456789abcdef", 4)[:63], true},
		{"64 of one hex digit", strings.Repeat("a", 64), true},
		{"44 base64 characters, 32 random bytes", "xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=", false},
		{"43 characters of few distinct ones", strings.Repeat("xyz", 15)[:43], true},
		{"42 base64 characters", "xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5Q", true},
		{"a phrase typed by hand", "correct horse battery staple correct horse!", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SecretKeyLooksWeak(tt.key); got != tt.weak {
				t.Errorf("SecretKeyLooksWeak(%q) = %v, want %v", tt.key, got, tt.weak)
			}
		})
	}
}

func TestLoadRunsInProductionUnlessToldOtherwise(t *testing.T) {
	writeEnv(t, `
ID_DB_DSN=postgres://localhost/id
ID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=
`)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode != Production || cfg.Development() {
		t.Errorf("Mode = %q, want prod", cfg.Mode)
	}
}

// Development signs in with fixed codes, so it is allowed only where every
// address is this machine's: a server can never be started in it.
func TestLoadAllowsDevelopmentOnlyOnThisMachine(t *testing.T) {
	const base = `
ID_DB_DSN=postgres://localhost/id
ID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=
MODE=dev
`
	tests := []struct {
		name    string
		urls    string
		refused string
	}{
		{"localhost", "ID_ISSUER=http://localhost:5173\nID_ADMIN_URL=http://localhost:5174", ""},
		{"loopback addresses", "ID_ISSUER=http://127.0.0.1:3000\nID_ADMIN_URL=http://[::1]:3001", ""},
		{"a .localhost name", "ID_ISSUER=https://id.localhost\nID_ADMIN_URL=https://admin.localhost", ""},
		{"a public issuer", "ID_ISSUER=https://id.example.com\nID_ADMIN_URL=http://localhost:5174", "ID_ISSUER"},
		{"a public account page", "ID_ISSUER=http://localhost:5173\nID_ACCOUNT_URL=https://id.example.com\nID_ADMIN_URL=http://localhost:5174", "ID_ACCOUNT_URL"},
		{"a public admin panel", "ID_ISSUER=http://localhost:5173\nID_ADMIN_URL=https://admin.example.com", "ID_ADMIN_URL"},
		{"plain http let through elsewhere", "ID_ISSUER=http://10.0.0.5:3000\nID_ADMIN_URL=http://localhost:5174\nID_ALLOW_INSECURE_HTTP=true", "ID_ISSUER"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writeEnv(t, base+test.urls+"\n")

			cfg, err := Load()
			if test.refused == "" {
				if err != nil {
					t.Fatal(err)
				}
				if !cfg.Development() {
					t.Error("Development() = false, want true")
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.refused) {
				t.Errorf("Load() error = %v, want one naming %s", err, test.refused)
			}
		})
	}
}

// MODE is dev or prod, in any case; anything else, the old ID_ENV's words
// included, stops the server rather than guessing.
func TestLoadReadsTheMode(t *testing.T) {
	const base = `
ID_DB_DSN=postgres://localhost/id
ID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=
`
	tests := []struct {
		line    string
		want    Mode
		refused bool
	}{
		{"MODE=dev", Development, false},
		{"MODE=prod", Production, false},
		{"MODE= PROD ", Production, false},
		{"", Production, false},
		{"MODE=development", "", true},
		{"MODE=production", "", true},
		{"MODE=staging", "", true},
	}
	for _, test := range tests {
		t.Run(test.line, func(t *testing.T) {
			writeEnv(t, base+test.line+"\n")

			cfg, err := Load()
			if test.refused {
				if err == nil || !strings.Contains(err.Error(), "MODE") {
					t.Errorf("Load() error = %v, want one naming MODE", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Mode != test.want {
				t.Errorf("Mode = %q, want %q", cfg.Mode, test.want)
			}
		})
	}
}

// The environment wins over .env, as for every setting: MODE=prod given to a
// process overrides a file's dev.
func TestTheEnvironmentDecidesTheMode(t *testing.T) {
	writeEnv(t, `
ID_DB_DSN=postgres://localhost/id
ID_SECRET_KEY=xFvEeWE5CSVXvWtMDuNo2yKZnyFGHndPbCkRtUnL5QQ=
MODE=dev
`)
	t.Setenv(modeSetting, "prod")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Development() {
		t.Error("Development() = true, want the environment's prod")
	}
}
