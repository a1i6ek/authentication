package model

import (
	"errors"
	"math/rand/v2"
	"regexp"
	"strings"
)

// ErrUsernameInvalid is a username that is not 3 to 32 lower-case letters,
// digits, dots and underscores, starting with a letter or digit.
var ErrUsernameInvalid = errors.New("a username is 3 to 32 letters, digits, dots and underscores")

// MinUsernameLength and MaxUsernameLength mirror the apps' constants.ts.
const (
	MinUsernameLength = 3
	MaxUsernameLength = 32
)

var username = regexp.MustCompile(`^[a-z0-9][a-z0-9_.]{2,31}$`)

// NormalizeUsername is a typed username as it is kept: trimmed, without a
// leading @, and lower-cased, so Ada and ada are one name.
func NormalizeUsername(typed string) (string, error) {
	name := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(typed), "@"))
	if !username.MatchString(name) {
		return "", ErrUsernameInvalid
	}
	return name, nil
}

// usernameFallback names an account with no address to take a name from.
const usernameFallback = "user"

// UsernameBase is the username a new account is first offered: the part of
// its address before the @ (and before any +tag), in the letters a username
// may have, or "user" where that leaves nothing, or there is no address.
func UsernameBase(email string) string {
	local, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	local, _, _ = strings.Cut(local, "+")

	var name strings.Builder
	for _, r := range local {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_', r == '.':
			name.WriteRune(r)
		case r == '-':
			name.WriteRune('_')
		}
	}

	base := strings.TrimLeft(name.String(), "_.")
	if base == "" {
		return usernameFallback
	}
	// Room for the digits a taken name is given.
	return base[:min(len(base), MaxUsernameLength-usernameDigitsMax)]
}

// usernameDigitsMax is the most digits UsernameWithDigits adds.
const usernameDigitsMax = 6

// UsernameStandsAlone says whether a base is a username without digits:
// long enough, and not the fallback every number-only account shares.
func UsernameStandsAlone(base string) bool {
	return base != usernameFallback && len(base) >= MinUsernameLength
}

// UsernameWithDigits is a base with random digits after it, for a base that
// is taken or too short: 4 of them, or up to 6 as attempts go on.
func UsernameWithDigits(base string, attempt int) string {
	digits := min(4+attempt/3, usernameDigitsMax)
	var suffix strings.Builder
	for range digits {
		suffix.WriteByte(byte('0' + rand.IntN(10)))
	}
	return base + suffix.String()
}
