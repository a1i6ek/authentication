package integration

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/a1i6ek/vard/internal/domain/model"
	"github.com/a1i6ek/vard/internal/platform/brand"
)

// originPost sends a form to a provider endpoint as a browser on origin would,
// with the client's secret in a Basic header when it has one.
func originPost(t *testing.T, f *oauthFixture, origin, clientID, secret string, form url.Values) tokenResult {
	t.Helper()

	if secret == "" {
		form.Set("client_id", clientID)
	}
	req, _ := http.NewRequest(http.MethodPost, f.s.root+"/oauth2/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", origin)
	if secret != "" {
		req.SetBasicAuth(url.QueryEscape(clientID), url.QueryEscape(secret))
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	result := tokenResult{status: res.StatusCode, body: map[string]any{}}
	_ = json.NewDecoder(res.Body).Decode(&result.body)
	return result
}

// setOrigins lists an application's allowed origins, as the panel saves them.
func (f *oauthFixture) setOrigins(appID string, origins []string) {
	var current struct {
		Application map[string]any `json:"application"`
	}
	f.super.must(http.StatusOK, http.MethodGet, "/applications/"+appID, nil, &current)
	current.Application["allowed_origins"] = origins
	f.super.must(http.StatusOK, http.MethodPatch, "/applications/"+appID, current.Application, nil)
}

// A server that chose a secret (ADR 0012; a key is the default, ADR 0013)
// connects with its client ID and secret, as a bot does with its token: the
// secret buys a short bearer token for one API, which calls it.
// The same secret sent from a browser is refused: a secret in a page is
// everybody's (ADR 0012).
func TestLiveAServerConnectsWithItsIDAndSecret(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)

	var made struct {
		Application struct {
			ID              string `json:"id"`
			ClientID        string `json:"client_id"`
			TokenAuthMethod string `json:"token_auth_method"`
			DPoP            bool   `json:"dpop_bound_access_tokens"`
		} `json:"application"`
		ClientSecret string `json:"client_secret"`
	}
	f.super.must(http.StatusCreated, http.MethodPost, "/applications", map[string]any{
		"name": "Payments", "profile": "machine", "token_auth_method": "client_secret_basic",
	}, &made)
	app := made.Application
	if made.ClientSecret == "" || app.TokenAuthMethod != string(model.AuthClientSecretBasic) || app.DPoP {
		t.Fatalf("a new machine = method %s, DPoP %v, secret given %v; want client_secret_basic, bearer, a secret",
			app.TokenAuthMethod, app.DPoP, made.ClientSecret != "")
	}

	apiID, scopes := f.systemAPI(model.SystemAdminAPI)
	f.allow(app.ID, apiID, scopes, model.PermUsersRead)
	ask := url.Values{"grant_type": {"client_credentials"}, "resource": {brand.AdminAPIIdentifier}}

	refusals := []struct {
		name, origin, secret string
	}{
		{name: "a wrong secret", secret: "not-the-secret"},
		{name: "the secret from a browser", origin: "https://shop.example.com", secret: made.ClientSecret},
	}
	for _, tt := range refusals {
		var got tokenResult
		if tt.origin == "" {
			got = formPost(t, f, "/oauth2/token", app.ClientID, tt.secret, "", url.Values{"grant_type": {"client_credentials"}, "resource": {brand.AdminAPIIdentifier}})
		} else {
			got = originPost(t, f, tt.origin, app.ClientID, tt.secret, url.Values{"grant_type": {"client_credentials"}, "resource": {brand.AdminAPIIdentifier}})
		}
		if got.status != http.StatusUnauthorized || got.str("error") != "invalid_client" {
			t.Errorf("%s = %d %v, want 401 invalid_client", tt.name, got.status, got.body)
		}
		if tt.origin != "" && !strings.Contains(got.str("error_description"), "never used from a browser") {
			t.Errorf("%s says %q, want why: a server's credentials stay on the server", tt.name, got.str("error_description"))
		}
	}

	got := formPost(t, f, "/oauth2/token", app.ClientID, made.ClientSecret, "", ask)
	if got.status != http.StatusOK || got.str("token_type") != "Bearer" {
		t.Fatalf("a token for the secret = %d %v, want 200 Bearer", got.status, got.body)
	}
	if expires, _ := got.body["expires_in"].(float64); expires <= 0 || expires > float64(model.MaxMachineTokenLifetime) {
		t.Errorf("expires_in = %v, want at most %d seconds", got.body["expires_in"], model.MaxMachineTokenLifetime)
	}
	if _, has := got.body["refresh_token"]; has {
		t.Errorf("a machine got a refresh token: it asks again instead")
	}

	if status, body := f.bearer(http.MethodGet, f.s.url+"/users", got.str("access_token"), nil); status != http.StatusOK {
		t.Errorf("the admin API with the server's token = %d %v, want 200", status, body)
	}
	if status, body := f.bearer(http.MethodPost, f.s.url+"/users", got.str("access_token"), map[string]any{"email": "x@example.com"}); status != http.StatusForbidden || body["code"] != "forbidden" {
		t.Errorf("a write it holds no scope for = %d %v, want 403 forbidden", status, body)
	}
}

