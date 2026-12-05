package languages

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "Language", languageResponse{})
	apitypes.Match(t, apitypes.Console, "LanguageList", listResponse{})
	apitypes.Match(t, apitypes.Console, "Translation", translationResponse{})
}
