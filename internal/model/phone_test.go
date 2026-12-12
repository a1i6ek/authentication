package model

import (
	"errors"
	"slices"
	"testing"
	"time"
)

func TestNormalizePhoneTakesInternationalNumbersOnly(t *testing.T) {
	tests := []struct {
		typed string
		want  string
		err   error
	}{
		{"+996 555 123 456", "+996555123456", nil},
		{"+1 (415) 555-0132", "+14155550132", nil},
		{"00996.555.123.456", "+996555123456", nil},
		{" +44 20 7946 0958 ", "+442079460958", nil},
		{"0555 123 456", "", ErrPhoneInvalid},
		{"555123456", "", ErrPhoneInvalid},
		{"+0996555123456", "", ErrPhoneInvalid},
		{"+99655512345678901", "", ErrPhoneInvalid},
		{"+12345", "", ErrPhoneInvalid},
		{"+996 555 12a 456", "", ErrPhoneInvalid},
		{"+996+555123456", "", ErrPhoneInvalid},
		{"", "", ErrPhoneInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.typed, func(t *testing.T) {
			got, err := NormalizePhone(tt.typed)
			if got != tt.want || !errors.Is(err, tt.err) {
				t.Errorf("NormalizePhone(%q) = %q, %v; want %q, %v", tt.typed, got, err, tt.want, tt.err)
			}
		})
	}
}

// A masked number is recognisable to its owner and tells a stranger little:
// the country and the last two digits.
func TestMaskPhoneKeepsTheCountryAndTheLastDigits(t *testing.T) {
	if got := MaskPhone("+996555123456"); got != "+99••••••••56" {
		t.Errorf("MaskPhone = %q", got)
	}
}

func TestPhoneSettingsOfferOnlyChannelsThatCanSend(t *testing.T) {
	token := []byte("sealed")
	whatsApp := PhoneSettings{
		WhatsAppEnabled: true, WhatsAppPhoneNumberID: "106540352242922", WhatsAppToken: token,
		WhatsAppTemplate: "sign_in_code", WhatsAppLanguage: "en",
	}

	tests := []struct {
		name     string
		settings PhoneSettings
		channels []PhoneChannel
		invalid  bool
	}{
		{"nothing set up", DefaultPhoneSettings(), []PhoneChannel{}, false},
		{"telegram", PhoneSettings{TelegramEnabled: true, TelegramToken: token, WhatsAppLanguage: "en"}, []PhoneChannel{PhoneTelegram}, false},
		{"telegram switched off", PhoneSettings{TelegramToken: token, WhatsAppLanguage: "en"}, []PhoneChannel{}, false},
		{"telegram without its token", PhoneSettings{TelegramEnabled: true, WhatsAppLanguage: "en"}, []PhoneChannel{}, true},
		{"whatsapp", whatsApp, []PhoneChannel{PhoneWhatsApp}, false},
		{"both", func() PhoneSettings { s := whatsApp; s.TelegramEnabled, s.TelegramToken = true, token; return s }(),
			[]PhoneChannel{PhoneTelegram, PhoneWhatsApp}, false},
		{"whatsapp without its template", func() PhoneSettings { s := whatsApp; s.WhatsAppTemplate = ""; return s }(), []PhoneChannel{}, true},
		{"whatsapp with a number for an id", func() PhoneSettings { s := whatsApp; s.WhatsAppPhoneNumberID = "+996555123456"; return s }(), nil, true},
		{"a template name with spaces", func() PhoneSettings { s := whatsApp; s.WhatsAppTemplate = "Sign in code"; return s }(), nil, true},
		{"a language WhatsApp would not know", func() PhoneSettings { s := whatsApp; s.WhatsAppLanguage = "english"; return s }(), nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.settings.Validate(); (err != nil) != tt.invalid {
				t.Errorf("Validate() = %v, want invalid %v", err, tt.invalid)
			}
			if tt.channels != nil && !slices.Equal(tt.settings.Channels(), tt.channels) {
				t.Errorf("Channels() = %v, want %v", tt.settings.Channels(), tt.channels)
			}
		})
	}
}

