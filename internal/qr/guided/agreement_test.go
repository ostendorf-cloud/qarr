// SPDX-License-Identifier: Apache-2.0

package guided

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// vectorsPath is the file of the page, read in place. The page writes the
// expectations and this package must meet them, see decisions/0001.
var vectorsPath = filepath.Join("..", "..", "..", "apps", "site", "tests", "qr", "guided", "testdata", "vectors.json")

// vectorFile is testdata/vectors.json.
type vectorFile struct {
	Now   time.Time `json:"now"`
	Cases []struct {
		Name    string            `json:"name"`
		Kind    string            `json:"kind"`
		Fields  map[string]string `json:"fields"`
		Payload *string           `json:"payload"`
		Errors  Errors            `json:"errors"`
	} `json:"cases"`
}

// TestAgreement holds the Go encoders to what the page answers for the same
// input, byte for byte: the text, or the error code and numbers of each field.
// apps/site/tests/qr/guided/agreement.test.ts wrote the expectations.
func TestAgreement(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile(vectorsPath) //nolint:gosec // G304: the path is a constant of this test
	if err != nil {
		t.Fatal(err)
	}
	var file vectorFile
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}

	kinds := map[string]int{}
	for _, tt := range file.Cases {
		kinds[tt.Kind]++
		t.Run(tt.Kind+"/"+tt.Name, func(t *testing.T) {
			t.Parallel()
			got, err := Encode(tt.Kind, tt.Fields, file.Now)
			if tt.Payload != nil {
				if err != nil {
					t.Fatalf("error = %v, the page answers the text %q", err, *tt.Payload)
				}
				if got != *tt.Payload {
					t.Fatalf("text = %q\nwant   %q", got, *tt.Payload)
				}
				return
			}
			var errs Errors
			if !errors.As(err, &errs) {
				t.Fatalf("error = %v, text %q, the page answers %v", err, got, tt.Errors)
			}
			if !maps.Equal(errs, tt.Errors) {
				t.Fatalf("field errors = %v, want %v", errs, tt.Errors)
			}
		})
	}
	for _, kind := range []Kind{WiFi, VCard, Event, Tel, SEPA} {
		if kinds[string(kind)] == 0 {
			t.Errorf("testdata/vectors.json has no case for %s", kind)
		}
	}
}
