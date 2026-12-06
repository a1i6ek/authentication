package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/a1i6ek/authentication/internal/config"
)

// fakeChannels are Telegram Gateway and the WhatsApp Cloud API as this server
// talks to them: each keeps the requests it was sent, checks the token, and
// refuses the numbers it is told cannot be reached.
type fakeChannels struct {
	mu       sync.Mutex
	telegram []map[string]any
	whatsapp []map[string]any

	telegramURL string
	whatsappURL string
}

const (
	fakeTelegramToken = "AAH-telegram-token"
	fakeWhatsAppToken = "EAAG-whatsapp-token"
	fakeNumberID      = "106540352242922"

	// notOnTelegram is a number the gateway says it cannot send to.
	notOnTelegram = "+996700000001"
)

func newFakeChannels(t *testing.T) *fakeChannels {
	t.Helper()
	f := &fakeChannels{}

	telegram := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path != "/sendVerificationMessage":
			w.WriteHeader(http.StatusNotFound)
		case r.Header.Get("Authorization") != "Bearer "+fakeTelegramToken:
			_, _ = w.Write([]byte(`{"ok":false,"error":"ACCESS_TOKEN_INVALID"}`))
		case body["phone_number"] == notOnTelegram:
			_, _ = w.Write([]byte(`{"ok":false,"error":"PHONE_NUMBER_INVALID"}`))
		default:
			f.mu.Lock()
			f.telegram = append(f.telegram, body)
			f.mu.Unlock()
			_, _ = w.Write([]byte(`{"ok":true,"result":{"request_id":"1"}}`))
		}
	}))
	t.Cleanup(telegram.Close)

	whatsapp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path != "/"+fakeNumberID+"/messages":
			w.WriteHeader(http.StatusNotFound)
		case r.Header.Get("Authorization") != "Bearer "+fakeWhatsAppToken:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"Invalid OAuth access token.","code":190}}`))
		default:
			f.mu.Lock()
			f.whatsapp = append(f.whatsapp, body)
			f.mu.Unlock()
			_, _ = w.Write([]byte(`{"messaging_product":"whatsapp","messages":[{"id":"wamid.1"}]}`))
		}
	}))
	t.Cleanup(whatsapp.Close)

	f.telegramURL = telegram.URL
	f.whatsappURL = whatsapp.URL
	return f
}

// telegramCode is the code in the last message Telegram was asked to send,
// to the number given.
func (f *fakeChannels) telegramCode(t *testing.T, to string) string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.telegram) == 0 {
		t.Fatal("nothing was sent by Telegram")
	}
	last := f.telegram[len(f.telegram)-1]
	if last["phone_number"] != to {
		t.Fatalf("Telegram sent to %v, want %s", last["phone_number"], to)
	}
	code, _ := last["code"].(string)
	return code
}

// whatsAppCode is the code in the last template sent, checked to be the one
// configured, in the body and on the copy-code button alike.
func (f *fakeChannels) whatsAppCode(t *testing.T, to string) string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.whatsapp) == 0 {
		t.Fatal("nothing was sent by WhatsApp")
	}
	last := f.whatsapp[len(f.whatsapp)-1]
	if last["to"] != strings.TrimPrefix(to, "+") || last["type"] != "template" {
		t.Fatalf("WhatsApp sent %v, want a template to %s", last, to)
	}

	encoded, _ := json.Marshal(last["template"])
	var template struct {
		Name     string `json:"name"`
		Language struct {
			Code string `json:"code"`
		} `json:"language"`
		Components []struct {
			Type       string `json:"type"`
			SubType    string `json:"sub_type"`
			Parameters []struct {
				Text string `json:"text"`
			} `json:"parameters"`
		} `json:"components"`
	}
	if err := json.Unmarshal(encoded, &template); err != nil {
		t.Fatal(err)
	}
	if template.Name != "sign_in_code" || template.Language.Code != "en_US" || len(template.Components) != 2 {
		t.Fatalf("template = %+v, want sign_in_code in en_US with a body and a button", template)
	}
	code := template.Components[0].Parameters[0].Text
	if button := template.Components[1]; button.SubType != "url" || button.Parameters[0].Text != code {
		t.Fatalf("the button carries %+v, want the code %s", button, code)
	}
	return code
}

type phoneChallenge struct {
	Handle       string   `json:"handle"`
	Phone        string   `json:"phone"`
	Channel      string   `json:"channel"`
	Channels     []string `json:"channels"`
	AttemptsLeft int      `json:"attempts_left"`
}

// Somebody with only a phone number signs up by a code sent by Telegram, and
// signs in again by WhatsApp: the channels are set on the Phone page, offered
// on the sign-in page, and the code reaches the services as they expect it.
func TestLivePhoneSignUpAndSignInOverHTTP(t *testing.T) {
	t.Parallel()

	fake := newFakeChannels(t)
	s := newLiveServerWith(t, func(cfg *config.Config) {
		cfg.Phone.TelegramURL = fake.telegramURL
		cfg.Phone.WhatsAppURL = fake.whatsappURL
	})
	super := s.superAdmin()

	// Off until the Phone page sets it up.
	var options struct {
		Login struct {
			PhoneChannels []string `json:"phone_channels"`
		} `json:"login"`
	}
	b := s.browser()
	b.account(http.MethodGet, "/login-options", nil, &options)
	if len(options.Login.PhoneChannels) != 0 {
		t.Fatalf("phone channels before any are set up = %v", options.Login.PhoneChannels)
	}

	// A token that does not work is said by the test send, and not saved.
	var failed struct {
		Code   string `json:"code"`
		Detail string `json:"detail"`
	}
	if status := super.do(http.MethodPost, "/phone/test", map[string]any{
		"channel": "telegram", "phone": "+996 555 123 456", "telegram_token": "wrong",
	}, &failed); status != http.StatusBadGateway || failed.Code != "phone_test_failed" || !strings.Contains(failed.Detail, "ACCESS_TOKEN_INVALID") {
		t.Fatalf("a test with a wrong token = %d %+v, want 502 phone_test_failed naming the reason", status, failed)
	}

	var saved struct {
		Phone map[string]any `json:"phone"`
	}
	super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{
		"telegram_enabled": true, "telegram_token": fakeTelegramToken,
		"whatsapp_enabled": true, "whatsapp_phone_number_id": fakeNumberID, "whatsapp_token": fakeWhatsAppToken,
		"whatsapp_template": "sign_in_code", "whatsapp_language": "en_US",
	}, &saved)
	for _, secret := range []string{fakeTelegramToken, fakeWhatsAppToken} {
		if encoded, _ := json.Marshal(saved); strings.Contains(string(encoded), secret) {
			t.Fatal("the Phone page was sent a token back")
		}
	}
	if saved.Phone["has_telegram_token"] != true || saved.Phone["has_whatsapp_token"] != true {
		t.Fatalf("saved = %v, want both tokens stored", saved.Phone)
	}

	// The stored token works for a test.
	super.must(http.StatusOK, http.MethodPost, "/phone/test", map[string]any{"channel": "telegram", "phone": "+996555000111"}, nil)
	fake.telegramCode(t, "+996555000111")

	super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, super), map[string]any{
		"steps": []string{"identifier", "password", "social", "phone_code"}, "allow_registration": true,
	}, nil)

	b.account(http.MethodGet, "/login-options", nil, &options)
	if strings.Join(options.Login.PhoneChannels, ",") != "telegram,whatsapp" {
		t.Fatalf("phone channels = %v, want telegram and whatsapp", options.Login.PhoneChannels)
	}

	// A number Telegram cannot reach is said so; WhatsApp is tried at once.
	var refused struct {
		Code string `json:"code"`
	}
	if status := b.account(http.MethodPost, "/login/phone", map[string]any{
		"phone": notOnTelegram, "channel": "telegram",
	}, &refused); status != http.StatusUnprocessableEntity || refused.Code != "phone_undeliverable" {
		t.Fatalf("a number not on Telegram = %d %s, want 422 phone_undeliverable", status, refused.Code)
	}

	// Kyrgyz numbers only: a Russian one is refused before anything is sent,
	// and a country that is none is not saved.
	var badCountries problemBody
	if status := super.do(http.MethodPatch, "/phone", map[string]any{"countries": []string{"KG", "ZZ"}}, &badCountries); status != http.StatusBadRequest {
		t.Errorf("saving a country that is none = %d, want 400", status)
	}
	super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{"countries": []string{"KG"}, "default_country": "KG"}, nil)
	if status := b.account(http.MethodPost, "/login/phone", map[string]any{
		"phone": "+79161234567", "channel": "whatsapp",
	}, &refused); status != http.StatusForbidden || refused.Code != "phone_country_not_allowed" {
		t.Errorf("a Russian number = %d %s, want 403 phone_country_not_allowed", status, refused.Code)
	}

	const number = "+996555123456"
	var started struct {
		Phone phoneChallenge `json:"phone"`
	}
	if status := b.account(http.MethodPost, "/login/phone", map[string]any{
		"phone": "+996 555 12-34-56", "channel": "telegram",
	}, &started); status != http.StatusOK || started.Phone.Handle == "" {
		t.Fatalf("POST /login/phone = %d %+v, want a code on its way", status, started)
	}
	if strings.Contains(started.Phone.Phone, "1234") {
		t.Errorf("the page was shown %s, want the number masked", started.Phone.Phone)
	}

	// A wrong code first: counted, and the right one still works.
	if status := b.account(http.MethodPost, "/login/phone/code", map[string]any{
		"handle": started.Phone.Handle, "code": "00000000",
	}, nil); status != http.StatusBadRequest {
		t.Fatalf("a wrong code = %d, want 400", status)
	}
	var done struct {
		RedirectTo string `json:"redirect_to"`
	}
	if status := b.account(http.MethodPost, "/login/phone/code", map[string]any{
		"handle": started.Phone.Handle, "code": fake.telegramCode(t, number),
	}, &done); status != http.StatusOK {
		t.Fatalf("the right code = %d, want 200", status)
	}

	var me struct {
		User struct {
			ID            string `json:"id"`
			Email         string `json:"email"`
			Phone         string `json:"phone"`
			PhoneVerified bool   `json:"phone_verified"`
		} `json:"user"`
	}
	if status := b.account(http.MethodGet, "/me", nil, &me); status != http.StatusOK {
		t.Fatalf("GET /me = %d, want signed in", status)
	}
	if me.User.Email != "" || me.User.Phone != number || !me.User.PhoneVerified {
		t.Fatalf("me = %+v, want an account with the proved number alone", me.User)
	}

	// The panel sees the new user by the number.
	var users struct {
		Users []struct {
			ID    string `json:"id"`
			Phone string `json:"phone"`
		} `json:"users"`
	}
	super.must(http.StatusOK, http.MethodGet, "/users?search=555123", nil, &users)
	if len(users.Users) != 1 || users.Users[0].ID != me.User.ID {
		t.Fatalf("searching the users for the number = %+v, want the new account", users.Users)
	}

	// Another browser, by WhatsApp, reaches the same account, once the
	// number's resend wait is over: within it, no second code goes, from any
	// browser.
	other := s.browser()
	if status := other.account(http.MethodPost, "/login/phone", map[string]any{
		"phone": number, "channel": "whatsapp",
	}, &refused); status != http.StatusTooManyRequests || refused.Code != "code_too_soon" {
		t.Fatalf("a second code within the wait = %d %s, want 429 code_too_soon", status, refused.Code)
	}
	super.must(http.StatusOK, http.MethodPatch, "/otp", map[string]any{"resend_seconds": 0}, nil)

	if status := other.account(http.MethodPost, "/login/phone", map[string]any{
		"phone": number, "channel": "whatsapp",
	}, &started); status != http.StatusOK {
		t.Fatalf("by WhatsApp = %d, want 200", status)
	}
	if status := other.account(http.MethodPost, "/login/phone/code", map[string]any{
		"handle": started.Phone.Handle, "code": fake.whatsAppCode(t, number),
	}, nil); status != http.StatusOK {
		t.Fatalf("the WhatsApp code = %d, want 200", status)
	}
	if status := other.account(http.MethodGet, "/me", nil, &me); status != http.StatusOK || me.User.Phone != number {
		t.Fatalf("the second browser = %d %+v, want the same account", status, me.User)
	}
}
