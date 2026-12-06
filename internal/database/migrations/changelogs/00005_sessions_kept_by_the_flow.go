package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(5, upSessionsKeptByTheFlow, downSessionsKeptByTheFlow)
}

// upSessionsKeptByTheFlow drops the "stay signed in" box each waiting
// sign-in carried: whether a session outlives the browser is now the flow's
// to say (login_flows.allow_remember_me), for every sign-in alike.
func upSessionsKeptByTheFlow(_ context.Context, tx *sql.Tx) error {
	return run(tx, "drop the per-sign-in remember choice",
		`ALTER TABLE login_codes DROP COLUMN remember_me`,
		`ALTER TABLE phone_codes DROP COLUMN remember_me`,
		`ALTER TABLE passkey_logins DROP COLUMN remember_me`,
		`ALTER TABLE pending_sign_ins DROP COLUMN remember_me`,
	)
}

// downSessionsKeptByTheFlow puts the columns back. Lost: nothing a waiting
// sign-in needs; one finished after the downgrade is kept as if the box
// were left unticked.
func downSessionsKeptByTheFlow(_ context.Context, tx *sql.Tx) error {
	return run(tx, "restore the per-sign-in remember choice",
		`ALTER TABLE login_codes ADD COLUMN remember_me boolean NOT NULL DEFAULT false`,
		`ALTER TABLE login_codes ALTER COLUMN remember_me DROP DEFAULT`,
		`ALTER TABLE phone_codes ADD COLUMN remember_me boolean NOT NULL DEFAULT false`,
		`ALTER TABLE phone_codes ALTER COLUMN remember_me DROP DEFAULT`,
		`ALTER TABLE passkey_logins ADD COLUMN remember_me boolean NOT NULL DEFAULT false`,
		`ALTER TABLE passkey_logins ALTER COLUMN remember_me DROP DEFAULT`,
		`ALTER TABLE pending_sign_ins ADD COLUMN remember_me boolean NOT NULL DEFAULT false`,
		`ALTER TABLE pending_sign_ins ALTER COLUMN remember_me DROP DEFAULT`,
	)
}
