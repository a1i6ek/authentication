package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(2, upAddApplicationAllowedOrigins, downAddApplicationAllowedOrigins)
}

// upAddApplicationAllowedOrigins gives each application the origins a browser
// may call the provider's endpoints from for it. Empty, as every existing one
// starts, a web or SPA application allows its redirect URIs' origins.
func upAddApplicationAllowedOrigins(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `ALTER TABLE applications ADD COLUMN allowed_origins jsonb`)
	return err
}

// downAddApplicationAllowedOrigins drops the column: the origins listed are
// lost, and every application goes back to its redirect URIs' origins.
func downAddApplicationAllowedOrigins(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `ALTER TABLE applications DROP COLUMN allowed_origins`)
	return err
}
