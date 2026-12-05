package oauth

import (
	"encoding/binary"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
)

// v7At is a UUIDv7 whose time is at, to the millisecond.
func v7At(t *testing.T, at time.Time) string {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	var stamp [8]byte
	binary.BigEndian.PutUint64(stamp[:], uint64(at.UnixMilli())<<16)
	copy(id[:6], stamp[:6])
	return id.String()
}

// A token is held to revocations by when it was issued: to the millisecond
// its jti gives, only when that falls in the second its iat names.
func TestAccessTokenIssuedTime(t *testing.T) {
	second := time.Unix(1_800_000_000, 0)
	later := second.Add(700 * time.Millisecond)

	tests := []struct {
		name string
		jti  string
		want time.Time
	}{
		{"a v7 jti in iat's second gives its millisecond", v7At(t, later), later},
		{"a v7 jti before iat's second is not believed", v7At(t, second.Add(-time.Second)), second},
		{"a v7 jti past iat's second is not believed", v7At(t, second.Add(1500*time.Millisecond)), second},
		{"a jti of another version gives iat's second", uuid.New().String(), second},
		{"a jti that is no UUID gives iat's second", "not-a-uuid", second},
		{"no jti gives iat's second", "", second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := accessClaims{IssuedAt: json.Number(strconv.FormatInt(second.Unix(), 10)), JTI: tt.jti}
			got, err := claims.issued()
			if err != nil {
				t.Fatal(err)
			}
			if !got.Equal(tt.want) {
				t.Errorf("issued = %v, want %v", got, tt.want)
			}
		})
	}

	if _, err := (accessClaims{IssuedAt: "soon"}).issued(); err == nil {
		t.Error("an iat that is no number was taken")
	}
}
