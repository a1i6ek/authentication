package activity

import (
	"testing"

	"github.com/a1i6ek/authentication/internal/http/apitypes"
)

// Each answer has the fields of its type in web/console's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Console, "ActivityTarget", targetResponse{})
	apitypes.Match(t, apitypes.Console, "ActivityEvent", eventResponse{})
	apitypes.Match(t, apitypes.Console, "LogEntry", logResponse{})
	apitypes.Match(t, apitypes.Console, "LogPage", logsResponse{})
	apitypes.Match(t, apitypes.Console, "Overview", overviewResponse{})
}
