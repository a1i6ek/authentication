// Package signin is how users sign in and manage their own account:
// sessions, passwords, registration, resets, verification, login codes,
// second factors, passkeys and the throttle. Administrators sign in through
// admin.
package signin

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/config"
	"github.com/a1i6ek/id/internal/crypto/jose"
	"github.com/a1i6ek/id/internal/mail"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/outbound"
	"github.com/a1i6ek/id/internal/passkey"
	"github.com/a1i6ek/id/internal/phone"
	"github.com/a1i6ek/id/internal/store"
)

type Service struct {
	store      *store.Store
	mail       mail.Sender
	phone      phone.Sender
	log        *slog.Logger
	accountURL string

	sealer   *jose.Sealer
	webauthn *webauthn.WebAuthn

	// pwnedURL is the breached-password range API, "" when the check is
	// off; breachClient reaches it, held to the outbound rules.
	pwnedURL     string
	breachClient *http.Client

	authreq *authreq.Service

	// development signs in with fixed codes, sends none and has no resend
	// wait (config.Development); the config allows it only on loopback.
	development bool

	now func() time.Time
}

func New(cfg config.Config, st *store.Store, sealer *jose.Sealer, mailer mail.Sender, log *slog.Logger, requests *authreq.Service) (*Service, error) {
	passkeys, err := passkey.RelyingParty(cfg.AccountURL, cfg.PasskeyRPID)
	if err != nil {
		return nil, err
	}

	return &Service{
		store:        st,
		mail:         mailer,
		phone:        phoneSender(cfg, st, sealer, log),
		log:          log,
		accountURL:   cfg.AccountURL,
		sealer:       sealer,
		webauthn:     passkeys,
		pwnedURL:     cfg.PwnedPasswordsURL,
		breachClient: outbound.NewFederationClient(breachTimeout, outbound.OnLoopback(cfg.Issuer)),
		authreq:      requests,
		development:  cfg.Development(),
		now:          time.Now,
	}, nil
}

// phoneSender sends codes through the channels set up in the panel, or,
// while developing, through stand-ins for both that only log.
func phoneSender(cfg config.Config, st *store.Store, sealer *jose.Sealer, log *slog.Logger) phone.Sender {
	if cfg.Development() {
		return phone.Development{Log: log}
	}
	return phone.NewGateway(st, sealer, cfg.Phone.TelegramURL, cfg.Phone.WhatsAppURL)
}

// newOTP makes a sign-in code: a random one, or zeros while developing.
func (s *Service) newOTP(length int) (code, hash string, err error) {
	if s.development {
		code, hash = model.DevelopmentOTP(length)
		return code, hash, nil
	}
	return model.NewOTP(length)
}

// otpSettings are the panel's code settings, with no wait before another
// code while developing, where one signs in and out all day.
func (s *Service) otpSettings(ctx context.Context) (*model.OTPSettings, error) {
	settings, err := s.store.OTPSettings(ctx)
	if err != nil || !s.development {
		return settings, err
	}
	relaxed := *settings
	relaxed.ResendSeconds = 0
	return &relaxed, nil
}
