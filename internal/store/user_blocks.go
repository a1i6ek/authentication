package store

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/authentication/internal/model"
)

// What a user could still finish a sign-in or change their account with:
// emailed links and codes, and sign-ins waiting for a second factor.
var unfinishedStatements = []string{
	"UPDATE password_resets SET used_at = @at WHERE user_id = @user AND used_at IS NULL",
	"UPDATE email_verifications SET used_at = @at WHERE user_id = @user AND used_at IS NULL",
	"UPDATE login_codes SET used_at = @at WHERE email = (SELECT email FROM users WHERE id = @user) AND used_at IS NULL",
	"DELETE FROM pending_sign_ins WHERE user_id = @user",
}

// UserBlockChange is what blocking or unblocking a user did.
type UserBlockChange struct {
	// Changed is false when they already were, and then nothing was done.
	Changed  bool
	Sessions int64
	Tokens   int64
}

// SetUserBlocked blocks or unblocks a user, and is the only thing that writes
// is_blocked (SaveUser leaves it alone). Blocking ends all they have in the
// same transaction: sessions, tokens, devices, links, codes and unfinished
// sign-ins. Unblocking ends it all again, because a request that read the
// user just before the block may have written something just after it, which
// was refused only for as long as the block lasted.
func (s *Store) SetUserBlocked(ctx context.Context, user uuid.UUID, blocked bool, at time.Time) (UserBlockChange, error) {
	var change UserBlockChange
	var ended endedSessions

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.User{}).
			Where("id = ? AND is_blocked <> ?", user, blocked).
			Update("is_blocked", blocked)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		change.Changed = true

		var err error
		if ended, change.Tokens, err = signOutUserIn(tx, user, at); err != nil {
			return err
		}
		change.Sessions = int64(len(ended.sessions))

		for _, statement := range unfinishedStatements {
			if err := tx.Exec(statement, map[string]any{"at": at, "user": user}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return UserBlockChange{}, translate(err)
	}

	s.sessionsEnded(ctx, ended)

	return change, nil
}
