package main

import (
	"context"
	"crypto"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
)

// resourceServer checks the access tokens sent to this app's API. It trusts
// nothing about the caller but a token it verified itself: not the network
// the request came from, not a user id in the request.
type resourceServer struct {
	verifier *oidc.IDTokenVerifier
	scope    string
	kv       kv
	// baseURL is where clients reach this API, which a DPoP proof's htu
	// names: taken from configuration, never from a Host header a proxy or
	// client could set.
	baseURL *url.URL
}

// accessClaims are what the API reads from a verified token.
type accessClaims struct {
	Subject      string `json:"sub"`
	Scope        string `json:"scope"`
	ClientID     string `json:"client_id"`
	NotBefore    *int64 `json:"nbf"`
	Confirmation *struct {
		JKT string `json:"jkt"`
	} `json:"cnf"`
}

// dpopAlgorithms are the proof signatures accepted (RFC 9449 §4.2: asymmetric only).
var dpopAlgorithms = []jose.SignatureAlgorithm{jose.ES256, jose.RS256, jose.PS256}

// dpopWindow is how far a proof's iat may be from now, and how long its jti
// is remembered, so no proof is ever taken twice.
const dpopWindow = 60 * time.Second

// refusal is a 401 or 403 with the challenge RFC 6750 and RFC 9449 ask for.
type refusal struct {
	status      int
	scheme      string
	code        string
	description string
}

func (r *refusal) Error() string { return r.description }

func unauthorized(scheme, description string) *refusal {
	return &refusal{status: http.StatusUnauthorized, scheme: scheme, code: "invalid_token", description: description}
}

// require wraps a handler so it runs only for a valid token carrying the scope.
func (rs *resourceServer) require(next func(http.ResponseWriter, *http.Request, accessClaims)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := rs.authenticate(r)
		var refused *refusal
		if errors.As(err, &refused) {
			w.Header().Set("WWW-Authenticate", fmt.Sprintf(`%s error=%q, error_description=%q`, refused.scheme, refused.code, refused.description))
			if refused.scheme == "DPoP" {
				// RFC 9449 §7.1: say which proof algorithms are taken.
				w.Header().Set("WWW-Authenticate", fmt.Sprintf(`DPoP algs="ES256 RS256 PS256", error=%q, error_description=%q`, refused.code, refused.description))
			}
			writeJSON(w, refused.status, map[string]string{"error": refused.code, "error_description": refused.description})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error"})
			return
		}
		next(w, r, claims)
	}
}

func (rs *resourceServer) authenticate(r *http.Request) (accessClaims, error) {
	var claims accessClaims
	scheme, raw, found := strings.Cut(r.Header.Get("Authorization"), " ")
	raw = strings.TrimSpace(raw)
	if !found || raw == "" || !(strings.EqualFold(scheme, "Bearer") || strings.EqualFold(scheme, "DPoP")) {
		return claims, unauthorized("Bearer", "an access token is required")
	}
	dpop := strings.EqualFold(scheme, "DPoP")
	challenge := "Bearer"
	if dpop {
		challenge = "DPoP"
	}

	// An RFC 9068 access token: an ID token (typ JWT) is never one.
	if headerTyp(raw) != "at+jwt" {
		return claims, unauthorized(challenge, "not an access token")
	}
	// Signature (with the provider's keys, refetched only for a kid it has
	// not seen), issuer, audience = this API, expiry.
	token, err := rs.verifier.Verify(r.Context(), raw)
	if err != nil || token.Claims(&claims) != nil {
		return claims, unauthorized(challenge, "the access token is not valid")
	}
	if claims.NotBefore != nil && time.Now().Add(time.Minute).Unix() < *claims.NotBefore {
		return claims, unauthorized(challenge, "the access token is not valid yet")
	}
	if claims.Subject == "" {
		return claims, unauthorized(challenge, "the access token names nobody")
	}

	bound := claims.Confirmation != nil && claims.Confirmation.JKT != ""
	switch {
	case bound && !dpop:
		// A token bound to a key is useless without the key: taken as a
		// bearer token, the binding would mean nothing.
		return claims, unauthorized("DPoP", "this access token is bound to a key: send it as DPoP, with a proof")
	case !bound && dpop:
		return claims, unauthorized("DPoP", "this access token is not bound to a key: send it as Bearer")
	case bound:
		if err := rs.checkProof(r.Context(), r, raw, claims.Confirmation.JKT); err != nil {
			return claims, err
		}
	}

	if !slices.Contains(strings.Fields(claims.Scope), rs.scope) {
		return claims, &refusal{status: http.StatusForbidden, scheme: challenge, code: "insufficient_scope",
			description: "the access token lacks " + rs.scope}
	}
	return claims, nil
}

