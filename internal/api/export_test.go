// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package api

import "github.com/ostendorf-cloud/qarr/internal/qr"

// SetRender replaces the function that draws a configuration, so a test can
// make the draw fail with an error the qr package never returns.
func (a *API) SetRender(render func(qr.Config) (*qr.Result, error)) {
	a.render = render
}
