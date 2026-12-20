// SPDX-License-Identifier: Apache-2.0

package api

import (
	"slices"
	"strconv"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// TestProblems keeps the table of error codes in step with api/openapi.yaml: the same codes, and
// a status for each that the spec documents on the operation.
func TestProblems(t *testing.T) {
	t.Parallel()

	doc, err := openapi3.NewLoader().LoadFromFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatalf("load the spec: %v", err)
	}
	schema := doc.Components.Schemas["ErrorCode"]
	if schema == nil || schema.Value == nil {
		t.Fatal("the spec has no ErrorCode schema")
	}
	var specCodes []string
	for _, value := range schema.Value.Enum {
		specCodes = append(specCodes, value.(string))
	}
	var tableCodes []string
	for code := range problems {
		tableCodes = append(tableCodes, string(code))
		if !code.Valid() {
			t.Errorf("%q is in the table but not an ErrorCode of the spec", code)
		}
	}
	slices.Sort(specCodes)
	slices.Sort(tableCodes)
	if !slices.Equal(specCodes, tableCodes) {
		t.Fatalf("the codes of the spec are %v, the table has %v", specCodes, tableCodes)
	}

	operation := doc.Paths.Find("/v1/codes").Post
	for code, info := range problems {
		response := operation.Responses.Status(info.status)
		if response == nil {
			t.Errorf("%s has the status %d, which the operation does not document", code, info.status)
		}
	}
	for status := range operation.Responses.Map() {
		if status == "200" {
			continue
		}
		found := false
		for _, info := range problems {
			found = found || strconv.Itoa(info.status) == status
		}
		if !found {
			t.Errorf("the spec documents the status %s, which no code has", status)
		}
	}
}

// TestMetricsCoverTheTable keeps the label values of the metrics bounded by the same table.
func TestMetricsCoverTheTable(t *testing.T) {
	t.Parallel()

	for _, info := range problems {
		if !slices.Contains(statuses, info.status) {
			t.Errorf("the status %d is not a value of the label code", info.status)
		}
	}
}
