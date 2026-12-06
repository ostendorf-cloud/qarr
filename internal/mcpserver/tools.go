// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	govueapi "github.com/ostendorf-cloud/govue/api"
	"github.com/ostendorf-cloud/govue/mcpauth"
	"github.com/ostendorf-cloud/qarr/internal/api"
	"github.com/ostendorf-cloud/qarr/internal/qr"
	"github.com/ostendorf-cloud/qarr/internal/qr/guided"
)

// MaxCodes is how many codes one call of create_codes may make.
const MaxCodes = 20

// The names of the tools, which are also the action of every audit line.
const (
	toolListKinds   = "list_guided_kinds"
	toolCreateCode  = "create_code"
	toolCreateCodes = "create_codes"
)

// Codes of refusals the HTTP API has no use for. The rest come from
// api.Classify, so a rule has one body.
const (
	codePermissionDenied = "permission_denied"
	codeAuditUnavailable = "audit_unavailable"
	codeUnsupportedFmt   = "unsupported_format"
	codeNoCodes          = "no_codes"
	codeTooManyCodes     = "too_many_codes"
	codeInvalidCodes     = "invalid_codes"
)

const (
	formatPNG = "png"
	formatSVG = "svg"
)

const instructions = "qarr makes QR codes. Call list_guided_kinds to see the guided kinds and their fields. " +
	"Call create_code for one code and create_codes for up to 20. Nothing is stored."

// StyleSpec is how a code looks. An omitted field keeps its default: square
// modules, #000000 on #ffffff.
type StyleSpec struct {
	Shape      *string `json:"shape,omitempty" jsonschema:"square or round"`
	Foreground *string `json:"foreground,omitempty" jsonschema:"colour of the modules, #rrggbb or #rgb"`
	Background *string `json:"background,omitempty" jsonschema:"colour behind the code, #rrggbb or #rgb, or an empty string for a transparent one"`
}

// CodeSpec is one code: free text, or a guided kind and its fields.
type CodeSpec struct {
	Kind   string            `json:"kind,omitempty" jsonschema:"a guided kind: wifi, vcard, event, tel or sepa. Leave it out for free text"`
	Text   string            `json:"text,omitempty" jsonschema:"the text to encode, used when kind is not a guided kind"`
	Fields map[string]string `json:"fields,omitempty" jsonschema:"the fields of the guided kind, see list_guided_kinds. Only strings count"`
	Style  *StyleSpec        `json:"style,omitempty"`
}

// CreateCodeInput is the input of create_code.
type CreateCodeInput struct {
	Kind   string            `json:"kind,omitempty" jsonschema:"a guided kind: wifi, vcard, event, tel or sepa. Leave it out for free text"`
	Text   string            `json:"text,omitempty" jsonschema:"the text to encode, used when kind is not a guided kind"`
	Fields map[string]string `json:"fields,omitempty" jsonschema:"the fields of the guided kind, see list_guided_kinds. Only strings count"`
	Style  *StyleSpec        `json:"style,omitempty"`
	Format string            `json:"format,omitempty" jsonschema:"png (default) or svg"`
}

// CreateCodesInput is the input of create_codes.
type CreateCodesInput struct {
	Codes  []CodeSpec `json:"codes" jsonschema:"the codes to make, at most 20, answered in this order"`
	Format string     `json:"format,omitempty" jsonschema:"png (default) or svg, for every code"`
}

// refusal is the body of a tool error: the code and the message of the HTTP
// API's own envelope, and the per field details of a guided kind.
type refusal struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

// addTools registers the tools for one token.
func (s *Server) addTools(srv *mcp.Server, token mcpauth.Token) {
	noEffect := &mcp.ToolAnnotations{ReadOnlyHint: true, DestructiveHint: new(false), OpenWorldHint: new(false)}

	srv.AddReceivingMiddleware(s.audited(token))

	mcp.AddTool(srv, &mcp.Tool{
		Name:        toolListKinds,
		Description: "List the guided kinds with their fields, the default style and the limits. Needs the read scope.",
		Annotations: noEffect,
	}, guarded(s, token, ScopeRead, s.listKinds))

	mcp.AddTool(srv, &mcp.Tool{
		Name: toolCreateCode,
		Description: "Make one QR code from free text or a guided kind. The answer is a PNG image or an SVG text, " +
			"and a note on the error correction level. A code that does not read back is refused. Needs the write scope.",
		Annotations: noEffect,
	}, guarded(s, token, ScopeWrite, s.createCode))

	mcp.AddTool(srv, &mcp.Tool{
		Name: toolCreateCodes,
		Description: fmt.Sprintf("Make up to %d QR codes in one call. Either every code is made or none is, "+
			"and a refusal names the index of each code that failed. Needs the write scope.", MaxCodes),
		Annotations: noEffect,
	}, guarded(s, token, ScopeWrite, s.createCodes))
}

