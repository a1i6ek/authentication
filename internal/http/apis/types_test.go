package apis

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "API", apiResponse{})
	apitypes.Match(t, apitypes.Console, "APIScope", scopeResponse{})
	apitypes.Match(t, apitypes.Console, "APIApplication", applicationAccess{})
	apitypes.Match(t, apitypes.Console, "APIIntrospector", introspector{})
	apitypes.Match(t, apitypes.Console, "APIExchangeRule", exchangeRule{})
	apitypes.Match(t, apitypes.Console, "APILogEntry", logEntry{})
}
