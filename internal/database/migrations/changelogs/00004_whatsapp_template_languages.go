package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(4, upWhatsAppTemplateLanguages, downWhatsAppTemplateLanguages)
}

// upWhatsAppTemplateLanguages lets a code go in the sign-in page's language:
// the WhatsApp template's language for each page language. Empty, every
// page gets the one template language, as before.
func upWhatsAppTemplateLanguages(_ context.Context, tx *sql.Tx) error {
	return run(tx, "add the WhatsApp template languages",
		`ALTER TABLE phone_settings ADD COLUMN whatsapp_template_languages jsonb NOT NULL DEFAULT '{}'`,
	)
}

// downWhatsAppTemplateLanguages removes them. Lost: which template language
// each page language had.
func downWhatsAppTemplateLanguages(_ context.Context, tx *sql.Tx) error {
	return run(tx, "remove the WhatsApp template languages",
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS whatsapp_template_languages`,
	)
}
