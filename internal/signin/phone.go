package signin

import (
	"context"
	"encoding/hex"
	"errors"
	"slices"
	"time"

	"github.com/a1i6ek/authentication/internal/authreq"
	"github.com/a1i6ek/authentication/internal/model"
	"github.com/a1i6ek/authentication/internal/phone"
	"github.com/a1i6ek/authentication/internal/store"
)

// Signing in with a phone number: the number, the channel the person picks
// (Telegram or WhatsApp, of those set up), then the code sent there. A
// number with an account signs in to it; a new number makes one, where the
// flow takes registrations. Nothing before the code says which: a code is
// sent to any number, and the throttle counts every start the same.
//
// The handle is the real secret, as with an emailed code: the code alone is
// guessable, and works only in the browser that holds the handle.

// PhoneChallenge is a sign-in waiting for the code sent to a number, as the
// page shows it.
type PhoneChallenge struct {
	Handle string `json:"handle"`

	// Phone is masked: enough to recognise one's own number.
	Phone string `json:"phone"`

	// Channel is how the code went; Channels the ways another may be asked
	// for instead.
	Channel  model.PhoneChannel   `json:"channel"`
	Channels []model.PhoneChannel `json:"channels"`

	ExpiresAt    time.Time `json:"expires_at"`
	ResendAfter  int       `json:"resend_after"`
	AttemptsLeft int       `json:"attempts_left"`
}

// PhoneStart is what the page sends to start a phone sign-in.
type PhoneStart struct {
	Request  string
	Phone    string
	Channel  model.PhoneChannel
	Remember bool
}

func (s *Service) StartPhoneSignIn(ctx context.Context, start PhoneStart, client authreq.Client) (*PhoneChallenge, error) {
	flow, err := s.FlowFor(ctx, start.Request)
	if err != nil {
		return nil, err
	}
	if !flow.Offers(model.StepPhoneCode) {
		return nil, authreq.ErrPhoneNotOffered
	}

	number, err := model.NormalizePhone(start.Phone)
	if err != nil {
		return nil, authreq.ErrPhoneInvalid
	}

	channels, err := s.phoneChannels(ctx, start.Channel)
	if err != nil {
		return nil, err
	}

	// Every start is counted, against the number and the network, before
	// anything is sent: each one is a message somebody pays for.
	keys := s.phoneKeysFor(number, client)
	allowed, err := s.reserve(ctx, keys)
	if err != nil {
		return nil, err
	}
	if !allowed {
		s.authreq.Record(ctx, nil, number, "user.phone_code_blocked", client, map[string]any{"reason": "throttled"})
		return nil, authreq.ErrPhoneThrottled
	}

	if err := s.countryAllowed(ctx, number, client); err != nil {
		return nil, err
	}

	settings, err := s.store.OTPSettings(ctx)
	if err != nil {
		return nil, err
	}

	handle, handleHash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}
	code, codeHash, err := model.NewOTP(min(settings.CodeLength, model.MaxPhoneCodeLength))
	if err != nil {
		return nil, err
	}

	now := s.now()
	waiting := model.PhoneCode{
		HandleHash: handleHash,
		CodeHash:   codeHash,
		Phone:      number,
		Channel:    start.Channel,
		Request:    start.Request,
		RememberMe: start.Remember,
		SentAt:     now,
		ExpiresAt:  now.Add(settings.Lifetime()),
	}
	created, err := s.store.CreatePhoneCode(ctx, &waiting, settings.Resend())
	if err != nil {
		return nil, err
	}
	if !created {
		return nil, authreq.ErrCodeTooSoon
	}

	if err := s.sendPhoneCode(ctx, waiting, code, client); err != nil {
		// Nothing went, so nothing waits, and the number may be tried again
		// at once, by the other channel.
		if forgetErr := s.store.DeletePhoneCode(ctx, waiting.ID); forgetErr != nil {
			s.log.Error("forgetting a phone code that was never sent failed", "error", forgetErr)
		}
		return nil, err
	}

	answer := phoneChallenge(handle, waiting, *settings, channels, now)
	return &answer, nil
}

