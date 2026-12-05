package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(6, upEveryUserHasAUsername, downEveryUserHasAUsername)
}

// upEveryUserHasAUsername gives every account without a username one, made
// as store.CreateUser makes them: the address before the @ and any +tag, in
// a username's letters, or "user". The first account with a base free of
// any other username keeps it bare; the rest, and "user", get eight
// characters of their id's hash after it. Then no account may be without.
func upEveryUserHasAUsername(_ context.Context, tx *sql.Tx) error {
	return run(tx, "give every user a username",
		`SET LOCAL statement_timeout = 0`,

		`WITH named AS (
			SELECT id, COALESCE(NULLIF(left(ltrim(regexp_replace(
				replace(split_part(split_part(lower(email), '@', 1), '+', 1), '-', '_'),
				'[^a-z0-9_.]', '', 'g'), '_.'), 26), ''), 'user') AS base
			FROM users WHERE username = ''
		), ranked AS (
			SELECT id, base, row_number() OVER (PARTITION BY base ORDER BY id) AS n FROM named
		)
		UPDATE users SET username = CASE
			WHEN ranked.n = 1 AND ranked.base <> 'user' AND length(ranked.base) >= 3
				AND NOT EXISTS (SELECT 1 FROM users taken WHERE taken.username = ranked.base)
			THEN ranked.base
			ELSE left(ranked.base, 24) || left(md5(users.id::text), 8)
		END
		FROM ranked WHERE users.id = ranked.id`,

		`ALTER TABLE users DROP CONSTRAINT chk_users_username`,
		`ALTER TABLE users ADD CONSTRAINT chk_users_username
			CHECK (username ~ '^[a-z0-9][a-z0-9_.]{2,31}$')`,
	)
}

// downEveryUserHasAUsername lets an account be without one again. The
// usernames given stay.
func downEveryUserHasAUsername(_ context.Context, tx *sql.Tx) error {
	return run(tx, "let users be without a username",
		`ALTER TABLE users DROP CONSTRAINT chk_users_username`,
		`ALTER TABLE users ADD CONSTRAINT chk_users_username
			CHECK (username = '' OR username ~ '^[a-z0-9][a-z0-9_.]{2,31}$')`,
	)
}
