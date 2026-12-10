package signin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/mail"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/store"
)

// Signing in with a code emailed to the address: the address, then the
// code. An address with an account signs in to it; a new one makes one,
// where the flow takes registrations. Nothing before the code says which: a
// code is sent to any address, and the throttle counts every start the same
// (the phone sign-in, for numbers).
//
// The handle is the real secret: a six-digit code is guessable, so it only
// works in the browser holding the handle.

// CodeChallenge is a sign-in waiting for its emailed code, as the page shows
// it.
type CodeChallenge struct {
	// Handle names the sign-in. The page keeps it and sends it back.
	Handle string `json:"handle"`

	// Email is masked: enough to recognise one's own address, not to learn
	// someone else's.
	Email string `json:"email"`

	ExpiresAt time.Time `json:"expires_at"`

	// ResendAfter is seconds until another code may be sent, for a countdown.
	ResendAfter int `json:"resend_after"`

	// AttemptsLeft is how many more codes may be typed before this sign-in
	// is spent and has to be started again.
	AttemptsLeft int `json:"attempts_left"`
}

type codeContext struct {
	code     *model.LoginCode
	settings *model.OTPSettings
}

// EmailStart is what the page sends to start an emailed-code sign-in.
type EmailStart struct {
	Request string
	Email   string
}

func (s *Service) StartEmailSignIn(ctx context.Context, start EmailStart, client authreq.Client) (*CodeChallenge, error) {
	flow, err := s.FlowFor(ctx, start.Request)
	if err != nil {
		return nil, err
	}
	if !flow.Offers(model.StepEmailCode) {
		return nil, authreq.ErrEmailCodeNotOffered
	}

	email := model.NormalizeEmail(start.Email)

	// A domain that must use single sign-on is refused before anything is
	// sent, revealing nothing about the account.
	if err := s.SSORequiredFor(ctx, email); err != nil {
		return nil, err
	}

	// Every start is counted, against the address and the network, before
	// anything is sent, whether or not anybody has the address.
	keys := s.keysFor(email, client)
	allowed, err := s.reserve(ctx, keys)
	if err != nil {
		return nil, err
	}
	if !allowed {
		s.authreq.Record(ctx, nil, email, "user.login_blocked", client, map[string]any{"reason": "throttled"})
		return nil, authreq.ErrInvalidCredentials
	}

	settings, err := s.otpSettings(ctx)
	if err != nil {
		return nil, err
	}

	handle, handleHash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}
	code, codeHash, err := s.newOTP(settings.CodeLength)
	if err != nil {
		return nil, err
	}

	now := s.now()
	waiting := model.LoginCode{
		HandleHash: handleHash,
		CodeHash:   codeHash,
		Email:      email,
		Request:    start.Request,
		SentAt:     now,
		ExpiresAt:  now.Add(settings.Lifetime()),
	}
	created, err := s.store.CreateLoginCode(ctx, &waiting, settings.Resend())
	if err != nil {
		return nil, err
	}
	if !created {
		return nil, authreq.ErrCodeTooSoon
	}

	s.authreq.Record(ctx, nil, email, "user.login_code_sent", client, nil)
	s.mailCode(ctx, email, code, start.Request, client, *settings)

	answer := challenge(handle, waiting, *settings, now)
	return &answer, nil
}

// CodeCompletion is the emailed code typed back, and what a new account
// needs.
type CodeCompletion struct {
	Handle string
	Code   string
	// AcceptedTerms is the box beside the code, for the terms a new account
	// agrees to.
	AcceptedTerms bool
}

func (s *Service) SubmitLoginCode(ctx context.Context, done CodeCompletion, client authreq.Client) (*SignInResult, error) {
	waiting, err := s.waitingCode(ctx, done.Handle)
	if err != nil {
		return nil, err
	}
	code := waiting.code

	// The guess is taken before the code is looked at, so of several typed
	// at once only as many as the sign-in has left are ever compared.
	attempts, ok, err := s.store.RecordLoginCodeAttempt(ctx, code, waiting.settings.MaxAttempts)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, authreq.ErrCodeAttemptsUsed
	}

	if !code.MatchesOTP(done.Code) {
		s.authreq.Record(ctx, nil, code.Email, "user.login_code_failed", client, map[string]any{
			"attempts": attempts, "of": waiting.settings.MaxAttempts,
		})
		if attempts >= waiting.settings.MaxAttempts {
			return nil, authreq.ErrCodeAttemptsUsed
		}
		return nil, authreq.ErrCodeInvalid
	}

	// The code proves the address. Whose account it is, if anybody's, is
	// looked up only now.
	flow, err := s.FlowFor(ctx, code.Request)
	if err != nil {
		return nil, err
	}
	if !flow.Offers(model.StepEmailCode) {
		return nil, authreq.ErrEmailCodeNotOffered
	}
	if err := s.SSORequiredFor(ctx, code.Email); err != nil {
		return nil, err
	}

	user, err := s.store.UserByEmail(ctx, code.Email)
	switch {
	case errors.Is(err, store.ErrNotFound):
		user = nil
	case err != nil:
		return nil, err
	}

	// A new account is checked before the code is spent, so a box left
	// unticked is ticked and the same code sent again.
	var account *newAccount
	if user == nil {
		if account, err = s.codeRegistration(ctx, flow, code.Request, done.AcceptedTerms); err != nil {
			return nil, err
		}
	}

	// The code is right, so it is spent — whether or not what follows works,
	// and whoever else is typing it at the same moment.
	used, err := s.store.ConsumeLoginCode(ctx, code, s.now())
	if err != nil {
		return nil, err
	}
	if !used {
		return nil, authreq.ErrCodeExpired
	}

	if user == nil {
		if user, err = s.registerByEmail(ctx, code.Email, account, client); err != nil {
			return nil, err
		}
	}

	if !user.CanSignIn() {
		s.authreq.Record(ctx, user, user.Identifier(), "user.login_blocked", client, map[string]any{"reason": user.Refusal()})
		return nil, authreq.CannotSignIn(user, authreq.ErrInvalidCredentials)
	}

	if !user.IsEmailVerified {
		if err := s.store.ProveEmail(ctx, user, s.now(), proof(user.Identifier(), client)); err != nil {
			return nil, err
		}
	}

	// A proved address forgets the starts counted against it, unless a
	// second factor is still to come: then only that does, as after a
	// password (SignIn).
	keys := s.keysFor(code.Email, client)
	secondFactor, err := s.store.HasUserFactor(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if secondFactor {
		err = s.passwordRight(ctx, keys)
	} else {
		err = s.succeeded(ctx, keys)
	}
	if err != nil {
		return nil, err
	}

	methods := []string{model.AMROneTimeCode}
	return s.StartSession(ctx, user, flow, code.Request, methods, client, "user.login")
}

