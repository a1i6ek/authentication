package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(3, upAddApplicationLastUsedAt, downAddApplicationLastUsedAt)
}

// upAddApplicationLastUsedAt notes when each application last got a token,
// for the panel. Existing ones start with none: nothing earlier recorded it.
func upAddApplicationLastUsedAt(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `ALTER TABLE applications ADD COLUMN last_used_at timestamptz`)
	return err
}

// downAddApplicationLastUsedAt drops the column; only the panel read it.
func downAddApplicationLastUsedAt(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `ALTER TABLE applications DROP COLUMN last_used_at`)
	return err
}
