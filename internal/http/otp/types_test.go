package otp

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "OTPSettings", settingsResponse{})
	apitypes.Match(t, apitypes.Admin, "OTPFlow", usingFlow{})
	apitypes.Match(t, apitypes.Admin, "OTPLimits", limits{})
	apitypes.Match(t, apitypes.Admin, "OTPResponse", response{})
}