// An account is known by its address, else its number, else its username,
// and its way in is proved by whichever of those it signs in with: an
// address when it has one. One with neither signs in only through a social
// provider, which proves who it is each time.
func TestAnAccountWithoutAnAddressIsKnownAndProvedByItsNumber(t *testing.T) {
	tests := []struct {
		name       string
		user       User
		identifier string
		proved     bool
	}{
		{"an address, proved", User{Email: "ada@example.com", IsEmailVerified: true}, "ada@example.com", true},
		{"an address, unproved", User{Email: "ada@example.com"}, "ada@example.com", false},
		{"an unproved address beside a proved number", User{Email: "ada@example.com", Phone: "+996555123456", IsPhoneVerified: true}, "ada@example.com", false},
		{"a number, proved", User{Phone: "+996555123456", IsPhoneVerified: true}, "+996555123456", true},
		{"a number, unproved", User{Phone: "+996555123456"}, "+996555123456", false},
		{"neither, signing in through a provider", User{Username: "user4821"}, "@user4821", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.user.Identifier(); got != tt.identifier {
				t.Errorf("Identifier() = %q, want %q", got, tt.identifier)
			}
			if got := tt.user.FullName(); got != tt.identifier {
				t.Errorf("FullName() without a name = %q, want %q", got, tt.identifier)
			}
			if got := tt.user.ContactProved(); got != tt.proved {
				t.Errorf("ContactProved() = %v, want %v", got, tt.proved)
			}
			if got, want := tt.user.SignsInOnlyThroughProviders(), tt.user.Email == "" && tt.user.Phone == ""; got != want {
				t.Errorf("SignsInOnlyThroughProviders() = %v, want %v", got, want)
			}
		})
	}
}

// The phone scope gives an ID token, and userinfo, the number in E.164 form
// and whether it is proved; an account without an address or a number has
// no such claim rather than an empty one.
func TestIDClaimsForAddressesAndNumbers(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		granted []string
		has     []string
		hasNot  []string
	}{
		{
			name:    "a number, asked for",
			user:    User{Phone: "+996555123456", IsPhoneVerified: true},
			granted: []string{ScopeOpenID, ScopePhone, ScopeEmail},
			has:     []string{"phone_number", "phone_number_verified"},
			hasNot:  []string{"email", "email_verified"},
		},
		{
			name:    "neither, made by a social provider",
			user:    User{Username: "user4821", FirstName: "Ada"},
			granted: []string{ScopeOpenID, ScopeProfile, ScopePhone, ScopeEmail},
			has:     []string{"name", "preferred_username"},
			hasNot:  []string{"email", "email_verified", "phone_number", "phone_number_verified"},
		},
		{
			name:    "a number, not asked for",
			user:    User{Email: "ada@example.com", Phone: "+996555123456"},
			granted: []string{ScopeOpenID, ScopeEmail},
			has:     []string{"email", "email_verified"},
			hasNot:  []string{"phone_number", "phone_number_verified"},
		},
		{
			name:    "the phone scope for an account with no number",
			user:    User{Email: "ada@example.com"},
			granted: []string{ScopeOpenID, ScopePhone},
			hasNot:  []string{"phone_number", "phone_number_verified"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := idClaims(TokenRequest{User: &tt.user, Now: time.Now()}, tt.granted)
			for _, claim := range tt.has {
				if _, ok := claims[claim]; !ok {
					t.Errorf("%s is missing from %v", claim, claims)
				}
			}
			for _, claim := range tt.hasNot {
				if _, ok := claims[claim]; ok {
					t.Errorf("%s = %v, want no such claim", claim, claims[claim])
				}
			}
			if phone, ok := claims["phone_number"]; ok && phone != tt.user.Phone {
				t.Errorf("phone_number = %v, want %s", phone, tt.user.Phone)
			}
		})
	}
}

