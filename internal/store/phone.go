package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/authentication/internal/model"
)

// PhoneSettings returns the oldest (seeded) row, or the default, which sends
// nothing. Like the mail settings it is not cached: it carries sealed tokens.
func (s *Store) PhoneSettings(ctx context.Context) (*model.PhoneSettings, error) {
	var settings model.PhoneSettings

	err := translate(s.db.WithContext(ctx).Order("created_at").First(&settings).Error)
	switch {
	case err == nil:
		return &settings, nil
	case !errors.Is(err, ErrNotFound):
		return nil, err
	}

	settings = model.DefaultPhoneSettings()

	return &settings, nil
}

// SeedPhoneSettings makes the phone settings what configuration says, while
// no administrator has saved them (seedSettings).
func (s *Store) SeedPhoneSettings(ctx context.Context, build func(*model.PhoneSettings) error) (bool, error) {
	return seedSettings(ctx, s, model.DefaultPhoneSettings, build)
}

func (s *Store) UpdatePhoneSettings(ctx context.Context, change func(*model.PhoneSettings) (bool, error)) (*model.PhoneSettings, error) {
	return updateSettings(ctx, s, model.DefaultPhoneSettings, change)
}

// RecordWhatsAppReport notes that Meta's webhook reported at `at`, and the
// failure it reported where there was one. Only these columns are written:
// updated_at stays, since it says whether the panel has saved the settings
// (Base.Saved). No row, nothing to note: nothing has been sent.
func (s *Store) RecordWhatsAppReport(ctx context.Context, at time.Time, failure string) error {
	columns := map[string]any{"whatsapp_reported_at": at}
	if failure != "" {
		columns["whatsapp_failure"] = firstRunes(failure, 512)
		columns["whatsapp_failed_at"] = at
	}

	oldest := s.db.Model(&model.PhoneSettings{}).Select("id").Order("created_at").Limit(1)
	return translate(s.db.WithContext(ctx).Model(&model.PhoneSettings{}).Where("id = (?)", oldest).UpdateColumns(columns).Error)
}

// firstRunes is at most n characters of text, never half of one.
func firstRunes(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n])
}

// UserByPhone finds the account with a number. A number is in E.164 form
// already (model.NormalizePhone); no number finds nobody.
func (s *Store) UserByPhone(ctx context.Context, phone string) (*model.User, error) {
	if phone == "" {
		return nil, ErrNotFound
	}

	var user model.User
	err := s.db.WithContext(ctx).Preload("Roles", byName).First(&user, "phone = ?", phone).Error
	if err != nil {
		return nil, translate(err)
	}

	return &user, nil
}

// UserByUsername finds the account with a username, kept lower-case
// (model.NormalizeUsername); no username finds nobody.
func (s *Store) UserByUsername(ctx context.Context, username string) (*model.User, error) {
	if username == "" {
		return nil, ErrNotFound
	}

	var user model.User
	err := s.db.WithContext(ctx).First(&user, "username = ?", username).Error
	if err != nil {
		return nil, translate(err)
	}

	return &user, nil
}

// CreatePhoneCode starts a sign-in waiting for a code sent to a number. A
// number is sent at most one code every `resend`, however many sign-ins are
// started for it, since every one is a message somebody pays for: false
// when the last went too recently. Other sign-ins waiting for the number
// stay, so starting one cannot cancel somebody else's.
func (s *Store) CreatePhoneCode(ctx context.Context, code *model.PhoneCode, resend time.Duration) (bool, error) {
	created := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "phone:"+code.Phone).Error; err != nil {
			return err
		}

		var recent int64
		err := tx.Model(&model.PhoneCode{}).
			Where("phone = ? AND sent_at > ?", code.Phone, code.SentAt.Add(-resend)).
			Count(&recent).Error
		if err != nil || recent > 0 {
			return err
		}

		created = true

		return tx.Create(code).Error
	})

	return created, translate(err)
}

