package store

import (
	"context"
	"regexp"
	"strconv"
	"testing"

	"github.com/a1i6ek/authentication/internal/database/databasetest"
	"github.com/a1i6ek/authentication/internal/model"
)

// Every account made gets a username of its own: the address's part before
// the @ where it is free, that with random digits where it is taken, and
// "user" with digits for a number alone. One given stays as given.
func TestLiveNewUsersAreGivenAFreeUsername(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	ctx := context.Background()
	st := New(db)

	create := func(user model.User) string {
		t.Helper()
		user.IsActive = true
		user.Data = map[string]any{}
		if err := st.CreateUser(ctx, &user); err != nil {
			t.Fatalf("CreateUser(%s%s) = %v", user.Email, user.Phone, err)
		}
		return user.Username
	}

	if got := create(model.User{Email: "ada.lovelace+shop@one.test"}); got != "ada.lovelace" {
		t.Errorf("the first ada.lovelace = %q, want it bare", got)
	}
	digits := regexp.MustCompile(`^ada\.lovelace[0-9]{4,6}$`)
	seen := map[string]bool{"ada.lovelace": true}
	for i := range 5 {
		got := create(model.User{Email: "ada.lovelace@" + strconv.Itoa(i) + ".test"})
		if !digits.MatchString(got) || seen[got] {
			t.Errorf("another ada.lovelace = %q, want ada.lovelace and digits, unused", got)
		}
		seen[got] = true
	}

	if got := create(model.User{Phone: "+996555123456"}); !regexp.MustCompile(`^user[0-9]{4}$`).MatchString(got) {
		t.Errorf("a number alone = %q, want user and four digits", got)
	}
	if got := create(model.User{Email: "x@three.test"}); !regexp.MustCompile(`^x[0-9]{4}$`).MatchString(got) {
		t.Errorf("a short address = %q, want x and four digits", got)
	}
	if got := create(model.User{Email: "given@four.test", Username: "chosen"}); got != "chosen" {
		t.Errorf("a given username = %q, want it kept", got)
	}
}
