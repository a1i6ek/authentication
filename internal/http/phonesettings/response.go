package phonesettings

import "github.com/a1i6ek/authentication/internal/model"

// settingsResponse is built by hand so a token never leaves; only whether one
// is stored is said.
type settingsResponse struct {
	TelegramEnabled       bool     `json:"telegram_enabled"`
	HasTelegramToken      bool     `json:"has_telegram_token"`
	WhatsAppEnabled       bool     `json:"whatsapp_enabled"`
	WhatsAppPhoneNumberID string   `json:"whatsapp_phone_number_id"`
	HasWhatsAppToken      bool     `json:"has_whatsapp_token"`
	WhatsAppTemplate      string   `json:"whatsapp_template"`
	WhatsAppLanguage      string   `json:"whatsapp_language"`
	Countries             []string `json:"countries"`
	DefaultCountry        string   `json:"default_country"`

	// Channels are the ways a code can be sent now: switched on and complete.
	Channels []model.PhoneChannel `json:"channels"`
}

type response struct {
	Phone settingsResponse `json:"phone"`
}

func newResponse(settings model.PhoneSettings) response {
	return response{Phone: settingsResponse{
		TelegramEnabled:       settings.TelegramEnabled,
		HasTelegramToken:      len(settings.TelegramToken) > 0,
		WhatsAppEnabled:       settings.WhatsAppEnabled,
		WhatsAppPhoneNumberID: settings.WhatsAppPhoneNumberID,
		HasWhatsAppToken:      len(settings.WhatsAppToken) > 0,
		WhatsAppTemplate:      settings.WhatsAppTemplate,
		WhatsAppLanguage:      settings.WhatsAppLanguage,
		Countries:             settings.AllowedCountries(),
		DefaultCountry:        settings.DefaultCountry,
		Channels:              settings.Channels(),
	}}
}
