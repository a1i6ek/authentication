package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(6, upAddShippedLanguages, downAddShippedLanguages)
}

// upAddShippedLanguages installs Russian and Kyrgyz, whose text now ships
// with the server, turned on after the languages there are. One already
// added in the panel is kept as it was, with its text: the shipped text
// fills only what it left untranslated.
func upAddShippedLanguages(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO languages (id, created_at, updated_at, code, name, native_name, is_enabled, is_default, "position")
		SELECT gen_random_uuid(), now(), now(), shipped.code, shipped.name, shipped.native_name, true, false,
			(SELECT COALESCE(MAX("position"), 0) FROM languages) + shipped.after
		FROM (VALUES ('ru', 'Russian', 'Русский', 1), ('ky', 'Kyrgyz', 'Кыргызча', 2))
			AS shipped (code, name, native_name, after)
		ON CONFLICT (code) DO NOTHING`)
	return err
}

// downAddShippedLanguages removes Russian and Kyrgyz, with any text stored
// for them, unless one is the default; whoever had chosen one sees the
// default from their next page on.
func downAddShippedLanguages(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM translations
		WHERE language_id IN (SELECT id FROM languages WHERE code IN ('ru', 'ky') AND NOT is_default)`); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM languages WHERE code IN ('ru', 'ky') AND NOT is_default`)
	return err
}
