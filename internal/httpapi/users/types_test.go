package users

import (
	"testing"

	"github.com/a1i6ek/vard/internal/httpapi/apitypes"
	"github.com/a1i6ek/vard/internal/model"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "UserRecord", model.User{})
	apitypes.Match(t, apitypes.Console, "UserPage", pageResponse{})
	apitypes.Match(t, apitypes.Console, "RoleMapping", mappedRole{})
}
