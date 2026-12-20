// SPDX-License-Identifier: Apache-2.0

// Package version holds the version of the build. The linker sets both values.
package version

import "fmt"

// Version and Revision are set with -ldflags -X at build time.
var (
	Version  = "dev"
	Revision = "unknown"
)

// Line is the one line that --version and the subcommand version print.
func Line(name string) string {
	return fmt.Sprintf("%s %s (%s)", name, Version, Revision)
}
