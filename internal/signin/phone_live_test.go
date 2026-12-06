package signin

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a1i6ek/authentication/internal/authreq"
	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/model"
	"github.com/a1i6ek/authentication/internal/phone"
	"github.com/a1i6ek/authentication/internal/store"
)

// fakePhone stands in for Telegram and WhatsApp: it keeps every code it is
// given, and fails a channel when told to.
type fakePhone struct {
	mu       sync.Mutex
	channels []model.PhoneChannel
	fail     map[model.PhoneChannel]error
	sent     []sentCode
}

type sentCode struct {
	channel model.PhoneChannel
	message phone.Message
}

func (f *fakePhone) Channels(context.Context) ([]model.PhoneChannel, error) {
	return f.channels, nil
}

func (f *fakePhone) Send(_ context.Context, channel model.PhoneChannel, msg phone.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.fail[channel]; err != nil {
		return err
	}
	f.sent = append(f.sent, sentCode{channel, msg})
	return nil
}

// last is the code most recently sent, and by which channel.
func (f *fakePhone) last(t *testing.T) sentCode {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sent) == 0 {
		t.Fatal("no code was sent")
	}
	return f.sent[len(f.sent)-1]
}

func (f *fakePhone) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

// phoneService is a sign-in service on a fresh database whose default flow
// offers phone numbers, sending through fake channels.
func phoneService(t *testing.T, change func(*model.LoginFlow), resend time.Duration) (*Service, *store.Store, *fakePhone) {
	t.Helper()
	ctx := context.Background()

	st := testStore(t)
	sealer, err := jose.NewSealer("phone-sign-in-test-secret-key-0123456789")
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	sender := &fakePhone{channels: []model.PhoneChannel{model.PhoneTelegram, model.PhoneWhatsApp}}
	s := &Service{store: st, sealer: sealer, log: log, now: time.Now, authreq: authreq.New(st, "", "", log), phone: sender}

	flow, err := st.DefaultLoginFlow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	flow.Steps = append(flow.Steps, model.StepPhoneCode)
	flow.AllowRegistration = true
	if change != nil {
		change(flow)
	}
	if err := st.SaveLoginFlow(ctx, flow); err != nil {
		t.Fatal(err)
	}

	if _, err := st.UpdateOTPSettings(ctx, func(settings *model.OTPSettings) (bool, error) {
		settings.ResendSeconds = int(resend.Seconds())
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}

	return s, st, sender
}

const number = "+996555123456"

// start sends a code to the number by Telegram, as the page asks for one.
func start(t *testing.T, s *Service, typed string) *PhoneChallenge {
	t.Helper()
	challenge, err := s.StartPhoneSignIn(context.Background(), PhoneStart{Phone: typed, Channel: model.PhoneTelegram}, authreq.Client{IP: "203.0.113.7"})
	if err != nil {
		t.Fatalf("StartPhoneSignIn() = %v", err)
	}
	return challenge
}

func submit(s *Service, handle, code string) (*SignInResult, error) {
	return s.SubmitPhoneCode(context.Background(), PhoneCompletion{Handle: handle, Code: code}, authreq.Client{IP: "203.0.113.7"})
}

// A number nobody has signs up by its code: the account has the number,
// proved, and no address and no password, and its session says a one-time
// code made it.
func TestLivePhoneSignUp(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, st, sender := phoneService(t, nil, 0)

	challenge := start(t, s, "+996 (555) 12-34-56")
	sent := sender.last(t)
	if sent.message.To != number || sent.channel != model.PhoneTelegram {
		t.Fatalf("sent %+v, want the number in E.164 form by Telegram", sent)
	}
	if challenge.Phone == number || challenge.Phone == "" {
		t.Errorf("the page was shown %q, want the number masked", challenge.Phone)
	}
	if !slices.Equal(challenge.Channels, []model.PhoneChannel{model.PhoneTelegram, model.PhoneWhatsApp}) {
		t.Errorf("channels = %v, want both", challenge.Channels)
	}

	if _, err := submit(s, challenge.Handle, sent.message.Code); err != nil {
		t.Fatalf("SubmitPhoneCode() = %v", err)
	}

	user, err := st.UserByPhone(ctx, number)
	if err != nil {
		t.Fatalf("no account was made: %v", err)
	}
	if user.Email != "" || user.HasPassword || !user.IsPhoneVerified || !user.ContactProved() {
		t.Errorf("account = email %q, password %v, phone verified %v; want a proved number alone", user.Email, user.HasPassword, user.IsPhoneVerified)
	}
	if !strings.HasPrefix(user.Username, "user") {
		t.Errorf("username = %q, want one made for a number alone", user.Username)
	}

	sessions, err := st.ActiveUserSessions(ctx, user.ID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 || !slices.Contains(sessions[0].Methods, model.AMROneTimeCode) {
		t.Errorf("sessions = %+v, want one made by a one-time code", sessions)
	}

	// The code is spent.
	if _, err := submit(s, challenge.Handle, sent.message.Code); !errors.Is(err, authreq.ErrCodeExpired) {
		t.Errorf("the same code again = %v, want %v", err, authreq.ErrCodeExpired)
	}
}

// A number an administrator gave an account signs in to that account, and is
// proved by it; no second account is made.
func TestLivePhoneSignsInToTheAccountWithTheNumber(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, st, sender := phoneService(t, nil, 0)

	owner := &model.User{Email: "ada@example.com", IsEmailVerified: true, Phone: number, IsActive: true, Data: map[string]any{}}
	if err := st.CreateUser(ctx, owner); err != nil {
		t.Fatal(err)
	}

	challenge := start(t, s, number)
	if _, err := submit(s, challenge.Handle, sender.last(t).message.Code); err != nil {
		t.Fatalf("SubmitPhoneCode() = %v", err)
	}

	user, err := st.UserByPhone(ctx, number)
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != owner.ID {
		t.Fatalf("signed in to %s, want the account with the number, %s", user.ID, owner.ID)
	}
	if !user.IsPhoneVerified {
		t.Error("the number is not proved after its code was typed")
	}
	if !user.IsEmailVerified {
		t.Error("proving the number unproved the address")
	}
}

// What a right code is refused for, and what it leaves behind: a refusal
// before the code is spent leaves it for a second try, and makes nothing.
func TestLivePhoneRefusals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		change func(*model.LoginFlow)
		// before is done to the store before the code is typed.
		before func(t *testing.T, st *store.Store)
		want   error
	}{
		{
			name:   "a new number where the flow takes no new accounts",
			change: func(f *model.LoginFlow) { f.AllowRegistration = false },
			want:   authreq.ErrRegistrationClosed,
		},
		{
			name: "a blocked account",
			before: func(t *testing.T, st *store.Store) {
				user := &model.User{Phone: number, IsPhoneVerified: true, IsActive: true, Data: map[string]any{}}
				if err := st.CreateUser(context.Background(), user); err != nil {
					t.Fatal(err)
				}
				if _, err := st.SetUserBlocked(context.Background(), user.ID, true, time.Now()); err != nil {
					t.Fatal(err)
				}
			},
			want: authreq.ErrAccountBlocked,
		},
		{
			name: "the phone step turned off while the code was on its way",
			before: func(t *testing.T, st *store.Store) {
				flow, err := st.DefaultLoginFlow(context.Background())
				if err != nil {
					t.Fatal(err)
				}
				flow.Steps = slices.DeleteFunc(flow.Steps, func(step model.LoginStep) bool { return step == model.StepPhoneCode })
				if err := st.SaveLoginFlow(context.Background(), flow); err != nil {
					t.Fatal(err)
				}
			},
			want: authreq.ErrPhoneNotOffered,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			s, st, sender := phoneService(t, tt.change, 0)

			challenge := start(t, s, number)
			if tt.before != nil {
				tt.before(t, st)
			}

			_, err := submit(s, challenge.Handle, sender.last(t).message.Code)
			if !errors.Is(err, tt.want) {
				t.Fatalf("SubmitPhoneCode() = %v, want %v", err, tt.want)
			}

			if tt.before == nil {
				if _, err := st.UserByPhone(ctx, number); !errors.Is(err, store.ErrNotFound) {
					t.Errorf("an account was made: %v", err)
				}
			}
		})
	}
}

