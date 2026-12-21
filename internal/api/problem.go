// SPDX-License-Identifier: Apache-2.0

package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
)

const mimeProblem = "application/problem+json"

// problemInfo is the status and the title of an error code. The title is fixed text: an error
// never repeats the request or a key.
type problemInfo struct {
	status int
	title  string
}

// problems holds every code of the spec. TestProblems keeps it in step with api/openapi.yaml.
var problems = map[ErrorCode]problemInfo{
	ErrorCodeUnauthenticated:      {http.StatusUnauthorized, "A valid API key is required"},
	ErrorCodeTooManyRequests:      {http.StatusTooManyRequests, "Too many requests"},
	ErrorCodeNotFound:             {http.StatusNotFound, "Unknown endpoint"},
	ErrorCodeMethodNotAllowed:     {http.StatusMethodNotAllowed, "Use POST"},
	ErrorCodeNotAcceptable:        {http.StatusNotAcceptable, "Accept must allow image/png or image/svg+xml"},
	ErrorCodeUnsupportedMediaType: {http.StatusUnsupportedMediaType, "The content type must be application/json"},
	ErrorCodeRequestTooLarge:      {http.StatusRequestEntityTooLarge, "The body must be at most 65536 bytes"},
	ErrorCodeInvalidArgument:      {http.StatusBadRequest, "The body is not a JSON object"},
	ErrorCodeInvalidFields:        {http.StatusBadRequest, "The fields of the guided kind are not valid"},
	ErrorCodeUnsupportedVersion:   {http.StatusBadRequest, "The version of the configuration is not supported"},
	ErrorCodeTextRequired:         {http.StatusBadRequest, "The configuration has no text to encode"},
	ErrorCodeInvalidConfiguration: {http.StatusBadRequest, "The configuration is not valid"},
	ErrorCodeUnreadable:           {http.StatusUnprocessableEntity, "No error correction level gives a code that reads back"},
	ErrorCodeInternal:             {http.StatusInternalServerError, "Internal error"},
}

// refusal is an error on its way to the client. Cause is logged and never sent. Fields holds
// the refused fields of a guided kind.
type refusal struct {
	code   ErrorCode
	fields map[string]FieldError
	cause  error
}

// classify maps an error of package qr onto a refusal with a stable code of its own. Anything
// it does not know is an internal error.
func classify(err error) refusal {
	var refused guided.Errors
	switch {
	case errors.As(err, &refused):
		fields := make(map[string]FieldError, len(refused))
		for key, field := range refused {
			entry := FieldError{Code: FieldErrorCode(field.Code)}
			if field.Min != 0 {
				entry.Min = &field.Min
			}
			if field.Max != 0 {
				entry.Max = &field.Max
			}
			fields[key] = entry
		}
		return refusal{code: ErrorCodeInvalidFields, fields: fields}
	case errors.Is(err, qr.ErrNotJSON):
		return refusal{code: ErrorCodeInvalidArgument}
	case errors.Is(err, qr.ErrVersion):
		return refusal{code: ErrorCodeUnsupportedVersion}
	case errors.Is(err, qr.ErrEmpty):
		return refusal{code: ErrorCodeTextRequired}
	case errors.Is(err, qr.ErrInvalid):
		return refusal{code: ErrorCodeInvalidConfiguration}
	case errors.Is(err, qr.ErrUnreadable):
		return refusal{code: ErrorCodeUnreadable}
	default:
		return refusal{code: ErrorCodeInternal, cause: err}
	}
}

// writeProblem answers a refusal as application/problem+json.
func writeProblem(w http.ResponseWriter, r *http.Request, refused refusal) {
	writeProblemFrom(problems, w, r, refused)
}

// writeProblemFrom answers a refusal with the status and the title of a table. The routes of the
// API use problems, the MCP endpoint its own table.
func writeProblemFrom(table map[ErrorCode]problemInfo, w http.ResponseWriter, r *http.Request, refused refusal) {
	info := table[refused.code]
	if info.status == 0 {
		refused.code, info = ErrorCodeInternal, problems[ErrorCodeInternal]
	}
	if info.status >= http.StatusInternalServerError {
		loggerFrom(r.Context()).ErrorContext(r.Context(), "the API could not answer a request",
			"code", string(refused.code), "error", refused.cause)
	}
	body := Problem{
		Type:      AboutBlank,
		Title:     info.title,
		Status:    info.status,
		Code:      refused.code,
		RequestId: requestIDFrom(r.Context()),
	}
	if len(refused.fields) > 0 {
		body.Fields = &refused.fields
	}
	data, err := json.Marshal(body)
	if err != nil { // A Problem holds strings and numbers only.
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", mimeProblem)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(info.status)
	_, _ = w.Write(data)
}
