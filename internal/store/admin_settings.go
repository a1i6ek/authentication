package store

import (
	"context"
	"errors"

	"github.com/a1i6ek/authentication/internal/cache"
	"github.com/a1i6ek/authentication/internal/model"
)

func (s *Store) AdminSettings(ctx context.Context) (*model.AdminSettings, error) {
	security, err := cached(ctx, s, cache.AdminSettings, "settings", func() (model.AdminSettings, error) {
		var security model.AdminSettings

		err := translate(s.db.WithContext(ctx).Order("created_at").First(&security).Error)
		switch {
		case err == nil:
			return security, nil
		case !errors.Is(err, ErrNotFound):
			return security, err
		}

		return model.DefaultAdminSettings(), nil
	})
	if err != nil {
		return nil, err
	}

	return &security, nil
}

func (s *Store) EnsureAdminSettings(ctx context.Context, mfaRequired bool) error {
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.AdminSettings{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	security := model.AdminSettings{RequireMFA: mfaRequired}

	return s.forgetting(ctx, translate(s.db.WithContext(ctx).Create(&security).Error), cache.AdminSettings)
}

func (s *Store) SaveAdminSettings(ctx context.Context, security *model.AdminSettings) error {
	return s.forgetting(ctx, translate(s.db.WithContext(ctx).Save(security).Error), cache.AdminSettings)
}

func (s *Store) AdminMFACounts(ctx context.Context) (total, withMFA int64, err error) {
	if err = s.db.WithContext(ctx).Model(&model.Admin{}).Count(&total).Error; err != nil {
		return 0, 0, err
	}

	err = s.db.WithContext(ctx).
		Model(&model.Admin{}).
		Where("id IN (?)", s.db.Model(&model.AdminFactor{}).
			Select("admin_id").
			Where("confirmed_at IS NOT NULL")).
		Count(&withMFA).Error

	return total, withMFA, err
}