func (s *Service) ResendPhoneCode(ctx context.Context, handle string, channel model.PhoneChannel, client authreq.Client) (*PhoneChallenge, error) {
	waiting, settings, err := s.waitingPhoneCode(ctx, handle)
	if err != nil {
		return nil, err
	}

	channels, err := s.phoneChannels(ctx, channel)
	if err != nil {
		return nil, err
	}
	// The countries may have narrowed since the first code went.
	if err := s.countryAllowed(ctx, waiting.Phone, client); err != nil {
		return nil, err
	}

	code, codeHash, err := model.NewOTP(min(settings.CodeLength, model.MaxPhoneCodeLength))
	if err != nil {
		return nil, err
	}

	now := s.now()
	previous := *waiting
	sent, err := s.store.ResendPhoneCode(ctx, waiting, codeHash, channel, now, settings.Resend())
	if err != nil {
		return nil, err
	}
	if !sent {
		return nil, authreq.ErrCodeTooSoon
	}

	if err := s.sendPhoneCode(ctx, *waiting, code, client); err != nil {
		// The code that did go still works, and another may be asked for
		// at once.
		if undoErr := s.store.UnsendPhoneCode(ctx, &previous); undoErr != nil {
			s.log.Error("putting back a phone code that was never resent failed", "error", undoErr)
		}
		return nil, err
	}

	answer := phoneChallenge(handle, *waiting, *settings, channels, now)
	return &answer, nil
}

// PhoneCompletion is the code typed back, and what a new account needs.
type PhoneCompletion struct {
	Handle string
	Code   string
	// AcceptedTerms is the box beside the code, for the terms a new account
	// agrees to.
	AcceptedTerms bool
}

func (s *Service) SubmitPhoneCode(ctx context.Context, done PhoneCompletion, client authreq.Client) (*SignInResult, error) {
	waiting, settings, err := s.waitingPhoneCode(ctx, done.Handle)
	if err != nil {
		return nil, err
	}

	// Each guess is counted before it is compared (SubmitLoginCode).
	attempts, ok, err := s.store.RecordPhoneCodeAttempt(ctx, waiting, settings.MaxAttempts)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, authreq.ErrCodeAttemptsUsed
	}

	if !waiting.MatchesOTP(done.Code) {
		s.authreq.Record(ctx, nil, waiting.Phone, "user.phone_code_failed", client, map[string]any{
			"attempts": attempts, "of": settings.MaxAttempts,
		})
		if attempts >= settings.MaxAttempts {
			return nil, authreq.ErrCodeAttemptsUsed
		}
		return nil, authreq.ErrCodeInvalid
	}

	// The code proves the number. Whose account it is, if anybody's, is
	// looked up only now.
	flow, err := s.FlowFor(ctx, waiting.Request)
	if err != nil {
		return nil, err
	}
	if !flow.Offers(model.StepPhoneCode) {
		return nil, authreq.ErrPhoneNotOffered
	}

	user, err := s.store.UserByPhone(ctx, waiting.Phone)
	switch {
	case errors.Is(err, store.ErrNotFound):
		user = nil
	case err != nil:
		return nil, err
	}

	// A new account is checked before the code is spent, so a box left
	// unticked is ticked and the same code sent again.
	var newAccount *phoneAccount
	if user == nil {
		if newAccount, err = s.phoneRegistration(ctx, flow, waiting.Request, done.AcceptedTerms); err != nil {
			return nil, err
		}
	}

	used, err := s.store.ConsumePhoneCode(ctx, waiting, s.now())
	if err != nil {
		return nil, err
	}
	if !used {
		return nil, authreq.ErrCodeExpired
	}

	if user == nil {
		if user, err = s.registerByPhone(ctx, waiting.Phone, newAccount, client); err != nil {
			return nil, err
		}
	}

	if !user.CanSignIn() {
		s.authreq.Record(ctx, user, user.Identifier(), "user.login_blocked", client, map[string]any{"reason": user.Refusal()})
		return nil, authreq.CannotSignIn(user, authreq.ErrInvalidCredentials)
	}

	if !user.IsPhoneVerified {
		proved := proof(user.Identifier(), client)
		if err := s.store.ProvePhone(ctx, user, s.now(), proved); err != nil {
			return nil, err
		}
	}

	// A proved number forgets the starts counted against it.
	if err := s.succeeded(ctx, s.phoneKeysFor(waiting.Phone, client)); err != nil {
		return nil, err
	}

	methods := []string{model.AMROneTimeCode}
	return s.StartSession(ctx, user, flow, waiting.Request, waiting.RememberMe, methods, client, "user.login")
}

