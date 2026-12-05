// Package apptest starts the whole server — both APIs, their routes and
// permission checks, the services, the store and the migrations — on
// throwaway Postgres (and Redis, with AUTH_TEST_REDIS), for the integration
// tests in tests/integration. Without AUTH_TEST_DB_DSN a test that starts
// one is skipped.
package apptest

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"gorm.io/gorm"

	"github.com/a1i6ek/authentication/internal/cache"
	"github.com/a1i6ek/authentication/internal/cache/cachetest"
	"github.com/a1i6ek/authentication/internal/config"
	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/database/databasetest"
	"github.com/a1i6ek/authentication/internal/http"
	"github.com/a1i6ek/authentication/internal/http/services"
	"github.com/a1i6ek/authentication/internal/mail"
	"github.com/a1i6ek/authentication/internal/store"
)

// AccountURL is where the provider sends browsers to sign in. Nothing is
// served there: a test reads the redirect and calls the account endpoints
// the page would.
const AccountURL = "http://account.test"

// Options says what a server starts on. With no DB it makes a throwaway
// database, and a cache when the tests have Redis.
type Options struct {
	DB       *gorm.DB
	DBConfig config.DB
	Cache    *cache.Redis
	Mailer   mail.Sender
	// Issuer is the address tokens name; "" is the server's own.
	Issuer string
	// Configure changes the configuration before the server is built.
	Configure func(*config.Config)
	// Seed writes what a fresh installation writes before serving: only the
	// first server on a database does.
	Seed bool
}

// Server is a running server.
type Server struct {
	// Root is the server's address, for every API.
	Root  string
	DB    *gorm.DB
	Cache *cache.Redis
	// Store is the server's own, for a test that checks what it keeps.
	Store  *store.Store
	Config config.Config
	// Provider is the server's services, for a test that runs what a
	// worker would at once rather than waiting for it.
	Provider *services.Provider
}

// Start serves every API on a listener of its own, closed when the test ends.
func Start(t *testing.T, o Options) *Server {
	t.Helper()

	if o.DB == nil {
		o.DB, o.DBConfig = databasetest.Open(t)
		o.Cache = cachetest.Open(t)
	}
	if o.Configure == nil {
		o.Configure = func(*config.Config) {}
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	// The issuer has to be the address the server answers on, which is only
	// known once it has a listener: so the listener comes first, and the
	// handler is built to fit it.
	server := httptest.NewUnstartedServer(nil)
	root := "http://" + server.Listener.Addr().String()
	issuer := o.Issuer
	if issuer == "" {
		issuer = root
	}

	serverCfg := config.Config{
		DB:         o.DBConfig,
		Issuer:     issuer,
		AccountURL: AccountURL,
		AdminURL:   "http://admin.test",
		SecretKey:  "integration-test-secret-key-0123456789",
	}
	o.Configure(&serverCfg)

	// With AUTH_TEST_REDIS the whole server runs with its cache, under a
	// prefix of its own, so every test also proves that a write is seen by
	// the next read through the cache.
	st := store.New(o.DB).WithCache(o.Cache)
	if o.Seed {
		seed(t, st, serverCfg)
	}

	sealer, err := jose.NewSealer(serverCfg.SecretKey, serverCfg.OldSecretKeys...)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := services.New(context.Background(), serverCfg, st, sealer, o.Mailer, log)
	if err != nil {
		t.Fatal(err)
	}
	server.Config.Handler, err = http.New(serverCfg, st, sealer, log, provider, o.Cache)
	if err != nil {
		t.Fatal(err)
	}

	server.Start()
	t.Cleanup(server.Close)

	// The back-channel sender, as Run starts it: notices are queued by the
	// requests and sent by this worker.
	telling, stopTelling := context.WithCancel(context.Background())
	told := make(chan struct{})
	go func() {
		defer close(told)
		provider.OIDC.KeepTelling(telling)
	}()
	t.Cleanup(func() {
		stopTelling()
		<-told
	})

	return &Server{Root: root, DB: o.DB, Cache: o.Cache, Store: st, Config: serverCfg, Provider: provider}
}

// seed writes what the server writes before serving that the tests rely on:
// the administrators' sign-in settings and the server's own APIs.
func seed(t *testing.T, st *store.Store, cfg config.Config) {
	t.Helper()

	ctx := context.Background()
	if err := st.EnsureAdminSettings(ctx, cfg.AdminMFARequired); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureSystemAPIs(ctx); err != nil {
		t.Fatal(err)
	}
}
