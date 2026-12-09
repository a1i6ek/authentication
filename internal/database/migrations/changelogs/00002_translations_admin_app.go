package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(2, upTranslationsAdminApp, downTranslationsAdminApp)
}

// upTranslationsAdminApp moves the panel's saved text from the app named
// console to the one named admin, as the panel is now called (i18n.Admin).
func upTranslationsAdminApp(_ context.Context, tx *sql.Tx) error {
	return run(tx, "name the panel's translations admin",
		`UPDATE translations SET app = 'admin' WHERE app = 'console'`)
}

// downTranslationsAdminApp names them console again. Nothing is lost.
func downTranslationsAdminApp(_ context.Context, tx *sql.Tx) error {
	return run(tx, "name the panel's translations console",
		`UPDATE translations SET app = 'console' WHERE app = 'admin'`)
}
