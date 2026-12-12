package federation

import (
	"context"
	"errors"
	"time"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/signin"
	"github.com/a1i6ek/id/internal/store"
)

// The account a social sign-in lands on: the one already linked to the
// identity, one with the same verified address or number, or a new one where
// the flow allows it, with whichever of those the provider proved, or
// neither.

func (s *Service) signInWithIdentity(
	ctx context.Context,
	provider *model.SocialProvider,
	who *socialIdentity,
	request string,
	client authreq.Client,
) (*signin.SignInResult, error) {
	now := s.now()

	flow, err := s.signin.FlowFor(ctx, request)
	if err != nil {
		return nil, err
	}

	// Closed means closed before any account is made, identity linked or role
	// synced — StartSession would refuse at the end, but only after those.
	if !flow.AllowSignIn {
		return nil, authreq.ErrSignInClosed
	}

	identity, err := s.store.SocialIdentity(ctx, provider.ID, who.Subject)
	switch {
	case err == nil:
		user, err := s.store.User(ctx, identity.UserID)
		if err != nil {
			return nil, err
		}
		// The account's own address decides SSO enforcement, not the
		// provider's.
		if err := s.socialSSORequired(ctx, user.Email); err != nil {
			return nil, err
		}
		if !user.CanSignIn() {
			s.authreq.Record(ctx, user, user.Identifier(), "user.login_blocked", client, map[string]any{
				"reason": user.Refusal(), "provider": provider.Name,
			})
			return nil, authreq.CannotSignIn(user, authreq.ErrInvalidCredentials)
		}

		if err := s.store.MarkIdentityUsed(ctx, identity, who.Email, now); err != nil {
			return nil, err
		}

		return s.startSocialSession(ctx, user, provider, flow, request, client)
	case !errors.Is(err, store.ErrNotFound):
		return nil, err
	}

	if who.Email != "" {
		if err := s.socialSSORequired(ctx, who.Email); err != nil {
			return nil, err
		}
	}

	user, err := s.socialAccountFor(ctx, provider, who)
	if err != nil {
		return nil, err
	}
	if user != nil {
		if !user.CanSignIn() {
			return nil, authreq.CannotSignIn(user, authreq.ErrInvalidCredentials)
		}

		if err := s.connectIdentity(ctx, user, provider, who, now); err != nil {
			return nil, err
		}
		s.authreq.Record(ctx, user, user.Identifier(), "user.identity_connected", client, map[string]any{
			"provider": provider.Name,
		})

		return s.startSocialSession(ctx, user, provider, flow, request, client)
	}

	if !provider.AllowRegistration || !flow.AllowRegistration {
		return nil, authreq.ErrSocialRegistrationClosed
	}
	if err := s.socialRegistrationAllowed(ctx, request); err != nil {
		return nil, err
	}

	// Only what the provider proved goes on a new account: an address or
	// number it did not prove may be somebody else's, held before they
	// arrive. Unproved, it stays on the connection alone. With neither
	// proved, the account signs in through this provider alone
	// (model.User.SignsInOnlyThroughProviders), as Telegram and VK often
	// leave it.
	email, phone := "", ""
	if who.EmailVerified {
		email = who.Email
	}
	if who.PhoneVerified {
		phone = who.Phone
	}

	user = &model.User{
		Email:           email,
		IsEmailVerified: email != "",
		Phone:           phone,
		IsPhoneVerified: phone != "",
		FirstName:       model.Truncate(who.FirstName, 100),
		LastName:        model.Truncate(who.LastName, 100),
		IsActive:        true,
		Data:            map[string]any{},
	}

	roles, err := s.store.DefaultUserRoles(ctx)
	if err != nil {
		return nil, err
	}
	user.Roles = roles

	// Taken meanwhile, by somebody this sign-in did not find above.
	if err := s.store.CreateUser(ctx, user); errors.Is(err, store.ErrDuplicate) {
		return nil, authreq.ErrSocialLinkRefused
	} else if err != nil {
		return nil, err
	}

	if err := s.connectIdentity(ctx, user, provider, who, now); err != nil {
		return nil, err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.registered", client, map[string]any{"provider": provider.Name})

	return s.startSocialSession(ctx, user, provider, flow, request, client)
}

// socialAccountFor is the existing account a first sign-in through a
// provider takes over: the one with its address, or its number, or nil for
// none. Each link needs the provider to have proved the address or number,
// the administrator to allow linking by it, and the account to have proved
// it too; otherwise whoever registered it first, unproved, would keep a way
// in to the person's account. A match that cannot be linked is refused
// rather than made a second account beside, and so is an address and a
// number naming two different accounts.
func (s *Service) socialAccountFor(ctx context.Context, provider *model.SocialProvider, who *socialIdentity) (*model.User, error) {
	byEmail, err := s.socialAccountBy(ctx, who.Email, s.store.UserByEmail)
	if err != nil {
		return nil, err
	}
	byPhone, err := s.socialAccountBy(ctx, who.Phone, s.store.UserByPhone)
	if err != nil {
		return nil, err
	}

	switch {
	case byEmail != nil && byPhone != nil && byEmail.ID != byPhone.ID:
		return nil, authreq.ErrSocialLinkRefused
	case byEmail != nil:
		if !who.EmailVerified || !provider.LinksByAddress() || !byEmail.IsEmailVerified {
			return nil, authreq.ErrSocialLinkRefused
		}
		return byEmail, nil
	case byPhone != nil:
		if !who.PhoneVerified || !provider.LinksByPhone() || !byPhone.IsPhoneVerified {
			return nil, authreq.ErrSocialLinkRefused
		}
		return byPhone, nil
	}

	return nil, nil
}

func (s *Service) socialAccountBy(
	ctx context.Context,
	value string,
	find func(context.Context, string) (*model.User, error),
) (*model.User, error) {
	if value == "" {
		return nil, nil
	}

	user, err := find(ctx, value)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}

	return user, err
}

