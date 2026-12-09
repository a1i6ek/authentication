package activity

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "ActivityTarget", targetResponse{})
	apitypes.Match(t, apitypes.Admin, "ActivityEvent", eventResponse{})
	apitypes.Match(t, apitypes.Admin, "LogEntry", logResponse{})
	apitypes.Match(t, apitypes.Admin, "LogPage", logsResponse{})
	apitypes.Match(t, apitypes.Admin, "Overview", overviewResponse{})
}
