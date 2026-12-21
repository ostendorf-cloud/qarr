// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
)

// TestKinds holds the list to the encoders and to the page's vectors: it names
// every guided kind once, every key the vectors use, and no key an encoder
// ignores.
func TestKinds(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(vectorsPath) //nolint:gosec // G304: the path is a constant of this test
	if err != nil {
		t.Fatal(err)
	}
	var file vectorFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}

	for _, info := range Kinds() {
		t.Run(string(info.Kind), func(t *testing.T) {
			t.Parallel()
			if !Known(string(info.Kind)) {
				t.Fatalf("%q is listed but not a guided kind", info.Kind)
			}

			listed := map[string]bool{}
			for _, f := range info.Fields {
				if listed[f.Key] {
					t.Fatalf("field %q is listed twice", f.Key)
				}
				listed[f.Key] = true
			}

			used := map[string]bool{}
			var valid map[string]string
			for _, c := range file.Cases {
				if c.Kind != string(info.Kind) {
					continue
				}
				for key := range c.Fields {
					used[key] = true
				}
				for key := range c.Errors {
					if !listed[key] {
						t.Errorf("case %q is refused on %q, which is not listed", c.Name, key)
					}
				}
				if c.Payload != nil && (valid == nil || len(c.Fields) > len(valid)) {
					valid = c.Fields
				}
			}
			for key := range used {
				if !listed[key] {
					t.Errorf("the vectors use the field %q, which is not listed", key)
				}
			}
			for key := range listed {
				if !used[key] {
					t.Errorf("the field %q is listed but no vector uses it", key)
				}
			}
			if valid == nil {
				t.Fatal("no vector gives a text for this kind")
			}

			// A required field is one whose absence refuses the form.
			for _, f := range info.Fields {
				if !f.Required {
					continue
				}
				without := map[string]string{}
				for k, v := range valid {
					if k != f.Key {
						without[k] = v
					}
				}
				_, err := Encode(string(info.Kind), without, file.Now)
				var errs Errors
				if !errors.As(err, &errs) {
					t.Fatalf("without %q the form gave %v, want field errors", f.Key, err)
				}
				if _, ok := errs[f.Key]; !ok {
					t.Errorf("without %q the form was refused on %v, not on it", f.Key, slices.Sorted(keysOf(errs)))
				}
			}

			for _, f := range info.Fields {
				for _, opt := range f.Options {
					if opt == "" {
						t.Errorf("field %q has an empty option", f.Key)
					}
				}
			}
		})
	}

	if got, want := len(Kinds()), 5; got != want {
		t.Fatalf("%d kinds are listed, want %d", got, want)
	}
}

func keysOf(e Errors) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for k := range e {
			if !yield(k) {
				return
			}
		}
	}
}
