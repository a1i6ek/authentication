package model

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

// A phone number is kept in E.164 form: "+", the country code, then the
// number, with nothing between. What people type is brought to it by
// NormalizePhone; the column's check holds the rest to it.
var e164 = regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`)

// ErrPhoneInvalid is a number that is not an international one.
var ErrPhoneInvalid = errors.New("a phone number must start with + and the country code, such as +996 555 123 456")

// NormalizePhone brings a typed number to E.164: spaces, dashes, dots and
// brackets go, and a leading 00 is the international prefix. A number
// without its country code is refused rather than guessed at.
func NormalizePhone(typed string) (string, error) {
	var b strings.Builder
	for i, r := range strings.TrimSpace(typed) {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '+' && i == 0:
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '.' || r == '(' || r == ')' || r == ' ':
		default:
			return "", ErrPhoneInvalid
		}
	}

	phone := b.String()
	if strings.HasPrefix(phone, "00") {
		phone = "+" + phone[2:]
	}
	if !e164.MatchString(phone) {
		return "", ErrPhoneInvalid
	}

	return phone, nil
}

// MaskPhone shows enough of a number to recognise one's own: the country
// code's first digits and the last two.
func MaskPhone(phone string) string {
	if len(phone) < 6 {
		return phone
	}
	return phone[:3] + strings.Repeat("•", len(phone)-5) + phone[len(phone)-2:]
}

// PhoneChannel is how a code reaches a phone.
type PhoneChannel string

const (
	PhoneTelegram PhoneChannel = "telegram"
	PhoneWhatsApp PhoneChannel = "whatsapp"
)

var PhoneChannels = []PhoneChannel{PhoneTelegram, PhoneWhatsApp}

func IsPhoneChannel(value PhoneChannel) bool {
	return slices.Contains(PhoneChannels, value)
}

// MaxPhoneCodeLength is the longest code Telegram's gateway takes: a code
// sent to a phone is the OTP settings' length, at most this.
const MaxPhoneCodeLength = 8

// PhoneCode is a sign-in, or a sign-up, waiting for the code sent to a
// number. Like a LoginCode, the page holds the handle and the code alone is
// useless without it. It names a number, not a user: the code proves the
// number, and whose account that is is looked up only then, so the answer
// is the same for a number that has an account and one that does not.
type PhoneCode struct {
	Base

	HandleHash string `gorm:"size:64;uniqueIndex;not null"`

	CodeHash string `gorm:"size:64;not null"`

	Phone string `gorm:"size:20;not null"`

	Channel PhoneChannel `gorm:"type:varchar(16);not null;check:chk_phone_codes_channel,channel IN ('telegram','whatsapp')"`

	Request string `gorm:"size:64;not null;default:''"`

	RememberMe bool `gorm:"not null"`

	// Attempts is how many codes have been typed, each counted before it is
	// compared.
	Attempts int `gorm:"not null"`

	SentAt time.Time `gorm:"not null"`

	ExpiresAt time.Time `gorm:"not null;index"`
	UsedAt    *time.Time
}

func (PhoneCode) TableName() string {
	return "phone_codes"
}

func (c PhoneCode) Usable(now time.Time, maxAttempts int) bool {
	return c.UsedAt == nil && now.Before(c.ExpiresAt) && c.Attempts < maxAttempts
}

// MatchesOTP reports whether a typed code is the one sent, in constant time.
func (c PhoneCode) MatchesOTP(typed string) bool {
	return LoginCode{CodeHash: c.CodeHash}.MatchesOTP(typed)
}

// PhoneSettings is how codes reach phones: Telegram's verification gateway,
// WhatsApp's Cloud API, or both. Each is offered on the sign-in page only
// while it is switched on and has what it needs to send.
type PhoneSettings struct {
	Base

	TelegramEnabled bool `gorm:"not null" json:"telegram_enabled"`
	// TelegramToken is the gateway's API token, sealed.
	TelegramToken []byte `gorm:"type:bytea" json:"-"`

	WhatsAppEnabled bool `gorm:"column:whatsapp_enabled;not null" json:"whatsapp_enabled"`
	// WhatsAppPhoneNumberID is the sending number's id in Meta's WhatsApp
	// Manager, not the number itself.
	WhatsAppPhoneNumberID string `gorm:"column:whatsapp_phone_number_id;size:64;not null;default:''" json:"whatsapp_phone_number_id"`
	// WhatsAppToken is the Cloud API access token, sealed.
	WhatsAppToken []byte `gorm:"column:whatsapp_token;type:bytea" json:"-"`
	// WhatsAppTemplate is an approved authentication template with a copy-code
	// button, and WhatsAppLanguage the language it was approved in.
	WhatsAppTemplate string `gorm:"column:whatsapp_template;size:512;not null;default:''" json:"whatsapp_template"`
	WhatsAppLanguage string `gorm:"column:whatsapp_language;size:16;not null;default:''" json:"whatsapp_language"`
	// WhatsAppTemplateLanguages are the template's language for a sign-in
	// page's language, such as ru for Russian pages: a code goes in the
	// language of the page it was asked for on. A page language not listed
	// gets WhatsAppLanguage.
	WhatsAppTemplateLanguages map[string]string `gorm:"column:whatsapp_template_languages;type:jsonb;serializer:json;not null;default:'{}'" json:"whatsapp_template_languages"`
	// WhatsAppAppSecret is the Meta app's secret, sealed. Meta signs every
	// webhook with it (X-Hub-Signature-256); without it none is taken.
	WhatsAppAppSecret []byte `gorm:"column:whatsapp_app_secret;type:bytea" json:"-"`
	// WhatsAppReportedAt is when Meta's webhook last reported on a message,
	// and WhatsAppFailure the last failure it reported, at WhatsAppFailedAt.
	// Written by the webhook alone (store.RecordWhatsAppReport).
	WhatsAppReportedAt *time.Time `gorm:"column:whatsapp_reported_at" json:"-"`
	WhatsAppFailure    string     `gorm:"column:whatsapp_failure;size:512;not null;default:''" json:"-"`
	WhatsAppFailedAt   *time.Time `gorm:"column:whatsapp_failed_at" json:"-"`

	// Countries are the regions (ISO 3166-1 alpha-2, such as KG) whose
	// numbers may sign in, in the order the number field lists them; empty
	// lets every one. DefaultCountry is the one the field starts on.
	Countries      []string `gorm:"type:jsonb;serializer:json;not null;default:'[]'" json:"countries"`
	DefaultCountry string   `gorm:"size:2;not null;default:''" json:"default_country"`
}

func (PhoneSettings) TableName() string {
	return "phone_settings"
}

// DefaultPhoneSettings sends nothing: phone sign-in waits for a channel.
func DefaultPhoneSettings() PhoneSettings {
	return PhoneSettings{WhatsAppLanguage: "en", WhatsAppTemplateLanguages: map[string]string{}, Countries: []string{}}
}

// AllowedCountries are the countries whose numbers may sign in, never nil:
// empty for every one.
func (p PhoneSettings) AllowedCountries() []string {
	if p.Countries == nil {
		return []string{}
	}
	return p.Countries
}

// WhatsAppLanguageFor is the template language for a code asked for on a
// page in pageLanguage: the one set for it, else for its base language (ru
// for ru-KZ), else WhatsAppLanguage.
func (p PhoneSettings) WhatsAppLanguageFor(pageLanguage string) string {
	if language, set := p.WhatsAppTemplateLanguages[pageLanguage]; set {
		return language
	}
	if base, _, found := strings.Cut(pageLanguage, "-"); found {
		if language, set := p.WhatsAppTemplateLanguages[base]; set {
			return language
		}
	}
	return p.WhatsAppLanguage
}

// AllowsNumber says whether a number in E.164 form is from a country whose
// numbers may sign in.
func (p PhoneSettings) AllowsNumber(number string) bool {
	return len(p.Countries) == 0 || slices.Contains(p.Countries, PhoneCountry(number))
}

var (
	whatsAppNumberID = regexp.MustCompile(`^[0-9]{1,64}$`)
	whatsAppTemplate = regexp.MustCompile(`^[a-z0-9_]{1,512}$`)
	whatsAppLanguage = regexp.MustCompile(`^[a-z]{2,3}(_[A-Z]{2})?$`)
)

func (p PhoneSettings) Validate() error {
	if p.WhatsAppPhoneNumberID != "" && !whatsAppNumberID.MatchString(p.WhatsAppPhoneNumberID) {
		return fmt.Errorf("whatsapp_phone_number_id must be the number's id from WhatsApp Manager: digits only")
	}
	if p.WhatsAppTemplate != "" && !whatsAppTemplate.MatchString(p.WhatsAppTemplate) {
		return fmt.Errorf("whatsapp_template must be a template's name: lower case letters, digits and underscores")
	}
	if !whatsAppLanguage.MatchString(p.WhatsAppLanguage) {
		return fmt.Errorf("whatsapp_language must be a language code WhatsApp knows, such as en or en_US")
	}

	if len(p.WhatsAppTemplateLanguages) > 50 {
		return fmt.Errorf("whatsapp_template_languages holds at most 50 languages")
	}
	for page, language := range p.WhatsAppTemplateLanguages {
		if !languageCodePattern.MatchString(page) {
			return fmt.Errorf("whatsapp_template_languages: %q is not a page language such as ru", page)
		}
		if !whatsAppLanguage.MatchString(language) {
			return fmt.Errorf("whatsapp_template_languages: %q is not a language WhatsApp knows, such as ru or en_US", language)
		}
	}

	seen := map[string]bool{}
	for _, country := range p.Countries {
		if !IsPhoneCountry(country) {
			return fmt.Errorf("countries must be region codes such as KG or RU: %q is not one", country)
		}
		if seen[country] {
			return fmt.Errorf("countries lists %s twice", country)
		}
		seen[country] = true
	}
	if p.DefaultCountry != "" {
		if !IsPhoneCountry(p.DefaultCountry) {
			return fmt.Errorf("default_country must be a region code such as KG: %q is not one", p.DefaultCountry)
		}
		if len(p.Countries) > 0 && !seen[p.DefaultCountry] {
			return fmt.Errorf("default_country must be one of the countries allowed")
		}
	}

	if p.TelegramEnabled && len(p.TelegramToken) == 0 {
		return fmt.Errorf("telegram_token is required to send codes by Telegram")
	}
	if p.WhatsAppEnabled {
		switch {
		case p.WhatsAppPhoneNumberID == "":
			return fmt.Errorf("whatsapp_phone_number_id is required to send codes by WhatsApp")
		case len(p.WhatsAppToken) == 0:
			return fmt.Errorf("whatsapp_token is required to send codes by WhatsApp")
		case p.WhatsAppTemplate == "":
			return fmt.Errorf("whatsapp_template is required to send codes by WhatsApp")
		}
	}

	return nil
}

// Channels are the ways a code can be sent now, in the order offered.
func (p PhoneSettings) Channels() []PhoneChannel {
	channels := []PhoneChannel{}
	if p.TelegramEnabled && len(p.TelegramToken) > 0 {
		channels = append(channels, PhoneTelegram)
	}
	if p.WhatsAppEnabled && p.WhatsAppPhoneNumberID != "" && len(p.WhatsAppToken) > 0 && p.WhatsAppTemplate != "" {
		channels = append(channels, PhoneWhatsApp)
	}
	return channels
}
