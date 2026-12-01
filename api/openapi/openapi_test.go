package openapi

import (
	"slices"
	"strings"
	"testing"
)

var apis = []string{Account, Admin}

// A reference to nothing would otherwise only show as a type or a schema
// missing somewhere else.
func TestEveryReferenceIsToSomething(t *testing.T) {
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			document := read(t, api)

			found := 0
			walk(document, func(object map[string]any) {
				ref, ok := object["$ref"].(string)
				if !ok {
					return
				}
				found++
				if !has(document, ref) {
					t.Errorf("%s is not in the description", ref)
				}
			})
			if found == 0 {
				t.Error("no references found: nothing was checked")
			}
		})
	}
}

// A tag api.json does not list has no name, description or place of its own
// in the documentation, and one nothing uses is an empty section of it.
func TestEveryTagIsListedAndUsed(t *testing.T) {
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			document := read(t, api)

			var listed, used []string
			for _, tag := range document["tags"].([]any) {
				listed = append(listed, tag.(map[string]any)["name"].(string))
			}
			walk(document["paths"], func(object map[string]any) {
				if _, operation := object["operationId"]; !operation {
					return
				}
				for _, tag := range object["tags"].([]any) {
					used = append(used, tag.(string))
				}
			})

			for _, tag := range used {
				if !slices.Contains(listed, tag) {
					t.Errorf("%q is used, but %s/api.json does not list it", tag, api)
				}
			}
			for _, tag := range listed {
				if !slices.Contains(used, tag) {
					t.Errorf("%s/api.json lists %q, which nothing uses", api, tag)
				}
			}
		})
	}
}

func TestMergeKeepsBothPiecesAndRefusesAClash(t *testing.T) {
	path := func(path, method, summary string) map[string]any {
		return map[string]any{"paths": map[string]any{path: map[string]any{method: map[string]any{"summary": summary}}}}
	}

	for _, tt := range []struct {
		name  string
		piece map[string]any
		clash bool
	}{
		{"another path", path("/roles", "get", "List roles"), false},
		{"another method of the path", path("/users", "post", "Create a user"), false},
		{"the same method again", path("/users", "get", "List people"), true},
		{"an object where there is a value", map[string]any{"paths": map[string]any{"/users": map[string]any{"get": map[string]any{"summary": map[string]any{}}}}}, true},
		{"a value where there is an object", map[string]any{"paths": "none"}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			document := path("/users", "get", "List users")
			if err := merge(document, tt.piece, ""); (err != nil) != tt.clash {
				t.Fatalf("merge = %v, want a clash: %v", err, tt.clash)
			}
			if !has(document, "#/paths/~1users/get/summary") {
				t.Error("what was there is gone")
			}
		})
	}
}

func TestThereIsNoOtherAPI(t *testing.T) {
	for _, api := range []string{"", "nope", "common", "."} {
		if _, err := Document(api); err == nil {
			t.Errorf("Document(%q) is an API", api)
		}
	}
}

func read(t *testing.T, api string) map[string]any {
	t.Helper()

	document, err := Document(api)
	if err != nil {
		t.Fatal(err)
	}
	return document
}

// walk calls visit with every object in node.
func walk(node any, visit func(map[string]any)) {
	switch value := node.(type) {
	case map[string]any:
		visit(value)
		for _, child := range value {
			walk(child, visit)
		}
	case []any:
		for _, child := range value {
			walk(child, visit)
		}
	}
}

// has says whether ref, a JSON pointer (RFC 6901) after a #, is to something.
func has(document map[string]any, ref string) bool {
	pointer, ok := strings.CutPrefix(ref, "#/")
	if !ok {
		return false
	}
	var node any = document
	for part := range strings.SplitSeq(pointer, "/") {
		object, ok := node.(map[string]any)
		if !ok {
			return false
		}
		if node, ok = object[strings.NewReplacer("~1", "/", "~0", "~").Replace(part)]; !ok {
			return false
		}
	}
	return true
}
