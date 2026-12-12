package integration

import (
	"net/http"
	"strings"
	"testing"
)

// Social sign-in with what each provider proves: an address, a number, both
// or neither. Telegram gives a number and never an address; VK and Yandex an
// address they never say they proved.

// socialAccount is the account a provider's subject is connected to, read
// from the database.
type socialAccount struct {
	ID              string
	Email           string
	IsEmailVerified bool
	Phone           string
	IsPhoneVerified bool
	Username        string
	FirstName       string
}

func accountOf(t *testing.T, s *liveServer, subject string) (socialAccount, int64) {
	t.Helper()

	var accounts []socialAccount
	err := s.db.Raw(`SELECT u.id, u.email, u.is_email_verified, u.phone, u.is_phone_verified, u.username, u.first_name
		FROM users u JOIN social_identities i ON i.user_id = u.id WHERE i.subject = ?`, subject).Scan(&accounts).Error
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) == 0 {
		return socialAccount{}, 0
	}

	return accounts[0], int64(len(accounts))
}

func signedIn(t *testing.T, b *browser, start string) {
	t.Helper()

	if landed := through(t, b, start); strings.HasPrefix(landed.String(), testAccountURL+"/error") {
		t.Fatalf("the sign-in failed: %s (%s)", landed.Query().Get("error_description"), landed.Query().Get("reason"))
	}
	if status := b.account(http.MethodGet, "/me", nil, nil); status != http.StatusOK {
		t.Fatalf("after the sign-in, /me = %d, want the account signed in", status)
	}
}

func refused(t *testing.T, b *browser, start, reason string) {
	t.Helper()

	landed := through(t, b, start)
	if !strings.HasPrefix(landed.String(), testAccountURL+"/error") || landed.Query().Get("reason") != reason {
		t.Fatalf("the sign-in landed at %s, want the error page with %s", landed, reason)
	}
}

// A provider that proves neither an address nor a number makes an account
// that signs in through it alone, under the default flow that requires a
// proved way in, and the same person lands on it again next time.
func TestLiveSocialSignInWithoutAnAddressOrANumberMakesAnAccount(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()

	provider := newFakeProvider(t, map[string]any{"sub": "vk-1", "given_name": "Ada"})
	_, start := provider.register(t, s, super, nil)

	signedIn(t, s.browser(), start)

	account, count := accountOf(t, s, "vk-1")
	if count != 1 {
		t.Fatalf("%d accounts hold the subject, want one", count)
	}
	if account.Email != "" || account.Phone != "" || account.Username == "" || account.FirstName != "Ada" {
		t.Errorf("account = %+v, want no address or number, a username and the name", account)
	}

	signedIn(t, s.browser(), start)
	if again, _ := accountOf(t, s, "vk-1"); again.ID != account.ID {
		t.Errorf("the second sign-in landed on %s, want %s", again.ID, account.ID)
	}
	var total int64
	if err := s.db.Raw(`SELECT count(*) FROM users`).Scan(&total).Error; err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Errorf("%d accounts, want the one", total)
	}
}

// A provider that proves a number (Telegram) makes the account with it,
// proved; one that only sends a number gives none.
func TestLiveSocialSignInKeepsAProvedNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		claims map[string]any
		phone  string
	}{
		{
			name:   "proved",
			claims: map[string]any{"sub": "tg-1", "phone_number": "+996555100001", "phone_number_verified": true},
			phone:  "+996555100001",
		},
		{
			name:   "not said to be proved",
			claims: map[string]any{"sub": "tg-1", "phone_number": "+996555100001"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := newLiveServer(t)
			provider := newFakeProvider(t, tt.claims)
			_, start := provider.register(t, s, s.superAdmin(), nil)

			signedIn(t, s.browser(), start)

			account, _ := accountOf(t, s, "tg-1")
			if account.Phone != tt.phone || account.IsPhoneVerified != (tt.phone != "") {
				t.Errorf("account = %+v, want the number %q, proved", account, tt.phone)
			}
			if account.Email != "" {
				t.Errorf("account has the address %q, which nobody sent", account.Email)
			}
		})
	}
}

