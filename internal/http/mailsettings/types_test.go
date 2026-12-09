package mailsettings

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "MailSettings", settingsResponse{})
	apitypes.Match(t, apitypes.Admin, "MailResponse", response{})
	apitypes.Match(t, apitypes.Admin, "MailLanguageContent", languageContent{})
	apitypes.Match(t, apitypes.Admin, "MailContent", contentResponse{})
}
