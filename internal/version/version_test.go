// SPDX-License-Identifier: Apache-2.0

package version_test

import (
	"testing"

	"github.com/ostendorf-cloud/qarr/internal/version"
)

func TestLine(t *testing.T) {
	t.Parallel()
	if got, want := version.Line("qarr-api"), "qarr-api dev (unknown)"; got != want {
		t.Fatalf("Line = %q, want %q", got, want)
	}
}
