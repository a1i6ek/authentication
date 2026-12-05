package changelogs

import (
	"context"
	"database/sql"
	"fmt"
)

func init() {
	add(2, upPhoneSignIn, downPhoneSignIn)
}

// upPhoneSignIn lets an account sign in with a phone number instead of, or as
// well as, an address: users get a number and whether it is proved, and
// every account keeps at least one of the two. phone_codes holds sign-ins
// waiting for the code sent to a number, and phone_settings how codes are
// sent (Telegram's gateway, WhatsApp's Cloud API), one row like the mail
// settings'. The users' indexes change in the next changelog, outside a
// transaction.
func upPhoneSignIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "add phone sign-in",
		// The checks read every user; a large table may take past the
		// statement timeout.
		`SET LOCAL statement_timeout = 0`,

		`ALTER TABLE users ALTER COLUMN email SET DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN phone varchar(20) NOT NULL DEFAULT ''`,
		`ALTER TABLE users ADD COLUMN is_phone_verified boolean NOT NULL DEFAULT false`,
		`ALTER TABLE users ADD CONSTRAINT chk_users_phone_e164
			CHECK (phone = '' OR phone ~ '^\+[1-9][0-9]{6,14}$')`,
		`ALTER TABLE users ADD CONSTRAINT chk_users_contact CHECK (email <> '' OR phone <> '')`,

		`CREATE TABLE phone_codes (
			id          uuid         PRIMARY KEY,
			created_at  timestamptz  NOT NULL,
			updated_at  timestamptz  NOT NULL,
			handle_hash varchar(64)  NOT NULL,
			code_hash   varchar(64)  NOT NULL,
			phone       varchar(20)  NOT NULL,
			channel     varchar(16)  NOT NULL,
			request     varchar(64)  NOT NULL DEFAULT '',
			remember_me boolean      NOT NULL,
			attempts    bigint       NOT NULL,
			sent_at     timestamptz  NOT NULL,
			expires_at  timestamptz  NOT NULL,
			used_at     timestamptz,
			CONSTRAINT chk_phone_codes_channel CHECK (channel IN ('telegram', 'whatsapp'))
		)`,
		`CREATE UNIQUE INDEX idx_phone_codes_handle_hash ON phone_codes (handle_hash)`,
		`CREATE INDEX idx_phone_codes_expires_at ON phone_codes (expires_at)`,

		`CREATE TABLE phone_settings (
			id                       uuid         PRIMARY KEY,
			created_at               timestamptz  NOT NULL,
			updated_at               timestamptz  NOT NULL,
			telegram_enabled         boolean      NOT NULL,
			telegram_token           bytea,
			whatsapp_enabled         boolean      NOT NULL,
			whatsapp_phone_number_id varchar(64)  NOT NULL DEFAULT '',
			whatsapp_token           bytea,
			whatsapp_template        varchar(512) NOT NULL DEFAULT '',
			whatsapp_language        varchar(16)  NOT NULL DEFAULT ''
		)`,
		`CREATE UNIQUE INDEX idx_phone_settings_one_row ON phone_settings ((true))`,
	)
}

// downPhoneSignIn takes phone sign-in away. Lost: every account that has no
// address (it could not sign in any more), every number, the sign-ins
// waiting for a code, and the Telegram and WhatsApp settings.
func downPhoneSignIn(_ context.Context, tx *sql.Tx) error {
	return run(tx, "remove phone sign-in",
		`SET LOCAL statement_timeout = 0`,
		`DROP TABLE phone_settings`,
		`DROP TABLE phone_codes`,
		`DELETE FROM users WHERE email = ''`,
		`ALTER TABLE users DROP CONSTRAINT chk_users_contact`,
		`ALTER TABLE users DROP CONSTRAINT chk_users_phone_e164`,
		`ALTER TABLE users DROP COLUMN is_phone_verified`,
		`ALTER TABLE users DROP COLUMN phone`,
		`ALTER TABLE users ALTER COLUMN email DROP DEFAULT`,
	)
}

// run executes statements in order in the changelog's transaction.
func run(tx *sql.Tx, what string, statements ...string) error {
	for _, statement := range statements {
		if _, err := tx.Exec(statement); err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
	}
	return nil
}
