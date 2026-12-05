package admins

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "AdminRecord", adminResponse{})
	apitypes.Match(t, apitypes.Console, "AdminAssignment", assignmentResponse{})
	apitypes.Match(t, apitypes.Console, "AdminPage", pageResponse{})
	apitypes.Match(t, apitypes.Console, "Reference", reference{})
}
