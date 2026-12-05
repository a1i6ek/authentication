package mfa

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/admin"
	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "MfaStatus", auth.MFAStatus{})
	apitypes.Match(t, apitypes.Console, "MfaEnrolment", auth.Enrolment{})
	apitypes.Match(t, apitypes.Console, "AdminPasskey", auth.Passkey{})
}
