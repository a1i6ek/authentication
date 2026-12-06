package http

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/authentication/internal/config"
	"github.com/a1i6ek/authentication/internal/http/services"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// testEngine builds the real public router, with its logging discarded.
func testEngine() *gin.Engine {
	cfg := config.Config{Addr: ":0", AccountURL: "http://localhost:5173"}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	r, err := newPublic(cfg, nil, nil, log, &services.Provider{}, nil)
	if err != nil {
		panic(err)
	}

	return r
}

// testAdminEngine builds the real admin router.
func testAdminEngine() *gin.Engine {
	cfg := config.Config{AdminURL: "http://localhost:5173"}

	r, err := newAdmin(cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), &services.Provider{}, nil)
	if err != nil {
		panic(err)
	}

	return r
}

// A path exists on one router only, so no route can get the other site's
// cookies, origin or limits.
func TestRoutersKeepTheirRoutesApart(t *testing.T) {
	public, admin := testEngine(), testAdminEngine()

	for _, path := range []string{"/api/v1/admin/me", "/api/v1/admin/setup", "/api/v1/admin/users"} {
		if w := do(public, http.MethodGet, path, nil); w.Code != http.StatusNotFound {
			t.Errorf("public GET %s = %d, want 404", path, w.Code)
		}
	}

	for _, path := range []string{"/.well-known/openid-configuration", "/oauth2/authorize", "/api/v1/account/me"} {
		if w := do(admin, http.MethodGet, path, nil); w.Code != http.StatusNotFound {
			t.Errorf("admin GET %s = %d, want 404", path, w.Code)
		}
	}

	for _, route := range admin.Routes() {
		if !anyPrefix([]string{adminPrefix}, route.Path) {
			t.Errorf("%s %s is on the admin router, but New never sends it there", route.Method, route.Path)
		}
	}
}

