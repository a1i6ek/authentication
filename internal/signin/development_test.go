package signin

import (
	"testing"

	"github.com/a1i6ek/id/internal/model"
)

// Only a development server's codes are fixed; a production one's are
// random, so twenty in a row are never all the same.
func TestOnlyDevelopmentCodesAreFixed(t *testing.T) {
	tests := []struct {
		name        string
		development bool
		length      int
	}{
		{"development, six digits", true, 6},
		{"development, eight digits", true, 8},
		{"production, six digits", false, 6},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := &Service{development: test.development}

			seen := map[string]bool{}
			for range 20 {
				code, hash, err := s.newOTP(test.length)
				if err != nil {
					t.Fatal(err)
				}
				if len(code) != test.length || hash != model.HashSecret(code) {
					t.Fatalf("newOTP(%d) = %q, hash %q; want %d digits and their hash", test.length, code, hash, test.length)
				}
				seen[code] = true
			}

			fixed := len(seen) == 1 && seen[model.DevelopmentOTPCode(test.length)]
			if fixed != test.development {
				t.Errorf("codes %v: fixed = %v, want %v", seen, fixed, test.development)
			}
		})
	}
}