// A new account under an application with its own terms waits for them
// with its code unspent, and is made once they are agreed to.
func TestLivePhoneSignUpAgreesToTheApplicationsTerms(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, st, sender := phoneService(t, nil, 0)

	request := pendingRequest(t, st, func(app *model.Application) {
		app.AllowRegistration = true
		app.TermsURL = "https://example.com/terms"
	})

	challenge, err := s.StartPhoneSignIn(ctx, PhoneStart{Request: request, Phone: number, Channel: model.PhoneWhatsApp}, authreq.Client{})
	if err != nil {
		t.Fatalf("StartPhoneSignIn() = %v", err)
	}
	code := sender.last(t).message.Code

	if _, err := s.SubmitPhoneCode(ctx, PhoneCompletion{Handle: challenge.Handle, Code: code}, authreq.Client{}); !errors.Is(err, authreq.ErrTermsRequired) {
		t.Fatalf("without the terms = %v, want %v", err, authreq.ErrTermsRequired)
	}
	if _, err := s.SubmitPhoneCode(ctx, PhoneCompletion{Handle: challenge.Handle, Code: code, AcceptedTerms: true}, authreq.Client{}); err != nil {
		t.Fatalf("with the terms = %v", err)
	}
	if _, err := st.UserByPhone(ctx, number); err != nil {
		t.Errorf("no account was made: %v", err)
	}
}

