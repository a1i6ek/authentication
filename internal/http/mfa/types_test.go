package mfa

import (
	"testing"

	"github.com/a1i6ek/id/internal/admin"
	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "MfaStatus", auth.MFAStatus{})
	apitypes.Match(t, apitypes.Admin, "MfaEnrolment", auth.Enrolment{})
	apitypes.Match(t, apitypes.Admin, "AdminPasskey", auth.Passkey{})
}
