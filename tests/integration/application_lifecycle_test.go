package integration

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// madeApplication is what creating an application answers.
type madeApplication struct {
	Application struct {
		ID              string   `json:"id"`
		ClientID        string   `json:"client_id"`
		Profile         string   `json:"profile"`
		TokenAuthMethod string   `json:"token_auth_method"`
		GrantTypes      []string `json:"grant_types"`
		RedirectURIs    []string `json:"redirect_uris"`
		Scopes          []string `json:"scopes"`
		HasSecret       bool     `json:"has_secret"`
		DPoP            bool     `json:"dpop_bound_access_tokens"`
		Name            string   `json:"name"`
		LastUsedAt      *string  `json:"last_used_at"`
		PreviousUntil   *string  `json:"previous_secret_until"`
	} `json:"application"`
	ClientSecret string `json:"client_secret"`
}

// Each kind of application is made from a name and, to sign people in, a
// callback URL: the server decides the rest. Only a web app is given a
// secret; a service is given none, and signs with the key it registered.
func TestLiveEachProfileIsMadeFromANameAndACallback(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	key := clientKey(t, "ES256", "k1")

	tests := []struct {
		body   map[string]any
		method string
		secret bool
	}{
		{map[string]any{"profile": "web", "name": "Site", "redirect_uris": []string{"https://site.example.com/cb"}}, "client_secret_basic", true},
		{map[string]any{"profile": "spa", "name": "Front", "redirect_uris": []string{"https://front.example.com/"}}, "none", false},
		{map[string]any{"profile": "native", "name": "Phone", "redirect_uris": []string{"com.example.phone:/cb"}}, "none", false},
		{map[string]any{"profile": "desktop", "name": "CLI", "redirect_uris": []string{"http://127.0.0.1/cb"}}, "none", false},
		{map[string]any{"profile": "machine", "name": "Worker", "jwks": publicSet(t, key)}, "private_key_jwt", false},
	}

	for _, tt := range tests {
		var made madeApplication
		f.super.must(http.StatusCreated, http.MethodPost, "/applications", tt.body, &made)
		app := made.Application

		if app.TokenAuthMethod != tt.method || (made.ClientSecret != "") != tt.secret || app.HasSecret != tt.secret {
			t.Errorf("%s = method %s, secret given %v; want %s, %v",
				tt.body["profile"], app.TokenAuthMethod, made.ClientSecret != "", tt.method, tt.secret)
		}

		// Nothing read back carries the secret.
		var read map[string]any
		f.super.must(http.StatusOK, http.MethodGet, "/applications/"+app.ID, nil, &read)
		if _, ok := read["client_secret"]; ok {
			t.Errorf("%s: reading it back gave its secret", tt.body["profile"])
		}
	}

	// A public client is never given a secret, even asked.
	f.super.must(http.StatusBadRequest, http.MethodPost, "/applications", map[string]any{
		"profile": "spa", "name": "Front", "token_auth_method": "client_secret_basic",
		"redirect_uris": []string{"https://front.example.com/"},
	}, nil)
	// A mobile app may not come back to loopback, a desktop app's address.
	f.super.must(http.StatusBadRequest, http.MethodPost, "/applications", map[string]any{
		"profile": "native", "name": "Phone", "redirect_uris": []string{"http://127.0.0.1/cb"},
	}, nil)
	// Something that signs people in needs somewhere to send them back.
	f.super.must(http.StatusBadRequest, http.MethodPost, "/applications", map[string]any{
		"profile": "web", "name": "Site",
	}, nil)
}