func (s *Store) PhoneCodeByHash(ctx context.Context, hash string) (*model.PhoneCode, error) {
	var code model.PhoneCode

	err := translate(s.db.WithContext(ctx).Where("handle_hash = ?", hash).First(&code).Error)
	if err != nil {
		return nil, err
	}

	return &code, nil
}

// RecordPhoneCodeAttempt counts a guess before it is compared, atomically and
// only while under `max` (RecordLoginCodeAttempt).
func (s *Store) RecordPhoneCodeAttempt(ctx context.Context, code *model.PhoneCode, max int) (int, bool, error) {
	var rows []struct {
		Attempts int
	}

	err := s.db.WithContext(ctx).Raw(
		`UPDATE phone_codes SET attempts = attempts + 1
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

// ConsumePhoneCode marks a code used conditionally, so of two right answers
// at once only one goes on.
func (s *Store) ConsumePhoneCode(ctx context.Context, code *model.PhoneCode, now time.Time) (bool, error) {
	result := s.db.WithContext(ctx).
		Model(&model.PhoneCode{}).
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

// ResendPhoneCode replaces a waiting sign-in's code, by the same channel or
// another, under the same rule as starting one: at most one message to the
// number every `resend`. expires_at stays, so a code asked for again and
// again still expires.
func (s *Store) ResendPhoneCode(ctx context.Context, code *model.PhoneCode, hash string, channel model.PhoneChannel, sentAt time.Time, resend time.Duration) (bool, error) {
	sent := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "phone:"+code.Phone).Error; err != nil {
			return err
		}

		var recent int64
		err := tx.Model(&model.PhoneCode{}).
			Where("phone = ? AND sent_at > ?", code.Phone, sentAt.Add(-resend)).
			Count(&recent).Error
		if err != nil || recent > 0 {
			return err
		}

		result := tx.Model(&model.PhoneCode{}).
			Where("id = ? AND used_at IS NULL", code.ID).
			Updates(map[string]any{"code_hash": hash, "channel": channel, "sent_at": sentAt})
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
	code.Channel = channel
	code.SentAt = sentAt

	return true, nil
}

// DeletePhoneCode forgets a sign-in whose code was never sent.
func (s *Store) DeletePhoneCode(ctx context.Context, id uuid.UUID) error {
	return translate(s.db.WithContext(ctx).Where("id = ? AND used_at IS NULL", id).Delete(&model.PhoneCode{}).Error)
}

// UnsendPhoneCode puts back a waiting sign-in's code and channel as they were
// before a resend that never went, so the code that did go still works.
func (s *Store) UnsendPhoneCode(ctx context.Context, was *model.PhoneCode) error {
	return translate(s.db.WithContext(ctx).Model(&model.PhoneCode{}).
		Where("id = ? AND used_at IS NULL", was.ID).
		Updates(map[string]any{"code_hash": was.CodeHash, "channel": was.Channel, "sent_at": was.SentAt}).Error)
}

// ProvePhone marks the account's number proved, by a code sent to it. When
// the account had nothing proved before (an administrator made it with a
// number nobody had answered for), whatever was left on it before goes, as
// with an address's first proof (clearBeforeProofIn).
func (s *Store) ProvePhone(ctx context.Context, user *model.User, at time.Time, proved model.AuditLog) error {
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var rows []struct {
			IsEmailVerified bool
			IsPhoneVerified bool
		}
		err := tx.Raw("SELECT is_email_verified, is_phone_verified FROM users WHERE id = ? FOR UPDATE", user.ID).Scan(&rows).Error
		if err != nil || len(rows) == 0 || rows[0].IsPhoneVerified {
			return err
		}

		if !rows[0].IsEmailVerified {
			if ended, err = clearBeforeProofIn(tx, user.ID, at, proved); err != nil {
				return err
			}
		}

		return tx.Model(&model.User{}).Where("id = ?", user.ID).UpdateColumn("is_phone_verified", true).Error
	})
	if err != nil {
		return translate(err)
	}

	user.IsPhoneVerified = true
	s.sessionsEnded(ctx, ended)

	return nil
}
