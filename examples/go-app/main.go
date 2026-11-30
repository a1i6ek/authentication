// A Go web application whose people sign in at the identity provider, and an
// API protected by its access tokens.
//
// /login, /callback and /logout run the authorization code flow with PKCE
// and the client secret (golang.org/x/oauth2, go-oidc). The tokens stay on
// this server, in an in-memory session behind an HttpOnly cookie.
// GET /api/orders takes only the provider's access token for the Orders API that
// carries orders:read. The home page calls it with the signed-in person's
// token, so one page shows both halves working.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type settings struct {
	Issuer, ClientID, ClientSecret, BaseURL, API, Scope string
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
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// session is one signed-in person: what the page shows, and the tokens it
// calls with, never sent to the browser.
type session struct {
	Email, Name, AccessToken, IDToken string
	Expires                           time.Time
}

type sessions struct {
	mu   sync.Mutex
	byID map[string]session
}

func (s *sessions) get(r *http.Request) (session, bool) {
	cookie, err := r.Cookie("go_session")
	if err != nil {
		return session{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	one, ok := s.byID[cookie.Value]
	if ok && time.Now().After(one.Expires) {
		delete(s.byID, cookie.Value)
		return session{}, false
	}
	return one, ok
}

func random() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func main() {
	ctx := context.Background()
	cfg := fromEnv()

	provider, err := oidc.NewProvider(ctx, cfg.Issuer)
	if err != nil {
		log.Fatalf("finding the provider at %s: %v", cfg.Issuer, err)
	}
	var discovery struct {
		EndSession string `json:"end_session_endpoint"`
	}
	_ = provider.Claims(&discovery)

	oauth := oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  cfg.BaseURL + "/callback",
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email", cfg.Scope},
	}
	oauth.Endpoint.AuthStyle = oauth2.AuthStyleInHeader
	idTokens := provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	// An access token names the API as its audience, not this client.
	accessTokens := provider.Verifier(&oidc.Config{ClientID: cfg.API, SupportedSigningAlgs: []string{oidc.RS256}})

	store := &sessions{byID: map[string]session{}}
	secure := strings.HasPrefix(cfg.BaseURL, "https://")
	// Every cookie is named for this app: browsers share localhost's cookies
	// across ports, so the examples run side by side would overwrite each other's.
	setCookie := func(w http.ResponseWriter, name, value string, maxAge int) {
		http.SetCookie(w, &http.Cookie{Name: "go_" + name, Value: value, Path: "/", HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: maxAge})
	}

	http.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		state, verifier, nonce := random(), oauth2.GenerateVerifier(), random()
		setCookie(w, "state", state, 600)
		setCookie(w, "verifier", verifier, 600)
		setCookie(w, "nonce", nonce, 600)
		http.Redirect(w, r, oauth.AuthCodeURL(state,
			oauth2.S256ChallengeOption(verifier),
			oidc.Nonce(nonce),
			oauth2.SetAuthURLParam("resource", cfg.API),
		), http.StatusFound)
	})

	http.HandleFunc("GET /callback", func(w http.ResponseWriter, r *http.Request) {
		state, _ := r.Cookie("go_state")
		verifier, _ := r.Cookie("go_verifier")
		nonce, _ := r.Cookie("go_nonce")
		if state == nil || verifier == nil || nonce == nil || r.URL.Query().Get("state") != state.Value {
			http.Error(w, "the sign-in was not started here", http.StatusBadRequest)
			return
		}
		if problem := r.URL.Query().Get("error"); problem != "" {
			http.Error(w, "sign-in refused: "+problem+": "+r.URL.Query().Get("error_description"), http.StatusForbidden)
			return
		}
		for _, name := range []string{"state", "verifier", "nonce"} {
			setCookie(w, name, "", -1)
		}

		token, err := oauth.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(verifier.Value))
		if err != nil {
			http.Error(w, "the code could not be exchanged: "+err.Error(), http.StatusBadGateway)
			return
		}
		raw, _ := token.Extra("id_token").(string)
		idToken, err := idTokens.Verify(r.Context(), raw)
		if err != nil || idToken.Nonce != nonce.Value {
			http.Error(w, "the ID token is not valid", http.StatusUnauthorized)
			return
		}
		var claims struct {
			Email string `json:"email"`
			Name  string `json:"name"`
		}
		_ = idToken.Claims(&claims)

		id := random()
		store.mu.Lock()
		store.byID[id] = session{Email: claims.Email, Name: claims.Name, AccessToken: token.AccessToken, IDToken: raw, Expires: token.Expiry}
		store.mu.Unlock()
		setCookie(w, "session", id, int(time.Until(token.Expiry).Seconds()))
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	http.HandleFunc("GET /logout", func(w http.ResponseWriter, r *http.Request) {
		one, ok := store.get(r)
		if cookie, err := r.Cookie("go_session"); err == nil {
			store.mu.Lock()
			delete(store.byID, cookie.Value)
			store.mu.Unlock()
		}
		setCookie(w, "session", "", -1)
		if !ok || discovery.EndSession == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		// Sign out at the provider too, and come back here.
		http.Redirect(w, r, discovery.EndSession+"?"+url.Values{
			"id_token_hint":            {one.IDToken},
			"post_logout_redirect_uri": {cfg.BaseURL + "/"},
		}.Encode(), http.StatusFound)
	})

	// The API: the provider's access token for this API, with the scope it needs.
	http.HandleFunc("GET /api/orders", func(w http.ResponseWriter, r *http.Request) {
		raw, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !found || headerTyp(raw) != "at+jwt" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_token"})
			return
		}
		token, err := accessTokens.Verify(r.Context(), raw)
		var claims struct {
			Subject  string `json:"sub"`
			Scope    string `json:"scope"`
			ClientID string `json:"client_id"`
		}
		if err != nil || token.Claims(&claims) != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_token"})
			return
		}
		if !slices.Contains(strings.Fields(claims.Scope), cfg.Scope) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "insufficient_scope"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"served_by": "go-app",
			"for_user":  claims.Subject,
			"by_client": claims.ClientID,
			"orders":    []map[string]any{{"id": 1, "item": "Coffee beans"}, {"id": 2, "item": "Grinder"}},
		})
	})

	page := template.Must(template.New("home").Parse(homePage))
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		one, ok := store.get(r)
		data := map[string]any{"SignedIn": ok, "Session": one}
		if ok {
			status, body := callAPI(r.Context(), cfg.BaseURL+"/api/orders", one.AccessToken)
			data["Status"], data["Body"] = status, body
		}
		_ = page.Execute(w, data)
	})

	addr := envOr("ADDR", ":4000")
	log.Printf("go-app on %s, signing in at %s", cfg.BaseURL, cfg.Issuer)
	log.Fatal(http.ListenAndServe(addr, nil))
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
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(body)
}

// headerTyp is the token's header typ, read before anything is trusted: an
// ID token (typ JWT) is never taken as an access token.
func headerTyp(raw string) string {
	header, _, _ := strings.Cut(raw, ".")
	data, err := base64.RawURLEncoding.DecodeString(header)
	var fields struct {
		Typ string `json:"typ"`
	}
	if err != nil || json.Unmarshal(data, &fields) != nil {
		return ""
	}
	return fields.Typ
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

const homePage = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Go app</title>
<style>body{font-family:system-ui,sans-serif;max-width:40rem;margin:3rem auto;padding:0 1rem}pre{background:#f4f4f5;padding:1rem;overflow:auto}</style>
</head><body>
<h1>Go app</h1>
{{if .SignedIn}}
<p>Signed in as <strong>{{.Session.Email}}</strong>. <a href="/logout">Sign out</a></p>
<h2>GET /api/orders with your access token</h2>
<p>Status {{.Status}}</p>
<pre>{{.Body}}</pre>
{{else}}
<p><a href="/login">Sign in</a></p>
{{end}}
</body></html>`