// With some countries ticked, a number from another is refused before any
// code is sent, and the sign-in page is told which countries may.
func TestLivePhoneCountriesNotAllowedAreRefused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, st, sender := phoneService(t, nil, 0)

	if _, err := st.UpdatePhoneSettings(ctx, func(settings *model.PhoneSettings) (bool, error) {
		settings.Countries = []string{"KG", "KZ"}
		settings.DefaultCountry = "KG"
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}

	options, err := s.LoginOptions(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(options.PhoneCountries, []string{"KG", "KZ"}) || options.PhoneDefaultCountry != "KG" {
		t.Errorf("options = %v, %q; want KG and KZ, starting on KG", options.PhoneCountries, options.PhoneDefaultCountry)
	}

	for _, refused := range []string{"+79161234567", "+12025550123"} {
		_, err := s.StartPhoneSignIn(ctx, PhoneStart{Phone: refused, Channel: model.PhoneTelegram}, authreq.Client{IP: "203.0.113.9"})
		if !errors.Is(err, authreq.ErrPhoneCountryNotAllowed) {
			t.Errorf("a number from %s = %v, want %v", model.PhoneCountry(refused), err, authreq.ErrPhoneCountryNotAllowed)
		}
	}
	if sender.count() != 0 {
		t.Errorf("%d codes were sent to numbers not allowed", sender.count())
	}

	// +7 is Russia's and Kazakhstan's: the plan tells them apart.
	kazakh, err := s.StartPhoneSignIn(ctx, PhoneStart{Phone: "+77011234567", Channel: model.PhoneTelegram}, authreq.Client{IP: "203.0.113.9"})
	if err != nil {
		t.Fatalf("a Kazakh number = %v, want it sent", err)
	}
	start(t, s, number)

	// Narrowed while a code waits: no other goes to a country now left out.
	if _, err := st.UpdatePhoneSettings(ctx, func(settings *model.PhoneSettings) (bool, error) {
		settings.Countries = []string{"KG"}
		settings.DefaultCountry = "KG"
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	sent := sender.count()
	if _, err := s.ResendPhoneCode(ctx, kazakh.Handle, model.PhoneTelegram, authreq.Client{IP: "203.0.113.9"}); !errors.Is(err, authreq.ErrPhoneCountryNotAllowed) {
		t.Errorf("resending to a country left out = %v, want %v", err, authreq.ErrPhoneCountryNotAllowed)
	}
	if sender.count() != sent {
		t.Error("a code was resent to a country left out")
	}
}

// Wrong codes are counted; once they are used up even the right one is
// refused.
func TestLivePhoneCodeGuessesAreCounted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, st, sender := phoneService(t, nil, 0)

	settings, err := st.OTPSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}

	challenge := start(t, s, number)
	right := sender.last(t).message.Code

	for i := range settings.MaxAttempts {
		_, err := submit(s, challenge.Handle, wrongCode(right, i))
		want := authreq.ErrCodeInvalid
		if i == settings.MaxAttempts-1 {
			want = authreq.ErrCodeAttemptsUsed
		}
		if !errors.Is(err, want) {
			t.Fatalf("wrong code %d = %v, want %v", i+1, err, want)
		}
	}

	if _, err := submit(s, challenge.Handle, right); err == nil {
		t.Fatal("the right code signed in after the guesses were used up")
	}
	if _, err := st.UserByPhone(ctx, number); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("an account was made: %v", err)
	}
}

