package brand

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Each application keeps its own brand: this package for the server, and
// src/lib/brand.ts in each app. They may call the product, draw its mark and
// pick their favicon as they like, but they build cookie names from one slug,
// and the server reads back what the apps' cookies are called. These tests keep
// those agreeing.

// brands are the apps' brand files, and the cookies each one names that the
// server reads back: the console's admin session, the sign-in pages' user
// session (under both names, plain http's and https's __Host- one) and
// language.
var brands = map[string][]string{
	"web/console/src/lib/brand.ts": {AdminSessionCookie, HostPrefix + AdminSessionCookie},
	"web/id/src/lib/brand.ts":      {UserSessionCookie, HostPrefix + UserSessionCookie, LanguageCookie},
}

// The slug becomes cookie, Redis, URN, Postgres and environment names.
func TestTheSlugIsAnIdentifier(t *testing.T) {
	if !regexp.MustCompile(`^[a-z][a-z0-9]*$`).MatchString(Slug) {
		t.Errorf("Slug = %q, want lower-case letters and digits, starting with a letter", Slug)
	}
	if EnvPrefix != strings.ToUpper(Slug)+"_" {
		t.Errorf("EnvPrefix = %q, want the slug in capitals and an underscore", EnvPrefix)
	}
}

// A change to one side that misses the other is caught here rather than by a
// cookie that quietly stops being sent.
func TestTheAppsBuildTheSameNames(t *testing.T) {
	root := repoRoot(t)

	for file, cookies := range brands {
		t.Run(file, func(t *testing.T) {
			source := read(t, filepath.Join(root, filepath.FromSlash(file)))

			if !strings.Contains(source, "slug: '"+Slug+"'") {
				t.Errorf("%s has no slug: '%s', which the server has", file, Slug)
			}

			// Resolving the template literals first compares what a browser
			// would hold against what the server would look for.
			resolved := strings.ReplaceAll(source, "${BRAND.slug}", Slug)
			for _, cookie := range cookies {
				if !strings.Contains(resolved, "`"+cookie+"`") {
					t.Errorf("%s does not build %q, which the server reads back", file, cookie)
				}
			}
		})
	}
}

// repoRoot is the module's directory, where the apps live.
func repoRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod is nowhere above this package, so the apps cannot be found")
		}
		dir = parent
	}
}

func read(t *testing.T, path string) string {
	t.Helper()

	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}

	return string(source)
}
