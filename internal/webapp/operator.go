// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/ostendorf-cloud/govue/operator"
)

// operatorPlaceholder is the content of the qarr-operator tag in web/index.html.
// Every page of the build carries it, because every page is made from that
// template. The page reads the operator back out of the tag, see
// web/src/operator.ts.
const operatorPlaceholder = "__QARR_OPERATOR__"

// withOperator returns dist with the operator written into the tag of every
// HTML file, through govue's operator.Inject, which escapes the values for the
// attribute and refuses an operator that does not validate, and into the text
// of the imprint and the privacy page, through operator.Fill. A file that has no
// placeholder is an error, so a build whose template lost the tag fails here
// at start instead of serving legal pages that name nobody. The files are
// found by walking dist, so no second list of pages exists next to the build.
func withOperator(dist fs.FS, op operator.Operator) (fs.FS, error) {
	var files []string
	err := fs.WalkDir(dist, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.EqualFold(path.Ext(name), ".html") {
			files = append(files, name)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("webapp: inject operator: list pages: %w", err)
	}
	injected, err := op.Inject(dist, operatorPlaceholder, files...)
	if err != nil {
		return nil, fmt.Errorf("webapp: inject operator: %w", err)
	}
	// The tag is for the page script. The tokens are for a visitor without
	// JavaScript: the prerender writes them as text into the imprint and the
	// privacy page, and Fill replaces them with the escaped values. Fill
	// refuses a file without a token, so a build that lost them fails at start.
	filled, err := op.Fill(injected, operatorPages()...)
	if err != nil {
		return nil, fmt.Errorf("webapp: fill operator: %w", err)
	}
	return filled, nil
}

// operatorPages are the files that carry the operator tokens: the imprint and
// the privacy page of every language.
func operatorPages() []string {
	var files []string
	for _, lang := range languages {
		for _, page := range requiredPages {
			files = append(files, lang+"/"+page+"/index.html")
		}
	}
	return files
}
