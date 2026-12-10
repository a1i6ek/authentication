package http

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// docsLanguages are the languages web/docs is written in (its i18n.ts).
var docsLanguages = []string{"en", "ru"}

// Every route is documented in web/docs, in each of its languages, as the
// reference tables write it: `METHOD /path`, with gin's :params. A route
// added, renamed or removed here fails this test until the docs say so too,
// and so does an endpoint the docs name that no router serves.
func TestEveryRouteIsDocumented(t *testing.T) {
	var routes []string
	for _, engine := range []*gin.Engine{testEngine(), testAdminEngine()} {
		for _, route := range engine.Routes() {
			routes = append(routes, route.Method+" "+route.Path)
		}
	}
	sort.Strings(routes)

	for _, language := range docsLanguages {
		t.Run(language, func(t *testing.T) {
			docs := readDocs(t, filepath.Join("../../web/docs/src/content", language))

			for _, route := range routes {
				if !strings.Contains(docs, "`"+route+"`") {
					t.Errorf("%s is not in web/docs/src/content/%s", route, language)
				}
			}

			for _, documented := range documentedEndpoints.FindAllStringSubmatch(docs, -1) {
				if !slices.Contains(routes, documented[1]) {
					t.Errorf("web/docs/src/content/%s documents %s, which no router serves", language, documented[1])
				}
			}
		})
	}
}

// documentedEndpoints finds what the docs present as an endpoint: a method and
// a path alone between backticks, which the docs show as a method lozenge.
var documentedEndpoints = regexp.MustCompile("`((?:GET|POST|PUT|PATCH|DELETE) /[^`\\s]*)`")

// readDocs is every article of one language, joined.
func readDocs(t *testing.T, folder string) string {
	t.Helper()

	files, err := filepath.Glob(filepath.Join(folder, "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no articles in %s", folder)
	}

	var all strings.Builder
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		all.Write(data)
		all.WriteString("\n")
	}

	return all.String()
}
