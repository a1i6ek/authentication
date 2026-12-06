package phonesettings

import (
	"time"

	"github.com/a1i6ek/authentication/internal/model"
)

// settingsResponse is built by hand so a token never leaves; only whether one
// is stored is said.
type settingsResponse struct {
	TelegramEnabled           bool              `json:"telegram_enabled"`
	HasTelegramToken          bool              `json:"has_telegram_token"`
	WhatsAppEnabled           bool              `json:"whatsapp_enabled"`
	WhatsAppPhoneNumberID     string            `json:"whatsapp_phone_number_id"`
	HasWhatsAppToken          bool              `json:"has_whatsapp_token"`
	WhatsAppTemplate          string            `json:"whatsapp_template"`
	WhatsAppLanguage          string            `json:"whatsapp_language"`
	WhatsAppTemplateLanguages map[string]string `json:"whatsapp_template_languages"`
	Countries                 []string          `json:"countries"`
	DefaultCountry            string            `json:"default_country"`

	// What Meta's dashboard asks for to post the WhatsApp webhook, and what
	// it last posted: when, and the last failure it reported.
	HasWhatsAppAppSecret bool       `json:"has_whatsapp_app_secret"`
	WhatsAppCallbackURL  string     `json:"whatsapp_callback_url"`
	WhatsAppVerifyToken  string     `json:"whatsapp_verify_token"`
	WhatsAppReportedAt   *time.Time `json:"whatsapp_reported_at"`
	WhatsAppFailure      string     `json:"whatsapp_failure"`
	WhatsAppFailedAt     *time.Time `json:"whatsapp_failed_at"`

	// Channels are the ways a code can be sent now: switched on and complete.
	Channels []model.PhoneChannel `json:"channels"`
}

type response struct {
	Phone settingsResponse `json:"phone"`
}

// webhook is what Meta's dashboard is given for the WhatsApp webhook. The
// verify token is shown, not kept secret: it only proves to Meta that the
// callback URL is ours, and a post is taken only with the app's signature.
type webhook struct {
	callbackURL string
	verifyToken string
}

func newResponse(settings model.PhoneSettings, hook webhook) response {
	return response{Phone: settingsResponse{
		TelegramEnabled:           settings.TelegramEnabled,
		HasTelegramToken:          len(settings.TelegramToken) > 0,
		WhatsAppEnabled:           settings.WhatsAppEnabled,
		WhatsAppPhoneNumberID:     settings.WhatsAppPhoneNumberID,
		HasWhatsAppToken:          len(settings.WhatsAppToken) > 0,
		WhatsAppTemplate:          settings.WhatsAppTemplate,
		WhatsAppLanguage:          settings.WhatsAppLanguage,
		WhatsAppTemplateLanguages: templateLanguagesOf(settings),
		Countries:                 settings.AllowedCountries(),
		DefaultCountry:            settings.DefaultCountry,
		HasWhatsAppAppSecret:      len(settings.WhatsAppAppSecret) > 0,
		WhatsAppCallbackURL:       hook.callbackURL,
		WhatsAppVerifyToken:       hook.verifyToken,
		WhatsAppReportedAt:        settings.WhatsAppReportedAt,
		WhatsAppFailure:           settings.WhatsAppFailure,
		WhatsAppFailedAt:          settings.WhatsAppFailedAt,
		Channels:                  settings.Channels(),
	}}
}

// templateLanguagesOf is never nil, so the page always gets an object.
func templateLanguagesOf(settings model.PhoneSettings) map[string]string {
	if settings.WhatsAppTemplateLanguages == nil {
		return map[string]string{}
	}
	return settings.WhatsAppTemplateLanguages
}