// A proved number already on an account links to it only where the
// administrator allows linking by number and the account proved it too;
// otherwise the person is told to sign in as they usually do, and no second
// account is made with it.
func TestLiveSocialSignInLinksAProvedNumberOnlyWhenAllowed(t *testing.T) {
	t.Parallel()

	const number = "+996555100002"

	tests := []struct {
		name          string
		linkByNumber  bool
		accountProved bool
		links         bool
	}{
		{name: "linking by number off", linkByNumber: false, accountProved: true},
		{name: "the account never proved it", linkByNumber: true, accountProved: false},
		{name: "allowed, and proved on both sides", linkByNumber: true, accountProved: true, links: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := newLiveServer(t)
			super := s.superAdmin()

			var made struct {
				User idOnly `json:"user"`
			}
			super.must(http.StatusCreated, http.MethodPost, "/users", map[string]any{
				"phone": number, "is_phone_verified": tt.accountProved,
			}, &made)

			provider := newFakeProvider(t, map[string]any{
				"sub": "tg-2", "phone_number": number, "phone_number_verified": true,
			})
			b, start := provider.register(t, s, super, map[string]any{"link_verified_phones": tt.linkByNumber})

			if !tt.links {
				refused(t, b, start, "social_link_refused")
				if _, count := accountOf(t, s, "tg-2"); count != 0 {
					t.Error("the identity was connected anyway")
				}
				return
			}

			signedIn(t, b, start)
			if account, _ := accountOf(t, s, "tg-2"); account.ID != made.User.ID {
				t.Errorf("the identity went to %s, want the account with the number, %s", account.ID, made.User.ID)
			}
		})
	}
}

// An account that signs in only through a provider keeps that way in: the
// panel may not disconnect it, delete the provider under it, or edit the
// account into one that needs an address it does not have.
func TestLiveAnAccountsOnlyWayInIsKept(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	super := s.superAdmin()

	provider := newFakeProvider(t, map[string]any{"sub": "vk-2"})
	_, start := provider.register(t, s, super, nil)
	signedIn(t, s.browser(), start)

	account, _ := accountOf(t, s, "vk-2")

	var got struct {
		User struct {
			SocialAccounts []struct {
				ID string `json:"id"`
			} `json:"social_accounts"`
		} `json:"user"`
	}
	super.must(http.StatusOK, http.MethodGet, "/users/"+account.ID, nil, &got)
	if len(got.User.SocialAccounts) != 1 {
		t.Fatalf("%d providers on the record, want one", len(got.User.SocialAccounts))
	}

	var problem problemBody
	if status := super.do(http.MethodDelete, "/users/"+account.ID+"/social-accounts/"+got.User.SocialAccounts[0].ID, nil, &problem); status != http.StatusConflict || problem.Code != "user_social_account_only_way_in" {
		t.Errorf("disconnecting the only way in = %d %s, want 409 user_social_account_only_way_in", status, problem.Code)
	}

	var providerID string
	if err := s.db.Raw(`SELECT id FROM social_providers WHERE slug = 'fake'`).Scan(&providerID).Error; err != nil {
		t.Fatal(err)
	}
	problem = problemBody{}
	if status := super.do(http.MethodDelete, "/social-providers/"+providerID, nil, &problem); status != http.StatusConflict || problem.Code != "social_provider_only_way_in" {
		t.Errorf("deleting the provider = %d %s, want 409 social_provider_only_way_in", status, problem.Code)
	}

	// Edited with neither, it stays as it is; a new account may not.
	super.must(http.StatusOK, http.MethodPatch, "/users/"+account.ID, map[string]any{"first_name": "Renamed"}, nil)
	problem = problemBody{}
	if status := super.do(http.MethodPost, "/users", map[string]any{"first_name": "Nobody"}, &problem); status != http.StatusBadRequest || problem.Code != "user_contact_required" {
		t.Errorf("a new account with neither = %d %s, want 400 user_contact_required", status, problem.Code)
	}

	// Given a number, its provider may go.
	super.must(http.StatusOK, http.MethodPatch, "/users/"+account.ID, map[string]any{"phone": "+996555100003"}, nil)
	super.must(http.StatusNoContent, http.MethodDelete, "/users/"+account.ID+"/social-accounts/"+got.User.SocialAccounts[0].ID, nil, nil)
}
