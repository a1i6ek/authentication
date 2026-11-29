package applications

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/a1i6ek/vard/internal/domain/model"
	"github.com/a1i6ek/vard/internal/platform/crypto/jose"
	"github.com/a1i6ek/vard/internal/transport/http/respond"
)

func ptr[T any](v T) *T { return &v }

// publicKey is a client's new signing key, as it registers it.
func publicKey(t *testing.T) jose.JWK {
	t.Helper()
	signer, err := jose.Generate(jose.ES256)
	if err != nil {
		t.Fatal(err)
	}
	jwk, err := jose.Key{ID: "k1", Algorithm: jose.ES256, Private: signer}.Public()
	if err != nil {
		t.Fatal(err)
	}
	return jwk
}

// request reads a body as the endpoint would: what is left out stays nil.
func request(t *testing.T, body string) *applicationRequest {
	t.Helper()
	var r applicationRequest
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	return &r
}

// created is what Create makes from a body.
func created(t *testing.T, body string) (*model.Application, error) {
	t.Helper()
	r := request(t, body)
	app := model.NewApplication(model.Profile(strings.TrimSpace(r.Profile)))
	err := r.applyTo(&app, true)
	return &app, err
}

func faultMessage(t *testing.T, err error) string {
	t.Helper()
	var fault respond.Fault
	if !errors.As(err, &fault) {
		t.Fatalf("applyTo() = %v, want a respond.Fault", err)
	}
	if fault.Status != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", fault.Status)
	}
	return fault.Message
}

// Making an application takes its kind, a name and, to sign users in, where to
// send them back: the server decides the rest from its profile.
func TestCreatingTakesOnlyANameAndRedirects(t *testing.T) {
	tests := []struct {
		body   string
		method model.AuthMethod
		grants []string
		dpop   bool
	}{
		{
			body:   `{"profile":"web","name":" Shop ","redirect_uris":["https://shop.example.com/callback"]}`,
			method: model.AuthClientSecretBasic,
			grants: []string{model.GrantAuthorizationCode, model.GrantRefreshToken},
		},
		{
			body:   `{"profile":"spa","name":"Shop","redirect_uris":["https://shop.example.com/"]}`,
			method: model.AuthNone,
			grants: []string{model.GrantAuthorizationCode, model.GrantRefreshToken},
			dpop:   true,
		},
		{
			body:   `{"profile":"native","name":"Shop","redirect_uris":["com.example.shop:/callback"]}`,
			method: model.AuthNone,
			grants: []string{model.GrantAuthorizationCode, model.GrantRefreshToken},
			dpop:   true,
		},
		{
			body:   `{"profile":"desktop","name":"Shop","redirect_uris":["http://127.0.0.1/callback"]}`,
			method: model.AuthNone,
			grants: []string{model.GrantAuthorizationCode, model.GrantRefreshToken, model.GrantDeviceCode},
		},
		{
			body:   `{"profile":"machine","name":"Shop"}`,
			method: model.AuthPrivateKeyJWT,
			grants: []string{model.GrantClientCredentials},
			dpop:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			app, err := created(t, tt.body)
			if err != nil {
				t.Fatalf("applyTo() = %v, want the profile's settings", err)
			}
			if app.Name != "Shop" || app.TokenAuthMethod != tt.method || !slices.Equal(app.GrantTypes, tt.grants) || app.DPoPBoundAccessTokens != tt.dpop {
				t.Errorf("name %q, method %s, grants %v, DPoP %v; want Shop, %s, %v, %v",
					app.Name, app.TokenAuthMethod, app.GrantTypes, app.DPoPBoundAccessTokens, tt.method, tt.grants, tt.dpop)
			}
			if !app.IsEnabled || app.AccessTokenLifetime == 0 || app.IDTokenLifetime == 0 {
				t.Errorf("enabled %v, lifetimes %d/%d; want enabled with default lifetimes", app.IsEnabled, app.AccessTokenLifetime, app.IDTokenLifetime)
			}
		})
	}
}

