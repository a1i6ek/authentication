// Package phonehook takes Meta's WhatsApp webhook: the check Meta makes when
// its callback URL is saved, and the reports it then posts on every message
// sent. A report is taken only when signed with the app's secret.
package phonehook

import (
	"crypto/subtle"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/authentication/internal/crypto/jose"
	"github.com/a1i6ek/authentication/internal/http/respond"
	"github.com/a1i6ek/authentication/internal/metrics"
	"github.com/a1i6ek/authentication/internal/model"
	"github.com/a1i6ek/authentication/internal/phone"
	"github.com/a1i6ek/authentication/internal/store"
)

// Path is the callback URL's path, on the id app's origin.
const Path = "/webhooks/whatsapp"

// bodyLimit bounds one post: Meta batches reports, but not by much.
const bodyLimit = 1 << 20

var (
	notVerified      = respond.Define(http.StatusForbidden, "webhook_not_verified", respond.Public)
	signatureInvalid = respond.Define(http.StatusUnauthorized, "webhook_signature_invalid", respond.Public)
)

type Handler struct {
	store  *store.Store
	sealer *jose.Sealer
	log    *slog.Logger
	now    func() time.Time
}

type Deps struct {
	Store  *store.Store
	Sealer *jose.Sealer
	Log    *slog.Logger
}

func New(deps Deps) *Handler {
	return &Handler{store: deps.Store, sealer: deps.Sealer, log: deps.Log, now: time.Now}
}

// Verify answers Meta's check of the callback URL: its challenge, sent back
// only with our verify token. The challenge is a number; nothing else is
// echoed.
func (h *Handler) Verify(c *gin.Context) {
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")
	expected := phone.WebhookVerifyToken(h.sealer)

	if c.Query("hub.mode") != "subscribe" ||
		subtle.ConstantTimeCompare([]byte(token), []byte(expected)) != 1 ||
		!digits(challenge) {
		respond.Fail(c, notVerified)
		return
	}

	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(challenge))
}

// Receive takes a signed post of reports: each is counted, a failure is
// logged without the number it was for, and the latest is kept for the
// Phone page. Meta sends a post again until it is answered 200.
func (h *Handler) Receive(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, bodyLimit))
	if err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	ctx := c.Request.Context()
	settings, err := h.store.PhoneSettings(ctx)
	if err != nil {
		respond.Failure(c, h.log, err, "loading the phone settings failed")
		return
	}
	if !h.signed(*settings, body, c.GetHeader("X-Hub-Signature-256")) {
		respond.Fail(c, signatureInvalid)
		return
	}

	reports, err := phone.ReadWebhook(body, settings.WhatsAppPhoneNumberID)
	if err != nil {
		respond.Fail(c, respond.InvalidBody)
		return
	}

	failure := ""
	for _, report := range reports {
		metrics.PhoneReports.WithLabelValues(string(model.PhoneWhatsApp), report.Status).Inc()
		if report.Failure != "" {
			failure = report.Failure
			h.log.Warn("WhatsApp did not deliver a code", "reason", report.Failure)
		}
	}
	if len(reports) > 0 {
		if err := h.store.RecordWhatsAppReport(ctx, h.now(), failure); err != nil {
			respond.Failure(c, h.log, err, "noting a WhatsApp report failed")
			return
		}
	}

	c.Status(http.StatusOK)
}

// signed says whether the post carries the signature of the app's secret;
// with no secret set up, none does.
func (h *Handler) signed(settings model.PhoneSettings, body []byte, header string) bool {
	if len(settings.WhatsAppAppSecret) == 0 {
		return false
	}
	secret, err := h.sealer.OpenFor(settings.WhatsAppAppSecretWhere(), settings.WhatsAppAppSecret)
	if err != nil {
		h.log.Error("the WhatsApp app secret could not be opened", "error", err)
		return false
	}
	return phone.ValidSignature(secret, body, header)
}

func digits(text string) bool {
	if text == "" || len(text) > 64 {
		return false
	}
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
