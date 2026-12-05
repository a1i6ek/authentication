package phonesettings

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/http/respond"
	"github.com/a1i6ek/authentication/internal/model"
)

// sealer is the one these tests seal tokens with. The key is only ever used
// here.
func sealer(t *testing.T) *jose.Sealer {
	t.Helper()

	s, err := jose.NewSealer("a test key that is long enough to be one")
	if err != nil {
		t.Fatalf("NewSealer() = %v", err)
	}
	return s
}

func text(s string) *string { return &s }
func flag(b bool) *bool     { return &b }

// A save keeps what it leaves out, seals what is typed to its own column,
// says which settings moved, and refuses a channel switched on without what
// it needs.
func TestSettingsRequestApplyTo(t *testing.T) {
	base := model.PhoneSettings{Base: model.Base{ID: uuid.New()}, WhatsAppLanguage: "en"}
	telegramToken, err := sealer(t).SealFor(base.TelegramTokenWhere(), []byte("stored telegram token"))
	if err != nil {
		t.Fatalf("SealFor() = %v", err)
	}
	withTelegram := base
	withTelegram.TelegramEnabled = true
	withTelegram.TelegramToken = telegramToken

	tests := []struct {
		name     string
		stored   model.PhoneSettings
		request  settingsRequest
		changed  []string
		invalid  bool
		channels []model.PhoneChannel
		// telegram is the Telegram token the saved settings open to.
		telegram string
	}{
		{
			name:     "nothing sent changes nothing",
			stored:   withTelegram,
			changed:  []string{},
			channels: []model.PhoneChannel{model.PhoneTelegram},
			telegram: "stored telegram token",
		},
		{
			name:     "a new token replaces the stored one",
			stored:   withTelegram,
			request:  settingsRequest{TelegramToken: text("AAH-new-telegram-token")},
			changed:  []string{"telegram_token"},
			channels: []model.PhoneChannel{model.PhoneTelegram},
			telegram: "AAH-new-telegram-token",
		},
		{
			name:    "a channel switched on without its token",
			stored:  base,
			request: settingsRequest{TelegramEnabled: flag(true)},
			invalid: true,
		},
		{
			name:    "clearing the token of a channel that is on",
			stored:  withTelegram,
			request: settingsRequest{TelegramToken: text("")},
			invalid: true,
		},
		{
			name:   "WhatsApp, complete",
			stored: base,
			request: settingsRequest{
				WhatsAppEnabled:       flag(true),
				WhatsAppPhoneNumberID: text("106540352242922"),
				WhatsAppToken:         text("EAAG-token"),
				WhatsAppTemplate:      text("sign_in_code"),
				WhatsAppLanguage:      text("en_US"),
			},
			changed:  []string{"whatsapp_enabled", "whatsapp_phone_number_id", "whatsapp_token", "whatsapp_template", "whatsapp_language"},
			channels: []model.PhoneChannel{model.PhoneWhatsApp},
		},
		{
			name:    "WhatsApp without its template",
			stored:  base,
			request: settingsRequest{WhatsAppEnabled: flag(true), WhatsAppPhoneNumberID: text("106540352242922"), WhatsAppToken: text("EAAG-token")},
			invalid: true,
		},
		{
			name:    "a number id that is a phone number",
			stored:  base,
			request: settingsRequest{WhatsAppPhoneNumberID: text("+996555123456")},
			invalid: true,
		},
		{
			name:    "a token with a line break in it",
			stored:  base,
			request: settingsRequest{TelegramToken: text("one\ntwo")},
			invalid: true,
		},
		{
			name:    "a token far too long",
			stored:  base,
			request: settingsRequest{TelegramToken: text(strings.Repeat("t", maxToken+1))},
			invalid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := tt.stored
			changed, err := tt.request.applyTo(&settings, sealer(t))

			if tt.invalid {
				var fault respond.Fault
				if !errors.As(err, &fault) {
					t.Fatalf("applyTo() = %v, want a refusal", err)
				}
				if !reflect.DeepEqual(settings, tt.stored) {
					t.Error("a refused save changed the settings")
				}
				return
			}
			if err != nil {
				t.Fatalf("applyTo() = %v", err)
			}

			if !reflect.DeepEqual(changed, tt.changed) {
				t.Errorf("changed = %v, want %v", changed, tt.changed)
			}
			if got := settings.Channels(); !reflect.DeepEqual(got, tt.channels) {
				t.Errorf("channels = %v, want %v", got, tt.channels)
			}

			if tt.telegram != "" {
				plain, err := sealer(t).OpenFor(settings.TelegramTokenWhere(), settings.TelegramToken)
				if err != nil || string(plain) != tt.telegram {
					t.Errorf("telegram token = %q, %v; want %q", plain, err, tt.telegram)
				}
				// Sealed to its column: it does not open as the other one.
				if _, err := sealer(t).OpenFor(settings.WhatsAppTokenWhere(), settings.TelegramToken); err == nil {
					t.Error("the Telegram token opens as the WhatsApp token")
				}
			}
		})
	}
}

// A test send counts a token typed into the form, and refuses a channel
// that could not send.
func TestComplete(t *testing.T) {
	whatsApp := model.PhoneSettings{WhatsAppPhoneNumberID: "1065", WhatsAppTemplate: "sign_in_code"}

	tests := []struct {
		name     string
		settings model.PhoneSettings
		channel  model.PhoneChannel
		typed    settingsRequest
		want     bool
	}{
		{"Telegram with a typed token", model.PhoneSettings{}, model.PhoneTelegram, settingsRequest{TelegramToken: text("t")}, true},
		{"Telegram with a stored token", model.PhoneSettings{TelegramToken: []byte("sealed")}, model.PhoneTelegram, settingsRequest{}, true},
		{"Telegram with the stored token cleared", model.PhoneSettings{TelegramToken: []byte("sealed")}, model.PhoneTelegram, settingsRequest{TelegramToken: text("")}, false},
		{"WhatsApp complete", whatsApp, model.PhoneWhatsApp, settingsRequest{WhatsAppToken: text("w")}, true},
		{"WhatsApp without a template", model.PhoneSettings{WhatsAppPhoneNumberID: "1065"}, model.PhoneWhatsApp, settingsRequest{WhatsAppToken: text("w")}, false},
		{"a channel that is neither", whatsApp, model.PhoneChannel("sms"), settingsRequest{}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := complete(tt.settings, tt.channel, tt.typed); got != tt.want {
				t.Errorf("complete() = %v, want %v", got, tt.want)
			}
		})
	}
}
