package apitypes

import (
	"reflect"
	"slices"
	"testing"
)

func TestJSONFieldsOfAGoStruct(t *testing.T) {
	type embedded struct {
		ID string `json:"id"`
	}
	type answer struct {
		embedded
		Name    string `json:"name"`
		Label   string `json:"label,omitempty"`
		Secret  string `json:"-"`
		private string
	}
	got := jsonFields(reflect.TypeOf(answer{private: ""}))
	if want := []string{"id", "name", "label"}; !slices.Equal(got, want) {
		t.Errorf("fields = %v, want %v", got, want)
	}
}

func TestFieldsOfATypeAreItsOwn(t *testing.T) {
	const source = `
export type User = {
	/** Not a field: this is. */
	id: string;
	/**
	 * name: nor is this.
	 */
	email?: string;
	roles: {
		role_id: string;
	}[];
	data: { [key: string]: unknown } | null;
};

export type UserPage = {
	users: User[];
};

export type Status = 'active' | 'disabled';
`

	for _, tt := range []struct {
		name string
		want []string
	}{
		{"User", []string{"id", "email", "roles", "data"}},
		{"UserPage", []string{"users"}},
	} {
		got, err := fieldsOf(source, tt.name)
		if err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("fieldsOf(%s) = %v, %v, want %v", tt.name, got, err, tt.want)
		}
	}

	// Not an object, not there, and only the start of a name.
	for _, name := range []string{"Status", "Nothing", "Use"} {
		if got, err := fieldsOf(source, name); err == nil {
			t.Errorf("fieldsOf(%s) = %v, want an error", name, got)
		}
	}
}