func TestCreatingRefusesWhatTheProfileForbids(t *testing.T) {
	tests := []struct{ name, body, want string }{
		{"no name", `{"profile":"web","name":" ","redirect_uris":["https://a.example.com/cb"]}`, "name is required."},
		{"no profile", `{"name":"Shop"}`, "The profile must be one of: web, spa, native, desktop, machine."},
		{"a web app with nowhere to return", `{"profile":"web","name":"Shop"}`, "redirect_uris: authorization_code needs at least one redirect URI"},
		{"a public client with a secret", `{"profile":"spa","name":"Shop","token_auth_method":"client_secret_basic","redirect_uris":["https://a.example.com/"]}`, "This kind of application cannot authenticate that way. A browser, mobile or desktop app uses none; a web app or a service uses a client secret or a signed key."},
		{"a web app with no credential", `{"profile":"web","name":"Shop","token_auth_method":"none","redirect_uris":["https://a.example.com/cb"]}`, "This kind of application cannot authenticate that way. A browser, mobile or desktop app uses none; a web app or a service uses a client secret or a signed key."},
		{"a mobile app on loopback", `{"profile":"native","name":"Shop","redirect_uris":["http://127.0.0.1/cb"]}`, ""},
		{"plain http", `{"profile":"web","name":"Shop","redirect_uris":["http://shop.example.com/cb"]}`, `redirect_uris: "http://shop.example.com/cb" must use https, unless it is on localhost`},
		{"a long redirect URI", `{"profile":"web","name":"Shop","redirect_uris":["https://shop.example.com/` + strings.Repeat("a", 600) + `"]}`, "redirect_uris[0] must be at most 512 characters."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := created(t, tt.body)
			if err == nil {
				t.Fatal("applyTo() = nil, want it refused")
			}
			if got := faultMessage(t, err); tt.want != "" && got != tt.want {
				t.Errorf("message = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTooManyRedirectURIs(t *testing.T) {
	uris := []string{}
	for i := range 21 {
		uris = append(uris, "https://shop.example.com/"+strings.Repeat("a", i+1))
	}
	r := applicationRequest{Name: ptr("Shop"), Profile: "web", RedirectURIs: &uris}
	app := model.NewApplication(model.ProfileWeb)

	if got := faultMessage(t, r.applyTo(&app, true)); got != "An application may have at most 20 redirect URIs of each kind." {
		t.Errorf("message = %q", got)
	}
}

// An update changes what it names and nothing else: a rename keeps the keys,
// the redirect URIs, the lifetimes and how the application authenticates.
func TestAnUpdateKeepsWhatItLeavesOut(t *testing.T) {
	key := publicKey(t)
	app := model.NewApplication(model.ProfileWeb)
	app.TokenAuthMethod = model.AuthPrivateKeyJWT
	app.JWKS = []jose.JWK{key}
	app.RedirectURIs = []string{"https://shop.example.com/cb"}
	app.AccessTokenLifetime = 300
	app.Normalize()
	if err := app.Validate(); err != nil {
		t.Fatal(err)
	}

	r := request(t, `{"name":"Renamed"}`)
	if err := r.applyTo(&app, false); err != nil {
		t.Fatalf("applyTo() = %v", err)
	}

	if app.Name != "Renamed" || app.TokenAuthMethod != model.AuthPrivateKeyJWT || len(app.JWKS) != 1 ||
		len(app.RedirectURIs) != 1 || app.AccessTokenLifetime != 300 {
		t.Errorf("after a rename: %q, %s, %d keys, %v, %ds; want everything else kept",
			app.Name, app.TokenAuthMethod, len(app.JWKS), app.RedirectURIs, app.AccessTokenLifetime)
	}
}

// Every update is checked as the whole application it would leave: emptying
// the only redirect URI of an app that signs users in is refused.
func TestAnUpdateIsCheckedWhole(t *testing.T) {
	app := model.NewApplication(model.ProfileSPA)
	app.Name = "Shop"
	app.RedirectURIs = []string{"https://shop.example.com/"}

	r := request(t, `{"redirect_uris":[]}`)
	if got := faultMessage(t, r.applyTo(&app, false)); got != "redirect_uris: authorization_code needs at least one redirect URI" {
		t.Errorf("message = %q", got)
	}
}

// A profile's own settings cannot be turned off: an SPA's tokens stay bound to
// a key, a machine signs nobody in, whatever is sent.
func TestAProfileKeepsWhatItRequires(t *testing.T) {
	spa := model.NewApplication(model.ProfileSPA)
	spa.Name, spa.RedirectURIs = "Shop", []string{"https://shop.example.com/"}
	if err := request(t, `{"dpop_bound_access_tokens":false}`).applyTo(&spa, false); err != nil {
		t.Fatal(err)
	}
	if !spa.DPoPBoundAccessTokens {
		t.Error("an SPA turned DPoP off")
	}

	machine := model.NewApplication(model.ProfileMachine)
	machine.Name = "Worker"
	err := request(t, `{"grant_types":["authorization_code"],"redirect_uris":["https://w.example.com/cb"]}`).applyTo(&machine, false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(machine.GrantTypes, []string{model.GrantClientCredentials}) || len(machine.RedirectURIs) != 0 {
		t.Errorf("a machine = grants %v, redirects %v; want client_credentials alone", machine.GrantTypes, machine.RedirectURIs)
	}
}

// A service that chooses a secret gets bearer tokens unless it asks for DPoP:
// strict mode's binding does not outlive it.
func TestAServiceLeavingStrictModeGetsBearerTokens(t *testing.T) {
	plain, err := created(t, `{"profile":"machine","name":"Worker","token_auth_method":"client_secret_basic"}`)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := created(t, `{"profile":"machine","name":"Worker","token_auth_method":"client_secret_basic","dpop_bound_access_tokens":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if plain.DPoPBoundAccessTokens || !bound.DPoPBoundAccessTokens {
		t.Errorf("DPoP = %v without asking, %v asked; want false, true", plain.DPoPBoundAccessTokens, bound.DPoPBoundAccessTokens)
	}
}

// Keys sent replace the address, and an address sent replaces the keys: one
// source of keys at a time.
func TestKeysAndAnAddressReplaceEachOther(t *testing.T) {
	key := publicKey(t)
	app := model.NewApplication(model.ProfileMachine)
	app.Name = "Worker"
	app.JWKSURI = "https://worker.example.com/jwks.json"

	set, _ := json.Marshal(jwkSet{Keys: []jose.JWK{key}})
	if err := request(t, `{"jwks":`+string(set)+`}`).applyTo(&app, false); err != nil {
		t.Fatal(err)
	}
	if app.JWKSURI != "" || len(app.JWKS) != 1 {
		t.Fatalf("keys sent: uri %q, %d keys; want the keys alone", app.JWKSURI, len(app.JWKS))
	}

	if err := request(t, `{"jwks_uri":"https://worker.example.com/keys"}`).applyTo(&app, false); err != nil {
		t.Fatal(err)
	}
	if app.JWKSURI == "" || len(app.JWKS) != 0 {
		t.Errorf("address sent: uri %q, %d keys; want the address alone", app.JWKSURI, len(app.JWKS))
	}
}

// A flag left out of a request keeps what the application had — on a create,
// the profile's settings — and a flag sent is taken as sent.
func TestApplyToFlags(t *testing.T) {
	app, err := created(t, `{"profile":"web","name":"Shop","redirect_uris":["https://shop.example.com/cb"],"is_enabled":false}`)
	if err != nil {
		t.Fatalf("applyTo() = %v", err)
	}

	if app.IsEnabled || !app.AssertRoles {
		t.Errorf("enabled = %v, assert roles = %v; want sent false, the rest kept", app.IsEnabled, app.AssertRoles)
	}
}
