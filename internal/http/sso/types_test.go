package sso

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	// The model sends its certificate as sp_certificate too; the panel reads
	// the copy under service_provider.
	apitypes.Match(t, apitypes.Admin, "SSOConnection", connectionResponse{}, "sp_certificate")
	apitypes.Match(t, apitypes.Admin, "SSOIdentityProvider", identityProvider{})
	apitypes.Match(t, apitypes.Admin, "SSOTestResult", testResponse{})
	apitypes.Match(t, apitypes.Admin, "SSODomainProof", domainProof{})
}
