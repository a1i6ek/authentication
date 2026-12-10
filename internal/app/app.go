// Package app is the composition root: it builds every part of the server
// from the configuration, runs it, and stops it in order. It is the one
// package that knows every other; nothing imports it but cmd.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/id/internal/admin"
	"github.com/a1i6ek/id/internal/brand"
	"github.com/a1i6ek/id/internal/cache"
	"github.com/a1i6ek/id/internal/config"
	"github.com/a1i6ek/id/internal/crypto/jose"
	"github.com/a1i6ek/id/internal/database"
	api "github.com/a1i6ek/id/internal/http"
	"github.com/a1i6ek/id/internal/http/services"
	"github.com/a1i6ek/id/internal/mail"
	"github.com/a1i6ek/id/internal/metrics"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/store"
)

// App is the server, built and ready to run.
type App struct {
	cfg config.Config
	log *slog.Logger

	db       *gorm.DB
	shared   *cache.Redis
	store    *store.Store
	provider *services.Provider
	server   *http.Server
	metrics  *http.Server
}

// New connects to the database and Redis, makes sure the rows a fresh
// installation needs exist, loads the keys, and builds the server. What
// it opened is closed again if a later step fails.
func New(ctx context.Context, cfg config.Config, log *slog.Logger) (_ *App, err error) {
	// Each plain http address would have stopped the server without
	// ID_ALLOW_INSECURE_HTTP; said on every start, so a test setup's
	// escape never quietly reaches production.
	for _, reason := range cfg.Insecure {
		log.Warn("INSECURE: serving plain http because ID_ALLOW_INSECURE_HTTP=true; passwords and sessions cross the network in the clear — never in production", "reason", reason)
	}

	if cfg.Development() {
		log.Warn("DEVELOPMENT: every emailed and phone sign-in code is zeros (000000) and none is sent — never in production", "env", cfg.Environment)
	}

	for _, setting := range cfg.Ignored {
		log.Warn("a setting no longer does anything; remove it", "setting", setting)
	}

	a := &App{cfg: cfg, log: log}
	defer func() {
		if err != nil {
			a.close()
		}
	}()

	a.db, err = database.Connect(cfg.DB, log)
	if err != nil {
		return nil, err
	}

	if err := database.Watch(a.db); err != nil {
		return nil, err
	}
	log.Info("database connected")

	// A configured Redis that does not answer stops startup; none configured
	// runs without one.
	a.shared, err = cache.Open(ctx, cfg.Redis, log)
	if err != nil {
		return nil, err
	}

	if a.shared != nil {
		if err := a.shared.BumpAuthorityGroups(ctx); err != nil {
			log.Warn("could not bump the cache's authority groups at startup", "error", err)
		}

		log.Info("redis connected", "addr", cfg.Redis.Addr(), "cache_db", cfg.Redis.CacheDB,
			"session_db", cfg.Redis.SessionDB, "prefix", cfg.Redis.Prefix)
	} else {
		log.Info("redis is not configured; reading every page from the database")
	}

	a.store = store.New(a.db).WithCache(a.shared)
	if a.shared != nil {
		if err := metrics.Watch(a.shared.Collector()); err != nil {
			return nil, err
		}
	}

	sealer, err := jose.NewSealer(cfg.SecretKey, cfg.OldSecretKeys...)
	if err != nil {
		return nil, err
	}

	if err := seed(ctx, log, cfg, a.store, sealer); err != nil {
		return nil, err
	}

	// Whoever opens the setup page first makes the first administrator, so
	// a fresh installation should be set up as soon as it is up.
	exists, err := a.store.AdminsExist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		log.Warn("no administrator exists yet: open the setup page to make the first one",
			"url", cfg.AdminURL+auth.SetupPage)
	}

	mailer := mail.New(mail.FromStore(a.store, sealer), log)

	// Load or create signing keys before serving, so a wrong ID_SECRET_KEY
	// stops startup here.
	a.provider, err = services.New(ctx, cfg, a.store, sealer, mailer, log)
	if err != nil {
		return nil, err
	}

	handler, err := api.New(cfg, a.store, sealer, log, a.provider, a.shared)
	if err != nil {
		return nil, err
	}
	a.server = newServer(cfg.Addr, handler)
	a.metrics = newMetricsServer(cfg.MetricsAddr)

	return a, nil
}