// guarded wraps a tool body in the scope check. The body runs only when the
// token covers the scope. The outcome goes to the audit middleware, which
// records the call: this function never does, so a call is recorded once.
func guarded[In any](
	s *Server, token mcpauth.Token, need mcpauth.Scope,
	run func(context.Context, In) (*mcp.CallToolResult, string),
) mcp.ToolHandlerFor[In, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		var (
			res     *mcp.CallToolResult
			outcome string
		)
		if s.guard.Allows(token, need) {
			res, outcome = run(ctx, in)
		} else {
			res, outcome = failure(refusal{Code: codePermissionDenied, Message: "this token may not call this tool"}), "denied"
		}
		if box, ok := ctx.Value(outcomeKey{}).(*callOutcome); ok {
			box.outcome = outcome
		}
		return res, nil, nil
	}
}

// Outcomes of a call that fails before a tool body runs. The SDK answers those
// itself: an unknown name, and arguments that are not valid for the tool.
const (
	outcomeUnknownTool      = "refused:unknown_tool"
	outcomeInvalidArguments = "refused:invalid_arguments"

	// toolUnknown is the action of a call to a name that is no tool. The name
	// is the caller's text, so it never reaches the audit.
	toolUnknown = "unknown"
)

// outcomeKey carries a callOutcome in the context of one call.
type outcomeKey struct{}

// callOutcome is what a tool body tells the audit middleware. It stays empty
// when the SDK answered before a body ran.
type callOutcome struct {
	outcome string
}

// audited records every tools/call of one token, once, whatever answered it:
// a tool body, the scope check or the SDK itself. A call that cannot be
// recorded is not answered with its result. The record holds the token name,
// the tool and the outcome, never the arguments.
func (s *Server) audited(token mcpauth.Token) mcp.Middleware {
	audit := mcpauth.Audit(s.recorder, token)
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method != "tools/call" {
				return next(ctx, method, req)
			}
			box := &callOutcome{}
			res, err := next(context.WithValue(ctx, outcomeKey{}, box), method, req)

			tool := toolUnknown
			if p, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok && knownTool(p.Name) {
				tool = p.Name
			}
			outcome := box.outcome
			if outcome == "" {
				outcome = outcomeInvalidArguments
				if tool == toolUnknown {
					outcome = outcomeUnknownTool
				}
			}
			// Counted before the audit, so a call whose record fails still counts.
			s.calls.Call(tool, callLabel(outcome))
			if aerr := audit(ctx, tool, outcome); aerr != nil {
				s.logger.ErrorContext(ctx, "an MCP call could not be recorded", "tool", tool, "error", aerr)
				return failure(refusal{Code: codeAuditUnavailable, Message: "the call could not be recorded and was not answered"}), nil
			}
			return res, err
		}
	}
}

func knownTool(name string) bool {
	switch name {
	case toolListKinds, toolCreateCode, toolCreateCodes:
		return true
	default:
		return false
	}
}

// listKinds answers the guided kinds, the defaults and the limits.
func (s *Server) listKinds(_ context.Context, _ struct{}) (*mcp.CallToolResult, string) {
	style := qr.DefaultStyle()
	return textResult(map[string]any{
		"kinds": guided.Kinds(),
		"style": map[string]any{
			"shape":         []qr.Shape{qr.ShapeSquare, qr.ShapeRound},
			"default":       style,
			"minContrast":   qr.MinContrast,
			"transparentBg": "an empty background string",
		},
		"formats":  []string{formatPNG, formatSVG},
		"maxCodes": MaxCodes,
	}), "ok"
}

func (s *Server) createCode(ctx context.Context, in CreateCodeInput) (*mcp.CallToolResult, string) {
	format, ok := chooseFormat(in.Format)
	if !ok {
		return s.refuse(ctx, govueapi.New(http.StatusBadRequest, codeUnsupportedFmt, "format must be png or svg"), nil)
	}
	res, err := s.draw(CodeSpec{Kind: in.Kind, Text: in.Text, Fields: in.Fields, Style: in.Style})
	if err != nil {
		return s.refuse(ctx, api.Classify(err), err)
	}
	content, err := answer([]*qr.Result{res}, format)
	if err != nil {
		return s.refuse(ctx, govueapi.Internal(err), err)
	}
	s.codes.Created(qr.SurfaceMCP, format, res.Kind)
	return &mcp.CallToolResult{Content: content}, "ok"
}

