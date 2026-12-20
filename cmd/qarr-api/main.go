// SPDX-License-Identifier: Apache-2.0

// Command qarr-api serves the key-protected API that draws QR codes.
package main

import (
	"fmt"
	"os"

	"github.com/ostendorf-cloud/qarr/internal/version"
)

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version.Line("qarr-api"))
		return
	}
	fmt.Fprintln(os.Stderr, "qarr-api: nothing to serve yet")
	os.Exit(2)
}
