package account

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
	"github.com/a1i6ek/authentication/internal/oauth"
)

// Each answer has the fields of its type in web/id's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.ID, "DevicePage", oauth.DevicePage{})
	apitypes.Match(t, apitypes.ID, "DeviceOrigin", oauth.DeviceOrigin{})
	apitypes.Match(t, apitypes.ID, "ConsentPage", oauth.ConsentPage{})
}