func TestNormalizeUsername(t *testing.T) {
	tests := []struct {
		typed string
		want  string // "" when refused
	}{
		{"ada", "ada"},
		{"  @Ada.Lovelace_1815 ", "ada.lovelace_1815"},
		{"ab", ""},
		{"_ada", ""},
		{".ada", ""},
		{"ada lovelace", ""},
		{"ada-lovelace", ""},
		{"адa", ""},
		{"a23456789012345678901234567890123", ""},
		{"a2345678901234567890123456789012", "a2345678901234567890123456789012"},
	}

	for _, tt := range tests {
		got, err := NormalizeUsername(tt.typed)
		if tt.want == "" {
			if !errors.Is(err, ErrUsernameInvalid) {
				t.Errorf("NormalizeUsername(%q) = %q, %v; want it refused", tt.typed, got, err)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("NormalizeUsername(%q) = %q, %v; want %q", tt.typed, got, err, tt.want)
		}
	}
}

func TestUsernameBase(t *testing.T) {
	tests := []struct{ email, want string }{
		{"Ada.Lovelace@example.com", "ada.lovelace"},
		{"ada+shop@example.com", "ada"},
		{"grace-hopper@example.com", "grace_hopper"},
		{"_.x@example.com", "x"},
		{"ада@example.com", "user"},
		{"", "user"},
		{"abcdefghijklmnopqrstuvwxyz0123456789@example.com", "abcdefghijklmnopqrstuvwxyz"},
	}
	for _, tt := range tests {
		if got := UsernameBase(tt.email); got != tt.want {
			t.Errorf("UsernameBase(%q) = %q, want %q", tt.email, got, tt.want)
		}
		if got, err := NormalizeUsername(UsernameWithDigits(UsernameBase(tt.email), 11)); err != nil || len(got) > MaxUsernameLength {
			t.Errorf("the base of %q with the most digits = %q, %v; want a username", tt.email, got, err)
		}
	}
}

func TestPhoneCountry(t *testing.T) {
	tests := []struct{ number, want string }{
		{"+996555123456", "KG"},
		{"+79161234567", "RU"},
		{"+77011234567", "KZ"},
		{"+12025550123", "US"},
		{"+14165550123", "CA"},
		{"+999123456789", ""},
	}
	for _, tt := range tests {
		if got := PhoneCountry(tt.number); got != tt.want {
			t.Errorf("PhoneCountry(%s) = %q, want %q", tt.number, got, tt.want)
		}
	}
}

func TestPhoneSettingsAllowNumbersFromTheirCountries(t *testing.T) {
	every := PhoneSettings{}
	some := PhoneSettings{Countries: []string{"KG", "KZ"}}

	for _, tt := range []struct {
		settings PhoneSettings
		number   string
		want     bool
	}{
		{every, "+79161234567", true},
		{some, "+996555123456", true},
		{some, "+77011234567", true},
		{some, "+79161234567", false},
		{some, "+999123456789", false},
	} {
		if got := tt.settings.AllowsNumber(tt.number); got != tt.want {
			t.Errorf("countries %v allow %s = %v, want %v", tt.settings.Countries, tt.number, got, tt.want)
		}
	}
}

func TestPhoneSettingsHoldCountriesToRealOnes(t *testing.T) {
	for _, tt := range []struct {
		name     string
		settings PhoneSettings
		valid    bool
	}{
		{"every country", PhoneSettings{WhatsAppLanguage: "en"}, true},
		{"some, starting on one", PhoneSettings{WhatsAppLanguage: "en", Countries: []string{"KG", "RU"}, DefaultCountry: "RU"}, true},
		{"a default with every country", PhoneSettings{WhatsAppLanguage: "en", DefaultCountry: "KG"}, true},
		{"no such country", PhoneSettings{WhatsAppLanguage: "en", Countries: []string{"XX"}}, false},
		{"lower case", PhoneSettings{WhatsAppLanguage: "en", Countries: []string{"kg"}}, false},
		{"twice", PhoneSettings{WhatsAppLanguage: "en", Countries: []string{"KG", "KG"}}, false},
		{"a default not allowed", PhoneSettings{WhatsAppLanguage: "en", Countries: []string{"KG"}, DefaultCountry: "RU"}, false},
	} {
		if err := tt.settings.Validate(); (err == nil) != tt.valid {
			t.Errorf("%s: Validate() = %v, want valid %v", tt.name, err, tt.valid)
		}
	}
}

func TestWhatsAppLanguageForThePagesLanguage(t *testing.T) {
	settings := PhoneSettings{
		WhatsAppLanguage:          "en_US",
		WhatsAppTemplateLanguages: map[string]string{"ru": "ru", "ky": "ky_KG", "pt-BR": "pt_BR"},
	}
	for _, tt := range []struct{ page, want string }{
		{"ru", "ru"},
		{"ky", "ky_KG"},
		{"ru-KZ", "ru"},
		{"pt-BR", "pt_BR"},
		{"pt", "en_US"},
		{"en", "en_US"},
		{"", "en_US"},
	} {
		if got := settings.WhatsAppLanguageFor(tt.page); got != tt.want {
			t.Errorf("WhatsAppLanguageFor(%q) = %s, want %s", tt.page, got, tt.want)
		}
	}
}

func TestPhoneSettingsHoldTemplateLanguagesToCodes(t *testing.T) {
	for _, tt := range []struct {
		name      string
		languages map[string]string
		valid     bool
	}{
		{"none", nil, true},
		{"a page language and a template language", map[string]string{"ru": "ru", "pt-BR": "pt_BR"}, true},
		{"a page language that is no code", map[string]string{"Russian": "ru"}, false},
		{"a template language WhatsApp does not write", map[string]string{"ru": "ru-RU"}, false},
	} {
		settings := PhoneSettings{WhatsAppLanguage: "en", WhatsAppTemplateLanguages: tt.languages}
		if err := settings.Validate(); (err == nil) != tt.valid {
			t.Errorf("%s: Validate() = %v, want valid %v", tt.name, err, tt.valid)
		}
	}
}
