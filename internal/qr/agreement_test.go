// SPDX-License-Identifier: Apache-2.0

package qr

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAgreement is the Go half of the agreement with the page, see
// apps/site/tests/qr/agreement.test.ts. For each configuration the page drew
// a PNG and Go draws its own. Both are decoded and must say the text the
// configuration holds.
func TestAgreement(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob(filepath.Join("testdata", "agreement", "*.json"))
	if err != nil || len(files) < 6 {
		t.Fatalf("agreement configurations = %d, %v", len(files), err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(file) //nolint:gosec // G304: the path comes from a glob of the test data directory
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := Parse(data)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}

			res, err := Render(cfg)
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			goPNG, err := res.PNG()
			if err != nil {
				t.Fatal(err)
			}
			pagePNG, err := os.ReadFile(strings.TrimSuffix(file, ".json") + ".png") //nolint:gosec // G304: see above
			if err != nil {
				t.Fatal(err)
			}

			// The two encoders may pick different masks and different modes
			// for digits, so the bytes differ. The text and the shape of the
			// picture are what is held.
			for _, side := range []struct {
				who string
				raw []byte
			}{{"go", goPNG}, {"page", pagePNG}} {
				img, err := png.Decode(bytes.NewReader(side.raw))
				if err != nil {
					t.Fatalf("%s: decode png: %v", side.who, err)
				}
				got, err := Decode(img)
				if err != nil {
					t.Fatalf("%s: read back: %v", side.who, err)
				}
				if got != cfg.Text {
					t.Errorf("%s: read back %q, want %q", side.who, got, cfg.Text)
				}
				if b := img.Bounds(); b.Dx() != b.Dy() {
					t.Errorf("%s: image is %dx%d, want a square", side.who, b.Dx(), b.Dy())
				}
			}
		})
	}
}