// testHandler builds the server's whole handler, as New does, with its two
// sites at addresses of their own.
func testHandler(t *testing.T, issuer, adminURL string) http.Handler {
	t.Helper()

	cfg := config.Config{Issuer: issuer, AccountURL: issuer, AdminURL: adminURL}
	h, err := New(cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), &services.Provider{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// adminPath is a path only the admin router has. It answers 401 without a
// session, so a 404 says a request did not get there.
const adminPath = "/api/v1/admin/me"

func TestOneHandlerServesBothAPIs(t *testing.T) {
	h := testHandler(t, "http://id.test", "http://console.test")

	// The admin API asks for a session, which a path with no route does not.
	for path, want := range map[string]int{"/healthz": http.StatusOK, adminPath: http.StatusUnauthorized} {
		if w := do(h, http.MethodGet, path, nil); w.Code != want {
			t.Errorf("GET %s = %d, want %d", path, w.Code, want)
		}
	}
}

// Sharing a port, each site still takes changes from its own origin only.
func TestEachSiteTakesChangesFromItsOwnOriginOnly(t *testing.T) {
	h := testHandler(t, "http://id.test", "http://console.test")

	for _, tt := range []struct{ name, path, origin string }{
		{"the sign-in pages' origin on the admin API", "/api/v1/admin/auth/login", "http://id.test"},
		{"the console's origin on the account API", "/api/v1/account/login", "http://console.test"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := do(h, http.MethodPost, tt.path, map[string]string{"Origin": tt.origin})
			if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"cross_origin"`) {
				t.Errorf("POST %s from %s = %d %s, want 403 cross_origin", tt.path, tt.origin, w.Code, w.Body)
			}
		})
	}
}

// Sharing a port, each site's HSTS still follows its own address.
func TestEachSiteHasItsOwnHSTS(t *testing.T) {
	for _, tt := range []struct {
		issuer, adminURL  string
		onPublic, onAdmin bool
	}{
		{"http://id.test", "https://console.test", false, true},
		{"https://id.test", "http://console.test", true, false},
	} {
		h := testHandler(t, tt.issuer, tt.adminURL)

		for path, want := range map[string]bool{"/healthz": tt.onPublic, adminPath: tt.onAdmin} {
			got := do(h, http.MethodGet, path, nil).Header().Get("Strict-Transport-Security") != ""
			if got != want {
				t.Errorf("issuer %s, console %s: HSTS on %s = %v, want %v", tt.issuer, tt.adminURL, path, got, want)
			}
		}
	}
}

// The id app passes on whatever starts with its paths, and the API decodes an
// escaped slash the app did not: no such path may climb to the admin API.
func TestNoPathOfTheIDAppReachesTheAdminAPI(t *testing.T) {
	h := testHandler(t, "http://id.test", "http://console.test")

	for _, path := range []string{
		"/api/v1/account/..%2fadmin/me",
		"/api/v1/account/..%2Fadmin%2Fme",
		"/api/v1/account/%2e%2e%2fadmin/me",
		"/api/v1/account/..%5cadmin/me",
		"/oauth2/..%2fapi/v1/admin/me",
		"/.well-known/..%2fapi%2fv1%2fadmin%2fme",
		"//api/v1/admin/me",
		"/api/v1/administrators",
	} {
		if w := do(h, http.MethodGet, path, nil); w.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, w.Code)
		}
	}
}

// do sends a request through the handler and returns the response.
func do(r http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
		wantBody map[string]any
		// wantType is the answer's media type, when it says.
		wantType string
	}{
		{
			name: "health check", method: http.MethodGet, path: "/healthz",
			wantCode: http.StatusOK, wantBody: map[string]any{"status": "ok"},
		},
		{
			name: "unknown path", method: http.MethodGet, path: "/nope",
			wantCode: http.StatusNotFound, wantType: "application/problem+json",
			wantBody: map[string]any{"code": "not_found", "detail": "There is nothing here.", "title": "Not Found", "status": float64(404), "type": "/problems/not_found"},
		},
		{
			name: "unknown path under the api group", method: http.MethodGet, path: "/api/v1/nope",
			wantCode: http.StatusNotFound, wantType: "application/problem+json",
			wantBody: map[string]any{"code": "not_found", "detail": "There is nothing here.", "title": "Not Found", "status": float64(404), "type": "/problems/not_found"},
		},
	}

	r := testEngine()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(r, tt.method, tt.path, nil)

			if w.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d (body: %s)", w.Code, tt.wantCode, w.Body)
			}

			if tt.wantType != "" && !strings.HasPrefix(w.Header().Get("Content-Type"), tt.wantType) {
				t.Errorf("Content-Type = %q, want %s", w.Header().Get("Content-Type"), tt.wantType)
			}
			var got map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("body is not JSON: %s", w.Body)
			}
			for key, want := range tt.wantBody {
				if got[key] != want {
					t.Errorf("body[%q] = %v, want %v", key, got[key], want)
				}
			}
		})
	}
}

// The matrix of who may call the API lives with the middleware, in
// cors/cors_test.go. What matters here is that the engine actually
// mounts it: a server that forgot to would pass every test over there.
func TestEngineAppliesCORS(t *testing.T) {
	r := testEngine()

	w := do(r, http.MethodOptions, "/oauth2/token", map[string]string{"Origin": "https://spa.example.com"})
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("a preflight to the token endpoint: Access-Control-Allow-Origin = %q, want *", got)
	}

	w = do(r, http.MethodGet, "/healthz", map[string]string{"Origin": "http://localhost:5173"})
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want it unset", got)
	}
}

// A caller cannot choose the address it is recorded under: with no proxy
// trusted, X-Forwarded-For is ignored.
func TestForwardedForIsNotTrustedByDefault(t *testing.T) {
	r := testEngine()

	var seen string
	r.GET("/ip", func(c *gin.Context) { seen = c.ClientIP() })

	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "203.0.113.7:4000"
	req.Header.Set("X-Forwarded-For", "10.0.0.1")
	r.ServeHTTP(httptest.NewRecorder(), req)

	if seen != "203.0.113.7" {
		t.Errorf("ClientIP() = %q, want the connection's own address", seen)
	}
}

func TestNewRefusesABadTrustedProxy(t *testing.T) {
	cfg := config.Config{TrustedProxies: []string{"not an address"}}

	if _, err := newPublic(cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), &services.Provider{}, nil); err == nil {
		t.Error("New() accepted a trusted proxy that is not an address")
	}
}