// phoneAccount is what a new account by phone gets beyond its number.
type phoneAccount struct {
	app                *model.Application
	roles              []model.UserRole
	agreementsAccepted bool
}

// phoneRegistration says whether a proved number with no account may make
// one here, as Register does for an address.
func (s *Service) phoneRegistration(ctx context.Context, flow *model.LoginFlow, request string, acceptedTerms bool) (*phoneAccount, error) {
	var app *model.Application
	if request != "" {
		pending, err := s.authreq.Pending(ctx, request)
		if err != nil {
			return nil, err
		}
		app = pending.Application
		if !app.AllowRegistration || !app.IsEnabled {
			return nil, authreq.ErrRegistrationClosed
		}
	}
	if !flow.AllowRegistration {
		return nil, authreq.ErrRegistrationClosed
	}

	appTerms := app != nil && (app.TermsURL != "" || app.PrivacyURL != "")
	if appTerms && !acceptedTerms {
		return nil, authreq.ErrTermsRequired
	}

	fields, err := s.store.UserFields(ctx)
	if err != nil {
		return nil, err
	}
	for _, field := range fields {
		if _, err := field.Normalize(nil); err != nil {
			return nil, authreq.ErrDetailsRequired
		}
	}

	roles, err := s.store.DefaultUserRoles(ctx)
	if err != nil {
		return nil, err
	}

	return &phoneAccount{
		app:   app,
		roles: roles,
		// Ticked over the organisation's own terms, the box is the
		// Agreements step already passed.
		agreementsAccepted: acceptedTerms && !appTerms && flow.Offers(model.StepTerms),
	}, nil
}

func (s *Service) registerByPhone(ctx context.Context, number string, account *phoneAccount, client authreq.Client) (*model.User, error) {
	user := &model.User{
		Phone:           number,
		IsPhoneVerified: true,
		IsActive:        true,
		Data:            map[string]any{},
		Roles:           account.roles,
	}
	if account.agreementsAccepted {
		now := s.now()
		user.AgreementsAcceptedAt = &now
	}

	err := s.store.CreateUser(ctx, user)
	if errors.Is(err, store.ErrDuplicate) {
		// The same number made an account a moment ago, in another tab: the
		// code proved it, so it signs in to that one.
		return s.store.UserByPhone(ctx, number)
	}
	if err != nil {
		return nil, err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.registered", client, map[string]any{
		"application": s.placeName(ctx, account.app), "by": "phone",
	})

	return user, nil
}

// phoneChannels are the channels set up to send now, refusing one that is
// not among them.
func (s *Service) phoneChannels(ctx context.Context, channel model.PhoneChannel) ([]model.PhoneChannel, error) {
	if s.phone == nil {
		return nil, authreq.ErrPhoneChannelUnavailable
	}
	channels, err := s.phone.Channels(ctx)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(channels, channel) {
		return nil, authreq.ErrPhoneChannelUnavailable
	}
	return channels, nil
}

