package applications

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "Application", applicationResponse{})
	apitypes.Match(t, apitypes.Console, "ApplicationWithSecret", secretResponse{})
	apitypes.Match(t, apitypes.Console, "ApplicationPage", pageResponse{})
	apitypes.Match(t, apitypes.Console, "APIAccess", accessAPI{})
	apitypes.Match(t, apitypes.Console, "LogoutDelivery", logoutDelivery{})
}
