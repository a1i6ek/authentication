package organization

import (
	"testing"

	"github.com/a1i6ek/vard/internal/httpapi/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "Organization", organizationResponse{})
}
