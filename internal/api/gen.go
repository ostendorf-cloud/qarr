// SPDX-License-Identifier: Apache-2.0

// Package api serves the key-protected route that draws a QR code. The interface and the types
// come from api/openapi.yaml.
package api

//go:generate go tool oapi-codegen -config oapi-codegen.yaml ../../api/openapi.yaml
