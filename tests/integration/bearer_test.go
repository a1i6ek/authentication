package integration

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/model"
)

// formPost posts a form to a provider endpoint as a client: HTTP Basic when
// a secret is given, the client id in the form otherwise.
func formPost(t *testing.T, f *oauthFixture, path, clientID, secret string, form url.Values) tokenResult {
	t.Helper()

	if secret == "" {
		form.Set("client_id", clientID)
	}
	req, _ := http.NewRequest(http.MethodPost, f.s.root+path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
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

// Every access token is a bearer token (ADR 0014): a DPoP header a client
// still sends changes nothing, and nothing in the token names a key.
func TestLiveEveryAccessTokenIsABearerToken(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	code := f.signIn(f.s.browser(), challenge).Query().Get("code")

	req, _ := http.NewRequest(http.MethodPost, f.s.root+"/oauth2/token", strings.NewReader(url.Values{
		"grant_type": {"authorization_code"}, "code": {code},
		"redirect_uri": {shopRedirect}, "code_verifier": {verifier},
	}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("DPoP", "a proof nobody checks")
	req.SetBasicAuth(url.QueryEscape(f.clientID), url.QueryEscape(f.clientSecret))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	got := tokenResult{status: res.StatusCode, body: map[string]any{}}
	_ = json.NewDecoder(res.Body).Decode(&got.body)

	if got.status != http.StatusOK || got.str("token_type") != "Bearer" {
		t.Fatalf("a token request with a DPoP header = %d %v, want a bearer token", got.status, got.body)
	}
	if _, claims := f.verifyJWT(got.str("access_token")); claims["cnf"] != nil {
		t.Errorf("cnf = %v, want none", claims["cnf"])
	}
	if status := f.userinfoStatus(got.str("access_token")); status != http.StatusOK {
		t.Errorf("userinfo with the bearer token = %d, want 200", status)
	}
}

// A token bound to a key, issued before DPoP was removed, is refused until it
// expires: its key can no longer be checked, and taking it as a bearer token
// would hand it to whoever copied it.
func TestLiveATokenBoundToAKeyIsRefused(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	verifier, challenge := pkce(t)
	issued := f.exchange(f.signIn(f.s.browser(), challenge).Query().Get("code"), verifier).str("access_token")
	_, claims := f.verifyJWT(issued)

	claims["cnf"] = map[string]any{"jkt": "0ZcOCORZNYy-DWpqq30jZyJGHTN0d2HglBV3uiguA4I"}
	key, ok := f.s.provider.Signing.Keys().Signing(jose.RS256)
	if !ok {
		t.Fatal("the server has no RS256 key")
	}
	bound, err := jose.Sign(key, "at+jwt", claims)
	if err != nil {
		t.Fatal(err)
	}

	if status := f.userinfoStatus(issued); status != http.StatusOK {
		t.Fatalf("userinfo with the token as issued = %d, want 200", status)
	}
	if status := f.userinfoStatus(bound); status != http.StatusUnauthorized {
		t.Errorf("userinfo with the same token bound to a key = %d, want 401", status)
	}
}

// A client registering itself (RFC 7591) that asks for tokens bound to a key
// is refused, never quietly given bearer tokens instead.
func TestLiveRegistrationRefusesBoundTokens(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	cliID := f.adminCLI()
	adminToken := f.adminCLITokens(cliID)
	apiID, scopes := f.systemAPI(model.SystemAdminAPI)
	f.allow(cliID, apiID, scopes, model.PermApplicationsWrite)

	status, body := f.bearer(http.MethodPost, f.s.root+"/oauth2/register", adminToken(), map[string]any{
		"client_name": "Bound", "redirect_uris": []string{shopRedirect},
		"dpop_bound_access_tokens": true,
	})
	if status != http.StatusBadRequest || body["error"] != "invalid_client_metadata" {
		t.Errorf("registering for bound tokens = %d %v, want 400 invalid_client_metadata", status, body)
	}
}
