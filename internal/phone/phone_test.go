package phone

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/model"
)

// received is what a fake service was sent.
type received struct {
	path, authorization string
	body                map[string]any
}

// fake answers every request with status and body, and keeps what it was sent.
func fake(t *testing.T, status int, body string) (*httptest.Server, *received) {
	t.Helper()

	got := &received{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.path = r.URL.Path
		got.authorization = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got.body); err != nil {
			t.Errorf("the request body is not JSON: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server, got
}

var msg = Message{To: "+996555123456", Code: "482913", TTL: 10 * time.Minute}

// Telegram's gateway is asked to send our own code, so it is checked here
// like any other, and to take the message away once the code is spent.
func TestTelegramSendsOurOwnCode(t *testing.T) {
	server, got := fake(t, http.StatusOK, `{"ok":true,"result":{"request_id":"r1","request_cost":0.01}}`)

	err := Telegram{Token: "gateway-token", BaseURL: server.URL, Client: server.Client()}.Send(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}

	if got.path != "/sendVerificationMessage" || got.authorization != "Bearer gateway-token" {
		t.Errorf("sent to %s with %q", got.path, got.authorization)
	}
	want := map[string]any{"phone_number": "+996555123456", "code": "482913", "ttl": float64(600)}
	for key, value := range want {
		if got.body[key] != value {
			t.Errorf("%s = %v, want %v", key, got.body[key], value)
		}
	}
}

// WhatsApp's authentication template takes the code twice: in its text and
// on its copy-code button.
func TestWhatsAppSendsTheAuthenticationTemplate(t *testing.T) {
	server, got := fake(t, http.StatusOK, `{"messaging_product":"whatsapp","messages":[{"id":"wamid.1"}]}`)

	err := WhatsApp{
		PhoneNumberID: "106540352242922", Token: "cloud-token", Template: "sign_in_code", Language: "ru",
		BaseURL: server.URL, Client: server.Client(),
	}.Send(context.Background(), msg)
	if err != nil {
		t.Fatal(err)
	}

	if got.path != "/106540352242922/messages" || got.authorization != "Bearer cloud-token" {
		t.Errorf("sent to %s with %q", got.path, got.authorization)
	}
	if got.body["to"] != "996555123456" || got.body["type"] != "template" || got.body["messaging_product"] != "whatsapp" {
		t.Errorf("body = %v", got.body)
	}

	template := got.body["template"].(map[string]any)
	if template["name"] != "sign_in_code" || template["language"].(map[string]any)["code"] != "ru" {
		t.Errorf("template = %v", template)
	}
	components := template["components"].([]any)
	if len(components) != 2 {
		t.Fatalf("components = %v, want the body and the button", components)
	}
	for _, component := range components {
		c := component.(map[string]any)
		code := c["parameters"].([]any)[0].(map[string]any)["text"]
		if code != "482913" {
			t.Errorf("%s carries %v, want the code", c["type"], code)
		}
	}
	if button := components[1].(map[string]any); button["sub_type"] != "url" || button["index"] != "0" {
		t.Errorf("button = %v, want the copy-code button's url parameter", button)
	}
}

// A number a channel cannot reach is the person's to solve, by the other
// channel; anything else is ours, and is logged rather than shown.
func TestASendThatFailsSaysWhoseItIs(t *testing.T) {
	tests := []struct {
		name          string
		channel       model.PhoneChannel
		status        int
		body          string
		undeliverable bool
	}{
		{"telegram: a number not on telegram", model.PhoneTelegram, http.StatusBadRequest, `{"ok":false,"error":"PHONE_NUMBER_INVALID"}`, true},
		{"telegram: a token that does not work", model.PhoneTelegram, http.StatusUnauthorized, `{"ok":false,"error":"ACCESS_TOKEN_INVALID"}`, false},
		{"telegram: no balance", model.PhoneTelegram, http.StatusBadRequest, `{"ok":false,"error":"BALANCE_NOT_ENOUGH"}`, false},
		{"telegram: not json", model.PhoneTelegram, http.StatusBadGateway, `<html>`, false},
		{"whatsapp: a number not on whatsapp", model.PhoneWhatsApp, http.StatusBadRequest, `{"error":{"message":"Message undeliverable","code":131026}}`, true},
		{"whatsapp: a token that has expired", model.PhoneWhatsApp, http.StatusUnauthorized, `{"error":{"message":"Error validating access token","code":190}}`, false},
		{"whatsapp: a template that does not exist", model.PhoneWhatsApp, http.StatusNotFound, `{"error":{"message":"Template name does not exist","code":132001}}`, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := fake(t, tt.status, tt.body)

			var err error
			if tt.channel == model.PhoneTelegram {
				err = Telegram{Token: "t", BaseURL: server.URL, Client: server.Client()}.Send(context.Background(), msg)
			} else {
				err = WhatsApp{PhoneNumberID: "1", Token: "t", Template: "x", Language: "en", BaseURL: server.URL, Client: server.Client()}.Send(context.Background(), msg)
			}

			var failure *Failure
			switch {
			case err == nil:
				t.Fatal("the send succeeded")
			case tt.undeliverable && !errors.Is(err, ErrUndeliverable):
				t.Errorf("= %v, want ErrUndeliverable", err)
			case !tt.undeliverable && !errors.As(err, &failure):
				t.Errorf("= %v, want a Failure of ours", err)
			}
		})
	}
}

// The addresses the services document for their APIs: Telegram's dashboard,
// gateway.telegram.org, answers 200 with a web page, so a send to it fails
// with nothing to say why.
func TestTheServicesAreReachedAtTheirAPIs(t *testing.T) {
	for _, tt := range []struct{ name, got, want string }{
		{"telegram", TelegramGatewayURL, "https://gatewayapi.telegram.org"}, // core.telegram.org/gateway/api
		{"whatsapp", WhatsAppAPIURL, "https://graph.facebook.com/v23.0"},
	} {
		if tt.got != tt.want {
			t.Errorf("%s = %s, want %s", tt.name, tt.got, tt.want)
		}
	}
}

type settingsStore struct{ settings model.PhoneSettings }

func (s settingsStore) PhoneSettings(context.Context) (*model.PhoneSettings, error) {
	return &s.settings, nil
}

// The gateway sends only by a channel that is switched on, with its token
// opened from where it was sealed.
func TestTheGatewaySendsOnlyByChannelsSetUp(t *testing.T) {
	sealer, err := jose.NewSealer("the-secret-key-for-phone-tests-0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	server, got := fake(t, http.StatusOK, `{"ok":true,"result":{}}`)

	settings := model.PhoneSettings{TelegramEnabled: true, WhatsAppLanguage: "en"}
	settings.ID = [16]byte{1}
	settings.TelegramToken, err = sealer.SealFor(settings.TelegramTokenWhere(), []byte("sealed-token"))
	if err != nil {
		t.Fatal(err)
	}

	gateway := NewGateway(settingsStore{settings}, sealer, server.URL, server.URL)

	channels, err := gateway.Channels(context.Background())
	if err != nil || len(channels) != 1 || channels[0] != model.PhoneTelegram {
		t.Fatalf("Channels() = %v, %v; want telegram alone", channels, err)
	}
	if err := gateway.Send(context.Background(), model.PhoneTelegram, msg); err != nil {
		t.Fatal(err)
	}
	if got.authorization != "Bearer sealed-token" {
		t.Errorf("sent with %q, want the opened token", got.authorization)
	}
	if err := gateway.Send(context.Background(), model.PhoneWhatsApp, msg); !errors.Is(err, ErrUnavailable) {
		t.Errorf("sending by whatsapp, which is not set up = %v, want ErrUnavailable", err)
	}
}
