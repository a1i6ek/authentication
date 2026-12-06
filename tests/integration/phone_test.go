package integration

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/a1i6ek/authentication/internal/brand"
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
// configured, in English, in the body and on the copy-code button alike.
func (f *fakeChannels) whatsAppCode(t *testing.T, to string) string {
	t.Helper()
	code, language := f.whatsAppTemplate(t, to)
	if language != "en_US" {
		t.Fatalf("the template was sent in %s, want en_US", language)
	}
	return code
}

// whatsAppTemplate is the code in the last template sent, and the language
// it was sent in.
func (f *fakeChannels) whatsAppTemplate(t *testing.T, to string) (string, string) {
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
	if template.Name != "sign_in_code" || len(template.Components) != 2 {
		t.Fatalf("template = %+v, want sign_in_code with a body and a button", template)
	}
	code := template.Components[0].Parameters[0].Text
	if button := template.Components[1]; button.SubType != "url" || button.Parameters[0].Text != code {
		t.Fatalf("the button carries %+v, want the code %s", button, code)
	}
	return code, template.Language.Code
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

// Meta's webhook: its check of the callback URL is answered only with our
// verify token, a post is taken only when signed with the app's secret, and
// a failure it reports is shown on the Phone page.
func TestLiveWhatsAppWebhookTakesOnlySignedReports(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()

	var page struct {
		Phone struct {
			CallbackURL  string  `json:"whatsapp_callback_url"`
			VerifyToken  string  `json:"whatsapp_verify_token"`
			HasAppSecret bool    `json:"has_whatsapp_app_secret"`
			ReportedAt   *string `json:"whatsapp_reported_at"`
			Failure      string  `json:"whatsapp_failure"`
		} `json:"phone"`
	}
	super.must(http.StatusOK, http.MethodGet, "/phone", nil, &page)
	if !strings.HasSuffix(page.Phone.CallbackURL, "/webhooks/whatsapp") || len(page.Phone.VerifyToken) < 40 {
		t.Fatalf("the Phone page shows callback %q and verify token %q", page.Phone.CallbackURL, page.Phone.VerifyToken)
	}
	hook := s.root + "/webhooks/whatsapp"

	verify := func(token, challenge string) (int, string) {
		query := url.Values{"hub.mode": {"subscribe"}, "hub.verify_token": {token}, "hub.challenge": {challenge}}
		res, err := http.Get(hook + "?" + query.Encode())
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(body)
	}
	if status, body := verify(page.Phone.VerifyToken, "1158201444"); status != http.StatusOK || body != "1158201444" {
		t.Errorf("Meta's check with our token = %d %q, want its challenge back", status, body)
	}
	for _, tt := range []struct{ name, token, challenge string }{
		{"another token", "not-ours", "1158201444"},
		{"a challenge that is not a number", page.Phone.VerifyToken, "<script>"},
	} {
		if status, _ := verify(tt.token, tt.challenge); status != http.StatusForbidden {
			t.Errorf("%s = %d, want 403", tt.name, status)
		}
	}

	const secret = "meta-app-secret"
	super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{
		"whatsapp_phone_number_id": fakeNumberID, "whatsapp_app_secret": secret,
	}, &page)
	if !page.Phone.HasAppSecret {
		t.Fatal("the app secret was not kept")
	}
	if encoded, _ := json.Marshal(page); strings.Contains(string(encoded), secret) {
		t.Fatal("the Phone page was sent the app secret back")
	}

	report := `{"object":"whatsapp_business_account","entry":[{"id":"waba","changes":[{"field":"messages","value":{
		"metadata":{"phone_number_id":"` + fakeNumberID + `"},
		"statuses":[{"id":"wamid.1","status":"failed","timestamp":"1796600060","recipient_id":"996555123456",
		"errors":[{"code":131026,"title":"Message undeliverable"}]}]}}]}]}`
	post := func(signature string) int {
		req, _ := http.NewRequest(http.MethodPost, hook, strings.NewReader(report))
		req.Header.Set("Content-Type", "application/json")
		if signature != "" {
			req.Header.Set("X-Hub-Signature-256", signature)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	signed := func(key string) string {
		mac := hmac.New(sha256.New, []byte(key))
		mac.Write([]byte(report))
		return "sha256=" + hex.EncodeToString(mac.Sum(nil))
	}

	for name, signature := range map[string]string{"unsigned": "", "signed by another secret": signed("another")} {
		if status := post(signature); status != http.StatusUnauthorized {
			t.Errorf("a post %s = %d, want 401", name, status)
		}
	}
	super.must(http.StatusOK, http.MethodGet, "/phone", nil, &page)
	if page.Phone.ReportedAt != nil {
		t.Fatal("a report not signed was noted")
	}

	if status := post(signed(secret)); status != http.StatusOK {
		t.Fatalf("a signed post = %d, want 200", status)
	}
	super.must(http.StatusOK, http.MethodGet, "/phone", nil, &page)
	if page.Phone.ReportedAt == nil || page.Phone.Failure != "131026 Message undeliverable" {
		t.Errorf("after a signed failure, the Phone page shows %v %q", page.Phone.ReportedAt, page.Phone.Failure)
	}
}

// A code goes in the sign-in page's language: WhatsApp's template in the
// language set for it, else the template language. The page's language is
// the reader's choice where it is offered, else the panel's default.
func TestLivePhoneCodesGoInThePagesLanguage(t *testing.T) {
	t.Parallel()

	fake := newFakeChannels(t)
	s := newLiveServerWith(t, func(cfg *config.Config) {
		cfg.Phone.WhatsAppURL = fake.whatsappURL
	})
	super := s.superAdmin()

	var bad problemBody
	if status := super.do(http.MethodPatch, "/phone", map[string]any{
		"whatsapp_template_languages": map[string]string{"ru": "Russian"},
	}, &bad); status != http.StatusBadRequest {
		t.Errorf("a template language WhatsApp does not know = %d, want 400", status)
	}
	super.must(http.StatusOK, http.MethodPatch, "/phone", map[string]any{
		"whatsapp_enabled": true, "whatsapp_phone_number_id": fakeNumberID, "whatsapp_token": fakeWhatsAppToken,
		"whatsapp_template": "sign_in_code", "whatsapp_language": "en_US",
		"whatsapp_template_languages": map[string]string{"ru": "ru", "ky": "ky_KG", "en": ""},
	}, nil)
	super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, super), map[string]any{
		"steps": []string{"identifier", "password", "phone_code"}, "allow_registration": true,
	}, nil)

	for i, tt := range []struct{ page, want string }{
		{"ru", "ru"},
		{"ky", "ky_KG"},
		{"pt", "en_US"}, // not offered: the page is in the default, and so is the code
		{"en", "en_US"},
		{"", "en_US"}, // English is the default here
	} {
		b := s.browser()
		if tt.page != "" {
			b.setCookie(brand.LanguageCookie, "/", tt.page)
		}
		number := fmt.Sprintf("+99655510000%d", i)
		if status := b.account(http.MethodPost, "/login/phone", map[string]any{"phone": number, "channel": "whatsapp"}, nil); status != http.StatusOK {
			t.Fatalf("a %q page asking for a code = %d", tt.page, status)
		}
		if _, language := fake.whatsAppTemplate(t, number); language != tt.want {
			t.Errorf("a code asked for on a %q page went in %s, want %s", tt.page, language, tt.want)
		}
	}

	// With no choice made, the page is in the panel's default, and so is the code.
	super.must(http.StatusOK, http.MethodPatch, "/languages/ru", map[string]any{"is_default": true}, nil)
	if status := s.browser().account(http.MethodPost, "/login/phone", map[string]any{"phone": "+996555100008", "channel": "whatsapp"}, nil); status != http.StatusOK {
		t.Fatalf("asking for a code with no language chosen = %d", status)
	}
	if _, language := fake.whatsAppTemplate(t, "+996555100008"); language != "ru" {
		t.Errorf("with Russian the default and nothing chosen, the code went in %s, want ru", language)
	}

	// The Phone page's test tries a page language before anybody depends on it.
	super.must(http.StatusOK, http.MethodPost, "/phone/test", map[string]any{
		"channel": "whatsapp", "phone": "+996555100009", "language": "ky",
	}, nil)
	if _, language := fake.whatsAppTemplate(t, "+996555100009"); language != "ky_KG" {
		t.Errorf("a test for Kyrgyz pages went in %s, want ky_KG", language)
	}
}
