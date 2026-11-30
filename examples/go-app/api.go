package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

// resourceServer checks the access tokens sent to this app's API. It trusts
// nothing about the caller but a token it verified itself: not the network
// the request came from, not a user id in the request.
//
// The provider issues bearer tokens only (ADR 0014): no DPoP proofs are
// asked for or checked. A token naming a key (a cnf claim) is refused, never
// silently taken as a bearer token — the binding would mean nothing.
type resourceServer struct {
	verifier *oidc.IDTokenVerifier
	scope    string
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

// refusal is a 401 or 403 with the challenge RFC 6750 asks for.
type refusal struct {
	status      int
	code        string
	description string
}

func (r *refusal) Error() string { return r.description }

func unauthorized(description string) *refusal {
	return &refusal{status: http.StatusUnauthorized, code: "invalid_token", description: description}
}

// require wraps a handler so it runs only for a valid token carrying the scope.
func (rs *resourceServer) require(next func(http.ResponseWriter, *http.Request, accessClaims)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := rs.authenticate(r)
		var refused *refusal
		if errors.As(err, &refused) {
			w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer error=%q, error_description=%q`, refused.code, refused.description))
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
	if !found || raw == "" || !strings.EqualFold(scheme, "Bearer") {
		return claims, unauthorized("an access token is required")
	}

	// An RFC 9068 access token: an ID token (typ JWT) is never one.
	if headerTyp(raw) != "at+jwt" {
		return claims, unauthorized("not an access token")
	}
	// Signature (with the provider's keys, refetched only for a kid it has
	// not seen), issuer, audience = this API, expiry.
	token, err := rs.verifier.Verify(r.Context(), raw)
	if err != nil || token.Claims(&claims) != nil {
		return claims, unauthorized("the access token is not valid")
	}
	if claims.NotBefore != nil && time.Now().Add(time.Minute).Unix() < *claims.NotBefore {
		return claims, unauthorized("the access token is not valid yet")
	}
	if claims.Subject == "" {
		return claims, unauthorized("the access token names nobody")
	}
	// Bearer tokens only: one bound to a key is never accepted without the
	// key, and this API asks for no proofs — so a bound token is refused.
	if claims.Confirmation != nil && claims.Confirmation.JKT != "" {
		return claims, unauthorized("this access token is bound to a key and cannot be used as a bearer token")
	}

	if !slices.Contains(strings.Fields(claims.Scope), rs.scope) {
		return claims, &refusal{status: http.StatusForbidden, code: "insufficient_scope",
			description: "the access token lacks " + rs.scope}
	}
	return claims, nil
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
