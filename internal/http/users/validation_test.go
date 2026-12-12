package users

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/a1i6ek/id/internal/http/respond"
)

// TestUserRequestValidate covers the columns someone signs in with: an
// address, a number, or both, and neither may be stored when it is not one.
func TestUserRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		request userRequest
		want    string // the message, or "" when the record is fine
		// phone is the number kept, in E.164 form.
		phone string
		// creating is a new user's request, not an update's.
		creating bool
	}{
		{
			name:    "an address",
			request: userRequest{Email: "mira@example.com"},
		},
		{
			name:    "spaces and capitals are tidied away",
			request: userRequest{Email: "  Mira@Example.com "},
		},
		{
			name:     "nothing at all, for a new user",
			request:  userRequest{},
			creating: true,
			want:     "Give the user an email address, a phone number, or both.",
		},
		{
			name:     "spaces only, for a new user",
			request:  userRequest{Email: "   "},
			creating: true,
			want:     "Give the user an email address, a phone number, or both.",
		},
		{
			// Whether the account signs in through a social provider instead
			// is the handler's to check (build).
			name:    "nothing at all, in an update",
			request: userRequest{},
		},
		{
			name:    "a number alone, as people write it",
			request: userRequest{Phone: " +996 (555) 12-34-56 "},
			phone:   "+996555123456",
		},
		{
			name:    "an address and a number",
			request: userRequest{Email: "Mira@Example.com", Phone: "+996555123456"},
			phone:   "+996555123456",
		},
		{
			name:    "a number without its country code",
			request: userRequest{Phone: "0555 123 456"},
			want:    "Enter the phone number with its country code, starting with +, such as +996 555 123 456.",
		},
		{
			name:    "a password beside a number alone",
			request: userRequest{Phone: "+996555123456", Password: "correct horse battery", ConfirmPassword: "correct horse battery"},
			want:    "A password is used with an email address. A user with only a phone number signs in with a code sent to it.",
		},
		{
			name:    "not an address",
			request: userRequest{Email: "mira at example"},
			want:    "email must be an email address.",
		},
		{
			name:    "longer than the column",
			request: userRequest{Email: strings.Repeat("m", 250) + "@example.com"},
			want:    "email must be at most 255 characters.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := tt.request
			err := request.validate(tt.creating)

			if tt.want == "" {
				if err != nil {
					t.Fatalf("validate() = %v, want nothing", err)
				}
				if request.Email != "mira@example.com" && request.Phone == "" && tt.request.Email != "" {
					t.Errorf("email = %q, want it trimmed and lowered", request.Email)
				}
				if request.Phone != tt.phone {
					t.Errorf("phone = %q, want %q", request.Phone, tt.phone)
				}
				return
			}

			var fault respond.Fault
			if !errors.As(err, &fault) {
				t.Fatalf("validate() = %v, want a respond.Fault", err)
			}

			if fault.Status != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", fault.Status)
			}
			if fault.Message != tt.want {
				t.Errorf("message = %q, want %q", fault.Message, tt.want)
			}
		})
	}
}

// TestUserRequestPassword covers the password an administrator gives a user:
// required when the user is made, optional after, and typed the same twice.
func TestUserRequestPassword(t *testing.T) {
	tests := []struct {
		name     string
		creating bool
		password string
		confirm  string
		want     string // the message, or "" when the request is fine
	}{
		{name: "a new user with a password", creating: true, password: "long-enough-1", confirm: "long-enough-1"},
		{name: "a new user without one", creating: true, want: "A password is required."},
		{name: "an update keeping the password", creating: false},
		{name: "an update changing it", creating: false, password: "long-enough-1", confirm: "long-enough-1"},
		{
			name:     "too short",
			creating: true,
			password: "short",
			confirm:  "short",
			want:     "The password must be at least 12 characters.",
		},
		{
			name:     "longer than bcrypt reads",
			creating: true,
			password: strings.Repeat("p", 129),
			confirm:  strings.Repeat("p", 73),
			want:     "password must be at most 128 characters.",
		},
		{
			name:     "typed differently the second time",
			creating: false,
			password: "long-enough-1",
			confirm:  "long-enougg",
			want:     "confirm_password must match password.",
		},
		{
			name:     "not confirmed",
			creating: true,
			password: "long-enough-1",
			want:     "confirm_password must match password.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := userRequest{
				Email:           "mira@example.com",
				Password:        tt.password,
				ConfirmPassword: tt.confirm,
			}

			err := request.validate(tt.creating)

			if tt.want == "" {
				if err != nil {
					t.Fatalf("validate() = %v, want nothing", err)
				}
				return
			}

			var fault respond.Fault
			if !errors.As(err, &fault) {
				t.Fatalf("validate() = %v, want a respond.Fault", err)
			}
			if fault.Message != tt.want {
				t.Errorf("message = %q, want %q", fault.Message, tt.want)
			}
		})
	}
}
