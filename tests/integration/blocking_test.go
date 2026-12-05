package integration

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/a1i6ek/authentication/internal/oauth"
)

type problemAnswer struct {
	Code string `json:"code"`
}

// A blocked user is frozen: what they had ends at once, nothing new starts,
// and links mailed before do not work. They are told they are blocked only
// after proving whose account it is. Unblocking brings nothing back.
func TestLiveABlockedUserIsFrozen(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	signedIn := f.s.browser()
	verifier, challenge := pkce(t)
	tokens := f.exchange(f.signIn(signedIn, challenge).Query().Get("code"), verifier)
	access, refresh := tokens.str("access_token"), tokens.str("refresh_token")
	if tokens.status != http.StatusOK || refresh == "" {
		t.Fatalf("exchange = %d %v", tokens.status, tokens.body)
	}

	// A reset link mailed before the block.
	if status := f.s.browser().account(http.MethodPost, "/forgot-password", map[string]string{"email": adaEmail}, nil); status != http.StatusAccepted {
		t.Fatalf("forgot password = %d", status)
	}
	resetToken := linkIn(t, f.s.mail.wait(t, adaEmail).Body, "/reset-password").Query().Get("token")

	block := "/users/" + f.userID + "/block"
	f.super.must(http.StatusNoContent, http.MethodPut, block, nil, nil)
	// Again: nothing more happens, and it is not an error.
	f.super.must(http.StatusNoContent, http.MethodPut, block, nil, nil)

	var told problemAnswer
	if status := signedIn.account(http.MethodGet, "/me", nil, &told); status != http.StatusForbidden || told.Code != "account_blocked" {
		t.Errorf("the signed-in browser's /me = %d %q, want 403 account_blocked", status, told.Code)
	}
	// Said once: the cookie is gone, so the browser can sign somebody else in.
	if status := signedIn.account(http.MethodGet, "/me", nil, nil); status != http.StatusUnauthorized {
		t.Errorf("/me after being told = %d, want 401", status)
	}

	assertFrozen := func(when string) {
		t.Helper()
		if after := f.token("/oauth2/token", f.clientID, f.clientSecret, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}); after.str("error") != "invalid_grant" {
			t.Errorf("%s: refresh = %d %v, want invalid_grant", when, after.status, after.body)
		}
		if status := f.userinfoStatus(access); status != http.StatusUnauthorized {
			t.Errorf("%s: userinfo = %d, want 401", when, status)
		}
		if seen := f.token("/oauth2/introspect", f.clientID, f.clientSecret, url.Values{"token": {access}}); seen.body["active"] != false {
			t.Errorf("%s: introspection = %v, want inactive", when, seen.body)
		}
		var reset problemAnswer
		if status := f.s.browser().account(http.MethodPost, "/reset-password", map[string]string{"token": resetToken, "password": "ada-new-password-1"}, &reset); status == http.StatusOK {
			t.Errorf("%s: a reset link mailed before the block still worked", when)
		}
	}
	assertFrozen("blocked")

	// The refresh token's holder has proved whose account it is, so its app
	// is told why, and can say so rather than ask for a sign-in.
	if after := f.token("/oauth2/token", f.clientID, f.clientSecret, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}); after.str("error_description") != oauth.RefreshAccountBlocked {
		t.Errorf("refresh while blocked = %d %v, want %q", after.status, after.body, oauth.RefreshAccountBlocked)
	}

	tests := []struct {
		name     string
		password string
		want     string
	}{
		// The wrong password learns nothing about the account.
		{"the wrong password", "not-ada-password", "invalid_credentials"},
		{"the right password", adaPassword, "account_blocked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var answer problemAnswer
			f.s.browser().account(http.MethodPost, "/login", map[string]string{"email": adaEmail, "password": tt.password}, &answer)
			if answer.Code != tt.want {
				t.Errorf("login = %q, want %q", answer.Code, tt.want)
			}
		})
	}

	// An administrator saving a copy read before the block does not undo it.
	f.super.must(http.StatusOK, http.MethodPatch, "/users/"+f.userID, map[string]any{
		"email": adaEmail, "first_name": "Ada", "last_name": "Lovelace", "is_active": true,
	}, nil)
	var got struct {
		User struct {
			IsBlocked bool `json:"is_blocked"`
		} `json:"user"`
	}
	f.super.must(http.StatusOK, http.MethodGet, "/users/"+f.userID, nil, &got)
	if !got.User.IsBlocked {
		t.Fatal("saving the user unblocked them")
	}

	f.super.must(http.StatusNoContent, http.MethodDelete, block, nil, nil)
	assertFrozen("unblocked")
	if after := f.token("/oauth2/token", f.clientID, f.clientSecret, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}); after.str("error_description") == oauth.RefreshAccountBlocked {
		t.Errorf("refresh once unblocked still says the account is blocked: %v", after.body)
	}

	// They sign in afresh.
	_, again := pkce(t)
	f.signIn(f.s.browser(), again)
}

// Blocking is changing a user: an administrator who may only read users may
// not.
func TestLiveOnlyAnAdministratorWhoMayChangeUsersBlocksThem(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	const email, password = "auditor@example.com", "auditor-password-1"
	f.super.must(http.StatusCreated, http.MethodPost, "/admins", map[string]any{
		"email": email, "first_name": "Auditor", "status": "active",
		"password": password, "confirm_password": password,
		"assignments": []map[string]any{{"role_id": f.super.adminRoleID("auditor")}},
	}, nil)
	reader := f.s.client()
	if status := reader.login(email, password); status != http.StatusOK {
		t.Fatalf("auditor login = %d", status)
	}

	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		if status := reader.do(method, "/users/"+f.userID+"/block", nil, nil); status != http.StatusForbidden {
			t.Errorf("%s by an administrator without users.write = %d, want 403", method, status)
		}
	}
}
