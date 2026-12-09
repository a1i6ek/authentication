package apis

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "API", apiResponse{})
	apitypes.Match(t, apitypes.Admin, "APIScope", scopeResponse{})
	apitypes.Match(t, apitypes.Admin, "APIApplication", applicationAccess{})
	apitypes.Match(t, apitypes.Admin, "APIIntrospector", introspector{})
	apitypes.Match(t, apitypes.Admin, "APIExchangeRule", exchangeRule{})
	apitypes.Match(t, apitypes.Admin, "APILogEntry", logEntry{})
}
