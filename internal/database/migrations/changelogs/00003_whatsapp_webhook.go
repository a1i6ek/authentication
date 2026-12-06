package changelogs

import (
	"context"
	"database/sql"
)

func init() {
	add(3, upWhatsAppWebhook, downWhatsAppWebhook)
}

// upWhatsAppWebhook keeps what Meta's webhook needs and says: the app secret
// its posts are signed with (sealed), and when it last reported on a
// message, and the last failure it reported.
func upWhatsAppWebhook(_ context.Context, tx *sql.Tx) error {
	return run(tx, "add the WhatsApp webhook",
		`ALTER TABLE phone_settings ADD COLUMN whatsapp_app_secret bytea`,
		`ALTER TABLE phone_settings ADD COLUMN whatsapp_reported_at timestamptz`,
		`ALTER TABLE phone_settings ADD COLUMN whatsapp_failure varchar(512) NOT NULL DEFAULT ''`,
		`ALTER TABLE phone_settings ADD COLUMN whatsapp_failed_at timestamptz`,
	)
}

// downWhatsAppWebhook removes them. Lost: the app secret, and the last
// reports.
func downWhatsAppWebhook(_ context.Context, tx *sql.Tx) error {
	return run(tx, "remove the WhatsApp webhook",
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS whatsapp_failed_at`,
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS whatsapp_failure`,
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS whatsapp_reported_at`,
		`ALTER TABLE phone_settings DROP COLUMN IF EXISTS whatsapp_app_secret`,
	)
}
