package phone

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"
)

func sign(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// Only a post signed with the app's own secret is Meta's.
func TestValidSignatureTakesOnlyTheAppsOwn(t *testing.T) {
	const secret, body = "app-secret", `{"entry":[]}`

	for _, tt := range []struct {
		name   string
		secret string
		body   string
		header string
		want   bool
	}{
		{"signed by the app", secret, body, sign(secret, body), true},
		{"signed by another secret", secret, body, sign("another", body), false},
		{"a body changed after signing", secret, body + " ", sign(secret, body), false},
		{"no prefix", secret, body, sign(secret, body)[len("sha256="):], false},
		{"sha1", secret, body, "sha1=" + sign(secret, body)[len("sha256="):], false},
		{"not hex", secret, body, "sha256=zz", false},
		{"no signature", secret, body, "", false},
		{"no secret set up", "", body, sign("", body), false},
	} {
		if got := ValidSignature([]byte(tt.secret), []byte(tt.body), tt.header); got != tt.want {
			t.Errorf("%s: = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// Reports are read only for our own number, and a failure says Meta's code
// and title.
func TestReadWebhookReadsOurNumbersReports(t *testing.T) {
	body := `{"object":"whatsapp_business_account","entry":[{"id":"waba","changes":[
		{"field":"messages","value":{"metadata":{"phone_number_id":"1065"},"statuses":[
			{"id":"wamid.1","status":"delivered","timestamp":"1796600000","recipient_id":"996555123456"},
			{"id":"wamid.2","status":"failed","timestamp":"1796600060","recipient_id":"996555123457",
			 "errors":[{"code":131026,"title":"Message undeliverable"}]},
			{"id":"wamid.3","status":"something new","timestamp":"1796600061"}
		]}},
		{"field":"messages","value":{"metadata":{"phone_number_id":"another"},"statuses":[
			{"id":"wamid.4","status":"failed","timestamp":"1796600070"}
		]}},
		{"field":"message_template_status_update","value":{}}
	]}]}`

	reports, err := ReadWebhook([]byte(body), "1065")
	if err != nil {
		t.Fatal(err)
	}

	want := []Report{
		{Status: "delivered", At: time.Unix(1796600000, 0).UTC()},
		{Status: "failed", At: time.Unix(1796600060, 0).UTC(), Failure: "131026 Message undeliverable"},
		{Status: "other", At: time.Unix(1796600061, 0).UTC()},
	}
	if len(reports) != len(want) {
		t.Fatalf("reports = %+v, want %+v", reports, want)
	}
	for i := range want {
		if reports[i] != want[i] {
			t.Errorf("report %d = %+v, want %+v", i, reports[i], want[i])
		}
	}

	if none, _ := ReadWebhook([]byte(body), ""); len(none) != 0 {
		t.Errorf("with no number set up, reports = %+v, want none", none)
	}
	if _, err := ReadWebhook([]byte(`<html>`), "1065"); err == nil {
		t.Error("a body that is not JSON was read")
	}
}
