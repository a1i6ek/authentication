// Package signin is how users sign in and manage their own account:
// sessions, passwords, registration, resets, verification, login codes,
// second factors, passkeys and the throttle. Administrators sign in through
// admin.
package signin

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/a1i6ek/authentication/internal/authreq"
	"github.com/a1i6ek/authentication/internal/config"
	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/mail"
	"github.com/a1i6ek/authentication/internal/outbound"
	"github.com/a1i6ek/authentication/internal/passkey"
	"github.com/a1i6ek/authentication/internal/phone"
	"github.com/a1i6ek/authentication/internal/store"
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
		phone:        phone.NewGateway(st, sealer, cfg.Phone.TelegramURL, cfg.Phone.WhatsAppURL),
		log:          log,
		accountURL:   cfg.AccountURL,
		sealer:       sealer,
		webauthn:     passkeys,
		pwnedURL:     cfg.PwnedPasswordsURL,
		breachClient: outbound.NewFederationClient(breachTimeout, outbound.OnLoopback(cfg.Issuer)),
		authreq:      requests,
		now:          time.Now,
	}, nil
}