func (s *Server) createCodes(ctx context.Context, in CreateCodesInput) (*mcp.CallToolResult, string) {
	format, ok := chooseFormat(in.Format)
	switch {
	case !ok:
		return s.refuse(ctx, govueapi.New(http.StatusBadRequest, codeUnsupportedFmt, "format must be png or svg"), nil)
	case len(in.Codes) == 0:
		return s.refuse(ctx, govueapi.New(http.StatusBadRequest, codeNoCodes, "codes must hold at least one code"), nil)
	case len(in.Codes) > MaxCodes:
		return s.refuse(ctx, govueapi.New(http.StatusBadRequest, codeTooManyCodes,
			fmt.Sprintf("codes must hold at most %d codes", MaxCodes)), nil)
	}

	drawn := make([]*qr.Result, 0, len(in.Codes))
	failed := map[string]any{}
	for i, spec := range in.Codes {
		res, err := s.draw(spec)
		if err != nil {
			ae := api.Classify(err)
			if ae.Status >= http.StatusInternalServerError {
				return s.refuse(ctx, ae, err)
			}
			// Each refused code is counted under its own reason. The answer
			// that names them all is not counted again.
			s.codes.Refused(qr.SurfaceMCP, ae.Code)
			failed[strconv.Itoa(i)] = refusal{Code: ae.Code, Message: ae.Message, Details: ae.Details}
			continue
		}
		drawn = append(drawn, res)
	}
	if len(failed) > 0 {
		return s.refusalResult(ctx, govueapi.New(http.StatusBadRequest, codeInvalidCodes,
			"some codes are not valid, none was made").WithDetails(failed), nil)
	}
	content, err := answer(drawn, format)
	if err != nil {
		return s.refuse(ctx, govueapi.Internal(err), err)
	}
	for _, res := range drawn {
		s.codes.Created(qr.SurfaceMCP, format, res.Kind)
	}
	return &mcp.CallToolResult{Content: content}, "ok:" + strconv.Itoa(len(drawn))
}

// draw makes one code through the rule bodies of the HTTP API: qr.Parse reads
// the configuration the page URL carries, qr.Render draws it and checks that it
// reads back. The spec is written as that configuration, so no rule is copied.
func (s *Server) draw(spec CodeSpec) (*qr.Result, error) {
	raw := map[string]any{"v": qr.Version}
	if spec.Kind != "" {
		raw["kind"] = spec.Kind
	}
	if spec.Text != "" {
		raw["text"] = spec.Text
	}
	if spec.Fields != nil {
		raw["fields"] = spec.Fields
	}
	if spec.Style != nil {
		raw["style"] = spec.Style
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("write the configuration: %w", err)
	}
	cfg, err := qr.ParseAt(body, s.now())
	if err != nil {
		return nil, err
	}
	return qr.Render(cfg)
}

// chooseFormat reads the format of an answer. Empty is PNG.
func chooseFormat(format string) (string, bool) {
	switch format {
	case "", formatPNG:
		return formatPNG, true
	case formatSVG:
		return formatSVG, true
	default:
		return "", false
	}
}

// answer is a note on every code and then the codes, in the order asked. A PNG
// is an image, an SVG is its text.
func answer(results []*qr.Result, format string) ([]mcp.Content, error) {
	type note struct {
		Index    int      `json:"index"`
		Format   string   `json:"format"`
		Level    qr.Level `json:"level"`
		Adjusted []string `json:"adjusted,omitempty"`
	}
	notes := make([]note, len(results))
	pictures := make([]mcp.Content, len(results))
	for i, res := range results {
		notes[i] = note{Index: i, Format: format, Level: res.Level, Adjusted: res.Adjusted}
		if format == formatSVG {
			pictures[i] = &mcp.TextContent{Text: res.SVG()}
			continue
		}
		png, err := res.PNG()
		if err != nil {
			return nil, err
		}
		pictures[i] = &mcp.ImageContent{Data: png, MIMEType: "image/png"}
	}
	summary := textResult(map[string]any{"codes": notes}).Content
	return append(summary, pictures...), nil
}

// refuse counts a refused request under the code of its error and answers it,
// see refusalResult.
func (s *Server) refuse(ctx context.Context, ae *govueapi.Error, cause error) (*mcp.CallToolResult, string) {
	s.codes.Refused(qr.SurfaceMCP, ae.Code)
	return s.refusalResult(ctx, ae, cause)
}

// refusalResult answers a tool error in the codes of the HTTP API. A server side
// failure is logged with its cause and the caller gets the generic message. The
// outcome is the code, never a message or a value of the request.
func (s *Server) refusalResult(ctx context.Context, ae *govueapi.Error, cause error) (*mcp.CallToolResult, string) {
	if ae.Status >= http.StatusInternalServerError {
		s.logger.ErrorContext(ctx, "an MCP tool could not answer", "error", cause)
	}
	return failure(refusal{Code: ae.Code, Message: ae.Message, Details: ae.Details}), "refused:" + ae.Code
}

// textResult is a JSON text answer.
func textResult(v any) *mcp.CallToolResult {
	body, err := json.Marshal(v)
	if err != nil {
		return failure(refusal{Code: govueapi.CodeInternal, Message: "the answer could not be written"})
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}
}

// failure is a tool error whose text is the refusal as JSON.
func failure(r refusal) *mcp.CallToolResult {
	body, err := json.Marshal(r)
	if err != nil {
		body = []byte(`{"code":"internal","message":"the refusal could not be written"}`)
	}
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: string(body)}}}
}
