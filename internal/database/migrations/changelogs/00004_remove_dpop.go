package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(4, upRemoveDPoP, downRemoveDPoP)
}

// upRemoveDPoP takes out token binding (ADR 0014). What was bound to a key is
// ended rather than unbound: a refresh token, code or pending request bound to
// a key would otherwise become a bearer credential for whoever had copied it.
// The people it belonged to sign in again.
func upRemoveDPoP(ctx context.Context, tx *sql.Tx) error {
	for _, statement := range []string{
		`DELETE FROM refresh_tokens WHERE dpop_key <> ''`,
		`DELETE FROM authorization_codes WHERE dpop_key <> ''`,
		`DELETE FROM authorization_requests WHERE dpop_key <> ''`,
		`ALTER TABLE refresh_tokens DROP COLUMN dpop_key`,
		`ALTER TABLE authorization_codes DROP COLUMN dpop_key`,
		`ALTER TABLE authorization_requests DROP COLUMN dpop_key`,
		`ALTER TABLE applications DROP COLUMN dpop_bound_access_tokens`,
		`DROP TABLE dpop_proofs`,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

// downRemoveDPoP puts the columns and the table back as the setup made them,
// empty: nothing is bound, and the tokens ended on the way up stay ended.
func downRemoveDPoP(ctx context.Context, tx *sql.Tx) error {
	for _, statement := range []string{
		`CREATE TABLE dpop_proofs (
			id uuid NOT NULL,
			created_at timestamp with time zone NOT NULL,
			updated_at timestamp with time zone NOT NULL,
			hash character varying(64) NOT NULL,
			expires_at timestamp with time zone NOT NULL
		)`,
		`ALTER TABLE dpop_proofs ADD CONSTRAINT dpop_proofs_pkey PRIMARY KEY (id)`,
		`CREATE INDEX idx_dpop_proofs_expires_at ON dpop_proofs USING btree (expires_at)`,
		`CREATE UNIQUE INDEX idx_dpop_proofs_hash ON dpop_proofs USING btree (hash)`,
		`ALTER TABLE applications ADD COLUMN dpop_bound_access_tokens boolean DEFAULT false NOT NULL`,
		`ALTER TABLE authorization_requests ADD COLUMN dpop_key character varying(43) DEFAULT '' NOT NULL`,
		`ALTER TABLE authorization_codes ADD COLUMN dpop_key character varying(43) DEFAULT '' NOT NULL`,
		`ALTER TABLE refresh_tokens ADD COLUMN dpop_key character varying(64) DEFAULT '' NOT NULL`,
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
