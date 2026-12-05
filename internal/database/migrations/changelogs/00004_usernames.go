package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(4, upUsernames, downUsernames)
}

// upUsernames gives accounts a handle of their own, asked for at sign-up and
// shown, never signed in with. Its unique index comes next, outside a
// transaction.
func upUsernames(_ context.Context, tx *sql.Tx) error {
	return run(tx, "add usernames",
		`SET LOCAL statement_timeout = 0`,
		`ALTER TABLE users ADD COLUMN username varchar(32) NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD CONSTRAINT chk_users_username
			CHECK (username = '' OR username ~ '^[a-z0-9][a-z0-9_.]{2,31}$')`,
	)
}

// downUsernames removes them. Lost: every username.
func downUsernames(_ context.Context, tx *sql.Tx) error {
	return run(tx, "remove usernames",
		`ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_username`,
		`ALTER TABLE users DROP COLUMN IF EXISTS username`,
	)
}
