package signin

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/a1i6ek/authentication/internal/authreq"
	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/mail"
	"github.com/a1i6ek/authentication/internal/model"
	"github.com/a1i6ek/authentication/internal/store"
)

// fakeMail keeps every message it is given. The code goes out on its own
// goroutine, so a test waits for it.
type fakeMail struct {
	mu   sync.Mutex
	sent []mail.Message
}

func (f *fakeMail) Send(_ context.Context, msg mail.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, msg)
	return nil
}

func (f *fakeMail) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.sent)
}

var mailedCode = regexp.MustCompile(`\b\d{6,8}\b`)

// codeFor waits for the n-th message (from 1) and returns the code in it,
// failing unless it went to `to`.
func (f *fakeMail) codeFor(t *testing.T, n int, to string) string {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		f.mu.Lock()
		if len(f.sent) >= n {
			msg := f.sent[n-1]
			f.mu.Unlock()
			if msg.To != to {
				t.Fatalf("the code went to %q, want %q", msg.To, to)
			}
			code := mailedCode.FindString(msg.Body)
			if code == "" {
				t.Fatalf("no code in %q", msg.Body)
			}
			return code
		}
		f.mu.Unlock()
	}
	t.Fatalf("message %d was never sent", n)
	return ""
}

// emailCodeService is a sign-in service on a fresh database whose default
// flow is the one a fresh installation seeds: an emailed code first.
func emailCodeService(t *testing.T, change func(*model.LoginFlow)) (*Service, *store.Store, *fakeMail) {
	t.Helper()
	ctx := context.Background()

	st := testStore(t)
	sealer, err := jose.NewSealer("email-code-sign-in-test-secret-key-0123")
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	sender := &fakeMail{}
	s := &Service{store: st, sealer: sealer, log: log, now: time.Now, authreq: authreq.New(st, "", "", log), mail: sender}

	flow, err := st.DefaultLoginFlow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !flow.Offers(model.StepEmailCode) {
		t.Fatalf("the default flow's steps are %v, want the emailed code among them", flow.Steps)
	}
	flow.AllowRegistration = true
	if change != nil {
		change(flow)
		if err := st.SaveLoginFlow(ctx, flow); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := st.UpdateOTPSettings(ctx, func(settings *model.OTPSettings) (bool, error) {
		settings.ResendSeconds = 0
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}

	return s, st, sender
}

var emailClient = authreq.Client{IP: "203.0.113.8"}

func startEmail(t *testing.T, s *Service, typed string) *CodeChallenge {
	t.Helper()
	challenge, err := s.StartEmailSignIn(context.Background(), EmailStart{Email: typed}, emailClient)
	if err != nil {
		t.Fatalf("StartEmailSignIn(%q) = %v", typed, err)
	}
	return challenge
}

func submitEmail(s *Service, handle, code string) (*SignInResult, error) {
	return s.SubmitLoginCode(context.Background(), CodeCompletion{Handle: handle, Code: code}, emailClient)
}

// An address nobody has signs up by its code: the account has the address,
// proved, and a session with nothing but the code in its amr.
func TestLiveEmailCodeSignsUp(t *testing.T) {
	ctx := context.Background()
	s, st, sender := emailCodeService(t, nil)

	challenge := startEmail(t, s, "  New.Person@Example.com ")
	if challenge.Email != "n••••••••n@example.com" {
		t.Errorf("the page was shown %q, want the address masked", challenge.Email)
	}
	code := sender.codeFor(t, 1, "new.person@example.com")

	result, err := submitEmail(s, challenge.Handle, code)
	if err != nil {
		t.Fatalf("the right code = %v", err)
	}
	if result.Session == nil {
		t.Fatalf("no session: %+v", result)
	}
	if got := result.Session.Record.Methods; !slices.Equal(got, model.StringList{model.AMROneTimeCode}) {
		t.Errorf("amr = %v, want only the code", got)
	}

	user, err := st.UserByEmail(ctx, "new.person@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !user.IsEmailVerified || user.PasswordHash != "" || user.ID != result.Session.User.ID {
		t.Errorf("the new account = %+v, want the session's, proved, without a password", user)
	}

	// Spent: the same code makes nothing more.
	if _, err := submitEmail(s, challenge.Handle, code); !errors.Is(err, authreq.ErrCodeExpired) {
		t.Errorf("the code again = %v, want %v", err, authreq.ErrCodeExpired)
	}
}

// An address with an account signs in to it, and the code proves an
// address nobody had answered for.
func TestLiveEmailCodeSignsInToTheAccount(t *testing.T) {
	ctx := context.Background()
	s, st, sender := emailCodeService(t, nil)

	owner := &model.User{Email: "ada@example.com", IsActive: true, Data: map[string]any{}}
	if err := st.CreateUser(ctx, owner); err != nil {
		t.Fatal(err)
	}

	challenge := startEmail(t, s, "ada@example.com")
	result, err := submitEmail(s, challenge.Handle, sender.codeFor(t, 1, "ada@example.com"))
	if err != nil {
		t.Fatalf("the right code = %v", err)
	}
	if result.Session == nil || result.Session.User.ID != owner.ID {
		t.Fatalf("signed in as %+v, want %s", result.Session, owner.ID)
	}

	proved, err := st.UserByEmail(ctx, "ada@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !proved.IsEmailVerified {
		t.Error("the code did not prove the address")
	}
}

// What the page is refused, and that nothing is sent or made for it.
func TestLiveEmailCodeRefusals(t *testing.T) {
	ctx := context.Background()

	t.Run("a flow without the emailed code", func(t *testing.T) {
		s, _, sender := emailCodeService(t, func(flow *model.LoginFlow) {
			flow.Steps = model.StepList{model.StepIdentifier, model.StepPassword}
		})
		if _, err := s.StartEmailSignIn(ctx, EmailStart{Email: "ada@example.com"}, emailClient); !errors.Is(err, authreq.ErrEmailCodeNotOffered) {
			t.Errorf("starting = %v, want %v", err, authreq.ErrEmailCodeNotOffered)
		}
		if sender.count() != 0 {
			t.Error("a code was sent")
		}
	})

	t.Run("a new address where sign-ups are closed", func(t *testing.T) {
		s, st, sender := emailCodeService(t, func(flow *model.LoginFlow) { flow.AllowRegistration = false })

		// The code still goes: whether the address has an account is told
		// only to whoever holds it.
		challenge := startEmail(t, s, "stranger@example.com")
		if _, err := submitEmail(s, challenge.Handle, sender.codeFor(t, 1, "stranger@example.com")); !errors.Is(err, authreq.ErrRegistrationClosed) {
			t.Errorf("the right code = %v, want %v", err, authreq.ErrRegistrationClosed)
		}
		if _, err := st.UserByEmail(ctx, "stranger@example.com"); !errors.Is(err, store.ErrNotFound) {
			t.Errorf("an account was made: %v", err)
		}
	})

	t.Run("a blocked account", func(t *testing.T) {
		s, st, sender := emailCodeService(t, nil)
		blocked := &model.User{Email: "blocked@example.com", IsActive: true, IsBlocked: true, IsEmailVerified: true, Data: map[string]any{}}
		if err := st.CreateUser(ctx, blocked); err != nil {
			t.Fatal(err)
		}
		challenge := startEmail(t, s, "blocked@example.com")
		if result, err := submitEmail(s, challenge.Handle, sender.codeFor(t, 1, "blocked@example.com")); err == nil {
			t.Errorf("a blocked account signed in: %+v", result)
		}
	})

	t.Run("a wrong code, then too many", func(t *testing.T) {
		s, st, sender := emailCodeService(t, nil)
		settings, err := st.OTPSettings(ctx)
		if err != nil {
			t.Fatal(err)
		}
		challenge := startEmail(t, s, "guess@example.com")
		right := sender.codeFor(t, 1, "guess@example.com")

		for i := range settings.MaxAttempts {
			want := authreq.ErrCodeInvalid
			if i == settings.MaxAttempts-1 {
				want = authreq.ErrCodeAttemptsUsed
			}
			if _, err := submitEmail(s, challenge.Handle, wrongCode(right, i)); !errors.Is(err, want) {
				t.Fatalf("wrong code %d = %v, want %v", i+1, err, want)
			}
		}
		if _, err := submitEmail(s, challenge.Handle, right); !errors.Is(err, authreq.ErrCodeExpired) {
			t.Errorf("the right code after the guesses = %v, want %v", err, authreq.ErrCodeExpired)
		}
	})
}

// An address gets at most one code every resend wait, however many sign-ins
// are started for it; a resend replaces the code, and the old one stops
// working.
func TestLiveEmailCodeResend(t *testing.T) {
	ctx := context.Background()
	s, st, sender := emailCodeService(t, nil)
	if _, err := st.UpdateOTPSettings(ctx, func(settings *model.OTPSettings) (bool, error) {
		settings.ResendSeconds = 60
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}

	challenge := startEmail(t, s, "ada@example.com")
	first := sender.codeFor(t, 1, "ada@example.com")

	if _, err := s.StartEmailSignIn(ctx, EmailStart{Email: "ada@example.com"}, emailClient); !errors.Is(err, authreq.ErrCodeTooSoon) {
		t.Errorf("a second start at once = %v, want %v", err, authreq.ErrCodeTooSoon)
	}
	if _, err := s.ResendLoginCode(ctx, challenge.Handle, emailClient); !errors.Is(err, authreq.ErrCodeTooSoon) {
		t.Errorf("a resend at once = %v, want %v", err, authreq.ErrCodeTooSoon)
	}

	s.now = func() time.Time { return time.Now().Add(61 * time.Second) }
	if _, err := s.ResendLoginCode(ctx, challenge.Handle, emailClient); err != nil {
		t.Fatalf("a resend after the wait = %v", err)
	}
	second := sender.codeFor(t, 2, "ada@example.com")

	if first != second {
		if _, err := submitEmail(s, challenge.Handle, first); !errors.Is(err, authreq.ErrCodeInvalid) {
			t.Errorf("the replaced code = %v, want %v", err, authreq.ErrCodeInvalid)
		}
	}
	if _, err := submitEmail(s, challenge.Handle, second); err != nil {
		t.Errorf("the new code = %v", err)
	}
}

// A password sign-in no longer waits for an emailed code: the code is a way
// in of its own, and a second factor is what follows a password.
func TestLiveAPasswordSignInSendsNoCode(t *testing.T) {
	ctx := context.Background()
	s, st, sender := emailCodeService(t, nil)

	hash, err := model.HashPassword("ada-password-long-1")
	if err != nil {
		t.Fatal(err)
	}
	owner := &model.User{Email: "ada@example.com", PasswordHash: hash, IsActive: true, IsEmailVerified: true, Data: map[string]any{}}
	if err := st.CreateUser(ctx, owner); err != nil {
		t.Fatal(err)
	}

	result, err := s.SignIn(ctx, "ada@example.com", "ada-password-long-1", "", emailClient)
	if err != nil {
		t.Fatalf("SignIn() = %v", err)
	}
	if result.Session == nil {
		t.Fatalf("no session: %+v", result)
	}
	time.Sleep(50 * time.Millisecond)
	if sender.count() != 0 {
		t.Error("a password sign-in emailed a code")
	}
}
