package phone

import (
	"context"
	"fmt"
	"net/http"
	"slices"

	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/model"
)

// Store is where the Phone page's settings are kept.
type Store interface {
	PhoneSettings(ctx context.Context) (*model.PhoneSettings, error)
}

// Sender sends a code by a channel the person picked.
type Sender interface {
	// Channels are the channels set up to send now, in the order offered.
	Channels(ctx context.Context) ([]model.PhoneChannel, error)
	Send(ctx context.Context, channel model.PhoneChannel, msg Message) error
}

// Gateway sends with the settings as they are stored at the moment of
// sending, so a change on the Phone page applies to the next code.
type Gateway struct {
	store       Store
	sealer      *jose.Sealer
	client      *http.Client
	telegramURL string
	whatsAppURL string
}

// NewGateway sends through the services' own addresses unless given others.
func NewGateway(store Store, sealer *jose.Sealer, telegramURL, whatsAppURL string) *Gateway {
	if telegramURL == "" {
		telegramURL = TelegramGatewayURL
	}
	if whatsAppURL == "" {
		whatsAppURL = WhatsAppAPIURL
	}

	return &Gateway{
		store:       store,
		sealer:      sealer,
		client:      &http.Client{Timeout: sendTimeout},
		telegramURL: telegramURL,
		whatsAppURL: whatsAppURL,
	}
}

func (g *Gateway) Channels(ctx context.Context) ([]model.PhoneChannel, error) {
	settings, err := g.store.PhoneSettings(ctx)
	if err != nil {
		return nil, err
	}
	return settings.Channels(), nil
}

func (g *Gateway) Send(ctx context.Context, channel model.PhoneChannel, msg Message) error {
	settings, err := g.store.PhoneSettings(ctx)
	if err != nil {
		return err
	}
	if !slices.Contains(settings.Channels(), channel) {
		return ErrUnavailable
	}

	return g.With(*settings, nil).Send(ctx, channel, msg)
}

// Tokens are typed on the Phone page and not saved yet, for a test send; nil
// ones are the stored ones.
type Tokens struct {
	Telegram *string
	WhatsApp *string
}

// With is a sender for these settings exactly, switched on or not, opening
// the stored tokens where none are given: what the Phone page's test sends
// with before anything is saved.
func (g *Gateway) With(settings model.PhoneSettings, tokens *Tokens) Channel {
	if tokens == nil {
		tokens = &Tokens{}
	}
	return Channel{gateway: g, settings: settings, tokens: *tokens}
}

// Channel is a sender for one set of settings.
type Channel struct {
	gateway  *Gateway
	settings model.PhoneSettings
	tokens   Tokens
}

func (c Channel) Send(ctx context.Context, channel model.PhoneChannel, msg Message) error {
	switch channel {
	case model.PhoneTelegram:
		token, err := c.token(c.tokens.Telegram, c.settings.TelegramToken, c.settings.TelegramTokenWhere())
		if err != nil {
			return err
		}
		return Telegram{Token: token, BaseURL: c.gateway.telegramURL, Client: c.gateway.client}.Send(ctx, msg)

	case model.PhoneWhatsApp:
		token, err := c.token(c.tokens.WhatsApp, c.settings.WhatsAppToken, c.settings.WhatsAppTokenWhere())
		if err != nil {
			return err
		}
		return WhatsApp{
			PhoneNumberID: c.settings.WhatsAppPhoneNumberID,
			Token:         token,
			Template:      c.settings.WhatsAppTemplate,
			Language:      c.settings.WhatsAppLanguageFor(msg.Language),
			BaseURL:       c.gateway.whatsAppURL,
			Client:        c.gateway.client,
		}.Send(ctx, msg)
	}

	return ErrUnavailable
}

func (c Channel) token(typed *string, sealed []byte, where jose.Context) (string, error) {
	if typed != nil {
		return *typed, nil
	}
	if len(sealed) == 0 {
		return "", ErrUnavailable
	}

	plain, err := c.gateway.sealer.OpenFor(where, sealed)
	if err != nil {
		return "", fmt.Errorf("open a phone channel's token: %w", err)
	}
	return string(plain), nil
}
