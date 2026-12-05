package store

import (
	"context"
	"errors"

	"github.com/a1i6ek/authentication/internal/model"
)

// MailSettings returns the oldest (seeded) row, or the default, which sends
// nothing. It is not cached: email is rare, and the row carries a sealed
// password.
func (s *Store) MailSettings(ctx context.Context) (*model.MailSettings, error) {
	var settings model.MailSettings

	err := translate(s.db.WithContext(ctx).Order("created_at").First(&settings).Error)
	switch {
	case err == nil:
		return &settings, nil
	case !errors.Is(err, ErrNotFound):
		return nil, err
	}

	settings = model.DefaultMailSettings()

	return &settings, nil
}

// SeedMailSettings makes the mail settings what configuration says, while no
// administrator has saved them (seedSettings).
func (s *Store) SeedMailSettings(ctx context.Context, build func(*model.MailSettings) error) (bool, error) {
	return seedSettings(ctx, s, model.DefaultMailSettings, build)
}

func (s *Store) UpdateMailSettings(ctx context.Context, change func(*model.MailSettings) (bool, error)) (*model.MailSettings, error) {
	return updateSettings(ctx, s, model.DefaultMailSettings, change)
}
