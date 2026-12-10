package phone

import (
	"context"
	"log/slog"

	"github.com/a1i6ek/id/internal/model"
)

// Development stands in for both channels while developing
// (config.Development): it offers each, sends nothing and logs that a code
// would have gone. Sign-in codes are then fixed, so nothing needs reading.
type Development struct {
	Log *slog.Logger
}

func (Development) Channels(context.Context) ([]model.PhoneChannel, error) {
	return []model.PhoneChannel{model.PhoneTelegram, model.PhoneWhatsApp}, nil
}

func (d Development) Send(_ context.Context, channel model.PhoneChannel, msg Message) error {
	d.Log.Info("development: a phone code was not sent", "channel", channel, "to", model.MaskPhone(msg.To), "code", msg.Code)
	return nil
}
