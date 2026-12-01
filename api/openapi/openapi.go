// Package openapi is the HTTP API's description (OpenAPI 3.1), the source of
// truth for both apps' types, the documentation, and the tests that hold the
// server to it.
//
// Each file is a piece of an OpenAPI document, and an API's description is
// its pieces merged: common.json and every file in its folder. api.json has
// its title and tags, components.json its schemas, and each other file the
// paths of one tag. References are the merged document's own
// (#/components/schemas/User), whichever file they are written in.
package openapi

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
)

//go:embed common.json account/*.json admin/*.json
var files embed.FS

// The two APIs, each by its folder.
const (
	Account = "account"
	Admin   = "admin"
)

// JSON is the API's whole description, encoded.
func JSON(api string) ([]byte, error) {
	document, err := Document(api)
	if err != nil {
		return nil, err
	}
	return json.Marshal(document)
}

// Document is the API's whole description: its pieces, merged.
func Document(api string) (map[string]any, error) {
	pieces, err := fs.Glob(files, api+"/*.json")
	if err != nil {
		return nil, err
	}
	if len(pieces) == 0 {
		return nil, fmt.Errorf("openapi: there is no %q API", api)
	}

	document := map[string]any{}
	for _, name := range append(pieces, "common.json") {
		data, err := files.ReadFile(name)
		if err != nil {
			return nil, err
		}
		var piece map[string]any
		if err := json.Unmarshal(data, &piece); err != nil {
			return nil, fmt.Errorf("openapi: %s: %w", name, err)
		}
		if err := merge(document, piece, ""); err != nil {
			return nil, fmt.Errorf("openapi: %s: %w", name, err)
		}
	}
	return document, nil
}

// merge adds piece to document. Two pieces may add to the same object, but
// never say the same thing twice: one of them would silently be lost.
func merge(document, piece map[string]any, at string) error {
	for key, value := range piece {
		existing, taken := document[key]
		if !taken {
			document[key] = value
			continue
		}
		into, ok := existing.(map[string]any)
		from, alsoOK := value.(map[string]any)
		if !ok || !alsoOK {
			return fmt.Errorf("%s/%s is already in another file", at, key)
		}
		if err := merge(into, from, at+"/"+key); err != nil {
			return err
		}
	}
	return nil
}