// The acceptance test: a developer makes a web application from its name and
// callback URL, copies its client ID and secret, and someone signs in with
// OpenID Connect, with no API made and nothing advanced set.
func TestLiveANewWebApplicationSignsSomeoneInAtOnce(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)

	var made madeApplication
	f.super.must(http.StatusCreated, http.MethodPost, "/applications", map[string]any{
		"profile": "web", "name": "Blog", "redirect_uris": []string{shopRedirect},
	}, &made)

	blog := *f
	blog.clientID, blog.clientSecret, blog.appID = made.Application.ClientID, made.ClientSecret, made.Application.ID

	b := f.s.browser()
	verifier, challenge := pkce(t)
	back := blog.signInWith(b, challenge, url.Values{
		"scope":    {"openid profile email"},
		"resource": {},
	})
	code := back.Query().Get("code")
	if code == "" {
		t.Fatalf("signing in came back to %s, want a code", back)
	}

	tokens := blog.exchange(code, verifier)
	if tokens.status != http.StatusOK || tokens.str("id_token") == "" {
		t.Fatalf("exchanging the code = %d %v, want an ID token", tokens.status, tokens.body)
	}
	_, claims := f.verifyJWT(tokens.str("id_token"))
	if claims["aud"] != made.Application.ClientID || claims["email"] != adaEmail {
		t.Errorf("ID token aud %v, email %v; want %s, %s", claims["aud"], claims["email"], made.Application.ClientID, adaEmail)
	}

	// Its overview can now say when it last got a token.
	var read madeApplication
	f.super.must(http.StatusOK, http.MethodGet, "/applications/"+made.Application.ID, nil, &read)
	if read.Application.LastUsedAt == nil {
		t.Error("last_used_at is empty after it got tokens")
	}
}