type proofClaims struct {
	JTI    string `json:"jti"`
	Method string `json:"htm"`
	Target string `json:"htu"`
	Issued int64  `json:"iat"`
	ATH    string `json:"ath"`
}

// checkProof verifies the request's DPoP proof (RFC 9449 §4.3, §7.1) for a
// token bound to the key with thumbprint jkt.
func (rs *resourceServer) checkProof(ctx context.Context, r *http.Request, accessToken, jkt string) error {
	refuse := func(why string) error {
		return &refusal{status: http.StatusUnauthorized, scheme: "DPoP", code: "invalid_dpop_proof", description: why}
	}

	proofs := r.Header.Values("DPoP")
	if len(proofs) != 1 {
		return refuse("send exactly one DPoP proof")
	}
	signed, err := jose.ParseSignedCompact(proofs[0], dpopAlgorithms)
	if err != nil || len(signed.Signatures) != 1 {
		return refuse("the DPoP proof is not a JWS signed with ES256, RS256 or PS256")
	}
	header := signed.Signatures[0].Protected
	if typ, _ := header.ExtraHeaders["typ"].(string); typ != "dpop+jwt" {
		return refuse("the DPoP proof's typ must be dpop+jwt")
	}
	key := header.JSONWebKey
	if key == nil || !key.IsPublic() || !key.Valid() {
		return refuse("the DPoP proof must carry the public key it is signed with, and nothing private")
	}
	payload, err := signed.Verify(key.Key)
	if err != nil {
		return refuse("the DPoP proof's signature does not verify")
	}
	var proof proofClaims
	if err := json.Unmarshal(payload, &proof); err != nil {
		return refuse("the DPoP proof's claims are not readable")
	}

	thumbprint, err := key.Thumbprint(crypto.SHA256)
	if err != nil || base64.RawURLEncoding.EncodeToString(thumbprint) != jkt {
		return refuse("the DPoP proof is from another key than the token is bound to")
	}
	digest := sha256.Sum256([]byte(accessToken))
	if proof.ATH != base64.RawURLEncoding.EncodeToString(digest[:]) {
		return refuse("the DPoP proof is for another access token")
	}
	if proof.Method != r.Method {
		return refuse("the DPoP proof is for another method")
	}
	if !sameTarget(proof.Target, rs.baseURL, r.URL.Path) {
		return refuse("the DPoP proof is for another address")
	}
	issued := time.Unix(proof.Issued, 0)
	if proof.Issued == 0 || time.Since(issued).Abs() > dpopWindow {
		return refuse("the DPoP proof is too old, or from the future")
	}
	if proof.JTI == "" || len(proof.JTI) > 256 {
		return refuse("the DPoP proof needs a jti")
	}
	// Each proof once, across every instance: the first to record it wins.
	first, err := rs.kv.SetNX(ctx, "go-app:dpop:"+jkt+":"+proof.JTI, []byte{1}, 2*dpopWindow)
	if err != nil {
		return err
	}
	if !first {
		return refuse("the DPoP proof has been used before")
	}
	return nil
}

// sameTarget compares a proof's htu with the address this API is reached at,
// without query or fragment (RFC 9449 §4.3): scheme and host case-blind,
// the path exact.
func sameTarget(claimed string, base *url.URL, path string) bool {
	u, err := url.Parse(claimed)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Scheme, base.Scheme) && strings.EqualFold(u.Host, base.Host) &&
		u.Path == strings.TrimRight(base.Path, "/")+path
}

// headerTyp is the token's header typ, read before anything is trusted.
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
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
