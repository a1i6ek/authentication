package app

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/a1i6ek/authentication/internal/config"
	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/database/databasetest"
	"github.com/a1i6ek/authentication/internal/mail"
	"github.com/a1i6ek/authentication/internal/store"
)

// A company that copies the project names itself and its mail server in its
// configuration: the server starts with them, refuses details the console
// would refuse, and sends mail under the company's name when the sender has
// none of its own.
func TestLiveTheCompanyAndItsMailComeFromConfiguration(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	st := store.New(db)
	ctx := context.Background()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	sealer, err := jose.NewSealer("the-secret-key-for-seeding-0123456789abcdefghij")
	if err != nil {
		t.Fatal(err)
	}

	company := config.Organization{
		Name: "Acme Inc", SupportEmail: "help@acme.example", SupportPhone: "+996 555 123456",
		TermsURL: "https://acme.example/terms", PrivacyURL: "https://acme.example/privacy", Timezone: "Asia/Bishkek",
	}
	server := config.Mail{Host: "smtp.acme.example", Port: 465, Username: "mailer", Password: "hunter22", From: "no-reply@acme.example"}

	cfg := config.Config{Organization: company, Mail: server}
	if err := seed(ctx, log, cfg, st, sealer); err != nil {
		t.Fatal(err)
	}

	organization, err := st.Organization(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := config.Organization{
		Name: organization.Name, SupportEmail: organization.SupportEmail, SupportPhone: organization.SupportPhone,
		TermsURL: organization.TermsURL, PrivacyURL: organization.PrivacyURL, Timezone: organization.Timezone,
	}
	if got != company {
		t.Errorf("organization = %+v, want %+v", got, company)
	}

	settings, err := mail.FromStore(st, sealer)(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !settings.Enabled || settings.Host != server.Host || settings.Port != 465 || settings.Encryption != mail.TLS ||
		settings.Username != server.Username || settings.Password != server.Password {
		t.Errorf("mail settings = %+v, want the server configured, with its password", settings)
	}
	if from := settings.From().String(); from != `"Acme Inc" <no-reply@acme.example>` {
		t.Errorf("mail is from %s, want the organisation's name on the configured address", from)
	}

	// Sealing is never the same twice: a start with the same password leaves
	// the stored one as it was.
	sealed := mailPassword(t, st)
	if err := seed(ctx, log, cfg, st, sealer); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(mailPassword(t, st), sealed) {
		t.Error("starting again with the same password sealed it anew")
	}

	tests := []struct {
		name    string
		company config.Organization
		want    string
	}{
		{"an address that is no address", config.Organization{SupportEmail: "help"}, "support_email"},
		{"a zone that does not exist", config.Organization{Timezone: "Mars/Olympus"}, "timezone"},
		{"a terms link that is no link", config.Organization{TermsURL: "acme terms"}, "terms_url"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := seed(ctx, log, config.Config{Organization: tt.company, Mail: server}, st, sealer)
			if err == nil || !strings.Contains(err.Error(), "AUTH_ORGANIZATION_") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("seed = %v, want it refused, naming AUTH_ORGANIZATION_* and %s", err, tt.want)
			}
		})
	}
}

func mailPassword(t *testing.T, st *store.Store) []byte {
	t.Helper()

	settings, err := st.MailSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return settings.Password
}