// An application's life: changed a setting at a time, held to its profile,
// its secret rotated and the old one ended, an API given and taken away, and
// every change in its log.
func TestLiveAnApplicationsLifeIsHeldToItsProfile(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)

	var made madeApplication
	f.super.must(http.StatusCreated, http.MethodPost, "/applications", map[string]any{
		"profile": "web", "name": "Back office", "redirect_uris": []string{"https://office.example.com/cb"},
	}, &made)
	id, clientID, first := made.Application.ID, made.Application.ClientID, made.ClientSecret
	path := "/applications/" + id

	// A rename changes the name alone.
	var renamed madeApplication
	f.super.must(http.StatusOK, http.MethodPatch, path, map[string]any{"name": "Office"}, &renamed)
	if renamed.Application.Name != "Office" || len(renamed.Application.RedirectURIs) != 1 ||
		renamed.Application.TokenAuthMethod != "client_secret_basic" || !renamed.Application.HasSecret {
		t.Fatalf("after a rename: %+v; want everything else kept", renamed.Application)
	}

	refused := []struct {
		name string
		body map[string]any
		code string
	}{
		{"another profile", map[string]any{"profile": "spa"}, "application_profile_fixed"},
		{"no credential", map[string]any{"token_auth_method": "none"}, "application_auth_method_invalid"},
		{"plain http", map[string]any{"redirect_uris": []string{"http://office.example.com/cb"}}, "validation_failed"},
		{"nowhere to come back to", map[string]any{"redirect_uris": []string{}}, "validation_failed"},
	}
	for _, tt := range refused {
		var problem struct {
			Code string `json:"code"`
		}
		f.super.must(http.StatusBadRequest, http.MethodPatch, path, tt.body, &problem)
		if tt.code != "validation_failed" && problem.Code != tt.code {
			t.Errorf("%s: code %q, want %q", tt.name, problem.Code, tt.code)
		}
	}

	// It may act as itself too, and call the orders API.
	f.super.must(http.StatusOK, http.MethodPatch, path, map[string]any{
		"grant_types": []string{"authorization_code", "refresh_token", "client_credentials"},
	}, nil)
	ask := func(secret string) int {
		return f.token("/oauth2/token", clientID, secret, url.Values{
			"grant_type": {"client_credentials"}, "resource": {ordersAPI},
		}).status
	}
	if got := ask(first); got != http.StatusBadRequest {
		// invalid_target: it may call no API yet, but it did authenticate.
		t.Fatalf("before it may call the API = %d, want 400", got)
	}
	f.authorizeAPI(id, "orders:read")
	if got := ask(first); got != http.StatusOK {
		t.Fatalf("with access = %d, want 200", got)
	}

	// Both directions read the same grant.
	var fromAPI struct {
		Applications []struct {
			ID         string   `json:"id"`
			Authorized bool     `json:"authorized"`
			Allowed    []string `json:"allowed_scopes"`
		} `json:"applications"`
	}
	f.super.must(http.StatusOK, http.MethodGet, "/apis/"+f.apiID+"/applications", nil, &fromAPI)
	seen := false
	for _, app := range fromAPI.Applications {
		if app.ID == id {
			seen = app.Authorized
		}
	}
	if !seen {
		t.Error("the API does not list the application it was just given to")
	}

	// A rotation with an overlap: both secrets work until the old is ended.
	var rotated madeApplication
	f.super.must(http.StatusOK, http.MethodPost, path+"/secret", map[string]any{"overlap_seconds": 3600}, &rotated)
	second := rotated.ClientSecret
	if second == "" || second == first || rotated.Application.PreviousUntil == nil {
		t.Fatalf("rotation = %+v; want a new secret and the old one overlapping", rotated.Application)
	}
	if ask(first) != http.StatusOK || ask(second) != http.StatusOK {
		t.Fatal("during the overlap, both secrets should work")
	}

	f.super.must(http.StatusOK, http.MethodDelete, path+"/secret/previous", nil, nil)
	if got := ask(first); got != http.StatusUnauthorized {
		t.Errorf("the ended secret = %d, want 401", got)
	}
	if got := ask(second); got != http.StatusOK {
		t.Errorf("the new secret = %d, want 200", got)
	}
	var problem struct {
		Code string `json:"code"`
	}
	f.super.must(http.StatusConflict, http.MethodDelete, path+"/secret/previous", nil, &problem)
	if problem.Code != "application_no_previous_secret" {
		t.Errorf("ending it twice: code %q", problem.Code)
	}

	// Taking the API away stops its tokens for it.
	f.super.must(http.StatusOK, http.MethodDelete, path+"/apis/"+f.apiID, nil, nil)
	if got := ask(second); got != http.StatusBadRequest {
		t.Errorf("after access was taken away = %d, want 400", got)
	}

	// Switching to a key ends the secret at once.
	key := clientKey(t, "ES256", "office")
	f.super.must(http.StatusOK, http.MethodPatch, path, map[string]any{
		"token_auth_method": "private_key_jwt", "jwks": publicSet(t, key),
	}, nil)
	if got := ask(second); got != http.StatusUnauthorized {
		t.Errorf("the secret after switching to a key = %d, want 401", got)
	}

	var log struct {
		Logs []struct {
			Action string `json:"action"`
		} `json:"logs"`
	}
	f.super.must(http.StatusOK, http.MethodGet, path+"/logs", nil, &log)
	recorded := []string{}
	for _, entry := range log.Logs {
		recorded = append(recorded, entry.Action)
	}
	for _, want := range []string{
		"application.created", "application.updated", "application.api_authorized",
		"application.secret_rotated", "application.previous_secret_ended", "application.api_revoked",
		"application.auth_method_changed", "application.keys_replaced",
	} {
		if !strings.Contains(strings.Join(recorded, " "), want) {
			t.Errorf("the log has no %s: %v", want, recorded)
		}
	}
}

// A service starts with the key it registered: it signs, its tokens are bound
// to a key, and a secret is never made for it unasked.
func TestLiveANewServiceSignsWithItsKey(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	clientID, secret, appID := f.register(map[string]any{"name": "Worker", "profile": "machine"})
	if secret != signsWithKey {
		t.Fatalf("a new service was given a secret")
	}
	f.authorizeAPI(appID, "orders:read")

	got := f.token("/oauth2/token", clientID, secret, url.Values{
		"grant_type": {"client_credentials"}, "resource": {ordersAPI},
	})
	if got.status != http.StatusOK || got.str("token_type") != "DPoP" {
		t.Fatalf("a service's token = %d %v, want a DPoP-bound token", got.status, got.body)
	}
	if _, claims := f.verifyJWT(got.str("access_token")); !strings.Contains(fmt.Sprint(claims["aud"]), ordersAPI) {
		t.Errorf("its token is for %v, want %s", claims["aud"], ordersAPI)
	}
}
