package signin

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/phone"
)

// While developing, an emailed code is zeros and is not mailed, and the
// next may be asked for at once, however long the panel says to wait; the
// code is still checked, and still used once.
func TestLiveDevelopmentEmailCodesAreFixedAndNotMailed(t *testing.T) {
	ctx := context.Background()
	s, st, sender := emailCodeService(t, nil)
	s.development = true
	if _, err := st.UpdateOTPSettings(ctx, func(settings *model.OTPSettings) (bool, error) {
		settings.ResendSeconds = 60
		return true, nil
	}); err != nil {
		t.Fatal(err)
	}
	settings, err := st.OTPSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	fixed := model.DevelopmentOTPCode(settings.CodeLength)

	for round := range 2 {
		challenge := startEmail(t, s, "dev@example.com")
		if challenge.ResendAfter != 0 {
			t.Errorf("round %d: resend_after = %d, want no wait while developing", round, challenge.ResendAfter)
		}
		if _, err := submitEmail(s, challenge.Handle, "1"+fixed[1:]); !errors.Is(err, authreq.ErrCodeInvalid) {
			t.Errorf("round %d: a wrong code = %v, want %v", round, err, authreq.ErrCodeInvalid)
		}
		if _, err := submitEmail(s, challenge.Handle, fixed); err != nil {
			t.Fatalf("round %d: the fixed code = %v", round, err)
		}
		if _, err := submitEmail(s, challenge.Handle, fixed); !errors.Is(err, authreq.ErrCodeExpired) {
			t.Errorf("round %d: the fixed code again = %v, want %v", round, err, authreq.ErrCodeExpired)
		}
	}

	// Mail goes out on its own goroutine; give it the time it would take.
	time.Sleep(100 * time.Millisecond)
	if sent := sender.count(); sent != 0 {
		t.Errorf("%d emails were sent, want none while developing", sent)
	}
}

// While developing, phone sign-in needs no Telegram or WhatsApp: both are
// offered, nothing is sent, and the code is zeros.
func TestLiveDevelopmentPhoneCodesAreFixedAndNotSent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, st, _ := phoneService(t, nil, time.Minute)
	s.development = true
	s.phone = phone.Development{Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	settings, err := st.OTPSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	fixed := model.DevelopmentOTPCode(min(settings.CodeLength, model.MaxPhoneCodeLength))

	for round := range 2 {
		challenge, err := s.StartPhoneSignIn(ctx, PhoneStart{Phone: number, Channel: model.PhoneWhatsApp}, authreq.Client{IP: "203.0.113.7"})
		if err != nil {
			t.Fatalf("round %d: StartPhoneSignIn() = %v", round, err)
		}
		if _, err := submit(s, challenge.Handle, fixed); err != nil {
			t.Fatalf("round %d: the fixed code = %v", round, err)
		}
	}

	if _, err := st.UserByPhone(ctx, number); err != nil {
		t.Errorf("no account was made for the number: %v", err)
	}
}