func (s *Service) socialSSORequired(ctx context.Context, email string) error {
	err := s.signin.SSORequiredFor(ctx, email)

	if _, ok := errors.AsType[*signin.SSORequired](err); ok {
		return authreq.ErrSocialSSORequired
	}

	return err
}

func (s *Service) socialRegistrationAllowed(ctx context.Context, request string) error {
	if request == "" {
		return nil
	}

	// The application named decides, so a request that cannot be read makes
	// no account: an expired one is a sign-in to start again, anything else
	// a failure, never a way past a closed registration.
	req, err := s.authreq.Pending(ctx, request)
	switch {
	case errors.Is(err, authreq.ErrRequestExpired):
		return authreq.ErrSocialExpired
	case err != nil:
		return err
	}

	if !req.Application.AllowRegistration || !req.Application.IsEnabled {
		return authreq.ErrSocialRegistrationClosed
	}

	return nil
}

func (s *Service) connectIdentity(
	ctx context.Context,
	user *model.User,
	provider *model.SocialProvider,
	who *socialIdentity,
	now time.Time,
) error {
	identity := &model.SocialIdentity{
		UserID:      user.ID,
		ProviderID:  provider.ID,
		Subject:     who.Subject,
		Email:       who.Email,
		LastLoginAt: &now,
	}

	return s.store.CreateSocialIdentity(ctx, identity)
}

func (s *Service) startSocialSession(
	ctx context.Context,
	user *model.User,
	provider *model.SocialProvider,
	flow *model.LoginFlow,
	request string,
	client authreq.Client,
) (*signin.SignInResult, error) {
	result, err := s.signin.StartSession(ctx, user, flow, request, nil, client, "user.login")
	if err != nil {
		return nil, err
	}

	s.log.Info("a user signed in with a social provider",
		"provider", provider.Slug, "user", user.ID)

	return result, nil
}
