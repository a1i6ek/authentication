package applications

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/a1i6ek/vard/internal/domain/model"
	"github.com/a1i6ek/vard/internal/infrastructure/store"
	"github.com/a1i6ek/vard/internal/platform/crypto/jose"
	"github.com/a1i6ek/vard/internal/transport/http/query"
)

const targetType = "application"

// maxPageSize caps how many applications one request can ask for. The panel
// asks for every application at once to offer them as choices.
const maxPageSize = 500

// maxURIs caps how many redirect URIs of each kind an application may have.
const maxURIs = 20

// jwkSet is a JWK Set (RFC 7517 §5).
type jwkSet struct {
	Keys []jose.JWK `json:"keys"`
}

// applicationRequest is the body of the create and update endpoints, named
// after RFC 7591 client metadata. Every field may be left out: an update then
// keeps what the application has, and a new one takes its profile's settings
// (model.NewApplication), so creating one needs only a profile, a name and,
// to sign users in, a redirect URI. Profile is read on create only. A
// lifetime of zero takes the default.
type applicationRequest struct {
	Name        *string `json:"name" validate:"omitnil,max=100"`
	Description *string `json:"description" validate:"omitnil,max=255"`
	Profile     string  `json:"profile"`

	LogoURL    *string `json:"logo_url" validate:"omitnil,max=512"`
	WebsiteURL *string `json:"website_url" validate:"omitnil,max=512"`
	PrivacyURL *string `json:"privacy_url" validate:"omitnil,max=512"`
	TermsURL   *string `json:"terms_url" validate:"omitnil,max=512"`

	// TokenAuthMethod must be one the profile allows (Profile.AuthMethods).
	TokenAuthMethod        *string   `json:"token_auth_method"`
	GrantTypes             *[]string `json:"grant_types"`
	RedirectURIs           *[]string `json:"redirect_uris" validate:"omitnil,dive,max=512"`
	PostLogoutRedirectURIs *[]string `json:"post_logout_redirect_uris" validate:"omitnil,dive,max=512"`
	AllowedOrigins         *[]string `json:"allowed_origins" validate:"omitnil,max=20,dive,max=256"`
	BackchannelLogoutURI   *string   `json:"backchannel_logout_uri" validate:"omitnil,max=512"`
	// A private_key_jwt client's public keys, as a JWK Set, or the address
	// it publishes them at. Giving one clears the other.
	JWKS                     *jwkSet `json:"jwks"`
	JWKSURI                  *string `json:"jwks_uri" validate:"omitnil,max=512"`
	IDTokenSignedResponseAlg *string `json:"id_token_signed_response_alg"`
	// DPoPBoundAccessTokens: an SPA, a mobile app and a strict machine
	// always have it.
	DPoPBoundAccessTokens *bool `json:"dpop_bound_access_tokens"`
	// AllowDevelopmentRedirects lets a native app register exp:// addresses.
	AllowDevelopmentRedirects *bool               `json:"allow_development_redirects"`
	IOSAppIDs                 *[]string           `json:"ios_app_ids" validate:"omitnil,dive,max=255"`
	AndroidApps               *[]model.AndroidApp `json:"android_apps"`
	Scopes                    *[]string           `json:"scopes"`
	RequirePushedRequests     *bool               `json:"require_pushed_authorization_requests"`

	AccessTokenLifetime  *int `json:"access_token_lifetime"`
	IDTokenLifetime      *int `json:"id_token_lifetime"`
	RefreshTokenLifetime *int `json:"refresh_token_lifetime"`
	// RefreshTokenIdleLifetime: zero takes the default, or the absolute
	// lifetime when that is shorter.
	RefreshTokenIdleLifetime *int `json:"refresh_token_idle_lifetime"`

	AssertRoles           *bool `json:"assert_roles"`
	RequireRoleAssignment *bool `json:"require_role_assignment"`
	IsEnabled             *bool `json:"is_enabled"`
	AllowRegistration     *bool `json:"allow_registration"`

	// LoginFlowID: "" returns to the default flow, omitted keeps the current
	// one.
	LoginFlowID *string `json:"login_flow_id"`
}

// trimmed is a sent string without the spaces around it, or keep when the
// field was left out.
func trimmed(sent *string, keep string) string {
	if sent == nil {
		return keep
	}
	return strings.TrimSpace(*sent)
}

// lifetime is a sent lifetime, the default for zero, or keep when left out.
func lifetime(sent *int, fallback, keep int) int {
	switch {
	case sent == nil:
		return keep
	case *sent == 0:
		return fallback
	}
	return *sent
}

func list(sent *[]string, keep []string) []string {
	if sent == nil {
		return keep
	}
	return *sent
}

// authorizeRequest is the body of the endpoint that authorises an application
// for an API: the ids of the API's scopes it may ask for.
type authorizeRequest struct {
	Scopes []uuid.UUID `json:"scopes"`
}

// previewRequest is a token request to evaluate: the user (nil for the
// application itself), the API and the scope parameter.
type previewRequest struct {
	UserID   *uuid.UUID `json:"user_id"`
	Audience string     `json:"audience"`
	Scope    string     `json:"scope"`
}

func listQuery(c *gin.Context) store.ApplicationQuery {
	q := store.ApplicationQuery{
		Search:  c.Query("search"),
		Limit:   query.Int(c, "limit", 50, maxPageSize),
		Offset:  query.Int(c, "offset", 0, query.MaxOffset),
		Enabled: query.Bool(c, "enabled"),
	}

	if kind := model.Profile(c.Query("profile")); kind.Valid() {
		q.Profile = kind
	}

	return q
}

// rotateRequest is the body of a secret rotation: how long, in seconds, the
// secret it replaces keeps working beside the new one.
type rotateRequest struct {
	OverlapSeconds int `json:"overlap_seconds"`
}

func (r rotateRequest) overlap() (time.Duration, error) {
	overlap := time.Duration(r.OverlapSeconds) * time.Second
	if overlap < 0 || overlap > model.MaxSecretOverlap {
		return 0, overlapInvalid.With("max", int(model.MaxSecretOverlap.Hours()/24))
	}
	return overlap, nil
}