// seed makes the singleton rows a fresh installation starts from, each from
// the configuration. The organisation and the mail server follow the
// configuration until an administrator saves them in the admin panel; the rest
// are made once and left alone.
func seed(ctx context.Context, log *slog.Logger, cfg config.Config, st *store.Store, sealer *jose.Sealer) error {
	if err := st.EnsureAdminSettings(ctx, cfg.AdminMFARequired); err != nil {
		return err
	}
	if err := seedOrganization(ctx, log, st, cfg.Organization); err != nil {
		return err
	}
	if err := seedMailSettings(ctx, log, st, sealer, cfg.Mail); err != nil {
		return err
	}
	if err := seedPhoneSettings(ctx, log, st, sealer, cfg.Phone); err != nil {
		return err
	}
	if err := st.EnsureOTPSettings(ctx); err != nil {
		return err
	}
	return st.EnsureSystemAPIs(ctx)
}

// seedOrganization gives the organisation the details configured
// (ID_ORGANIZATION_*), each one set replacing the setup's, until it is saved
// in the admin panel.
func seedOrganization(ctx context.Context, log *slog.Logger, st *store.Store, cfg config.Organization) error {
	if !cfg.IsSet() {
		return nil
	}

	decides, err := st.SeedOrganization(ctx, func(organization *model.Organization) error {
		for _, field := range []struct {
			to    *string
			value string
		}{
			{&organization.Name, cfg.Name},
			{&organization.SupportEmail, cfg.SupportEmail},
			{&organization.SupportPhone, cfg.SupportPhone},
			{&organization.TermsURL, cfg.TermsURL},
			{&organization.PrivacyURL, cfg.PrivacyURL},
			{&organization.Timezone, cfg.Timezone},
		} {
			if field.value != "" {
				*field.to = field.value
			}
		}

		if err := organization.Validate(); err != nil {
			return fmt.Errorf("%sORGANIZATION_*: %w", brand.EnvPrefix, err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if !decides {
		log.Info("the organization was saved in the admin panel, so its settings there stand over " + brand.EnvPrefix + "ORGANIZATION_*")
	}
	return nil
}

// seedMailSettings gives the mail server the settings configured
// (ID_SMTP_*) until they are saved in the admin panel.
func seedMailSettings(ctx context.Context, log *slog.Logger, st *store.Store, sealer *jose.Sealer, cfg config.Mail) error {
	decides, err := st.SeedMailSettings(ctx, func(settings *model.MailSettings) error {
		configured, password := mail.Seed(cfg)

		// Its id before it is stored, so the password is sealed to it.
		configured.Base = settings.Base
		if configured.ID == uuid.Nil {
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			configured.ID = id
		}

		if password != "" {
			// Sealing is never the same twice, so the stored password is kept
			// while it is the one configured, and the row is left as it was.
			stored, err := sealer.OpenFor(configured.PasswordWhere(), settings.Password)
			if err == nil && string(stored) == password {
				configured.Password = settings.Password
			} else if configured.Password, err = sealer.SealFor(configured.PasswordWhere(), []byte(password)); err != nil {
				return err
			}
		}

		*settings = configured
		return nil
	})
	if err != nil {
		return err
	}

	if !decides && cfg.Host != "" {
		log.Info("the mail settings were saved in the admin panel, so they stand over " + brand.EnvPrefix + "SMTP_*")
	}
	return nil
}

// seedPhoneSettings makes the phone channels what configuration says while
// no administrator has saved them: each one configured with everything it
// needs is switched on, and each token is sealed to the row.
func seedPhoneSettings(ctx context.Context, log *slog.Logger, st *store.Store, sealer *jose.Sealer, cfg config.Phone) error {
	decides, err := st.SeedPhoneSettings(ctx, func(settings *model.PhoneSettings) error {
		configured := model.DefaultPhoneSettings()

		configured.Base = settings.Base
		if configured.ID == uuid.Nil {
			id, err := uuid.NewV7()
			if err != nil {
				return err
			}
			configured.ID = id
		}

		var err error
		if configured.TelegramToken, err = sealedKeeping(sealer, configured.TelegramTokenWhere(), settings.TelegramToken, cfg.TelegramToken); err != nil {
			return err
		}
		configured.TelegramEnabled = cfg.TelegramToken != ""

		configured.WhatsAppPhoneNumberID = cfg.WhatsAppPhoneNumberID
		configured.WhatsAppTemplate = cfg.WhatsAppTemplate
		if cfg.WhatsAppLanguage != "" {
			configured.WhatsAppLanguage = cfg.WhatsAppLanguage
		}
		if configured.WhatsAppToken, err = sealedKeeping(sealer, configured.WhatsAppTokenWhere(), settings.WhatsAppToken, cfg.WhatsAppToken); err != nil {
			return err
		}
		configured.WhatsAppEnabled = cfg.WhatsAppPhoneNumberID != "" && cfg.WhatsAppToken != "" && cfg.WhatsAppTemplate != ""

		if err := configured.Validate(); err != nil {
			return fmt.Errorf("%sTELEGRAM_* and %sWHATSAPP_*: %w", brand.EnvPrefix, brand.EnvPrefix, err)
		}
		if cfg.WhatsAppPhoneNumberID != "" && !configured.WhatsAppEnabled {
			log.Warn("WhatsApp is not switched on: " + brand.EnvPrefix + "WHATSAPP_PHONE_NUMBER_ID, _ACCESS_TOKEN and _TEMPLATE are all needed")
		}

		*settings = configured
		return nil
	})
	if err != nil {
		return err
	}

	if !decides && cfg.IsSet() {
		log.Info("the phone settings were saved in the admin panel, so they stand over " + brand.EnvPrefix + "TELEGRAM_* and " + brand.EnvPrefix + "WHATSAPP_*")
	}
	return nil
}

// sealedKeeping seals a configured secret to its place, keeping what is
// stored while it is the same secret: sealing is never the same twice, and
// an unchanged row is left as it was. No secret is none stored.
func sealedKeeping(sealer *jose.Sealer, where jose.Context, stored []byte, plain string) ([]byte, error) {
	if plain == "" {
		return nil, nil
	}
	if opened, err := sealer.OpenFor(where, stored); err == nil && string(opened) == plain {
		return stored, nil
	}
	return sealer.SealFor(where, []byte(plain))
}

// Run serves requests and runs the background workers until ctx ends or the
// listener fails, then stops everything in order (runInOrder).
func (a *App) Run(ctx context.Context) error {
	workers := []func(context.Context){
		a.provider.Signing.MaintainKeys,
		func(ctx context.Context) { a.store.KeepSwept(ctx, a.cfg.AuditRetention, a.log) },
		a.shared.KeepSettling,
		a.provider.OIDC.KeepTelling,
		a.provider.Federation.KeepMetadataFresh,
	}
	if a.metrics != nil {
		workers = append(workers, func(ctx context.Context) {
			if err := serve(ctx, a.log, a.metrics); err != nil {
				a.log.Error("the metrics listener stopped; the API carries on without it", "error", err)
			}
		})
	}
	return runInOrder(ctx, a.log, a.server, workers, a.close)
}

// runInOrder runs the server and workers, and stops them in order, each
// within shutdownGrace: the server, so no request starts anything new; the
// workers, the back-channel sender among them, which finishes its posts
// under way; and last closeAll, the database and Redis they all used.
func runInOrder(ctx context.Context, log *slog.Logger, server *http.Server, workers []func(context.Context), closeAll func()) error {
	working, stopWorkers := context.WithCancel(context.Background())
	var running sync.WaitGroup
	for _, work := range workers {
		running.Go(func() { work(working) })
	}

	err := serve(ctx, log, server)

	stopWorkers()
	stopped, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	if !waitFor(stopped, &running) {
		log.Warn("a background worker did not stop in time")
	}

	closeAll()

	return err
}

// close lets go of the database and Redis.
func (a *App) close() {
	if a.shared != nil {
		_ = a.shared.Close()
	}
	if a.db != nil {
		_ = database.Close(a.db)
	}
}

func waitFor(ctx context.Context, running *sync.WaitGroup) bool {
	done := make(chan struct{})
	go func() {
		running.Wait()
		close(done)
	}()

	select {
	case <-done:
		return true
	case <-ctx.Done():
		return false
	}
}
