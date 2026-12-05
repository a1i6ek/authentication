package otp

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "OTPSettings", settingsResponse{})
	apitypes.Match(t, apitypes.Console, "OTPFlow", usingFlow{})
	apitypes.Match(t, apitypes.Console, "OTPLimits", limits{})
	apitypes.Match(t, apitypes.Console, "OTPResponse", response{})
}