// Within the resend wait a number gets no second code, from a second
// sign-in or the first; a resend by the other channel replaces the code.
func TestLivePhoneResend(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, st, sender := phoneService(t, nil, time.Hour)

	first := start(t, s, number)
	firstCode := sender.last(t).message.Code

	if _, err := s.StartPhoneSignIn(ctx, PhoneStart{Phone: number, Channel: model.PhoneWhatsApp}, authreq.Client{}); !errors.Is(err, authreq.ErrCodeTooSoon) {
		t.Fatalf("a second sign-in at once = %v, want %v", err, authreq.ErrCodeTooSoon)
	}
	if _, err := s.ResendPhoneCode(ctx, first.Handle, model.PhoneWhatsApp, authreq.Client{}); !errors.Is(err, authreq.ErrCodeTooSoon) {
		t.Fatalf("a resend at once = %v, want %v", err, authreq.ErrCodeTooSoon)
	}
	if sender.count() != 1 {
		t.Fatalf("%d codes were sent, want 1", sender.count())
	}

	// The wait over, the code goes by WhatsApp instead.
	if _, err := st.UpdateOTPSettings(ctx, func(settings *model.OTPSettings) (bool, error) {
		settings.ResendSeconds = 0
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	again, err := s.ResendPhoneCode(ctx, first.Handle, model.PhoneWhatsApp, authreq.Client{})
	if err != nil {
		t.Fatalf("ResendPhoneCode() = %v", err)
	}
	resent := sender.last(t)
	if again.Channel != model.PhoneWhatsApp || resent.channel != model.PhoneWhatsApp {
		t.Fatalf("resent by %s (shown %s), want WhatsApp", resent.channel, again.Channel)
	}

	if firstCode != resent.message.Code {
		if _, err := submit(s, first.Handle, firstCode); !errors.Is(err, authreq.ErrCodeInvalid) {
			t.Errorf("the replaced code = %v, want %v", err, authreq.ErrCodeInvalid)
		}
	}
	if _, err := submit(s, first.Handle, resent.message.Code); err != nil {
		t.Errorf("the resent code = %v", err)
	}
}

// A number a channel cannot reach is said at once, leaves nothing waiting,
// and may be tried by the other channel straight away.
func TestLivePhoneUndeliverableTriesTheOtherChannel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _, sender := phoneService(t, nil, time.Hour)
	sender.fail = map[model.PhoneChannel]error{model.PhoneTelegram: phone.ErrUndeliverable}

	_, err := s.StartPhoneSignIn(ctx, PhoneStart{Phone: number, Channel: model.PhoneTelegram}, authreq.Client{})
	if !errors.Is(err, authreq.ErrPhoneUndeliverable) {
		t.Fatalf("by Telegram = %v, want %v", err, authreq.ErrPhoneUndeliverable)
	}

	challenge, err := s.StartPhoneSignIn(ctx, PhoneStart{Phone: number, Channel: model.PhoneWhatsApp}, authreq.Client{})
	if err != nil {
		t.Fatalf("by WhatsApp straight after = %v", err)
	}
	if _, err := submit(s, challenge.Handle, sender.last(t).message.Code); err != nil {
		t.Errorf("SubmitPhoneCode() = %v", err)
	}
}

// What a start is refused for before anything is sent.
func TestLivePhoneStartRefusals(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		change  func(*model.LoginFlow)
		phone   string
		channel model.PhoneChannel
		// channels are those set up; nil is both.
		channels []model.PhoneChannel
		fail     error
		want     error
	}{
		{
			name:    "a flow without the phone step",
			change:  func(f *model.LoginFlow) { f.Steps = []model.LoginStep{model.StepIdentifier, model.StepPassword} },
			phone:   number,
			channel: model.PhoneTelegram,
			want:    authreq.ErrPhoneNotOffered,
		},
		{name: "a number without its country code", phone: "0555 123 456", channel: model.PhoneTelegram, want: authreq.ErrPhoneInvalid},
		{name: "letters", phone: "call me", channel: model.PhoneTelegram, want: authreq.ErrPhoneInvalid},
		{name: "a channel that is not one", phone: number, channel: "sms", want: authreq.ErrPhoneChannelUnavailable},
		{
			name:     "a channel that is not set up",
			phone:    number,
			channel:  model.PhoneWhatsApp,
			channels: []model.PhoneChannel{model.PhoneTelegram},
			want:     authreq.ErrPhoneChannelUnavailable,
		},
		{
			name:    "a channel that refuses for a reason of ours",
			phone:   number,
			channel: model.PhoneTelegram,
			fail:    &phone.Failure{Channel: model.PhoneTelegram, Reason: "ACCESS_TOKEN_INVALID"},
			want:    authreq.ErrPhoneSendFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s, _, sender := phoneService(t, tt.change, 0)
			if tt.channels != nil {
				sender.channels = tt.channels
			}
			if tt.fail != nil {
				sender.fail = map[model.PhoneChannel]error{tt.channel: tt.fail}
			}

			_, err := s.StartPhoneSignIn(context.Background(), PhoneStart{Phone: tt.phone, Channel: tt.channel}, authreq.Client{})
			if !errors.Is(err, tt.want) {
				t.Fatalf("StartPhoneSignIn() = %v, want %v", err, tt.want)
			}
			if sender.count() != 0 {
				t.Errorf("%d codes were sent", sender.count())
			}
		})
	}
}

