package applications

import (
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/a1i6ek/authentication/internal/http/respond"
	"github.com/a1i6ek/authentication/internal/http/validate"
	"github.com/a1i6ek/authentication/internal/model"
)

var (
	profileFixed           = respond.Define(http.StatusBadRequest, "application_profile_fixed", respond.Admin)
	noSecret               = respond.Define(http.StatusBadRequest, "application_no_secret", respond.Admin)
	foreignScope           = respond.Define(http.StatusBadRequest, "application_api_scope_foreign", respond.Admin)
	previewUserUnknown     = respond.Define(http.StatusBadRequest, "token_preview_user_unknown", respond.Admin)
	previewAudienceUnknown = respond.Define(http.StatusBadRequest, "token_preview_audience_unknown", respond.Admin)
	tooManyURIs            = respond.Define(http.StatusBadRequest, "application_too_many_uris", respond.Admin)
	profileInvalid         = respond.Define(http.StatusBadRequest, "application_profile_invalid", respond.Admin)
	overlapInvalid         = respond.Define(http.StatusBadRequest, "application_secret_overlap_invalid", respond.Admin)
	loginFlowUnknown       = respond.Define(http.StatusBadRequest, "application_login_flow_unknown", respond.Admin)
	noPreviousSecret       = respond.Define(http.StatusConflict, "application_no_previous_secret", respond.Admin)
	authMethodInvalid      = respond.Define(http.StatusBadRequest, "application_auth_method_invalid", respond.Admin)
)

func (r *applicationRequest) applyTo(app *model.Application, creating bool) error {
	r.Profile = strings.TrimSpace(r.Profile)

	if err := validate.Struct(r); err != nil {
		return err
	}

	if creating && !model.Profile(r.Profile).Valid() {
		return profileInvalid.With()
	}

	app.Name = trimmed(r.Name, app.Name)
	if app.Name == "" {
		return respond.Invalid("name is required.")
	}
	app.Description = trimmed(r.Description, app.Description)
	app.LogoURL = trimmed(r.LogoURL, app.LogoURL)
	app.WebsiteURL = trimmed(r.WebsiteURL, app.WebsiteURL)
	app.PrivacyURL = trimmed(r.PrivacyURL, app.PrivacyURL)
	app.TermsURL = trimmed(r.TermsURL, app.TermsURL)

	// A method the profile does not allow is refused, never changed into one
	// it does: a public client sent a secret method would otherwise lose it
	// without a word.
	if r.TokenAuthMethod != nil && strings.TrimSpace(*r.TokenAuthMethod) != "" {
		method := model.AuthMethod(strings.TrimSpace(*r.TokenAuthMethod))
		if !slices.Contains(app.Profile.AuthMethods(), method) {
			return authMethodInvalid.With()
		}
		app.TokenAuthMethod = method
	}

	app.GrantTypes = list(r.GrantTypes, app.GrantTypes)
	app.RedirectURIs = list(r.RedirectURIs, app.RedirectURIs)
	app.PostLogoutRedirectURIs = list(r.PostLogoutRedirectURIs, app.PostLogoutRedirectURIs)
	if len(app.RedirectURIs) > maxURIs || len(app.PostLogoutRedirectURIs) > maxURIs {
		return tooManyURIs.With("max", maxURIs)
	}
	app.AllowedOrigins = list(r.AllowedOrigins, app.AllowedOrigins)
	app.Scopes = list(r.Scopes, app.Scopes)
	app.IOSAppIDs = list(r.IOSAppIDs, app.IOSAppIDs)
	if r.AndroidApps != nil {
		app.AndroidApps = *r.AndroidApps
	}
	app.BackchannelLogoutURI = trimmed(r.BackchannelLogoutURI, app.BackchannelLogoutURI)

	if r.JWKS != nil {
		app.JWKS = r.JWKS.Keys
		if len(app.JWKS) > 0 && r.JWKSURI == nil {
			app.JWKSURI = ""
		}
	}
	if r.JWKSURI != nil {
		app.JWKSURI = strings.TrimSpace(*r.JWKSURI)
		if app.JWKSURI != "" && r.JWKS == nil {
			app.JWKS = nil
		}
	}

	// A new client that brings keys and names no method signs with its keys
	// (ADR 0015): its keys are not dropped for the secret it would otherwise
	// start with.
	noMethod := r.TokenAuthMethod == nil || strings.TrimSpace(*r.TokenAuthMethod) == ""
	if creating && noMethod && (len(app.JWKS) > 0 || app.JWKSURI != "") &&
		slices.Contains(app.Profile.AuthMethods(), model.AuthPrivateKeyJWT) {
		app.TokenAuthMethod = model.AuthPrivateKeyJWT
	}

	app.IDTokenSigningAlg = trimmed(r.IDTokenSignedResponseAlg, app.IDTokenSigningAlg)
	app.AllowDevelopmentRedirects = validate.Flag(r.AllowDevelopmentRedirects, app.AllowDevelopmentRedirects)
	app.RequirePushedRequests = validate.Flag(r.RequirePushedRequests, app.RequirePushedRequests)
	app.AccessTokenLifetime = lifetime(r.AccessTokenLifetime, model.DefaultAccessTokenLifetime, app.AccessTokenLifetime)
	app.IDTokenLifetime = lifetime(r.IDTokenLifetime, model.DefaultIDTokenLifetime, app.IDTokenLifetime)
	app.RefreshTokenLifetime = lifetime(r.RefreshTokenLifetime, model.DefaultRefreshTokenLifetime, app.RefreshTokenLifetime)
	app.RefreshTokenIdleLifetime = lifetime(r.RefreshTokenIdleLifetime,
		min(model.DefaultRefreshTokenIdleLifetime, app.RefreshTokenLifetime), app.RefreshTokenIdleLifetime)
	app.AssertRoles = validate.Flag(r.AssertRoles, app.AssertRoles)
	app.RequireRoleAssignment = validate.Flag(r.RequireRoleAssignment, app.RequireRoleAssignment)
	app.IsEnabled = validate.Flag(r.IsEnabled, app.IsEnabled)
	app.AllowRegistration = validate.Flag(r.AllowRegistration, app.AllowRegistration)

	if r.LoginFlowID != nil {
		flow, err := flowID(*r.LoginFlowID)
		if err != nil {
			return err
		}

		app.LoginFlowID = flow
	}

	// The whole application, as it would be saved, is held to its profile.
	app.Normalize()

	if err := app.Validate(); err != nil {
		return respond.Invalid(err.Error())
	}

	return nil
}

func flowID(sent string) (*uuid.UUID, error) {
	trimmed := strings.TrimSpace(sent)
	if trimmed == "" {
		return nil, nil
	}

	id, err := uuid.Parse(trimmed)
	if err != nil {
		return nil, loginFlowUnknown.With()
	}

	return &id, nil
}
