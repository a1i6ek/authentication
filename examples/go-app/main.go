// A Go web application whose people sign in at the identity provider (a BFF:
// the tokens stay on this server), and an API protected by its access tokens.
//
// Sign-in is the authorization code flow with PKCE (S256), state, nonce and
// the client secret (golang.org/x/oauth2, go-oidc). Each sign-in is a
// one-time transaction on the server; each session a sealed record in Redis
// behind an opaque cookie, refreshed one request at a time. GET /api/orders
// takes only the provider's access token for the Orders API with
// orders:read, as a Bearer token (the provider issues bearer tokens only,
// ADR 0014; a token bound to a key is refused, never read as a bearer one).
package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type settings struct {
	Issuer, ClientID, ClientSecret, BaseURL, API, Scope, RedisURL, SessionKey, Addr string
}

// loadDotEnv reads KEY=VALUE lines from .env into the environment, leaving
// anything already set alone.
func loadDotEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if _, set := os.LookupEnv(key); found && !set {
			os.Setenv(strings.TrimSpace(key), strings.TrimSpace(value))
		}
	}
}

func fromEnv() settings {
	loadDotEnv()
	need := func(name string) string {
		value := os.Getenv(name)
		if value == "" {
			log.Fatalf("%s is not set: copy .env.example to .env and fill it in", name)
		}
		return value
	}
	return settings{
		Issuer:       strings.TrimRight(need("ISSUER"), "/"),
		ClientID:     need("CLIENT_ID"),
		ClientSecret: need("CLIENT_SECRET"),
		BaseURL:      strings.TrimRight(need("BASE_URL"), "/"),
		API:          need("API_AUDIENCE"),
		Scope:        envOr("API_SCOPE", "orders:read"),
		RedisURL:     os.Getenv("REDIS_URL"),
		SessionKey:   os.Getenv("SESSION_KEY"),
		Addr:         envOr("ADDR", ":4000"),
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// onDevelopmentMachine is whether the app is served from this machine only,
// where plain http and a process-local store are acceptable.
func onDevelopmentMachine(base *url.URL) bool {
	host := base.Hostname()
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

func main() {
	ctx := context.Background()
	cfg := fromEnv()
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Host == "" {
		log.Fatalf("BASE_URL %q is not an absolute URL", cfg.BaseURL)
	}
	development := onDevelopmentMachine(base)
	if base.Scheme != "https" && !development {
		log.Fatal("BASE_URL must be https anywhere but this machine")
	}

	// The store: Redis whenever REDIS_URL is set, and required anywhere but a
	// development machine, so sessions survive restarts and every instance
	// sees the same ones. Never a silent fallback.
	var store kv
	switch {
	case cfg.RedisURL != "":
		store, err = newRedisKV(ctx, cfg.RedisURL)
		if err != nil {
			log.Fatalf("connecting to Redis at REDIS_URL: %v", err)
		}
	case development:
		log.Print("REDIS_URL is not set: sessions are kept in this process only (development)")
		store = newMemoryKV()
	default:
		log.Fatal("REDIS_URL is required outside a development machine")
	}

	key, err := base64.StdEncoding.DecodeString(cfg.SessionKey)
	switch {
	case cfg.SessionKey == "" && cfg.RedisURL == "":
		// One process: a key of its own is enough.
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			log.Fatal(err)
		}
	case err != nil:
		log.Fatal("SESSION_KEY is not base64")
	}
	seal, err := newSealer(key)
	if err != nil {
		log.Fatal(err)
	}

	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		log.Fatalf("finding the provider at %s: %v", cfg.Issuer, err)
	}
	var discovery struct {
		EndSession string `json:"end_session_endpoint"`
		Revocation string `json:"revocation_endpoint"`
	}
	_ = provider.Claims(&discovery)

	oauth := &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  cfg.BaseURL + "/callback",
		// offline_access asks for a refresh token, so a session outlives
		// its first access token.
		Scopes: []string{oidc.ScopeOpenID, "profile", "email", oidc.ScopeOfflineAccess, cfg.Scope},
	}
	oauth.Endpoint.AuthStyle = oauth2.AuthStyleInHeader
	idTokens := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	// An access token names the API as its audience, not this client.
	api := &resourceServer{
		verifier: provider.Verifier(&oidc.Config{ClientID: cfg.API, SupportedSigningAlgs: []string{oidc.RS256}}),
		scope:    cfg.Scope,
	}
	sessions := &sessions{kv: store, sealer: seal, secure: base.Scheme == "https", oauth: oauth}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		tx := transaction{
			State: random(), Nonce: random(), Verifier: oauth2.GenerateVerifier(),
			RedirectURI: oauth.RedirectURL, ClientID: cfg.ClientID, Created: time.Now(),
		}
		id, err := sessions.begin(r.Context(), tx)
		if err != nil {
			serverError(w, "starting the sign-in", err)
			return
		}
		sessions.setCookie(w, "tx", id, int(transactionLifetime.Seconds()))
		http.Redirect(w, r, oauth.AuthCodeURL(tx.State,
			oauth2.S256ChallengeOption(tx.Verifier),
			oidc.Nonce(tx.Nonce),
			oauth2.SetAuthURLParam("resource", cfg.API),
		), http.StatusFound)
	})

	mux.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		// Everything about the sign-in is checked before the code is spent.
		tx, err := sessions.consume(r.Context(), sessions.cookie(r, "tx"))
		sessions.setCookie(w, "tx", "", -1)
		if errors.Is(err, errMissing) {
			http.Error(w, "This sign-in was not started here, or has expired. Sign in again.", http.StatusBadRequest)
			return
		}
		if err != nil {
			serverError(w, "reading the sign-in", err)
			return
		}
		query := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(query.Get("state")), []byte(tx.State)) != 1 {
			http.Error(w, "The sign-in's state does not match. Sign in again.", http.StatusBadRequest)
			return
		}
		if problem := query.Get("error"); problem != "" {
			http.Error(w, "Sign-in refused: "+problem+": "+query.Get("error_description"), http.StatusForbidden)
			return
		}

		token, err := oauth.Exchange(r.Context(), query.Get("code"),
			oauth2.VerifierOption(tx.Verifier), oauth2.SetAuthURLParam("redirect_uri", tx.RedirectURI))
		if err != nil {
			log.Printf("exchanging the code: %v", err)
			http.Error(w, "The sign-in could not be completed. Sign in again.", http.StatusBadGateway)
			return
		}
		raw, _ := token.Extra("id_token").(string)
		// Signature, issuer, audience = this client, expiry.
		idToken, err := idTokens.Verify(r.Context(), raw)
		var claims struct {
			Subject         string `json:"sub"`
			Email           string `json:"email"`
			AuthorizedParty string `json:"azp"`
		}
		if err != nil || idToken.Claims(&claims) != nil || claims.Subject == "" ||
			subtle.ConstantTimeCompare([]byte(idToken.Nonce), []byte(tx.Nonce)) != 1 ||
			(claims.AuthorizedParty != "" && claims.AuthorizedParty != cfg.ClientID) {
			http.Error(w, "The ID token is not valid. Sign in again.", http.StatusUnauthorized)
			return
		}

		// A new session id for the signed-in person; whatever came before ends.
		_ = sessions.end(r.Context(), sessions.cookie(r, "session"))
		id, err := sessions.create(r.Context(), session{
			Subject: claims.Subject, Email: claims.Email,
			AccessToken: token.AccessToken, RefreshToken: token.RefreshToken,
			IDToken: raw, Expiry: token.Expiry,
		})
		if err != nil {
			serverError(w, "saving the session", err)
			return
		}
		sessions.setCookie(w, "session", id, 0)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	// POST only, with the session's CSRF token: a link or an image on
	// another site cannot sign anybody out.
	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		id := sessions.cookie(r, "session")
		one, ok, err := sessions.load(r.Context(), id)
		if err != nil {
			serverError(w, "reading the session", err)
			return
		}
		if !ok {
			sessions.setCookie(w, "session", "", -1)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		origin := r.Header.Get("Origin")
		if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(one.CSRF)) != 1 ||
			(origin != "" && origin != base.Scheme+"://"+base.Host) {
			http.Error(w, "This sign-out did not come from this app.", http.StatusForbidden)
			return
		}

		// Ending the session here does not end the refresh token at the
		// provider: revoke it, so a copy of it is worth nothing.
		if one.RefreshToken != "" && discovery.Revocation != "" {
			if err := revoke(r.Context(), discovery.Revocation, cfg, one.RefreshToken); err != nil {
				log.Printf("revoking the refresh token: %v", err)
			}
		}
		_ = sessions.end(r.Context(), id)
		sessions.setCookie(w, "session", "", -1)
		if discovery.EndSession == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		// Then the provider's own session, which brings the person back here.
		http.Redirect(w, r, discovery.EndSession+"?"+url.Values{
			"id_token_hint":            {one.IDToken},
			"post_logout_redirect_uri": {cfg.BaseURL + "/"},
		}.Encode(), http.StatusSeeOther)
	})

	mux.HandleFunc("GET /api/orders", api.require(func(w http.ResponseWriter, r *http.Request, claims accessClaims) {
		writeJSON(w, http.StatusOK, map[string]any{
			"served_by": "go-app",
			"for_user":  claims.Subject,
			"by_client": claims.ClientID,
			"orders":    []map[string]any{{"id": 1, "item": "Coffee beans"}, {"id": 2, "item": "Grinder"}},
		})
	}))

	page := template.Must(template.New("home").Parse(homePage))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		// A page about one person: never kept by a shared cache.
		w.Header().Set("Cache-Control", "private, no-store")
		data := map[string]any{"SignedIn": false}
		id := sessions.cookie(r, "session")
		one, err := sessions.fresh(r.Context(), id)
		switch {
		case errors.Is(err, errMissing):
			sessions.setCookie(w, "session", "", -1)
		case err != nil:
			log.Printf("loading the session: %v", err)
			sessions.setCookie(w, "session", "", -1)
		default:
			status, body := callAPI(r.Context(), cfg.BaseURL+"/api/orders", one.AccessToken)
			data = map[string]any{"SignedIn": true, "Email": one.Email, "CSRF": one.CSRF, "Status": status, "Body": body}
		}
		_ = page.Execute(w, data)
	})

	log.Printf("go-app on %s, signing in at %s", cfg.BaseURL, cfg.Issuer)
	server := &http.Server{
		Addr:              cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	// Graceful shutdown: let the requests under way finish, bounded.
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stopped
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()
	log.Fatal(server.ListenAndServe())
}

