package phonesettings

import (
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/http/respond"
	"github.com/a1i6ek/authentication/internal/http/validate"
	"github.com/a1i6ek/authentication/internal/model"
)

// The problems these endpoints answer with.
var (
	testNeedsPhone   = respond.Define(http.StatusBadRequest, "phone_test_needs_phone", respond.Admin)
	testPhoneInvalid = respond.Define(http.StatusBadRequest, "phone_test_phone_invalid", respond.Admin)
	testChannel      = respond.Define(http.StatusBadRequest, "phone_test_channel_unknown", respond.Admin)
	testNotSet       = respond.Define(http.StatusBadRequest, "phone_test_channel_incomplete", respond.Admin)
	testFailed       = respond.Define(http.StatusBadGateway, "phone_test_failed", respond.Admin)
)

// maxToken is far longer than either service's tokens, and keeps a pasted
// page from being sealed and stored.
const maxToken = 1024

// merged is the settings with the request over them, tokens left as stored.
func (r *settingsRequest) merged(settings model.PhoneSettings) model.PhoneSettings {
	updated := settings
	updated.TelegramEnabled = validate.Flag(r.TelegramEnabled, settings.TelegramEnabled)
	updated.WhatsAppEnabled = validate.Flag(r.WhatsAppEnabled, settings.WhatsAppEnabled)
	updated.WhatsAppPhoneNumberID = validate.Text(r.WhatsAppPhoneNumberID, settings.WhatsAppPhoneNumberID)
	updated.WhatsAppTemplate = validate.Text(r.WhatsAppTemplate, settings.WhatsAppTemplate)
	updated.WhatsAppLanguage = validate.Text(r.WhatsAppLanguage, settings.WhatsAppLanguage)
	if r.Countries != nil {
		updated.Countries = make([]string, 0, len(*r.Countries))
		for _, country := range *r.Countries {
			updated.Countries = append(updated.Countries, strings.ToUpper(strings.TrimSpace(country)))
		}
	}
	if r.WhatsAppTemplateLanguages != nil {
		updated.WhatsAppTemplateLanguages = map[string]string{}
		for page, language := range *r.WhatsAppTemplateLanguages {
			if language = strings.TrimSpace(language); language != "" {
				updated.WhatsAppTemplateLanguages[strings.TrimSpace(page)] = language
			}
		}
	}
	if r.DefaultCountry != nil {
		updated.DefaultCountry = strings.ToUpper(strings.TrimSpace(*r.DefaultCountry))
	}
	return updated
}

func (r *settingsRequest) tokensValid() error {
	for _, token := range []*string{r.TelegramToken, r.WhatsAppToken, r.WhatsAppAppSecret} {
		if token != nil && (len(*token) > maxToken || strings.ContainsAny(*token, " \r\n\t")) {
			return respond.Invalid("a token is one line without spaces, at most 1024 characters")
		}
	}
	return nil
}

func (r *settingsRequest) applyTo(settings *model.PhoneSettings, sealer *jose.Sealer) ([]string, error) {
	if err := r.tokensValid(); err != nil {
		return nil, err
	}

	updated := r.merged(*settings)
	// A first save makes the row: its id is given now, so the tokens are
	// sealed to it.
	if updated.ID == uuid.Nil {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		updated.ID = id
	}

	telegramChanged, err := seal(r.TelegramToken, &updated.TelegramToken, settings.TelegramToken, sealer, updated.TelegramTokenWhere())
	if err != nil {
		return nil, err
	}
	whatsAppChanged, err := seal(r.WhatsAppToken, &updated.WhatsAppToken, settings.WhatsAppToken, sealer, updated.WhatsAppTokenWhere())
	if err != nil {
		return nil, err
	}

	appSecretChanged, err := seal(r.WhatsAppAppSecret, &updated.WhatsAppAppSecret, settings.WhatsAppAppSecret, sealer, updated.WhatsAppAppSecretWhere())
	if err != nil {
		return nil, err
	}

	if err := updated.Validate(); err != nil {
		return nil, respond.Invalid(err.Error())
	}

	changed := []string{}
	for _, field := range []struct {
		name  string
		moved bool
	}{
		{"telegram_enabled", updated.TelegramEnabled != settings.TelegramEnabled},
		{"telegram_token", telegramChanged},
		{"whatsapp_enabled", updated.WhatsAppEnabled != settings.WhatsAppEnabled},
		{"whatsapp_phone_number_id", updated.WhatsAppPhoneNumberID != settings.WhatsAppPhoneNumberID},
		{"whatsapp_token", whatsAppChanged},
		{"whatsapp_template", updated.WhatsAppTemplate != settings.WhatsAppTemplate},
		{"whatsapp_language", updated.WhatsAppLanguage != settings.WhatsAppLanguage},
		{"whatsapp_app_secret", appSecretChanged},
		{"whatsapp_template_languages", !maps.Equal(updated.WhatsAppTemplateLanguages, settings.WhatsAppTemplateLanguages)},
		{"countries", !slices.Equal(updated.Countries, settings.Countries)},
		{"default_country", updated.DefaultCountry != settings.DefaultCountry},
	} {
		if field.moved {
			changed = append(changed, field.name)
		}
	}

	*settings = updated

	return changed, nil
}

// seal writes a typed token, sealed to its row and column: nothing typed
// keeps the stored one, "" clears it.
func seal(typed *string, into *[]byte, stored []byte, sealer *jose.Sealer, where jose.Context) (bool, error) {
	switch {
	case typed == nil:
		return false, nil
	case *typed == "":
		*into = nil
		return len(stored) > 0, nil
	}

	sealed, err := sealer.SealFor(where, []byte(*typed))
	if err != nil {
		return false, err
	}
	*into = sealed
	return true, nil
}
