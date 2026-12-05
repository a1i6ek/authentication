package mailsettings

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "MailSettings", settingsResponse{})
	apitypes.Match(t, apitypes.Console, "MailResponse", response{})
	apitypes.Match(t, apitypes.Console, "MailLanguageContent", languageContent{})
	apitypes.Match(t, apitypes.Console, "MailContent", contentResponse{})
}
