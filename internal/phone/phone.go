// Package phone sends sign-in codes to phone numbers: by Telegram's
// verification gateway or by WhatsApp's Cloud API, whichever the person
// picks of those set up on the Phone page.
package phone

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/a1i6ek/authentication/internal/model"
)

// The services' own API addresses. Configuration may point elsewhere only
// for tests (AUTH_TELEGRAM_GATEWAY_URL, AUTH_WHATSAPP_API_URL). Telegram's
// API is gatewayapi.telegram.org; gateway.telegram.org is the account's
// dashboard, where the token comes from, and answers with web pages.
const (
	TelegramGatewayURL = "https://gatewayapi.telegram.org"
	WhatsAppAPIURL     = "https://graph.facebook.com/v23.0"
)

// sendTimeout bounds one message: the person is waiting on the page.
const sendTimeout = 10 * time.Second

// Message is one code to one number.
type Message struct {
	// To is the number in E.164 form.
	To string
	// Code is the code itself, digits only.
	Code string
	// TTL is how long the code works, for a service that can remove the
	// message once it no longer does.
	TTL time.Duration
	// Language is the sign-in page's, which picks WhatsApp's template
	// language (PhoneSettings.WhatsAppLanguageFor). Telegram's gateway takes
	// none: it writes in the language of the reader's Telegram app.
	Language string
}

// ErrUndeliverable is a number the channel cannot reach: not on Telegram, or
// not on WhatsApp. The person may pick the other channel.
var ErrUndeliverable = errors.New("the number cannot be reached this way")

// ErrUnavailable is a channel that is not set up, or switched off.
var ErrUnavailable = errors.New("codes are not sent this way")

// Failure is a send the service refused for a reason of ours (a token that
// does not work, no balance left, a template that does not exist): logged,
// and never shown to the person.
type Failure struct {
	Channel model.PhoneChannel
	Reason  string
}

func (f *Failure) Error() string {
	return fmt.Sprintf("sending a code by %s failed: %s", f.Channel, f.Reason)
}

// Telegram sends through Telegram's verification gateway
// (https://core.telegram.org/gateway/api), with our own code, so a code is
// checked here whichever way it went.
type Telegram struct {
	Token   string
	BaseURL string
	Client  *http.Client
}

func (t Telegram) Send(ctx context.Context, msg Message) error {
	ttl := int(msg.TTL.Seconds())
	// The gateway takes 30 seconds to an hour.
	ttl = min(max(ttl, 30), 3600)

	body := map[string]any{
		"phone_number": msg.To,
		"code":         msg.Code,
		"ttl":          ttl,
	}

	var answer struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	status, err := post(ctx, t.Client, strings.TrimRight(t.BaseURL, "/")+"/sendVerificationMessage", t.Token, body, &answer)
	if err != nil {
		return &Failure{Channel: model.PhoneTelegram, Reason: err.Error()}
	}
	if answer.OK && status == http.StatusOK {
		return nil
	}

	reason := answer.Error
	if reason == "" {
		reason = fmt.Sprintf("status %d", status)
	}

	// A number the gateway cannot send to is the number's doing; a token,
	// a balance or anything else is ours.
	if strings.HasPrefix(reason, "PHONE_NUMBER") {
		return fmt.Errorf("%w: telegram said %s", ErrUndeliverable, reason)
	}

	return &Failure{Channel: model.PhoneTelegram, Reason: reason}
}

// WhatsApp sends an authentication template through WhatsApp's Cloud API
// (https://developers.facebook.com/docs/whatsapp/business-management-api/authentication-templates):
// the code in the text and on its copy-code button.
type WhatsApp struct {
	PhoneNumberID string
	Token         string
	Template      string
	Language      string
	BaseURL       string
	Client        *http.Client
}

// The Cloud API's error codes for a number it cannot deliver to: not on
// WhatsApp, not one a test number may write to, or the sender itself.
var whatsAppUndeliverable = map[int]bool{131026: true, 131030: true, 131021: true}

func (w WhatsApp) Send(ctx context.Context, msg Message) error {
	parameter := []map[string]string{{"type": "text", "text": msg.Code}}

	body := map[string]any{
		"messaging_product": "whatsapp",
		"recipient_type":    "individual",
		"to":                strings.TrimPrefix(msg.To, "+"),
		"type":              "template",
		"template": map[string]any{
			"name":     w.Template,
			"language": map[string]string{"code": w.Language},
			"components": []map[string]any{
				{"type": "body", "parameters": parameter},
				{"type": "button", "sub_type": "url", "index": "0", "parameters": parameter},
			},
		},
	}

	var answer struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
		Error *struct {
			Message string `json:"message"`
			Code    int    `json:"code"`
		} `json:"error"`
	}
	url := strings.TrimRight(w.BaseURL, "/") + "/" + w.PhoneNumberID + "/messages"
	status, err := post(ctx, w.Client, url, w.Token, body, &answer)
	if err != nil {
		return &Failure{Channel: model.PhoneWhatsApp, Reason: err.Error()}
	}
	if status == http.StatusOK && len(answer.Messages) > 0 {
		return nil
	}

	if answer.Error == nil {
		return &Failure{Channel: model.PhoneWhatsApp, Reason: fmt.Sprintf("status %d", status)}
	}
	if whatsAppUndeliverable[answer.Error.Code] {
		return fmt.Errorf("%w: whatsapp said %d", ErrUndeliverable, answer.Error.Code)
	}

	return &Failure{Channel: model.PhoneWhatsApp, Reason: fmt.Sprintf("%d %s", answer.Error.Code, answer.Error.Message)}
}

// post sends JSON with a bearer token and reads a JSON answer, whatever its
// status: both services explain a refusal in the body.
func post(ctx context.Context, client *http.Client, url, token string, body, answer any) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()

	payload, err := json.Marshal(body)
	if err != nil {
		return 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	read, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil {
		return res.StatusCode, err
	}
	if err := json.Unmarshal(read, answer); err != nil {
		return res.StatusCode, fmt.Errorf("status %d, and an answer that is not JSON (%s)", res.StatusCode, res.Header.Get("Content-Type"))
	}

	return res.StatusCode, nil
}
