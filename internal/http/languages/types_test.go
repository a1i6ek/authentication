package languages

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "Language", languageResponse{})
	apitypes.Match(t, apitypes.Admin, "LanguageList", listResponse{})
	apitypes.Match(t, apitypes.Admin, "Translation", translationResponse{})
}