// countryAllowed refuses a number from a country the panel has not let sign
// in, before anything is sent to it.
func (s *Service) countryAllowed(ctx context.Context, number string, client authreq.Client) error {
	settings, err := s.store.PhoneSettings(ctx)
	if err != nil {
		return err
	}
	if !settings.AllowsNumber(number) {
		s.authreq.Record(ctx, nil, number, "user.phone_code_blocked", client, map[string]any{"reason": "country not allowed"})
		return authreq.ErrPhoneCountryNotAllowed
	}
	return nil
}

// sendPhoneCode sends while the person waits, so a number the channel
// cannot reach is said at once and the other channel can be picked.
func (s *Service) sendPhoneCode(ctx context.Context, waiting model.PhoneCode, code string, client authreq.Client) error {
	err := s.phone.Send(ctx, waiting.Channel, phone.Message{
		To:   waiting.Phone,
		Code: code,
		TTL:  waiting.ExpiresAt.Sub(waiting.SentAt),
		// The page's language, so the code reads like the page it was asked on.
		Language: s.pageLanguage(ctx, client.Language),
	})

	var failure *phone.Failure
	switch {
	case err == nil:
		s.authreq.Record(ctx, nil, waiting.Phone, "user.phone_code_sent", client, map[string]any{"channel": waiting.Channel})
		return nil
	case errors.Is(err, phone.ErrUndeliverable):
		s.authreq.Record(ctx, nil, waiting.Phone, "user.phone_code_undeliverable", client, map[string]any{"channel": waiting.Channel})
		return authreq.ErrPhoneUndeliverable
	case errors.Is(err, phone.ErrUnavailable):
		return authreq.ErrPhoneChannelUnavailable
	case errors.As(err, &failure):
		s.log.Error("a phone code was not sent", "channel", failure.Channel, "reason", failure.Reason)
		return authreq.ErrPhoneSendFailed
	default:
		s.log.Error("a phone code was not sent", "channel", waiting.Channel, "error", err)
		return authreq.ErrPhoneSendFailed
	}
}

func (s *Service) waitingPhoneCode(ctx context.Context, handle string) (*model.PhoneCode, *model.OTPSettings, error) {
	if handle == "" {
		return nil, nil, authreq.ErrCodeExpired
	}

	settings, err := s.store.OTPSettings(ctx)
	if err != nil {
		return nil, nil, err
	}

	code, err := s.store.PhoneCodeByHash(ctx, model.HashSecret(handle))
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, nil, authreq.ErrCodeExpired
	case err != nil:
		return nil, nil, err
	}

	if !code.Usable(s.now(), settings.MaxAttempts) {
		return nil, nil, authreq.ErrCodeExpired
	}

	return code, settings, nil
}

func phoneChallenge(handle string, code model.PhoneCode, settings model.OTPSettings, channels []model.PhoneChannel, now time.Time) PhoneChallenge {
	wait := max(int(code.SentAt.Add(settings.Resend()).Sub(now).Round(time.Second).Seconds()), 0)

	return PhoneChallenge{
		Handle:       handle,
		Phone:        model.MaskPhone(code.Phone),
		Channel:      code.Channel,
		Channels:     channels,
		ExpiresAt:    code.ExpiresAt,
		ResendAfter:  wait,
		AttemptsLeft: max(settings.MaxAttempts-code.Attempts, 0),
	}
}

// phoneKeysFor is keysFor for a number: the starts against it, or against
// a browser known to it, and the network's.
func (s *Service) phoneKeysFor(number string, client authreq.Client) signInKeys {
	tag := s.sealer.Tag(throttlePurpose, []byte("phone\x00"+number))
	address := "phone:" + hex.EncodeToString(tag[:16])
	account := address

	if browser := model.KnownBrowser(s.sealer, knownBrowserPurpose, client.KnownBrowser, number, s.now()); browser != "" {
		account = "browser:" + s.browserKey(browser, number)
	}

	network := model.ThrottleKey{Key: "network:" + networkOf(client.IP), Free: model.ThrottleFreeNetwork}

	return signInKeys{
		keys:    []model.ThrottleKey{{Key: account, Free: model.ThrottleFree}, network},
		account: account,
		network: network,
		address: address,
	}
}
