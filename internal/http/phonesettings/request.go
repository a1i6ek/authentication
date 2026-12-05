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
}

// testRequest sends one code to a number by one channel, with the form's
// settings over the stored ones.
type testRequest struct {
	Phone   string `json:"phone"`
	Channel string `json:"channel"`

	settingsRequest
}
