package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(5, upAddUserIsBlocked, downAddUserIsBlocked)
}

// upAddUserIsBlocked marks the users an administrator blocked. Nobody is to
// begin with. A constant default rewrites no rows, however many there are.
func upAddUserIsBlocked(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `ALTER TABLE users ADD COLUMN is_blocked boolean NOT NULL DEFAULT false`)
	return err
}

// downAddUserIsBlocked forgets who was blocked: every one of them who is
// active can sign in again.
func downAddUserIsBlocked(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `ALTER TABLE users DROP COLUMN is_blocked`)
	return err
}