// revoke ends a refresh token at the provider (RFC 7009), as this client.
func revoke(ctx context.Context, endpoint string, cfg settings, token string) error {
	form := url.Values{"token": {token}, "token_type_hint": {"refresh_token"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(cfg.ClientID), url.QueryEscape(cfg.ClientSecret))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("the provider answered " + res.Status)
	}
	return nil
}

// callAPI calls an API with the person's access token, as any service of
// theirs would.
func callAPI(ctx context.Context, target, token string) (int, string) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err.Error()
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res.StatusCode, string(body)
}

// serverError logs what went wrong and tells the person only that it did.
func serverError(w http.ResponseWriter, doing string, err error) {
	log.Printf("%s: %v", doing, err)
	http.Error(w, "Something went wrong. Try again.", http.StatusInternalServerError)
}

const homePage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Go app</title>
<style>body{font-family:system-ui,sans-serif;max-width:40rem;margin:3rem auto;padding:0 1rem}pre{background:#f4f4f5;padding:1rem;overflow:auto}</style>
</head><body>
<h1>Go app</h1>
{{if .SignedIn}}
<p>Signed in as <strong>{{.Email}}</strong>.</p>
<form method="post" action="/logout"><input type="hidden" name="csrf" value="{{.CSRF}}"><button>Sign out</button></form>
<h2>GET /api/orders with your access token</h2>
<p>Status {{.Status}}</p>
<pre>{{.Body}}</pre>
{{else}}
<p><a href="/login">Sign in</a></p>
{{end}}
</body></html>`
