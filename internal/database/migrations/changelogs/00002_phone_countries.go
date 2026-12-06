package changelogs

import (
	"context"
	"database/sql"
	"fmt"
)

func init() {
	add(2, upPhoneCountries, downPhoneCountries)
}

// upPhoneCountries lets the panel say which countries' numbers may sign in,
// and which the number field starts on. An empty list lets every one, so
// nothing changes until an administrator picks.
func upPhoneCountries(_ context.Context, tx *sql.Tx) error {
	return run(tx, "add the phone countries",
		`ALTER TABLE phone_settings ADD COLUMN countries jsonb NOT NULL DEFAULT '[]'`,
		`ALTER TABLE phone_settings ADD COLUMN default_country varchar(2) NOT NULL DEFAULT ''`,
	)
}

// downPhoneCountries removes them. Lost: which countries were picked.
func downPhoneCountries(_ context.Context, tx *sql.Tx) error {
	return run(tx, "remove the phone countries",
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS default_country`,
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS countries`,
	)
}

// run runs statements in order in a changelog's transaction, naming the
// change in what a failure says.
func run(tx *sql.Tx, what string, statements ...string) error {
	for _, statement := range statements {
		if _, err := tx.Exec(statement); err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
	}
	return nil
}