// A browser app is taken only from its own sites: by default its redirect
// URIs' origins, or the ones it lists. Servers send no Origin and are not
// asked about (ADR 0012).
func TestLiveABrowserAppTakesRequestsOnlyFromItsOrigins(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	spaID, _, appID := f.register(map[string]any{
		"name": "Shop front", "profile": "spa",
		"grant_types":   []string{"authorization_code", "refresh_token"},
		"redirect_uris": []string{shopRedirect},
		"scopes":        []string{"openid", "email"},
	})
	code := url.Values{"grant_type": {"authorization_code"}, "code": {"not-a-code"}, "redirect_uri": {shopRedirect}, "code_verifier": {strings.Repeat("v", 43)}}

	check := func(name, origin string, allowed bool) {
		t.Helper()
		got := originPost(t, f, origin, spaID, "", cloneForm(code))
		refused := got.status == http.StatusUnauthorized && got.str("error") == "invalid_client"
		if refused == allowed {
			t.Errorf("%s (%s) = %d %v, want allowed %v", name, origin, got.status, got.body, allowed)
		}
	}

	check("its redirect URI's origin", "https://shop.example.com", true)
	check("another site", "https://evil.example", false)
	check("a sibling subdomain", "https://blog.shop.example.com", false)
	check("a sandboxed frame", "null", false)

	if got := formPost(t, f, "/oauth2/token", spaID, "", "", cloneForm(code)); got.status == http.StatusUnauthorized {
		t.Errorf("a request with no Origin (not a browser) = %d %v, want past client authentication", got.status, got.body)
	}

	f.setOrigins(appID, []string{"https://app.example.com"})
	check("its listed origin", "https://app.example.com", true)
	check("its redirect URI's origin once others are listed", "https://shop.example.com", false)

	var bad struct {
		Application map[string]any `json:"application"`
	}
	f.super.must(http.StatusOK, http.MethodGet, "/applications/"+appID, nil, &bad)
	bad.Application["allowed_origins"] = []string{"https://*.example.com"}
	if status := f.super.do(http.MethodPatch, "/applications/"+appID, bad.Application, nil); status != http.StatusBadRequest {
		t.Errorf("a wildcard origin = %d, want 400", status)
	}
}

func cloneForm(form url.Values) url.Values {
	out := url.Values{}
	for key, values := range form {
		out[key] = append([]string(nil), values...)
	}
	return out
}

