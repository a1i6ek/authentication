package phonesettings

// What this page's record is called in the activity log: there is one.
const (
	targetType = "phone"
	targetID   = "settings"
)

// settingsRequest is a PATCH: nil leaves a setting alone. Tokens are never
// sent to the panel, so an omitted one is kept and "" clears it.
type settingsRequest struct {
	TelegramEnabled       *bool   `json:"telegram_enabled"`
	TelegramToken         *string `json:"telegram_token"`
	WhatsAppEnabled       *bool   `json:"whatsapp_enabled"`
	WhatsAppPhoneNumberID *string `json:"whatsapp_phone_number_id"`
	WhatsAppToken         *string `json:"whatsapp_token"`
	WhatsAppTemplate      *string `json:"whatsapp_template"`
	WhatsAppLanguage      *string `json:"whatsapp_language"`
	// WhatsAppAppSecret is the Meta app's secret, kept like the tokens.
	WhatsAppAppSecret *string `json:"whatsapp_app_secret"`
	// WhatsAppTemplateLanguages replaces the map whole; a page language with
	// "" is left out, so it gets the template language.
	WhatsAppTemplateLanguages *map[string]string `json:"whatsapp_template_languages"`
	// Countries replaces the list whole; [] lets every country.
	Countries      *[]string `json:"countries" validate:"omitempty,max=250"`
	DefaultCountry *string   `json:"default_country"`
}

// testRequest sends one code to a number by one channel, with the form's
// settings over the stored ones.
type testRequest struct {
	Phone   string `json:"phone"`
	Channel string `json:"channel"`
	// Language is the sign-in page's language to try: WhatsApp sends in the
	// template language set for it.
	Language string `json:"language"`

	settingsRequest
}