// Every start costs the number, whether or not it has an account: past the
// free ones, no more codes go to it.
func TestLivePhoneStartsAreThrottled(t *testing.T) {
	t.Parallel()
	s, _, sender := phoneService(t, nil, 0)

	var err error
	starts := 0
	for ; starts < 50; starts++ {
		if _, err = s.StartPhoneSignIn(context.Background(), PhoneStart{Phone: number, Channel: model.PhoneTelegram}, authreq.Client{IP: "198.51.100.4"}); err != nil {
			break
		}
	}

	if !errors.Is(err, authreq.ErrPhoneThrottled) {
		t.Fatalf("after %d starts = %v, want %v", starts, err, authreq.ErrPhoneThrottled)
	}
	if starts > model.ThrottleFree {
		t.Errorf("%d codes went before the throttle, more than the %d free", starts, model.ThrottleFree)
	}
	if sender.count() != starts {
		t.Errorf("%d codes were sent for %d starts", sender.count(), starts)
	}
}

// pendingRequest is an application's sign-in waiting at the pages: the
// handle they hold for it.
func pendingRequest(t *testing.T, st *store.Store, change func(*model.Application)) string {
	t.Helper()
	ctx := context.Background()

	app := model.NewApplication(model.ProfileWeb)
	app.Name = "Phone test"
	app.ClientID = "phone-test"
	app.RedirectURIs = []string{"https://app.example.com/callback"}
	if change != nil {
		change(&app)
	}
	if err := st.CreateApplication(ctx, &app); err != nil {
		t.Fatal(err)
	}

	handle, hash, err := model.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	if err := st.CreateAuthorizationRequest(ctx, &model.AuthorizationRequest{
		HandleHash:    hash,
		ApplicationID: app.ID,
		RedirectURI:   app.RedirectURIs[0],
		Scope:         "openid phone",
		ExpiresAt:     time.Now().Add(10 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	return handle
}