// registerByEmail makes the account an emailed code proved an address for.
func (s *Service) registerByEmail(ctx context.Context, email string, account *newAccount, client authreq.Client) (*model.User, error) {
	user := &model.User{
		Email:           email,
		IsEmailVerified: true,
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
		// The same address made an account a moment ago, in another tab:
		// the code proved it, so it signs in to that one.
		return s.store.UserByEmail(ctx, email)
	}
	if err != nil {
		return nil, err
	}

	s.authreq.Record(ctx, user, user.Identifier(), "user.registered", client, map[string]any{
		"application": s.placeName(ctx, account.app), "by": "email code",
	})

	return user, nil
}

func (s *Service) ResendLoginCode(ctx context.Context, handle string, client authreq.Client) (*CodeChallenge, error) {
	waiting, err := s.waitingCode(ctx, handle)
	if err != nil {
		return nil, err
	}

	code, codeHash, err := s.newOTP(waiting.settings.CodeLength)
	if err != nil {
		return nil, err
	}

	now := s.now()
	sent, err := s.store.ResendLoginCode(ctx, waiting.code, codeHash, now, waiting.settings.Resend())
	if err != nil {
		return nil, err
	}
	if !sent {
		return nil, authreq.ErrCodeTooSoon
	}

	s.authreq.Record(ctx, nil, waiting.code.Email, "user.login_code_sent", client, map[string]any{"resent": true})
	s.mailCode(ctx, waiting.code.Email, code, waiting.code.Request, client, *waiting.settings)

	answer := challenge(handle, *waiting.code, *waiting.settings, now)
	return &answer, nil
}

func (s *Service) waitingCode(ctx context.Context, handle string) (*codeContext, error) {
	if handle == "" {
		return nil, authreq.ErrCodeExpired
	}

	settings, err := s.otpSettings(ctx)
	if err != nil {
		return nil, err
	}

	code, err := s.store.LoginCodeByHash(ctx, model.HashSecret(handle))
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, authreq.ErrCodeExpired
	case err != nil:
		return nil, err
	}

	if !code.Usable(s.now(), settings.MaxAttempts) {
		return nil, authreq.ErrCodeExpired
	}

	return &codeContext{code: code, settings: settings}, nil
}

func challenge(handle string, code model.LoginCode, settings model.OTPSettings, now time.Time) CodeChallenge {
	wait := max(int(code.SentAt.Add(settings.Resend()).Sub(now).Round(time.Second).Seconds()), 0)

	return CodeChallenge{
		Handle:       handle,
		Email:        maskEmail(code.Email),
		ExpiresAt:    code.ExpiresAt,
		ResendAfter:  wait,
		AttemptsLeft: max(settings.MaxAttempts-code.Attempts, 0),
	}
}

func (s *Service) mailCode(
	ctx context.Context,
	email, code, request string,
	client authreq.Client,
	settings model.OTPSettings,
) {
	// Developing, the code is fixed: nothing needs a mail server.
	if s.development {
		s.log.Info("development: a sign-in code was not emailed", "to", maskEmail(email), "code", code)
		return
	}

	text := s.textIn(ctx, client.Language)

	name := text.Localize("email.reset.your_account", nil)
	if pending, err := s.authreq.Pending(ctx, request); err == nil {
		name = pending.Application.Name
	}

	params := map[string]any{
		"app":     name,
		"email":   email,
		"code":    code,
		"minutes": settings.LifetimeMinutes,
	}

	msg := mail.Message{
		To:      email,
		Subject: text.Localize("email.code.subject", params),
		Body:    text.Localize("email.code.body", params),
	}

	go func() {
		sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()

		if err := s.mail.Send(sendCtx, msg); err != nil {
			s.log.Error("sending a one-time code failed", "error", err)
		}
	}()
}

func maskEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at < 1 {
		return email
	}

	local, domain := email[:at], email[at:]
	if len(local) <= 2 {
		return strings.Repeat("•", len(local)) + domain
	}

	return fmt.Sprintf("%c%s%c%s", local[0], strings.Repeat("•", len(local)-2), local[len(local)-1], domain)
}