// A server is given only what it was granted: a scope it asks for and was not
// granted is left out of its token, never added (RFC 6749 §3.3).
func TestLiveAServerGetsNoScopeItWasNotGranted(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	var made struct {
		Application struct {
			ID       string `json:"id"`
			ClientID string `json:"client_id"`
		} `json:"application"`
		ClientSecret string `json:"client_secret"`
	}
	f.super.must(http.StatusCreated, http.MethodPost, "/applications", map[string]any{"name": "Payments", "profile": "machine", "token_auth_method": "client_secret_basic"}, &made)
	f.authorizeAPI(made.Application.ID, "orders:read")

	tests := []struct {
		name, asked, want string
	}{
		{name: "what it was granted", asked: "orders:read", want: "orders:read"},
		{name: "more than it was granted", asked: "orders:read orders:write", want: "orders:read"},
		{name: "only what it was not granted", asked: "orders:write", want: ""},
		{name: "a scope the API does not have", asked: "orders:delete", want: ""},
	}
	for _, tt := range tests {
		got := formPost(t, f, "/oauth2/token", made.Application.ClientID, made.ClientSecret, "", url.Values{
			"grant_type": {"client_credentials"}, "resource": {ordersAPI}, "scope": {tt.asked},
		})
		if got.status != http.StatusOK {
			t.Errorf("%s = %d %v, want 200", tt.name, got.status, got.body)
			continue
		}
		if _, claims := f.verifyJWT(got.str("access_token")); claims["scope"] != tt.want {
			t.Errorf("%s: scope %v, want %q", tt.name, claims["scope"], tt.want)
		}
	}
}

// A DPoP proof is for one request: the same proof sent again is refused, so a
// proof seen on the wire cannot be used to ask for another token.
func TestLiveADPoPProofIsUsedOnce(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	var made struct {
		Application struct {
			ID       string `json:"id"`
			ClientID string `json:"client_id"`
		} `json:"application"`
		ClientSecret string `json:"client_secret"`
	}
	f.super.must(http.StatusCreated, http.MethodPost, "/applications", map[string]any{
		"name": "Payments", "profile": "machine", "token_auth_method": "client_secret_basic", "dpop_bound_access_tokens": true,
	}, &made)
	f.authorizeAPI(made.Application.ID, "orders:read")

	proof := newDPoPKey(t).proof(t, "POST", f.s.cfg.Issuer+"/oauth2/token", "")
	ask := func() tokenResult {
		return formPost(t, f, "/oauth2/token", made.Application.ClientID, made.ClientSecret, proof, url.Values{
			"grant_type": {"client_credentials"}, "resource": {ordersAPI},
		})
	}
	if got := ask(); got.status != http.StatusOK || got.str("token_type") != "DPoP" {
		t.Fatalf("the first use of a proof = %d %v, want 200 DPoP", got.status, got.body)
	}
	if got := ask(); got.status != http.StatusBadRequest || got.str("error") != "invalid_dpop_proof" {
		t.Errorf("the same proof again = %d %v, want 400 invalid_dpop_proof", got.status, got.body)
	}
}

// A refresh is issued under the grant as it stands: a scope taken from the
// application after sign-in does not come back with the refresh token.
func TestLiveARefreshGetsOnlyWhatIsStillGranted(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	back := f.signInWith(f.s.browser(), challenge, url.Values{
		"resource": {ordersAPI}, "scope": {"openid offline_access orders:read"},
	})
	first := f.exchange(back.Query().Get("code"), verifier)
	if _, claims := f.verifyJWT(first.str("access_token")); claims["scope"] != "openid offline_access orders:read" {
		t.Fatalf("the first token's scope = %v, want orders:read with it", claims["scope"])
	}

	// orders:read is taken from the application; it keeps orders:write.
	f.authorizeAPI(f.appID, "orders:write")

	refreshed := f.token("/oauth2/token", f.clientID, f.clientSecret, url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {first.str("refresh_token")},
	})
	if refreshed.status != http.StatusOK {
		t.Fatalf("refresh = %d %v", refreshed.status, refreshed.body)
	}
	if _, claims := f.verifyJWT(refreshed.str("access_token")); slices.Contains(strings.Fields(claims["scope"].(string)), "orders:read") {
		t.Errorf("the refreshed token's scope = %v, want orders:read gone", claims["scope"])
	}

	// Taken from the application altogether, the API refuses the refresh.
	if status := f.super.do(http.MethodDelete, "/applications/"+f.appID+"/apis/"+f.apiID, nil, nil); status != http.StatusOK {
		t.Fatalf("revoking the API = %d", status)
	}
	again := f.token("/oauth2/token", f.clientID, f.clientSecret, url.Values{
		"grant_type": {"refresh_token"}, "refresh_token": {refreshed.str("refresh_token")},
	})
	if again.status == http.StatusOK {
		t.Errorf("a refresh for an API the application lost = 200 %v, want it refused", again.body)
	}
}
