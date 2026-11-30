package main

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"golang.org/x/oauth2"
)

const (
	testIssuer   = "https://id.example.com"
	testAudience = "https://orders.example.com"
)

func testSessions(t *testing.T) *sessions {
	t.Helper()
	seal, err := newSealer(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	return &sessions{kv: newMemoryKV(), sealer: seal}
}

// A sign-in's transaction is taken once: the same callback again, a replay,
// finds nothing.
func TestATransactionIsConsumedOnce(t *testing.T) {
	ctx := context.Background()
	s := testSessions(t)
	id, err := s.begin(ctx, transaction{State: "s", Nonce: "n", Verifier: "v", Created: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.consume(ctx, id)
	if err != nil || tx.State != "s" || tx.Verifier != "v" {
		t.Fatalf("first consume = %+v, %v", tx, err)
	}
	if _, err := s.consume(ctx, id); !errors.Is(err, errMissing) {
		t.Errorf("second consume = %v, want errMissing", err)
	}
	if _, err := s.consume(ctx, ""); !errors.Is(err, errMissing) {
		t.Errorf("consume without a cookie = %v, want errMissing", err)
	}
}

// Two sign-ins at once keep their own state, nonce and verifier.
func TestSimultaneousSignInsDoNotMix(t *testing.T) {
	ctx := context.Background()
	s := testSessions(t)
	a, _ := s.begin(ctx, transaction{State: "a", Created: time.Now()})
	b, _ := s.begin(ctx, transaction{State: "b", Created: time.Now()})
	txB, _ := s.consume(ctx, b)
	txA, _ := s.consume(ctx, a)
	if txA.State != "a" || txB.State != "b" {
		t.Errorf("states = %q, %q; want a, b", txA.State, txB.State)
	}
}

// A sealed value opens only under the name it was sealed for, and not at all
// once altered.
func TestASealedValueIsBoundToItsKey(t *testing.T) {
	s := testSessions(t)
	sealed, err := s.sealer.seal(sessionKey("one"), session{AccessToken: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	var into session
	if err := s.sealer.open(sessionKey("one"), sealed, &into); err != nil || into.AccessToken != "secret" {
		t.Fatalf("open = %v, %+v", err, into)
	}
	if err := s.sealer.open(sessionKey("two"), sealed, &into); err == nil {
		t.Error("a value moved to another session opened")
	}
	sealed[len(sealed)-1] ^= 1
	if err := s.sealer.open(sessionKey("one"), sealed, &into); err == nil {
		t.Error("an altered value opened")
	}
}

// A session ends after its absolute lifetime, however recently it was used,
// and a signed-in person always gets a new session id.
func TestSessionLifetimes(t *testing.T) {
	ctx := context.Background()
	s := testSessions(t)
	first, _ := s.create(ctx, session{Subject: "ada"})
	second, _ := s.create(ctx, session{Subject: "ada"})
	if first == second {
		t.Fatal("two sign-ins got the same session id")
	}

	old := session{Subject: "ada", Created: time.Now().Add(-absoluteLifetime - time.Minute)}
	sealed, _ := s.sealer.seal(sessionKey("old"), old)
	_ = s.kv.Set(ctx, sessionKey("old"), sealed, time.Hour)
	if _, ok, _ := s.load(ctx, "old"); ok {
		t.Error("a session past its absolute lifetime loaded")
	}

	_ = s.end(ctx, first)
	if _, ok, _ := s.load(ctx, first); ok {
		t.Error("an ended session loaded")
	}
}

// Ten requests needing a fresh token at once spend the refresh token once:
// the others wait and read what the first saved, so the provider never sees
// the old refresh token twice (which it would take as a stolen one).
func TestConcurrentRefreshesSpendTheTokenOnce(t *testing.T) {
	var refreshes atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if r.Form.Get("refresh_token") != "first" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
		refreshes.Add(1)
		time.Sleep(50 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "renewed", "refresh_token": "second", "token_type": "Bearer", "expires_in": 600,
		})
	}))
	defer provider.Close()

	ctx := context.Background()
	s := testSessions(t)
	s.oauth = &oauth2.Config{ClientID: "c", ClientSecret: "s", Endpoint: oauth2.Endpoint{TokenURL: provider.URL, AuthStyle: oauth2.AuthStyleInHeader}}
	id, _ := s.create(ctx, session{Subject: "ada", AccessToken: "stale", RefreshToken: "first", Expiry: time.Now()})

	var wg sync.WaitGroup
	tokens := make([]string, 10)
	for i := range tokens {
		wg.Add(1)
		go func() {
			defer wg.Done()
			one, err := s.fresh(ctx, id)
			if err != nil {
				t.Errorf("fresh = %v", err)
				return
			}
			tokens[i] = one.AccessToken
		}()
	}
	wg.Wait()

	if got := refreshes.Load(); got != 1 {
		t.Errorf("the refresh token was spent %d times, want once", got)
	}
	for _, token := range tokens {
		if token != "renewed" {
			t.Errorf("a request got %q, want the renewed token", token)
		}
	}
	if one, _, _ := s.load(ctx, id); one.RefreshToken != "second" {
		t.Errorf("stored refresh token = %q, want the rotated one", one.RefreshToken)
	}
}

// The API's answer to every kind of request it may be sent.
func TestTheAPIChecksEveryToken(t *testing.T) {
	signing, _ := rsa.GenerateKey(rand.Reader, 2048)
	rs := &resourceServer{
		verifier: oidc.NewVerifier(testIssuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{&signing.PublicKey}},
			&oidc.Config{ClientID: testAudience, SupportedSigningAlgs: []string{oidc.RS256}}),
		scope:   "orders:read",
		kv:      newMemoryKV(),
		baseURL: &url.URL{Scheme: "https", Host: "orders.example.com"},
	}
	holder, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	stranger, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	jkt := thumbprint(t, &holder.PublicKey)

	claims := func(change func(map[string]any)) map[string]any {
		c := map[string]any{
			"iss": testIssuer, "aud": testAudience, "sub": "ada", "client_id": "app",
			"scope": "orders:read", "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(),
		}
		if change != nil {
			change(c)
		}
		return c
	}
	plain := sign(t, signing, "at+jwt", claims(nil))
	bound := sign(t, signing, "at+jwt", claims(func(c map[string]any) { c["cnf"] = map[string]any{"jkt": jkt} }))
	target := "https://orders.example.com/api/orders"
	replayed := proof(t, holder, false, "GET", target, bound)

	tests := []struct {
		name          string
		authorization string
		proof         string
		want          int
	}{
		{"no token", "", "", 401},
		{"a bearer token", "Bearer " + plain, "", 200},
		{"an ID token", "Bearer " + sign(t, signing, "JWT", claims(nil)), "", 401},
		{"another API's token", "Bearer " + sign(t, signing, "at+jwt", claims(func(c map[string]any) { c["aud"] = "https://other.example.com" })), "", 401},
		{"an expired token", "Bearer " + sign(t, signing, "at+jwt", claims(func(c map[string]any) { c["exp"] = time.Now().Add(-time.Minute).Unix() })), "", 401},
		{"a token not valid yet", "Bearer " + sign(t, signing, "at+jwt", claims(func(c map[string]any) { c["nbf"] = time.Now().Add(time.Hour).Unix() })), "", 401},
		{"another issuer's token", "Bearer " + sign(t, signing, "at+jwt", claims(func(c map[string]any) { c["iss"] = "https://evil.example.com" })), "", 401},
		{"a token without the scope", "Bearer " + sign(t, signing, "at+jwt", claims(func(c map[string]any) { c["scope"] = "orders:write" })), "", 403},
		{"a forged token", "Bearer " + plain[:len(plain)-4] + "AAAA", "", 401},
		{"a bound token as bearer", "Bearer " + bound, "", 401},
		{"a bound token without a proof", "DPoP " + bound, "", 401},
		{"a bound token with its proof", "DPoP " + bound, replayed, 200},
		{"the same proof again", "DPoP " + bound, replayed, 401},
		{"a proof from another key", "DPoP " + bound, proof(t, stranger, false, "GET", target, bound), 401},
		{"a proof for another address", "DPoP " + bound, proof(t, holder, false, "GET", "https://orders.example.com/api/other", bound), 401},
		{"a proof for another method", "DPoP " + bound, proof(t, holder, false, "POST", target, bound), 401},
		{"a proof for another token", "DPoP " + bound, proof(t, holder, false, "GET", target, plain), 401},
		{"a proof carrying its private key", "DPoP " + bound, proof(t, holder, true, "GET", target, bound), 401},
		{"an unbound token as DPoP", "DPoP " + plain, proof(t, holder, false, "GET", target, plain), 401},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/orders", nil)
			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}
			if tt.proof != "" {
				req.Header.Set("DPoP", tt.proof)
			}
			w := httptest.NewRecorder()
			rs.require(func(w http.ResponseWriter, _ *http.Request, _ accessClaims) { w.WriteHeader(200) })(w, req)
			if w.Code != tt.want {
				t.Errorf("status = %d (%s), want %d", w.Code, w.Body.String(), tt.want)
			}
			if w.Code == 401 && w.Header().Get("WWW-Authenticate") == "" {
				t.Error("a 401 without a WWW-Authenticate challenge")
			}
		})
	}
}

func sign(t *testing.T, key *rsa.PrivateKey, typ string, claims map[string]any) string {
	t.Helper()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType(jose.ContentType(typ)))
	if err != nil {
		t.Fatal(err)
	}
	token, err := jwt.Signed(signer).Claims(claims).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// proof is a DPoP proof made with key, carrying its public half (or, to test
// a refusal, the private one).
func proof(t *testing.T, key *ecdsa.PrivateKey, private bool, method, target, accessToken string) string {
	t.Helper()
	options := (&jose.SignerOptions{}).WithType("dpop+jwt")
	if private {
		options = options.WithHeader("jwk", jose.JSONWebKey{Key: key})
	} else {
		options.EmbedJWK = true
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.ES256, Key: key}, options)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(accessToken))
	token, err := jwt.Signed(signer).Claims(map[string]any{
		"jti": random(), "htm": method, "htu": target, "iat": time.Now().Unix(),
		"ath": base64.RawURLEncoding.EncodeToString(digest[:]),
	}).Serialize()
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func thumbprint(t *testing.T, key *ecdsa.PublicKey) string {
	t.Helper()
	sum, err := (&jose.JSONWebKey{Key: key}).Thumbprint(crypto.SHA256)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(sum)
}
