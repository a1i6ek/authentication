package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/a1i6ek/authentication/internal/cache"
	"github.com/a1i6ek/authentication/internal/model"
)

func (s *Store) OTPSettings(ctx context.Context) (*model.OTPSettings, error) {
	settings, err := cached(ctx, s, cache.OTPSettings, "settings", func() (model.OTPSettings, error) {
		var settings model.OTPSettings

		err := translate(s.db.WithContext(ctx).Order("created_at").First(&settings).Error)
		switch {
		case err == nil:
			return settings, nil
		case !errors.Is(err, ErrNotFound):
			return settings, err
		}

		return model.DefaultOTPSettings(), nil
	})
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

func (s *Store) EnsureOTPSettings(ctx context.Context) error {
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.OTPSettings{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	settings := model.DefaultOTPSettings()

	return s.forgetting(ctx, translate(s.db.WithContext(ctx).Create(&settings).Error), cache.OTPSettings)
}

// UpdateOTPSettings changes the settings through updateSettings: OTPSettings
// may answer from the cache, which must never be written back.
func (s *Store) UpdateOTPSettings(ctx context.Context, change func(*model.OTPSettings) (bool, error)) (*model.OTPSettings, error) {
	settings, err := updateSettings(ctx, s, model.DefaultOTPSettings, change)
	if err != nil {
		return nil, err
	}

	s.forget(ctx, cache.OTPSettings)

	return settings, nil
}

// CreateLoginCode starts a sign-in waiting for a code emailed to an
// address. An address is sent at most one code every `resend`, however many
// sign-ins are started for it: false when the last went too recently. Other
// sign-ins waiting for the address stay, so starting one cannot cancel
// somebody else's (CreatePhoneCode).
func (s *Store) CreateLoginCode(ctx context.Context, code *model.LoginCode, resend time.Duration) (bool, error) {
	created := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "email:"+code.Email).Error; err != nil {
			return err
		}

		var recent int64
		err := tx.Model(&model.LoginCode{}).
			Where("email = ? AND sent_at > ?", code.Email, code.SentAt.Add(-resend)).
			Count(&recent).Error
		if err != nil || recent > 0 {
			return err
		}

		created = true

		return tx.Create(code).Error
	})

	return created, translate(err)
}

func (s *Store) LoginCodeByHash(ctx context.Context, hash string) (*model.LoginCode, error) {
	var code model.LoginCode

	err := translate(s.db.WithContext(ctx).Where("handle_hash = ?", hash).First(&code).Error)
	if err != nil {
		return nil, err
	}

	return &code, nil
}

// RecordLoginCodeAttempt counts a guess before it is compared, atomically and
// only while under `max`, so parallel guesses are each counted and at most
// `max` are ever compared. It returns the count and false when none are left.
func (s *Store) RecordLoginCodeAttempt(ctx context.Context, code *model.LoginCode, max int) (int, bool, error) {
	var rows []struct {
		Attempts int
	}

	err := s.db.WithContext(ctx).Raw(
		`UPDATE login_codes SET attempts = attempts + 1
		WHERE id = ? AND used_at IS NULL AND attempts < ?
		RETURNING attempts`,
		code.ID, max,
	).Scan(&rows).Error
	if err != nil {
		return 0, false, translate(err)
	}
	if len(rows) == 0 {
		return code.Attempts, false, nil
	}

	code.Attempts = rows[0].Attempts

	return code.Attempts, true, nil
}

// ConsumeLoginCode marks a code used conditionally, so of two concurrent right
// answers only one makes a session.
func (s *Store) ConsumeLoginCode(ctx context.Context, code *model.LoginCode, now time.Time) (bool, error) {
	result := s.db.WithContext(ctx).
		Model(&model.LoginCode{}).
		Where("id = ? AND used_at IS NULL", code.ID).
		Update("used_at", now)
	if result.Error != nil {
		return false, translate(result.Error)
	}

	if result.RowsAffected == 0 {
		return false, nil
	}

	code.UsedAt = &now

	return true, nil
}

// ResendLoginCode replaces a waiting sign-in's code, under the same rule as
// starting one: at most one email to the address every `resend`. expires_at
// stays, so a code asked for again and again still expires.
func (s *Store) ResendLoginCode(ctx context.Context, code *model.LoginCode, hash string, sentAt time.Time, resend time.Duration) (bool, error) {
	sent := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "email:"+code.Email).Error; err != nil {
			return err
		}

		var recent int64
		err := tx.Model(&model.LoginCode{}).
			Where("email = ? AND sent_at > ?", code.Email, sentAt.Add(-resend)).
			Count(&recent).Error
		if err != nil || recent > 0 {
			return err
		}

		result := tx.Model(&model.LoginCode{}).
			Where("id = ? AND used_at IS NULL", code.ID).
			Updates(map[string]any{"code_hash": hash, "sent_at": sentAt})
		if result.Error != nil {
			return result.Error
		}
		sent = result.RowsAffected == 1

		return nil
	})
	if err != nil || !sent {
		return false, translate(err)
	}

	code.CodeHash = hash
	code.SentAt = sentAt

	return true, nil
}

// ProveEmail marks the account's address proved, by a code emailed to it,
// and spends the verification links waiting for it, which have nothing left
// to prove. When the account had nothing proved before (it registered with
// a password and never followed its link), whatever was left on it before
// goes, as with a link's first proof (clearBeforeProofIn).
func (s *Store) ProveEmail(ctx context.Context, user *model.User, at time.Time, proved model.AuditLog) error {
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []struct {
			IsEmailVerified bool
			IsPhoneVerified bool
		}
		err := tx.Raw("SELECT is_email_verified, is_phone_verified FROM users WHERE id = ? FOR UPDATE", user.ID).Scan(&rows).Error
		if err != nil || len(rows) == 0 || rows[0].IsEmailVerified {
			return err
		}

		if !rows[0].IsPhoneVerified {
			if ended, err = clearBeforeProofIn(tx, user.ID, at, proved); err != nil {
				return err
			}
		}

		err = tx.Model(&model.EmailVerification{}).
			Where("user_id = ? AND new_email = '' AND used_at IS NULL", user.ID).
			Update("used_at", at).Error
		if err != nil {
			return err
		}

		return tx.Model(&model.User{}).Where("id = ?", user.ID).UpdateColumn("is_email_verified", true).Error
	})
	if err != nil {
		return translate(err)
	}

	user.IsEmailVerified = true
	s.sessionsEnded(ctx, ended)

	return nil
}
